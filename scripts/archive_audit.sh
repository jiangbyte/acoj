#!/usr/bin/env bash
# 审计归档：导出早于保留期的登录/操作日志；默认保留 180 天，不删库除非 ARCHIVE_DELETE=1
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${OUT_DIR:-$ROOT/data/audit_archive}"
MYSQL_CONTAINER="${MYSQL_CONTAINER:-acoj-mysql}"
MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-infra123!}"
DB="${DB:-acoj_gozero}"
RETAIN_DAYS="${RETAIN_DAYS:-180}"
TS="$(date +%Y%m%d_%H%M%S)"
CUTOFF="$(date -d "$RETAIN_DAYS days ago" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -v-"${RETAIN_DAYS}d" '+%Y-%m-%d %H:%M:%S')"
mkdir -p "$OUT_DIR"
LOGIN_CSV="$OUT_DIR/login_${TS}.csv"
OPER_CSV="$OUT_DIR/oper_${TS}.csv"
MANIFEST="$OUT_DIR/manifest_${TS}.sm3"

echo "archive audit before $CUTOFF (retain ${RETAIN_DAYS}d)"
docker exec "$MYSQL_CONTAINER" mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --batch --raw -e \
  "SELECT id,user_id,username,ip,user_agent,result,message,prev_hash,row_hash,hash_version,created_at FROM $DB.sys_login_log WHERE created_at < '$CUTOFF' ORDER BY id" \
  > "$LOGIN_CSV"
docker exec "$MYSQL_CONTAINER" mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --batch --raw -e \
  "SELECT id,user_id,username,module,action,method,path,ip,latency_ms,result,message,prev_hash,row_hash,hash_version,created_at FROM $DB.sys_oper_log WHERE created_at < '$CUTOFF' ORDER BY id" \
  > "$OPER_CSV"

{
  echo "cutoff=$CUTOFF"
  echo "login=$(wc -l < "$LOGIN_CSV")"
  echo "oper=$(wc -l < "$OPER_CSV")"
  if command -v sm3sum >/dev/null 2>&1; then
    sm3sum "$LOGIN_CSV" "$OPER_CSV"
  else
    # 回退：用 openssl 或 sha256 标记（部署侧可用国密工具替换）
    sha256sum "$LOGIN_CSV" "$OPER_CSV" | sed 's/^/sha256 /'
  fi
} > "$MANIFEST"

if [[ "${ARCHIVE_DELETE:-0}" == "1" ]]; then
  echo "ARCHIVE_DELETE=1: deleting archived rows from DB"
  docker exec "$MYSQL_CONTAINER" mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e \
    "DELETE FROM $DB.sys_login_log WHERE created_at < '$CUTOFF'; DELETE FROM $DB.sys_oper_log WHERE created_at < '$CUTOFF';"
fi
echo "done: $LOGIN_CSV $OPER_CSV $MANIFEST"
