# Stored OpenAI response objects

Status: implemented in source. Extends the optional AI behavior beyond the gateway baseline.

## Acceptance criteria

- WHEN the optional AI adapter sends any Responses API request, THE request SHALL set `store:true` so its response object is retained by OpenAI and can be inspected through the OpenAI platform subject to the project's retention and access settings.
- The setting SHALL apply to intent classification, normal reply generation, image-caption reply generation, and every corrective retry.
- Local routine logs SHALL continue to omit raw sender text, API keys, and AI response bodies. Enabling API-side storage SHALL NOT add those values to `yogiwa logs`.
- AI enablement, request limits, timeouts, input/output bounds, fallback behavior, one-initial-DM-per-sender-per-Makassar-day behavior, localhost authentication, session/state persistence, Status allowlisting, and Termux no-root operation SHALL remain unchanged.
- Automated request-shape tests SHALL fail if either the classification or generated-reply request sends `store:false` or omits the boolean.

Operational acceptance: after installing and enabling AI, make a test request and verify its stored response in the intended OpenAI project. Local tests verify the payload only, not dashboard visibility or the provider's retention lifecycle.
