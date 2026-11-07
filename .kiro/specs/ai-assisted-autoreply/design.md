# Implemented design

1. `handleIncomingMessage` runs the current eligibility and `daily_replies` check first. `ping` and ambiguous quick-reply messages use their existing routes. Only plain DM text can reach the AI adapter.
2. `ai.go` calls the OpenAI Responses API with one message, a fixed developer instruction, `store: false`, `reasoning.effort: none`, a JSON schema enum, 80 maximum output tokens, and an 8-second timeout by default. It uses no tools, search, or chat history.
3. The returned intent (`urgent`, `question`, `greeting`, `thanks`, `other`) selects a local response template. Any failure leaves the rule-based text selected earlier in the worker.
4. `state.db` includes `ai_daily_requests`; each attempted API call claims a daily slot before network traffic. The default cap is 20 per Asia/Makassar day, including failed requests. The single incoming worker also bounds concurrent requests to one. `daily_replies` is still marked only after WhatsApp send succeeds.
5. `WAGW_AI_ENABLED=false` by default. `WAGW_AI_MODEL`, `WAGW_AI_TIMEOUT_SECONDS`, `WAGW_AI_DAILY_LIMIT`, and optional `WAGW_AI_KEY_FILE` configure the adapter. `yogiwa ai-key` writes the key to the private default path. The installer preserves existing `config.env`, key, session, and state.
6. Logs contain intent, latency, token counts, or error class, with no raw input text or API key. The HTTP client uses the same Android DNS workaround as WhatsApp because the resolver is process-wide.

Deployment: install the new ZIP first, run `yogiwa ai-key`, edit `~/.wagw/config.env` to enable AI, then restart. Rollback: set `WAGW_AI_ENABLED=false` and restart; the additional SQLite table is harmless when unused. Live compatibility and actual cost need verification with the user's key and a recipient phone.

Cost assumption, checked 2026-11-07: OpenAI lists `gpt-6-luna` at $0.10 per 1M input tokens and $0.50 per 1M output tokens on Standard processing. At 300 input + 80 output tokens, that is about $0.00007 per AI call before cache effects and other charges; actual usage must be measured. Source: https://developers.openai.com/api/docs/models/gpt-6-luna

For privacy, the Responses API stores response objects by default; explicitly set `store: false` in each request. Source: https://developers.openai.com/api/docs/guides/conversation-state

Later change: `.kiro/specs/ai-reply-usage-receipt/` appends API token counts and an estimated request cost to successful AI template replies.
