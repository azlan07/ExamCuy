# Design system cuyexam

Status: diturunkan dari kode per 25 Desember 2026. Sumber kebenaran token: `frontend/src/routes/layout.css`.
Aturan pemakaian ada di [UI_GUIDELINES.md](UI_GUIDELINES.md).

## 1. Arah desain

Acuan visualnya adalah lembar jawaban ujian (LJK): tinta biru di atas kertas dingin, dan bulatan jawaban yang diisi. Bulatan itu muncul di pilihan jawaban, navigasi soal, langkah bernomor, dan halaman depan.

Tampilan harus tetap ringan di komputer sekolah lama (Chrome 88 ke atas): tanpa `backdrop-filter`, animasi hanya memakai `transform` dan `opacity`, dan font disimpan di server sendiri supaya tidak butuh internet.

### Logo

Bulatan jawaban yang terisi, dibelah centang sampai ke tepinya sehingga membentuk huruf C. Celah centang tembus pandang, jadi logo bisa dipasang di latar apa pun.

| Berkas | Dipakai di |
|---|---|
| `Brand.svelte` | Semua halaman aplikasi |
| `frontend/static/favicon.svg` | Tab browser |
| `docs/assets/logo.svg`, `logo-dark.svg` | README, dengan kredit utiedev |

Warnanya `primary`. Jangan mengubah bentuk celah, memberi garis tepi, atau menaruh logo lebih kecil dari 16 px.

## 2. Fondasi

| Unsur | Pilihan |
|---|---|
| Framework | SvelteKit, Svelte 5 |
| Styling | Tailwind CSS v4. `scripts/legacy-css.js` menulis ulang hasil build untuk Chrome lama |
| Komponen dasar | bits-ui, shadcn-svelte, tailwind-variants |
| Font | Plus Jakarta Sans Variable (`@fontsource-variable/plus-jakarta-sans`), cadangan Segoe UI |
| Ikon | lucide-svelte |
| Toast | svelte-sonner |
| Editor soal | Tiptap 3 |
| Tema | Terang (default) dan gelap lewat class `.dark`, disimpan di `localStorage.theme` |

## 3. Warna

Pakai token semantik lewat class Tailwind, misalnya `bg-card` atau `text-muted-foreground`.

| Token | Terang | Gelap |
|---|---|---|
| `background` | `oklch(0.977 0.005 255)` | `oklch(0.18 0.018 264)` |
| `foreground` | `oklch(0.25 0.035 264)` | `oklch(0.96 0.006 255)` |
| `card`, `popover` | `oklch(1 0 0)` | `oklch(0.225 0.021 264)` |
| `muted`, `secondary`, `accent` | `oklch(0.955 0.008 256)` | `oklch(0.27 0.022 264)` |
| `muted-foreground` | `oklch(0.49 0.03 260)` | `oklch(0.74 0.02 260)` |
| `border` | `oklch(0.91 0.012 258)` | `oklch(0.32 0.024 264)` |
| `input` | `oklch(0.86 0.018 258)` | `oklch(0.38 0.026 264)` |
| `primary` | `oklch(0.45 0.18 264)` | `oklch(0.76 0.115 264)` |
| `destructive` | `oklch(0.52 0.2 27.325)` | latar `oklch(0.55 0.21 27.325)`, teks `oklch(0.7 0.19 27.325)` |
| `ring` | `oklch(0.55 0.18 264)` | `oklch(0.65 0.14 264)` |

Warna status memakai palet Tailwind:

| Makna | Warna |
|---|---|
| Terbit, benar, tersimpan | `emerald` |
| Ragu-ragu, sebagian benar, menunggu | `amber` |
| Pelanggaran, salah, hapus | `destructive` |
| Info dan pilihan aktif | `primary` |

`emerald-600` dan `amber-600` digelapkan di `layout.css` agar teks kecil memenuhi kontras 4,5:1. Pil status memakai latar 10–12% dari warnanya, tanpa garis.

## 4. Tipografi

| Peran | Class |
|---|---|
| Judul halaman | `text-2xl font-semibold` (lewat `PageHeader`) |
| Judul kartu dan modal | `text-base` atau `text-lg font-semibold` |
| Isi dan kontrol | `text-sm` |
| Keterangan | `text-xs text-muted-foreground` |

`text-xs` diubah menjadi 13 px. Tidak ada teks yang lebih kecil dari itu, kecuali angka di dalam bulatan. Angka yang berubah (timer, tabel, skor) memakai `tabular-nums`.

Isi soal (`.html-content`, `.prose`) memakai `--question-size`. Siswa memilih tiga ukuran di layar ujian; pilihannya hanya mengubah variabel itu.

## 5. Bentuk, bayangan, gerak

