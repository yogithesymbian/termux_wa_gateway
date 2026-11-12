# Auto-status video design

## Approach

Generalize the current image-specific status queue and publisher into a media-aware path supporting `ImageMessage` and ordinary `VideoMessage`. Keep one pending map and the existing mutexes so policy association and publish serialization operate across both media types. Do not add a second event worker or datastore.

`handleIncomingMessage` in `cmd/wagwd/autoreply.go` will route either supported media type from a group to the generalized queue. A small classifier will return `image`, `video`, or unsupported and expose the relevant caption. The current exact-group, live-event, enabled, posted, and skipped checks remain before an item enters the queue.

On timer expiry or manual override, a generalized publisher will:

1. Recheck the source message ID against `posted_status_messages` while holding the existing publish lock.
2. Download the original message through whatsmeow.
3. Upload with `whatsmeow.MediaImage` or `whatsmeow.MediaVideo` according to the classified protobuf message.
4. Construct an outgoing `ImageMessage` or `VideoMessage` with the uploaded encryption fields, configured Status caption, MIME fallback, and applicable source dimensions/duration/thumbnail.
5. Send to `types.StatusBroadcastJID`, then persist the posted marker and remove any skipped-media record.

No transcoding dependency is introduced. WhatsApp/whatsmeow remains responsible for accepting the source encoding and size. A rejection is a normal send failure, not a reason to mark the source as posted or silently fall back to another media form.

## Policy queue and association

Rename image-specific in-memory types and helpers to status-media names. The pending item continues to hold the complete `waE2E.Message`, source ID, group, sender, and timer. The association algorithm searches the single map, which deliberately makes one pending image plus one pending video from the same sender ambiguous for unquoted text. A quoted stanza ID remains exact.

The existing deterministic phrase policy is unchanged. Caption evaluation reads from the selected image or video message. Log messages identify only media type, group JID, and message ID; they do not print captions or media content.

## Persistence and compatibility

Keep `posted_status_messages` unchanged because it is already media-neutral.

For skipped media, migrate the existing `skipped_status_images` data without losing rows. The implementation should prefer a low-risk compatible migration: add a non-null `media_type` column with default `image`, continue storing the complete protobuf message blob, and rename Go types/helpers to media-neutral names. The physical table and blob column may retain their legacy names to avoid a destructive table rename. New video rows store `media_type='video'`; existing rows resolve to `image` through the default.

At read time, validate that the stored protobuf contains the media type declared by the row. Invalid or unsupported records produce a local API error and are not deleted. A successful publish deletes the skipped record exactly as today.

The `POST /api/post-previous` route and `yogiwa post_previous` command remain stable. Human-readable errors and README wording change from “image” to “media”; successful JSON may add a `media_type` field while retaining `ok`, `id`, and `reason`.

Add an `observed_status_videos` table containing source message ID, exact group JID, serialized message, Makassar `local_day`, and observation timestamp. Live ordinary videos are saved before the auto-status enabled check, but only when the configured group JID is non-empty and exactly matches. Saving a video also prunes cached test rows older than seven Makassar days; posted markers remain untouched.

`POST /api/test-video-group` requires auto-status to be disabled, selects the earliest cached video for the current Makassar day whose ID has no posted marker, validates the stored protobuf, and calls the same publisher used by automation. The CLI exposes it as `yogiwa test-video-group`. It deliberately does not request chat history: whatsmeow events do not provide a durable historical message store here, and a message ID alone lacks the media key/direct-path data needed to download a prior video.

## Files expected to change during implementation

- `cmd/wagwd/autoreply.go`: group routing and generalized publisher.
- `cmd/wagwd/status_queue.go`: media-aware pending queue, policy association, archive, and manual override.
- `cmd/wagwd/state.go`: compatible media-type persistence migration and neutral helper names.
- `cmd/wagwd/main.go` and `scripts/wagw`: authenticated video-test endpoint and CLI command.
- `cmd/wagwd/*_test.go`: routing, policy ambiguity, publisher construction, migration, and manual override coverage.
- `.kiro/specs/gateway-baseline/requirements.md` and `design.md`: record the implemented extension to R6.
- `README.md`: document image/video eligibility, failures, manual override, and device verification.

No new configuration variable, external binary, or Go dependency is required. One authenticated localhost route and CLI command are added for device testing.

## Risks and rollback

- WhatsApp may accept a send while recipient clients fail to render or play the video; device verification is mandatory.
- Source codecs, duration, or size may be unacceptable for Status without transcoding. The first implementation reports the failure and preserves retry state rather than silently altering media.
- Generalizing the queue can regress image policy association. Mixed image/video tests and the existing image tests must run before release.
- The additive SQLite column is backward-compatible with the new binary and preserves prior rows. Rolling back to an older binary leaves the extra column unused.
