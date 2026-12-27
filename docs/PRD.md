# PRD: cuyexam

Status: diturunkan dari kode per 2026-12-25. Dokumen ini menjelaskan sistem yang **sudah ada**, bukan rencana baru.
Dokumen terkait: [FEATURES.md](FEATURES.md), [DESIGN_SYSTEM.md](DESIGN_SYSTEM.md), [UI_GUIDELINES.md](UI_GUIDELINES.md), [laporan audit](audits/utidev-audit-2026-12-21-1801.md).

> Kolom **Celah** merujuk ID temuan audit awal. Temuan tersebut sudah diperbaiki, kecuali yang tercatat "sebagian" di `docs/audits/status-perbaikan-2026-12-21.md`.

## 1. Ringkasan produk

cuyexam adalah aplikasi ujian berbasis komputer (CBT) berbahasa Indonesia untuk sekolah atau lembaga. Guru menyusun bank soal dan sesi ujian, siswa mengerjakan di browser, pengawas memantau secara real-time, dan hasil dinilai otomatis maupun manual.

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
| `super_admin` | Semua fitur staf; mengelola semua peran dan identitas sekolah |
| `admin` | Semua fitur staf; mengelola `teacher` dan `student`, kelas, dan identitas sekolah |
| `teacher` | Bank soal, persiapan ujian, pengawasan, penilaian |
| `student` | Daftar ujian yang ditugaskan, pengerjaan, hasil |

Celah: pembatasan peran hanya ditegakkan backend pada `/users`. Endpoint staf lain bisa diakses siswa (AUD-003). Tidak ada akun admin bawaan (AUD-028).

## 4. Kebutuhan fungsional

| ID | Kebutuhan | Celah (audit awal) |
|---|---|---|
| FR-01 | Login NIS atau email dan password; sesi JWT (access 15 menit, refresh 7 hari) | AUD-017, AUD-019, AUD-021 |
| FR-02 | Navigasi dan halaman dibatasi menurut peran | AUD-003 |
| FR-03 | Kelola user: daftar, tambah, ubah, aktif/nonaktif | AUD-028 |
| FR-04 | Kelola kategori (folder) soal | |
| FR-05 | Kelola soal: pilihan ganda, pilihan ganda kompleks, benar atau salah, menjodohkan, isian singkat, esai | AUD-008, AUD-024 |
| FR-06 | Impor soal dari CSV dengan pratinjau dan status per baris | |
| FR-07 | Susun ujian: parameter, pemilihan soal, peserta, jadwal, token | AUD-018, AUD-025 |
| FR-08 | Siklus ujian: draft → published; batalkan publikasi bila belum ada yang mulai | Status `closed` tidak pernah diset |
| FR-09 | Siswa memulai ujian dengan token 6 karakter | AUD-013 |
| FR-10 | Pengerjaan: timer, navigasi soal, tanda ragu-ragu, autosave | AUD-005, AUD-009, AUD-026 |
| FR-11 | Submit manual, otomatis saat waktu habis, dan otomatis oleh server saat batas waktu lewat | AUD-006, AUD-007 |
| FR-12 | Deteksi pelanggaran. Dihitung: pindah tab, pindah fokus, keluar layar penuh, dan tetap di luar lebih dari 20 detik. Dicatat saja: tempel teks, Print Screen, developer tools, layar kedua | AUD-015 |
| FR-13 | Mode Ujian Terkunci: layar penuh, pelanggaran ke-3 menutup ujian dan menandai curang; guru bisa membuka kembali | Pengganti SEB (AUD-022) |
| FR-13a | Satu perangkat per siswa per ujian: perangkat baru menggantikan yang lama dan pengawas diberi tahu | |
| FR-13b | Peluncur kiosk Windows (`cuyexam-kiosk.bat`) untuk komputer lab | |
| FR-14 | Pengawasan real-time, log audit, force submit, ekspor log | AUD-014, AUD-015 |
| FR-15 | Penilaian otomatis (semua bentuk selain esai) dan manual (esai) | AUD-004, AUD-012 |
| FR-16 | Publikasi hasil; visibilitas `score_only`, `answers`, `full_review` | AUD-010, AUD-011 |
| FR-17 | Percobaan ulang sampai `max_attempts` | AUD-016 |
| FR-18 | Ekspor nilai ke Excel | |
| FR-19 | Impor akun siswa dari CSV: nama, NIS, kelas, password (maksimal 500 baris) | |
| FR-20 | Guru hanya melihat dan mengubah soal serta ujian miliknya | |
| FR-21 | Hitung ulang nilai tanpa menimpa nilai manual | AUD-004, AUD-012 |
| FR-22 | Kelas siswa: pilih peserta satu kelas sekaligus, saring pantauan dan nilai per kelas, ganti nama kelas | |
| FR-23 | Admin mengatur ulang password; setiap pengguna bisa mengganti password sendiri | |
| FR-24 | Gambar dan audio diunggah ke server sendiri; rumus LaTeX di soal, opsi, dan pembahasan | |
| FR-25 | Tempel banyak soal dari Word dengan pratinjau sebelum disimpan | |
| FR-26 | Statistik ujian dan analisis butir soal: tingkat kesukaran, daya pembeda, dan pilihan pengecoh | |
| FR-27 | Cetak kartu login, daftar hadir, berita acara, dan daftar nilai dengan kop sekolah | |
| FR-28 | Pengawas melihat progres tiap siswa, menambah waktu, dan mengirim pengumuman | |
| FR-29 | Duplikat ujian dan buat remedial untuk siswa di bawah KKM | |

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
| Isian singkat | dicocokkan tanpa membedakan huruf besar/kecil; satu soal boleh punya beberapa jawaban benar |
| Berkas unggahan | gambar PNG, JPG, GIF, WebP sampai 5 MB; audio MP3, OGG, WAV, M4A sampai 25 MB |
| Soal terpakai di ujian published/closed | terkunci |
| Hapus soal | arsip (soft delete) |

