package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAIClassifierRequestAndFallbackErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing API bearer key")
		}
		var body struct {
			Model           string `json:"model"`
			Store           bool   `json:"store"`
			MaxOutputTokens int    `json:"max_output_tokens"`
			Input           []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Model != "gpt-6-luna" || body.Store || body.MaxOutputTokens > 80 || len(body.Input) != 2 || body.Input[1].Content != "Dokter bisa hari ini?" {
			t.Errorf("unexpected AI request: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"completed","output":[{"content":[{"type":"output_text","text":"{\"intent\":\"question\"}"}]}],"usage":{"input_tokens":42,"output_tokens":8}}`))
	}))
	defer server.Close()
	classifier := &aiClassifier{key: "test-key", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
	intent, err := classifier.classify(context.Background(), "Dokter bisa hari ini?")
	if err != nil || intent != "question" {
		t.Fatalf("classification = %q, %v; want question", intent, err)
	}
	if got := aiReplyForIntent(intent); !strings.Contains(got, "Pertanyaan dan detail pesanmu") {
		t.Fatalf("unexpected local template: %q", got)
	}
	if _, err := classifier.classify(context.Background(), strings.Repeat("x", aiMaxInputRunes+1)); err == nil {
		t.Fatal("oversized text should not call API")
	}
}

func TestAIClassifierRejectsAPIAndMalformedResponses(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "rate limit", status: http.StatusTooManyRequests, body: `{"error":"rate limit"}`},
		{name: "incomplete", status: http.StatusOK, body: `{"status":"incomplete"}`},
		{name: "unknown intent", status: http.StatusOK, body: `{"status":"completed","output":[{"content":[{"type":"output_text","text":"{\"intent\":\"send_money\"}"}]}]}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			classifier := &aiClassifier{key: "test-key", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
			if _, err := classifier.classify(context.Background(), "tolong cek"); err == nil {
				t.Fatal("API error or unusable output should trigger local fallback")
			}
		})
	}
}

func TestAIKeyFilePermissions(t *testing.T) {
	t.Setenv("WAGW_AI_ENABLED", "true")
	dataDir := t.TempDir()
	keyPath := filepath.Join(dataDir, "openai_api_key")
	if err := os.WriteFile(keyPath, []byte("test-key"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := loadAIClassifier(dataDir); got != nil {
		t.Fatal("insecure key file must not enable AI")
	}
	if err := os.Chmod(keyPath, 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadAIClassifier(dataDir); got == nil {
		t.Fatal("private key file should enable AI")
	}
}

func TestAIRequestBudgetPersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	ctx := context.Background()
	store, err := openStateStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Date(2026, 11, 7, 10, 0, 0, 0, gatewayTimezone)
	for i := 0; i < 2; i++ {
		allowed, claimErr := store.claimAIRequest(ctx, today, 2)
		if claimErr != nil || !allowed {
			t.Fatalf("claim %d = %v, %v", i, allowed, claimErr)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openStateStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	allowed, err := store.claimAIRequest(ctx, today, 2)
	if err != nil || allowed {
		t.Fatalf("cap after restart = %v, %v; want false", allowed, err)
	}
	allowed, err = store.claimAIRequest(ctx, today.Add(24*time.Hour), 2)
	if err != nil || !allowed {
		t.Fatalf("next day = %v, %v; want true", allowed, err)
	}
}
