package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

const autoReplyTimeout = 15 * time.Second
const autoStatusTimeout = 5 * time.Minute
const autoReplySignature = "_Auto-reply dari Custom Android AI Server by YogiAW_"
const defaultAutoReplyMessage = "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n" + autoReplySignature

var autoStatusRetryDelays = []time.Duration{30 * time.Second, 60 * time.Second, 120 * time.Second}

const (
	statusPublishStageDownload = "download"
	statusPublishStageUpload   = "upload"
	statusPublishStageSend     = "send"
	statusPublishStageState    = "state"
)

type statusPublishError struct {
	stage string
	err   error
}

func (e *statusPublishError) Error() string { return e.err.Error() }
func (e *statusPublishError) Unwrap() error { return e.err }

func statusPublishRetryable(err error) bool {
	var publishErr *statusPublishError
	if !errors.As(err, &publishErr) {
		return false
	}
	return publishErr.stage == statusPublishStageDownload || publishErr.stage == statusPublishStageUpload
}

func statusPublishErrorSummary(err error) string {
	if err == nil {
		return "none"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "context deadline exceeded"
	}
	if errors.Is(err, context.Canceled) {
		return "context canceled"
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Sprintf("%s request failed: %s", urlErr.Op, statusPublishErrorSummary(urlErr.Err))
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "DNS lookup failed"
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return fmt.Sprintf("network error (timeout=%t)", netErr.Timeout())
	}
	return fmt.Sprintf("%T", err)
}

// runAutoReplyWorker processes messages sequentially. A single worker keeps
// replies ordered and prevents a message burst from spawning unlimited work.
func (g *gateway) runAutoReplyWorker() {
	for event := range g.incoming {
		g.handleIncomingMessage(event)
	}
}

func (g *gateway) handleIncomingMessage(event *events.Message) {
	if event == nil || event.Message == nil || event.Info.IsFromMe {
		return
	}
	if response := event.Message.GetInteractiveResponseMessage().GetNativeFlowResponseMessage(); response != nil {
		if !event.Info.IsGroup && g.skipExcludedDM(event) {
			return
		}
		log.Printf("interactive response received: chat=%s sender=%s name=%s params=%s", event.Info.Chat, event.Info.Sender, response.GetName(), response.GetParamsJSON())
		g.confirmQuickReplyChoice(event, response.GetParamsJSON())
		return
	}
	if event.Info.IsGroup {
		mediaType := statusMediaTypeOf(event.Message)
		if mediaType != "" {
			log.Printf("group status media observed: type=%s group=%s message=%s sender=%s", mediaType, event.Info.Chat, event.Info.ID, event.Info.Sender)
			if mediaType == statusMediaVideo {
				g.rememberGroupVideo(event)
			}
			g.queueGroupStatusMedia(event)
		} else {
			g.checkGroupStatusInstruction(event)
		}
		return
	}
	if event.Info.Chat.IsBroadcastList() || event.Info.Chat.Server == types.NewsletterServer {
		return
	}
	if g.skipExcludedDM(event) {
		return
	}

	body := extractMessageText(event.Message)
	reply, matched, useQuickReply := autoReplyFor(body)
	if !matched {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), autoReplyTimeout)
	defer cancel()
	sender := event.Info.Sender.ToNonAD().String()
	alreadyReplied, err := g.state.repliedOn(ctx, sender, time.Now())
	if err != nil {
		log.Printf("read daily reply state for %s failed: %v", sender, err)
		return
	}
	if alreadyReplied {
		return
	}

	mode := "text"
	// Only private text or an image caption reaches OpenAI. The local rule is always the fallback.
	if g.ai != nil && !useQuickReply && normalizeText(body) != "ping" {
		if aiText, imageCaption := aiDMText(event.Message); aiText != "" {
			if len([]rune(aiText)) <= aiMaxInputRunes {
				allowed, claimErr := g.state.claimAIRequest(ctx, time.Now(), g.ai.dailyLimit)
				if claimErr != nil {
					log.Printf("AI daily budget read failed: %v", claimErr)
				} else if allowed {
					var draft string
					var usage aiClassification
					var generateErr error
					if imageCaption {
						draft, usage, generateErr = g.ai.generateCaptionReply(ctx, aiText)
					} else {
						draft, usage, generateErr = g.ai.generateReply(ctx, aiText, "")
					}
					if generateErr != nil {
						log.Printf("AI reply failed; using local reply: %v", generateErr)
					} else {
						reply = formatAIReply(draft, usage)
						mode = "ai_reply"
					}
				}
			}
		}
	}
	if useQuickReply {
		messageID := g.client.GenerateMessageID()
		_, err = g.sendQuickReplyWithID(ctx, event.Info.Chat, messageID)
		if err != nil {
			log.Printf("auto-reply quick reply to %s failed, sending text fallback: %v", event.Info.Chat, err)
			_, err = g.client.SendMessage(ctx, event.Info.Chat, &waE2E.Message{
				Conversation: proto.String(reply),
			})
			mode = "text_fallback"
		} else {
			mode = "quick_reply"
			if saveErr := g.state.recordQuickReply(ctx, string(messageID), event.Info.Chat.ToNonAD().String(), time.Now()); saveErr != nil {
				log.Printf("save quick-reply provenance failed: %v", saveErr)
			}
		}
	} else {
		_, err = g.client.SendMessage(ctx, event.Info.Chat, &waE2E.Message{
			Conversation: proto.String(reply),
		})
	}
	if err != nil {
		log.Printf("auto-reply to %s failed: %v", event.Info.Chat, err)
		return
	}
	if err = g.state.markReplied(ctx, sender, time.Now()); err != nil {
		log.Printf("save daily reply state for %s failed: %v", sender, err)
	}
	log.Printf("auto-reply sent to %s mode=%s", event.Info.Chat, mode)
}

