# Daftar Fitur yang Sudah Ada: cuyexam

Status per 2026-12-25, dari kode dan [laporan audit](audits/utidev-audit-2026-12-21-1801.md). Perbaikan temuan audit: [status perbaikan](audits/status-perbaikan-2026-12-21.md).

| Tanda | Arti |
|---|---|
| ✅ Ada | Ada di kode; audit tidak mencatat cacat. Belum tentu diuji satu per satu. |
| ⚠️ Cacat | Berjalan, tetapi ada cacat tercatat |
| ❌ Rusak | Fungsi inti fitur tidak bekerja |

## 1. Halaman publik

| Fitur | Status | Catatan |
|---|---|---|
| Beranda dengan contoh lembar jawaban | ✅ | Demo editor dan simulator lama dihapus |
| Kredit utiedev dan tahun berjalan di footer | ✅ | |
| Navigasi beranda di layar kecil | ✅ | Diperbaiki (AUD-029) |

## 2. Autentikasi dan kerangka aplikasi

| Fitur | Status | Catatan |
|---|---|---|
| Login dengan NIS atau email, tampil/sembunyi password | ✅ | Diperbaiki (AUD-017) |
| Nama dan logo sekolah di halaman masuk | ✅ | Diisi di menu Sekolah |
| Ganti password sendiri (guru dan admin) | ✅ | Siswa diatur ulang oleh admin |
| Refresh token | ✅ | Diperbaiki (AUD-019) |
| Pintasan akun demo | — | Dihapus (AUD-021, AUD-034) |
| Panel deteksi SEB dan pindai ulang | — | Dihapus (AUD-034) |
| Rate limit login | ✅ | Diperbaiki (AUD-020) |
| Pembatasan halaman menurut peran | ✅ | Diperbaiki (AUD-003) |
| Sidebar, breadcrumb, menu mobile | ✅ | |
| Tema terang/gelap | ✅ | |
| Badge status koneksi backend (polling 8 detik) | ✅ | |
| Logout | ✅ | |

## 3. Siswa

| Fitur | Status | Catatan |
|---|---|---|
| Daftar ujian yang ditugaskan | ✅ | Diperbaiki (AUD-013) |
| Statistik Ditugaskan / Tersedia / Selesai | ✅ | |
| Halaman konfirmasi ujian (durasi, soal, KKM, jadwal, aturan) | ✅ | |
| Mulai dengan token 6 karakter | ✅ | Diperbaiki (AUD-013) |
| Timer hitung mundur | ✅ | Diperbaiki (AUD-009) |
| Soal pilihan ganda, esai, isian singkat | ✅ | |
| Soal pilihan ganda kompleks | ✅ | Pilihan salah mengurangi pilihan benar; nilai soal tidak pernah di bawah 0 |
| Soal benar atau salah | ✅ | Beberapa pernyataan, nilai per pernyataan |
| Soal menjodohkan | ✅ | Diperbaiki (AUD-010); rumus di sisi kanan tampil sebagai teks LaTeX |
| Gambar, audio, dan rumus di soal dan pilihan | ✅ | Dari server sendiri, tanpa internet |
| Terima tambahan waktu dan pengumuman pengawas | ✅ | Timer langsung menyesuaikan |
| Tanda ragu-ragu dan navigator soal | ✅ | |
| Navigasi keyboard | ✅ | |
| Autosave lokal dan WebSocket | ✅ | Diperbaiki (AUD-026) |
| Lanjut mengerjakan setelah keluar | ✅ | Diperbaiki (AUD-005) |
| Catat waktu per soal, heartbeat 30 detik | ✅ | |
| Dialog koneksi terputus (3 menit) | ✅ | |
| Submit manual dan otomatis saat waktu habis | ✅ | Diperbaiki (AUD-006) |
| Auto-submit server saat heartbeat hilang | ✅ | Diperbaiki (AUD-007) |
| Terima force submit | ✅ | Diperbaiki (AUD-014) |
| Deteksi keluar: tab, blur, layar penuh; paste dicatat | ✅ | Tidak bisa mengunci perangkat |
| Mode Ujian Terkunci: 3 pelanggaran, tutup otomatis, tanda CURANG | ✅ | iPhone tanpa layar penuh |
| Tetap di luar halaman: 1 pelanggaran tambahan tiap 20 detik | ✅ | |
| Satu perangkat per siswa; perangkat lama langsung ditutup | ✅ | Pengawas diberi tahu |
| Catat Print Screen, developer tools, dan layar kedua | ✅ | Tidak dihitung; layar kedua hanya di HTTPS/kiosk |
| Tanda air nama dan email di lembar soal | ✅ | Penangkal foto layar |
| Ukuran huruf soal, sembunyikan waktu, tandai ragu-ragu | ✅ | Waktu tampil lagi di 5 menit terakhir |
| Percobaan ulang | ✅ | Diperbaiki (AUD-016) |
| Hasil: skor, persentase, lulus/tidak | ✅ | Diperbaiki (AUD-004, AUD-012) |
| Pembahasan per soal sesuai visibilitas | ✅ | Diperbaiki (AUD-011) |
| Tata letak ujian di 360 px | ✅ | Diperbaiki (AUD-029) |

