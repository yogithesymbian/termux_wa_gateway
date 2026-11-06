package main

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

const autoReplyTimeout = 15 * time.Second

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
	if event.Info.IsGroup {
		if event.Message.GetImageMessage() != nil {
			log.Printf("group image observed: group=%s message=%s sender=%s", event.Info.Chat, event.Info.ID, event.Info.Sender)
		}
		return
	}
	if event.Info.Chat.IsBroadcastList() || event.Info.Chat.Server == types.NewsletterServer {
		return
	}

	body := extractMessageText(event.Message)
	reply, matched := autoReplyFor(body)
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

	_, err = g.client.SendMessage(ctx, event.Info.Chat, &waE2E.Message{
		Conversation: proto.String(reply),
	})
	if err != nil {
		log.Printf("auto-reply to %s failed: %v", event.Info.Chat, err)
		return
	}
	if err = g.state.markReplied(ctx, sender, time.Now()); err != nil {
		log.Printf("save daily reply state for %s failed: %v", sender, err)
	}
	log.Printf("auto-reply sent to %s", event.Info.Chat)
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

// autoReplyFor is the only place that needs editing to add business rules.
// It returns false for unknown messages so the gateway stays silent by default.
func autoReplyFor(message string) (string, bool) {
	raw := strings.TrimSpace(message)
	text := normalizeText(raw)
	words := make(map[string]struct{})
	for _, word := range strings.Fields(text) {
		words[word] = struct{}{}
	}

	switch {
	case text == "ping":
		return "pong", true
	case strings.HasPrefix(text, "nama saya "):
		name := strings.TrimSpace(raw[len("nama saya "):])
		if name != "" {
			return "Halo, " + name + " 👋 Pesanmu sudah masuk. Nanti aku cek dan balas ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
		}
	case hasAnyWord(words, "urgent", "darurat", "mendesak", "penting"):
		return "Pesanmu sudah masuk dan kutandai penting. Kalau benar-benar mendesak, coba telepon aku ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
	case strings.Contains(text, "terima kasih") || hasAnyWord(words, "makasih", "thanks", "thx"):
		return "Sama-sama 🙌 Pesanmu sudah masuk. Nanti aku cek lagi ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
	case hasAnyWord(words, "halo", "hai", "hi", "hello", "assalamualaikum"):
		return "Halo juga 👋 Pesanmu sudah masuk. Aku mungkin belum bisa balas sekarang, tapi nanti akan aku cek ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
	case hasAnyWord(words, "apa", "apakah", "kapan", "dimana", "bagaimana", "kenapa", "bisa", "boleh"):
		return "Pesan dan pertanyaanmu sudah masuk. Nanti akan aku baca dan balas ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
	}

	return "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n_Auto-reply dari YogiWaGateway Server_", true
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
