package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyReplyState(t *testing.T) {
	ctx := context.Background()
	store, err := openStateStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	sender := "628123@s.whatsapp.net"
	first := time.Date(2026, 11, 6, 23, 59, 0, 0, gatewayTimezone)
	nextDay := first.Add(2 * time.Minute)

	if replied, err := store.repliedOn(ctx, sender, first); err != nil || replied {
		t.Fatalf("fresh state = %v, %v; want false, nil", replied, err)
	}
	if err = store.markReplied(ctx, sender, first); err != nil {
		t.Fatal(err)
	}
	if replied, err := store.repliedOn(ctx, sender, first); err != nil || !replied {
		t.Fatalf("same day = %v, %v; want true, nil", replied, err)
	}
	if replied, err := store.repliedOn(ctx, sender, nextDay); err != nil || replied {
		t.Fatalf("next day = %v, %v; want false, nil", replied, err)
	}
}

func TestPostedStatusState(t *testing.T) {
	ctx := context.Background()
	store, err := openStateStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	const messageID = "3EB0ABC123"
	if posted, err := store.statusPosted(ctx, messageID); err != nil || posted {
		t.Fatalf("fresh status = %v, %v; want false, nil", posted, err)
	}
	if err = store.markStatusPosted(ctx, messageID, "123@g.us", time.Now()); err != nil {
		t.Fatal(err)
	}
	if posted, err := store.statusPosted(ctx, messageID); err != nil || !posted {
		t.Fatalf("saved status = %v, %v; want true, nil", posted, err)
	}
}

func TestObservedStatusVideoSelectsEarliestCurrentDay(t *testing.T) {
	ctx := context.Background()
	store, err := openStateStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	group := "123@g.us"
	now := time.Date(2026, 11, 12, 10, 0, 0, 0, gatewayTimezone)
	if err := store.saveObservedStatusVideo(ctx, observedStatusVideo{messageID: "yesterday", groupJID: group, message: []byte("old")}, now.AddDate(0, 0, -1)); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"first", "second"} {
		if err := store.saveObservedStatusVideo(ctx, observedStatusVideo{messageID: id, groupJID: group, message: []byte(id)}, now.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	item, found, err := store.earliestObservedStatusVideo(ctx, group, now)
	if err != nil || !found || item.messageID != "first" {
		t.Fatalf("earliest = %+v, %v, %v", item, found, err)
	}
	if err := store.markStatusPosted(ctx, "first", group, now); err != nil {
		t.Fatal(err)
	}
	item, found, err = store.earliestObservedStatusVideo(ctx, group, now)
	if err != nil || !found || item.messageID != "second" {
		t.Fatalf("next = %+v, %v, %v", item, found, err)
	}
}

func TestSkippedStatusImageSchemaMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE skipped_status_images (
		message_id TEXT PRIMARY KEY, group_jid TEXT NOT NULL, image_message BLOB NOT NULL,
		reason TEXT NOT NULL, skipped_at TEXT NOT NULL
	); INSERT INTO skipped_status_images VALUES ('old-image', '123@g.us', X'01', 'internal_only', '2026-11-12T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := openStateStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	item, found, err := store.latestSkippedStatus(ctx, "123@g.us")
	if err != nil || !found || item.messageID != "old-image" || item.mediaType != statusMediaImage {
		t.Fatalf("migrated item = %+v, %v, %v", item, found, err)
	}
}
