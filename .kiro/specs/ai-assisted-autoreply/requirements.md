# AI-assisted personal auto-reply

Status: implemented in source; live OpenAI and recipient-device acceptance remain pending. Affects baseline R5. The deterministic replies remain the default until enabled in Termux.

## Scope and acceptance criteria

- WHEN `WAGW_AI_ENABLED` is absent or false, THE gateway SHALL use the current rule-based behavior with no external API request.
- WHEN enabled and a plain-text sender is eligible for an initial reply today, THE gateway SHALL ask OpenAI to classify that one text message, then select a bounded Indonesian template locally. `ping` and ambiguous messages continue through their existing local routes. Preserve the once-per-sender-per-Asia/Makassar-day limit and group exclusions. Do not spend tokens on filtered or duplicate events.
- WHEN the sender's message contains sufficient details, THE response SHALL acknowledge those details without asking for them again. Ambiguous messages SHALL keep the existing quick-reply transport and its error-only text fallback; recipient rendering remains unverified.
- WHEN the API is unavailable, times out, hits a project budget, or yields unusable output, THE gateway SHALL fall back to the existing rule-based response. The local gateway and Status automation SHALL continue running.
- THE integration SHALL accept only a conversation or extended-text DM. It SHALL not upload images, captions, group messages, full chat history, contact lists, or session databases to OpenAI.
- THE integration SHALL bound input length, output length, timeout, concurrency, and calls per day. It SHALL omit raw message text, API keys, and AI response bodies from routine logs.
- THE API key SHALL be loaded from a private Termux file outside Git. A missing key while AI is enabled SHALL produce a clear diagnostic and use rule-based fallback.
- THE selected model SHALL be configurable; start evaluation with `gpt-6-luna` if available to the project. Model access and pricing must be rechecked before the user's live rollout.
- A successful OpenAI request SHALL only select a local template; it SHALL NOT make the model generate arbitrary WhatsApp reply text. Quick replies for ambiguous openings SHALL bypass OpenAI. A failed OpenAI request SHALL keep the already selected local reply without a usage receipt.
- A quick-reply send error SHALL trigger its existing plain-text fallback. Server acceptance or a delivery receipt SHALL NOT be interpreted as proof that the recipient can see or tap the buttons; that case requires recipient-device verification.
- WhatsApp disconnection or an unsuccessful text send SHALL be logged and SHALL NOT mark the sender as replied for the day. The gateway cannot guarantee delivery while WhatsApp or the phone network is unavailable.

## Product decision

Version 1 uses **classification plus bounded local templates**. Free-form AI wording requires its own future spec and evaluation.

`gpt-6-luna` is a deliberate default for this narrow intent classification, not a claim that it is the best model for free-form conversation. OpenAI describes Luna for scoped tasks and frequent automation; compare actual intent quality on real Indonesian messages before changing the default. The existing API key permissions cover Responses; changing to another endpoint is a separate integration change.
