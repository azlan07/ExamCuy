# ExamCuy (Examify CBT)

Aplikasi ujian berbasis komputer (CBT) untuk sekolah, berjalan di jaringan lokal. Satu binary Go ditambah PostgreSQL, cukup di VM Linux 2 vCPU / 2 GB. Antarmuka berbahasa Indonesia.

## Fitur

**Siswa**
- Masuk dengan token ujian, timer, navigasi soal, tanda ragu-ragu.
- Jawaban tersimpan otomatis di perangkat dan server, tahan koneksi putus.
- Soal pilihan ganda, menjodohkan, esai, dan isian singkat.

**Guru**
- Bank soal dengan kategori, editor teks, dan impor CSV.
- Penyusunan ujian: jadwal, token, acak soal dan opsi, batas percobaan.
- Pantauan langsung, notifikasi pelanggaran, paksa kumpulkan.
- Penilaian otomatis dan manual, hitung ulang nilai, ekspor Excel.
- Guru hanya melihat soal dan ujian miliknya.

**Admin**
- Kelola akun dan impor siswa dari CSV (maksimal 500 baris).

## Mode Ujian Terkunci

Pengganti Safe Exam Browser untuk perangkat lama. Ujian berjalan dalam layar penuh. Setiap kali siswa keluar, pengawas diberi tahu. Pada pelanggaran ke-3 ujian ditutup otomatis dan siswa ditandai **curang**; guru bisa membukanya kembali.

> Halaman web **tidak bisa mengunci** perangkat. Mode ini mendeteksi dan memberi sanksi, bukan mencegah. Pengawas tetap diperlukan. iPhone tidak mendukung layar penuh.

Browser minimal sekitar Chrome 88, Firefox 78, Safari 14.1. Diuji di Chromium 90 dan Chromium terbaru; Firefox dan Safari lama belum diuji.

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

## Kapasitas terukur

150 siswa simulasi di VM Debian 12 (2 vCPU / 2 GB, host Ryzen 5 3500U): tanpa kegagalan.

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
deploy/     bundel, installer, service, backup
docs/       PRD, fitur, sistem desain, kaidah UI, deploy, audit
contoh_*.csv   contoh berkas impor soal
```

## Dokumentasi

[PRD](docs/PRD.md) · [Fitur](docs/FEATURES.md) · [Sistem desain](docs/DESIGN_SYSTEM.md) · [Kaidah UI](docs/UI_GUIDELINES.md) · [Deploy](docs/DEPLOY_VM.md)

`DOKUMENTASI_LENGKAP.md` dan `blueprint.md` adalah dokumen lama yang tidak akurat lagi.
