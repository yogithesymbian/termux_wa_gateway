# Repository structure

```text
cmd/wagwd/main.go       server startup, connection lifecycle, HTTP API, pairing, sends, group queries
cmd/wagwd/dns.go        Android DNS resolver for the static prebuilt binary
cmd/wagwd/autoreply.go incoming event worker, DM replies, quick-reply confirmation, group image Status
cmd/wagwd/ai.go        optional OpenAI reply generation, usage estimate, and legacy classification
cmd/wagwd/state.go     SQLite tables for daily replies and posted Status messages
cmd/wagwd/*_test.go   small unit tests for API auth/health, reply text, and SQLite state
scripts/wagw           yogiwa/wagw CLI wrapper around local API and service commands
scripts/package.sh    ZIP packaging from committed HEAD plus ARM64 binary
install.sh             Termux dependency, binary, service, boot, token, config installer
termux/service/        runit service and log templates
termux/boot/           Termux:Boot startup script
termux/config.env.example sample local configuration
README.md              operator-facing setup and command guide
.kiro/                 steering and specs for future changes
```

Keep decisions in the current owners: API and transport in `main.go`, message routing in `autoreply.go`, persistence in `state.go`, Android resolver in `dns.go`, and deployment in shell files. Shared helpers can be extracted when necessary, but avoid introducing a second datastore or runtime without a new approved spec.

`dist/`, `.build/`, and SQLite files are ignored by Git. `~/.wagw/` on Android is runtime data, not repository content. No secret, private token, session database, or live chat log belongs in a spec or commit.
