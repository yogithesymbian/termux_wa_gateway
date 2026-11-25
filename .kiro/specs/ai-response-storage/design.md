# Design

Set the Responses API `store` field to `true` in both request constructors in `cmd/wagwd/ai.go`. Because normal replies, image-caption replies, and corrective retries share `generateReplyAttempt`, this covers every generated-reply attempt; `classify` covers the legacy intent request.

Keep the HTTP endpoint, authorization, model, prompts, token budgets, parsing, daily request claims, and local logging unchanged. No database or configuration migration is required. The privacy tradeoff is explicit: eligible sender text included in AI requests can be retained in the configured OpenAI project, while gateway service logs continue to exclude it.

Add request-shape assertions for both request constructors. Update the baseline's later-change index and README operator guidance. Rollback is the inverse payload-only change to `store:false`; disabling `WAGW_AI_ENABLED` prevents all OpenAI requests.
