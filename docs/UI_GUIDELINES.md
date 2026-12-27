# Kaidah UI cuyexam

Berlaku untuk UI baru dan perubahan UI. Token dan komponen ada di [DESIGN_SYSTEM.md](DESIGN_SYSTEM.md).

## 1. Prinsip

1. Di layar ujian, keselamatan jawaban lebih penting daripada tampilan.
2. Jangan menampilkan "berhasil" sebelum server mengonfirmasi.
3. Satu tombol `primary` per area. Aksi lain memakai `outline` atau `ghost`.
4. Tampilkan hanya angka dan fitur yang nyata.
5. Harus lancar di Chrome 88 pada komputer sekolah lama. Hindari blur, bayangan besar yang bergerak, dan animasi terus-menerus selain spinner.

## 2. Warna dan tema

- Pakai token semantik. Jangan menulis hex.
- Periksa mode terang dan gelap. Dialog dirender langsung di `body`, jadi warnanya berasal dari `body`, bukan dari pembungkus halaman.
- Status tidak boleh hanya warna; sertakan teks atau ikon.
- Kontras teks minimal 4,5:1.

## 3. Teks

- Bahasa Indonesia, huruf kapital hanya di awal kalimat: "Tambah soal", bukan "Tambah Soal Baru".
- Label tombol berupa kata kerja dan sama dengan judul dialog yang dibukanya.
- Sebut "siswa" untuk orangnya dan "peserta" untuk daftar siswa dalam satu ujian. Istilah lain yang tetap: ujian, soal, KKM, token.
- Pesan error menyebut apa yang salah dan langkah berikutnya. Jangan tampilkan error database.
- Tanggal memakai format `id-ID`. Jadwal menyebut zona waktunya.

## 4. Tombol dan aksi

- Pakai `Button`. Target sentuh minimal 40 px, di layar ujian 44 px.
- Tombol ikon wajib punya `aria-label`.
- Saat proses berjalan: nonaktifkan tombol, tampilkan spinner, cegah klik ganda.

## 5. Form

- Pakai utility `field`, dengan label di atas input yang terhubung lewat `for`/`id`.
- Form panjang dibagi langkah bernomor (susun ujian).
- Error muncul di dekat bidangnya bila bidangnya jelas, misalnya token yang salah.
- Form panjang memakai `Modal wide` supaya Escape tidak membuang ketikan.

## 6. Konfirmasi dan umpan balik

- Hapus, arsip, terbitkan, nonaktifkan, dan kumpulkan ujian memakai `AlertDialog`. Tombolnya menyebut aksinya, bukan "OK".
- Hasil aksi diberi tahu lewat toast `svelte-sonner`.

## 7. Kondisi tampilan

| Kondisi | Kaidah |
|---|---|
| Memuat | `Skeleton` untuk daftar, spinner untuk aksi |
| Kosong | Kotak garis putus-putus, satu kalimat, dan tombol aksi bila ada |
| Gagal | Pesan dan tombol "Coba lagi" |
| Terkunci | Tombol nonaktif disertai alasannya |

## 8. Layar ujian

- Timer boleh disembunyikan siswa, tetapi selalu tampil pada 5 menit terakhir. Peringatan muncul sekali saat tersisa 5 menit.
- Status simpan membedakan "tersimpan di server" dan "tersimpan di perangkat".
- Navigasi soal menunjukkan terjawab, belum, dan ragu-ragu, lengkap dengan legendanya.
- Pindah soal selalu mulai dari atas soal.
- Soal dengan lebih dari satu jawaban menyebutnya di atas pilihan dan memakai kotak, bukan bulatan.
- Tambahan waktu dan pengumuman pengawas muncul di layar siswa tanpa menutup soal.
- Konfirmasi kumpulkan menyebut jumlah soal yang belum dijawab.
- Peringatan pelanggaran menyebut apa yang dicatat dan hitungannya (1 dari 3).
- Jangan menjanjikan penguncian yang tidak didukung browser. Halaman konfirmasi menampilkan hasil pemeriksaan perangkat yang sebenarnya.

## 9. Responsif dan aksesibilitas

- Uji pada 360, 390, 768, 1024, 1280, dan 1366 px. Halaman tidak boleh bergeser ke samping.
- Tabel lebar dibungkus `relative overflow-x-auto`. Tanpa `relative`, teks `sr-only` di dalam tabel melebarkan halaman.
- Fokus keyboard harus terlihat. Dialog memakai `Modal` atau `AlertDialog` agar fokus terkunci di dalamnya.

## 10. Checklist sebelum merge

1. Terang dan gelap diperiksa, termasuk dialog.
2. 360 px tanpa geser ke samping.
3. Kondisi memuat, kosong, dan gagal ada.
4. Bisa dipakai dengan keyboard.
5. Konten HTML dari pengguna disanitasi sebelum `{@html}`.
6. `pnpm check`, `pnpm test`, `pnpm build`, dan `./e2e.sh` lulus.
