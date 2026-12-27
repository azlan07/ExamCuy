# cuyexam di VirtualBox (`examify.ova`)

`examify.ova` adalah VM siap pakai: Debian 12 tanpa desktop, PostgreSQL, dan aplikasi cuyexam. Tidak perlu memasang apa pun di dalamnya dan tidak perlu internet.

Nama berkas, service, dan perintah tetap `examify` (nama lama) supaya instalasi yang sudah berjalan bisa di-upgrade.

## 1. Yang dibutuhkan

- VirtualBox 7 di komputer server (Windows atau Linux).
- RAM komputer server minimal 4 GB (VM memakai 2 GB, 2 vCPU).
- Ruang disk 10 GB.
- Komputer server terhubung ke jaringan yang sama dengan komputer siswa, sebaiknya lewat kabel.

## 2. Impor

1. Buka VirtualBox, pilih **File > Import Appliance**.
2. Pilih `examify.ova`.
3. Pada **MAC Address Policy**, pilih **Generate new MAC addresses**.
4. Klik **Finish**.

## 3. Atur jaringan (wajib)

1. Pilih VM **cuyexam** > **Settings > Network > Adapter 1**.
2. **Attached to:** `Bridged Adapter`.
3. **Name:** kartu jaringan komputer server yang tersambung ke jaringan siswa (misalnya Ethernet).

Jangan memakai NAT. Dengan NAT, komputer siswa tidak bisa membuka server.

## 4. Jalankan

Klik **Start**. Boot pertama butuh sekitar 1 sampai 2 menit karena database dan kata sandi dibuat saat itu. Tunggu sampai layar menampilkan:

```
cuyexam siap.

Alamat untuk siswa : http://192.168.1.50/
Login aplikasi     : admin@cuyexam.local  /  xxxxxxxxxxxx
Login konsol ini   : root  /  xxxxxxxxxxxx
```

**Catat kedua kata sandi.** Kata sandi dibuat acak untuk setiap instalasi. Bila layar belum menampilkannya, tekan Enter.

## 5. Ganti kata sandi admin

Di layar VM, masuk sebagai `root`, lalu:

```bash
examify-password
```

Untuk akun lain: `examify-password nama@sekolah.sch.id`.

## 6. Pakai

Di komputer siswa atau guru, buka alamat yang tampil di layar VM, misalnya `http://192.168.1.50/`. Masuk sebagai admin, isi identitas di menu **Sekolah**, lalu buat akun guru dan impor akun siswa di menu **Pengguna**.

Matikan VM dengan `poweroff` di konsol, atau **ACPI Shutdown** di VirtualBox. Jangan **Power Off** paksa saat ujian.

## 7. IP tetap

Alamat server tidak boleh berubah saat ujian. Cara termudah: buat reservasi DHCP di router untuk VM ini.

Bila tidak ada router yang bisa diatur, ubah `/etc/systemd/network/10-lan.network` (sesuaikan alamatnya), lalu jalankan `systemctl restart systemd-networkd`:

```ini
[Match]
Name=en*

[Network]
Address=192.168.1.50/24
Gateway=192.168.1.1
```

## 8. Backup dan pemulihan

Backup database berjalan harian dan disimpan 14 hari di `/var/backups/examify`. Gambar dan audio soal disalin ke folder `media` di tempat yang sama. Backup manual:

```bash
sh /etc/cron.daily/examify-backup
```

Ambil juga **Snapshot** di VirtualBox sebelum hari ujian. Snapshot dan backup di dalam VM hilang bila disk komputer server rusak, jadi salin VM (**File > Export Appliance**) ke media lain setelah ujian.

## 9. Memperbarui aplikasi

Lakukan backup dahulu, jangan saat ujian berlangsung.

1. Di komputer pengembang: `sh deploy/build-bundle.sh`.
2. Di folder yang berisi `examify-bundle.tar.gz`, jalankan server sementara: `python3 -m http.server 8000` (Windows: `py -m http.server 8000`).
3. Di konsol VM (ganti `IP_PC` dengan alamat komputer tersebut):

```bash
cd /tmp && curl -O http://IP_PC:8000/examify-bundle.tar.gz
tar -xzf examify-bundle.tar.gz
SKIP_APT=1 sh examify/install.sh
```

4. Matikan server sementara di komputer pengembang.

## 10. Bila bermasalah

| Gejala | Periksa |
|---|---|
| Layar tidak menampilkan alamat IP | Adapter harus `Bridged`, kabel tersambung, router memberi DHCP |
| Siswa tidak bisa membuka alamat | Komputer siswa di jaringan yang sama; Wi-Fi tidak memakai "client isolation" |
| Tulisan "cuyexam siap" tidak muncul | Masuk konsol belum bisa (belum ada kata sandi). Restart VM; penyiapan diulang otomatis |
| Aplikasi mati | `systemctl status examify`, `journalctl -u examify -n 50` |

## 11. Keamanan

- Koneksi memakai HTTP tanpa enkripsi. Gunakan jaringan ujian terpisah dan jangan diekspos ke internet.
- Layar konsol menampilkan kata sandi. Kunci komputer server dan batasi siapa yang bisa melihatnya.
- SSH dimatikan.

Kapasitas, mode ujian terkunci, dan browser yang didukung: lihat [DEPLOY_VM.md](DEPLOY_VM.md).

## Membuat ulang `examify.ova`

```bash
sh deploy/build-ova.sh
```

Butuh Linux amd64 dengan VirtualBox 7, `curl`, `ssh`, `python3`, internet, serta pnpm dan Go 1.26 atau Docker. Sediakan ruang kosong sekitar 10 GB dan pastikan port 2222 dan 8123 bebas.

Yang dikerjakan skrip:

1. Membangun aplikasi (`build-bundle.sh`).
2. Mengunduh image resmi Debian 12 dan mencocokkan checksum-nya.
3. Menyalakan VM sementara, memasang PostgreSQL dan aplikasi, lalu menghapus kunci SSH, riwayat, dan identitas mesin.
4. Mengekspor `deploy/examify.ova` beserta `examify.ova.sha256`, lalu menghapus VM sementara.

Kata sandi tidak ikut tersimpan di OVA; dibuat saat boot pertama. Berkas OVA diabaikan git dan terlalu besar untuk GitHub (batas 100 MB per berkas), jadi bagikan lewat flash disk atau jaringan lokal.

Periksa salinan sebelum impor:

```bash
cd deploy && sha256sum -c examify.ova.sha256
```

Bila berhenti dengan pesan `build VM did not come up`, pastikan virtualisasi (VT-x/AMD-V) aktif di BIOS dan jalankan ulang.
