# Gateway baseline requirements

Status: reverse-engineered snapshot of the implementation at `f73de4c`. Acceptance criteria below describe behavior to preserve when evolving this project. The final section records observed limitations that are **not** accepted as completed requirements.

Later changes: `.kiro/specs/auto-reply-signature/` updates the visible R5 signature; `.kiro/specs/ai-assisted-autoreply/` adds optional intent classification to R5; `.kiro/specs/ai-reply-usage-receipt/` adds a per-request token and cost estimate; `.kiro/specs/ai-conversational-replies/` adds bounded AI-written replies, button provenance, one follow-up per day, and preview; `.kiro/specs/dm-exclusions-and-test-reset/` adds private DM exclusions and a scoped reply-state reset. This file remains a snapshot of the earlier baseline.

The later `.kiro/specs/auto-status-policy/` feature adds a configurable image waiting window, prohibition/internal-only vetoes, and manual posting of the latest skipped image. R6 below remains the earlier snapshot.

`.kiro/specs/auto-status-three-second-delay/` changes the current default waiting window from 15 to 3 seconds while preserving explicit configuration.

`.kiro/specs/ai-reply-role-clarity/` tightens AI replies for direct questions to the owner and rejects echoed detailed questions in favor of the local fallback.

`.kiro/specs/ai-reply-repair/` later adds one corrective model request before that local fallback when a detailed question is echoed.

`.kiro/specs/ai-response-storage/` later opts every optional OpenAI Responses API request into API-side response-object storage with `store:true`; gateway routine logs still omit raw messages and response bodies.

`.kiro/specs/ai-image-caption-replies/` later allows bounded AI replies from private image captions while keeping image bytes outside the model input.

`.kiro/specs/auto-status-video/` later extends exact-group Status automation, policy skips, and manual override to ordinary videos, and adds a local test command for newly observed group videos.

`.kiro/specs/auto-status-network-retry/` later gives each media attempt five minutes and retries pre-send download/upload failures after 30, 60, and 120 seconds with a dedicated retry caption. Send and post-send state failures are not automatically retried because their remote outcome may be ambiguous. It also adds guarded recovery of a current-day cached video with that retry caption while auto-status is disabled.

`.kiro/specs/auto-status-source-caption/` later appends the source image/video caption to the configured normal or retry Status caption with one newline, while preserving policy veto evaluation.

## R1. Installation and runtime

- R1.1 WHEN the user installs from the ZIP on Android ARM64, THE installer SHALL use the packaged `wagwd-android-arm64` binary and install the `yogiwa` command plus `wagw` alias.
- R1.2 WHEN no suitable prebuilt binary is present, THE installer SHALL build `cmd/wagwd` locally with Go.
- R1.3 WHEN installation is repeated, THE installer SHALL preserve a non-empty token and config, and SHALL keep existing session and state databases under `~/.wagw`.
- R1.4 WHEN Termux services start, THE `wagw` runit service SHALL execute the gateway, collect logs with `svlogd`, and be registered with Termux:Boot.
- R1.5 WHEN Android kills Termux or restricts background activity, THE project SHALL document the required OS battery/autostart settings; code alone does not guarantee Android background execution.

## R2. Local API and access

- R2.1 WHEN the daemon starts with valid local configuration, THE HTTP listener SHALL bind to `127.0.0.1:21465` by default before attempting WhatsApp connection.
- R2.2 WHEN WhatsApp is offline but the daemon remains alive, `GET /health` SHALL return HTTP 200 with `{"ok":true,"status":"running"}`.
- R2.3 WHEN `/api/*` is called without the correct Bearer token, THE API SHALL return HTTP 401; `/health` remains unauthenticated.
- R2.4 WHEN `/api/status` is called, THE API SHALL report one of `unpaired`, `disconnected`, or `connected` according to local paired/online state. `unpaired` does not prove the WhatsApp pairing socket is ready.
- R2.5 WHEN invalid JSON or malformed input is submitted to an API endpoint, THE endpoint SHALL return an error response rather than sending a WhatsApp action.

## R3. WhatsApp connection and pairing

- R3.1 WHEN the first WhatsApp connection fails, THE daemon SHALL keep the local API available and retry connection with increasing delays capped at 30 seconds.
- R3.2 WHEN the device is not paired, THE daemon SHALL register a QR event channel before connecting; the phone-number pairing endpoint SHALL wait for its first event for at most 30 seconds.
- R3.3 WHEN a valid international-format number is sent to `POST /api/pair` and pairing is ready, THE gateway SHALL request a phone pairing code and return it in JSON.
- R3.4 WHEN a session already exists, `POST /api/pair` SHALL reject a new pairing attempt. The CLI currently restarts the service on an `unpaired` status to refresh the pairing window.
- R3.5 WHEN the user calls logout while the WhatsApp socket is connected, THE daemon SHALL attempt remote unlink and delete local credentials. WHEN disconnected, THE daemon SHALL clear only local credentials and tell the user remote unlink may still be needed on the primary phone.
- R3.6 WHEN the Android binary resolves WhatsApp hosts, THE gateway SHALL use Termux DNS configuration or `WAGW_DNS_SERVERS`, avoiding Go's unusable Android localhost DNS default.

