# Product overview

YogiWaGateway is a small personal WhatsApp gateway that runs in non-root Android Termux. The user wants to install it from one ZIP, operate it through the short `yogiwa` command, keep it running in the background, and call a localhost API for experiments. `wagw` remains a legacy command alias.

The gateway is for one personally linked WhatsApp account. Its present functions are phone-number pairing, text sending, a once-per-day personal DM auto-reply, experimental quick replies, group lookup, and optional automatic WhatsApp Status posting from images and ordinary videos in exactly one configured group.

Priorities:

1. Reliable startup and recovery across phone restarts and internet outages.
2. Keep account data and credentials local to Termux; expose the API on loopback by default.
3. Preserve established replies, daily limits, group scope, and deduplication when adding features.
4. Make failures diagnosable from `yogiwa health`, `yogiwa status`, `sv status wagw`, and `yogiwa logs`.
5. Distinguish a WhatsApp server-accepted send from an actually rendered or actionable message.

The project uses `whatsmeow`, not WPPConnect. It is an unofficial integration and client behavior can vary across Android and WhatsApp Web. Never promise device rendering from a successful send response alone.

The source of truth for implemented behavior is `.kiro/specs/gateway-baseline/`. New behavior belongs in a new spec before code changes.

The auto-reply signature is `Custom Android AI Server by YogiAW`. Optional OpenAI replies are implemented in `.kiro/specs/ai-conversational-replies/` and remain disabled by default. Private DM exclusions and test-state reset are specified in `.kiro/specs/dm-exclusions-and-test-reset/`.
