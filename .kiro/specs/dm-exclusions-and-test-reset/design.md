# Design

- Parse `WAGW_AUTOREPLY_EXCLUDE_PHONES` once at gateway startup. Store normalized digit strings in a map. Reject malformed entries without echoing them in logs. Keep the API running; block DM auto-reply until the config is corrected. `yogiwa restart` reloads the list.
- In `autoreply.go`, check the exclusion before both initial DM routing and button response handling. Use `events.Message.Info.Sender`, `SenderAlt`, and `Chat` when these are PN JIDs. For LID senders, read `client.Store.LIDs.GetPNForLID` from local session storage. Unknown LID with a nonempty exclusion list is skipped to avoid accidentally answering family.
- In `state.go`, add one transaction that deletes only the four testing/DM state tables and returns row counts. The Status deduplication table and WhatsApp session database are untouched.
- In `main.go`, add authenticated `POST /api/reset-replies` requiring `{"scope":"all"}`. It does not need WhatsApp connectivity. `scripts/wagw` exposes `yogiwa reset-replies all`. There is no general SQL or session deletion endpoint.
- Rollback: remove the new config key and restart for previous DM behavior. SQLite reset is intentionally irreversible for reply markers; the session stays linked.

Risks: LID mappings may not yet exist. Fail closed for DM auto-reply in that case and log the reason. Reset lets all eligible contacts trigger another reply that day; use it only while testing.
