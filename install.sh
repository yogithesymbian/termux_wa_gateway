#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail

if [[ "${PREFIX:-}" != /data/data/com.termux/files/usr ]]; then
  echo "Installer ini harus dijalankan di Termux." >&2
  exit 1
fi

REPO_URL="${WAGW_REPO_URL:-git@github.com:yogithesymbian/termux_wa_gateway.git}"
PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]:-$PWD/install.sh}")" && pwd)"
WAGW_HOME="${WAGW_HOME:-$HOME/.wagw}"
BIN_DIR="$PREFIX/bin"
SERVICE_DIR="$PREFIX/var/service/wagw"

echo "[1/5] Memasang dependency Termux..."
pkg install -y curl jq resolv-conf termux-api termux-services

if [[ ! -f "$PROJECT_DIR/cmd/wagwd/main.go" ]]; then
  echo "Mengambil source gateway..."
  pkg install -y git openssh
  TEMP_SOURCE="$(mktemp -d)"
  trap 'rm -rf -- "$TEMP_SOURCE"' EXIT
  git clone --depth 1 "$REPO_URL" "$TEMP_SOURCE/source"
  PROJECT_DIR="$TEMP_SOURCE/source"
fi

echo "[2/5] Build gateway..."
umask 077
mkdir -p "$WAGW_HOME/bin" "$WAGW_HOME/log" "$BIN_DIR"
chmod 0700 "$WAGW_HOME"
if [[ "$(uname -m)" == "aarch64" && -f "$PROJECT_DIR/prebuilt/wagwd-android-arm64" ]]; then
  echo "Menggunakan binary Android ARM64 siap pakai."
  install -m 0755 "$PROJECT_DIR/prebuilt/wagwd-android-arm64" "$WAGW_HOME/bin/wagwd"
else
  echo "Prebuilt tidak cocok; build dari source."
  pkg install -y golang
  (cd "$PROJECT_DIR" && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$WAGW_HOME/bin/wagwd" ./cmd/wagwd)
fi
install -m 0755 "$PROJECT_DIR/scripts/wagw" "$BIN_DIR/yogiwa"
ln -sfn "$BIN_DIR/yogiwa" "$BIN_DIR/wagw"
ln -sfn "$BIN_DIR/yogiwa" "$BIN_DIR/yogiaw"

if [[ ! -s "$WAGW_HOME/token" ]]; then
  umask 077
  head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n' > "$WAGW_HOME/token"
fi
if [[ ! -s "$WAGW_HOME/config.env" ]]; then
  install -m 0600 "$PROJECT_DIR/termux/config.env.example" "$WAGW_HOME/config.env"
fi

echo "[3/5] Memasang background service..."
mkdir -p "$SERVICE_DIR/log"
sed -e "s|@HOME@|$HOME|g" -e "s|@PREFIX@|$PREFIX|g" "$PROJECT_DIR/termux/service/run" > "$SERVICE_DIR/run"
sed -e "s|@HOME@|$HOME|g" -e "s|@PREFIX@|$PREFIX|g" "$PROJECT_DIR/termux/service/log-run" > "$SERVICE_DIR/log/run"
chmod 0755 "$SERVICE_DIR/run" "$SERVICE_DIR/log/run"

echo "[4/5] Memasang auto-start saat boot..."
mkdir -p "$HOME/.termux/boot"
sed -e "s|@PREFIX@|$PREFIX|g" "$PROJECT_DIR/termux/boot/start-wagw" > "$HOME/.termux/boot/start-wagw"
chmod 0755 "$HOME/.termux/boot/start-wagw"

echo "[5/5] Menjalankan gateway..."
source "$PREFIX/etc/profile.d/start-services.sh"
for _ in $(seq 1 30); do
  [[ -e "$SERVICE_DIR/supervise/ok" ]] && break
  sleep 0.5
done
if [[ ! -e "$SERVICE_DIR/supervise/ok" ]]; then
  echo "Service supervisor belum siap. Tutup dan buka kembali Termux, lalu jalankan: sv-enable wagw" >&2
  exit 1
fi
sv-enable wagw >/dev/null
if sv status wagw 2>/dev/null | grep -q '^run:'; then
  sv restart wagw
else
  sv up wagw
fi

echo
echo "Instalasi selesai. Jalankan:"
echo "  yogiwa status"
echo "  yogiwa pair 628123456789"
