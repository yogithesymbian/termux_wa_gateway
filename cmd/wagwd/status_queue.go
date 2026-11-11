package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

type pendingStatusImage struct {
	id      string
	group   types.JID
	sender  types.JID
	message *waE2E.Message
	timer   *time.Timer
}

func (g *gateway) queueGroupImageStatus(event *events.Message) {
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
	if reason := statusPolicyReason(event.Message.GetImageMessage().GetCaption()); reason != "" {
		g.skipStatusImage(id, event.Info.Chat, event.Message, reason)
		return
	}
	item := &pendingStatusImage{id: id, group: event.Info.Chat, sender: event.Info.Sender.ToNonAD(), message: event.Message}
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
			_ = g.publishStatusImage(id, item.group, item.message)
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
	var selected *pendingStatusImage
	if quoted != "" {
		selected = g.statusPending[quoted]
	} else {
		for _, item := range g.statusPending {
			if item.sender != event.Info.Sender.ToNonAD() {
				continue
			}
			if selected != nil {
				selected = nil
				break
			}
			selected = item
		}
	}
	if selected != nil {
		selected.timer.Stop()
		delete(g.statusPending, selected.id)
	}
	g.statusMu.Unlock()
	if selected != nil {
		g.skipStatusImage(selected.id, selected.group, selected.message, reason)
	}
}

func (g *gateway) skipStatusImage(id string, group types.JID, message *waE2E.Message, reason string) {
	encoded, err := proto.Marshal(message)
	if err != nil {
		log.Printf("encode skipped status failed: %v", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.state.saveSkippedStatus(ctx, skippedStatusImage{messageID: id, groupJID: group.String(), imageMessage: encoded, reason: reason}, time.Now()); err != nil {
		log.Printf("save skipped status failed: %v", err)
		return
	}
	log.Printf("auto-status skipped: message=%s reason=%s", id, reason)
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
		http.Error(w, "no skipped image available", http.StatusNotFound)
		return
	}
	var message waE2E.Message
	if err := proto.Unmarshal(item.imageMessage, &message); err != nil || message.GetImageMessage() == nil {
		http.Error(w, "stored image unavailable", http.StatusInternalServerError)
		return
	}
	if err := g.publishStatusImage(item.messageID, g.statusGroupJID, &message); err != nil {
		http.Error(w, "status send failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": item.messageID, "reason": item.reason})
}