## 4. Guru: pengawasan (`/teacher/dashboard`)

| Fitur | Status | Catatan |
|---|---|---|
| Daftar sesi aktif, salin token | ✅ | |
| Buat token baru | ✅ | |
| Statistik siswa aktif, pelanggaran, terdaftar | ✅ | |
| Pantau siswa: status, pelanggaran, IP, perangkat, heartbeat | ✅ | Diperbaiki (AUD-015) |
| Progres tiap siswa (soal terjawab) dan sisa waktu | ✅ | |
| Saring per kelas dan per ujian | ✅ | |
| Tambah waktu untuk satu siswa atau seluruh peserta | ✅ | |
| Pengumuman ke semua peserta ujian | ✅ | Hanya sampai ke siswa yang sedang tersambung |
| Force submit | ✅ | Diperbaiki (AUD-014) |
| Notifikasi pelanggaran di semua halaman staf | ✅ | |
| Log audit langsung | ✅ | Diperbaiki (AUD-015) |
| Ekspor log ke Excel | ✅ | |
| Bersihkan log | ✅ | |
| Unduh peluncur kiosk Windows | ✅ | Belum diuji di Windows asli |

## 5. Guru: bank soal (`/teacher/bank-soal`)

| Fitur | Status | Catatan |
|---|---|---|
| Folder kategori: tambah, ubah, hapus, jumlah soal | ✅ | |
| Kunci kategori/soal terpakai | ✅ | |
| Cari soal, filter tipe dan tag | ✅ | |
| Tambah dan ubah soal: pilihan ganda A–E | ✅ | Diperbaiki (AUD-008) |
| Soal pilihan ganda kompleks dan benar atau salah | ✅ | |
| Soal menjodohkan, esai, isian singkat | ✅ | Isian singkat boleh punya beberapa jawaban benar |
| Unggah gambar (5 MB) dan audio (25 MB) | ✅ | Jenis berkas diperiksa dari isinya |
| Gambar di pilihan jawaban | ✅ | |
| Rumus LaTeX: tombol di editor atau `\(...\)` | ✅ | KaTeX, tanpa internet |
| Tempel soal dari Word dengan pratinjau | ✅ | Gambar dan tabel di Word tidak ikut |
| Bobot, kategori, tag | ✅ | |
| Penjelasan soal | ✅ | Diperbaiki |
| Duplikat soal | ✅ | |
| Arsipkan soal | ✅ | |
| Editor teks: paragraf, H1–H3, tebal, miring, garis bawah, coret, kode | ✅ | |
| Editor: daftar, kutipan, pembatas, hapus format, undo/redo | ✅ | |
| Editor mode HTML source | ✅ | |
| Impor CSV: template, deteksi pemisah, pratinjau, status per baris | ✅ | |
| Mode offline (`localStorage`) | — | Dihapus (AUD-017) |

## 6. Guru: persiapan ujian dan penilaian (`/teacher/persiapan-ujian`)

