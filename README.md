<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img src="docs/assets/logo.svg" alt="cuyexam, dibuat oleh utiedev" width="330">
  </picture>
</p>

<p align="center">
  Ujian berbasis komputer untuk sekolah, berjalan di jaringan lokal tanpa internet.<br>
  Satu binary Go dan PostgreSQL, cukup di VM Linux 2 vCPU / 2 GB. Antarmuka berbahasa Indonesia.
</p>

<p align="center">
  <a href="#preview">Preview</a> ·
  <a href="#fitur">Fitur</a> ·
  <a href="#membuat-ova-virtualbox">Buat OVA</a> ·
  <a href="#menjalankan-untuk-pengembangan">Pengembangan</a> ·
  <a href="#dokumentasi">Dokumentasi</a>
</p>

## Preview

Semua nama dan nilai di gambar adalah data contoh.

**Layar ujian.** Rumus, gambar, dan audio dari server sendiri. Jawaban tersimpan otomatis, dan nama siswa tercetak samar di lembar soal.

![Layar ujian siswa dengan soal segitiga dan rumus](docs/assets/ujian.webp)

**Pengawasan langsung.** Progres dan sisa waktu tiap siswa, pelanggaran, tambah waktu, dan pengumuman.

![Halaman pengawasan dengan progres siswa dan catatan pelanggaran](docs/assets/pengawasan.webp)

**Analisis butir soal.** Sebaran nilai, ketuntasan per kelas, tingkat kesukaran, dan daya pembeda.

![Statistik nilai dan analisis butir soal](docs/assets/analisis.webp)

**Tempel soal dari Word.** Nomor, pilihan, kunci, dan pembahasan dikenali, lalu tampil sebagai pratinjau.

![Dialog impor soal dari teks Word](docs/assets/word.webp)

**Administrasi siap cetak.** Berita acara dan daftar hadir dengan kop sekolah.

![Contoh berita acara dan daftar hadir](docs/assets/cetak.webp)

## Fitur

**Siswa**
- Masuk dengan token ujian, timer, navigasi soal, tanda ragu-ragu.
- Jawaban tersimpan otomatis di perangkat dan server, tahan koneksi putus.
- Enam bentuk soal: pilihan ganda, pilihan ganda kompleks, benar atau salah, menjodohkan, isian singkat, dan esai. Soal bisa memuat gambar, audio, dan rumus.
- Masuk dengan NIS atau email.

**Guru**
- Bank soal dengan kategori, editor teks, tempel soal dari Word, dan impor CSV.
- Penyusunan ujian: jadwal, token, acak soal dan opsi, batas percobaan, peserta satu kelas sekali klik, duplikat ujian, dan remedial.
- Pantauan langsung: progres tiap siswa, tambah waktu, pengumuman, notifikasi pelanggaran, paksa kumpulkan.
- Penilaian otomatis dan manual, hitung ulang nilai, statistik per kelas, analisis butir soal, ekspor Excel.
- Cetak daftar hadir, berita acara, dan daftar nilai dengan kop sekolah.
- Guru hanya melihat soal dan ujian miliknya.

**Admin**
- Kelola akun dan kelas, atur ulang password, impor siswa dari CSV (maksimal 500 baris).
- Cetak kartu login siswa dan isi identitas sekolah.

## Mode Ujian Terkunci

Pengganti Safe Exam Browser untuk perangkat lama. Ujian berjalan dalam layar penuh. Setiap kali siswa keluar, pengawas diberi tahu; tetap di luar dihitung lagi tiap 20 detik. Satu siswa hanya bisa memakai satu perangkat, pintasan keyboard dan salin-tempel diblokir, dan nama siswa tercetak samar di lembar soal. Pada pelanggaran ke-3 ujian ditutup otomatis dan siswa ditandai **curang**; guru bisa membukanya kembali.

> Halaman web **tidak bisa mengunci** perangkat. Mode ini mendeteksi dan memberi sanksi, bukan mencegah. Untuk komputer lab Windows, unduh peluncur kiosk di halaman Pengawasan (belum diuji di Windows asli). Pengawas tetap diperlukan. iPhone tidak mendukung layar penuh.

Browser minimal sekitar Chrome 88, Firefox 78, Safari 14.1. Diuji di Chromium 88, 109, dan terbaru; Firefox dan Safari lama belum diuji.

## Teknologi

- **Frontend:** SvelteKit 3 (SPA statis), Svelte 5, TypeScript, Tailwind CSS v4
- **Backend:** Go 1.26, Echo v4, Gorilla WebSocket, pgx v5
- **Database:** PostgreSQL 15

## Menjalankan untuk pengembangan

Butuh Go 1.26+, Node 22.17+, pnpm, dan Docker.

