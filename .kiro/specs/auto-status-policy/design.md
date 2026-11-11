# Design

Use a deterministic Indonesian phrase policy in `status_policy.go`. Normalize case/punctuation and evaluate explicit no-post phrases before internal-only phrases; permit broader-publication exceptions for the latter. Keep the dictionary in source so it is versioned and tested.

The incoming worker registers eligible images in a bounded, mutex-protected pending map and starts a timer without blocking DM handling. Caption vetoes are persisted immediately. A later group text can veto one pending image using quoted stanza ID, or an unambiguous single pending image from the same sender. Timer expiry removes the image from pending and calls the existing image publisher. Synchronize publishing and manual override so one ID cannot be sent twice concurrently.

Persist skipped image protobuf bytes, source group JID, reason, and timestamp in `state.db`; store only policy-skipped images. The token-protected `POST /api/post-previous` queries the newest skipped/unposted entry, checks group/config/online state, reuses image download/upload/send, then records the posted marker and removes stored media bytes. On restart, pending images are lost and therefore not automatically posted; the skip archive survives. Failed sends keep the archived candidate.

`scripts/wagw` exposes `yogiwa post_previous` (with `post-previous` alias). No `yogiaw` executable exists today; README documents the actual command. Config example exposes delay. Tests cover policy phrases, association, state persistence, and API conditions. Recipient-device verification remains necessary for actual Status visibility.
