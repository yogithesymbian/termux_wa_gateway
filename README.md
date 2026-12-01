# Termux WA Gateway

If you find this project useful, consider giving it a ⭐ on GitHub.
Want to make it your own or contribute? Feel free to fork it.

Gateway WhatsApp ringan untuk Termux tanpa root, Chromium, Docker, atau proot. Gateway memakai protokol multi-device melalui `whatsmeow` dan menyimpan sesi secara lokal di SQLite.

Command utama adalah `yogiwa`. Alias lama `wagw` tetap tersedia untuk kompatibilitas.

Untuk mengembangkan fitur tanpa mengubah alur yang sudah berjalan, mulai dari [baseline spec](.kiro/specs/gateway-baseline/requirements.md), [desain runtime](.kiro/specs/gateway-baseline/design.md), dan [panduan perubahan](.kiro/steering/workflow.md). Setiap fitur atau perbaikan berikutnya mendapat spec tersendiri.

Signature auto-reply sekarang `Custom Android AI Server by YogiAW`. [Pengenalan pesan dengan OpenAI](.kiro/specs/ai-assisted-autoreply/requirements.md) tersedia sebagai fitur opsional dan mati secara default. Gateway tetap bisa memakai balasan lokal saat fitur itu dimatikan atau API gagal.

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
yogiwa pair 628123456789
yogiwa status
yogiwa send 628123456789 "Halo dari Termux"
```

Masukkan pairing code melalui WhatsApp → Perangkat tertaut → Tautkan perangkat → Tautkan dengan nomor telepon.

Binary Android siap pakai memakai DNS dari konfigurasi Termux (`$PREFIX/etc/resolv.conf`). Jika `yogiwa logs` masih menunjukkan kesalahan DNS, atur `WAGW_DNS_SERVERS` di `~/.wagw/config.env`, lalu jalankan `yogiwa restart`. Contoh nilai ada di `termux/config.env.example`.

## API

API hanya listen di `127.0.0.1:21465` dan mulai aktif sebelum koneksi WhatsApp dibuat. Jika jaringan WhatsApp sedang offline, `/health` dan `/api/status` tetap bisa diakses; koneksi WhatsApp akan dicoba ulang otomatis dengan jeda bertahap. Pengiriman pesan dan pairing baru memerlukan koneksi internet. Token tersimpan dengan permission privat di `~/.wagw/token`.

```bash
TOKEN="$(yogiwa token)"
curl -X POST http://127.0.0.1:21465/api/send \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"phone":"628123456789","message":"Testing"}'
```

Endpoint: `GET /health`, `GET /api/status`, `POST /api/pair`, `POST /api/send`, dan `POST /api/logout`.

## Operasional

```bash
yogiwa start
yogiwa stop
yogiwa restart
yogiwa status
yogiwa logs
yogiwa token
yogiwa logout
```

## Auto-reply

Gateway memproses pesan pribadi masuk melalui satu worker queue agar balasan tetap berurutan dan beban tetap ringan. Pesan dari akun sendiri, grup, broadcast, dan newsletter diabaikan untuk auto-reply DM. Saat ini media pribadi tanpa caption masih bisa mendapat balasan default; perilaku ini dicatat sebagai gap di baseline spec.

Setiap pengirim hanya mendapat satu auto-reply per hari berdasarkan zona waktu Asia/Makassar. State tersimpan permanen di `~/.wagw/state.db`, sehingga restart gateway tidak mereset batas harian. Redis tidak diperlukan.

Vibe balasan dibuat untuk akun pribadi, bukan customer-service bot. Rule bawaan:

- `ping` → `pong` dengan footer auto-reply
- Sapaan seperti `halo`, `hai`, atau `assalamualaikum` → konfirmasi personal
- Kata `urgent`, `darurat`, `mendesak`, atau `penting` → menyarankan telepon jika mendesak
- Ucapan terima kasih → respons singkat
- Kalimat pertanyaan → konfirmasi akan dibaca dan dibalas
- `nama saya <nama>` → sapaan menggunakan nama
- Pesan lain → personal away-message umum

Pencocokan mengabaikan kapitalisasi dan tanda baca serta dapat mengenali keyword di dalam kalimat. Sapaan singkat atau pesan ambigu bisa mendapat quick reply; pesan yang sudah cukup jelas mendapat teks biasa. Jika tidak ada rule khusus yang cocok, gateway memakai pesan default. Sebelum mengubah kamus di `autoReplyFor` pada `cmd/wagwd/autoreply.go`, buat spec perubahan, lalu jalankan kembali `bash install.sh` untuk build dan restart gateway.

### AI opsional untuk pesan pribadi

Saat aktif, AI menulis balasan singkat untuk **pesan pribadi teks yang jelas**, **caption gambar pribadi yang tidak kosong**, dan **satu klik tombol yang valid per orang per hari**. Sapaan pendek tetap memakai dua tombol tanpa memanggil AI pada balasan awal. Untuk gambar pribadi, hanya teks caption yang dikirim ke OpenAI; gambar, thumbnail, kunci/URL media, pesan grup, riwayat chat, dan database WhatsApp tidak dikirim. AI tidak dapat membaca isi tabel atau foto, sehingga jawaban tentang stok/data dalam gambar tetap perlu diperiksa oleh Yogi. Caption gambar tanpa teks, video, dan dokumen mengikuti perilaku sebelumnya. Jika API gagal, gateway memakai balasan lokal. Batas awal: 20 panggilan AI per hari kalender Asia/Makassar, termasuk mode test; hitungan tersimpan di SQLite dan tidak reset saat restart.

Setiap request AI mengirim `store:true`, sehingga objek respons dan teks yang menjadi input request dapat tersimpan di project OpenAI untuk inspeksi/log sesuai pengaturan akses dan retensi project. Log lokal `yogiwa logs` tetap tidak mencetak isi pesan, body respons AI, atau API key. Jika penyimpanan provider ini tidak diinginkan, matikan AI dengan `WAGW_AI_ENABLED="false"`.

`gpt-6-luna` dipakai sebagai model awal karena biaya token rendah; kualitas kalimatnya perlu dicek pada pesan nyata. AI dibatasi agar tidak menjanjikan tindakan atau waktu balas atas namamu. Footer `Auto-reply dari Custom Android AI Server by YogiAW` dipasang gateway pada setiap balasan otomatis. Saat AI gagal, balasan lokal tetap dicoba tanpa catatan token/biaya. Saat WhatsApp atau jaringan putus, pengiriman teks juga bisa gagal: error tercatat di log dan penanda balasan harian tidak disimpan. Gateway tidak dapat menjamin pesan terkirim saat koneksi mati.

Untuk pertanyaan rinci yang meminta keputusan atau jadwal Yogi, AI diarahkan mengakui pertanyaannya tanpa mengulang pilihan sebagai pertanyaan balik. Jika draf pertama masih bertanya balik, gateway meminta AI memperbaikinya **sekali**. Draf kedua yang sesuai dikirim; bila tetap keliru atau API gagal, barulah gateway memakai balasan lokal. Dua panggilan model dapat memakai lebih banyak waktu dan token; ringkasan pemakaian pada balasan hasil perbaikan menjumlahkan keduanya bila tersedia. AI hanya melihat satu pesan masuk, sehingga konteks dari chat sebelumnya belum tersedia.

Setelah memasang ZIP baru dengan `bash install.sh`, jalankan di **Termux biasa**:

```bash
yogiwa ai-key
```

Saat muncul `Tempel secret API key OpenAI...`, **paste key yang kamu buat di dashboard OpenAI, lalu tekan Enter**. Layar tidak menampilkan karakter saat kamu paste; itu normal. Perintah menyimpan key sebagai `~/.wagw/openai_api_key` dengan permission privat. Jangan tulis key di README, folder Download, `config.env`, atau chat.

Kemudian buka konfigurasi yang sudah ada di Android:

```bash
nano ~/.wagw/config.env
```

Tambahkan atau ubah baris ini menjadi `true`:

```bash
export WAGW_AI_ENABLED="true"
```

Simpan di nano dengan **Ctrl+O**, Enter, lalu **Ctrl+X**. Setelah itu:

```bash
yogiwa restart
yogiwa health
yogiwa status
yogiwa logs 30
```

Cari log `AI classification enabled`; ini berarti adapter AI siap dipakai, bukan bukti satu request sukses. Jika key belum bisa dibaca, log menjelaskan sebabnya dan balasan lokal tetap berjalan. **Tidak perlu `export` apa pun sebelum `bash install.sh`**, dan tidak perlu logout atau pairing ulang. Installer tidak menimpa `~/.wagw/config.env` yang sudah ada. Untuk mematikan AI, ubah `WAGW_AI_ENABLED` menjadi `false` lalu `yogiwa restart`. Model default `gpt-6-luna`; lihat [panduan API key dan izin](.kiro/specs/ai-assisted-autoreply/api-key-setup.md) sebelum mengaktifkan.

Tes draf tanpa mengirim WhatsApp atau memakai jatah balasan orang lain:

```bash
yogiwa test-ai "Besok jam berapa bisa telepon?"
yogiwa test-ai "" urgent
yogiwa test-ai "" message
yogiwa test-ai "halo"
```

Output `mode: ai_reply` menunjukkan AI berhasil; `local_fallback` berarti template lokal dipakai; `quick_reply` untuk sapaan ambigu. Preview AI tetap memakai satu slot dari batas global 20 panggilan per hari. Untuk tes nyata, minta **nomor lain yang belum mendapat auto-reply hari ini** mengirim pesan teks jelas, lalu periksa `yogiwa logs 50` dan chat di HP penerima. Klik tombol diuji dengan `yogiwa test-quick-reply` di bawah; satu follow-up tombol per orang per hari tersimpan lintas restart.

Untuk menguji caption gambar pada hari yang sama setelah memasang versi baru, reset penanda balasan harian dengan `yogiwa reset-replies all`, lalu minta nomor uji mengirim **gambar baru dengan caption**. Reset juga mengosongkan jatah AI dan penanda tombol; kontak yang memenuhi syarat dapat menerima balasan awal lagi hari itu. Perintah ini tidak menghapus sesi WhatsApp atau riwayat Status.

`yogiwa test-ai` hanya memperlihatkan **draf respons lokal/AI** di Termux; tidak mengirim WA dan tidak memakai jatah balasan harian temanmu. Contoh `"" urgent`/`"" message` mensimulasikan klik tombol, tetapi klik nyata tetap harus dicoba di HP penerima dengan `yogiwa test-quick-reply`.

Jika balasan AI berhasil, penerima juga melihat ringkasan token dan estimasi biaya panggilan OpenAI tersebut, misalnya:

```text
🤖 OpenAI gpt-6-luna: 300 masuk + 40 keluar = 340 token | estimasi US$0.0000500
```

Angka diambil dari `usage` pada respons API; tarif Standard `gpt-6-luna` yang dipakai saat implementasi adalah US$0.10 per 1 juta token input biasa, US$0.01 input dari cache, US$0.125/US$0.25 untuk cache write 30 menit/12 jam, dan US$0.50 output. Ini **estimasi panggilan AI untuk balasan itu** (satu atau dua request jika ada perbaikan), bukan tagihan final akun. Lihat [tarif resmi OpenAI](https://developers.openai.com/api/docs/models/gpt-6-luna) dan dashboard Usage untuk angka penagihan. Jika model lain digunakan atau rincian tarif tidak dapat dipastikan, gateway menampilkan token tanpa angka USD. Balasan lokal dan quick reply tidak menampilkan estimasi palsu.

Untuk mengaktifkan fitur pada instalasi Android yang sudah menyimpan key dan `WAGW_AI_ENABLED="true"`, cukup ekstrak ZIP versi baru lalu jalankan `bash install.sh`; installer mempertahankan key, config, dan sesi WhatsApp. Penerima yang sudah mendapat balasan hari ini baru mendapat balasan awal lagi besok, kecuali state uji coba direset dengan `yogiwa reset-replies all`.

## Konfigurasi

Konfigurasi lokal tersimpan di `~/.wagw/config.env` dan tidak tertimpa saat update:

```bash
nano ~/.wagw/config.env
yogiwa restart
```

Nilai default:

```bash
export WAGW_DEVICE_NAME="YoAndroidGateway"
export WAGW_AI_ENABLED="false"
export WAGW_AI_MODEL="gpt-6-luna"
export WAGW_AI_TIMEOUT_SECONDS="8"
export WAGW_AI_DAILY_LIMIT="20"
export WAGW_AUTOREPLY_EXCLUDE_PHONES=""
export WAGW_AUTO_STATUS="false"
export WAGW_STATUS_GROUP_JID=""
export WAGW_STATUS_CAPTION="Dibagikan otomatis melalui YogiWaGateway."
export WAGW_STATUS_RETRY_CAPTION="Berhasil diposting setelah percobaan ulang karena kendala jaringan — YogiWaGateway."
```

`WAGW_DEVICE_NAME` diterapkan saat pairing baru. Device yang sudah tertaut bisa langsung di-rename dengan mengetuk namanya di menu Linked devices, atau logout dan pair ulang agar nama konfigurasi digunakan.

Installer mempertahankan `config.env` lama. Setelah upgrade, tambahkan atau ganti dua baris caption di `~/.wagw/config.env` bila ingin memakai kalimat baru di atas, lalu jalankan `yogiwa restart`.

### Kecualikan nomor keluarga dari auto-reply

Edit **hanya** file privat di Termux, jangan simpan nomor asli di repo atau ZIP:

```bash
nano ~/.wagw/config.env
```

Isi atau ubah satu baris ini, memakai nomor internasional tanpa `0` depan dan dipisahkan koma:

```bash
export WAGW_AUTOREPLY_EXCLUDE_PHONES="628111111111,628222222222"
```

Ganti angka contoh dengan nomor ibu/keluarga, simpan, lalu jalankan `yogiwa restart`. Nomor dalam daftar tidak mendapat balasan awal, klik tombol, atau panggilan AI; `yogiwa send` manual tetap bisa dipakai. Kalau WhatsApp hanya memberi identitas LID dan nomor belum bisa diketahui, gateway melewati auto-reply demi privasi dan mencatat alasannya di `yogiwa logs`. Jika isi daftar salah format, seluruh DM auto-reply berhenti sampai konfigurasinya dibetulkan; API dan Status tetap berjalan.

### Ulangi tes auto-reply hari ini

Jika teman sudah mendapat balasan atau sudah klik tombol hari ini, reset state uji coba:

```bash
yogiwa reset-replies all
```

Perintah ini mengosongkan penanda balasan awal, follow-up tombol, ID tombol lama, dan jatah panggilan AI harian. **Semua kontak yang tidak dikecualikan bisa memicu balasan lagi hari itu** setelah reset. Sesi WhatsApp, token, config, dan penanda gambar Status tidak dihapus; tidak perlu logout, pairing ulang, atau restart. Tombol yang dikirim sebelum reset tidak lagi bisa dipakai untuk follow-up. Setelah reset, minta teman mengirim pesan baru atau jalankan `yogiwa test-quick-reply 628...` lagi. Perintah bekerja saat WhatsApp offline selama `yogiwa health` masih aktif.

## Auto-status dari grup

Isi `WAGW_STATUS_GROUP_JID` dengan JID grup dari `yogiwa groups` sebelum mengaktifkan `WAGW_AUTO_STATUS=true`.

Setelah `WAGW_AUTO_STATUS` diubah menjadi `true`, gambar atau video biasa baru dari grup yang JID-nya dikunci akan menunggu **3 detik** sebelum diteruskan ke WhatsApp Status. Atur `WAGW_STATUS_POLICY_DELAY_SECONDS="3"` di `~/.wagw/config.env` (1–300 detik), lalu `yogiwa restart`, untuk mengganti jeda. Installer mempertahankan config lama; jika sebelumnya ada nilai `15`, ubah baris itu menjadi `3` agar jeda baru berlaku. Caption atau pesan teks yang menyusul dapat membatalkan post bila jelas melarang posting/berbagi atau membatasi sebaran hanya ke internal/unit. Teks susulan harus membalas media itu, atau berasal dari pengirim yang sama ketika hanya satu medianya sedang menunggu. Jika satu gambar dan satu video dari pengirim yang sama sedang menunggu, instruksi tanpa reply dianggap ambigu dan keduanya tetap dipost. Teks setelah jeda tidak dapat menarik kembali Status yang sudah terbit. Pesan history, media dari grup lain, GIF/video view-once, dan message ID yang pernah diproses tetap diabaikan. Deduplikasi tersimpan di SQLite setelah restart.

Kalau pengirim mengetik caption pada gambar/video, Status memakai `WAGW_STATUS_CAPTION`, lalu **satu kali Enter**, lalu caption asli tersebut. Contoh: `Dibagikan otomatis melalui YogiWaGateway.\nPromo sampai Jumat`. Jika caption asli kosong, hanya `WAGW_STATUS_CAPTION` yang dipakai; jika konfigurasi itu kosong, hanya caption asli yang dipakai. Baris-baris di dalam caption asli tetap dipertahankan. Caption asli tetap diperiksa oleh policy sebelum dipost, jadi teks seperti `jangan diposting` tetap membatalkan otomatisasi.

Setiap percobaan media diberi waktu sampai **5 menit**, sehingga video besar tidak langsung gagal hanya karena melewati batas lama 90 detik. Jika download atau upload gagal sebelum send—misalnya jaringan seluler putus lalu berpindah ke Wi-Fi—gateway mencoba lagi setelah 30, 60, dan 120 detik. Percobaan awal memakai `WAGW_STATUS_CAPTION`; percobaan ulang memakai `WAGW_STATUS_RETRY_CAPTION`. Pada kedua jalur, caption asli pengirim tetap ditambahkan setelah satu newline. Error pada tahap send tidak diulang otomatis karena WhatsApp mungkin sudah menerima Status walaupun respons ke gateway terputus, sehingga retry berisiko membuat duplikat. Retry yang belum selesai tidak dipulihkan otomatis setelah service restart.

Log kegagalan media hanya menampilkan ringkasan aman seperti timeout, DNS, atau network error. URL CDN WhatsApp yang membawa parameter autentikasi tidak dicetak. Jangan membagikan screenshot log versi lama yang masih memuat URL tersebut; token media pada URL sebaiknya diperlakukan sebagai data privat sementara.

Referensi gambar atau video yang dilewati oleh policy disimpan secara lokal agar bisa dipost manual. `yogiwa post_previous` memilih **media terbaru yang dilewati**, lalu mengirimnya ke Status. Jalankan lagi untuk media terlewat sebelumnya. Perintah ini membutuhkan WhatsApp terhubung dan auto-status aktif. Jika send gagal, media tetap tersedia untuk dicoba ulang, walau unduhan media lama dapat gagal bila sudah tidak tersedia di WhatsApp. Media yang masih dalam jeda, history, atau dari grup lain tidak dipilih. Referensi media tersimpan di `~/.wagw/state.db`; jaga file ini tetap privat.

### Uji video grup sebelum mengaktifkan otomatisasi

Gateway tidak menyimpan atau mengambil seluruh history grup. Video yang masuk sebelum versi ini berjalan tidak dapat diambil hanya dari message ID karena data download dan media key-nya tidak tersedia. Untuk video lama, forward atau kirim ulang video tersebut ke grup setelah upgrade.

Cara uji paling aman tanpa membuat auto-status langsung berjalan:

1. Isi `WAGW_STATUS_GROUP_JID`, tetapi set `WAGW_AUTO_STATUS="false"`, lalu jalankan `yogiwa restart`.
2. Forward/kirim ulang video uji ke grup tersebut. Gateway menyimpan referensi video live dari grup yang tepat, tanpa mem-post otomatis.
3. Jalankan:

```bash
yogiwa test-video-group
```

Command memilih video paling awal yang diamati hari ini (kalender Makassar) dan belum pernah sukses dipost, kemudian menggunakan publisher video yang sama dengan auto-status. Jika gagal, referensinya tetap tersedia untuk dicoba ulang. Jika berhasil, ID ditandai agar tidak dikirim ulang. Setelah playback Status sudah dicek di perangkat penerima, aktifkan `WAGW_AUTO_STATUS="true"` dan restart bila ingin mode otomatis.

Jika command ini dijalankan saat auto-status masih aktif, API sengaja menjawab HTTP 409 dengan instruksi untuk mematikannya terlebih dahulu. Versi CLI terbaru menampilkan instruksi tersebut apa adanya tanpa noise `curl: (22)` atau error parse `jq`. Ini bukan cara memaksa retry pada worker otomatis; biarkan retry otomatis selesai atau matikan auto-status dan restart sebelum memakai mode tes.

Untuk memulihkan video yang sudah gagal **sebelum versi retry otomatis terpasang**, gunakan referensi cache hari ini dengan caption retry:

1. Ubah `WAGW_AUTO_STATUS="false"` di `~/.wagw/config.env`, lalu `yogiwa restart`.
2. Jalankan `yogiwa retry-video-group`.
3. Jika sukses dan playback sudah dicek, aktifkan kembali `WAGW_AUTO_STATUS="true"`, lalu `yogiwa restart`.

Command retry memilih video cached paling awal pada hari Makassar ini yang belum ditandai sukses dan mengirimnya sekali dengan `WAGW_STATUS_RETRY_CAPTION`. Jika cache sudah berganti hari, referensinya tidak tersedia, atau URL media kedaluwarsa, forward/kirim ulang videonya ke grup setelah versi baru berjalan. Command ini juga ditolak saat auto-status aktif agar tidak balapan dengan worker atau melewati policy secara diam-diam.

Gateway tidak melakukan transcoding atau pemotongan video. Codec, ukuran, atau durasi yang ditolak WhatsApp akan menghasilkan error. Respons send yang sukses juga belum membuktikan video terlihat dan bisa diputar; cek langsung Status dari perangkat penerima.

Privasi penonton mengikuti pengaturan Status WhatsApp akun. Untuk mematikan fitur tanpa menghapus konfigurasi, ubah `WAGW_AUTO_STATUS` menjadi `false`, lalu jalankan `yogiwa restart`.

```bash
yogiwa logs | grep "group status media observed"
```

Tidak perlu menunggu gambar baru untuk mencari JID. Daftar grup dan JID bisa diminta langsung:

```bash
yogiwa groups
```

Untuk akun dengan sangat banyak grup, query seluruh grup dapat timeout. Gunakan invite link grup agar hanya satu grup yang diperiksa:

```bash
yogiwa group-link "https://chat.whatsapp.com/KODE_INVITE"
```

Command mengembalikan nama dan JID grup tanpa membuat akun bergabung ulang. Jika invite link tidak tersedia, JID tetap bisa ditangkap dari log saat pesan berikutnya masuk ke grup.

Jika JID sudah diketahui, verifikasi nama satu grup secara langsung tanpa memuat seluruh daftar:

```bash
yogiwa group-info "JID_GRUP_DARI_PERINTAH_GROUPS"
```

## Tes pesan interaktif

### List message

Kirim list contoh ke nomor yang kamu kontrol untuk memastikan tampilannya di WhatsApp. Ini tidak mengubah auto-reply:

```bash
yogiwa test-list 628123456789
```

Jika pengiriman list ditolak, gateway otomatis mencoba mengirim fallback teks dengan pilihan angka. Periksa chat penerima untuk melihat apakah list interaktif tampil atau fallback yang terkirim.

### Quick-reply Native Flow

Kirim tombol tes ke nomor yang kamu kontrol:

```bash
yogiwa test-quick-reply 628123456789
yogiwa logs 100 | grep -E "quick-reply test|quick-reply response|quick-reply confirmation|interactive response received"
```

Response `server_accepted` dan receipt hanya menunjukkan server atau perangkat menerima pesan; tetap cek apakah tombol terlihat di HP tester. Saat tombol valid ditap, gateway mencatat `interactive response received` lalu mengirim satu follow-up per orang per hari: AI jika aktif dan tersedia, atau teks lokal jika gagal. Klik hanya diterima jika merujuk ID tombol yang sebelumnya dikirim gateway ke chat yang sama. Jika pengiriman quick-reply ditolak, pesan auto-reply teks biasa dikirim sebagai fallback.
Jika WhatsApp menerima quick reply tetapi HP penerima tidak menampilkannya, fallback otomatis **tidak** terpicu karena gateway tidak mendapat sinyal kegagalan tampilan. Uji tombol dari HP penerima sebelum mengandalkannya; WhatsApp Web pernah menampilkan pesan yang tidak bisa dimuat.

## Development

```bash
go test ./...
go build ./cmd/wagwd
```

## License

The project code is proposed for licensing under **GPL-3.0-only**, subject to
maintainer review. See [LICENSE](LICENSE) for the GNU General Public License,
version 3. Third-party components retain their respective licenses. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for the initial dependency
inventory and outstanding checks for binary distribution.
