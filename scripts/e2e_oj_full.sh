#!/usr/bin/env bash
# OJ 模块完整联调：system + portal（分类/标签/题目/用例/提交/竞赛公告答疑滚榜/练习工作台）。
# 前置：system :8888、portal :8890、PostgreSQL、Redis；判题 sandbox 可选（提交只断言受理与状态字段）。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SYS="${SYS_URL:-http://127.0.0.1:8888/api/v1}"
POR="${POR_URL:-http://127.0.0.1:8890/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
ADMIN_USER="${SMOKE_USER:-superadmin}"
ADMIN_PASS="${SMOKE_PASS:-Admin@123456}"
REDIS_PASS="${REDIS_PASS:-infra123!}"
REDIS_CONTAINER="${REDIS_CONTAINER:-acoj-go-redis}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-acoj-go-postgres}"
TS="$(date +%s)"

redis_cli() { docker exec "$REDIS_CONTAINER" redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"; }
source "$(dirname "${BASH_SOURCE[0]}")/lib/postgres.sh"
enc() { go run "$ROOT/scripts/pwdenc/main.go" "$PRIV" "$1"; }

json_get() { python3 -c "import sys,json; d=json.load(sys.stdin); print(d$1)"; }
code_of() { python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))"; }

assert_ok() {
  local name="$1" body="$2"
  if [[ -z "${body//[$'\t\r\n ']/}" ]]; then
    echo "OK   $name (empty)"
    return 0
  fi
  local got; got="$(printf '%s' "$body" | code_of)"
  if [[ "$got" != "200" ]]; then
    echo "FAIL $name code=$got body=$body" >&2
    exit 1
  fi
  echo "OK   $name"
}

assert_code() {
  local name="$1" want="$2" body="$3"
  if [[ -z "${body//[$'\t\r\n ']/}" ]]; then
    echo "FAIL $name empty body, want code=$want" >&2
    exit 1
  fi
  local got; got="$(printf '%s' "$body" | code_of)"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $name want=$want got=$got body=$body" >&2
    exit 1
  fi
  echo "OK   $name ($got)"
}

http_post() {
  local url="$1" data="$2"
  shift 2
  local tmp http body
  tmp="$(mktemp)"
  http="$(curl -sS -o "$tmp" -w '%{http_code}' -X POST "$@" -d "$data" "$url")"
  body="$(cat "$tmp")"
  rm -f "$tmp"
  printf '%s\n%s' "$http" "$body"
}

assert_write() {
  local name="$1" http="$2" body="$3"
  if [[ "$http" != "200" ]]; then
    echo "FAIL $name http=$http body=$body" >&2
    exit 1
  fi
  assert_ok "$name" "$body"
}

assert_shape() {
  local name="$1" body="$2"
  shift 2
  printf '%s' "$body" | NAME="$name" SPECS="$*" python3 -c '
import json, os, sys
name = os.environ["NAME"]
specs = [s for s in os.environ.get("SPECS", "").split() if s]
d = json.load(sys.stdin)
assert d.get("code") == 200, d
data = d.get("data")
for spec in specs:
    path, typ = spec.split("=", 1)
    cur = data
    for p in [x for x in path.split(".") if x]:
        if isinstance(cur, dict) and p in cur:
            cur = cur[p]
        else:
            print(f"FAIL {name} missing data.{path}", file=sys.stderr)
            sys.exit(1)
    ok = True
    if typ == "str":
        ok = isinstance(cur, str)
    elif typ == "digit_str":
        ok = isinstance(cur, str) and cur.isdigit()
    elif typ == "bool_str01":
        ok = cur in ("0", "1")
    elif typ == "list":
        ok = isinstance(cur, list)
    elif typ == "dict":
        ok = isinstance(cur, dict)
    elif typ == "phase":
        ok = cur in ("draft", "upcoming", "running", "ended")
    elif typ == "mode":
        ok = cur in ("acm", "oi", "ioi", "homework")
    elif typ == "datetime":
        ok = isinstance(cur, str) and len(cur) >= 19
    elif typ == "int":
        ok = isinstance(cur, int) and not isinstance(cur, bool)
    else:
        ok = False
    if not ok:
        print(f"FAIL {name} data.{path} want {typ} got {type(cur).__name__}:{cur!r}", file=sys.stderr)
        sys.exit(1)
print(f"OK   {name}.shape")
'
}

