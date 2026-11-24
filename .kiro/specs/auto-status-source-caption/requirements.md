# Auto-status source caption requirements

## Goal

Include the caption typed by the source-group sender in an automatically or manually published image/video Status, after the configured gateway caption.

## Behavior

- For supported group image/video media with a nonblank source caption, the outgoing Status caption SHALL be `configured caption`, one newline, then the source caption.
- The initial automatic attempt, manual `post_previous`, and `test-video-group` SHALL use `WAGW_STATUS_CAPTION` as the configured caption. Automatic retry and `retry-video-group` SHALL use `WAGW_STATUS_RETRY_CAPTION`.
- Leading and trailing whitespace around both parts SHALL be removed before composition. Internal line breaks in the sender's caption SHALL remain intact.
- If only one part is nonblank, the outgoing Status SHALL contain only that part, without an added blank line. If both are blank, the caption SHALL be empty.
- The sender's source caption SHALL still be evaluated by the existing prohibition/internal-only policy before publication. This feature does not allow a vetoed media item to bypass the policy.
- The gateway SHALL not log the sender's caption or add new persisted caption data beyond the source message already retained by existing status features.
- A successful WhatsApp send response SHALL not be described as proof that the combined caption rendered on recipient devices.

## Acceptance criteria

| Configured caption | Source caption | Expected outgoing caption |
| --- | --- | --- |
| `Dibagikan otomatis` | `Promo sampai Jumat` | `Dibagikan otomatis\nPromo sampai Jumat` |
| `Dibagikan otomatis` | blank | `Dibagikan otomatis` |
| blank | `Promo sampai Jumat` | `Promo sampai Jumat` |
| retry caption | multiline source text | Retry caption, one newline, then the preserved multiline text |
| any value | `jangan diposting` | Skip under the existing policy; do not publish automatically |

## Existing contracts

Preserve non-root Termux operation, localhost token authentication, offline HTTP availability, persistent session/state, one initial DM auto-reply per sender per Makassar day, exact group allowlisting, policy delay and veto behavior, image/video deduplication, safe network retry boundaries, and error-only quick-reply text fallback.

## Verification boundary

Unit tests can verify deterministic caption composition. A recipient-device check is still required to confirm WhatsApp visibly renders the combined caption with the expected line break.