| Unsur | Nilai |
|---|---|
| Tombol, input | `rounded-lg` (8 px) |
| Tombol ikon, menu | `rounded-xl` (10 px) |
| Kotak di dalam kartu | `rounded-2xl` (14 px) |
| Kartu, modal | `rounded-3xl` (18 px) |
| Bayangan kartu | `shadow-sm`, selalu bersama garis `border-border` |
| Bayangan modal | `shadow-2xl` |
| Transisi | `transition-ui`, 160 ms, `cubic-bezier(0.23, 1, 0.32, 1)` |
| Animasi masuk | `animate-fade-in` 180 ms, `animate-scale-in` 200 ms, `animate-rise` 420 ms (halaman depan) |
| Pindah halaman | Isi halaman muncul 240 ms, naik 8 px. Tidak berlaku di layar ujian |
| Tombol ditekan | Mengecil ke 98% |
| Lembar jawaban di halaman depan | Terisi satu per satu, jeda 160 ms |

`prefers-reduced-motion` mematikan animasi dan transisi.

## 6. Utility proyek

| Utility | Fungsi |
|---|---|
| `field` | Input, select, dan textarea. Tinggi minimal 44 px |
| `switch` | Checkbox asli yang tampil sebagai sakelar |
| `bubble` | Bulatan jawaban. Terisi bila `data-filled="true"`. Bulat untuk satu jawaban, `rounded-lg` untuk beberapa jawaban |
| `transition-ui` | Transisi warna, bayangan, opacity, dan transform |

## 7. Komponen

| Komponen (`frontend/src/lib/components/`) | Fungsi |
|---|---|
| `Brand` | Logo cuyexam. Tandanya menggambar diri saat tampil dan saat disorot |
| `Credit` | Tahun berjalan dan tautan utiedev |
| `PageHeader` | Judul, keterangan, tombol kembali, dan aksi halaman |
| `Modal` | Dialog form. `wide` untuk editor panjang; Escape tidak menutupnya agar ketikan tidak hilang |
| `QuestionReview` | Satu soal beserta jawaban, kunci, dan pembahasan. Dipakai siswa dan guru |
| `AnswerSheet` | Lembar jawaban hias di halaman depan |
| `KioskLauncher` | Unduhan peluncur kiosk Windows |
| `RichText` | Isi soal: HTML yang sudah disanitasi, rumus, gambar, audio. `compact` untuk daftar: dua baris teks tanpa gambar |
| `QuestionForm`, `QuestionImport` | Tambah/ubah satu soal, dan impor banyak soal dari Word atau CSV |
| `ParticipantPicker` | Pilih peserta per kelas atau per siswa |
| `ExamAnalysis` | Statistik dan analisis butir soal |
| `Letterhead`, `LoginCards` | Kop sekolah dan kartu login untuk dicetak |
| `ChangePassword` | Dialog ganti password sendiri |
| `StudentImport`, `Pager` | Impor siswa CSV dan pindah halaman |
| `editor/TiptapEditor` | Editor isi soal, visual dan HTML |
| `RoleGuard` | Menyembunyikan aksi menurut peran. Hanya tampilan, bukan keamanan |
| `shadcn/ui/alert-dialog` | Konfirmasi tindakan yang tidak bisa dibatalkan |

`Button` (`shadcn/ui/button`):

| Prop | Nilai |
|---|---|
| `variant` | `default`, `outline`, `secondary`, `ghost`, `destructive`, `link` |
| `size` | `sm` 36 px, `default` 40 px, `lg` 48 px, `icon` 40 px, `icon-sm` 36 px, `icon-lg` 48 px |

Kartu ditulis langsung: `rounded-3xl border border-border bg-card shadow-sm`. Bagian di dalam kartu dipisah garis, bukan kartu lagi.

## 8. Tata letak

| Konteks | Susunan |
|---|---|
| Halaman depan, masuk | Header tipis, isi `max-w-6xl`, kredit di bawah |
| Guru dan admin | Sidebar 240 px di `lg` ke atas, laci di bawahnya |
| Siswa | Header tipis, satu kolom, kredit di bawah |
| Ujian | Header lengket (status simpan, ukuran huruf, timer, kumpulkan), soal di kiri, navigasi soal di kanan. Di HP tombol pindah soal menempel di bawah |

## 9. Grafik

Grafik ditulis dengan HTML dan token, tanpa library.

- Satu deret data memakai satu warna (`primary`) dan tidak memakai legenda.
- Batas KKM berupa garis berlabel di atas batang.
- Teks sumbu dan angka memakai token teks, bukan warna batang.
- Angka yang sama selalu tersedia dalam tabel atau ekspor Excel.

## 10. Halaman cetak

- Kertas A4 tegak. Navigasi, tombol, dan toast disembunyikan dengan `print:hidden`.
- Latar putih dan teks hitam, juga bila aplikasi sedang bertema gelap.
- Baris tabel, kartu, dan blok tanda tangan tidak terpotong di antara dua halaman.

## 11. Utang

1. Warna status belum menjadi token (`--success`, `--warning`).
2. Kartu masih berupa class yang ditulis berulang.
3. Halaman ujian guru dan bank soal masih satu berkas besar per halaman.
