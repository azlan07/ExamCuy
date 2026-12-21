# PRD: Examify CBT Platform

Status: diturunkan dari kode per 2026-12-21. Dokumen ini menjelaskan sistem yang **sudah ada**, bukan rencana baru.
Dokumen terkait: [FEATURES.md](FEATURES.md), [DESIGN_SYSTEM.md](DESIGN_SYSTEM.md), [UI_GUIDELINES.md](UI_GUIDELINES.md), [laporan audit](audits/utidev-audit-2026-12-21-1801.md).

> Kolom **Celah** merujuk ID temuan audit awal. Temuan tersebut sudah diperbaiki, kecuali yang tercatat "sebagian" di `docs/audits/status-perbaikan-2026-12-21.md`.

## 1. Ringkasan produk

Examify adalah aplikasi ujian berbasis komputer (CBT) berbahasa Indonesia untuk sekolah atau lembaga. Guru menyusun bank soal dan sesi ujian, siswa mengerjakan di browser, pengawas memantau secara real-time, dan hasil dinilai otomatis maupun manual.

Arsitektur: SvelteKit (Svelte 5) → REST dan WebSocket → Go (Echo) → PostgreSQL.

## 2. Tujuan

Tujuan ini disimpulkan dari fitur yang ada (asumsi, perlu dikonfirmasi pemilik produk):

1. Menyelenggarakan ujian daring dengan beberapa tipe soal.
2. Menjaga integritas ujian (token, Mode Ujian Terkunci, pencatatan pelanggaran, pengawasan).
3. Mengurangi kerja koreksi lewat penilaian otomatis.
4. Menjaga jawaban siswa tetap aman saat koneksi terputus.

Metrik keberhasilan belum didefinisikan di kode maupun dokumen.

## 3. Peran

| Peran | Kemampuan yang dituju |
|---|---|
| `super_admin` | Semua fitur staf; mengelola semua peran |
| `admin` | Semua fitur staf; mengelola `teacher` dan `student` |
| `teacher` | Bank soal, persiapan ujian, pengawasan, penilaian |
| `student` | Daftar ujian yang ditugaskan, pengerjaan, hasil |

Celah: pembatasan peran hanya ditegakkan backend pada `/users`. Endpoint staf lain bisa diakses siswa (AUD-003). Tidak ada akun admin bawaan (AUD-028).

## 4. Kebutuhan fungsional

| ID | Kebutuhan | Celah (audit awal) |
|---|---|---|
| FR-01 | Login email dan password; sesi JWT (access 15 menit, refresh 7 hari) | AUD-017, AUD-019, AUD-021 |
| FR-02 | Navigasi dan halaman dibatasi menurut peran | AUD-003 |
| FR-03 | Kelola user: daftar, tambah, ubah, aktif/nonaktif | AUD-028 |
| FR-04 | Kelola kategori (folder) soal | |
| FR-05 | Kelola soal: pilihan ganda, menjodohkan, esai, isian singkat | AUD-008, AUD-024 |
| FR-06 | Impor soal dari CSV dengan pratinjau dan status per baris | |
| FR-07 | Susun ujian: parameter, pemilihan soal, peserta, jadwal, token | AUD-018, AUD-025 |
| FR-08 | Siklus ujian: draft → published; batalkan publikasi bila belum ada yang mulai | Status `closed` tidak pernah diset |
| FR-09 | Siswa memulai ujian dengan token 6 karakter | AUD-013 |
| FR-10 | Pengerjaan: timer, navigasi soal, tanda ragu-ragu, autosave | AUD-005, AUD-009, AUD-026 |
| FR-11 | Submit manual, otomatis saat waktu habis, dan otomatis oleh server saat batas waktu lewat | AUD-006, AUD-007 |
| FR-12 | Deteksi pelanggaran: pindah tab, blur, keluar layar penuh (dihitung); paste (dicatat) | AUD-015 |
| FR-13 | Mode Ujian Terkunci: layar penuh, pelanggaran ke-3 menutup ujian dan menandai curang; guru bisa membuka kembali | Pengganti SEB (AUD-022) |
| FR-14 | Pengawasan real-time, log audit, force submit, ekspor log | AUD-014, AUD-015 |
| FR-15 | Penilaian otomatis (pilihan ganda, menjodohkan, isian) dan manual (esai) | AUD-004, AUD-012 |
| FR-16 | Publikasi hasil; visibilitas `score_only`, `answers`, `full_review` | AUD-010, AUD-011 |
| FR-17 | Percobaan ulang sampai `max_attempts` | AUD-016 |
| FR-18 | Ekspor nilai ke Excel | |
| FR-19 | Impor akun siswa dari CSV (maksimal 500 baris) | |
| FR-20 | Guru hanya melihat dan mengubah soal serta ujian miliknya | |
| FR-21 | Hitung ulang nilai tanpa menimpa nilai manual | AUD-004, AUD-012 |

