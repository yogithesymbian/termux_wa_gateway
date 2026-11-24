# Auto-status source caption design

## Approach

Add a pure `composeStatusCaption` helper beside the existing media-caption classifier. It trims the configured attempt caption and the source `ImageMessage.Caption` or `VideoMessage.Caption`, then joins two nonblank values with exactly one `\n`.

Keep `publishStatusMedia`'s existing `caption` parameter: it represents the configured caption selected for that attempt. Immediately before constructing the outgoing protobuf, combine it with `statusMediaCaption(message)`. This single composition point covers:

- normal automatic image/video publication;
- automatic network retries with the retry caption;
- policy-skipped manual publication;
- cached video test and recovery commands.

Policy evaluation remains earlier in the queue and continues to inspect the unmodified source caption. No datastore, API, configuration, or dependency change is needed.

## Files

- `cmd/wagwd/status_queue.go`: pure caption-composition helper.
- `cmd/wagwd/autoreply.go`: apply the composed caption to outgoing image/video messages.
- `cmd/wagwd/status_video_test.go`: composition coverage for image, video, blank, whitespace, multiline, and retry cases.
- `termux/config.env.example`, `README.md`, and gateway baseline: document the implemented behavior.

## Compatibility and rollback

Source media without a caption is byte-for-byte equivalent at the caption level to existing behavior. The change adds no migration. Rolling back restores configured-caption-only publication. WhatsApp caption-size or rendering limits remain transport/client behavior; a failed send is handled by the existing marker and retry rules.
