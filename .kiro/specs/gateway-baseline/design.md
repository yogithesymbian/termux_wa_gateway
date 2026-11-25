# Gateway baseline design

This is an implementation map for commit `f73de4c`, not a proposal to rewrite the gateway. Requirement IDs refer to `requirements.md`.

Later behavior is specified in `.kiro/specs/ai-conversational-replies/` and `.kiro/specs/dm-exclusions-and-test-reset/`; they add AI-written replies, persisted button provenance, daily button follow-up, preview, private exclusions, and scoped reply-state reset beyond the R5 snapshot below.

`.kiro/specs/auto-status-policy/` later changes R6 routing: eligible group images wait for a configurable instruction window; policy-skipped image metadata is kept in local state for manual `post_previous`.

`.kiro/specs/ai-image-caption-replies/` later lets the DM AI path use a nonblank private image caption as text input. The model does not receive image content.

`.kiro/specs/ai-response-storage/` later changes both AI request constructors to `store:true`, allowing response objects to be retained in the OpenAI project without adding raw prompts or response bodies to local gateway logs.

`.kiro/specs/auto-status-video/` later generalizes the image Status queue and publisher to ordinary videos and adds a cache-backed `test-video-group` flow. The baseline R6 description below remains the earlier image-only snapshot.

`.kiro/specs/auto-status-network-retry/` later adds a five-minute per-attempt media timeout and an in-memory automatic retry sequence for safe pre-send download/upload failures. Retry attempts use `WAGW_STATUS_RETRY_CAPTION`; ambiguous send and post-send state failures remain single-attempt. A guarded `retry-video-group` command recovers a current-day cached video with the retry caption while auto-status is disabled.

`.kiro/specs/auto-status-source-caption/` later composes the selected configured attempt caption with the source media caption at the common publisher, separated by one newline. The earlier policy queue continues to evaluate the source caption before publication.

## Runtime topology

```mermaid
flowchart LR
  Operator[Termux user] --> CLI[yogiwa CLI]
  CLI -->|Bearer token| API[Local HTTP API :21465]
  Boot[Termux:Boot] --> Runit[runit service wagw]
  Runit --> Daemon[wagwd]
  Daemon --> API
  Daemon --> WA[WhatsApp via whatsmeow]
  WA --> Queue[64-slot event queue]
  Queue --> Worker[Single incoming worker]
  WA --> Session[(session.db)]
  Worker --> State[(state.db)]
  Runit --> Logs[svlogd logs]
```

The service runs the binary from `~/.wagw/bin/wagwd`, sources `~/.wagw/config.env`, and reads a private token file. `termux-services` supervises the process; `sv` starts, stops, and reports the service but does not implement the HTTP listener or WhatsApp connection. Termux:Boot starts the service manager and requests a wake lock. Battery optimization remains a phone setting. Maps to R1 and R7.

## Startup, connection, and pairing

1. `main.go` configures Android DNS, validates token/config, opens `session.db` via whatsmeow sqlstore and `state.db` via the local state store, then creates a whatsmeow client.
2. It registers the event handler and one buffered incoming worker. For an unpaired device it registers a QR channel **before** connecting; the first channel item closes the pairing-readiness channel. An existing device closes the readiness channel immediately.
3. The HTTP listener binds first on `WAGW_LISTEN` (default `127.0.0.1:21465`), so `/health` can respond without WhatsApp connectivity.
4. `connectWhatsApp` attempts the initial socket connection in a goroutine. Failures are logged and retried after 1, 2, 4, 8, 16, then 30 seconds (30-second maximum). After a successful initial connect, whatsmeow handles later reconnects.
5. `yogiwa pair` currently restarts the service when `/api/status` reports `unpaired`, refreshing the finite QR window. `/api/pair` validates an international phone number, waits up to 30 seconds for the first QR channel item, then requests a code with `PairPhone`.
6. `PairSuccess`, `Connected`, `Disconnected`, and `LoggedOut` events update in-memory paired/online flags. `/api/status` reflects those flags, not DNS reachability or QR readiness.

On Android, the static Go binary cannot use Android's libc resolver. `dns.go` configures Go's default resolver with nameservers from `WAGW_DNS_SERVERS` or `$PREFIX/etc/resolv.conf`; absent both, it uses public DNS addresses. This prevents the pure-Go fallback to `[::1]:53`. A successful `curl https://web.whatsapp.com` proves Android/curl networking but is not proof that this binary's DNS server is reachable. Maps to R2 and R3.

## HTTP and CLI contract

