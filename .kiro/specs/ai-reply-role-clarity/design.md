# Design

Strengthen the fixed `generateReply` developer instruction: identify the sender as asking Yogi, prohibit shifting the decision to the sender, and give an Indonesian example of a safe acknowledgement. Keep sender text in the user message as data.

After generation, run a small deterministic guard. When the incoming message is a detailed direct question, reject a draft containing a question mark or a question-like `maksudnya`/`apakah` clarification. Return an error so the caller's existing local fallback path is used; do not append model usage to a rejected draft. Do not apply this guard to button-only follow-ups or brief openings.

Add tests with the reported example and a mocked bad model reply, plus a valid acknowledgement. No schema migration or new dependency. Rollback is the previous prompt/guard code. Live model behavior still requires a recipient/preview check.
