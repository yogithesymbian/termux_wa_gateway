# Auto-status video requirements

## Goal

Extend the existing exact-group auto-status automation from images to ordinary WhatsApp video messages. Image behavior remains unchanged. This spec is documentation only until its implementation tasks are completed.

## Behavior

- When `WAGW_AUTO_STATUS=true`, a new live `VideoMessage` from the exact configured `WAGW_STATUS_GROUP_JID` is eligible for WhatsApp Status under the same rules as an image.
- Videos from another group, history events, automation-disabled periods, already posted message IDs, and non-video attachments remain excluded. Video notes/PTV and animated GIF-style video are out of scope unless device testing proves they arrive and render as an ordinary supported video Status.
- The video caption is evaluated by the existing auto-status policy. An explicit prohibition or internal-only restriction skips it immediately. Otherwise the video waits `WAGW_STATUS_POLICY_DELAY_SECONDS` (current default 3 seconds) for an associated text instruction.
- A text instruction associates with a pending video by quoted message ID, or by the existing unambiguous rule: the same sender has exactly one pending status-media item. Pending images and videos participate in the same ambiguity check.
- After the delay, the gateway downloads the source video, uploads it as WhatsApp video media, and sends a `VideoMessage` to the Status broadcast using `WAGW_STATUS_CAPTION`. It does not transcode, trim, resize, or invoke FFmpeg.
- The outgoing Status preserves the source video's applicable transport metadata, including MIME type, duration, dimensions, and thumbnail when present. Missing MIME type defaults to `video/mp4`.
- A source message ID is recorded as posted only after the Status send succeeds. Download, upload, timeout, unsupported-media, or send failure does not create the posted marker. The failure is logged without media bytes, captions, phone numbers, or tokens.
- Policy-skipped videos persist locally alongside skipped images. `yogiwa post_previous` selects the newest eligible skipped media item, regardless of whether it is an image or video, and publishes it using the correct media type. A failed manual send remains available for retry.
- Existing policy-skipped image records remain usable after upgrade. No session, posted-status marker, or DM state is discarded.
- Every ordinary video observed live in the configured group is cached locally with its source protobuf and Makassar calendar day, even while automatic posting is disabled. History events and videos from other groups are not cached.
- `yogiwa test-video-group` publishes the earliest cached, not-yet-posted video observed on the current Makassar day. It requires a configured group, an active WhatsApp connection, and `WAGW_AUTO_STATUS=false` so it cannot race with or bypass the automatic policy queue.
- The test command uses the production video publisher and deduplication. It never reposts an ID already marked successful. Success removes its cached test copy; failure retains it for retry.
- A video received before the upgraded daemon observed it cannot be recovered from WhatsApp history by this feature. To test such a video, the operator must forward or resend it to the configured group after upgrading.

## Existing contracts

Preserve Termux without root, localhost token authentication, offline HTTP availability, persistent session/state, one initial DM auto-reply per sender per Makassar day, the exact group allowlist, the existing image path, policy precedence and association behavior, and error-only quick-reply text fallback.

## Acceptance criteria

| Scenario | Expected result |
| --- | --- |
| Ordinary group video, no caption or associated instruction | Publish after the configured delay as a video Status |
| Video caption says `jangan diposting` | Skip immediately and retain it for manual override |
| Same sender has one pending video and sends `cukup untuk internal` within the delay | Skip the video |
| Same sender has a pending image and video, then sends an unquoted veto | Ambiguous; neither item is vetoed and both default to post |
| Text replies to a pending video's stanza ID with a veto | Skip only that video |
| Video is from another group, history, or while automation is disabled | Ignore it and do not archive it for manual override |
| Download/upload/send fails | Do not mark posted; retain an archived manual candidate when applicable |
| Newest skipped item is a video | `yogiwa post_previous` sends video and marks the same source ID posted on success |
| Existing skipped image predates the upgrade | It remains selectable and posts as an image |
| Auto-status is disabled, but a configured-group video arrives live | Cache it without automatically posting it |
| Two videos arrive today while auto-status is disabled | `yogiwa test-video-group` posts the earliest unposted one |
| Test command is called while auto-status is enabled | Reject it and leave automatic policy handling in control |
| Requested test video was received before this version ran | Report that no cached video is available; do not claim to fetch group history |

## Verification boundary

Unit tests can verify routing, policy association, persistence compatibility, media-type selection, and success/failure markers. Android device testing must verify receipt of a real group video and visible playback of the resulting Status. A successful WhatsApp send response alone is not proof that the Status renders or plays for recipients.
