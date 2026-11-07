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

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestDMExclusionsPhoneAndLID(t *testing.T) {
	phones, err := parseExcludedPhones("+628111111111, 628222222222")
	if err != nil || len(phones) != 2 {
		t.Fatalf("parse exclusions: %v, %v", phones, err)
	}
	for _, raw := range []string{"628111111111,", "08123456789", "abc", "628111111111;628222222222"} {
		if _, err := parseExcludedPhones(raw); err == nil {
			t.Errorf("expected invalid config for %q", raw)
		}
	}
	g := &gateway{excludedPhones: phones}
	excluded := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{Sender: types.NewJID("628111111111", types.DefaultUserServer)}}}
	if !g.skipExcludedDM(excluded) {
		t.Fatal("listed PN should be excluded")
	}
	lidWithAlt := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{
		Sender:    types.NewJID("12345", types.HiddenUserServer),
		SenderAlt: types.NewJID("628222222222", types.DefaultUserServer),
	}}}
	if !g.skipExcludedDM(lidWithAlt) {
		t.Fatal("listed SenderAlt PN should be excluded")
	}
	lidKnownOther := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{
		Sender:    types.NewJID("12345", types.HiddenUserServer),
		SenderAlt: types.NewJID("628999999999", types.DefaultUserServer),
	}}}
	if g.skipExcludedDM(lidKnownOther) {
		t.Fatal("other known PN should remain eligible")
	}
	lidUnknown := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{Sender: types.NewJID("12345", types.HiddenUserServer)}}}
	if !g.skipExcludedDM(lidUnknown) {
		t.Fatal("unknown LID must fail closed")
	}
	g.exclusionInvalid = true
	if !g.skipExcludedDM(lidKnownOther) {
		t.Fatal("invalid config must suppress auto replies")
	}
}

func TestResetRepliesPreservesStatusAndSessionState(t *testing.T) {
	ctx := context.Background()
	store, err := openStateStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now()
	if err := store.markReplied(ctx, "sender", now); err != nil {
		t.Fatal(err)
	}
	if err := store.markButtonFollowup(ctx, "sender", now); err != nil {
		t.Fatal(err)
	}
	if err := store.recordQuickReply(ctx, "outgoing", "sender", now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.claimAIRequest(ctx, now, 20); err != nil {
		t.Fatal(err)
	}
	if err := store.markStatusPosted(ctx, "status-image", "group@g.us", now); err != nil {
		t.Fatal(err)
	}
	g := &gateway{state: store, token: "private-token"}
	unauthorized := httptest.NewRecorder()
	g.auth(g.resetReplies)(unauthorized, httptest.NewRequest(http.MethodPost, "/api/reset-replies", strings.NewReader(`{"scope":"all"}`)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized reset = %d", unauthorized.Code)
	}
	bad := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/reset-replies", strings.NewReader(`{"scope":"session"}`))
	req.Header.Set("Authorization", "Bearer private-token")
	g.auth(g.resetReplies)(bad, req)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("unsafe scope = %d", bad.Code)
	}
	good := httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/reset-replies", strings.NewReader(`{"scope":"all"}`))
	req.Header.Set("Authorization", "Bearer private-token")
	g.auth(g.resetReplies)(good, req)
	if good.Code != http.StatusOK {
		t.Fatalf("reset = %d: %s", good.Code, good.Body.String())
	}
	var result struct {
		Cleared          map[string]int64 `json:"cleared"`
		SessionPreserved bool             `json:"session_preserved"`
	}
	if err := json.Unmarshal(good.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Cleared) != 4 || !result.SessionPreserved {
		t.Fatalf("unexpected reset result: %+v", result)
	}
	used, err := store.repliedOn(ctx, "sender", now)
	if err != nil || used {
		t.Fatalf("daily marker remains: %v, %v", used, err)
	}
	used, err = store.buttonFollowedUp(ctx, "sender", now)
	if err != nil || used {
		t.Fatalf("button marker remains: %v, %v", used, err)
	}
	known, err := store.sentQuickReplyTo(ctx, "outgoing", "sender")
	if err != nil || known {
		t.Fatalf("quick-reply ID remains: %v, %v", known, err)
	}
	posted, err := store.statusPosted(ctx, "status-image")
	if err != nil || !posted {
		t.Fatalf("Status deduplication was lost: %v, %v", posted, err)
	}
	allowed, err := store.claimAIRequest(ctx, now, 1)
	if err != nil || !allowed {
		t.Fatalf("AI daily cap did not reset: %v, %v", allowed, err)
	}
}
