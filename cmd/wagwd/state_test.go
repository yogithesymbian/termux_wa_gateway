package main

import (
	"context"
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
