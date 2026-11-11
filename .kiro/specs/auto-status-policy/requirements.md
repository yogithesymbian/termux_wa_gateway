# Auto-status policy requirements

## Behavior

- New live images from the exact configured group remain eligible for WhatsApp Status; other groups, history, disabled automation, and already posted IDs remain excluded.
- Default decision is post. A caption or a clearly associated text message can veto posting with an explicit prohibition (for example, `jangan diposting`, `tidak untuk dibagikan`) or a restriction to internal/unit distribution only. An invitation to personal social media is not required.
- An image waits `WAGW_STATUS_POLICY_DELAY_SECONDS` (original default 15, valid 1–300) before automatic posting. The later `auto-status-three-second-delay` spec changes the current default to 3. Invalid configuration prevents startup when auto-status is enabled. An image with a vetoing caption is skipped immediately.
- A text message within the delay applies only if it replies to the image, or it is from the same sender and exactly one image from that sender is pending. Ambiguous association defaults to post. Text arriving after the delay does not retract a Status.
- Explicit broader sharing (such as `jangan hanya ke unit, posting juga di status`) is not an internal-only restriction. Explicit no-post instructions still win.
- A skipped image and reason persist locally across restarts. `yogiwa post_previous` posts the newest policy-skipped image that has not already been posted. It requires the local token, an active WhatsApp connection, and the configured group. Success marks it posted so it cannot be reposted by the same command. Transport failures retain it for retry.
- Manual override never selects images from another group, history, or automation-disabled periods. It reports when no eligible skipped image remains.

## Existing contracts

Preserve Termux without root, local token API and offline health, session/state persistence, Makassar-day DM gate, exact status group allowlist, and quick-reply fallback behavior. Do not log message body, token, or image bytes.

## Acceptance examples

| Image context | Expected |
| --- | --- |
| No caption and no associated text within the configured delay | Post |
| `bagikan melalui akun media sosial pribadi` | Post |
| `jangan diposting` | Skip; manual override can post |
| `cukup sebarkan ke unit kerja masing-masing` | Skip; manual override can post |
| `jangan hanya ke unit, posting juga di status` | Post |
| Text from another sender, unrelated text, or multiple ambiguous images | Post by default |
