# Status perbaikan audit (21 Desember 2026)

Acuan: `utidev-audit-2026-12-21-1801.md`.

| ID | Status | Catatan |
|---|---|---|
| AUD-001 sampai AUD-021 | Selesai | |
| AUD-022 SEB | Diganti | SEB dihapus, diganti Mode Ujian Terkunci. Browser biasa tidak bisa dikunci penuh |
| AUD-023 sampai AUD-026 | Selesai | |
| AUD-027 Performa | Selesai sebagian besar | N+1 dihapus, paginasi di tampilan. API masih mengirim daftar penuh |
| AUD-028, AUD-029 | Selesai | |
| AUD-030 Pengujian | Selesai sebagian besar | Test backend, CSS lama, dan UI end-to-end. CI belum pernah dijalankan di GitHub |
| AUD-031 Dokumentasi | Selesai sebagian besar | Dokumen aktif diperbarui. `DOKUMENTASI_LENGKAP.md` dan `blueprint.md` diberi label usang, tidak ditulis ulang |
| AUD-032 Dependency | Selesai sebagian besar | SvelteKit 3. Sisa 1 moderate: `glob` lewat `exceljs`, jalur Node yang tidak ikut ke browser |
| AUD-033 Aksesibilitas | Selesai sebagian besar | Kontras diukur di 18 tampilan (terang dan gelap): 0 teks di bawah WCAG AA. Dialog dan modal tidak semua terukur |
| AUD-034 | Selesai | |
| AUD-035 Kode mati | Sebagian | gRPC dan Redis dihapus, halaman ujian siswa dipecah. Halaman persiapan ujian dan bank soal masih besar |

## Ditemukan dan diperbaiki saat uji ulang

- Nilai manual guru untuk isian singkat ditimpa koreksi otomatis saat total dihitung ulang.
- Tinjauan jawaban menjodohkan di layar guru menampilkan JSON mentah.
- Daftar nilai esai tidak tampil karena nama field API tidak cocok.
- Simpan soal dan salin token gagal pada HTTP LAN (`crypto.randomUUID` dan clipboard butuh HTTPS).
- Kartu "Percobaan" menampilkan 2/1 saat ujian berlangsung.
- Tombol tema menimpa status koneksi di layar HP.
- Installer gagal saat upgrade karena binary sedang berjalan.

## Ditangani pada putaran kedua

- Guru hanya melihat dan mengubah soal serta ujian miliknya.
- Tombol **Hitung Ulang Nilai** untuk nilai lama yang salah (AUD-004, AUD-012). Harus ditekan per ujian.
- Impor massal akun siswa dari CSV.
- Mode Ujian Terkunci pengganti SEB.
- Dukungan browser lama (batas sekitar Chrome 88, Firefox 78, Safari 14.1).

## Belum diuji atau belum ditangani

- Perangkat fisik, Firefox lama, Safari/iOS lama, dan Android lama belum diuji. Hanya Chromium 90 dan Chromium terbaru.
- Uji beban tidak diulang setelah putaran kedua.
- Semua pengguna harus login ulang setelah upgrade.
- Halaman persiapan ujian (sekitar 2.500 baris) dan bank soal (sekitar 1.700 baris) belum dipecah.
