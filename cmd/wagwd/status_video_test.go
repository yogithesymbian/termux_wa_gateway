package main

import (
	"testing"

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
