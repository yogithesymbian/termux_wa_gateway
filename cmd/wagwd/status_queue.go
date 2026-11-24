package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

const (
	statusMediaImage = "image"
	statusMediaVideo = "video"
)

type pendingStatusMedia struct {
	id      string
	group   types.JID
	sender  types.JID
	message *waE2E.Message
	timer   *time.Timer
}

func statusMediaTypeOf(message *waE2E.Message) string {
	if message == nil {
		return ""
	}
	if message.GetImageMessage() != nil {
		return statusMediaImage
	}
	if video := message.GetVideoMessage(); video != nil && !video.GetGifPlayback() && !video.GetViewOnce() {
		return statusMediaVideo
	}
	return ""
}

func statusMediaCaption(message *waE2E.Message) string {
	switch statusMediaTypeOf(message) {
	case statusMediaImage:
		return message.GetImageMessage().GetCaption()
	case statusMediaVideo:
		return message.GetVideoMessage().GetCaption()
	default:
		return ""
	}
}

func composeStatusCaption(configured string, message *waE2E.Message) string {
	configured = strings.TrimSpace(configured)
	source := strings.TrimSpace(statusMediaCaption(message))
	switch {
	case configured == "":
		return source
	case source == "":
		return configured
	default:
		return configured + "\n" + source
	}
}

