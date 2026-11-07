# Technology stack and constraints

- Go module: `github.com/yogithesymbian/termux-wa-gateway`; Go version is pinned by `go.mod` (currently 1.27.0).
- WhatsApp client: pinned `go.mau.fi/whatsmeow` multi-device protocol; protobuf messages for sends and events.
- Storage: `modernc.org/sqlite`; `session.db` stores WhatsApp credentials, `state.db` stores daily reply and posted-status markers. Redis is not used.
- Optional AI: direct HTTPS call to OpenAI Responses API for bounded DM text and button replies. The key is read from `~/.wagw/openai_api_key`; daily call count is stored in `state.db`. Disabled unless `WAGW_AI_ENABLED=true`.
- Runtime: Android Termux, without root, browser automation, Docker, or proot. ARM64 ZIP contains a prebuilt Android binary.
- Background: `termux-services`/runit service `wagw` with `svlogd`; Termux:Boot starts services at boot. Android battery settings remain an external operational requirement.
- Interface: local HTTP server at `127.0.0.1:21465` by default, with Bearer token from `~/.wagw/token` on every endpoint except `/health`.
- DNS: prebuilt Android binary uses `CGO_ENABLED=0`. `cmd/wagwd/dns.go` reads Termux's `$PREFIX/etc/resolv.conf`, accepts `WAGW_DNS_SERVERS`, and falls back to public resolvers if no file is usable. Do not remove this workaround without an Android DNS replacement.
- Distribution: `install.sh` prefers prebuilt ARM64 binary and otherwise builds locally. `scripts/package.sh` archives committed `HEAD` and then builds the binary; uncommitted source is omitted from the ZIP.

Configuration lives in `~/.wagw/config.env`, sourced by the service script. The installer preserves an existing config, token, and databases. The service script currently assumes data at `~/.wagw` even though some development paths accept `WAGW_DATA_DIR` or `WAGW_HOME`; treat this as a documented gap, not a supported relocation feature.

Use `gofmt` for Go. Run targeted Go tests, an Android ARM64 build, shell syntax checks, and relevant manual Termux checks in proportion to the change. There is no CI or end-to-end WhatsApp test in this repository today.
