# Kaidah UI: Examify

> Label **[Disarankan]** ditulis sebelum perbaikan 21 Desember 2026; sebagian sudah diterapkan (konfirmasi server, teks minimum 12 px, `aria-label`).

Berlaku untuk UI baru dan perubahan UI. Token dan pola ada di [DESIGN_SYSTEM.md](DESIGN_SYSTEM.md).

Tanda: **[Ada]** = sudah menjadi kebiasaan di kode. **[Disarankan]** = belum diterapkan atau belum konsisten.

## 1. Prinsip

1. **[Disarankan]** Jangan menampilkan "berhasil" sebelum server mengonfirmasi (AUD-006, AUD-017, AUD-026).
2. **[Disarankan]** Di layar ujian, keselamatan jawaban lebih penting daripada hiasan.
3. **[Ada]** Satu aksi utama per area, memakai `primary`.
4. **[Disarankan]** Jangan menampilkan angka atau fitur yang tidak nyata (AUD-034).

## 2. Warna dan tema

- **[Ada]** Pakai token semantik untuk latar, teks, dan garis. Jangan menulis hex.
- **[Ada]** Warna status: emerald sukses, amber peringatan, red bahaya, indigo info.
- **[Disarankan]** Pakai `red` saja untuk bahaya; hentikan `rose` pada kode baru.
- **[Ada]** Warna status selalu punya varian `dark:`.
- **[Disarankan]** Status tidak boleh hanya warna; sertakan teks atau ikon.
- **[Disarankan]** Kontras teks minimal 4.5:1.

## 3. Tipografi

- **[Ada]** Judul halaman tebal dan besar, disertai satu kalimat penjelas.
- **[Disarankan]** Ukuran minimum 12 px (`text-xs`). Jangan menambah `text-[8px]` sampai `text-[10px]`.
- **[Disarankan]** Teks soal dan opsi di layar ujian minimal 14 px.
- **[Ada]** `uppercase` hanya untuk label pendek.

## 4. Tombol dan aksi

- **[Disarankan]** Pakai komponen `Button` shadcn, bukan `<button>` dengan class salinan.
- **[Ada]** Label berupa kata kerja: "Tambah Soal Baru", "Import CSV".
- **[Ada]** Ikon di kiri label.
- **[Disarankan]** Tombol ikon wajib punya `aria-label` (AUD-033).
- **[Disarankan]** Target sentuh minimal 40×40 px di layar ujian dan mobile.
- **[Disarankan]** Saat proses berjalan: nonaktifkan tombol, tampilkan spinner, cegah klik ganda.

## 5. Form

- **[Ada]** Label di atas input, terhubung lewat `for`/`id`.
- **[Ada]** Form panjang dibagi tab bernomor (persiapan ujian).
- **[Ada]** Beri teks bantu pada pengaturan yang berdampak.
- **[Disarankan]** Tampilkan error di dekat bidangnya, bukan hanya toast.
- **[Disarankan]** Peringatkan sebelum menutup form yang sudah diubah.
- **[Disarankan]** Jangan tampilkan bidang yang tidak disimpan backend (penjelasan soal).

## 6. Konfirmasi dan umpan balik

- **[Ada]** Aksi destruktif atau tak bisa dibatalkan memakai `AlertDialog`: hapus, arsip, publikasi, batal publikasi, nonaktifkan user, submit ujian.
- **[Disarankan]** Judul dialog menyebut aksi dan objeknya; tombolnya menyebut aksi ("Hapus Soal"), bukan "OK".
- **[Ada]** Hasil aksi diberi tahu lewat toast.
- **[Disarankan]** Satu mekanisme saja: `svelte-sonner`.
- **[Disarankan]** Pesan error memakai bahasa pengguna dan langkah berikutnya. Jangan tampilkan error database (AUD-024).

## 7. Kondisi tampilan

Setiap layar data wajib punya keempatnya:

| Kondisi | Kaidah |
|---|---|
| Loading | **[Ada]** spinner; **[Disarankan]** `Skeleton` untuk daftar |
| Kosong | **[Ada]** ikon, satu kalimat; **[Disarankan]** tombol aksi |
| Error | **[Disarankan]** pesan dan tombol "Coba lagi" (sudah ada di dashboard siswa) |
| Terkunci / tanpa akses | **[Ada]** badge "locked" dengan alasan |

## 8. Layar ujian

- **[Ada]** Timer selalu terlihat; merah berdenyut di bawah 5 menit.
- **[Ada]** Navigator nomor soal dengan legenda (dijawab, ragu-ragu, belum).
- **[Ada]** Navigasi tombol panah dan PageUp/PageDown.
- **[Ada]** Konfirmasi sebelum submit.
- **[Disarankan]** Indikator simpan membedakan "tersimpan di perangkat" dan "tersimpan di server".
- **[Disarankan]** Submit gagal: tetap di halaman, jawaban utuh, tawarkan ulang.
- **[Disarankan]** Peringatan pelanggaran menyebut apa yang dicatat.
- **[Disarankan]** Timer punya pengumuman `aria-live` pada ambang penting.

## 9. Responsif

- **[Ada]** Sidebar menjadi drawer di bawah `lg`.
- **[Disarankan]** Uji pada 360, 390, 768, 1024, 1280 px; tanpa scroll horizontal pada halaman (AUD-029).
- **[Disarankan]** Tabel lebar dibungkus `overflow-x-auto`.
- **[Ada]** Modal dibatasi `max-h-[90vh]` dengan isi dapat digulir.

## 10. Aksesibilitas

- **[Disarankan]** Modal memakai `AlertDialog` atau dialog dari bits-ui agar ada focus trap dan tombol Escape.
- **[Disarankan]** Fokus keyboard terlihat; jangan `outline-none` tanpa pengganti.
- **[Disarankan]** `lang="id"` pada `app.html`.
- **[Disarankan]** Toggle memakai `checkbox` asli atau `role="switch"` berlabel.

## 11. Bahasa

- **[Disarankan]** Seluruh UI berbahasa Indonesia. Saat ini masih campur.

| Sekarang | Sebaiknya |
|---|---|
| Question Bank | Bank Soal |
| Exam Preparation | Persiapan Ujian |
| Parameters & Info | Parameter & Info |
| Select Questions | Pilih Soal |
| Student Registration | Peserta |
| Confirm Publication | Konfirmasi Publikasi |
| Theme Mode | Mode Tema |

- **[Ada]** Istilah: "Ujian", "Soal", "Peserta/Siswa", "KKM", "Token".
- **[Disarankan]** Format tanggal `id-ID` dan sebutkan zona waktu pada jadwal (AUD-018).

## 12. Checklist sebelum merge

1. Terang dan gelap diperiksa.
2. 360 px tanpa overflow.
3. Loading, kosong, dan error ada.
4. Bisa dipakai dengan keyboard; tombol ikon berlabel.
5. Tidak ada teks di bawah 12 px yang baru.
6. Sukses hanya tampil setelah respons server.
7. Konten HTML dari pengguna disanitasi sebelum `{@html}` (AUD-008).
8. `pnpm check` lulus.
