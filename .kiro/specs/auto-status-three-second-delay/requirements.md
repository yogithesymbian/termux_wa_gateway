# Auto-status default delay

- When auto-status is enabled and no delay is configured, eligible group images wait 3 seconds for an associated text instruction before the policy decision.
- An explicit `WAGW_STATUS_POLICY_DELAY_SECONDS` value in the supported 1–300 range continues to override the default. Existing values in a preserved `~/.wagw/config.env` remain effective until changed.
- The exact group allowlist, policy vetoes, default post decision, skipped-image archive, manual override, and all DM behavior stay intact.

Acceptance: unset variable means 3 seconds; `WAGW_STATUS_POLICY_DELAY_SECONDS="15"` still means 15 seconds; an image without related text posts after the selected delay.