Contoh KKM yang dituju: maksimal grade 200, KKM 70% → lulus bila nilai ≥ 140. Rumus: nilai = poin diperoleh ÷ total bobot × maksimal grade.

## 6. Data utama

`users`, `exams`, `question_categories`, `question_bank`, `options`, `match_pairs`, `exam_questions`, `exam_participants`, `student_answers`, `exam_results`, `audit_logs`, `school` (satu baris identitas sekolah), `schema_migrations`. Skema ada di `backend/sql/migrations/`.

Migrasi berjalan otomatis saat server mulai.

Gambar dan audio disimpan sebagai berkas di `UPLOAD_DIR`, bukan di database.

## 7. Antarmuka sistem

- REST di `/api/v1/*`; alias `/api/auth/login|refresh`; health `/api/health`.
- WebSocket `/api/v1/ws`: `heartbeat`, `cheat_log`, `sync_answer`, `force_submit`, `ping`, tambah waktu, dan pengumuman.
- Media di `/api/media/:name`, tanpa login karena nama berkasnya acak 128 bit.

Daftar route lengkap ada di `backend/internal/server/server.go`.

## 8. Kebutuhan non-fungsional

| Area | Kondisi saat ini |
|---|---|
| Keamanan | bcrypt, sanitasi HTML soal (bluemonday), rate limit login dan upload |
| Ketahanan | Autosave `localStorage` dan WebSocket dengan konfirmasi server |
| Performa | Paginasi di sisi tampilan; API masih mengirim daftar penuh |
| Aksesibilitas | Label dan nama tombol diperbaiki; kontras belum diaudit ulang |
| Responsif | Sidebar menjadi drawer di bawah `lg` |
| Pengujian | Test backend dan CI (`.github/workflows/ci.yml`); alur UI utama diuji `./e2e.sh` |
| Target kapasitas | Diukur 150 siswa pada 2 core, lihat `docs/DEPLOY_VM.md` |

## 9. Di luar cakupan saat ini (tidak ada di kode)

- Registrasi mandiri, lupa password, dan verifikasi email.
- Ekspor PDF langsung. Dokumen dicetak lewat browser, yang bisa menyimpan sebagai PDF.
- Komentar atau umpan balik guru pada jawaban.
- Tindakan menutup ujian.
- Pembagian sesi dan ruang ujian; berita acara diisi per cetakan.
- Cetak naskah soal.
- Penghapusan berkas media yang tidak dipakai lagi.
- Rumus di sisi kanan soal menjodohkan (tampil sebagai teks LaTeX di pilihan siswa).
- Multi-tenant, aplikasi native, pembayaran.

## 10. Asumsi dan pertanyaan terbuka

1. Berapa peserta serentak yang harus didukung?
2. Apakah peluncur kiosk mengunci Alt+Tab di komputer Windows 8 milik sekolah? Belum diuji di Windows asli.
3. Apakah `teacher` boleh melihat ujian dan soal milik guru lain?
4. Apakah status `closed` dibutuhkan?
5. Apakah mode offline/mock dipertahankan untuk demo? Audit menyarankan tidak aktif di produksi.

## 11. Prioritas

Temuan audit sudah ditangani. Berikutnya: uji di perangkat tertua milik sekolah dan paginasi di API bila data membesar.