func parseExcludedPhones(raw string) (map[string]struct{}, error) {
	phones := make(map[string]struct{})
	if strings.TrimSpace(raw) == "" {
		return phones, nil
	}
	for _, entry := range strings.Split(raw, ",") {
		phone := strings.TrimSpace(entry)
		phone = strings.TrimPrefix(phone, "+")
		if len(phone) < 7 || len(phone) > 15 || phone[0] == '0' {
			return nil, errors.New("invalid excluded phone")
		}
		for _, digit := range phone {
			if digit < '0' || digit > '9' {
				return nil, errors.New("invalid excluded phone")
			}
		}
		phones[phone] = struct{}{}
	}
	return phones, nil
}

// skipExcludedDM fails closed for an unknown LID when exclusions are active.
// That protects private contacts whose phone number is absent from the event.
func (g *gateway) skipExcludedDM(event *events.Message) bool {
	if g.exclusionInvalid {
		return true
	}
	if len(g.excludedPhones) == 0 {
		return false
	}
	knownPN := false
	for _, jid := range []types.JID{event.Info.Sender, event.Info.SenderAlt, event.Info.Chat} {
		if jid.Server == types.DefaultUserServer {
			knownPN = true
			if _, excluded := g.excludedPhones[jid.User]; excluded {
				log.Printf("auto-reply skipped: excluded contact")
				return true
			}
		}
	}
	if knownPN {
		return false
	}
	if event.Info.Sender.Server != types.HiddenUserServer {
		return false
	}
	if g.client == nil || g.client.Store == nil || g.client.Store.LIDs == nil {
		log.Printf("auto-reply skipped: unresolved LID with exclusions configured")
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	pn, err := g.client.Store.LIDs.GetPNForLID(ctx, event.Info.Sender.ToNonAD())
	if err != nil || pn.IsEmpty() {
		log.Printf("auto-reply skipped: unresolved LID with exclusions configured")
		return true
	}
	if _, excluded := g.excludedPhones[pn.User]; excluded {
		log.Printf("auto-reply skipped: excluded contact")
		return true
	}
	return false
}

func (g *gateway) confirmQuickReplyChoice(event *events.Message, paramsJSON string) {
	if event.Info.IsGroup || event.Info.Chat.IsBroadcastList() || event.Info.Chat.Server == types.NewsletterServer || (event.Info.Chat.Server != types.DefaultUserServer && event.Info.Chat.Server != types.HiddenUserServer) {
		return
	}
	quotedID := event.Message.GetInteractiveResponseMessage().GetContextInfo().GetStanzaID()
	if quotedID == "" {
		log.Printf("quick-reply response ignored: missing quoted message id chat=%s", event.Info.Chat)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), autoReplyTimeout)
	defer cancel()
	chat := event.Info.Chat.ToNonAD().String()
	known, err := g.state.sentQuickReplyTo(ctx, quotedID, chat)
	if err != nil || !known {
		log.Printf("quick-reply response ignored: untracked message id chat=%s id=%s err=%v", chat, quotedID, err)
		return
	}
	sender := event.Info.Sender.ToNonAD().String()
	used, err := g.state.buttonFollowedUp(ctx, sender, time.Now())
	if err != nil || used {
		log.Printf("quick-reply response skipped: daily follow-up used=%v err=%v", used, err)
		return
	}
	var choice struct {
		ID          string `json:"id"`
		DisplayText string `json:"display_text"`
	}
	if err := json.Unmarshal([]byte(paramsJSON), &choice); err != nil {
		log.Printf("decode quick-reply response failed: %v", err)
		return
	}
	confirmation := buttonFallback(choice.ID, "")
	if confirmation == "" {
		return
	}
	if g.ai != nil {
		allowed, claimErr := g.state.claimAIRequest(ctx, time.Now(), g.ai.dailyLimit)
		if claimErr != nil {
			log.Printf("AI daily budget read failed: %v", claimErr)
		}
		if claimErr == nil && allowed {
			draft, usage, generateErr := g.ai.generateReply(ctx, "", choice.ID)
			if generateErr != nil {
				log.Printf("AI button reply failed; using local reply: %v", generateErr)
			} else {
				confirmation = formatAIReply(draft, usage)
			}
		}
	}
	if _, err := g.client.SendMessage(ctx, event.Info.Chat, &waE2E.Message{Conversation: proto.String(confirmation)}); err != nil {
		log.Printf("quick-reply confirmation to %s failed: %v", event.Info.Chat, err)
		return
	}
	if err := g.state.markButtonFollowup(ctx, sender, time.Now()); err != nil {
		log.Printf("save button follow-up state failed: %v", err)
	}
	log.Printf("quick-reply confirmation sent: chat=%s choice=%s", event.Info.Chat, choice.ID)
}