| Fitur | Status | Catatan |
|---|---|---|
| Daftar ujian (draft/published) dengan ringkasan | ✅ | N+1 diperbaiki; paginasi di tampilan |
| Judul, deskripsi, durasi, KKM, maksimal grade | ✅ | Diperbaiki (AUD-012) |
| Jadwal mulai dan selesai | ✅ | Diperbaiki (AUD-018, AUD-009) |
| Token kustom, acak, atau otomatis | ✅ | |
| Acak soal dan acak opsi | ✅ | |
| Mode Ujian Terkunci | ✅ | |
| Buka kembali ujian siswa dengan sisa waktu yang ditentukan guru | ✅ | |
| Hitung ulang nilai | ✅ | Nilai manual dipertahankan |
| Batas percobaan | ✅ | Diperbaiki (AUD-016) |
| Duplikat ujian | ✅ | Soal dan pengaturan disalin sebagai draft |
| Buat remedial untuk siswa di bawah KKM, atau susulan untuk yang belum ikut | ✅ | |
| Waktu dan detail tampilan hasil | ✅ | |
| Pilih soal per kategori, ubah bobot, peringatan total bobot | ✅ | |
| Pilih peserta satu kelas sekali klik, satu per satu, atau impor CSV | ✅ | |
| Ubah soal/peserta ujian published | ✅ | Diperbaiki (AUD-025) |
| Publikasi, batal publikasi, hapus draft, ganti token | ✅ | |
| Publikasi hasil | ✅ | |
| Tabel submission (status, pengawasan, skor) | ✅ | Diperbaiki (AUD-004) |
| Antrean dan penilaian esai | ✅ | |
| Tinjau jawaban per siswa beserta log | ✅ | |
| Ekspor nilai ke Excel | ✅ | Diperbaiki (AUD-004); bisa disaring per kelas |
| Statistik: rata-rata, sebaran nilai, ketuntasan per kelas | ✅ | |
| Analisis butir soal: kesukaran, daya pembeda, pengecoh, reliabilitas | ✅ | Baru berarti bila pesertanya cukup banyak |
| Cetak daftar hadir, berita acara, daftar nilai | ✅ | Kop sekolah; jam dan ruang diisi sebelum mencetak |

## 7. Admin (`/admin/users`)

| Fitur | Status | Catatan |
|---|---|---|
| Daftar user | ✅ | Diperbaiki (AUD-029) |
| Tambah dan ubah user | ✅ | Diperbaiki (AUD-028) |
| Aktifkan/nonaktifkan dengan konfirmasi | ✅ | Diperbaiki (AUD-019) |
| Hierarki peran pada aksi | ✅ | |
| Impor siswa dari CSV | ✅ | Kolom nama, nis, kelas, password; maksimal 500 baris |
| Cari, saring peran dan kelas | ✅ | |
| Atur ulang password | ✅ | |
| Buat dan cetak kartu login per kelas | ✅ | Password siswa di kelas itu diganti baru |
| Ganti nama kelas sekaligus | ✅ | Untuk kenaikan kelas |
| Identitas sekolah: nama, alamat, kepala sekolah, logo | ✅ | Menu Sekolah |

## 8. Backend dan operasional

| Fitur | Status | Catatan |
|---|---|---|
| REST API dan health check | ✅ | Diperbaiki (AUD-003) |
| WebSocket hub | ✅ | Diperbaiki (AUD-014, AUD-015) |
| Migrasi database otomatis | ✅ | Diperbaiki (AUD-001, AUD-002) |
| Seed user demo | ✅ | Diperbaiki (AUD-021) |
| Seeder soal dummy (`cmd/seeder`) | ✅ | 3 kategori × 30 soal |
| Sanitasi HTML soal | ✅ | Diperbaiki (AUD-008) |
| Penyimpanan gambar dan audio di server | ✅ | `UPLOAD_DIR`; ikut backup harian |

## 9. Disebut di dokumen lama tetapi tidak ada

`DOKUMENTASI_LENGKAP.md` menyebut route `teacher/grading`, komentar guru, debounce 400 ms (kode: 1200 ms), login admin bawaan, dan "Tutup Ujian". Ekspor PDF langsung juga tidak ada; dokumen dicetak lewat browser.