```bash
cd backend
docker compose up -d          # PostgreSQL di 127.0.0.1:1234
cp .env.example .env          # isi JWT_SECRET (openssl rand -hex 32), ADMIN_EMAIL, ADMIN_PASSWORD
set -a; . ./.env; set +a
go run ./cmd/server           # http://localhost:8080, migrasi berjalan otomatis
```

```bash
cd frontend
pnpm install
pnpm dev                      # http://localhost:5173
```

Akun admin pertama dibuat dari `ADMIN_EMAIL` dan `ADMIN_PASSWORD`. Akun demo hanya dibuat bila `SEED_DEMO=true`; jangan aktifkan di sekolah.

## Test

```bash
cd backend && TEST_DATABASE_URL=postgres://... go test -p 1 ./...   # database kosong khusus test, isinya dihapus
cd frontend && pnpm check && pnpm test && pnpm build
./e2e.sh   # tes UI penuh; butuh Docker dan `pnpm exec playwright install chromium`
```

## Deploy ke VM Linux

```bash
sh deploy/build-bundle.sh     # menghasilkan deploy/examify-bundle.tar.gz
```

Salin ke VM Debian 12+ atau Ubuntu Server, ekstrak, lalu jalankan `install.sh`. Langkah lengkap, backup, dan batasan ada di [docs/DEPLOY_VM.md](docs/DEPLOY_VM.md).

Instalasi bawaan memakai HTTP tanpa enkripsi: gunakan jaringan ujian terpisah dan jangan diekspos ke internet.

## Membuat OVA (VirtualBox)

Repo ini tidak menyertakan `examify.ova`; buat sendiri dengan satu perintah. Hasilnya VM Debian 12 siap impor yang jalan tanpa internet.

**Butuh:** Linux amd64 dengan VirtualBox 7, pnpm, Node 22.17+, Go 1.26 atau Docker, `curl`, `ssh`, `python3`, internet, dan sekitar 10 GB ruang kosong. Port 2222 dan 8123 harus bebas.

```bash
git clone https://github.com/azlan07/ExamCuy.git
cd ExamCuy
sh deploy/build-ova.sh
```

Skrip membangun aplikasi, mengunduh image resmi Debian (sekitar 270 MB) dan memeriksa checksum-nya, menyiapkan VM sementara, lalu mengekspornya. Lamanya sekitar 6 menit, tergantung internet.

| Hasil | Isi |
|---|---|
| `deploy/examify.ova` | VM siap impor, sekitar 460 MB |
| `deploy/examify.ova.sha256` | Checksum untuk memeriksa salinan |

Setelah itu:

1. Di VirtualBox, pilih **File > Import Appliance**, lalu buka `examify.ova`.
2. Ubah jaringan VM ke **Bridged Adapter**.
3. Nyalakan. Alamat untuk siswa dan kata sandi admin tampil di layar VM. Kata sandi dibuat acak di setiap instalasi.

Panduan lengkap, IP tetap, backup, dan cara memperbarui: [docs/VIRTUALBOX.md](docs/VIRTUALBOX.md).

Nama berkas, service, dan database masih `examify` supaya instalasi lama tetap bisa di-upgrade.

## Kapasitas terukur

150 siswa simulasi di VM Debian 12 (2 vCPU / 2 GB, host Ryzen 5 3500U): tanpa kegagalan. Diukur 21 Desember 2026, sebelum fitur media dan analisis ditambahkan.

| Operasi serentak (p95) | Waktu |
|---|---|
| Buka halaman | 8,8 s |
| Login | 5,7 s |
| Mulai ujian | 0,6 s |
| Simpan jawaban | 5 ms |
| Submit | 3,6 s |

Diuji lewat jaringan virtual, bukan Wi-Fi atau perangkat asli. Lakukan uji coba di sekolah sebelum hari ujian.

## Struktur

```
backend/    API, WebSocket, migrasi SQL
frontend/   aplikasi web dan tes UI
deploy/     bundel, installer, service, backup, pembuat OVA
docs/       PRD, fitur, sistem desain, kaidah UI, deploy, audit
contoh_*.csv   contoh berkas impor soal
```

## Dokumentasi

[PRD](docs/PRD.md) · [Fitur](docs/FEATURES.md) · [Sistem desain](docs/DESIGN_SYSTEM.md) · [Kaidah UI](docs/UI_GUIDELINES.md) · [Deploy](docs/DEPLOY_VM.md) · [VirtualBox](docs/VIRTUALBOX.md)

`DOKUMENTASI_LENGKAP.md` dan `blueprint.md` adalah dokumen lama yang tidak akurat lagi.

## Kredit

© 2026 cuyexam. Dibuat oleh [utiedev](https://utiedev.web.id).