func buttonFallback(choice, details string) string {
	knownDetails := strings.TrimSpace(details) != ""
	switch choice {
	case "priority_urgent":
		if knownDetails {
			return "Baik, pesan dan detail pentingmu sudah masuk. Kalau benar-benar mendesak, coba telepon aku ya.\n\n" + autoReplySignature
		}
		return "Baik, pesanmu sudah kutandai penting. Silakan kirim detailnya di chat ini. Kalau benar-benar mendesak, coba telepon aku ya.\n\n" + autoReplySignature
	case "leave_message":
		if knownDetails {
			return "Detail pesanmu sudah masuk. Nanti akan aku baca dan balas saat sempat ya.\n\n" + autoReplySignature
		}
		return "Silakan tuliskan detail pesanmu di chat ini. Nanti akan aku baca dan balas saat sempat ya.\n\n" + autoReplySignature
	default:
		return ""
	}
}

func (g *gateway) claimStatusRetry(messageID string) bool {
	g.statusRetryMu.Lock()
	defer g.statusRetryMu.Unlock()
	if g.statusRetrying == nil {
		g.statusRetrying = make(map[string]struct{})
	}
	if _, exists := g.statusRetrying[messageID]; exists {
		return false
	}
	g.statusRetrying[messageID] = struct{}{}
	return true
}

func (g *gateway) releaseStatusRetry(messageID string) {
	g.statusRetryMu.Lock()
	delete(g.statusRetrying, messageID)
	g.statusRetryMu.Unlock()
}

func runStatusPublishAttempts(publish func(string) error, normalCaption, retryCaption string, delays []time.Duration, wait func(time.Duration)) (int, error) {
	attempts := 1
	err := publish(normalCaption)
	for _, delay := range delays {
		if err == nil || !statusPublishRetryable(err) {
			return attempts, err
		}
		wait(delay)
		attempts++
		err = publish(retryCaption)
	}
	return attempts, err
}

func (g *gateway) publishStatusMediaAutomatically(messageID string, groupJID types.JID, message *waE2E.Message) {
	if !g.claimStatusRetry(messageID) {
		return
	}
	defer g.releaseStatusRetry(messageID)
	attempts, err := runStatusPublishAttempts(func(caption string) error {
		return g.publishStatusMedia(messageID, groupJID, message, caption)
	}, g.statusCaption, g.statusRetryCaption, autoStatusRetryDelays, time.Sleep)
	if err != nil {
		log.Printf("auto-status stopped after %d attempt(s): type=%s message=%s retryable=%t error=%s", attempts, statusMediaTypeOf(message), messageID, statusPublishRetryable(err), statusPublishErrorSummary(err))
	} else if attempts > 1 {
		log.Printf("auto-status retry succeeded: type=%s message=%s attempt=%d", statusMediaTypeOf(message), messageID, attempts)
	}
}

