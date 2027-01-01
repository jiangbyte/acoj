#!/usr/bin/env bash
# PostgreSQL 逻辑备份（默认本项目 acoj-go-postgres）
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${OUT_DIR:-$ROOT/data/backup}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-acoj-go-postgres}"
DB="${DB:-acoj}"
TS="$(date +%Y%m%d_%H%M%S)"
mkdir -p "$OUT_DIR"
FILE="$OUT_DIR/${DB}_${TS}.sql.gz"
echo "backing up $DB -> $FILE"
docker exec "$POSTGRES_CONTAINER" pg_dump -U acoj "$DB" \
  | gzip -c > "$FILE"
echo "done: $FILE ($(wc -c < "$FILE") bytes)"
