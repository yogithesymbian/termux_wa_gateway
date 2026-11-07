# DM exclusions and test-state reset

Status: implementation in progress. Extends baseline R2, R5, and R7.

## Acceptance criteria

- `WAGW_AUTOREPLY_EXCLUDE_PHONES` accepts a comma-separated set of international phone numbers in the private Termux config. Empty means no exclusions. No real family numbers are committed.
- A configured phone receives no initial DM auto-reply, no AI request, and no quick-reply button follow-up. Manual `yogiwa send` and group Status behavior stay available.
- Existing verified quick-reply follow-ups remain available in both phone-number and LID private chats when the sender is eligible; group and newsletter responses remain ignored.
- Match WhatsApp phone-number JIDs, `SenderAlt` phone JIDs, and locally known LID-to-phone mappings. If exclusions exist but an incoming LID cannot be resolved to a phone, suppress its auto-reply and log a clear diagnostic. An invalid exclusion entry suppresses all DM auto-replies until configuration is corrected; the localhost API stays up.
- `yogiwa reset-replies all` requires the existing local API token and explicit `all`. It clears only `daily_replies`, `button_followups`, `quick_reply_messages`, and `ai_daily_requests` in one SQLite transaction. It preserves `session.db`, `posted_status_messages`, config, token, and WhatsApp link. It works while WhatsApp is offline if the local gateway is healthy.
- After reset, an eligible sender may receive an initial reply again on the same Makassar day. A previously sent quick-reply button is no longer recognized for follow-up. The command reports counts of cleared rows.
- README documents the existing `test-ai` preview, button test, reset flow, exclusion config, and the distinction between preview and an actual WhatsApp send.

## Preserved behavior

One initial DM auto-reply per eligible sender/day, one button follow-up/day, quick-reply transport fallback, local AI fallback, Status group allowlist and deduplication, localhost authentication, offline HTTP availability, and non-root Termux setup.
