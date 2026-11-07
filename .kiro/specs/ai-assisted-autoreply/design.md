# Proposed design

1. Keep the current `handleIncomingMessage` eligibility and daily state check before calling an AI adapter. Use the rule-based classifier for trivial commands such as `ping` and as the fallback.
2. Add a small `aiReply` module that calls the OpenAI Responses API with a short fixed instruction, one bounded incoming text, `store: false`, a finite timeout, and a bounded output token count. Do not use tools, search, or chat history in v1.
3. Prefer a structured intent result (`urgent`, `question`, `greeting`, `thanks`, `other`) and select a local response template. If free-form replies are later enabled, validate output length/tone and keep the deterministic fallback.
4. Preserve the existing send path and mark `daily_replies` only after WhatsApp send succeeds. Do not change the separate `posted_status_messages` workflow.
5. Add config for enable flag, model, timeout, daily call cap, and key path. Never include the key in the ZIP, README examples, logs, or committed `config.env.example` value.
6. Instrument request count, latency, token usage, and errors without recording message content. Handle 401/403, 429, timeout, and network errors by falling back locally.

Cost assumption, checked 2026-11-07: OpenAI lists `gpt-6-luna` at $0.10 per 1M input tokens and $0.50 per 1M output tokens on Standard processing. At 300 input + 100 output tokens, that is about $0.00008 per AI call before cache effects and other charges; actual usage must be measured. Source: https://developers.openai.com/api/docs/models/gpt-6-luna

For privacy, the Responses API stores response objects by default; explicitly set `store: false` in each request. Source: https://developers.openai.com/api/docs/guides/conversation-state
