# Auto-status network retry bugfix

## Problem

Auto-status uses one 90-second context for download, upload, send, and state persistence. A large video on a slow or changing Android network can therefore fail during the WhatsApp CDN download with `context deadline exceeded`. The source ID is not marked posted, but automatic processing does not try it again. The video test command is intentionally rejected with HTTP 409 while auto-status is enabled, and its plain-text error is currently piped into `jq`, producing a misleading parse error.

## Required behavior

- The automatic publisher gets up to 5 minutes per attempt for media download, upload, send, and state persistence.
- When an automatic attempt fails before the WhatsApp Status send, specifically during download or upload, retry it up to three times after 30, 60, and 120 seconds.
- The initial attempt uses `WAGW_STATUS_CAPTION`. A subsequent automatic attempt uses `WAGW_STATUS_RETRY_CAPTION`.
- Do not automatically retry an ambiguous send failure or a post-send state failure, because WhatsApp might already have accepted the Status and another send could duplicate it.
- Do not mark a message posted until the Status send succeeds. A successful retry uses the existing posted marker and cleanup behavior.
- Only one automatic retry sequence may run for a source message ID.
- Status failure logs must not print WhatsApp CDN URLs or their `auth`/`token` query values. Keep a safe timeout, DNS, or network classification for diagnosis.
- `yogiwa test-video-group` remains prohibited while `WAGW_AUTO_STATUS=true`, but the CLI must show the API explanation without the expected curl HTTP-22 diagnostic or feeding non-JSON text to `jq`.
- `yogiwa retry-video-group` provides explicit recovery for the earliest cached, unposted configured-group video observed on the current Makassar day. It requires `WAGW_AUTO_STATUS=false`, makes one attempt with `WAGW_STATUS_RETRY_CAPTION`, and preserves the cached reference on failure.

## Acceptance criteria

| Scenario | Expected result |
| --- | --- |
| Initial download or upload fails, next attempt succeeds | One Status is sent with the retry caption and the source ID is marked posted |
| All download/upload attempts fail | Four attempts total; no posted marker is written |
| Send returns an error | No automatic retry, because delivery acceptance is uncertain |
| State persistence fails after send | No automatic retry; log the failure and preserve the existing duplicate-risk semantics |
| The same source event is observed while retrying | No second retry sequence starts |
| A WhatsApp CDN request error contains an authenticated URL | Log only a safe error summary; do not expose the URL or query values |
| `test-video-group` is called while auto-status is enabled | HTTP 409 explanation is displayed; no curl-22 or `jq` parse noise |
| A previously failed video is still cached today | With auto-status disabled, `retry-video-group` posts it once using the retry caption |
| Image succeeds on its initial attempt | Existing image behavior and the normal caption remain unchanged |

## Existing contracts to preserve

Preserve non-root Termux operation, localhost token authentication, offline HTTP availability, persistent WhatsApp session/state, one initial DM auto-reply per sender per Makassar day, exact group allowlisting, policy veto and manual override behavior, image/video deduplication, and error-only quick-reply text fallback.

## Verification boundary

Unit tests can verify retry classification, attempt sequencing, caption choice, and duplicate suppression helpers. Android testing is still required to prove that a 19 MB video downloads after a network change and that the resulting Status renders and plays on a recipient device.
