> **Dokumen lama dan tidak akurat lagi.** Jangan dipakai sebagai acuan. Lihat [README](./README.md), [PRD](./docs/PRD.md), [daftar fitur](./docs/FEATURES.md), dan [panduan deploy](./docs/DEPLOY_VM.md).

Berikut adalah dokumentasi alur kerja (workflow) terintegrasi yang menggabungkan seluruh optimasi, aturan bisnis, dan struktur database dari **Examify CBT Platform v2.0**. Dokumen ini dirancang agar Frontend (Svelte 5) dan Backend (Go/Echo) berjalan dalam sinkronisasi sempurna.

---

# 📘 Examify CBT v2.0 — Integrated Workflow & Architecture

## 1. Struktur Database (PostgreSQL)
Berikut adalah skema final yang mendukung pemisahan Bank Soal dan Soal Ujian, serta state machine ujian.

```sql
-- 1. Users & Roles
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    password TEXT NOT NULL, -- bcrypt
    role VARCHAR(20) NOT NULL CHECK (role IN ('super_admin', 'admin', 'teacher', 'student')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 2. Bank Soal (Global)
CREATE TABLE question_bank (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    created_by UUID NOT NULL REFERENCES users(id),
    type VARCHAR(50) NOT NULL CHECK (type IN ('multiple_choice', 'matching', 'essay')),
    title VARCHAR(255), content TEXT NOT NULL, -- Sanitized HTML
    default_points INT NOT NULL DEFAULT 1,
    tags TEXT[], is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE options (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    question_id UUID NOT NULL REFERENCES question_bank(id) ON DELETE CASCADE,
    label VARCHAR(10) NOT NULL, text TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL DEFAULT FALSE, sort_order INT DEFAULT 0
);

CREATE TABLE match_pairs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    question_id UUID NOT NULL REFERENCES question_bank(id) ON DELETE CASCADE,
    left_text TEXT NOT NULL, right_text TEXT NOT NULL, sort_order INT DEFAULT 0
);

-- 3. Sesi Ujian & Relasi
CREATE TABLE exams (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL, description TEXT,
    duration INT NOT NULL DEFAULT 120, -- menit
    created_by UUID NOT NULL REFERENCES users(id),
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'closed')),
    passing_score INT NOT NULL DEFAULT 0,
    shuffle BOOLEAN NOT NULL DEFAULT FALSE, seb_required BOOLEAN NOT NULL DEFAULT FALSE,
    start_time TIMESTAMPTZ, end_time TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE exam_questions (
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES question_bank(id), -- NO CASCADE
    sort_order INT NOT NULL DEFAULT 0,
    points INT, -- NULL = fallback ke default_points
    PRIMARY KEY (exam_id, question_id)
);

CREATE TABLE exam_participants (
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'registered' CHECK (status IN ('registered', 'started', 'submitted', 'graded')),
    started_at TIMESTAMPTZ, submitted_at TIMESTAMPTZ,
    PRIMARY KEY (exam_id, user_id)
);

-- 4. Eksekusi & Penilaian (Tambahan krusial untuk alur ujian)
CREATE TABLE student_answers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    exam_id UUID NOT NULL, user_id UUID NOT NULL, question_id UUID NOT NULL,
    answer_data JSONB NOT NULL, -- Format fleksibel sesuai tipe soal
    score INT, is_correct BOOLEAN,
    UNIQUE(exam_id, user_id, question_id)
);

CREATE TABLE exam_results (
    exam_id UUID NOT NULL, user_id UUID NOT NULL,
    total_score INT NOT NULL, percentage DECIMAL(5,2),
    is_passed BOOLEAN NOT NULL DEFAULT FALSE,
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (exam_id, user_id)
);
```

---

## 2. Middleware Stack (Backend Go/Echo)
Setiap request HTTP/WebSocket akan melewati pipeline ini secara berurutan:
1. **Logger** (Request/Response tracking)
2. **CORS** (Whitelist domain frontend)
3. **RateLimiter** (5 req/menit untuk login, 10 req/menit untuk upload)
4. **JWT Verify** (Ekstrak `user_id` & `role` → inject ke Echo Context)
5. **RequireRole** (Validasi hierarki: misal `RequireRole("admin", "super_admin")`)
6. **SEBGuard** *(Khusus route `/api/exams/session/*`)*: Validasi `User-Agent` mengandung signature SEB.

---

## 3. Alur Kerja Fitur (Step-by-Step)

