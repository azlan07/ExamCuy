> **Dokumen lama dan tidak akurat lagi.** Jangan dipakai sebagai acuan. Lihat [README](./README.md), [PRD](./docs/PRD.md), [daftar fitur](./docs/FEATURES.md), dan [panduan deploy](./docs/DEPLOY_VM.md).

# 📖 DOKUMENTASI LENGKAP SISTEM & PANDUAN PENGUJIAN END-TO-END
# Examify CBT Platform (Computer-Based Test & Real-Time Proctoring)

Dokumen ini merupakan integrasi menyeluruh dari seluruh spesifikasi teknis, arsitektur sistem, skema basis data, inventaris direktori, spesifikasi fitur per peran, panduan instalasi, serta skenario pengujian (*end-to-end testing walkthrough*) dari login awal hingga publikasi nilai untuk seluruh peran (*role*).

---

## DAFTAR ISI
1. [Ringkasan Eksekutif Proyek](#1-ringkasan-eksekutif-proyek)
2. [Struktur Direktori & Inventaris Berkas](#2-struktur-direktori--inventaris-berkas)
3. [Tumpukan Teknologi (Tech Stack)](#3-tumpukan-teknologi-tech-stack)
4. [Skema Database PostgreSQL & Migrasi Terurut](#4-skema-database-postgresql--migrasi-terurut)
5. [Spesifikasi Seluruh Fitur Berdasarkan Peran (Role)](#5-spesifikasi-seluruh-fitur-berdasarkan-peran-role)
6. [Arsitektur Sistem & Alur Kerja Teknis](#6-arsitektur-sistem--alur-kerja-teknis)
7. [Panduan Setup & Instalasi (Backend & Frontend)](#7-panduan-setup--instalasi-backend--frontend)
8. [Alur Pengujian End-to-End Lengkap (Semua Role)](#8-alur-pengujian-end-to-end-lengkap-semua-role)
   - [A. Kredensial Default Pengujian](#a-kredensial-default-pengujian)
   - [B. Skenario 1: Pengujian Role Administrator (User Management)](#b-skenario-1-pengujian-role-administrator-user-management)
   - [C. Skenario 2: Pengujian Role Guru (Bank Soal & Persiapan Ujian)](#c-skenario-2-pengujian-role-guru-bank-soal--persiapan-ujian)
   - [D. Skenario 3: Pengujian Role Siswa (Pelaksanaan Ujian & Anti-Cheat)](#d-skenario-3-pengujian-role-siswa-pelaksanaan-ujian--anti-cheat)
   - [E. Skenario 4: Pengujian Role Pengawas (Live Proctoring Real-time)](#e-skenario-4-pengujian-role-pengawas-live-proctoring-real-time)
   - [F. Skenario 5: Pengujian Role Guru (Koreksi Esai & Publikasi Nilai)](#f-skenario-5-pengujian-role-guru-koreksi-esai--publikasi-nilai)
   - [G. Skenario 6: Pengujian Siswa (Evaluasi Akhir & Lembar Pembahasan)](#g-skenario-6-pengujian-siswa-evaluasi-akhir--lembar-pembahasan)
9. [Troubleshooting & Solusi Kendala Operasional](#9-troubleshooting--solusi-kendala-operasional)

---

## 1. Ringkasan Eksekutif Proyek

**Examify** adalah platform Computer-Based Test (CBT) modern yang dirancang untuk institusi pendidikan dan asesmen profesional berskala besar. Sistem ini mengintegrasikan:
- **Pengawasan Waktu Nyata (*Real-time Proctoring*)**: Pemantauan presensi dan pelanggaran siswa detik-demi-detik melalui koneksi WebSocket persisten.
- **Integritas Ujian Tinggi**: Proteksi *Safe Exam Browser* (SEB), pelarangan *copy-paste*, deteksi *window blur* / pindah tab, serta penguncian tombol pintas *developer tools*.
- **Autosave Tangguh (*Resilient Autosave*)**: Sinkronisasi jawaban seketika ($400\text{ ms}$ debounce) dengan antrean cadangan *offline* lokal jika koneksi terputus tiba-tiba.
- **Performa Skala Besar**: *In-memory auto-grading* ($O(1)$ Hash Map) tanpa bottleneck $N+1$ query DB, *database connection pooling* hingga 50-100 koneksi concurrent, dan indeks performa tinggi.
- **Arsitektur Hibrida**: Kolaborasi harmonis antara REST API (Echo Go), WebSocket Hub (Gorilla), gRPC Service port 9090, dan Single Page Application (SvelteKit + Svelte 5 Runes).

---

## 2. Struktur Direktori & Inventaris Berkas

```
exam/
├── backend/                              # Server-side Golang
│   ├── cmd/
│   │   ├── server/main.go                # Entrypoint HTTP Echo, WS Hub, gRPC, & graceful shutdown
│   │   └── seeder/main.go                # CLI seeder dummy soal & kategori
│   ├── internal/
│   │   ├── auth/                         # JWT Manager (Generate, Validate, Refresh) & Unit Tests
│   │   ├── config/                       # Load konfigurasi environment variable (.env)
│   │   ├── database/                     # Pgxpool, connection limits, & auto-migration sync
│   │   ├── grpc/                         # Server gRPC Engine & protobuf handler
│   │   ├── handler/                      # HTTP Handlers: Auth, Exam, Question, Category, User
│   │   ├── middleware/                   # JWTAuth, RoleAuth, SEBGuard, RateLimiter & Unit Tests
│   │   ├── model/                        # Domain structs (User, Exam, Question, Option, Answer, dll)
│   │   └── ws/                           # Gorilla WS Hub (Heartbeat, Ping/Pong 54s/60s, Sync)
│   ├── sql/
│   │   └── migrations/                   # 13 migrasi SQL terurut (001_init s/d 013_performance)
│   ├── docker-compose.yml                # Orkestrasi PostgreSQL 15 (Port 1234) & Redis 7 (Port 6379)
│   ├── .env.example                      # Template konfigurasi environment backend
│   ├── .gitignore                        # Proteksi binary build, test binary, dan env
│   └── go.mod & go.sum                   # Manifest dependensi modul Go
│
├── frontend/                             # Client-side SvelteKit (Svelte 5)
│   ├── src/
│   │   ├── routes/                       # Routing halaman berbasis file
│   │   │   ├── +layout.svelte            # Shell global, navbar, badge koneksi & SEB
│   │   │   ├── +page.svelte              # Landing page publik CBT
│   │   │   ├── login/+page.svelte        # Form autentikasi & SEB detection
│   │   │   ├── admin/users/              # Manajemen akun & hierarki otorisasi
│   │   │   ├── teacher/dashboard/        # Dasbor pengawasan (Live Proctoring)
│   │   │   ├── teacher/bank-soal/        # Repositori bank soal, filter kategori, editor Tiptap
│   │   │   ├── teacher/persiapan-ujian/  # Wizard persiapan ujian (Meta, Soal, Peserta CSV)
│   │   │   ├── teacher/grading/          # Antarmuka penilaian manual soal esai
│   │   │   ├── student/dashboard/        # Dasbor ujian aktif siswa
│   │   │   └── student/exam/[id]/        # Runner ujian siswa + proteksi anti-curang
│   │   ├── lib/
│   │   │   ├── components/               # Komponen UI modular (RoleGuard, Tiptap, Shadcn)
│   │   │   ├── services/                 # Service WebSocket (offline queue, backoff)
│   │   │   ├── stores/                   # State reaktif Svelte 5 Runes ($state, auth)
│   │   │   ├── config.ts                 # Sentralisasi URL API & WebSocket gateway
│   │   │   └── types/                    # Definisi TypeScript komprehensif
│   ├── package.json                      # Dependensi pustaka frontend Node.js
│   ├── svelte.config.js                  # Konfigurasi compiler SvelteKit
│   └── vite.config.ts                    # Konfigurasi bundler Vite
│
├── DOKUMENTASI_LENGKAP.md                # Dokumen induk panduan teknis & pengujian sistem
├── DOKUMENTASI_SISTEM.md                 # Dokumentasi arsitektur sistem
├── ANALISIS_PROJECT_EXAM.md              # Laporan audit komparatif mendalam
└── README.md                             # Quickstart panduan cepat repositori
```

---

## 3. Tumpukan Teknologi (Tech Stack)

### A. Backend
| Komponen | Teknologi | Peran & Keunggulan |
|---|---|---|
| **Bahasa Pemrograman** | Go (Golang) v1.22+ / v1.26 | Kompilasi binary native, konsumsi memori rendah, goroutine concurrency tinggi. |
| **Web Router** | Labstack Echo v4 | Router radix-tree berkecepatan tinggi dengan integrasi middleware tangguh. |
| **Database Engine** | PostgreSQL 15 (Alpine) | Penyimpanan relasional ACID dengan dukungan tipe data `JSONB` dan `UUID`. |
| **Connection Pooling** | `jackc/pgx/v5` (`pgxpool`) | Pool koneksi database dinamis (50-100 koneksi) dengan daur ulang koneksi otomatis. |
| **Real-time Protocol** | Gorilla WebSocket v1.5.3 | Protokol WebSocket persisten dengan ping/pong heartbeat, write deadlining, dan anti-leak. |
| **Microservice RPC** | gRPC (`google.golang.org/grpc`) | Layanan RPC port `9090` untuk throughput komunikasi data antar-mesin. |
| **Autentikasi** | `golang-jwt/jwt/v5` & `bcrypt` | Access Token 15 menit, Refresh Token 7 hari, password hashing bcrypt standar industri. |
| **Proteksi Serangan** | Token-bucket Rate Limiter | Membatasi login (maks 5 req/menit per IP) dan upload CSV (maks 10 req/menit per IP). |
| **Kontainerisasi** | Docker & Docker Compose | Isolasi PostgreSQL (port host `1234`) dan Redis (port `6379`). |

### B. Frontend
| Komponen | Teknologi | Peran & Keunggulan |
|---|---|---|
| **Framework Web** | SvelteKit v2 & Svelte 5 | Reaktivitas native berbasis **Runes** (`$state`, `$derived`, `$effect`), zero virtual DOM overhead. |
| **Bahasa & Compiler** | TypeScript v5 & Vite v5/v8 | Type-safety ketat terverifikasi (`0 errors, 0 warnings` pada `pnpm check`). |
| **Komponen UI** | Bits UI / Shadcn Svelte | Desain modern, aksesibel (WAI-ARIA), konsisten dengan dukungan Dark/Light theme. |
| **Rich Text Editor** | Tiptap Editor v3 | Editor visual untuk pembuatan soal teks tebal, miring, tabel, dan formula. |
| **Ikonografi** | Lucide Svelte | Paket ikon vektor modern yang ringan dan seragam. |
| **Manipulasi Berkas** | ExcelJS & CSV Parser | Ekspor rekapitulasi nilai ujian ke Excel (`.xlsx`) dan parser CSV peserta ujian. |

---

## 4. Skema Database PostgreSQL & Migrasi Terurut

Aplikasi menggunakan 13 skrip migrasi SQL terurut yang dieksekusi secara atomik:

```mermaid
erDiagram
    USERS ||--o{ EXAMS : "creates"
    USERS ||--o{ QUESTION_BANK : "creates"
    USERS ||--o{ EXAM_PARTICIPANTS : "enrolls"
    USERS ||--o{ STUDENT_ANSWERS : "submits"
    USERS ||--o{ EXAM_RESULTS : "receives"
    USERS ||--o{ AUDIT_LOGS : "logs"

    QUESTION_BANK ||--o{ OPTIONS : "has"
    QUESTION_BANK ||--o{ MATCH_PAIRS : "has"
    QUESTION_BANK ||--o{ EXAM_QUESTIONS : "referenced in"

    EXAMS ||--o{ EXAM_QUESTIONS : "contains"
    EXAMS ||--o{ EXAM_PARTICIPANTS : "has"
    EXAMS ||--o{ STUDENT_ANSWERS : "contains"
    EXAMS ||--o{ EXAM_RESULTS : "produces"
    EXAMS ||--o{ AUDIT_LOGS : "tracks"

    USERS {
        uuid id PK
        string email UK
        string name
        string password
        string role
        boolean is_active
        timestamp created_at
    }

    QUESTION_BANK {
        uuid id PK
        uuid created_by FK
        string type
        string title
        text content
        int default_points
        string_array tags
        boolean is_active
    }

    OPTIONS {
        uuid id PK
        uuid question_id FK
        string label
        text text
        boolean is_correct
        int sort_order
    }

    MATCH_PAIRS {
        uuid id PK
        uuid question_id FK
        text left_text
        text right_text
        int sort_order
    }

    EXAMS {
        uuid id PK
        string title
        text description
        int duration
        int passing_score
        string status
        boolean shuffle
        boolean seb_required
        string token
        uuid created_by FK
    }

    EXAM_PARTICIPANTS {
        uuid exam_id PK,FK
        uuid user_id PK,FK
        string status
        timestamp started_at
        timestamp submitted_at
        timestamp last_heartbeat_at
        inet ip_address
        text user_agent
        int cheat_count
    }

    STUDENT_ANSWERS {
        uuid id PK
        uuid exam_id FK
        uuid user_id FK
        uuid question_id FK
        jsonb answer_data
        int score
        boolean is_correct
        boolean flagged
        timestamp answered_at
        int time_spent_seconds
    }

    EXAM_RESULTS {
        uuid exam_id PK,FK
        uuid user_id PK,FK
        int total_score
        decimal percentage
        boolean is_passed
        boolean is_published
    }

    AUDIT_LOGS {
        uuid id PK
        uuid exam_id FK
        uuid user_id FK
        string event_type
        jsonb event_data
        timestamp occurred_at
    }
```

### Indeks Performa Kritis (Migration 013):
1. `idx_exam_participants_status_heartbeat`: Mempercepat routine *heartbeat timeout* 30 detik tanpa scan seluruh tabel.
2. `idx_exam_participants_user_status`: Mempercepat pemuatan dashboard siswa dan validasi ujian aktif.
3. `idx_exam_participants_exam_status`: Mempercepat kalkulasi proctoring ujian guru.
4. `idx_student_answers_exam_user_q`: Menjamin upsert dan autosave jawaban siswa berjalan instan.
5. `idx_audit_logs_exam_occurred`: Mempercepat query proctoring log terurut mundur berdasarkan waktu.
6. `idx_users_email_lower`: Pencarian login email case-insensitive instan tanpa overhead CPU.

---

## 5. Spesifikasi Seluruh Fitur Berdasarkan Peran (Role)

### 1. Super Admin & Administrator (`/admin/*`)
* **Manajemen Pengguna Lengkap**: Melihat, mencari, menyaring, dan membuat akun pengguna baru (Siswa, Guru, Admin).
* **Hierarki Role Kriptis**: Admin tidak dapat memodifikasi Super Admin; mencegah eskalasi privilese ilegal.
* **Deaktivasi Akun Real-time (`is_active = false`)**: Menonaktifkan akun bermasalah. Token refresh dan login seketika ditolak dengan status HTTP 403 Forbidden.

### 2. Guru & Pengawas (`/teacher/*`)
* **Bank Soal Terpusat (`/teacher/bank-soal`)**:
  * Pengelompokan soal berbasis Kategori/Mata Pelajaran.
  * Tiga jenis soal: Pilihan Ganda (*Multiple Choice* hingga 5 opsi), Menjodohkan (*Matching Pairs* kiri-kanan), dan Esai Terbuka (*Essay*).
  * Editor format kaya Tiptap (tebal, miring, daftar, kutipan, tabel).
  * Penguncian Soal (*Question Lock*): Soal yang sedang aktif di ujian terkunci otomatis untuk menjaga integritas riwayat.
* **Perakitan & Jadwal Ujian (`/teacher/persiapan-ujian`)**:
  * Konfigurasi Parameter: Durasi (menit), KKM (passing score), acak soal (*shuffle*), acak opsi, dan proteksi Safe Exam Browser (SEB).
  * Pemilihan Soal: Memilih dari Bank Soal dengan kemampuan *override* poin nilai per soal.
  * Manajemen Peserta: Pendaftaran manual via checkbox atau **Import Peserta CSV Massal** (dilengkapi preview modal).
  * Publikasi Ujian: Menghasilkan **Token Ujian 6 Karakter** (misal: `XY7890`) untuk dibagikan ke siswa.
* **Pengawasan Waktu Nyata / Live Proctoring (`/teacher/dashboard`)**:
  * Metrik Siswa Aktif dan akumulasi insiden pelanggaran.
  * Indikator status live per siswa: Hijau (Aktif), Kuning (Idle), Abu-abu (Offline).
  * Rekam data IP Address dan User Agent browser siswa.
  * Feed Log Audit: Menerima notifikasi langsung via WebSocket saat siswa berpindah tab, membuka DevTools, atau paste teks.
* **Koreksi Esai & Rekapitulasi Nilai (`/teacher/grading`)**:
  * Antarmuka koreksi jawaban esai siswa dengan input nilai poin dan umpan balik guru.
  * Tombol **Publikasi Hasil Ujian** untuk membuka akses nilai ke siswa.
  * Unduh rekapitulasi nilai seluruh kelas ke format Microsoft Excel (`.xlsx`).

### 3. Siswa (`/student/*`)
* **Dasbor Ujian (`/student/dashboard`)**: Daftar ujian yang ditugaskan, status pengerjaan, dan sisa kesempatan mencoba.
* **Gerbang Token Ujian**: Mewajibkan input 6 digit token dari pengawas sebelum naskah ujian dibuka.
* **Lembar Ujian Interaktif (`/student/exam/[id]`)**:
  * Pengacakan Soal Deterministik: Urutan soal tetap konsisten bagi siswa meskipun halaman di-refresh.
  * Navigasi Palet Nomor Soal: Warna penanda Hijau (Dijawab), Kuning (Ragu-ragu), Abu-abu (Belum Dijawab).
  * *Debounced Autosave*: Jawaban tersimpan otomatis ke server dalam 400 milidetik via WebSocket.
  * *Offline Queue Resilience*: Jika koneksi Wi-Fi putus, antrean jawaban disimpan di memori/localStorage dan disinkronkan otomatis saat online kembali.
  * Mesin Anti-Curang: Deteksi otomatis jika jendela peramban diminimalkan, membuka tab baru, atau klik kanan.
* **Lembar Hasil & Pembahasan (`/student/exam/[id]/result`)**:
  * Rekapitulasi skor, persentase nilai, status kelulusan (LULUS / TIDAK LULUS), dan lembar evaluasi pembahasan dari guru (jika ujian telah dipublikasikan).

---

## 6. Arsitektur Sistem & Alur Kerja Teknis

```mermaid
sequenceDiagram
    autonumber
    actor Siswa as Siswa (Browser)
    participant FE as SvelteKit App
    participant BE as Go Echo Server
    participant WS as WebSocket Hub
    participant DB as PostgreSQL 15
    actor Guru as Guru / Pengawas

    Note over Siswa, Guru: 1. Autentikasi & Mulai Ujian
    Siswa->>FE: Input Email & Password
    FE->>BE: POST /api/v1/auth/login (Rate Limiter: 5/min)
    BE->>DB: Query User (LOWER(email), is_active=TRUE)
    BE-->>FE: Return Access Token (15m) & Refresh Token (7d)
    Siswa->>FE: Input Token Ujian di Dashboard
    FE->>BE: POST /api/v1/exams/:id/start
    BE->>DB: Upsert exam_participants (status='started')
    BE-->>FE: Return Daftar Soal Teracak & Durasi
    FE->>WS: Connect /api/v1/ws?exam_id=...
    WS-->>FE: Connected (Ping 54s / Pong 60s)
    WS->>Guru: Broadcast "student_status": active (IP, UA)

    Note over Siswa, Guru: 2. Pengerjaan Ujian Real-time
    loop Pengerjaan Soal
        Siswa->>FE: Pilih Jawaban (Pilihan Ganda / Matching / Esai)
        FE->>FE: Debounce 400ms per soal
        FE->>WS: {"type": "sync_answer", "payload": {q_id, answer, flagged, time_spent}}
        WS->>DB: Secure Upsert student_answers (WHERE status='started')
        FE->>FE: Tandai Indikator "Tersimpan" Hijau
    end

    Note over Siswa, Guru: 3. Deteksi Kecurangan (Anti-Cheat Engine)
    alt Siswa Pindah Tab / Buka Devtools
        FE->>WS: {"type": "cheat_log", "payload": {"event": "tab_hidden"}}
        WS->>DB: INSERT INTO audit_logs & cheat_count + 1
        WS->>Guru: Broadcast "cheat_warning" ke Dashboard Pengawas
    end

    Note over Siswa, Guru: 4. Pengumpulan & Auto-Grading Instan
    Siswa->>FE: Klik "Kumpulkan Ujian"
    FE->>BE: POST /api/v1/exams/:id/submit
    BE->>DB: Atomic Transaction: Simpan Jawaban & status='submitted'
    BE-->>FE: Return "Ujian berhasil disubmit"
    
    par Async In-Memory Auto-Grading
        BE->>DB: Batch Prefetch Kunci Opsi & Match Pairs (2 Query)
        BE->>BE: Grading 100% In-Memory (O(1) Hash Map)
        BE->>DB: Batch Update Nilai & Upsert exam_results
    end

    Note over Siswa, Guru: 5. Koreksi Esai & Rilis Nilai
    Guru->>BE: POST /api/v1/exams/grading/submit (Beri Nilai Esai)
    DB->>DB: Update total skor & status kelulusan
    Guru->>BE: PATCH /api/v1/exams/:id/publish-results
    BE->>DB: UPDATE exam_results SET is_published=TRUE
    Siswa->>FE: Buka Lembar Nilai (/result)
    FE->>BE: GET /api/v1/exams/:id/result
    BE-->>FE: Skor Akhir, Status LULUS, & Pembahasan
```

---

## 7. Panduan Setup & Instalasi (Backend & Frontend)

### Prasyarat Sistem (Prerequisites)
* **Docker & Docker Compose** (v20+ / Docker Desktop).
* **Go** (Golang v1.22+).
* **Node.js** (v18.x / v20.x LTS) & **pnpm** (`npm i -g pnpm`).

---

### Langkah 1: Setup Basis Data & Cache (Docker Compose)
Buka terminal pada direktori `backend/`:
```bash
cd ExamCuy/backend
docker compose up -d
```
Verifikasi container:
```bash
docker compose ps
```
*Pastikan `exam-postgres` berjalan di port `1234:5432` dan `exam-redis` di port `6379:6379` dengan status `healthy`.*

---

### Langkah 2: Setup & Jalankan Server Backend (Go)
1. Salin template `.env.example`:
   ```bash
   cp .env.example .env
   ```
2. Pastikan isi konfigurasi `.env`:
   ```env
   PORT=8080
   GRPC_PORT=9090
   DATABASE_URL=postgres://exam:exam_secret@localhost:1234/exam_db?sslmode=disable
   DB_MAX_CONNS=50
   DB_MIN_CONNS=10
   REDIS_ADDR=localhost:6379
   JWT_SECRET=exam-jwt-secret-change-in-production
   ```
3. Jalankan server:
   ```bash
   go run cmd/server/main.go
   ```
   *Server otomatis mendeteksi migrasi SQL, mengaplikasikan indeks performa, melakukan auto-seed akun demo, dan membuka HTTP port `:8080` serta gRPC port `:9090`.*

---

### Langkah 3: Setup & Jalankan Antarmuka Frontend (SvelteKit)
1. Buka jendela terminal baru pada direktori `frontend/`:
   ```bash
   cd ExamCuy/frontend
   pnpm install
   ```
2. Jalankan server pengembangan Vite:
   ```bash
   pnpm dev
   ```
3. Buka peramban di alamat: **`http://localhost:5173`**.

---

## 8. Alur Pengujian End-to-End Lengkap (Semua Role)

### A. Kredensial Default Pengujian

| Peran (*Role*) | Email | Password | Kegunaan Pengujian |
|---|---|---|---|
| **Guru / Pengawas** | `teacher@examify.com` | `password` | Manajemen Bank Soal, Persiapan Ujian, Live Proctoring, Koreksi Esai |
| **Siswa** | `siswa@examify.com` | `password` | Mengerjakan Ujian, Uji Autosave, Uji Anti-Curang, Lembar Nilai |
| **Admin** | *(Buat via Register / DB)* | `password` | Uji Manajemen Akun Pengguna & Deaktivasi User |

---

### B. Skenario 1: Pengujian Role Administrator (User Management)

1. **Akses Login**: Buka `http://localhost:5173/login`. Masuk menggunakan akun admin.
2. **Buka Menu Pengguna**: Navigasikan ke `/admin/users`.
3. **Tambah Pengguna Baru**:
   - Klik tombol **Tambah Pengguna**.
   - Masukkan Nama: `Siswa Baru Test`, Email: `siswa.baru@examify.com`, Password: `password`, Role: `student`.
   - Klik **Simpan**. Verifikasi akun baru muncul di tabel daftar pengguna.
4. **Uji Deaktivasi Akun**:
   - Pada baris akun `siswa.baru@examify.com`, klik tombol **Nonaktifkan (Deactivate)**.
   - Status akun berubah menjadi nonaktif (`is_active = false`).
5. **Verifikasi Penolakan Login**:
   - Buka tab *Incognito* / *Private Browser*, coba login dengan `siswa.baru@examify.com` / `password`.
   - **Hasil yang Diharapkan**: Sistem menampilkan pesan error: *"Akun Anda telah dinonaktifkan oleh administrator"* (HTTP 403 Forbidden).

---

### C. Skenario 2: Pengujian Role Guru (Bank Soal & Persiapan Ujian)

1. **Login Guru**: Buka `http://localhost:5173/login`. Masuk dengan `teacher@examify.com` / `password`.
2. **Kelola Bank Soal (`/teacher/bank-soal`)**:
   - Klik **Tambah Kategori**: Masukkan nama *"Ujian Akhir Semester (UAS)"*.
   - **Buat Soal 1 (Pilihan Ganda)**:
     - Tipe: Pilihan Ganda.
     - Pertanyaan: *"Ibukota negara Indonesia saat ini adalah?"*.
     - Opsi: A. Surabaya, B. Jakarta, C. Bandung, D. Medan.
     - Tandai **B (Jakarta)** sebagai kunci jawaban benar. Bobot: 10 poin. Simpan.
   - **Buat Soal 2 (Menjodohkan / Matching)**:
     - Tipe: Menjodohkan.
     - Pasangan 1: `HTML` $\leftrightarrow$ `Struktur Web`.
     - Pasangan 2: `CSS` $\leftrightarrow$ `Desain & Gaya Tampilan`.
     - Pasangan 3: `JavaScript` $\leftrightarrow$ `Interaktivitas & Logika`.
     - Bobot: 15 poin. Simpan.
   - **Buat Soal 3 (Esai)**:
     - Tipe: Esai.
     - Pertanyaan: *"Jelaskan mengapa autosave berbasis WebSocket lebih efisien dibanding HTTP polling!"*.
     - Bobot: 25 poin. Simpan.
3. **Rakit Paket Ujian (`/teacher/persiapan-ujian`)**:
   - Klik **Buat Sesi Ujian Baru**.
   - **Tab Parameter**: Judul: *"UAS Pemrograman Web"*, Durasi: `60` menit, KKM: `70`, Acak Soal: `Aktif`, SEB: `Nonaktif`.
   - **Tab Soal**: Centang ketiga soal yang baru dibuat di atas.
   - **Tab Peserta**: Centang nama siswa `SISWA DEMO` (`siswa@examify.com`).
   - Klik tombol **Publikasikan Ujian (Publish)**.
   - **Salin Token Ujian**: Sistem akan menampilkan token ujian 6 digit (misal: `X8K2M1`). Catat token ini untuk siswa.

---

### D. Skenario 3: Pengujian Role Siswa (Pelaksanaan Ujian & Anti-Cheat)

1. **Login Siswa**: Buka tab peramban baru di `http://localhost:5173/login`. Masuk dengan `siswa@examify.com` / `password`.
2. **Pilih Ujian di Dashboard (`/student/dashboard`)**:
   - Terlihat kartu ujian *"UAS Pemrograman Web"*.
   - Klik tombol **Mulai Ujian**.
3. **Input Token Ujian**: Masukkan 6 digit token yang diberikan oleh Guru, lalu klik **Konfirmasi Token**.
4. **Mengerjakan Lembar Ujian (`/student/exam/[id]`)**:
   - Perhatikan timer hitung mundur bergerak di pojok kanan atas.
   - **Jawab Soal 1 (Pilihan Ganda)**: Pilih opsi jawaban. Perhatikan indikator nomor soal di palet berubah menjadi hijau dan status bertuliskan *"Tersimpan"*.
   - **Jawab Soal 2 (Menjodohkan)**: Pasangkan dropdown pernyataan kiri dengan kanan.
   - **Jawab Soal 3 (Esai)**: Ketikkan jawaban esai di kotak teks editor.
   - Uji tombol **Ragu-ragu (Flag)**: Nomor soal berubah warna menjadi kuning.
5. **Uji Simulasi Anti-Curang (Anti-Cheat Engine)**:
   - Pindahkan fokus kursor ke jendela atau tab lain (*window blur* / ganti tab).
   - Kembali ke tab ujian. Sistem akan memunculkan dialog peringatan: *"Peringatan: Anda terdeteksi meninggalkan halaman ujian!"*.
6. **Uji Ketahanan Jaringan (Offline Resilience)**:
   - Matikan koneksi internet (atau set *Offline* di DevTools Network tab).
   - Ubah jawaban pada salah satu soal.
   - Muncul notifikasi kuning: *"Koneksi terputus - Mode Offline (Jawaban diantrekan)"*.
   - Nyalakan kembali koneksi internet. Indikator berubah menjadi hijau *"Kembali Online - Jawaban berhasil disinkronkan"*.
7. **Pengumpulan Jawaban**: Klik tombol **Kumpulkan Ujian**, lalu konfirmasi dialog pengumpulan. Ujian berhasil diserahkan.

---

### E. Skenario 4: Pengujian Role Pengawas (Live Proctoring Real-time)

1. Kembali ke peramban Guru pada halaman **Dasbor Pengawas (`/teacher/dashboard`)**.
2. **Pantau Siswa Aktif**:
   - Terlihat baris siswa `SISWA DEMO` (`siswa@examify.com`).
   - Indikator status: Menampilkan status terkini (*Active* saat mengerjakan, *Submitted* saat selesai).
   - Kolom IP Address dan User Agent peramban siswa terdata lengkap.
   - Kolom **Pelanggaran (Cheat Count)**: Menampilkan angka pelanggaran yang dilakukan siswa saat meninggalkan tab pada Skenario 3.
   - Feed **Log Audit**: Menampilkan rekaman detik kejadian insiden kecurangan secara transparan.

---

### F. Skenario 5: Pengujian Role Guru (Koreksi Esai & Publikasi Nilai)

1. **Buka Koreksi Esai (`/teacher/grading`)**:
   - Pilih paket ujian *"UAS Pemrograman Web"*.
   - Muncul jawaban esai dari siswa `SISWA DEMO`.
2. **Berikan Nilai Manual**:
   - Baca teks esai siswa.
   - Berikan skor (misal: `20` dari maksimal `25` poin).
   - Masukkan catatan feedback guru (misal: *"Penjelasan sangat baik dan tepat"*).
   - Klik **Simpan Penilaian Esai**.
3. **Publikasi Hasil Ujian**:
   - Masuk ke ringkasan nilai ujian.
   - Klik tombol **Publikasikan Nilai ke Siswa**.
   - Klik tombol **Ekspor ke Excel** untuk mengunduh laporan nilai berformat `.xlsx`.

---

### G. Skenario 6: Pengujian Siswa (Evaluasi Akhir & Lembar Pembahasan)

1. Kembali ke akun Siswa di `http://localhost:5173/student/dashboard`.
2. Pada kartu ujian *"UAS Pemrograman Web"*, status telah berubah menjadi **"Hasil Tersedia"**.
3. Klik kartu ujian untuk membuka lembar evaluasi `/student/exam/[id]/result`:
   - Terlihat skor total yang diperoleh siswa.
   - Tampil persentase nilai dan lencana status **LULUS** (karena total nilai melampaui KKM 70).
   - Siswa dapat meninjau lembar pembahasan tiap butir soal, melihat jawaban mereka, kunci jawaban yang benar, serta nilai perolehan esai dari guru.

---

## 9. Troubleshooting & Solusi Kendala Operasional

### 1. Database Connection Refused (`localhost:1234`)
* **Gejala**: Go backend gagal start dengan pesan `connection refused`.
* **Penyebab**: Container PostgreSQL belum aktif atau port mapping terhambat.
* **Solusi**:
  ```bash
  cd backend
  docker compose down -v
  docker compose up -d
  docker compose ps
  ```
  Pastikan container `exam-postgres` berstatus `Up (healthy)`.

### 2. Error HTTP 429 Too Many Requests
* **Gejala**: Saat mencoba login berulang-ulang muncul pesan *"Batas percobaan login terlampaui"*.
* **Penyebab**: Rate limiter membatasi percobaan login maksimal 5 kali per menit per IP untuk mencegah serangan brute-force.
* **Solusi**: Tunggu selama 60 detik agar token bucket terisi kembali, atau restart server backend.

### 3. Error HTTP 403 Safe Exam Browser Required
* **Gejala**: Siswa ditolak saat masuk ujian dengan notifikasi *"Safe Exam Browser required"*.
* **Penyebab**: Pengaturan ujian mengaktifkan opsi `seb_required = true`.
* **Solusi**: Kerjakan ujian melalui aplikasi Safe Exam Browser (SEB) resmi, atau matikan opsi SEB pada menu edit persiapan ujian di akun Guru.

### 4. Error HTTP 405 Method Not Allowed pada Import CSV
* **Penyebab**: Ketidaksesuaian metode HTTP antara frontend dan backend.
* **Status Terkini**: **Sudah Diperbaiki Permanen**. Backend sekarang mendukung baik metode `POST` maupun `PATCH` pada endpoint `/api/v1/exams/:id/import-csv` dengan proteksi rate limiter unggah berkas.

### 5. Port Frontend 5173 Sudah Digunakan
* **Gejala**: Vite dev server beralih otomatis ke port `5174`.
* **Solusi**: Frontend `src/lib/config.ts` otomatis mendeteksi port origin manapun dan mengarahkan panggilan API ke `http://localhost:8080` tanpa perlu konfigurasi manual.
