package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func TestStatusMediaTypeAndCaption(t *testing.T) {
	image := &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("image caption")}}
	video := &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: proto.String("video caption")}}
	gif := &waE2E.Message{VideoMessage: &waE2E.VideoMessage{GifPlayback: proto.Bool(true)}}
	viewOnce := &waE2E.Message{VideoMessage: &waE2E.VideoMessage{ViewOnce: proto.Bool(true)}}

	if got := statusMediaTypeOf(image); got != statusMediaImage || statusMediaCaption(image) != "image caption" {
		t.Fatalf("image classification = %q, %q", got, statusMediaCaption(image))
	}
	if got := statusMediaTypeOf(video); got != statusMediaVideo || statusMediaCaption(video) != "video caption" {
		t.Fatalf("video classification = %q, %q", got, statusMediaCaption(video))
	}
	if got := statusMediaTypeOf(gif); got != "" {
		t.Fatalf("gif classification = %q, want unsupported", got)
	}
	if got := statusMediaTypeOf(viewOnce); got != "" {
		t.Fatalf("view-once classification = %q, want unsupported", got)
	}
}

func TestComposeStatusCaption(t *testing.T) {
	tests := []struct {
		name       string
		configured string
		message    *waE2E.Message
		want       string
	}{
		{
			name:       "image joins with one newline",
			configured: "Dibagikan otomatis",
			message:    &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("Promo sampai Jumat")}},
			want:       "Dibagikan otomatis\nPromo sampai Jumat",
		},
		{
			name:       "video preserves internal line breaks",
			configured: "  Caption retry  ",
			message:    &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: proto.String("  Baris pertama\n\nBaris kedua  ")}},
			want:       "Caption retry\nBaris pertama\n\nBaris kedua",
		},
		{
			name:       "blank source uses configured only",
			configured: "  Dibagikan otomatis  ",
			message:    &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("  ")}},
			want:       "Dibagikan otomatis",
		},
		{
			name:       "blank configured uses source only",
			configured: "  ",
			message:    &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: proto.String(" Promo ")}},
			want:       "Promo",
		},
		{
			name:       "both blank",
			configured: "",
			message:    &waE2E.Message{ImageMessage: &waE2E.ImageMessage{}},
			want:       "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := composeStatusCaption(tt.configured, tt.message); got != tt.want {
				t.Fatalf("composeStatusCaption() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRetryVideoGroupRequiresAutoStatusDisabled(t *testing.T) {
	g := &gateway{autoStatus: true}
	recorder := httptest.NewRecorder()
	g.retryVideoGroup(recorder, httptest.NewRequest(http.MethodPost, "/api/retry-video-group", nil))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusConflict)
	}
	if !strings.Contains(recorder.Body.String(), "disable auto-status before running the video retry") {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestStatusPublishErrorSummaryDoesNotExposeWrappedURL(t *testing.T) {
	err := fmt.Errorf("download failed: %w", &url.Error{Op: "Post", URL: "https://media.example/video?auth=secret&token=secret", Err: context.DeadlineExceeded})
	got := statusPublishErrorSummary(err)
	if got != "context deadline exceeded" {
		t.Fatalf("summary = %q", got)
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "media.example") {
		t.Fatalf("summary leaked URL: %q", got)
	}
}

func TestRunStatusPublishAttemptsUsesRetryCaption(t *testing.T) {
	var captions []string
	var waits []time.Duration
	attempts, err := runStatusPublishAttempts(func(caption string) error {
		captions = append(captions, caption)
		if len(captions) < 3 {
			return &statusPublishError{stage: statusPublishStageDownload, err: errors.New("network")}
		}
		return nil
	}, "normal", "retry", []time.Duration{time.Second, 2 * time.Second, 3 * time.Second}, func(delay time.Duration) {
		waits = append(waits, delay)
	})
	if err != nil || attempts != 3 {
		t.Fatalf("attempts = %d, err = %v", attempts, err)
	}
	wantCaptions := []string{"normal", "retry", "retry"}
	if len(captions) != len(wantCaptions) || captions[0] != wantCaptions[0] || captions[1] != wantCaptions[1] || captions[2] != wantCaptions[2] {
		t.Fatalf("captions = %v, want %v", captions, wantCaptions)
	}
	if len(waits) != 2 || waits[0] != time.Second || waits[1] != 2*time.Second {
		t.Fatalf("waits = %v", waits)
	}
}

func TestRunStatusPublishAttemptsDoesNotRetrySendError(t *testing.T) {
	calls := 0
	attempts, err := runStatusPublishAttempts(func(string) error {
		calls++
		return &statusPublishError{stage: statusPublishStageSend, err: errors.New("uncertain")}
	}, "normal", "retry", autoStatusRetryDelays, func(time.Duration) {
		t.Fatal("wait called for non-retryable send failure")
	})
	if err == nil || attempts != 1 || calls != 1 {
		t.Fatalf("attempts = %d, calls = %d, err = %v", attempts, calls, err)
	}
}

func TestStatusRetryClaimSuppressesDuplicateSequence(t *testing.T) {
	g := &gateway{}
	if !g.claimStatusRetry("message") {
		t.Fatal("first claim rejected")
	}
	if g.claimStatusRetry("message") {
		t.Fatal("duplicate claim accepted")
	}
	g.releaseStatusRetry("message")
	if !g.claimStatusRetry("message") {
		t.Fatal("claim not released")
	}
}

func TestSelectPendingStatusMediaMixedAmbiguity(t *testing.T) {
	sender := types.NewJID("6281", types.DefaultUserServer)
	other := types.NewJID("6282", types.DefaultUserServer)
	pending := map[string]*pendingStatusMedia{
		"image": {id: "image", sender: sender, message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{}}},
		"video": {id: "video", sender: sender, message: &waE2E.Message{VideoMessage: &waE2E.VideoMessage{}}},
		"other": {id: "other", sender: other, message: &waE2E.Message{VideoMessage: &waE2E.VideoMessage{}}},
	}
	if got := selectPendingStatusMedia(pending, "video", other); got == nil || got.id != "video" {
		t.Fatalf("quoted selection = %+v", got)
	}
	if got := selectPendingStatusMedia(pending, "", sender); got != nil {
		t.Fatalf("mixed unquoted selection = %+v, want ambiguous", got)
	}
	if got := selectPendingStatusMedia(pending, "", other); got == nil || got.id != "other" {
		t.Fatalf("single sender selection = %+v", got)
	}
}
