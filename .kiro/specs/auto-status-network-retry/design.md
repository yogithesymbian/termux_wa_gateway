# Auto-status network retry design

## Approach

Split publisher failures into stages using a small wrapped error type. Download and upload failures are safe to retry because no Status send has been attempted. Send and state failures are not automatically retried because their remote outcome can be ambiguous.

The existing policy timer starts a retry-aware automatic publishing method. It claims the source message ID in an in-memory map, calls the existing publisher for the initial attempt, then waits 30, 60, and 120 seconds between retryable failures. The claim remains active for the whole sequence and is released on success, a terminal failure, or exhaustion. This prevents duplicate event delivery from starting another sequence. A service restart intentionally clears an unfinished in-memory sequence; video references remain in the existing observed-video cache, but startup will not unexpectedly publish older media.

`publishStatusMedia` accepts the caption for the current attempt and uses a configurable gateway timeout field initialized to five minutes. Manual policy override and the explicit video test continue to make one attempt per command with the normal caption. Automatic retry attempts and the explicitly named cached-video recovery command select `WAGW_STATUS_RETRY_CAPTION`.

Publisher log calls pass errors through a safe summary helper. It recognizes deadline, cancellation, URL, DNS, and generic network errors without rendering an authenticated CDN URL. Unknown error types are logged by type rather than by their potentially sensitive text.

The CLI gains a JSON-display helper that captures the API body and curl diagnostics separately. It invokes `jq` only after a successful HTTP call. On an HTTP error with a response body it prints only that server explanation and returns the curl status; transport diagnostics remain visible when there is no response body.

An authenticated `POST /api/retry-video-group` route and matching CLI command reuse the current-day observed-video lookup and production publisher. Like `test-video-group`, it requires auto-status to be disabled. The only semantic difference is selecting the retry caption, which gives the operator a safe recovery path for a failure that happened before this version installed its automatic timer.

## Configuration

- `WAGW_STATUS_CAPTION`, default: `Dibagikan otomatis melalui YogiWaGateway.`
- `WAGW_STATUS_RETRY_CAPTION`, default: `Berhasil diposting setelah percobaan ulang karena kendala jaringan — YogiWaGateway.`

An existing private config is preserved by the installer, so upgraded installations keep their old normal caption until the operator edits `~/.wagw/config.env`. The new retry caption uses its default when absent.

## Files

- `cmd/wagwd/main.go`: configuration, retry state, and explicit retry route.
- `cmd/wagwd/autoreply.go`: staged publisher errors and retry orchestration.
- `cmd/wagwd/status_queue.go`: route automatic timer expiry through retry orchestration.
- `cmd/wagwd/*_test.go`: retry helper and caption tests.
- `scripts/wagw`: explicit video-retry command and no parsing of failed text responses as JSON.
- `termux/config.env.example`, `README.md`, and gateway baseline: document the behavior.

## Rollback and risk

Rollback needs no database migration. Retrying increases bandwidth use after a pre-send network failure. Refusing automatic retries after send is deliberate: it favors avoiding duplicate public Status posts over recovering an uncertain send response.