### A. Autentikasi, SEB & Manajemen Token
**Tujuan:** Login aman, deteksi SEB, dan manajemen sesi tanpa interrupt.

*   **Frontend (Svelte 5):**
    1. User input email/password. Script mendeteksi `navigator.userAgent` untuk status SEB.
    2. Kirim `POST /api/auth/login` dengan payload `{email, password, is_seb: boolean}`.
    3. Terima token. Simpan di **Memory (Primary)** dan `sessionStorage` (Fallback).
    4. Tampilkan **Badge SEB** di Navbar (Hijau jika terdeteksi, Merah jika tidak).
    5. Setup interceptor Axios/Fetch: Jika token expired (401), trigger `POST /api/auth/refresh` di background. Jika refresh gagal, redirect ke login.
    6. Redirect user ke dashboard sesuai `role` dari JWT.
*   **Backend (Go):**
    1. Validasi kredensial. Cek `is_seb`. Jika ujian wajib SEB tapi `is_seb=false`, tolak.
    2. Generate Access Token (short-lived, misal 15m) & Refresh Token (long-lived, misal 7d).
    3. Endpoint `/api/auth/refresh` memvalidasi Refresh Token dan issue Access Token baru.

### B. Manajemen Bank Soal (Teacher/Admin)
**Tujuan:** CRUD soal global dengan proteksi integritas data.

*   **Frontend (Svelte 5):**
    1. Tampilkan list soal dengan filter `tags`, `type`. Tampilkan badge *"Dipakai di X ujian"*.
    2. Form edit menggunakan Tiptap Editor. Jika soal sudah dipakai di ujian `published`, **kunci form** (read-only) dan tampilkan notifikasi.
    3. Tombol **Clone** (duplikasi) dan **Arsip** (soft delete).
*   **Backend (Go):**
    1. `POST/PUT /api/questions`: Terima payload HTML. **Wajib sanitasi** menggunakan `bluemonday` sebelum save ke DB.
    2. `PUT/DELETE /api/questions/:id`: Jalankan logic `isQuestionLocked()`.
       ```go
       // Jika soal dipakai di ujian published/closed, return 403 Forbidden
       ```
    3. `DELETE` hanya melakukan `UPDATE is_active = false` (Soft Delete).

### C. Persiapan Ujian (Multi-Tab & CSV)
**Tujuan:** Setup ujian yang terstruktur dengan validasi ketat.

*   **Frontend (Svelte 5):**
    1. **Tab 1 (Metadata):** Input judul, durasi, passing score, toggle shuffle & SEB.
    2. **Tab 2 (Pilih Soal):** Search & filter Bank Soal. Centang soal. Override `points` jika perlu.
    3. **Tab 3 (Peserta):** Upload CSV. Tampilkan **Preview Modal**: List email Valid, Not Found, dan Duplicate.
    4. **Aksi:** Tombol *Simpan Draft*, *Publish*, *Unpublish* (muncul jika belum ada yang start), *Tutup Ujian*.
*   **Backend (Go):**
    1. `POST /api/exams`: Simpan metadata, insert ke `exam_questions` dan `exam_participants`. Status = `draft`.
    2. `POST /api/exams/:id/import-csv`: Parse CSV. Lakukan **non-blocking import**. Return JSON `{success: [], not_found: [], duplicate: []}`.
    3. `PATCH /api/exams/:id/publish`: Jalankan `validatePublish()`.
       ```go
       // Cek COUNT(exam_questions) > 0 dan COUNT(exam_participants) > 0. Jika tidak, return 400.
       // Update status = 'published'.
       ```
    4. `PATCH /api/exams/:id/unpublish`: Cek apakah ada peserta dengan status `started` atau `submitted`. Jika ada, tolak (403).

### D. Pelaksanaan Ujian (Student) - *Core Execution*
**Tujuan:** Ujian berjalan mulus, anti-cheat, sinkronisasi real-time, shuffle deterministik.

*   **Frontend (Svelte 5):**
    1. Klik "Mulai". Kirim `POST /api/exams/:id/start`.
    2. Terima array soal (sudah di-shuffle oleh backend). Render UI.
    3. **Timer & Heartbeat:** Jalankan countdown. Setiap 60 detik kirim WS `{type: "heartbeat"}`.
    4. **Jawab & Sync:** OnChange → Save `localStorage` → Debounce 2s → Kirim WS `{type: "sync_answer", q_id, answer}`.
    5. **Anti-Cheat:** Listen `visibilitychange`. Jika `blur`, kirim WS `{type: "cheat_log", event: "blur", time}`. Disable klik kanan.
    6. **Submit:** Jika timer habis atau klik submit, kirim payload final via REST `POST /api/exams/:id/submit`.