func (g *gateway) rememberGroupVideo(event *events.Message) {
	if event == nil || event.Message == nil || event.SourceWebMsg != nil || g.statusGroupJID.IsEmpty() || event.Info.Chat != g.statusGroupJID || statusMediaTypeOf(event.Message) != statusMediaVideo {
		return
	}
	encoded, err := proto.Marshal(event.Message)
	if err != nil {
		log.Printf("encode observed status video failed: %v", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.state.saveObservedStatusVideo(ctx, observedStatusVideo{messageID: string(event.Info.ID), groupJID: event.Info.Chat.String(), message: encoded}, time.Now()); err != nil {
		log.Printf("save observed status video failed: %v", err)
	}
}

func (g *gateway) queueGroupStatusMedia(event *events.Message) {
	if !g.autoStatus || event.Info.Chat != g.statusGroupJID || event.SourceWebMsg != nil {
		return
	}
	id := string(event.Info.ID)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	posted, err := g.state.statusPosted(ctx, id)
	if err == nil && !posted {
		posted, err = g.state.statusSkipped(ctx, id)
	}
	cancel()
	if err != nil {
		log.Printf("read auto-status state failed: %v", err)
		return
	}
	if posted {
		return
	}
	if reason := statusPolicyReason(statusMediaCaption(event.Message)); reason != "" {
		g.skipStatusMedia(id, event.Info.Chat, event.Message, reason)
		return
	}
	item := &pendingStatusMedia{id: id, group: event.Info.Chat, sender: event.Info.Sender.ToNonAD(), message: event.Message}
	g.statusMu.Lock()
	if _, exists := g.statusPending[id]; exists {
		g.statusMu.Unlock()
		return
	}
	g.statusPending[id] = item
	item.timer = time.AfterFunc(g.statusPolicyDelay, func() {
		g.statusMu.Lock()
		current, exists := g.statusPending[id]
		if exists && current == item {
			delete(g.statusPending, id)
		}
		g.statusMu.Unlock()
		if exists && current == item {
			g.publishStatusMediaAutomatically(id, item.group, item.message)
		}
	})
	g.statusMu.Unlock()
}

func (g *gateway) checkGroupStatusInstruction(event *events.Message) {
	if !g.autoStatus || event.Info.Chat != g.statusGroupJID || event.SourceWebMsg != nil {
		return
	}
	text := plainDMText(event.Message)
	reason := statusPolicyReason(text)
	if reason == "" {
		return
	}
	quoted := event.Message.GetExtendedTextMessage().GetContextInfo().GetStanzaID()
	g.statusMu.Lock()
	selected := selectPendingStatusMedia(g.statusPending, quoted, event.Info.Sender.ToNonAD())
	if selected != nil {
		selected.timer.Stop()
		delete(g.statusPending, selected.id)
	}
	g.statusMu.Unlock()
	if selected != nil {
		g.skipStatusMedia(selected.id, selected.group, selected.message, reason)
	}
}

func selectPendingStatusMedia(pending map[string]*pendingStatusMedia, quoted string, sender types.JID) *pendingStatusMedia {
	if quoted != "" {
		return pending[quoted]
	}
	var selected *pendingStatusMedia
	for _, item := range pending {
		if item.sender != sender {
			continue
		}
		if selected != nil {
			return nil
		}
		selected = item
	}
	return selected
}

func (g *gateway) skipStatusMedia(id string, group types.JID, message *waE2E.Message, reason string) {
	mediaType := statusMediaTypeOf(message)
	if mediaType == "" {
		return
	}
	encoded, err := proto.Marshal(message)
	if err != nil {
		log.Printf("encode skipped status failed: %v", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.state.saveSkippedStatus(ctx, skippedStatusMedia{messageID: id, groupJID: group.String(), message: encoded, mediaType: mediaType, reason: reason}, time.Now()); err != nil {
		log.Printf("save skipped status failed: %v", err)
		return
	}
	log.Printf("auto-status skipped: type=%s message=%s reason=%s", mediaType, id, reason)
}

func (g *gateway) postPrevious(w http.ResponseWriter, r *http.Request) {
	g.statusManualMu.Lock()
	defer g.statusManualMu.Unlock()
	if !g.autoStatus {
		http.Error(w, "auto-status disabled", http.StatusConflict)
		return
	}
	if !g.online.Load() {
		http.Error(w, "WhatsApp disconnected", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), autoStatusTimeout)
	defer cancel()
	item, found, err := g.state.latestSkippedStatus(ctx, g.statusGroupJID.String())
	if err != nil {
		http.Error(w, "status state unavailable", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "no skipped media available", http.StatusNotFound)
		return
	}
	var message waE2E.Message
	if err := proto.Unmarshal(item.message, &message); err != nil || statusMediaTypeOf(&message) != item.mediaType {
		http.Error(w, "stored media unavailable", http.StatusInternalServerError)
		return
	}
	if err := g.publishStatusMedia(item.messageID, g.statusGroupJID, &message, g.statusCaption); err != nil {
		http.Error(w, "status send failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": item.messageID, "media_type": item.mediaType, "reason": item.reason})
}

func (g *gateway) testVideoGroup(w http.ResponseWriter, r *http.Request) {
	g.postObservedGroupVideo(w, r, g.statusCaption, "video test")
}

func (g *gateway) retryVideoGroup(w http.ResponseWriter, r *http.Request) {
	g.postObservedGroupVideo(w, r, g.statusRetryCaption, "video retry")
}

func (g *gateway) postObservedGroupVideo(w http.ResponseWriter, r *http.Request, caption, action string) {
	g.statusManualMu.Lock()
	defer g.statusManualMu.Unlock()
	if g.autoStatus {
		http.Error(w, "disable auto-status before running the "+action, http.StatusConflict)
		return
	}
	if g.statusGroupJID.IsEmpty() {
		http.Error(w, "status group not configured", http.StatusConflict)
		return
	}
	if !g.online.Load() {
		http.Error(w, "WhatsApp disconnected", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), autoStatusTimeout)
	defer cancel()
	item, found, err := g.state.earliestObservedStatusVideo(ctx, g.statusGroupJID.String(), time.Now())
	if err != nil {
		http.Error(w, "status state unavailable", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "no unposted video observed today; resend or forward it after this gateway version is running", http.StatusNotFound)
		return
	}
	var message waE2E.Message
	if err := proto.Unmarshal(item.message, &message); err != nil || statusMediaTypeOf(&message) != statusMediaVideo {
		http.Error(w, "stored video unavailable", http.StatusInternalServerError)
		return
	}
	if err := g.publishStatusMedia(item.messageID, g.statusGroupJID, &message, caption); err != nil {
		http.Error(w, "video status send failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": item.messageID, "media_type": statusMediaVideo})
}
