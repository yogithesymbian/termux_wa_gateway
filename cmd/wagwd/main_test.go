package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	g := &gateway{}
	rec := httptest.NewRecorder()
	g.health(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"ok\":true,\"status\":\"running\"}\n" {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAuth(t *testing.T) {
	g := &gateway{token: "secret"}
	h := g.auth(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	bad := httptest.NewRecorder()
	h(bad, httptest.NewRequest(http.MethodGet, "/", nil))
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", bad.Code)
	}

	goodReq := httptest.NewRequest(http.MethodGet, "/", nil)
	goodReq.Header.Set("Authorization", "Bearer secret")
	good := httptest.NewRecorder()
	h(good, goodReq)
	if good.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", good.Code)
	}
}
