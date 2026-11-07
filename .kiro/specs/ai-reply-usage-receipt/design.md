# Design

1. Extend `aiClassifier.classify` to return intent plus the Responses API `usage` fields. Request the Standard service tier explicitly. Parse `input_tokens`, `output_tokens`, `input_tokens_details.cached_tokens`, `cache_write_tokens`, and the 30-minute/12-hour cache-write breakdown.
2. Calculate an estimated per-request USD cost for `gpt-6-luna` only, using official Standard rates checked on 2026-11-07: $0.10 / 1M uncached input, $0.01 / 1M cached input, $0.125 / 1M 30-minute cache writes, $0.25 / 1M 12-hour cache writes, and $0.50 / 1M output. Source: https://developers.openai.com/api/docs/models/gpt-6-luna and https://developers.openai.com/api/docs/pricing
3. Append a compact WhatsApp line to successful AI replies only, after the existing signature. Format example: `🤖 OpenAI gpt-6-luna: 300 masuk + 40 keluar = 340 token | estimasi US$0.0000500`.
4. If usage is absent, incomplete, inconsistent, or a different service tier is returned, omit the dollar estimate. If usage itself is unavailable, omit the entire receipt. The classifier's intent may still select a local template.
5. Document the per-request estimate in README and keep live billing reconciliation outside the gateway. The current key and token state stay under private `~/.wagw` paths.

The price constants are source-code snapshots; check official pricing before changing model or tier. No new dependency or database migration is needed. Rollback is the prior ZIP; the existing session and daily state remain compatible.