*   **Backend (Go):**
    1. `POST /api/exams/:id/start`: Update status peserta jadi `started`, catat `started_at`.
    2. **Deterministic Shuffle:** Saat fetch soal, backend mengacak soal menggunakan seed.
       ```go
       seed := hashUUIDs(examID, userID)
       r := rand.New(rand.NewSource(seed))
       r.Shuffle(len(questions), ...)
       ```
       *Ini memastikan jika siswa refresh halaman, urutan soal tetap sama.*
    3. **WebSocket Handler:**
       - Terima `sync_answer` → Upsert ke `student_answers`.
       - Terima `cheat_log` → Insert ke `audit_logs`.
       - Terima `heartbeat` → Reset timer timeout. Jika tidak ada heartbeat > 2 menit, trigger auto-submit dari server.
    4. `POST /api/exams/:id/submit`: Finalisasi jawaban, update status peserta jadi `submitted`, catat `submitted_at`. Trigger background job untuk auto-grading.

### E. Penilaian (Auto & Manual) & Publikasi
**Tujuan:** Koreksi objektif otomatis, esai manual, dan rilis nilai.

*   **Backend (Go) - Auto Grading (Background Job):**
    1. Triggered setelah submit. Ambil semua `student_answers`.
    2. Untuk `multiple_choice` & `matching`: Bandingkan dengan kunci di DB.
    3. Hitung skor. **Penting:** Gunakan `exam_questions.points` jika tidak NULL, jika NULL gunakan `question_bank.default_points`.
    4. Update `student_answers.score` dan hitung total di `exam_results`.
*   **Frontend (Svelte 5) - Teacher Grading:**
    1. Guru buka dashboard "Esai Perlu Dinilai".
    2. Tampilkan jawaban siswa + rubrik. Guru input skor manual.
    3. Submit skor → Backend recalculates `exam_results.total_score` dan `is_passed`.
*   **Backend & Frontend - Publish:**
    1. Guru/Admin klik "Publikasi Hasil" → `PATCH /api/exams/:id/publish-results`.
    2. Backend update `exam_results.is_published = true`.
    3. Siswa refresh halaman → Fetch hasil → Tampilkan nilai dan pembahasan.

### F. Manajemen User & Hierarki (Admin/Super Admin)
**Tujuan:** Kontrol akses ketat berdasarkan hierarki role.

*   **Frontend (Svelte 5):**
    1. Gunakan komponen `<RoleGuard>` untuk menyembunyikan tombol "Hapus" atau "Edit" jika user tidak berhak.
    2. Form create user: Dropdown role hanya menampilkan opsi yang diizinkan (Admin tidak bisa pilih Super Admin).
*   **Backend (Go):**
    1. `POST/PUT /api/users`: Validasi hierarki sebelum eksekusi.
       ```go
       func canManageUser(actorRole, targetRole string) bool {
           if actorRole == "super_admin" { return true }
           if actorRole == " admin" { return targetRole == "teacher" || targetRole == "student" }
           return false
       }
       ```
    2. Jika Admin mencoba mengedit akun Admin lain atau Super Admin, return 403 Forbidden.
    3. `PATCH /api/users/:id/deactivate`: Lakukan soft delete (`is_active = false`). Jangan hapus fisik untuk menjaga integritas relasi `created_by` dan `exam_participants`.

---

## 4. Ringkasan Protokol Komunikasi

| Kebutuhan | Protokol | Alasan Pemilihan |
| :--- | :--- | :--- |
| **Auth, CRUD User, Exam Prep** | REST (HTTP/JSON) | Stateless, mudah di-cache, standar untuk operasi CRUD. |
| **Fetch Soal, Laporan, Stats** | gRPC (atau REST) | Jika data sangat besar/complex, gRPC + Protobuf lebih cepat dan hemat bandwidth. |
| **Sinkronisasi Jawaban, Heartbeat, Anti-Cheat** | WebSocket | Koneksi persisten, latensi sangat rendah, overhead kecil per pesan. |
| **Auto-Submit dari Server** | WebSocket (Push) | Server mendorong perintah submit ke client jika heartbeat hilang. |

Dokumen ini siap digunakan sebagai *blueprint* tunggal (Single Source of Truth) untuk AI Agent atau tim developer dalam mengeksekusi pembangunan Examify CBT v2.0.  