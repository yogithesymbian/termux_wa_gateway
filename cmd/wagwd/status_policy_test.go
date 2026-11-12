package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestStatusPolicyReason(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", ""},
		{"Mohon membagikan jadwal melalui akun media sosial pribadi masing-masing.", ""},
		{"Mohon jangan diposting di status WA", "explicit_prohibition"},
		{"Tidak untuk dibagikan ke publik", "explicit_prohibition"},
		{"Mohon disebarluaskan flyer ini ke unit kerja masing-masing", "internal_only"},
		{"Cukup sebarkan ke unit kerja masing-masing", "internal_only"},
		{"Jangan hanya dibagikan ke unit, posting juga di status pribadi", ""},
		{"Bagikan ke unit masing-masing dan melalui media sosial pribadi", ""},
		{"Jangan hanya ke unit, tetapi jangan diposting di status", "explicit_prohibition"},
		{"Yuk dukung tim badminton Restu Ibu", ""},
	}
	for _, tc := range cases {
		if got := statusPolicyReason(tc.text); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestSkippedStatusPersistsAndLatestUnposted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	store, err := openStateStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Now()
	for i, id := range []string{"first", "second"} {
		if err := store.saveSkippedStatus(ctx, skippedStatusMedia{messageID: id, groupJID: "123@g.us", message: []byte{byte(i + 1)}, mediaType: statusMediaImage, reason: "internal_only"}, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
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
	if skipped, err := store.statusSkipped(ctx, "second"); err != nil || !skipped {
		t.Fatalf("skipped marker = %v, %v", skipped, err)
	}
	item, found, err := store.latestSkippedStatus(ctx, "123@g.us")
	if err != nil || !found || item.messageID != "second" {
		t.Fatalf("latest = %+v, %v, %v", item, found, err)
	}
	if err := store.markStatusPosted(ctx, "second", "123@g.us", now); err != nil {
		t.Fatal(err)
	}
	item, found, err = store.latestSkippedStatus(ctx, "123@g.us")
	if err != nil || !found || item.messageID != "first" {
		t.Fatalf("next = %+v, %v, %v", item, found, err)
	}
}