assert_page() {
  local name="$1" body="$2"
  assert_ok "$name" "$body"
  assert_shape "$name" "$body" records=list current=int size=int total=int pages=int
}

login_sys() {
  local CAP CID CCODE CPWD LOGIN
  CAP="$(curl -sS "$SYS/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
  CPWD="$(enc "$ADMIN_PASS")"
  LOGIN="$(curl -sS -X POST "$SYS/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$ADMIN_USER\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
  assert_ok "sys_login" "$LOGIN"
  TOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
  AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
}

login_portal() {
  local user="$1" pass="$2"
  local CAP CID_C CCODE CPWD LOGIN key
  CAP="$(curl -sS "$POR/auth/captcha")"
  CID_C="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE=""
  for pref in biz portal admin; do
    local v
    v="$(redis_cli GET "${pref}:captcha:$CID_C" | tr -d '\r' || true)"
    if [[ -n "$v" && "$v" != "(nil)" ]]; then CCODE="$v"; break; fi
  done
  if [[ -z "$CCODE" || "$CCODE" == "(nil)" ]]; then
    key="$(redis_cli --scan --pattern "*captcha:${CID_C}" | head -1 || true)"
    if [[ -n "$key" ]]; then CCODE="$(redis_cli GET "$key" | tr -d '\r')"; fi
  fi
  [[ -n "$CCODE" && "$CCODE" != "(nil)" ]] || { echo "FAIL portal captcha code not found for $CID_C" >&2; exit 1; }
  CPWD="$(enc "$pass")"
  LOGIN="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$user\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID_C\",\"captcha_code\":\"$CCODE\"}")"
  assert_ok "portal_login($user)" "$LOGIN"
  PTOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
  PAUTH=(-H "Authorization: $PTOKEN" -H 'Content-Type: application/json')
}

cleanup_submissions() {
  local sub_filter=""
  [[ -n "${PID:-}" ]] && sub_filter="problem_id=$PID"
  if [[ -n "${BUID:-}" ]]; then
    [[ -n "$sub_filter" ]] && sub_filter="$sub_filter OR "
    sub_filter="${sub_filter}user_id=$BUID"
  fi
  if [[ -n "$sub_filter" ]]; then
    pg_cli -c "
      DELETE FROM oj_submission_case WHERE submission_id IN (SELECT id FROM oj_submission WHERE $sub_filter);
      DELETE FROM oj_judge_task WHERE submission_id IN (SELECT id FROM oj_submission WHERE $sub_filter);
      DELETE FROM oj_submission WHERE $sub_filter;" >/dev/null 2>&1 || true
  fi
}