func (g *gateway) publishStatusMedia(messageID string, groupJID types.JID, message *waE2E.Message, caption string) error {
	g.statusPublishMu.Lock()
	defer g.statusPublishMu.Unlock()
	mediaType := statusMediaTypeOf(message)
	if mediaType == "" {
		return errors.New("supported status media missing")
	}
	caption = composeStatusCaption(caption, message)

	timeout := g.statusMediaTimeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	posted, err := g.state.statusPosted(ctx, messageID)
	if err != nil {
		log.Printf("read auto-status state for %s failed: %s", messageID, statusPublishErrorSummary(err))
		return &statusPublishError{stage: statusPublishStageState, err: err}
	}
	if posted {
		log.Printf("auto-status skipped duplicate message=%s", messageID)
		return nil
	}

	data, err := g.client.DownloadAny(ctx, message)
	if err != nil {
		log.Printf("auto-status download message=%s failed: %s", messageID, statusPublishErrorSummary(err))
		return &statusPublishError{stage: statusPublishStageDownload, err: err}
	}
	uploadType := whatsmeow.MediaImage
	if mediaType == statusMediaVideo {
		uploadType = whatsmeow.MediaVideo
	}
	upload, err := g.client.Upload(ctx, data, uploadType)
	if err != nil {
		log.Printf("auto-status upload message=%s failed: %s", messageID, statusPublishErrorSummary(err))
		return &statusPublishError{stage: statusPublishStageUpload, err: err}
	}
	statusMessage := &waE2E.Message{}
	if mediaType == statusMediaImage {
		image := message.GetImageMessage()
		mimetype := image.GetMimetype()
		if mimetype == "" {
			mimetype = "image/jpeg"
		}
		statusMessage.ImageMessage = &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(mimetype),
			URL:           proto.String(upload.URL),
			DirectPath:    proto.String(upload.DirectPath),
			MediaKey:      upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256,
			FileSHA256:    upload.FileSHA256,
			FileLength:    proto.Uint64(upload.FileLength),
			Height:        image.Height,
			Width:         image.Width,
			JPEGThumbnail: image.JPEGThumbnail,
		}
	} else {
		video := message.GetVideoMessage()
		mimetype := video.GetMimetype()
		if mimetype == "" {
			mimetype = "video/mp4"
		}
		statusMessage.VideoMessage = &waE2E.VideoMessage{
			Caption:          proto.String(caption),
			Mimetype:         proto.String(mimetype),
			URL:              proto.String(upload.URL),
			DirectPath:       proto.String(upload.DirectPath),
			MediaKey:         upload.MediaKey,
			FileEncSHA256:    upload.FileEncSHA256,
			FileSHA256:       upload.FileSHA256,
			FileLength:       proto.Uint64(upload.FileLength),
			Seconds:          video.Seconds,
			Height:           video.Height,
			Width:            video.Width,
			JPEGThumbnail:    video.JPEGThumbnail,
			StreamingSidecar: upload.StreamingSidecar,
		}
	}
	_, err = g.client.SendMessage(ctx, types.StatusBroadcastJID, statusMessage)
	if err != nil {
		log.Printf("auto-status publish message=%s failed: %s", messageID, statusPublishErrorSummary(err))
		return &statusPublishError{stage: statusPublishStageSend, err: err}
	}
	if err = g.state.markStatusPosted(ctx, messageID, groupJID.String(), time.Now()); err != nil {
		log.Printf("save auto-status state for %s failed: %s", messageID, statusPublishErrorSummary(err))
		return &statusPublishError{stage: statusPublishStageState, err: err}
	}
	if err := g.state.deleteSkippedStatus(ctx, messageID); err != nil {
		log.Printf("delete skipped-status media for %s failed: %v", messageID, err)
	}
	if mediaType == statusMediaVideo {
		if err := g.state.deleteObservedStatusVideo(ctx, messageID); err != nil {
			log.Printf("delete observed status video for %s failed: %v", messageID, err)
		}
	}
	log.Printf("auto-status published: type=%s group=%s message=%s", mediaType, groupJID, messageID)
	return nil
}

