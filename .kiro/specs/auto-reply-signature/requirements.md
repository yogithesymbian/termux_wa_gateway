# Auto-reply signature

Status: implemented. Affects baseline R5; the group Status caption in R6 remains separately configurable.

- WHEN a personal DM receives a rule-based or default text auto-reply, THE gateway SHALL end it with `_Auto-reply dari Custom Android AI Server by YogiAW_`.
- WHEN a quick reply is generated, THE footer SHALL read `Auto-reply dari Custom Android AI Server by YogiAW`.
- WHEN quick-reply transport fails and the text fallback is sent, THE fallback SHALL carry the new signature.
- The signature is branding only. It SHALL NOT activate OpenAI calls, change daily limits, routing, quick-reply behavior, or the Status caption.
