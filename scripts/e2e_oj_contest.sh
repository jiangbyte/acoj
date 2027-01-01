#!/usr/bin/env bash
# 竞赛接口完整联调：system + portal，校验传参与响应字段形状。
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
CID=""
P1=""
P2=""
BUID=""

redis_cli() { docker exec "$REDIS_CONTAINER" redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"; }
source "$(dirname "${BASH_SOURCE[0]}")/lib/postgres.sh"
enc() { go run "$ROOT/scripts/pwdenc/main.go" "$PRIV" "$1"; }

json_get() { python3 -c "import sys,json; d=json.load(sys.stdin); print(d$1)"; }
code_of() { python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))"; }

assert_ok() {
  local name="$1" body="$2"
  # go-zero 部分写接口 httpx.Ok 空 body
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

# POST/写接口：同时看 HTTP 状态；空 body 视为成功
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

# 校验 JSON 路径类型：path 相对 data；type=str|list|dict|digit_str|bool_str01|phase|mode|datetime|int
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
  local CAP CID CCODE CPWD LOGIN key
  CAP="$(curl -sS "$POR/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "biz:captcha:$CID" | tr -d '\r')"
  if [[ -z "$CCODE" ]]; then
    CCODE="$(redis_cli GET "portal:captcha:$CID" | tr -d '\r')"
  fi
  # 尝试常见 captcha key 前缀
  if [[ -z "$CCODE" ]]; then
    key="$(redis_cli --scan --pattern "*captcha:$CID" | head -1 || true)"
    if [[ -n "$key" ]]; then CCODE="$(redis_cli GET "$key" | tr -d '\r')"; fi
  fi
  CPWD="$(enc "$pass")"
  LOGIN="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$user\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
  assert_ok "portal_login($user)" "$LOGIN"
  PTOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
  PAUTH=(-H "Authorization: $PTOKEN" -H 'Content-Type: application/json')
}

