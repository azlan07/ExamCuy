# Bundel ke satu VM Linux ringan

Satu VM berisi satu binary Go (API, WebSocket, dan file web) serta PostgreSQL. VM tidak memerlukan Node, nginx, Docker, atau Redis. Internet hanya dibutuhkan saat pemasangan paket (`apt`).

## 1. Spesifikasi VM

| Bagian | Nilai |
|---|---|
| OS | Debian 12 minimal atau Ubuntu Server LTS, amd64, tanpa desktop |
| CPU | 2 vCPU |
| RAM | 2 GB (swap 1 GB disarankan) |
| Disk | 20 GB |
| Jaringan | **Bridged Adapter** |

Jangan memakai NAT. Dengan NAT, semua komputer siswa terlihat sebagai satu IP, sehingga batas login per IP (120 per menit) berlaku untuk satu lab sekaligus dan log pengawasan tidak bisa membedakan komputer.

Beri VM alamat IP tetap (reservasi DHCP di router atau IP statis).

## 2. Membuat bundel (di komputer pengembang)

Butuh pnpm, serta Go 1.26 atau Docker.

```bash
sh deploy/build-bundle.sh
```

Hasil: `deploy/examify-bundle.tar.gz` (sekitar 6 MB) berisi `server`, `migrations/`, `web/`, `install.sh`, `examify.service`, `backup.sh`.

## 3. Memasang (di VM, sebagai root)

```bash
scp deploy/examify-bundle.tar.gz user@IP_VM:/tmp/        # dari komputer pengembang
tar -xzf /tmp/examify-bundle.tar.gz -C /tmp              # di VM
ADMIN_EMAIL=admin@sekolah.sch.id ADMIN_PASSWORD='ganti-password-ini' sh /tmp/examify/install.sh
```

Skrip memasang PostgreSQL, membuat database dengan password acak, membuat `JWT_SECRET` acak, menyimpan konfigurasi di `/etc/examify/examify.env` (hanya root), memasang service `examify` di port 80, dan menjadwalkan backup harian. Buka `http://IP_VM/` dari komputer siswa.

Setelah akun admin terbentuk, hapus baris `ADMIN_PASSWORD` dari `examify.env`.

**Upgrade:** buat bundel baru lalu jalankan `install.sh` lagi. Database, `examify.env`, serta gambar dan audio soal dipertahankan. Lakukan backup dahulu dan jangan upgrade saat ujian berlangsung.

Migrasi `018` mengubah kolom `seb_required` menjadi `lockdown`: ujian yang dulu wajib SEB sekarang memakai Mode Ujian Terkunci. Binary lama tidak bisa dijalankan lagi di database yang sudah dimigrasi, jadi kembali ke versi lama berarti memulihkan backup. `SEB_CONFIG_KEY` di `examify.env` tidak dipakai lagi dan boleh dihapus.

Migrasi `019` menambah kelas, identitas sekolah, dan tambahan waktu. Data lama tidak berubah.

## 4. Konfigurasi

| Variabel | Keterangan |
|---|---|
| `PORT` | Port HTTP (80 pada instalasi) |
| `DATABASE_URL` | Koneksi PostgreSQL |
| `JWT_SECRET` | Wajib acak, minimal 16 karakter (`openssl rand -hex 32`). Server menolak jalan bila lemah |
| `STATIC_DIR`, `MIGRATIONS_DIR` | Lokasi file web dan migrasi |
| `UPLOAD_DIR` | Tempat gambar dan audio soal. Service memakai `/var/lib/examify`; tidak perlu diisi |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | Membuat super admin pertama bila belum ada (password 8+ karakter) |
| `SEED_DEMO` | `true` membuat akun demo. Biarkan `false` di sekolah |
| `DB_MAX_CONNS`, `DB_MIN_CONNS` | 20 dan 5 |

## 5. Operasional

```bash
systemctl status examify
journalctl -u examify -f
ls /var/backups/examify            # backup harian, disimpan 14 hari
```

`/var/backups/examify/media` berisi salinan gambar dan audio soal. Salinan ini hanya bertambah dan tidak ikut dihapus setelah 14 hari.

Pulihkan backup (menimpa data yang ada):

```bash
systemctl stop examify
su postgres -c "pg_restore --clean --if-exists -d examify" < /var/backups/examify/NAMA.dump
systemctl start examify                                   # membuat /var/lib/examify
cp -r /var/backups/examify/media/. /var/lib/examify/      # gambar dan audio soal
chown -R examify: /var/lib/examify
```

Salin backup ke luar VM, dan ambil snapshot VirtualBox sebelum hari ujian.

## 6. Kapasitas yang sudah diukur

Diuji 21 Desember 2026: server dan PostgreSQL dibatasi pada 2 core yang sama, klien dengan IP berbeda, 40 soal pilihan ganda, autosave tiap 2 sampai 6 detik (lebih berat dari pemakaian normal) selama 60 detik.

