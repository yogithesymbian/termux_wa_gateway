package main

import (
	"context"
	"log"
	"strings"
	"time"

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
	if event == nil || event.Message == nil || event.Info.IsFromMe || event.Info.IsGroup {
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
	_, err := g.client.SendMessage(ctx, event.Info.Chat, &waE2E.Message{
		Conversation: proto.String(reply),
	})
	if err != nil {
		log.Printf("auto-reply to %s failed: %v", event.Info.Chat, err)
		return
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
	text := strings.ToLower(raw)

	switch {
	case text == "ping":
		return "pong", true
	case text == "halo" || text == "hai" || text == "hi":
		return "Halo juga 👋\nKetik *menu* untuk melihat pilihan.", true
	case text == "menu":
		return "*Menu*\n1. Informasi\n2. Bantuan\n3. Kontak admin", true
	case strings.HasPrefix(text, "nama saya "):
		name := strings.TrimSpace(raw[len("nama saya "):])
		if name != "" {
			return "Halo, " + name + " 👋", true
		}
	}

	return "", false
}
