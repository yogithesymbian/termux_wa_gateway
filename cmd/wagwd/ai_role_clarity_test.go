package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const joinQuestion = "Hallo Mas Yogi, mau tanya perihal ini jdinya mas bisa join asap or one month?"

func TestEchoedDetailedQuestionGuard(t *testing.T) {
	bad := "Halo! Maksudnya soal bergabung ini, saya bisa join ASAP atau satu bulan lagi, ya?"
	if !echoedDetailedQuestion(joinQuestion, bad) {
		t.Fatal("reported bad reply must be rejected")
	}
	good := "Halo, pertanyaan soal kapan saya bisa bergabung sudah saya terima. Kepastiannya perlu saya konfirmasi sendiri."
	if echoedDetailedQuestion(joinQuestion, good) {
		t.Fatal("safe acknowledgement must pass")
	}
	if echoedDetailedQuestion("Halo", "Halo, boleh jelaskan maksudmu?") {
		t.Fatal("brief opening may request details")
	}
}

func TestGeneratedEchoFallsBackToLocal(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"status":"completed","model":"gpt-6-luna","output":[{"content":[{"type":"output_text","text":"Halo! Maksudnya soal bergabung ini, saya bisa join ASAP atau satu bulan lagi, ya?"}]}]}`)
	}))
	defer server.Close()
	ai := &aiClassifier{key: "test", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
	if draft, _, err := ai.generateReply(context.Background(), joinQuestion, ""); err == nil || draft != "" {
		t.Fatalf("echoed draft = %q, err=%v", draft, err)
	}
	if requests.Load() != 2 {
		t.Fatalf("repair attempts = %d, want 2", requests.Load())
	}
	fallback, _, _ := autoReplyFor(joinQuestion)
	if !strings.Contains(fallback, "pertanyaanmu sudah masuk") {
		t.Fatalf("unexpected local fallback: %q", fallback)
	}
}

func TestGeneratedReplyRepairsRoleConfusion(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if count == 1 {
			_, _ = fmt.Fprint(w, `{"status":"completed","model":"gpt-6-luna","service_tier":"default","output":[{"content":[{"type":"output_text","text":"Maksudnya saya bisa join ASAP atau sebulan lagi, ya?"}]}],"usage":{"input_tokens":100,"output_tokens":20,"total_tokens":120}}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"status":"completed","model":"gpt-6-luna","service_tier":"default","output":[{"content":[{"type":"output_text","text":"Halo, pertanyaan soal kapan saya bisa bergabung sudah saya terima. Kepastiannya perlu saya konfirmasi sendiri."}]}],"usage":{"input_tokens":130,"output_tokens":25,"total_tokens":155}}`)
	}))
	defer server.Close()
	ai := &aiClassifier{key: "test", model: "gpt-6-luna", endpoint: server.URL, client: server.Client()}
	draft, usage, err := ai.generateReply(context.Background(), joinQuestion, "")
	if err != nil || requests.Load() != 2 || !strings.Contains(draft, "kapan saya bisa bergabung") {
		t.Fatalf("repair = %q, calls=%d, err=%v", draft, requests.Load(), err)
	}
	if usage.Usage == nil || usage.Usage.InputTokens != 230 || usage.Usage.OutputTokens != 45 {
		t.Fatalf("combined usage = %+v", usage.Usage)
	}
	if !strings.Contains(formatAIReply(draft, usage), "275 token") {
		t.Fatal("combined receipt missing")
	}
}
