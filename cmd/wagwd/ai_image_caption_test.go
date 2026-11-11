package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

const stockCaption = "Px atas nama pasien di aplikasi nggak bisa klik, Mas, jadi nggak bisa dipesan dietnya"

func TestAIDMTextSelectsOnlyImageCaption(t *testing.T) {
	cases := []struct {
		message *waE2E.Message
		want    string
		caption bool
	}{
		{&waE2E.Message{Conversation: proto.String("halo")}, "halo", false},
		{&waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("  " + stockCaption + "  ")}}, stockCaption, true},
		{&waE2E.Message{ImageMessage: &waE2E.ImageMessage{}}, "", true},
		{&waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: proto.String("video caption")}}, "", false},
	}
	for _, tc := range cases {
		got, imageCaption := aiDMText(tc.message)
		if got != tc.want || imageCaption != tc.caption {
			t.Errorf("aiDMText = %q, %v; want %q, %v", got, imageCaption, tc.want, tc.caption)
		}
	}
}

func TestImageCaptionAIRepairsFalseVisualClaim(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body.Input) != 2 || body.Input[1].Content != "Sender message: "+stockCaption || !strings.Contains(body.Input[0].Content, "cannot see the image") {
			t.Errorf("unexpected caption request: %+v", body.Input)
		}
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			_, _ = fmt.Fprint(w, `{"status":"completed","model":"gpt-6-luna","output":[{"content":[{"type":"output_text","text":"Saya sudah cek tabel di gambar, stok dietnya tersedia."}]}]}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"status":"completed","model":"gpt-6-luna","output":[{"content":[{"type":"output_text","text":"Halo, kendala pemesanan diet pasien sudah saya terima. Detailnya perlu saya cek langsung dulu."}]}]}`)
	}))
	defer server.Close()
	ai := &aiClassifier{key: "test", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
	draft, _, err := ai.generateCaptionReply(context.Background(), stockCaption)
	if err != nil || calls.Load() != 2 || !strings.Contains(draft, "pemesanan diet") {
		t.Fatalf("caption reply = %q, calls=%d, err=%v", draft, calls.Load(), err)
	}
}

func TestClaimsUnavailableImage(t *testing.T) {
	if !claimsUnavailableImage("Saya sudah cek tabel, stok dietnya tersedia.") {
		t.Fatal("false inspection should be rejected")
	}
	if !claimsUnavailableImage("Stok tersedia, silakan dipesan.") {
		t.Fatal("unsupported stock assertion should be rejected")
	}
	if claimsUnavailableImage("Kendala pemesanan diet sudah saya terima; detailnya perlu saya cek langsung.") {
		t.Fatal("future check is allowed")
	}
}
