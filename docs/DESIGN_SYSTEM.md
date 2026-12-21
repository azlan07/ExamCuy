# Design System: Examify

Status: diturunkan dari kode per 2026-12-21. Sumber kebenaran token: `frontend/src/routes/layout.css`.
Aturan pemakaian ada di [UI_GUIDELINES.md](UI_GUIDELINES.md).

## 1. Fondasi

| Unsur | Pilihan |
|---|---|
| Framework | SvelteKit, Svelte 5 |
| Styling | Tailwind CSS v4 (`@theme inline`) |
| Komponen | shadcn-svelte (base `zinc`), bits-ui, tailwind-variants |
| Ikon | lucide-svelte |
| Toast | svelte-sonner |
| Editor | Tiptap 3 |
| Tema | Terang (default) dan gelap lewat class `.dark`, disimpan di `localStorage.theme` |

## 2. Warna

Token semantik (OKLCH). Pakai lewat class Tailwind, misalnya `bg-card`, `text-muted-foreground`.

| Token | Terang | Gelap |
|---|---|---|
| `background` | `oklch(1 0 0)` | `oklch(0.141 0.005 285.823)` |
| `foreground` | `oklch(0.141 0.005 285.823)` | `oklch(0.985 0 0)` |
| `card`, `popover` | `oklch(1 0 0)` | `oklch(0.205 0.006 285.885)` |
| `muted`, `secondary`, `accent` | `oklch(0.965 0.004 286.385)` | `oklch(0.274 0.006 286.033)` |
| `muted-foreground` | `oklch(0.5 0.016 285.47)` | `oklch(0.73 0.009 285.57)` |
| `border`, `input` | `oklch(0.92 0.004 286.385)` | `oklch(0.274 0.006 286.033)` |
| `primary` | `oklch(0.52 0.245 262.881)` | `oklch(0.757 0.194 262.881)` |
| `primary-foreground` | `oklch(1 0 0)` | `oklch(0.205 0.006 285.885)` |
| `destructive` | `oklch(0.52 0.22 27.325)` | teks: `oklch(0.7 0.19 27.325)` |
| `ring` | = `primary` | `oklch(0.546 0.245 262.881)` |

Kontras (WCAG AA): `emerald-600` dan `amber-600` digelapkan di `layout.css`; di mode gelap teks `emerald`, `amber`, `blue`, `purple` 600 memakai 400. Jangan memakai `text-muted-foreground/50` ke atas untuk teks.

Catatan: `destructive-foreground` mode gelap bernilai `oklch(0.988 0.031 120.757)` (kehijauan), kemungkinan tidak disengaja.

### Warna status

Belum menjadi token; dipakai langsung dari palet Tailwind.

| Makna | Warna |
|---|---|
| Sukses, aktif, selesai | `emerald` |
| Peringatan, ragu-ragu, menunggu | `amber` |
| Gagal, bahaya, pelanggaran | `red` (dipakai juga `rose`) |
| Info, hasil | `indigo` / `blue` |
| `super_admin`, soal menjodohkan | `purple` |

Pola pil status:

```
bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20
```

## 3. Tipografi

Tidak ada font khusus yang ditetapkan; memakai stack bawaan Tailwind.

| Peran | Class yang dipakai |
|---|---|
| Judul halaman | `text-2xl sm:text-3xl font-black` (bank soal memakai `text-xl font-bold`) |
| Judul modal / kartu | `text-base`–`text-xl font-bold` |
| Isi dan kontrol | `text-xs` (dominan), `text-sm` |
| Label bidang | `text-xs font-bold uppercase tracking-wide text-muted-foreground` |
| Metadata, pil | `text-xs font-bold` |

Ukuran minimum adalah `text-xs` (12 px). Class `text-[8px]` sampai `text-[11px]` sudah diganti.

### Konten HTML soal (`.html-content`, `.prose`)

Ukuran 0.95rem, line-height 1.65. H1 1.5rem/800, H2 1.25rem/700, H3 1.1rem/600. Blockquote bergaris kiri `primary` 4px. Kode memakai latar `muted`. Gambar `max-width: 100%`. Tabel berborder, 0.875rem.

