# AI replies to private image captions

## Observed behavior

The DM router extracts an image caption for local keyword selection, but `plainDMText` excludes captions from the AI path. A private image with a caption such as a question about stock therefore receives the generic local text even when AI is enabled.

## Acceptance criteria

- On the first eligible private DM of the Makassar day, a nonblank image caption may enter the same bounded AI reply path as plain DM text. Only caption text is sent to OpenAI; image bytes, thumbnails, media URLs/keys, and chat history are not sent.
- The AI is told that an image is attached but unavailable to it. It can acknowledge the caption's topic, but must not claim to have read or verified facts visible only in the image. For a caption asking about stock in a screenshot, it should acknowledge that stock question and leave actual verification to Yogi.
- Blank image captions keep existing local behavior in this change. Group images remain on the separate auto-status path. Video/document captions remain on their existing path.
- AI disabled, over budget, timed out, or invalid output uses the existing local reply chosen from the caption. The once-per-day DM gate, exclusions, signature/usage receipt, button behavior, localhost token, and status allowlist remain intact.
- `yogiwa reset-replies all` remains the explicit CLI for clearing daily reply and AI budget state for testing; it must not erase session or status history.

Acceptance example: an image caption asking whether a named item can be ordered is routed to AI as caption text when eligible; a draft saying `Saya sudah cek tabel, stok tersedia` is invalid because the image has not been inspected.
