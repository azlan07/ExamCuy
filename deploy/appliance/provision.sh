#!/bin/sh
# Runs inside the build VM (called by build-ova.sh), then powers it off.
set -eu
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -y -q --no-install-recommends postgresql openssl ca-certificates cron anacron curl

install -d /opt/examify-bundle
tar -xzf /tmp/bundle.tar.gz -C /opt/examify-bundle --strip-components=1
cp /tmp/appliance/firstboot.sh /opt/examify-bundle/
install -m 644 /tmp/appliance/examify-firstboot.service /etc/systemd/system/
install -m 755 /tmp/appliance/examify-password /usr/local/sbin/
systemctl enable examify-firstboot

timedatectl set-timezone Asia/Jakarta
hostnamectl set-hostname examify
echo '127.0.1.1 examify' >> /etc/hosts
fallocate -l 1G /swapfile && chmod 600 /swapfile && mkswap -q /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab

# cloud-init ties the network to this VM's MAC address; an imported VM gets a new one.
apt-get purge -y -q cloud-init
rm -rf /etc/cloud /var/lib/cloud /etc/netplan/*
cat > /etc/systemd/network/10-lan.network <<'EOF'
[Match]
Name=en*

[Network]
DHCP=ipv4
EOF
systemctl enable systemd-networkd
systemctl disable ssh

apt-get clean
rm -rf /var/lib/apt/lists/* /tmp/* /etc/ssh/ssh_host_* /root/.ssh /root/.bash_history
journalctl --rotate --vacuum-time=1s >/dev/null 2>&1 || true
# Empty so every imported VM generates its own; systemd may have a temporary file mounted on top.
umount /etc/machine-id 2>/dev/null || true
: > /etc/machine-id
fstrim / || true
poweroff