| HTTP route | CLI | Authentication | Current outcome |
| --- | --- | --- | --- |
| `GET /health` | `yogiwa health` | None | Process is serving; `running` is not WhatsApp readiness. |
| `GET /api/status` | `yogiwa status` | Bearer | `unpaired`, `disconnected`, or `connected`. |
| `POST /api/pair` | `yogiwa pair <phone>` | Bearer | Pairing code, 409 if already paired, 503 if QR readiness times out, 502 on PairPhone error. |
| `POST /api/send` | `yogiwa send <phone> <text>` | Bearer | Plain text send ID; 503 when WhatsApp is not connected. |
| `POST /api/test-list` | `yogiwa test-list <phone>` | Bearer | Experimental list send or transport-error text fallback. |
| `POST /api/test-quick-reply` | `yogiwa test-quick-reply <phone>` | Bearer | Experimental Native Flow send or transport-error text fallback. |
| `GET /api/groups` | `yogiwa groups` | Bearer | Joined names and JIDs; potentially slow. |
| `POST /api/group-info` | `yogiwa group-info <JID>` | Bearer | One group's name, JID, announcement flag. |
| `POST /api/group-link` | `yogiwa group-link <URL>` | Bearer | Group name and JID from invite link. |
| `POST /api/logout` | `yogiwa logout` | Bearer | Remote logout when connected; local credential deletion when offline. |

Protected routes compare the Bearer value with the token using constant-time comparison. JSON bodies have a 1 MiB size cap and reject unknown fields. Default binding is loopback; changing `WAGW_LISTEN` to a public interface changes the security boundary and needs its own review. The CLI uses `curl`/`jq`; service operations use `sv`. Maps to R2–R4.

## Incoming DM auto-reply

`handleEvent` enqueues incoming message events in a 64-slot channel. If the channel is full it drops the new event and logs the message ID. One worker handles events sequentially, so slow media/status operations can delay later replies.

`handleIncomingMessage` returns for nil/self messages. It handles Native Flow responses first, then group images, then skips broadcast/newsletter messages. Other messages pass through `extractMessageText` and `autoReplyFor`. The reply classifier normalizes letters, digits, and whitespace, uses word matching, and returns `(replyText, matched, useQuickReply)`.

For initial DM replies, the worker queries `daily_replies` by sender JID without device suffix and `Asia/Makassar` day. If absent, it sends quick reply for ambiguous openings or selected plain text for detailed messages. Only a `SendMessage` error triggers the plain text fallback. It then persists a daily marker. Consequently a later urgent message from the same sender on the same day receives no new initial reply. Native Flow choice confirmations run outside that daily gate. Maps to R5.

Quick reply uses `InteractiveMessage` with two `quick_reply` Native Flow buttons plus custom `<biz>` stanza nodes. Choice IDs are `priority_urgent` and `leave_message`. The gateway parses `InteractiveResponseMessage.NativeFlowResponseMessage.ParamsJSON` and sends one of two confirmation texts. Test sends track delivery/read receipts for up to 10 minutes. Recipient rendering and click behavior remain unverified; the sender's phone showing buttons is not proof of recipient support.

## Group image to WhatsApp Status

When `WAGW_AUTO_STATUS=true`, startup requires `WAGW_STATUS_GROUP_JID` with `@g.us`. Incoming group images are logged, but publishing proceeds only if the chat exactly matches the configured JID and the event is not a history event (`SourceWebMsg == nil`). The worker checks `posted_status_messages` by message ID, downloads the image, uploads it as `MediaImage`, sends it to `types.StatusBroadcastJID` with `WAGW_STATUS_CAPTION`, then records the message ID. Send failure leaves the marker absent so a future attempt is possible; a marker-write failure can allow a duplicate. The feature is disabled by default. Maps to R6.

## State and deployment boundaries

| Path | Purpose | Update behavior |
| --- | --- | --- |
| `~/.wagw/session.db` | WhatsApp device/session keys | Preserved by install; logout deletes local device credentials. |
| `~/.wagw/state.db` | `daily_replies`, `posted_status_messages` | Preserved by install and logout. |
| `~/.wagw/token` | API Bearer secret | Generated once, preserved if non-empty. |
| `~/.wagw/config.env` | Local feature/DNS settings | Copied from example only if absent or empty. |
| `~/.wagw/bin/wagwd` | Running binary | Replaced on install. |
| `~/.wagw/log/current` | Service output | Managed by `svlogd`. |

`install.sh` installs packages, chooses prebuilt versus local Go build, creates service and boot scripts, enables the service, and starts/restarts it. `scripts/package.sh` uses `git archive HEAD` for source and builds an ARM64 binary from the working tree. Commit before packaging to avoid source/binary drift. `dist/` and SQLite files are ignored by Git. Maps to R1 and R7.

## Known gaps and verification boundaries

- Captionless media currently reaches the default DM reply despite README language saying it is ignored.
- Choice confirmation is parsed before chat-type filtering and does not establish that the choice references a gateway-originated message.
- Server acceptance of quick replies and lists does not guarantee rendering. WhatsApp Web failed to load a quick reply during user testing; no reliable recipient click result is recorded.
- A failure to persist reply/status markers after a successful send risks duplicates.
- The service template does not honor a non-default `WAGW_HOME` end to end.
- `GET /api/groups` may time out for accounts with many groups; `group-info` and `group-link` are the single-group alternatives.
- Existing automated tests cover only health/auth, reply text selection, and SQLite markers. They do not exercise Android DNS, QR pairing, WhatsApp delivery, interactive rendering, service startup, or Status publishing. These need device-level verification for a relevant change.

Resolve gaps through separate bugfix/feature specs. Do not silently alter production routing while merely documenting the baseline.
