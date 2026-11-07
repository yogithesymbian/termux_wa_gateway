# AI usage receipt in WhatsApp replies

Status: implemented in source; recipient rendering remains to be checked on Android. Extends baseline R5 and `.kiro/specs/ai-assisted-autoreply/`.

- WHEN an OpenAI classification succeeds and includes valid token usage, THE outgoing AI template SHALL show the model, input tokens, output tokens, total tokens, and an estimated USD cost when the model's Standard rates are known.
- WHEN usage reports cached reads or cache writes, THE estimate SHALL use their distinct rates. A missing or inconsistent cache breakdown SHALL cause the dollar estimate to be omitted, rather than guessed.
- WHEN the configured model has no known rate in the gateway, THE reply SHALL still show token counts and SHALL say that the cost must be checked in the OpenAI dashboard.
- WHEN OpenAI fails, returns no usable usage, or the rule-based/quick-reply path is used, THE gateway SHALL not attach a fabricated usage receipt. The existing local fallback and daily reply limit SHALL remain intact.
- THE receipt SHALL identify its amount as an **estimate for this OpenAI request**, not the final account bill. It SHALL not expose the API key, prompt, original message, or billing account data.
