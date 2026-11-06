package main

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func TestAutoReplyFor(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		matched bool
	}{
		{name: "ping", input: "  PING ", want: "pong", matched: true},
		{name: "greeting", input: "Halo", want: "Halo juga 👋\nKetik *menu* untuk melihat pilihan.", matched: true},
		{name: "greeting in sentence", input: "Halo, selamat pagi!", want: "Halo juga 👋\nKetik *menu* untuk melihat pilihan.", matched: true},
		{name: "dictionary menu", input: "Saya perlu bantuan", want: "*Menu*\n1. Informasi\n2. Bantuan\n3. Kontak admin", matched: true},
		{name: "name", input: "Nama saya Yogi", want: "Halo, Yogi 👋", matched: true},
		{name: "empty name", input: "nama saya   ", matched: false},
		{name: "unknown", input: "pesan biasa", matched: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, matched := autoReplyFor(test.input)
			if got != test.want || matched != test.matched {
				t.Fatalf("autoReplyFor(%q) = %q, %v; want %q, %v", test.input, got, matched, test.want, test.matched)
			}
		})
	}
}

func TestExtractMessageText(t *testing.T) {
	tests := []struct {
		name    string
		message *waE2E.Message
		want    string
	}{
		{name: "nil", message: nil, want: ""},
		{name: "conversation", message: &waE2E.Message{Conversation: proto.String("ping")}, want: "ping"},
		{name: "extended", message: &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("menu")}}, want: "menu"},
		{name: "image caption", message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("halo")}}, want: "halo"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := extractMessageText(test.message); got != test.want {
				t.Fatalf("extractMessageText() = %q; want %q", got, test.want)
			}
		})
	}
}