Rincian perilaku tiap fitur ada di [FEATURES.md](FEATURES.md).

## 5. Aturan bisnis

| Aturan | Nilai |
|---|---|
| Durasi default ujian baru | 90 menit (input form: 10 sampai 300) |
| KKM default | 70 (persen, 0 sampai 100) |
| Maksimal grade default | 100 (1 sampai 1000); total nilai dibatasi pada angka ini |
| Percobaan default | 1 |
| Hasil ditampilkan (`show_result_after`) | `submit`, `published` (default), `never` |
| Detail hasil (`result_visibility`) | `score_only` (default), `answers`, `full_review` |
| Status ujian | `draft`, `published`, `closed` |
| Status peserta | `registered`, `started`, `submitted`, `graded` |
| Heartbeat klien | tiap 30 detik; dialog terputus setelah 3 menit; auto-submit server hanya saat batas waktu lewat (bukan karena heartbeat) |
| Isian singkat | dicocokkan tanpa membedakan huruf besar/kecil |
| Soal terpakai di ujian published/closed | terkunci |
| Hapus soal | arsip (soft delete) |

Contoh KKM yang dituju: maksimal grade 200, KKM 70% → lulus bila nilai ≥ 140. Rumus: nilai = poin diperoleh ÷ total bobot × maksimal grade.

## 6. Data utama

`users`, `exams`, `question_categories`, `question_bank`, `options`, `match_pairs`, `exam_questions`, `exam_participants`, `student_answers`, `exam_results`, `audit_logs`, `schema_migrations`. Skema ada di `backend/sql/migrations/`.

Migrasi berjalan otomatis saat server mulai.

## 7. Antarmuka sistem

- REST di `/api/v1/*`; alias `/api/auth/login|refresh`; health `/api/health`.
- WebSocket `/api/v1/ws`: `heartbeat`, `cheat_log`, `sync_answer`, `force_submit`, `ping`.

Daftar route lengkap ada di `backend/cmd/server/main.go`.

## 8. Kebutuhan non-fungsional

| Area | Kondisi saat ini |
|---|---|
| Keamanan | bcrypt, sanitasi HTML soal (bluemonday), rate limit login dan upload |
| Ketahanan | Autosave `localStorage` dan WebSocket dengan konfirmasi server |
| Performa | Paginasi di sisi tampilan; API masih mengirim daftar penuh |
| Aksesibilitas | Label dan nama tombol diperbaiki; kontras belum diaudit ulang |
| Responsif | Sidebar menjadi drawer di bawah `lg` |
| Pengujian | Test backend dan CI (`.github/workflows/ci.yml`); UI belum punya test otomatis |
| Target kapasitas | Diukur 150 siswa pada 2 core, lihat `docs/DEPLOY_VM.md` |

## 9. Di luar cakupan saat ini (tidak ada di kode)

- Registrasi mandiri, lupa password, dan verifikasi email.
- Ekspor PDF (halaman beranda menyebutnya, tetapi tidak ada).
- Komentar atau umpan balik guru pada jawaban.
- Tindakan menutup ujian.
- Unggah berkas gambar (hanya sisip URL).
- Penyimpanan penjelasan soal di backend (field ada di form).
- Multi-tenant, aplikasi native, pembayaran.

## 10. Asumsi dan pertanyaan terbuka

1. Berapa peserta serentak yang harus didukung?
2. Apakah Mode Ujian Terkunci perlu diperkuat dengan kiosk di perangkat sekolah?
3. Apakah `teacher` boleh melihat ujian dan soal milik guru lain?
4. Apakah status `closed` dibutuhkan?
5. Apakah mode offline/mock dipertahankan untuk demo? Audit menyarankan tidak aktif di produksi.

## 11. Prioritas

Temuan audit sudah ditangani. Berikutnya: uji di perangkat tertua milik sekolah dan paginasi di API bila data membesar.
