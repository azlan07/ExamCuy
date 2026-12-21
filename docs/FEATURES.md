# Daftar Fitur yang Sudah Ada: Examify

> Status diperbarui setelah perbaikan 21 Desember 2026. Rincian: `docs/audits/status-perbaikan-2026-12-21.md`.

Status per 2026-12-21, dari kode dan [laporan audit](audits/utidev-audit-2026-12-21-1801.md).

| Tanda | Arti |
|---|---|
| ✅ Ada | Ada di kode; audit tidak mencatat cacat. Belum tentu diuji satu per satu. |
| ⚠️ Cacat | Berjalan, tetapi ada cacat tercatat |
| ❌ Rusak | Fungsi inti fitur tidak bekerja |

## 1. Halaman publik

| Fitur | Status | Catatan |
|---|---|---|
| Beranda: hero dan kartu fitur | ✅ | Diperbaiki (AUD-034) |
| Demo editor soal dengan pratinjau | ✅ | |
| Simulator anti-cheat (log pindah tab) | ✅ | Hanya demo |
| Navigasi beranda di layar kecil | ✅ | Diperbaiki (AUD-029) |

## 2. Autentikasi dan kerangka aplikasi

| Fitur | Status | Catatan |
|---|---|---|
| Login email dan password, tampil/sembunyi password | ✅ | Diperbaiki (AUD-017) |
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
| Soal menjodohkan | ✅ | Diperbaiki (AUD-010) |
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
| Force submit | ✅ | Diperbaiki (AUD-014) |
| Notifikasi pelanggaran di semua halaman staf | ✅ | |
| Log audit langsung | ✅ | Diperbaiki (AUD-015) |
| Ekspor log ke Excel | ✅ | |
| Bersihkan log | ✅ | |

## 5. Guru: bank soal (`/teacher/bank-soal`)

| Fitur | Status | Catatan |
|---|---|---|
| Folder kategori: tambah, ubah, hapus, jumlah soal | ✅ | |
| Kunci kategori/soal terpakai | ✅ | |
| Cari soal, filter tipe dan tag | ✅ | |
| Tambah dan ubah soal: pilihan ganda A–E | ✅ | Diperbaiki (AUD-008) |
| Soal menjodohkan, esai, isian singkat | ✅ | Validasi server lemah (AUD-024) |
| Bobot, kategori, tag | ✅ | |
| Penjelasan soal | ✅ | Diperbaiki |
| Duplikat soal | ✅ | |
| Arsipkan soal | ✅ | |
| Editor teks: paragraf, H1–H3, tebal, miring, garis bawah, coret, kode | ✅ | |
| Editor: daftar, kutipan, pembatas, gambar via URL, hapus format, undo/redo | ✅ | |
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
| Buka kembali ujian siswa curang | ✅ | |
| Hitung ulang nilai | ✅ | Nilai manual dipertahankan |
| Batas percobaan | ✅ | Diperbaiki (AUD-016) |
| Waktu dan detail tampilan hasil | ✅ | |
| Pilih soal per kategori, ubah bobot, peringatan total bobot | ✅ | |
| Pilih peserta atau impor peserta CSV | ✅ | |
| Ubah soal/peserta ujian published | ✅ | Diperbaiki (AUD-025) |
| Publikasi, batal publikasi, hapus draft, ganti token | ✅ | |
| Publikasi hasil | ✅ | |
| Tabel submission (status, pengawasan, skor) | ✅ | Diperbaiki (AUD-004) |
| Antrean dan penilaian esai | ✅ | |
| Tinjau jawaban per siswa beserta log | ✅ | |
| Ekspor nilai ke Excel | ✅ | Diperbaiki (AUD-004) |

## 7. Admin (`/admin/users`)

| Fitur | Status | Catatan |
|---|---|---|
| Daftar user | ✅ | Diperbaiki (AUD-029) |
| Tambah dan ubah user | ✅ | Diperbaiki (AUD-028) |
| Aktifkan/nonaktifkan dengan konfirmasi | ✅ | Diperbaiki (AUD-019) |
| Hierarki peran pada aksi | ✅ | |
| Impor siswa dari CSV | ✅ | Maksimal 500 baris |

## 8. Backend dan operasional

| Fitur | Status | Catatan |
|---|---|---|
| REST API dan health check | ✅ | Diperbaiki (AUD-003) |
| WebSocket hub | ✅ | Diperbaiki (AUD-014, AUD-015) |
| Migrasi database otomatis | ✅ | Diperbaiki (AUD-001, AUD-002) |
| Seed user demo | ✅ | Diperbaiki (AUD-021) |
| Seeder soal dummy (`cmd/seeder`) | ✅ | 3 kategori × 30 soal |
| Sanitasi HTML soal | ✅ | Diperbaiki (AUD-008) |

## 9. Disebut di dokumen lama tetapi tidak ada

`DOKUMENTASI_LENGKAP.md` menyebut route `teacher/grading`, komentar guru, debounce 400 ms (kode: 1200 ms), login admin bawaan, dan "Tutup Ujian". Ekspor PDF juga tidak ada.