func extractMessageText(message *waE2E.Message) string {
	if message == nil {
		return ""
	}
	if text := message.GetConversation(); text != "" {
		return text
	}
	if text := message.GetExtendedTextMessage().GetText(); text != "" {
		return text
	}
	if text := message.GetImageMessage().GetCaption(); text != "" {
		return text
	}
	if text := message.GetVideoMessage().GetCaption(); text != "" {
		return text
	}
	return message.GetDocumentMessage().GetCaption()
}

func plainDMText(message *waE2E.Message) string {
	if message == nil {
		return ""
	}
	if text := message.GetConversation(); text != "" {
		return text
	}
	return message.GetExtendedTextMessage().GetText()
}

func aiDMText(message *waE2E.Message) (text string, imageCaption bool) {
	if text := strings.TrimSpace(plainDMText(message)); text != "" {
		return text, false
	}
	if message == nil || message.GetImageMessage() == nil {
		return "", false
	}
	return strings.TrimSpace(message.GetImageMessage().GetCaption()), true
}

// autoReplyFor selects the contextual text and whether an ambiguous message
// should receive quick-reply choices. The text is also the fallback if sending
// the interactive message fails.
func autoReplyFor(message string) (reply string, matched bool, useQuickReply bool) {
	raw := strings.TrimSpace(message)
	text := normalizeText(raw)
	fields := strings.Fields(text)
	words := make(map[string]struct{})
	for _, word := range fields {
		words[word] = struct{}{}
	}

	switch {
	case text == "ping":
		return "pong\n\n" + autoReplySignature, true, false
	case strings.HasPrefix(text, "nama saya "):
		name := strings.TrimSpace(raw[len("nama saya "):])
		if name != "" {
			return "Halo, " + name + " 👋 Pesanmu sudah masuk. Nanti aku cek dan balas ya.\n\n" + autoReplySignature, true, false
		}
	case hasAnyWord(words, "urgent", "darurat", "mendesak", "penting"):
		return "Pesanmu sudah masuk dan kutandai penting. Kalau benar-benar mendesak, coba telepon aku ya.\n\n" + autoReplySignature, true, false
	case strings.Contains(text, "terima kasih") || hasAnyWord(words, "makasih", "thanks", "thx"):
		return "Sama-sama 🙌 Pesanmu sudah masuk. Nanti aku cek lagi ya.\n\n" + autoReplySignature, true, false
	case hasAnyWord(words, "apa", "apakah", "kapan", "dimana", "bagaimana", "kenapa", "bisa", "boleh"):
		if !isAmbiguousOpening(text) {
			return "Pesan dan pertanyaanmu sudah masuk. Nanti akan aku baca dan balas ya.\n\n" + autoReplySignature, true, false
		}
	case hasAnyWord(words, "halo", "hai", "hi", "hello", "assalamualaikum") && !isAmbiguousOpening(text):
		return "Halo juga 👋 Pesanmu sudah masuk. Aku mungkin belum bisa balas sekarang, tapi nanti akan aku cek ya.\n\n" + autoReplySignature, true, false
	}

	return defaultAutoReplyMessage, true, isAmbiguousOpening(text)
}

// isAmbiguousOpening identifies messages that do not yet contain useful
// context. It deliberately avoids treating every short message as ambiguous,
// so short but meaningful text such as "tolong cek server" stays a text reply.
func isAmbiguousOpening(text string) bool {
	if text == "" {
		return false
	}
	fillers := map[string]struct{}{
		"halo": {}, "hai": {}, "hi": {}, "hello": {}, "assalamualaikum": {},
		"selamat": {}, "pagi": {}, "siang": {}, "sore": {}, "malam": {},
		"permisi": {}, "tes": {}, "test": {}, "bro": {}, "bang": {}, "mas": {},
		"mbak": {}, "kak": {}, "pak": {}, "bu": {}, "gan": {},
	}
	allFillers := true
	for _, word := range strings.Fields(text) {
		if _, ok := fillers[word]; !ok {
			allFillers = false
			break
		}
	}
	if allFillers {
		return true
	}
	for _, phrase := range []string{
		"mau tanya", "boleh tanya", "bisa bantu", "minta bantuan",
		"ada waktu", "lagi sibuk", "tolong dong",
	} {
		if text == phrase {
			return true
		}
	}
	return false
}

func normalizeText(input string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, input)), " ")
}

func hasAnyWord(words map[string]struct{}, candidates ...string) bool {
	for _, candidate := range candidates {
		if _, found := words[candidate]; found {
			return true
		}
	}
	return false
}
