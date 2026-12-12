#!/usr/bin/env bash
# MySQL 逻辑备份（默认本项目 acoj-mysql）
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${OUT_DIR:-$ROOT/data/backup}"
MYSQL_CONTAINER="${MYSQL_CONTAINER:-acoj-mysql}"
MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-infra123!}"
DB="${DB:-acoj_gozero}"
TS="$(date +%Y%m%d_%H%M%S)"
mkdir -p "$OUT_DIR"
FILE="$OUT_DIR/${DB}_${TS}.sql.gz"
echo "backing up $DB -> $FILE"
docker exec "$MYSQL_CONTAINER" mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction --routines --triggers "$DB" \
  | gzip -c > "$FILE"
echo "done: $FILE ($(wc -c < "$FILE") bytes)"
