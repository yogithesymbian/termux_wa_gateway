package main

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func TestAutoReplyFor(t *testing.T) {
	const expectedSignature = "_Auto-reply dari Custom Android AI Server by YogiAW_"
	tests := []struct {
		name    string
		input   string
		want    string
		matched bool
	}{
		{name: "ping", input: "  PING ", want: "pong\n\n" + expectedSignature, matched: true},
		{name: "greeting", input: "Halo", want: "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n" + expectedSignature, matched: true},
		{name: "greeting in sentence", input: "Halo, selamat pagi!", want: "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n" + expectedSignature, matched: true},
		{name: "urgent", input: "Ini penting dan mendesak", want: "Pesanmu sudah masuk dan kutandai penting. Kalau benar-benar mendesak, coba telepon aku ya.\n\n" + expectedSignature, matched: true},
		{name: "question", input: "Kapan bisa datang?", want: "Pesan dan pertanyaanmu sudah masuk. Nanti akan aku baca dan balas ya.\n\n" + expectedSignature, matched: true},
		{name: "name", input: "Nama saya Yogi", want: "Halo, Yogi 👋 Pesanmu sudah masuk. Nanti aku cek dan balas ya.\n\n" + expectedSignature, matched: true},
		{name: "empty name", input: "nama saya   ", want: "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n" + expectedSignature, matched: true},
		{name: "unknown", input: "pesan biasa", want: "Halo 👋 Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang, tapi nanti akan aku cek dan balas ya.\n\n" + expectedSignature, matched: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, matched, _ := autoReplyFor(test.input)
			if got != test.want || matched != test.matched {
				t.Fatalf("autoReplyFor(%q) = %q, %v; want %q, %v", test.input, got, matched, test.want, test.matched)
			}
		})
	}
}

func TestAutoReplyQuickReplyFooter(t *testing.T) {
	got := buildAutoReplyQuickReplyMessage().GetInteractiveMessage().GetFooter().GetText()
	want := "Auto-reply dari Custom Android AI Server by YogiAW"
	if got != want {
		t.Fatalf("quick-reply footer = %q; want %q", got, want)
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