cleanup() {
  set +e
  cleanup_submissions
  if [[ -n "${TOKEN:-}" ]]; then
    local AUTH_C=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
    [[ -n "${ANN_ID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/contest/announcement/delete" -d "{\"id\":\"$ANN_ID\"}" >/dev/null
    [[ -n "${CID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/contest/delete" -d "{\"ids\":[\"$CID\"]}" >/dev/null
    [[ -n "${TC_ID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/testcase/delete" -d "{\"id\":\"$TC_ID\"}" >/dev/null
    [[ -n "${PID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/problem/delete" -d "{\"ids\":[\"$PID\"]}" >/dev/null
    [[ -n "${TAG_ID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/tag/delete" -d "{\"ids\":[\"$TAG_ID\"]}" >/dev/null
    [[ -n "${CAT_ID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/category/delete" -d "{\"ids\":[\"$CAT_ID\"]}" >/dev/null
    [[ -n "${BUID:-}" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}" >/dev/null
  fi
}
trap cleanup EXIT

echo "== 0. login system =="
redis_cli DEL 'rbac:user:perms:1' 'rbac:user:resources:1' >/dev/null || true
login_sys

# ---------- category / tag ----------
echo "== 1. system category CRUD =="
assert_page "category_page" "$(curl -sS "${AUTH[@]}" "$SYS/oj/category/page?current=1&size=10")"
CAT_CREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/category/create" -d "{\"name\":\"E2E分类_${TS}\",\"sort\":\"10\"}")"
assert_ok "category_create" "$CAT_CREATE"
CAT_ID="$(printf '%s' "$CAT_CREATE" | json_get "['data']['id']")"
assert_ok "category_update" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/category/update" -d "{\"id\":\"$CAT_ID\",\"name\":\"E2E分类改_${TS}\",\"sort\":\"11\"}")"
CAT_OPTS="$(curl -sS "${AUTH[@]}" "$SYS/oj/category/options")"
assert_ok "category_options" "$CAT_OPTS"
assert_shape "category_options" "$CAT_OPTS" items=list
printf '%s' "$CAT_OPTS" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['items']
assert any(i.get('id')=='$CAT_ID' for i in items), items
print('OK   category_options.contains')
"

echo "== 2. system tag CRUD =="
assert_page "tag_page" "$(curl -sS "${AUTH[@]}" "$SYS/oj/tag/page?current=1&size=10")"
TAG_CREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/tag/create" -d "{\"name\":\"e2e-tag-${TS}\"}")"
assert_ok "tag_create" "$TAG_CREATE"
TAG_ID="$(printf '%s' "$TAG_CREATE" | json_get "['data']['id']")"
assert_ok "tag_update" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/tag/update" -d "{\"id\":\"$TAG_ID\",\"name\":\"e2e-tag-upd-${TS}\"}")"
TAG_OPTS="$(curl -sS "${AUTH[@]}" "$SYS/oj/tag/options")"
assert_ok "tag_options" "$TAG_OPTS"
assert_shape "tag_options" "$TAG_OPTS" items=list

# ---------- problem + testcase ----------
echo "== 3. system problem create/update/detail/page =="
PKEY="E2E${TS}"
PCREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/create" -d "{
  \"problem_key\":\"$PKEY\",
  \"title\":\"[E2E] A+B\",
  \"statement_format\":\"markdown\",
  \"description\":\"输入 a b，输出 a+b\",
  \"input_desc\":\"一行两个整数\",
  \"output_desc\":\"一行一个整数\",
  \"hint\":\"e2e\",
  \"time_limit_ms\":\"1000\",
  \"memory_limit_mb\":\"256\",
  \"difficulty\":\"1\",
  \"category_id\":\"$CAT_ID\",
  \"languages\":[\"cpp\",\"c\",\"python3\"],
  \"status\":\"1\",
  \"visibility\":\"0\",
  \"tags\":[\"e2e-tag-upd-${TS}\"],
  \"samples\":[{\"input_text\":\"1 2\\n\",\"output_text\":\"3\\n\",\"sort\":\"0\"}]
}")"
assert_ok "problem_create" "$PCREATE"
PID="$(printf '%s' "$PCREATE" | json_get "['data']['id']")"

PDETAIL="$(curl -sS "${AUTH[@]}" "$SYS/oj/problem/detail?id=$PID")"
assert_ok "problem_detail" "$PDETAIL"
assert_shape "problem_detail" "$PDETAIL" \
  id=digit_str problem_key=str title=str description=str \
  time_limit_ms=digit_str memory_limit_mb=digit_str \
  status=digit_str visibility=digit_str languages=list tags=list samples=list
printf '%s' "$PDETAIL" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['problem_key']=='$PKEY'
assert d['title']=='[E2E] A+B'
assert d['category_id']=='$CAT_ID'
assert 'cpp' in d['languages']
assert d['visibility']=='0' and d['status']=='1'
assert len(d['samples'])>=1
print('OK   problem_detail.values')
"

assert_ok "problem_update" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/update" -d "{
  \"id\":\"$PID\",
  \"title\":\"[E2E] A+B 改\",
  \"difficulty\":\"2\"
}")"
PPAGE="$(curl -sS "${AUTH[@]}" "$SYS/oj/problem/page?current=1&size=10&problem_key=$PKEY")"
assert_page "problem_page" "$PPAGE"
printf '%s' "$PPAGE" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['records']
assert any(i.get('id')=='$PID' for i in items), items
print('OK   problem_page.contains')
"
assert_code "problem_detail_bad" 400 "$(curl -sS "${AUTH[@]}" "$SYS/oj/problem/detail?id=abc")"

echo "== 4. system testcase upload/page/detail/update/sync =="
TC_UP="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/testcase/upload" -d "{
  \"problem_id\":\"$PID\",
  \"case_key\":\"1\",
  \"sort\":\"0\",
  \"score\":\"100\",
  \"input\":\"1 2\\n\",
  \"output\":\"3\\n\"
}")"
assert_ok "testcase_upload" "$TC_UP"
TC_ID="$(printf '%s' "$TC_UP" | json_get "['data']['id']")"

TCPAGE="$(curl -sS "${AUTH[@]}" "$SYS/oj/testcase/page?problem_id=$PID&current=1&size=20")"
assert_page "testcase_page" "$TCPAGE"
printf '%s' "$TCPAGE" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['records']
assert any(i.get('id')=='$TC_ID' for i in items), items
for it in items:
  for k in ('id','problem_id','case_key','sort','score','enabled','input_size','output_size'):
    assert k in it and isinstance(it[k], str), it
print('OK   testcase_page.values')
"

TCDET="$(curl -sS "${AUTH[@]}" "$SYS/oj/testcase/detail?id=$TC_ID")"
assert_ok "testcase_detail" "$TCDET"
assert_shape "testcase_detail" "$TCDET" \
  id=digit_str problem_id=digit_str case_key=str input=str output=str enabled=bool_str01
assert_ok "testcase_update" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/testcase/update" -d "{
  \"id\":\"$TC_ID\",\"sort\":\"1\",\"score\":\"100\",\"enabled\":\"1\",\"input\":\"2 3\\n\",\"output\":\"5\\n\"
}")"
SYNC="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/testcase/sync" -d "{\"problem_id\":\"$PID\"}")"
assert_ok "testcase_sync" "$SYNC"

# ---------- portal catalog + problem ----------
echo "== 5. portal category/tag/problem public =="
assert_ok "portal_category_list" "$(curl -sS "$POR/oj/category/list")"
assert_ok "portal_tag_list" "$(curl -sS "$POR/oj/tag/list")"
PPAGE_P="$(curl -sS "$POR/oj/problem/page?current=1&size=10&problem_key=$PKEY")"
assert_page "portal_problem_page" "$PPAGE_P"
printf '%s' "$PPAGE_P" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['records']
assert any(i.get('id')=='$PID' for i in items), items
print('OK   portal_problem_page.contains')
"
PDET_P="$(curl -sS "$POR/oj/problem/detail?id=$PID")"
assert_ok "portal_problem_detail" "$PDET_P"
assert_shape "portal_problem_detail" "$PDET_P" id=digit_str problem_key=str title=str languages=list samples=list

# ---------- portal user + submit ----------
echo "== 6. portal user + submission create/detail/page =="
BU_NAME="e2e_oj_${TS}"
BU_PASS='Portal@123456'
BU_ENC="$(enc "$BU_PASS")"
BUCREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/biz/user/create" -d "{\"username\":\"$BU_NAME\",\"password\":\"$BU_ENC\",\"nickname\":\"OJ联调\",\"status\":\"1\"}")"
assert_ok "biz_user_create" "$BUCREATE"
BUID="$(printf '%s' "$BUCREATE" | json_get "['data']['id']")"
pg_cli -c " UPDATE biz_user SET must_change_password=0, fail_count=0, locked_until=NULL WHERE id=$BUID"

login_portal "$BU_NAME" "$BU_PASS"

assert_code "portal_submit_unauth" 401 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  -d "{\"problem_id\":\"$PID\",\"language\":\"cpp\",\"source_code\":\"int main(){return 0;}\"}" \
  "$POR/oj/submission/create")"

SRC='#include <bits/stdc++.h>
using namespace std;
int main(){long long a,b; if(!(cin>>a>>b)) return 0; cout<<a+b<<endl; return 0;}'
if [[ "${TEST_WORKER_FAILOVER:-0}" == 1 ]]; then
  SRC='#include <bits/stdc++.h>
using namespace std;
int main(){this_thread::sleep_for(chrono::milliseconds(2200)); long long a,b; cin>>a>>b; cout<<a+b<<endl;}'
fi
SRC_JSON="$(printf '%s' "$SRC" | python3 -c 'import json,sys; print(json.dumps(sys.stdin.read()))')"
SUB_PAYLOAD="{\"problem_id\":\"$PID\",\"language\":\"cpp\",\"source_code\":$SRC_JSON,\"submit_kind\":\"formal\",\"request_id\":\"business-$TS\"}"
SUB_RAW="$(http_post "$POR/oj/submission/create" "$SUB_PAYLOAD" "${PAUTH[@]}")"
assert_write "portal_submit" "$(printf '%s' "$SUB_RAW" | head -n1)" "$(printf '%s' "$SUB_RAW" | tail -n +2)"
SID="$(printf '%s' "$SUB_RAW" | tail -n +2 | json_get "['data']['id']")"
if [[ "${TEST_WORKER_FAILOVER:-0}" == 1 ]]; then
  [[ "$SID" =~ ^[0-9]+$ ]]
  worker_a=acoj-sandbox
  worker_b=acoj-sandbox-worker-2
  started=""
  task=""
  for _ in $(seq 1 80); do
    task="$(pg_cli -c "SELECT sandbox_job_id FROM oj_submission WHERE id=$SID")"
    if [[ "$task" =~ ^[a-f0-9-]{36}$ ]]; then
      for worker in "$worker_a" "$worker_b"; do
        if docker logs --since 45s "$worker" 2>&1 | grep -F "sandbox task started id=$task" >/dev/null; then
          started="$worker"
          break 2
        fi
      done
    fi
    sleep 0.15
  done
  [[ -n "$started" ]] || { echo "FAIL did not observe start of business submission"; exit 1; }
  survivor="$worker_a"
  [[ "$started" == "$worker_a" ]] && survivor="$worker_b"
  fault_ns="$(date +%s%N)"
  trap 'docker unpause "$started" >/dev/null 2>&1 || true' EXIT
  docker pause "$started" >/dev/null
  observed=0
  for _ in $(seq 1 90); do
    now="$(date +%s%N)"
    (( now - fault_ns <= 10000000000 )) || break
    if docker logs --since 45s "$survivor" 2>&1 | grep -F "sandbox task started id=$task" >/dev/null; then
      observed="$(date +%s%N)"
      break
    fi
    sleep 0.12
  done
  (( observed > 0 && observed - fault_ns <= 10000000000 )) || { echo "FAIL no replacement before 10s"; exit 1; }
  echo "OK   business Sandbox takeover in $(( (observed - fault_ns) / 1000000 )) ms"
fi
REPLAY="$(curl -fsS -X POST "${PAUTH[@]}" "$POR/oj/submission/create" -d "$SUB_PAYLOAD")"
[[ "$(printf '%s' "$REPLAY" | json_get "['data']['id']")" == "$SID" ]]

# 从门户 API 等待实际评测完成
SUB_STATUS=""
for _ in $(seq 1 30); do
  SDET="$(curl -sS "${PAUTH[@]}" "$POR/oj/submission/detail?id=$SID")"
  assert_ok "portal_submission_detail_poll" "$SDET"
  SUB_STATUS="$(printf '%s' "$SDET" | python3 -c "import sys,json; d=json.load(sys.stdin)['data']; s=d.get('submission') or d; print(s.get('status') or s.get('verdict') or '')")"
  case "$SUB_STATUS" in
    0|1|queued|pending|judging|running) sleep 0.5 ;;
    *) break ;;
  esac
done
printf '%s' "$SDET" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
sub=d.get('submission') or d
for k in ('id','problem_id','language','status','verdict'):
  assert k in sub and isinstance(sub[k], str), (k, sub)
assert sub['id']=='$SID'
assert sub['problem_id']=='$PID'
assert sub['verdict']=='AC', sub
print('OK   portal_submission_detail.values status=', sub.get('status'), 'verdict=', sub.get('verdict'))
"

if [[ "${TEST_WORKER_FAILOVER:-0}" == 1 ]]; then
  docker unpause "$started" >/dev/null
  trap - EXIT
fi

SPAGE="$(curl -sS "${PAUTH[@]}" "$POR/oj/submission/page?current=1&size=10&mine=1")"
assert_page "portal_submission_page" "$SPAGE"
printf '%s' "$SPAGE" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['records']
assert any(i.get('id')=='$SID' for i in items), items
print('OK   portal_submission_page.contains')
"

FROM="$(date -d '7 days ago' '+%Y-%m-%d' 2>/dev/null || date -v-7d '+%Y-%m-%d')"
TO="$(date '+%Y-%m-%d')"
CAL="$(curl -sS "${PAUTH[@]}" "$POR/oj/submission/calendar?from=$FROM&to=$TO")"
assert_ok "portal_submission_calendar" "$CAL"
assert_shape "portal_submission_calendar" "$CAL" items=list

assert_page "portal_problem_mine" "$(curl -sS "${PAUTH[@]}" "$POR/oj/problem/mine/page?current=1&size=10")"
assert_page "portal_contest_mine" "$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/mine/page?current=1&size=10")"
assert_ok "portal_contest_recent" "$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/user/recent?user_id=$BUID&limit=5")"

WH="$(curl -sS "${PAUTH[@]}" "$POR/oj/workbench/submission/history?problem_id=$PID&current=1&size=10")"
assert_page "portal_workbench_history" "$WH"
WR="$(curl -sS "${PAUTH[@]}" "$POR/oj/workbench/submission/result?id=$SID")"
assert_ok "portal_workbench_result" "$WR"
assert_shape "portal_workbench_result" "$WR" result=dict case_stats=list

echo "== 7. system submission page/detail/rejudge =="
SSPAGE="$(curl -sS "${AUTH[@]}" "$SYS/oj/submission/page?current=1&size=10&problem_id=$PID")"
assert_page "system_submission_page" "$SSPAGE"
SSDET="$(curl -sS "${AUTH[@]}" "$SYS/oj/submission/detail?id=$SID")"
assert_ok "system_submission_detail" "$SSDET"
assert_shape "system_submission_detail" "$SSDET" submission=dict cases=list
REJ_RAW="$(http_post "$SYS/oj/submission/rejudge" "{\"ids\":[\"$SID\"]}" "${AUTH[@]}")"
assert_write "system_submission_rejudge" "$(printf '%s' "$REJ_RAW" | head -n1)" "$(printf '%s' "$REJ_RAW" | tail -n +2)"

# ---------- contest announcement / question / scroll ----------
echo "== 8. contest announcement / question / scroll =="
START="$(date -d '-1 hour' '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -v-1H '+%Y-%m-%d %H:%M:%S')"
END="$(date -d '+3 hours' '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -v+3H '+%Y-%m-%d %H:%M:%S')"
CCREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/create" -d "{
  \"title\":\"[E2E] OJ全量竞赛_${TS}\",
  \"mode\":\"acm\",
  \"description\":\"announce/qa/scroll\",
  \"start_at\":\"$START\",
  \"end_at\":\"$END\",
  \"register_type\":\"0\",
  \"freeze_minutes\":\"30\",
  \"penalty_minutes\":\"20\",
  \"oi_score_policy\":\"last\"
}")"
assert_ok "contest_create" "$CCREATE"
CID="$(printf '%s' "$CCREATE" | json_get "['data']['id']")"
BIND_RAW="$(http_post "$SYS/oj/contest/problem-bind" "{\"contest_id\":\"$CID\",\"problems\":[{\"problem_id\":\"$PID\",\"label\":\"A\",\"score\":\"100\",\"sort\":\"0\"}]}" "${AUTH[@]}")"
assert_write "contest_problem_bind" "$(printf '%s' "$BIND_RAW" | head -n1)" "$(printf '%s' "$BIND_RAW" | tail -n +2)"
PUB_RAW="$(http_post "$SYS/oj/contest/publish" "{\"id\":\"$CID\"}" "${AUTH[@]}")"
assert_write "contest_publish" "$(printf '%s' "$PUB_RAW" | head -n1)" "$(printf '%s' "$PUB_RAW" | tail -n +2)"

ANN_C="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/announcement/create" -d "{
  \"contest_id\":\"$CID\",\"title\":\"开赛通知\",\"content\":\"**欢迎**参加 E2E 竞赛\"
}")"
assert_ok "announcement_create" "$ANN_C"
ANN_ID="$(printf '%s' "$ANN_C" | json_get "['data']['id']")"
assert_ok "announcement_update" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/announcement/update" -d "{
  \"id\":\"$ANN_ID\",\"title\":\"开赛通知改\",\"content\":\"内容更新\"
}")"
ANNPAGE="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/announcement/page?contest_id=$CID&current=1&size=10")"
assert_page "announcement_page" "$ANNPAGE"
PUBA_RAW="$(http_post "$SYS/oj/contest/announcement/publish" "{\"id\":\"$ANN_ID\"}" "${AUTH[@]}")"
assert_write "announcement_publish" "$(printf '%s' "$PUBA_RAW" | head -n1)" "$(printf '%s' "$PUBA_RAW" | tail -n +2)"

# portal 报名后提问
REG_RAW="$(http_post "$POR/oj/contest/register" "{\"contest_id\":\"$CID\"}" "${PAUTH[@]}")"
assert_write "portal_contest_register" "$(printf '%s' "$REG_RAW" | head -n1)" "$(printf '%s' "$REG_RAW" | tail -n +2)"

ALIST="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/announcement/list?contest_id=$CID")"
assert_ok "portal_announcement_list" "$ALIST"
assert_shape "portal_announcement_list" "$ALIST" items=list
printf '%s' "$ALIST" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['items']
assert any(i.get('id')=='$ANN_ID' for i in items), items
print('OK   portal_announcement_list.contains')
"

QCREATE="$(curl -sS -X POST "${PAUTH[@]}" "$POR/oj/contest/question/create" -d "{
  \"contest_id\":\"$CID\",\"title\":\"样例输出？\",\"content\":\"第三行是什么\"
}")"
assert_ok "portal_question_create" "$QCREATE"
QID="$(printf '%s' "$QCREATE" | json_get "['data']['id']")"

QPAGE_P="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/question/page?contest_id=$CID&current=1&size=10")"
assert_page "portal_question_page" "$QPAGE_P"
QPAGE_MINE="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/question/page?contest_id=$CID&current=1&size=10&mine_only=1")"
assert_page "portal_question_page_mine" "$QPAGE_MINE"
printf '%s' "$QPAGE_MINE" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['records']
assert any(i.get('id')=='$QID' for i in items), items
print('OK   portal_question_page_mine.contains')
"

QPAGE_S="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/question/page?contest_id=$CID&current=1&size=10")"
assert_page "system_question_page" "$QPAGE_S"
assert_ok "system_question_reply" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/question/reply" -d "{
  \"id\":\"$QID\",\"reply_content\":\"样例第三行是 5\",\"is_public\":\"1\"
}")"