| Ukuran | 50 siswa | 150 siswa |
|---|---|---|
| Login serentak (p95) | 1,8 s | 5,4 s |
| Mulai serentak (p95) | 0,25 s | 0,5 s |
| Autosave (p95) | 9 ms | 6 ms |
| Submit serentak (p95) | 0,26 s | 0,53 s |
| Kegagalan | 0 | 0 |
| RSS puncak server | 75 MB | 196 MB |

PostgreSQL memakai puncak sekitar 95 MB (dibatasi 768 MB saat uji). Login lambat karena bcrypt memakai CPU.

Batas pengujian: dilakukan di mesin host lewat loopback, bukan di VM VirtualBox dan bukan lewat LAN atau Wi-Fi. Core VM biasanya lebih lambat. Lakukan uji coba dengan komputer asli sebelum ujian sungguhan.

## 7. Catatan HTTP di jaringan lokal

Instalasi ini memakai HTTP tanpa enkripsi. Password dan token bisa disadap oleh perangkat lain di jaringan yang sama. Gunakan jaringan ujian terpisah, jangan diekspos ke internet, dan pasang HTTPS (reverse proxy dengan sertifikat) bila jaringan tidak bisa dipercaya.

## 8. Perangkat siswa dan Mode Ujian Terkunci

SEB tidak dipakai lagi. Guru menyalakan **Mode Ujian Terkunci** per ujian (bawaan: menyala). Saat ujian dimulai, browser masuk layar penuh. Keluar dari halaman (ganti tab atau aplikasi, pindah jendela, keluar layar penuh) dihitung satu pelanggaran dan pengawas diberi tahu. Siswa yang tetap di luar mendapat satu pelanggaran lagi setiap 20 detik. Pelanggaran ke-3 menutup ujian, mengumpulkan jawaban yang tersimpan, dan menandai siswa **CURANG**. Guru bisa memakai **Buka kembali** bila tuduhan keliru.

Yang juga dijaga:

- Satu siswa hanya bisa mengerjakan di satu perangkat. Membuka ujian di perangkat lain menutup yang lama dan memberi tahu pengawas.
- Salin, tempel, klik kanan, dan pintasan keyboard diblokir. Print Screen, developer tools, dan layar kedua dicatat tanpa dihitung sebagai pelanggaran.
- Nama dan email siswa tercetak samar di lembar soal, supaya foto layar bisa dilacak.

**Batas yang harus diketahui:**

- Halaman web tidak bisa mengunci perangkat. Alt+Tab, tombol Home, dan perangkat kedua tidak bisa dicegah; yang bisa dilakukan hanya mendeteksi dan menghukum.
- iPhone tidak mendukung layar penuh untuk halaman biasa. Di sana hanya perpindahan halaman yang terdeteksi.
- Panggilan telepon, notifikasi yang dibuka, atau baterai lemah bisa tercatat sebagai pelanggaran.
- Bila browser menolak layar penuh, siswa mendapat tombol **Lanjutkan Tanpa Layar Penuh** dan pengawas diberi tahu.
- Pengawas tetap diperlukan di ruangan.

**Browser minimal:** sekitar Chrome/Android 88, Firefox 78, Safari/iOS 14.1. Windows 7/8 memakai Chrome 109 atau Firefox ESR 115 (cukup). Diuji langsung dengan Chromium 90 dan Chromium terbaru; Firefox dan Safari lama **belum** diuji. iOS 12 dan Chrome Android yang lebih tua dari 88 tidak didukung penuh. Uji satu perangkat tertua sebelum hari ujian.

**Penguatan opsional di perangkat** (lebih kuat daripada deteksi di halaman):

- Windows: di halaman **Pengawasan**, klik **Unduh peluncur**, lalu salin `cuyexam-kiosk.bat` ke komputer siswa. Browser terbuka tanpa tab dan alamat. Peluncur juga mengizinkan halaman mengunci tombol sistem (Alt+Tab, tombol Windows) lewat Keyboard Lock API di Chrome 68+ atau Edge 79+. Keluar: Alt+F4. **Belum diuji di Windows asli**; coba di satu komputer dulu. Pakai akun Windows terbatas.
- Android: aktifkan "Sematkan aplikasi/layar" (Screen pinning) lalu sematkan Chrome.
- iPhone/iPad: aktifkan Guided Access (Akses Terpandu).

## 9. Menambah banyak siswa

Menu **Pengguna** > **Impor siswa dari CSV**. Unduh template (`nama,nis,kelas,password`), maksimal 500 baris per berkas. Baris yang gagal ditampilkan beserta alasannya.

- Siswa masuk dengan NIS. Kolom `email` boleh dipakai sebagai ganti `nis`.
- Password boleh dikosongkan. Setelah impor, buat password dan kartunya sekaligus lewat **Buat kartu login**, per kelas. Membuat kartu lagi mengganti password kelas itu, jadi cetak sekali sebelum ujian.
- Isi menu **Sekolah** lebih dahulu supaya kop tercetak di kartu, daftar hadir, dan berita acara.
