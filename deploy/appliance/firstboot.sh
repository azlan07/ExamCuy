#!/bin/sh
# Runs once on the first boot of the appliance, so no two installations share a secret.
set -eu
env_file=/etc/examify/examify.env
random() { openssl rand -base64 96 | tr -dc 'a-km-np-z2-9' | cut -c1-12; }

# A retry after a failed boot must show the password that was really stored.
admin_password=$(sed -n 's/^ADMIN_PASSWORD=//p' "$env_file" 2>/dev/null || true)
[ -n "$admin_password" ] || admin_password=$(random)
root_password=$(random)

SKIP_APT=1 ADMIN_EMAIL=admin@cuyexam.local ADMIN_PASSWORD="$admin_password" sh /opt/examify-bundle/install.sh

tries=0
until curl -fs http://127.0.0.1/api/health >/dev/null; do
	tries=$((tries + 1))
	[ "$tries" -lt 60 ] || { echo "cuyexam did not start" >&2; exit 1; }
	sleep 2
done
sed -i '/^ADMIN_PASSWORD=/d' "$env_file"
echo "root:$root_password" | chpasswd

cat > /etc/issue <<EOF

  cuyexam siap.

  Alamat untuk siswa : http://\\4/
  Login aplikasi     : admin@cuyexam.local  /  $admin_password
  Login konsol ini   : root  /  $root_password

  Catat keduanya. Ganti password admin dengan perintah: examify-password

EOF
chmod 644 /etc/issue
systemctl disable examify-firstboot
systemctl --no-block restart getty@tty1
