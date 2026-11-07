# Baseline documentation tasks

This spec records an existing system. Checked tasks are documentation work, not a claim that all WhatsApp flows passed end-to-end tests. The items below do not authorize code changes to the known gaps.

- [x] Inventory runtime, CLI, install/package scripts, configuration, and existing tests.
- [x] Write current behavior and preservation criteria in `requirements.md`.
- [x] Map code owners, data flow, persistence, API routes, and failure behavior in `design.md`.
- [x] Record known implementation/documentation mismatches and externally unverified behavior.
- [x] Create steering files and `AGENTS.md` so subsequent work starts from a spec.
- [ ] Manual Android acceptance: install current ZIP, confirm `/health` during WhatsApp outage, then pair and send a text from a recipient account. Requires access to the user's phone and network.
- [ ] Manual client compatibility: send Native Flow quick reply to a separate recipient account; verify Android and Web rendering, button taps, incoming response event, and confirmation. Treat as unverified until observed.
- [ ] Manual auto-status acceptance: post one new image to the configured source group and verify exactly one Status post with the intended caption; confirm other groups and historical messages do not publish. Requires a live group message.

For the next change, create `.kiro/specs/<change-name>/requirements.md` or `bugfix.md`, `design.md`, and `tasks.md`. Reference the baseline requirement IDs affected, then implement that new spec rather than appending unrelated feature tasks here.
