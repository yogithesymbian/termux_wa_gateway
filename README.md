# Termux WA Gateway

Gateway WhatsApp ringan untuk Termux tanpa root, Chromium, Docker, atau proot. Gateway memakai protokol multi-device melalui `whatsmeow` dan menyimpan sesi secara lokal di SQLite.

> Proyek ini tidak berafiliasi dengan WhatsApp atau Meta. Gunakan nomor testing lebih dahulu; integrasi tidak resmi selalu memiliki risiko perubahan protokol atau pembatasan akun.

## Install di Termux

Install Termux dan Termux:Boot dari sumber yang sama, buka Termux:Boot satu kali, lalu jalankan di Termux:

```bash
curl -fsSL https://raw.githubusercontent.com/yogithesymbian/termux_wa_gateway/main/install.sh | bash
```

Installer akan mengambil source resmi, build binary Android di HP, membuat token privat, memasang background service, dan menyiapkan auto-start.

### Install dari source lokal

Salin repository ke Termux lalu jalankan:

```bash
git clone https://github.com/yogithesymbian/termux_wa_gateway.git
cd termux_wa_gateway
bash install.sh
```

## Pair dan kirim pesan

```bash
wagw pair 628123456789
wagw status
wagw send 628123456789 "Halo dari Termux"
```

Masukkan pairing code melalui WhatsApp → Perangkat tertaut → Tautkan perangkat → Tautkan dengan nomor telepon.

## API

API hanya listen di `127.0.0.1:21465`. Token tersimpan dengan permission privat di `~/.wagw/token`.

```bash
TOKEN="$(wagw token)"
curl -X POST http://127.0.0.1:21465/api/send \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"phone":"628123456789","message":"Testing"}'
```

Endpoint: `GET /health`, `GET /api/status`, `POST /api/pair`, `POST /api/send`, dan `POST /api/logout`.

## Background Android

Install Termux dan Termux:Boot dari sumber yang sama. Buka Termux:Boot sekali dan set baterai Termux menjadi **Unrestricted**. Installer memasang service runit dan script boot secara otomatis.

## Development

```bash
go test ./...
go build ./cmd/wagwd
```