# 竞赛题详情；进行中滚榜应 400，结束后才可滚榜
CPDET="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/problem/detail?contest_id=$CID&problem_id=$PID")"
assert_ok "portal_contest_problem_detail" "$CPDET"
assert_code "system_rank_scroll_running" 400 "$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/rank/scroll?contest_id=$CID")"
assert_code "portal_rank_scroll_running" 400 "$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/rank/scroll?contest_id=$CID")"
END_RAW="$(http_post "$SYS/oj/contest/end" "{\"id\":\"$CID\"}" "${AUTH[@]}")"
assert_write "contest_end" "$(printf '%s' "$END_RAW" | head -n1)" "$(printf '%s' "$END_RAW" | tail -n +2)"
SCROLL_S="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/rank/scroll?contest_id=$CID")"
assert_ok "system_rank_scroll" "$SCROLL_S"
assert_shape "system_rank_scroll" "$SCROLL_S" problem_labels=list freeze_at=str mode=mode frozen_items=list final_items=list events=list
SCROLL_P="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/rank/scroll?contest_id=$CID")"
assert_ok "portal_rank_scroll" "$SCROLL_P"
assert_shape "portal_rank_scroll" "$SCROLL_P" problem_labels=list freeze_at=str mode=mode frozen_items=list final_items=list events=list

