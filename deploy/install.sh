#!/bin/sh
# Run as root on a fresh Debian 12+ / Ubuntu Server VM, from the extracted bundle directory.
# Safe to run again to upgrade: the database and /etc/examify/examify.env are kept.
set -eu
[ "$(id -u)" = 0 ] || { echo "run as root" >&2; exit 1; }
cd "$(dirname "$0")"
env_file=/etc/examify/examify.env

if [ ! -f "$env_file" ]; then
	: "${ADMIN_EMAIL:?set ADMIN_EMAIL=you@school.sch.id}"
	: "${ADMIN_PASSWORD:?set ADMIN_PASSWORD (8+ characters)}"
	[ "${#ADMIN_PASSWORD}" -ge 8 ] || { echo "ADMIN_PASSWORD needs 8+ characters" >&2; exit 1; }
fi

# SKIP_APT=1: the VirtualBox appliance ships the packages and must install offline.
if [ -z "${SKIP_APT:-}" ]; then
	apt-get update -q
	# anacron runs the daily backup even when the VM was off at the scheduled hour.
	DEBIAN_FRONTEND=noninteractive apt-get install -y -q --no-install-recommends postgresql openssl ca-certificates cron anacron
fi
systemctl enable --now postgresql

id examify >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin examify
install -d /opt/examify /etc/examify /var/backups/examify
# Unlink first: a running binary cannot be overwritten in place.
rm -rf /opt/examify/server /opt/examify/web /opt/examify/migrations
cp -r server migrations web /opt/examify/
chmod 755 /opt/examify/server
chmod -R a+rX /opt/examify

if [ ! -f "$env_file" ]; then
	db_password=$(openssl rand -hex 24)
	psql_su() { su postgres -c "psql -v ON_ERROR_STOP=1 -q $1"; }
	echo "DO \$\$ BEGIN CREATE ROLE examify LOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
ALTER ROLE examify PASSWORD '$db_password';" | psql_su ""
	su postgres -c "psql -Atc \"SELECT 1 FROM pg_database WHERE datname='examify'\"" | grep -q 1 ||
		su postgres -c "createdb -O examify examify"
	echo 'CREATE EXTENSION IF NOT EXISTS "uuid-ossp";' | psql_su "-d examify"
	(
		umask 077
		cat > "$env_file" <<EOF
PORT=80
DATABASE_URL=postgres://examify:$db_password@127.0.0.1:5432/examify?sslmode=disable
JWT_SECRET=$(openssl rand -hex 32)
STATIC_DIR=/opt/examify/web
MIGRATIONS_DIR=/opt/examify/migrations
ADMIN_EMAIL=$ADMIN_EMAIL
ADMIN_PASSWORD=$ADMIN_PASSWORD
SEED_DEMO=false
DB_MAX_CONNS=20
DB_MIN_CONNS=5
EOF
	)
fi

install -m 644 examify.service /etc/systemd/system/examify.service
install -m 755 backup.sh /etc/cron.daily/examify-backup
systemctl daemon-reload
systemctl enable examify
systemctl restart examify
echo "Done. Open http://$(hostname -I 2>/dev/null | cut -d' ' -f1)/"