## R4. Outgoing text and group lookup

- R4.1 WHEN connected and given a valid phone number plus non-blank text, `POST /api/send` SHALL send a plain text message and return a message ID; otherwise it SHALL return a failure response.
- R4.2 WHEN connected, `GET /api/groups` SHALL list joined group names/JIDs, with a 90-second request timeout. WHEN a single group is known, `POST /api/group-info` SHALL look it up by `@g.us` JID with a 30-second timeout.
- R4.3 WHEN provided a group invite link, `POST /api/group-link` SHALL resolve group name/JID without joining it.

## R5. Personal DM auto-reply

- R5.1 WHEN an incoming message is from the account itself, a group, broadcast list, or newsletter, THE DM auto-reply SHALL not run.
- R5.2 WHEN an eligible sender has already received an initial auto-reply on the current Asia/Makassar calendar day, THE gateway SHALL skip further initial DM replies, including after a service restart.
- R5.3 WHEN the first eligible DM arrives, THE gateway SHALL normalize case and punctuation and select text according to the existing priority: exact `ping`, `nama saya`, urgent keywords, thanks, questions, greetings, then default away text.
- R5.4 WHEN the first DM is a short ambiguous opening such as `halo`, `permisi`, or `mau tanya`, THE gateway SHALL attempt a Native Flow quick reply with `Penting / Mendesak` and `Tinggalkan Pesan` choices.
- R5.5 WHEN quick-reply sending returns an error, THE gateway SHALL send the selected plain text reply as fallback. A server-accepted quick reply that fails to render does not trigger this fallback.
- R5.6 WHEN an initial reply is successfully sent, THE gateway SHALL persist a daily marker for the sender; a send failure SHALL not create the marker.
- R5.7 WHEN an inbound quick-reply response carries `priority_urgent` or `leave_message`, THE gateway SHALL send the corresponding plain text confirmation outside the once-per-day initial-reply gate.

## R6. Optional group image to Status automation

- R6.1 WHEN `WAGW_AUTO_STATUS=true`, THE gateway SHALL require a valid configured `@g.us` source JID at startup. The feature defaults off.
- R6.2 WHEN a new live image message arrives from that exact group, THE gateway SHALL download it, upload it, and send it to the WhatsApp Status broadcast with the configured caption. History and all other groups SHALL be excluded.
- R6.3 WHEN the source message ID was previously posted, THE gateway SHALL skip it across restarts. It SHALL record the marker only after a successful Status send.
- R6.4 WHEN auto-status is disabled, THE gateway SHALL not publish group images. WhatsApp account Status privacy controls the audience.

## R7. Local data and distribution

- R7.1 WHEN the service runs, THE gateway SHALL keep `session.db`, `state.db`, token, config, binary, and logs under `~/.wagw` by default; secrets and databases SHALL remain uncommitted.
- R7.2 WHEN building a ZIP, THE packager SHALL archive committed `HEAD` and include a separately built Android ARM64 binary. Changes must be committed before packaging so source and binary represent the same revision.
- R7.3 WHEN a new behavior is requested, THE team SHALL create a new feature/bugfix spec, identify affected baseline requirements, implement, verify, and update documentation.

## Observed limitations and gaps

These are facts from current code or user testing, not guarantees to preserve:

- The README says captionless media is ignored, but `extractMessageText` returns empty text and `autoReplyFor("")` currently selects the default reply. This needs its own fix spec before changing behavior.
- Quick-reply sends rendered on the sender's Android phone, but WhatsApp Web showed “This message couldn't load”; recipient button usability has not been confirmed. Server acceptance and receipts are insufficient proof.
- Raw ListMessage is a test endpoint only. In prior manual tests it was accepted by WhatsApp but not visible to recipients; do not make production behavior depend on it.
- `confirmQuickReplyChoice` runs before the group/broadcast filter and does not verify a prior outgoing choice; scope and replay handling need hardening before relying on it for sensitive actions.
- If a send succeeds but writing its SQLite marker fails, a later event can repeat the auto-reply or Status post.
- The QR channel can expire; the CLI restarts an unpaired service when pairing is requested. Pairing readiness is not exposed separately by `/api/status`.
- The service template hardcodes `~/.wagw`, while installer/developer variables allow other directories. Relocation is not yet a supported end-to-end contract.
- DNS through Termux's resolver configuration may still fail on networks that block those nameservers; `WAGW_DNS_SERVERS` is the current escape hatch.
