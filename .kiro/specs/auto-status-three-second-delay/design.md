# Design

Change the fallback in `cmd/wagwd/main.go` and the sample `termux/config.env.example` from 15 to 3 seconds. Update README and the auto-status policy spec to distinguish the original 15-second decision from the new current default. No state migration or API changes. Verify tests, Android build, shell syntax, and the documented upgrade instruction for existing installs.
