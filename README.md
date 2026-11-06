# Termux WA Gateway

Gateway WhatsApp ringan untuk Termux tanpa root, Chromium, Docker, atau proot. Gateway memakai protokol multi-device melalui `whatsmeow` dan menyimpan sesi secara lokal di SQLite.

> Proyek ini tidak berafiliasi dengan WhatsApp atau Meta. Gunakan nomor testing lebih dahulu; integrasi tidak resmi selalu memiliki risiko perubahan protokol atau pembatasan akun.

## Install dari ZIP di Android

### 1. Siapkan aplikasi

Install **Termux** dan **Termux:Boot** dari sumber yang sama, misalnya F-Droid. Buka Termux:Boot satu kali agar Android mengizinkannya berjalan setelah reboot.

Pindahkan `termux-wa-gateway.zip` ke folder **Download** HP, lalu jalankan di Termux:

```bash
pkg update -y
pkg install -y unzip
termux-setup-storage
```

Izinkan akses file ketika Android menampilkan dialog. Setelah itu extract dan install:

```bash
cd ~
unzip -o ~/storage/downloads/termux-wa-gateway.zip
cd ~/termux-wa-gateway
bash install.sh
```

Installer otomatis memasang dependency, build binary Android, membuat token privat, memasang background service, dan menyiapkan auto-start.

### 2. Atur background Android

Masuk ke pengaturan aplikasi Android dan ubah baterai **Termux** serta **Termux:Boot** menjadi **Unrestricted/No restrictions**. Aktifkan Auto Start jika tersedia pada merek HP yang digunakan.

### 3. Update dari ZIP baru

Pindahkan ZIP versi baru ke Download, lalu jalankan kembali:

```bash
cd ~
unzip -o ~/storage/downloads/termux-wa-gateway.zip
cd ~/termux-wa-gateway
bash install.sh
```

Session WhatsApp dan token tidak hilang karena tersimpan terpisah di `~/.wagw`.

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

## Operasional

```bash
wagw start
wagw stop
wagw restart
wagw status
wagw logs
wagw token
wagw logout
```

## Auto-reply

Gateway memproses pesan pribadi masuk melalui satu worker queue agar balasan tetap berurutan dan beban tetap ringan. Pesan dari akun sendiri, grup, broadcast, newsletter, dan media tanpa caption diabaikan secara default.

Rule bawaan:

- `ping` → `pong`
- `halo`, `hai`, atau `hi` → sapaan dan petunjuk menu
- `menu` → daftar menu contoh
- `nama saya <nama>` → sapaan menggunakan nama

Tambahkan atau ubah condition di fungsi `autoReplyFor` pada `cmd/wagwd/autoreply.go`, kemudian jalankan kembali `bash install.sh` untuk rebuild dan restart gateway. Pesan yang tidak cocok dengan rule tidak akan dibalas.

## Development

```bash
go test ./...
go build ./cmd/wagwd
```
