package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAIPreviewDoesNotRequireWhatsAppOrMarkDailyReply(t *testing.T) {
	ctx := context.Background()
	store, err := openStateStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	g := &gateway{state: store}
	req := httptest.NewRequest(http.MethodPost, "/api/test-ai", strings.NewReader(`{"message":"Besok bisa telepon?"}`))
	recorder := httptest.NewRecorder()
	g.testAIReply(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("preview status = %d: %s", recorder.Code, recorder.Body.String())
	}
	var result struct {
		Mode         string `json:"mode"`
		Reply        string `json:"reply"`
		WhatsAppSent bool   `json:"whatsapp_sent"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Mode != "local_fallback" || result.WhatsAppSent || !strings.Contains(result.Reply, "YogiAW") {
		t.Fatalf("unexpected preview: %+v", result)
	}
	used, err := store.repliedOn(ctx, "test-sender", time.Now())
	if err != nil || used {
		t.Fatalf("preview must not mark initial reply: %v, %v", used, err)
	}
}

func TestGeneratedReplyAndFallbackGuard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Store bool `json:"store"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if !body.Store {
			t.Fatal("generated reply request must enable OpenAI response storage")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"completed","model":"gpt-6-luna","service_tier":"default","output":[{"content":[{"type":"output_text","text":"Pesanmu sudah masuk, nanti aku baca ya."}]}],"usage":{"input_tokens":42,"output_tokens":12,"total_tokens":54}}`))
	}))
	defer server.Close()
	ai := &aiClassifier{key: "test", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
	draft, usage, err := ai.generateReply(context.Background(), "", "priority_urgent")
	if err != nil || !strings.Contains(draft, "telepon") {
		t.Fatalf("urgent draft = %q, %v", draft, err)
	}
	formatted := formatAIReply(draft, usage)
	if !strings.HasSuffix(formatted, aiReplySignature) || !strings.Contains(formatted, "54 token") {
		t.Fatalf("reply missing usage or footer: %q", formatted)
	}
	if _, _, err := ai.generateReply(context.Background(), "halo", "fake_choice"); err == nil {
		t.Fatal("invalid button choice should fail before API call")
	}
}

func TestButtonFollowupAndProvenancePersist(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	store, err := openStateStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Date(2026, 11, 7, 10, 0, 0, 0, gatewayTimezone)
	if err := store.recordQuickReply(ctx, "outgoing-1", "628123@s.whatsapp.net", today); err != nil {
		t.Fatal(err)
	}
	if err := store.markButtonFollowup(ctx, "628123@s.whatsapp.net", today); err != nil {
		t.Fatal(err)
	}
	_ = store.Close()
	store, err = openStateStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	good, err := store.sentQuickReplyTo(ctx, "outgoing-1", "628123@s.whatsapp.net")
	if err != nil || !good {
		t.Fatalf("expected matching provenance: %v, %v", good, err)
	}
	good, err = store.sentQuickReplyTo(ctx, "outgoing-1", "628999@s.whatsapp.net")
	if err != nil || good {
		t.Fatalf("wrong chat must not match: %v, %v", good, err)
	}
	used, err := store.buttonFollowedUp(ctx, "628123@s.whatsapp.net", today)
	if err != nil || !used {
		t.Fatalf("expected persisted follow-up: %v, %v", used, err)
	}
	used, err = store.buttonFollowedUp(ctx, "628123@s.whatsapp.net", today.Add(24*time.Hour))
	if err != nil || used {
		t.Fatalf("next day should be available: %v, %v", used, err)
	}
}
