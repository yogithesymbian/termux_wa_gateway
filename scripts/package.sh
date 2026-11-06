#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
GO_BIN="${GO_BIN:-go}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf -- "$STAGE_DIR"' EXIT

mkdir -p "$ROOT_DIR/dist"
git -C "$ROOT_DIR" archive --format=tar --prefix=termux-wa-gateway/ HEAD | tar -xf - -C "$STAGE_DIR"
mkdir -p "$STAGE_DIR/termux-wa-gateway/prebuilt"

(
  cd "$ROOT_DIR"
  CGO_ENABLED=0 GOOS=android GOARCH=arm64 "$GO_BIN" build \
    -buildvcs=false -trimpath -ldflags='-s -w' \
    -o "$STAGE_DIR/termux-wa-gateway/prebuilt/wagwd-android-arm64" ./cmd/wagwd
)

rm -f "$ROOT_DIR/dist/termux-wa-gateway.zip"
(
  cd "$STAGE_DIR"
  zip -qr "$ROOT_DIR/dist/termux-wa-gateway.zip" termux-wa-gateway
)

sha256sum "$ROOT_DIR/dist/termux-wa-gateway.zip"