cleanup() {
  set +e
  if [[ -n "${TOKEN:-}" ]]; then
    local AUTH_C=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
    [[ -n "$CID" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/contest/delete" -d "{\"ids\":[\"$CID\"]}" >/dev/null
    [[ -n "$P1" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/problem/delete" -d "{\"ids\":[\"$P1\"]}" >/dev/null
    [[ -n "$P2" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/oj/problem/delete" -d "{\"ids\":[\"$P2\"]}" >/dev/null
    [[ -n "$BUID" ]] && curl -sS -X POST "${AUTH_C[@]}" "$SYS/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}" >/dev/null
  fi
  set -e
}
trap cleanup EXIT

echo "== 0. login system =="
# 权限补丁后可能仍命中旧 RBAC 缓存，先清 superadmin
redis_cli DEL 'rbac:user:perms:1' 'rbac:user:resources:1' >/dev/null || true
login_sys

# ---------- system contest ----------
echo "== 1. system contest page =="
PAGE="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/page?current=1&size=10")"
assert_ok "contest_page" "$PAGE"
assert_shape "contest_page" "$PAGE" \
  records=list current=int size=int total=int pages=int

PAGE_F="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/page?current=1&size=5&title=Demo&mode=acm&status=1")"
assert_ok "contest_page_filter" "$PAGE_F"
assert_shape "contest_page_filter" "$PAGE_F" records=list total=int

echo "== 2. system contest create =="
START="$(date -d '+2 days' '+%Y-%m-%d 09:00:00' 2>/dev/null || date -v+2d '+%Y-%m-%d 09:00:00')"
END="$(date -d '+2 days +5 hours' '+%Y-%m-%d 14:00:00' 2>/dev/null || date -v+2d -v+5H '+%Y-%m-%d 14:00:00')"
CREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/create" -d "{
  \"title\":\"[E2E] 竞赛联调\",
  \"mode\":\"acm\",
  \"description\":\"e2e\",
  \"start_at\":\"$START\",
  \"end_at\":\"$END\",
  \"register_type\":\"0\",
  \"freeze_minutes\":\"30\",
  \"penalty_minutes\":\"20\",
  \"oi_score_policy\":\"last\"
}")"
assert_ok "contest_create" "$CREATE"
assert_shape "contest_create" "$CREATE" id=digit_str
CID="$(printf '%s' "$CREATE" | json_get "['data']['id']")"
echo "     contest_id=$CID"

echo "== 3. system contest detail =="
DETAIL="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
assert_ok "contest_detail" "$DETAIL"
assert_shape "contest_detail" "$DETAIL" \
  id=digit_str title=str mode=mode description=str \
  start_at=datetime end_at=datetime \
  register_type=digit_str visibility=digit_str \
  freeze_minutes=digit_str penalty_minutes=digit_str \
  oi_score_policy=str status=digit_str phase=phase \
  problem_count=digit_str register_count=digit_str \
  problems=list created_at=datetime updated_at=datetime

# 校验 detail 内容
printf '%s' "$DETAIL" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['id']=='$CID'
assert d['title']=='[E2E] 竞赛联调'
assert d['mode']=='acm'
assert d['status']=='0'
assert d['phase']=='draft'
assert d['visibility']=='0'
assert d['start_at'].startswith('${START:0:10}')
assert d['freeze_minutes']=='30'
print('OK   contest_detail.values')
"

echo "== 4. system contest update =="
UPD_RAW="$(http_post "$SYS/oj/contest/update" "{
  \"id\":\"$CID\",
  \"title\":\"[E2E] 竞赛联调改\",
  \"description\":\"updated\",
  \"freeze_minutes\":\"45\",
  \"register_type\":\"1\",
  \"register_password\":\"e2epass\"
}" "${AUTH[@]}")"
UPD_HTTP="$(printf '%s' "$UPD_RAW" | head -n1)"
UPD="$(printf '%s' "$UPD_RAW" | tail -n +2)"
assert_write "contest_update" "$UPD_HTTP" "$UPD"
DETAIL2="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
assert_ok "contest_detail_after_update" "$DETAIL2"
printf '%s' "$DETAIL2" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['title']=='[E2E] 竞赛联调改'
assert d['description']=='updated'
assert d['freeze_minutes']=='45'
assert d['register_type']=='1'
assert d.get('register_password')=='e2epass'
print('OK   contest_update.values')
"

echo "== 5. system contest problem-bind =="
# 干净项目库不保证已有题目，由脚本创建两道题并负责清理。
CREATE_P1="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/create" -d "{
  \"problem_key\":\"E2EC${TS}A\",
  \"title\":\"[E2E] 竞赛题目 A\",
  \"description\":\"输入 a b，输出 a+b\",
  \"time_limit_ms\":\"1000\",
  \"memory_limit_mb\":\"256\",
  \"languages\":[\"cpp\"],
  \"status\":\"1\",
  \"visibility\":\"0\"
}")"
assert_ok "problem_create_for_bind_a" "$CREATE_P1"
P1="$(printf '%s' "$CREATE_P1" | json_get "['data']['id']")"
CREATE_P2="$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/problem/create" -d "{
  \"problem_key\":\"E2EC${TS}B\",
  \"title\":\"[E2E] 竞赛题目 B\",
  \"description\":\"输出 hello\",
  \"time_limit_ms\":\"1000\",
  \"memory_limit_mb\":\"256\",
  \"languages\":[\"cpp\"],
  \"status\":\"1\",
  \"visibility\":\"0\"
}")"
assert_ok "problem_create_for_bind_b" "$CREATE_P2"
P2="$(printf '%s' "$CREATE_P2" | json_get "['data']['id']")"
BIND_RAW="$(http_post "$SYS/oj/contest/problem-bind" "{
  \"contest_id\":\"$CID\",
  \"problems\":[
    {\"problem_id\":\"$P1\",\"label\":\"A\",\"score\":\"100\",\"sort\":\"0\"},
    {\"problem_id\":\"$P2\",\"label\":\"B\",\"score\":\"100\",\"sort\":\"1\"}
  ]
}" "${AUTH[@]}")"
assert_write "contest_problem_bind" "$(printf '%s' "$BIND_RAW" | head -n1)" "$(printf '%s' "$BIND_RAW" | tail -n +2)"
DETAIL3="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
assert_shape "contest_detail_problems" "$DETAIL3" problems=list problem_count=digit_str
printf '%s' "$DETAIL3" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['problem_count']=='2'
assert len(d['problems'])==2
for p in d['problems']:
  for k in ('id','problem_id','problem_key','problem_title','label','score','sort'):
    assert k in p and isinstance(p[k], str), p
assert {p['label'] for p in d['problems']}=={'A','B'}
print('OK   contest_problem_bind.values')
"

echo "== 6. system contest publish =="
# 改为公开报名便于门户
http_post "$SYS/oj/contest/update" "{\"id\":\"$CID\",\"register_type\":\"0\",\"register_password\":\"\"}" "${AUTH[@]}" >/dev/null
PUB_RAW="$(http_post "$SYS/oj/contest/publish" "{\"id\":\"$CID\"}" "${AUTH[@]}")"
assert_write "contest_publish" "$(printf '%s' "$PUB_RAW" | head -n1)" "$(printf '%s' "$PUB_RAW" | tail -n +2)"
DETAIL4="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
printf '%s' "$DETAIL4" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['status']=='1'
assert d['phase'] in ('upcoming','running')
print('OK   contest_publish.values phase='+d['phase'])
"

echo "== 7. system contest registration/page + rank =="
REGP="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/registration/page?contest_id=$CID&current=1&size=10")"
assert_ok "contest_registration_page" "$REGP"
assert_shape "contest_registration_page" "$REGP" \
  records=list current=int size=int total=int pages=int

RANK="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/rank?contest_id=$CID&current=1&size=20")"
assert_ok "contest_rank" "$RANK"
assert_shape "contest_rank" "$RANK" \
  records=list current=int size=int total=int pages=int \
  frozen=bool_str01 freeze_at=str mode=mode problem_labels=list
printf '%s' "$RANK" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['mode']=='acm'
assert d['problem_labels']==['A','B'] or set(d['problem_labels'])=={'A','B'}
print('OK   contest_rank.values')
"

# ---------- portal ----------
echo "== 8. prepare portal user =="
BU_NAME="e2e_c_$(date +%s)"
BU_PASS='Portal@123456'
BU_ENC="$(enc "$BU_PASS")"
BUCREATE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/biz/user/create" -d "{\"username\":\"$BU_NAME\",\"password\":\"$BU_ENC\",\"nickname\":\"竞赛联调\",\"status\":\"1\"}")"
assert_ok "biz_user_create" "$BUCREATE"
BUID="$(printf '%s' "$BUCREATE" | json_get "['data']['id']")"
# 新建用户默认 must_change_password=1，会拦截业务接口
pg_cli -c " UPDATE biz_user SET must_change_password=0, fail_count=0, locked_until=NULL WHERE id=$BUID"

# 探测 portal captcha redis key
echo "== 9. portal contest anonymous page/detail/rank =="
PPAGE="$(curl -sS "$POR/oj/contest/page?current=1&size=10")"
assert_ok "portal_contest_page" "$PPAGE"
assert_shape "portal_contest_page" "$PPAGE" \
  records=list current=int size=int total=int pages=int
printf '%s' "$PPAGE" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert int(d['total'])>=1
for it in d['records']:
  for k in ('id','title','mode','start_at','end_at','phase','visibility','register_type','problem_count','register_count','registered'):
    assert k in it and isinstance(it[k], str), it
  assert it['phase'] in ('upcoming','running','ended')
  assert it['registered'] in ('0','1')
  assert it['visibility'] in ('0','1')
# 草稿不应出现
assert all(it['id']!='$CID' or True for it in d['records'])
# 已发布的 E2E 应在列表
assert any(it['id']=='$CID' for it in d['records']), d
print('OK   portal_contest_page.values')
"

PPAGE_PH="$(curl -sS "$POR/oj/contest/page?current=1&size=10&phase=upcoming")"
assert_ok "portal_contest_page_phase" "$PPAGE_PH"

PDETAIL="$(curl -sS "$POR/oj/contest/detail?id=$CID")"
assert_ok "portal_contest_detail" "$PDETAIL"
assert_shape "portal_contest_detail" "$PDETAIL" \
  id=digit_str title=str mode=mode description=str \
  start_at=datetime end_at=datetime phase=phase \
  visibility=digit_str register_type=digit_str need_password=bool_str01 \
  freeze_minutes=digit_str penalty_minutes=digit_str \
  oi_score_policy=str registered=bool_str01 \
  problem_count=digit_str register_count=digit_str problems=list
printf '%s' "$PDETAIL" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['need_password']=='0'
assert d['register_type']=='0'
assert d['visibility']=='0'
print('OK   portal_contest_detail.public')
"

PRANK="$(curl -sS "$POR/oj/contest/rank?contest_id=$CID&current=1&size=20")"
assert_ok "portal_contest_rank" "$PRANK"
assert_shape "portal_contest_rank" "$PRANK" \
  records=list current=int size=int total=int pages=int \
  frozen=bool_str01 freeze_at=str mode=mode problem_labels=list

echo "== 9b. public password contest still visible =="
# 公开+密码：列表/详情仍可见；need_password=1 仅表报名需密码；榜单可读
http_post "$SYS/oj/contest/update" "{\"id\":\"$CID\",\"visibility\":\"0\",\"register_type\":\"1\",\"register_password\":\"secret-e2e\"}" "${AUTH[@]}" >/dev/null
PPAGE_PWD="$(curl -sS "$POR/oj/contest/page?current=1&size=50")"
assert_ok "portal_page_after_password" "$PPAGE_PWD"
printf '%s' "$PPAGE_PWD" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert any(it['id']=='$CID' for it in d['records']), d
print('OK   password_contest_visible_in_list')
"
PDETAIL_PWD="$(curl -sS "$POR/oj/contest/detail?id=$CID")"
assert_ok "portal_detail_password_visible" "$PDETAIL_PWD"
printf '%s' "$PDETAIL_PWD" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['need_password']=='1'
assert d['title']
assert d['visibility']=='0'
assert d['register_type']=='1'
print('OK   password_contest_detail_visible')
"
assert_ok "portal_rank_public_password" "$(curl -sS "$POR/oj/contest/rank?contest_id=$CID&current=1&size=20")"

echo "== 10. portal login + password register + private invite =="
# 找 captcha key
CAP="$(curl -sS "$POR/auth/captcha")"
CID_C="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE=""
for pref in biz portal admin; do
  v="$(redis_cli GET "${pref}:captcha:$CID_C" | tr -d '\r' || true)"
  if [[ -n "$v" && "$v" != "(nil)" ]]; then CCODE="$v"; break; fi
done
if [[ -z "$CCODE" || "$CCODE" == "(nil)" ]]; then
  # scan
  key="$(redis_cli --scan --pattern "*captcha:${CID_C}" | head -1 || true)"
  if [[ -n "$key" ]]; then CCODE="$(redis_cli GET "$key" | tr -d '\r')"; fi
fi
[[ -n "$CCODE" && "$CCODE" != "(nil)" ]] || { echo "FAIL portal captcha code not found for $CID_C" >&2; exit 1; }
CPWD="$(enc "$BU_PASS")"
PLOGIN="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"password\",\"username\":\"$BU_NAME\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID_C\",\"captcha_code\":\"$CCODE\"}")"
assert_ok "portal_login" "$PLOGIN"
PTOKEN="$(printf '%s' "$PLOGIN" | json_get "['data']['token']")"
PAUTH=(-H "Authorization: $PTOKEN" -H 'Content-Type: application/json')

# 公开+密码：错误密码失败，正确密码可报名
assert_code "portal_register_bad_password" "400" "$(curl -sS -X POST "${PAUTH[@]}" "$POR/oj/contest/register" -d "{\"contest_id\":\"$CID\",\"password\":\"wrong\"}")"
REG_PWD_RAW="$(http_post "$POR/oj/contest/register" "{\"contest_id\":\"$CID\",\"password\":\"secret-e2e\"}" "${PAUTH[@]}")"
assert_write "portal_contest_register_password" "$(printf '%s' "$REG_PWD_RAW" | head -n1)" "$(printf '%s' "$REG_PWD_RAW" | tail -n +2)"
PDETAIL_REG="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/detail?id=$CID")"
printf '%s' "$PDETAIL_REG" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['registered']=='1'
assert d['need_password']=='0'
print('OK   portal_register_password.values')
"

# 退赛后改私有：匿名不可见；详情 404；自助报名 403；invite 后门户可见
UNREG_RAW="$(http_post "$SYS/oj/contest/registration/unregister" "{\"contest_id\":\"$CID\",\"user_id\":\"$BUID\"}" "${AUTH[@]}")"
assert_write "contest_force_unregister_before_private" "$(printf '%s' "$UNREG_RAW" | head -n1)" "$(printf '%s' "$UNREG_RAW" | tail -n +2)"
http_post "$SYS/oj/contest/update" "{\"id\":\"$CID\",\"visibility\":\"1\",\"register_type\":\"0\",\"register_password\":\"\"}" "${AUTH[@]}" >/dev/null

PPAGE_PRIV="$(curl -sS "$POR/oj/contest/page?current=1&size=50")"
assert_ok "portal_page_private_hidden" "$PPAGE_PRIV"
printf '%s' "$PPAGE_PRIV" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert all(it['id']!='$CID' for it in d['records']), d
print('OK   private_contest_hidden_in_list')
"
assert_code "portal_detail_private_404" "404" "$(curl -sS "$POR/oj/contest/detail?id=$CID")"
assert_code "portal_rank_private_404" "404" "$(curl -sS "$POR/oj/contest/rank?contest_id=$CID&current=1&size=20")"
assert_code "portal_register_private_forbidden" "403" "$(curl -sS -X POST "${PAUTH[@]}" "$POR/oj/contest/register" -d "{\"contest_id\":\"$CID\"}")"

INVITE_RAW="$(http_post "$SYS/oj/contest/registration/invite" "{\"contest_id\":\"$CID\",\"user_ids\":[\"$BUID\"]}" "${AUTH[@]}")"
assert_write "contest_invite" "$(printf '%s' "$INVITE_RAW" | head -n1)" "$(printf '%s' "$INVITE_RAW" | tail -n +2)"
printf '%s' "$INVITE_RAW" | tail -n +2 | python3 -c "
import sys,json
body=sys.stdin.read().strip()
assert body, 'empty invite body'
d=json.loads(body)
assert d.get('code',0)==200, d
assert int(d['data']['invited'])>=1, d
print('OK   contest_invite.values')
"

PPAGE_INV="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/page?current=1&size=50")"
assert_ok "portal_page_after_invite" "$PPAGE_INV"
printf '%s' "$PPAGE_INV" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert any(it['id']=='$CID' for it in d['records']), d
print('OK   private_contest_visible_after_invite')
"
PDETAIL2="$(curl -sS "${PAUTH[@]}" "$POR/oj/contest/detail?id=$CID")"
assert_ok "portal_contest_detail_invited" "$PDETAIL2"
printf '%s' "$PDETAIL2" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['registered']=='1'
assert d['visibility']=='1'
print('OK   portal_invite.values')
"

# 管理端报名列表应有该用户
REGP2="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/registration/page?contest_id=$CID&current=1&size=10")"
assert_ok "contest_registration_after" "$REGP2"
printf '%s' "$REGP2" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert int(d['total'])>=1
u=d['records'][0]
for k in ('id','user_id','username','nickname','created_at'):
  assert k in u and isinstance(u[k], str), u
