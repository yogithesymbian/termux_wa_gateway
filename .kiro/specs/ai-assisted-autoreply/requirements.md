# Planned: AI-assisted personal auto-reply

Status: proposal only; no OpenAI integration is implemented. Affects baseline R5. Keep the existing deterministic replies as the default until a separate implementation is verified.

## Scope and acceptance criteria

- WHEN `WAGW_AI_ENABLED` is absent or false, THE gateway SHALL use the current rule-based behavior with no external API request.
- WHEN enabled and the sender is eligible for an initial reply today, THE gateway MAY ask OpenAI to classify the current text and compose a short Indonesian personal reply. Preserve the once-per-sender-per-Asia/Makassar-day limit, group exclusions, and quick-reply handling. Do not spend tokens on filtered or duplicate events.
- WHEN the sender's message contains sufficient details, THE response SHALL acknowledge those details without asking for them again. WHEN the message is ambiguous, THE response SHALL ask for one useful detail or present the existing quick-reply choices if recipient compatibility is confirmed.
- WHEN the API is unavailable, times out, hits a project budget, or yields unusable output, THE gateway SHALL fall back to the existing rule-based response. The local gateway and Status automation SHALL continue running.
- THE integration SHALL be text-only initially. It SHALL not upload images, group messages, full chat history, contact lists, or session databases to OpenAI.
- THE integration SHALL bound input length, output length, timeout, concurrency, and calls per day. It SHALL omit raw message text, API keys, and AI response bodies from routine logs.
- THE API key SHALL be loaded from a private Termux file or environment configuration outside Git. A missing key while AI is enabled SHALL produce a clear diagnostic and use rule-based fallback.
- THE selected model SHALL be configurable; start evaluation with `gpt-6-luna` if available to the project. Model access and pricing must be rechecked before implementation.

## Product decision still needed

Decide whether the AI should merely classify and select a curated reply, or write the actual message. For a personal number, start with **classification plus bounded templates** to reduce odd replies and cost; trial generated wording only with a small set of consented test chats.