# ---------- negatives ----------
echo "== 9. negatives =="
assert_code "category_create_empty" 400 "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/category/create" -d '{"name":""}')"
assert_code "tag_create_empty" 400 "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/tag/create" -d '{"name":""}')"
assert_code "problem_create_empty_title" 400 "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/create" -d '{"title":""}')"
assert_code "announcement_page_missing_contest" 400 "$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/announcement/page?current=1&size=10")"
assert_code "portal_scroll_missing_contest" 400 "$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/rank/scroll")"

# ---------- cleanup explicit order ----------
echo "== 10. cleanup =="
assert_ok "announcement_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/announcement/delete" -d "{\"id\":\"$ANN_ID\"}")"
ANN_ID=""
assert_ok "contest_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/delete" -d "{\"ids\":[\"$CID\"]}")"
CID=""
assert_ok "testcase_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/testcase/delete" -d "{\"id\":\"$TC_ID\"}")"
TC_ID=""
cleanup_submissions
assert_ok "problem_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/delete" -d "{\"ids\":[\"$PID\"]}")"
PID=""
assert_ok "tag_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/tag/delete" -d "{\"ids\":[\"$TAG_ID\"]}")"
TAG_ID=""
assert_ok "category_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/category/delete" -d "{\"ids\":[\"$CAT_ID\"]}")"
CAT_ID=""
assert_ok "biz_user_delete" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}")"
BUID=""

echo
echo "ALL OJ FULL E2E PASSED"