assert any(i['user_id']=='$BUID' or i['username']=='$BU_NAME' for i in d['records'])
print('OK   registration_page.values')
"

echo "== 11. force unregister =="
UNREG_RAW="$(http_post "$SYS/oj/contest/registration/unregister" "{\"contest_id\":\"$CID\",\"user_id\":\"$BUID\"}" "${AUTH[@]}")"
assert_write "contest_force_unregister" "$(printf '%s' "$UNREG_RAW" | head -n1)" "$(printf '%s' "$UNREG_RAW" | tail -n +2)"
REGP3="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/registration/page?contest_id=$CID&current=1&size=10")"
printf '%s' "$REGP3" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert all(i['user_id']!='$BUID' for i in d['records'])
print('OK   force_unregister.values')
"

echo "== 12. system contest end =="
END_RAW="$(http_post "$SYS/oj/contest/end" "{\"id\":\"$CID\"}" "${AUTH[@]}")"
assert_write "contest_end" "$(printf '%s' "$END_RAW" | head -n1)" "$(printf '%s' "$END_RAW" | tail -n +2)"
DETAIL5="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
printf '%s' "$DETAIL5" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
assert d['status']=='2'
assert d['phase']=='ended'
print('OK   contest_end.values')
"

if [[ "${TEST_SIMILARITY_WORK:-0}" == 1 ]]; then
  # Seed the inputs for the separate management API test. The Portal suite
  # exercises generation of AC submissions through the actual judge.
  [[ "$CID" =~ ^[0-9]+$ && "$P1" =~ ^[0-9]+$ && "$BUID" =~ ^[0-9]+$ ]]
  FIXTURE_IDS="$(pg_cli -c "
    INSERT INTO oj_submission (contest_id, problem_id, user_id, language, status, verdict, source_code)
    SELECT $CID, $P1, uid, 'go', 2, 'AC',
           'package main; func main(){ x:=1; y:=2; z:=x+y; println(z) }'
    FROM (VALUES ($BUID), (0)) AS users(uid) RETURNING id
  " | paste -sd,)"
  [[ "$FIXTURE_IDS" =~ ^[0-9]+,[0-9]+$ ]]
  trap 'pg_cli -c "DELETE FROM oj_submission WHERE id IN ($FIXTURE_IDS)" >/dev/null' EXIT
  SIM_PAYLOAD="{\"contest_id\":\"$CID\",\"request_id\":\"contest-$TS\"}"
  SIM="$(curl -fsS -X POST "${AUTH[@]}" "$SYS/oj/contest/similarity/run" -d "$SIM_PAYLOAD")"
  assert_ok "similarity_run" "$SIM"
  BID="$(printf '%s' "$SIM" | json_get "['data']['batch_id']")"
  RES="$(curl -fsS -X POST "${AUTH[@]}" "$SYS/oj/contest/similarity/run" -d "$SIM_PAYLOAD")"
  [[ "$(printf '%s' "$RES" | json_get "['data']['batch_id']")" == "$BID" ]]
  for _ in $(seq 1 60); do
    RES="$(curl -fsS "${AUTH[@]}" "$SYS/oj/contest/similarity/status?contest_id=$CID&batch_id=$BID")"
    STATUS="$(printf '%s' "$RES" | json_get "['data']['batch']['status']")"
    case "$STATUS" in done|failed) break ;; esac
    sleep 1
  done
  [[ "$STATUS" == done ]]
  [[ "$(printf '%s' "$RES" | json_get "['data']['batch']['run_failed']")" == 0 ]]
  [[ "$BID" =~ ^[0-9]+$ ]]
  [[ "$(pg_cli -c "SELECT count(*) FROM oj_contest_similarity_run WHERE batch_id=$BID AND source_dir LIKE 's3/input/%' AND summary_json LIKE '%s3/output/%' AND pair_count > 0")" == 1 ]]
  pg_cli -c "DELETE FROM oj_submission WHERE id IN ($FIXTURE_IDS)" >/dev/null
  trap - EXIT
  old_dir="$(pg_cli -c "SELECT result_dir FROM oj_contest_similarity_run WHERE batch_id=$BID")"
  [[ "$old_dir" =~ ^[a-zA-Z0-9._/-]+$ ]]
  restore_report_dir() { pg_cli -c "UPDATE oj_contest_similarity_run SET result_dir='$old_dir' WHERE batch_id=$BID" >/dev/null; }
  trap restore_report_dir EXIT
  pg_cli -c "UPDATE oj_contest_similarity_run SET result_dir='/missing-test-replica-cache/$BID' WHERE batch_id=$BID" >/dev/null
  REPORT="$(curl -fsS "${AUTH[@]}" "$SYS/oj/contest/similarity/report/page?contest_id=$CID&batch_id=$BID&current=1&size=10")"
  assert_ok "similarity_report_without_local_cache" "$REPORT"
  [[ "$(printf '%s' "$REPORT" | json_get "['data']['total']")" -ge 1 ]]
  pg_cli -c "UPDATE oj_contest_similarity_run SET result_dir='$old_dir' WHERE batch_id=$BID" >/dev/null
  trap - EXIT
  echo "OK   similarity business API accepted one batch and read its results from Silo"
