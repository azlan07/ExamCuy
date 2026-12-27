#!/bin/sh
# Daily database dump, kept for 14 days, plus a copy of the uploaded images and audio.
# Copy these files off the VM as well.
set -eu
umask 077
file=/var/backups/examify/examify-$(date +%F-%H%M).dump
su postgres -c "pg_dump -Fc examify" > "$file.tmp"
mv "$file.tmp" "$file"
find /var/backups/examify -name 'examify-*.dump' -mtime +14 -delete
# Media files never change after upload, so one growing copy serves every dump.
if [ -d /var/lib/examify ]; then
	mkdir -p /var/backups/examify/media
	cp -ru /var/lib/examify/. /var/backups/examify/media/
fi
