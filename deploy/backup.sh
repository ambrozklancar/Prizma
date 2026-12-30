#!/bin/bash
# Daily MySQL backup. Runs in the "backup" service of docker-compose.yml.
#   bash /backup.sh        checks every hour, makes one backup per day
#   bash /backup.sh now    makes an extra backup immediately (before an update)
set -uo pipefail
umask 077

directory="${BACKUP_DIR:-/backups}"
keep_days="${BACKUP_KEEP_DAYS:-30}"
export MYSQL_PWD="$MYSQL_PASSWORD"

backup() {
  local target="$1" partial="$1.partial"
  if mysqldump --host="${MYSQL_HOST:-mysql}" --port="${MYSQL_PORT:-3306}" --user="$MYSQL_USER" \
      --single-transaction --no-tablespaces --set-gtid-purged=OFF \
      --default-character-set=utf8mb4 "$MYSQL_DATABASE" | gzip > "$partial" \
    && gzip -dc "$partial" | tail -n 1 | grep -q '^-- Dump completed'; then
    # The project folder owner must be able to copy the file elsewhere.
    chown "${BACKUP_OWNER:-1000:10}" "$partial" 2>/dev/null || true
    mv "$partial" "$target"
    echo "$(date '+%F %T') backup created: $target"
    # Old backups are removed only after a new one succeeded.
    find "$directory" -maxdepth 1 -name 'prizma-*.sql.gz' -mtime "+$keep_days" -delete
    return 0
  fi
  rm -f "$partial"
  echo "$(date '+%F %T') BACKUP FAILED: $target" >&2
  return 1
}

if [ "${1:-}" = now ]; then
  backup "$directory/prizma-$(date '+%F-%H%M%S').sql.gz"
  exit
fi

trap 'exit 0' TERM INT
while true; do
  pause=3600
  today="$directory/prizma-$(date '+%F').sql.gz"
  if [ ! -s "$today" ]; then
    backup "$today" || pause=300
  fi
  sleep "$pause" &
  wait $!
done