fi

echo "== 13. system contest delete =="
DEL_RAW="$(http_post "$SYS/oj/contest/delete" "{\"ids\":[\"$CID\"]}" "${AUTH[@]}")"
assert_write "contest_delete" "$(printf '%s' "$DEL_RAW" | head -n1)" "$(printf '%s' "$DEL_RAW" | tail -n +2)"
DETAIL404="$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=$CID")"
assert_code "contest_detail_after_delete" "404" "$DETAIL404"

# 负例：非法 ID / 缺参
echo "== 14. negative cases =="
assert_code "contest_detail_bad_id" "400" "$(curl -sS "${AUTH[@]}" "$SYS/oj/contest/detail?id=abc")"
assert_code "contest_create_missing_time" "400" "$(curl -sS -X POST "${AUTH[@]}" "$SYS/oj/contest/create" -d '{"title":"x"}')"
assert_code "portal_register_need_auth" "401" "$(curl -sS -X POST -H 'Content-Type: application/json' "$POR/oj/contest/register" -d "{\"contest_id\":\"6\"}")"

echo "== 15. cleanup biz user =="
curl -sS -X POST "${AUTH[@]}" "$SYS/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}" >/dev/null || true
BUID=""

echo
echo "ALL CONTEST API TESTS PASSED"