Baris genap tabel memakai zebra `muted` 30%.

## 4. Bentuk dan bayangan

`--radius` = 0.625rem; `sm` = −4px, `md` = −2px, `lg` = radius, `xl` = +4px.

| Elemen | Radius |
|---|---|
| Tombol, input | `rounded-xl` |
| Elemen kecil | `rounded-lg` |
| Kartu | `rounded-2xl` |
| Modal | `rounded-3xl` |
| Pil, avatar | `rounded-full` |

Bayangan: kartu `shadow-sm`; tombol utama `shadow shadow-primary/20`; modal `shadow-2xl`.

## 5. Spasi, ukuran, lapisan

- Gap umum: `gap-1.5`, `gap-2`, `gap-3`, `gap-4`.
- Padding kartu: `p-4` sampai `p-6`. Konten utama: `p-4 lg:p-6`.
- Ikon: `h-3.5 w-3.5` (dalam tombol kecil), `h-4 w-4` (standar), `h-5 w-5` (header).
- Lebar: beranda `max-w-7xl`; modal form `max-w-4xl`; dialog kecil `max-w-sm`/`md`.
- Sidebar: `w-64`.
- `z-index`: 10 elemen lokal, 30–40 bar dan backdrop mobile, 50 sidebar dan modal.

## 6. Komponen

### shadcn (`frontend/src/lib/components/shadcn/ui/`)

`alert`, `alert-dialog`, `button`, `skeleton`, `sonner`, `toast`.

`Button`:

| Prop | Nilai |
|---|---|
| `variant` | `default`, `outline`, `secondary`, `ghost`, `destructive` (latar tipis), `link` |
| `size` | `xs` h-6, `sm` h-7, `default` h-8, `lg` h-9, `icon`, `icon-xs`, `icon-sm`, `icon-lg` |

Fokus `ring-3`, disabled `opacity-50`, aktif `translate-y-px`.

Kondisi nyata: `Button` hanya dipakai oleh halaman ujian siswa (dan internal `alert-dialog`). Halaman lain menulis `<button>` manual.

### Komponen proyek

| Komponen | Fungsi |
|---|---|
| `components/editor/TiptapEditor.svelte` | Editor teks soal (visual dan HTML source) |
| `components/RoleGuard.svelte` | Menampilkan aksi sesuai hierarki peran (hanya UI, bukan keamanan) |

### Pola berulang (belum menjadi komponen)

**Kartu**
```html
<div class="bg-card border border-border rounded-2xl p-6 shadow-sm">
```

**Tombol utama**
```html
<button class="bg-primary hover:bg-primary/95 text-primary-foreground px-5 py-2.5 rounded-xl font-bold text-sm shadow shadow-primary/20">
```

**Tombol sekunder**
```html
<button class="bg-muted hover:bg-muted/80 text-foreground border border-border px-4 py-2.5 rounded-xl font-bold text-sm">
```

**Input**
```html
<input class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-xs focus:outline-none focus:border-primary">
```

**Modal**
```html
<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
  <div class="bg-background border border-border rounded-3xl w-full max-w-4xl max-h-[90vh] flex flex-col shadow-2xl">
```

## 7. Tata letak

| Konteks | Susunan |
|---|---|
| Publik (`/`, `/login`) | Header `h-16` (beranda), konten `max-w-7xl`, footer |
| Aplikasi | Sidebar `w-64` (sticky di `lg`, drawer di bawahnya) dan `main` |
| Mode ujian (`/student/exam/*`) | Tanpa navigasi aplikasi; timer, soal, navigator nomor |

## 8. Utang design system

1. Warna status belum menjadi token (`--success`, `--warning`, `--info`).
2. Kartu, input, modal, pil, dan tombol diduplikasi di banyak halaman.
3. `red` dan `rose` dipakai untuk makna yang sama.
4. Dua mekanisme toast (svelte-sonner dan `showToast` buatan sendiri).
5. Modal form dibuat manual tanpa focus trap; hanya konfirmasi yang memakai `AlertDialog`.
6. `app.html` memakai `lang="en"` padahal UI berbahasa Indonesia.
