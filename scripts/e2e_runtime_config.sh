#!/usr/bin/env bash
# 运行时配置热更新 E2E：口令/登录/会话/OTP/邮件/文件/风控/审计/配置面。
# 前置：system :8888、portal :8890、PostgreSQL、Redis、Mailpit :8025。
# 用法：bash scripts/e2e_runtime_config.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
POR="${POR_URL:-http://127.0.0.1:8890/api/v1}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
MAILPIT="${MAILPIT_URL:-http://127.0.0.1:8025}"
TS="$(date +%s)"
TMP_USER="e2e_rt_${TS}"
TMP_PASS='Runtime@123456'
TMP_PASS2='Runtime@654321'
TMP_EMAIL="e2e_rt_${TS}@example.com"
SNAP_FILE="/tmp/acoj_runtime_cfg_${TS}.json"

# shellcheck source=lib/admin_http.sh
source "$ROOT/scripts/lib/admin_http.sh"

if ! command -v go >/dev/null 2>&1; then
  enc() {
    docker run --rm -v "$ROOT:/src" -w /src golang:1.27.4-bookworm \
      go run ./scripts/pwdenc/main.go "$PRIV" "$1"
  }
fi

eval "$(declare -f login_sys | sed '1s/^login_sys/login_sys_raw/')"
login_sys() {
  clear_admin_rl
  login_sys_raw "$@"
}

json_items() {
  python3 -c "import json,sys; print(json.dumps({'items': json.loads(sys.argv[1])}))" "$1"
}

clear_portal_rl() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'portal:rl:*' 2>/dev/null || true)
}

clear_otp() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'admin:otp:*' 2>/dev/null || true)
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'portal:otp:*' 2>/dev/null || true)
}

mailpit_clear() {
  curl -sS -X DELETE "$MAILPIT/api/v1/messages" >/dev/null || true
}

mailpit_latest() {
  curl -sS "$MAILPIT/api/v1/messages?limit=1"
}

public_val() {
  local base="$1" key="$2"
  curl -sS "$base/config/public" | python3 -c "
import sys,json
d=json.load(sys.stdin)
for it in (d.get('data') or {}).get('items') or []:
    if it.get('config_key')=='''$key''':
        print(it.get('config_value') or '')
        break
"
}

reauth_ticket() {
  local body ticket
  # 长流程会把登录/二次确认配额打满；限流专项在两次目标请求之间自行控制计数。
  clear_admin_rl
  body="$(curl -sS -X POST "${AUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
  if [[ "$(printf '%s' "$body" | code_of)" != "200" ]]; then
    echo "FAIL reauth body=$body" >&2
    exit 1
  fi
  ticket="$(printf '%s' "$body" | json_get "['data']['reauth_ticket']")"
  printf '%s' "$ticket"
}

sec_update() {
  local items="$1"
  local ticket AUTH_R
  ticket="$(reauth_ticket)"
  AUTH_R=(-H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json')
  curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/security/update" -d "$(json_items "$items")"
}

cfg_update() {
  local items="$1"
  local reauth="${2:-0}"
  if [[ "$reauth" == "1" ]]; then
    local ticket AUTH_R
    ticket="$(reauth_ticket)"
    AUTH_R=(-H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json')
    curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/update" -d "$(json_items "$items")"
  else
    curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" -d "$(json_items "$items")"
  fi
}

login_ua() {
  local u="$1" p="$2" ua="$3"
  local CAP CID CCODE CPWD
  clear_admin_rl
  CAP="$(curl -sS "$BASE/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
  CPWD="$(enc "$p")"
  curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' -H "User-Agent: $ua" \
    -d "{\"login_type\":\"password\",\"username\":\"$u\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}"
}

snapshot_config() {
  pg_cli -c "SELECT json_agg(json_build_object('k', config_key, 'v', config_value) ORDER BY config_key) FROM sys_config WHERE group_name IN ('auth','captcha','otp','audit','ratelimit','storage','mail');" \
    | tr -d '\r' > "$SNAP_FILE"
}

restore_config() {
  set +e
  if [[ -s "$SNAP_FILE" ]] && [[ -n "${TOKEN:-}" ]]; then
    python3 - "$SNAP_FILE" <<'PY' > /tmp/acoj_rt_restore_sec.json
import json,sys
rows=json.load(open(sys.argv[1]))
sec=[r for r in rows if r['k'].split('.',1)[0] in ('auth','captcha','otp','audit','ratelimit')]
print(json.dumps({'items':[{'config_key':r['k'],'config_value':r['v']} for r in sec]}))
PY
    python3 - "$SNAP_FILE" <<'PY' > /tmp/acoj_rt_restore_gen.json
import json,sys
rows=json.load(open(sys.argv[1]))
gen=[r for r in rows if r['k'].split('.',1)[0] in ('storage','mail')]
print(json.dumps({'items':[{'config_key':r['k'],'config_value':('' if r['k'] in ('storage.s3.access_key','storage.s3.secret_key','mail.password') else r['v'])} for r in gen]}))
PY
    ticket="$(reauth_ticket)"
    curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
      "$BASE/config/security/update" -d "$(cat /tmp/acoj_rt_restore_sec.json)" >/dev/null
    ticket="$(reauth_ticket)"
    curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
      "$BASE/config/update" -d "$(cat /tmp/acoj_rt_restore_gen.json)" >/dev/null
  fi
  if [[ -n "${TMP_UID:-}" && -n "${TOKEN:-}" ]]; then
    ticket="$(reauth_ticket)"
    curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
      "$BASE/user/delete" -d "{\"ids\":[\"$TMP_UID\"]}" >/dev/null
  fi
  clear_admin_rl
  clear_portal_rl
  clear_otp
  mailpit_clear
  rm -f "$SNAP_FILE" /tmp/acoj_rt_restore_sec.json /tmp/acoj_rt_restore_gen.json
}

trap restore_config EXIT

echo "== 0. bootstrap =="
clear_admin_rl
clear_portal_rl
clear_otp
mailpit_clear
BOOT="$(login_sys "$USER" "$PASS")"
assert_ok boot_login "$BOOT"
TOKEN="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
CPWD="$(enc "$PASS")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
snapshot_config

echo "== 1. config surface =="
expect_code security_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/security/update" \
  -d '{"items":[{"config_key":"captcha.length","config_value":"4"}]}')"
expect_code generic_otp_forbidden 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" \
  -d '{"items":[{"config_key":"otp.email_length","config_value":"6"}]}')"
expect_code captcha_len_invalid 400 "$(sec_update '[{"config_key":"captcha.length","config_value":"3"}]')"
expect_code otp_len_invalid 400 "$(sec_update '[{"config_key":"otp.email_length","config_value":"9"}]')"
expect_code star_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" \
  -d '{"items":[{"config_key":"storage.allowed_extensions","config_value":"*"}]}')"
expect_code mail_mode_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" \
  -d '{"items":[{"config_key":"mail.mode","config_value":"stub"}]}')"
SEC_PAGE="$(curl -sS "${AUTH[@]}" "$BASE/config/security/page?current=1&size=100")"
assert_ok security_page "$SEC_PAGE"
printf '%s' "$SEC_PAGE" | python3 -c "
import sys,json
d=json.load(sys.stdin)
keys={it.get('config_key') for it in (d.get('data') or {}).get('records') or []}
need=['otp.email_ttl_seconds','otp.email_length','otp.send_interval_seconds','auth.session_bind_ip','auth.session_bind_ua','audit.read_enabled','audit.enabled','audit.login.enabled','audit.params.enabled','audit.param.max_length']
missing=[k for k in need if k not in keys]
if missing:
    raise SystemExit('FAIL security_page missing '+','.join(missing))
print('OK   security_page_all_keys')
"
CFG_MAIL="$(curl -sS "${AUTH[@]}" "$BASE/config/page?current=1&size=20&group_name=mail")"
assert_ok mail_page "$CFG_MAIL"
printf '%s' "$CFG_MAIL" | python3 -c "
import sys,json
d=json.load(sys.stdin)
for it in (d.get('data') or {}).get('records') or []:
    if it.get('config_key')=='mail.password':
        v=str(it.get('config_value') or '')
        if v and not v.startswith('****'):
            raise SystemExit('FAIL mail password not masked')
print('OK   mail_password_masked')
"
TOKENS="$(curl -sS "${AUTH[@]}" "$BASE/session/tokens?realm=admin&user_id=$(printf '%s' "$BOOT" | json_get "['data']['user']['id']")")"
assert_ok session_tokens "$TOKENS"
printf '%s' "$TOKENS" | python3 -c "
import sys,json
d=json.load(sys.stdin)
for it in (d.get('data') or {}).get('items') or []:
    if it.get('token'):
        raise SystemExit('FAIL raw token leaked')
print('OK   session_tokens_no_raw')
"

echo "== 1b. public config snapshot and no-store =="
for base in "$BASE" "$POR"; do
  HDR="$(curl -sS -D - -o /dev/null "$base/config/public")"
  printf '%s' "$HDR" | grep -qi 'cache-control:.*no-store' || { echo "FAIL public cache-control base=$base hdr=$HDR" >&2; exit 1; }
  PUB="$(curl -sS "$base/config/public")"
  python3 -c "
import json,sys
d=json.loads(sys.argv[1])
items=(d.get('data') or {}).get('items') or []
keys={i.get('config_key') for i in items}
need={'auth.password_min_len','captcha.length','captcha.ttl_seconds','otp.send_interval_seconds','otp.email_length','auth.idle_timeout_seconds','storage.allowed_extensions','storage.max_object_bytes'}
missing=need-keys
assert not missing, missing
leak={'mail.password','mail.username','storage.s3.secret_key','storage.s3.access_key','storage.local.root'} & keys
assert not leak, leak
print('OK   public_snapshot', sys.argv[2], len(keys))
" "$PUB" "$base"
done

echo "== 2. captcha length dual-end =="
assert_ok set_captcha_len6 "$(sec_update '[{"config_key":"captcha.length","config_value":"6"}]')"
SYS_LEN="$(public_val "$BASE" captcha.length)"
POR_LEN="$(public_val "$POR" captcha.length)"
[[ "$SYS_LEN" == "6" && "$POR_LEN" == "6" ]] || { echo "FAIL public captcha length sys=$SYS_LEN por=$POR_LEN" >&2; exit 1; }
echo "OK   public_captcha_length_6"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
[[ "${#CCODE}" -eq 6 ]] || { echo "FAIL captcha code length=${#CCODE} code=$CCODE" >&2; exit 1; }
echo "OK   captcha_code_len_6"
PCAP="$(curl -sS "$POR/auth/captcha")"
PCID="$(printf '%s' "$PCAP" | json_get "['data']['captcha_id']")"
PCCODE="$(redis_cli GET "portal:captcha:$PCID" | tr -d '\r')"
[[ "${#PCCODE}" -eq 6 ]] || { echo "FAIL portal captcha length=${#PCCODE}" >&2; exit 1; }
echo "OK   portal_captcha_code_len_6"
assert_ok restore_captcha_len "$(sec_update '[{"config_key":"captcha.length","config_value":"4"}]')"

echo "== 3. password policy =="
assert_ok set_min_len_12 "$(sec_update '[{"config_key":"auth.password_min_len","config_value":"12"}]')"
assert_ok public_min_len "$(curl -sS "$BASE/config/public")"
PUB_MIN="$(public_val "$BASE" auth.password_min_len)"
[[ "$PUB_MIN" == "12" ]] || { echo "FAIL public min len=$PUB_MIN" >&2; exit 1; }
echo "OK   public_password_min_len_12"
SHORT_PWD="$(enc 'Short@1')"
expect_code create_short_pwd 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"1\",\"username\":\"${TMP_USER}_short\",\"password\":\"$SHORT_PWD\",\"nickname\":\"短密\",\"status\":\"1\"}")"
assert_ok restore_min_len "$(sec_update '[{"config_key":"auth.password_min_len","config_value":"8"}]')"

assert_ok set_complexity_off "$(sec_update '[{"config_key":"auth.password_complexity_enabled","config_value":"false"}]')"
WEAKISH="$(enc 'abcdefgh')"
CREATE_OFF="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"1\",\"username\":\"${TMP_USER}_cx\",\"password\":\"$WEAKISH\",\"nickname\":\"复杂度关\",\"status\":\"1\"}")"
assert_ok create_complexity_off "$CREATE_OFF"
CX_UID="$(printf '%s' "$CREATE_OFF" | json_get "['data']['id']")"
assert_ok restore_complexity "$(sec_update '[{"config_key":"auth.password_complexity_enabled","config_value":"true"}]')"
expect_code create_complexity_on 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"1\",\"username\":\"${TMP_USER}_cx2\",\"password\":\"$WEAKISH\",\"nickname\":\"复杂度开\",\"status\":\"1\"}")"
ticket="$(reauth_ticket)"
curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
  "$BASE/user/delete" -d "{\"ids\":[\"$CX_UID\"]}" >/dev/null || true

CREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"1\",\"username\":\"$TMP_USER\",\"password\":\"$(enc "$TMP_PASS")\",\"nickname\":\"运行时\",\"status\":\"1\"}")"
assert_ok create_tmp_user "$CREATE"
TMP_UID="$(printf '%s' "$CREATE" | json_get "['data']['id']")"
pg_cli -c "UPDATE sys_user SET must_change_password=0, email='$TMP_EMAIL' WHERE id=$TMP_UID;" >/dev/null

TMP_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok tmp_login "$TMP_LOGIN"
TMP_TOK="$(printf '%s' "$TMP_LOGIN" | json_get "['data']['token']")"
TMP_AUTH=(-H "Authorization: $TMP_TOK" -H 'Content-Type: application/json')
assert_ok change_pwd "$(curl -sS -X POST "${TMP_AUTH[@]}" "$BASE/auth/password/change" \
  -d "{\"old_password\":\"$(enc "$TMP_PASS")\",\"new_password\":\"$(enc "$TMP_PASS2")\"}")"
TMP_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS2")"
assert_ok tmp_relogin "$TMP_LOGIN"
TMP_TOK="$(printf '%s' "$TMP_LOGIN" | json_get "['data']['token']")"
TMP_AUTH=(-H "Authorization: $TMP_TOK" -H 'Content-Type: application/json')
expect_code reuse_history 400 "$(curl -sS -X POST "${TMP_AUTH[@]}" "$BASE/auth/password/change" \
  -d "{\"old_password\":\"$(enc "$TMP_PASS2")\",\"new_password\":\"$(enc "$TMP_PASS")\"}")"
assert_ok history_off "$(sec_update '[{"config_key":"auth.password_history_count","config_value":"0"}]')"
assert_ok reuse_when_history_0 "$(curl -sS -X POST "${TMP_AUTH[@]}" "$BASE/auth/password/change" \
  -d "{\"old_password\":\"$(enc "$TMP_PASS2")\",\"new_password\":\"$(enc "$TMP_PASS")\"}")"
assert_ok restore_history "$(sec_update '[{"config_key":"auth.password_history_count","config_value":"5"}]')"

pg_cli -c "UPDATE sys_user SET must_change_password=1 WHERE id=$TMP_UID;" >/dev/null
MUST_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok must_change_login "$MUST_LOGIN"
MUST_TOK="$(printf '%s' "$MUST_LOGIN" | json_get "['data']['token']")"
expect_code must_change_block 403 "$(curl -sS -H "Authorization: $MUST_TOK" "$BASE/profile/me")"
pg_cli -c "UPDATE sys_user SET must_change_password=0, password_changed_at=CURRENT_TIMESTAMP - INTERVAL '100 days' WHERE id=$TMP_UID;" >/dev/null
EXP_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok expire_login "$EXP_LOGIN"
EXP_TOK="$(printf '%s' "$EXP_LOGIN" | json_get "['data']['token']")"
expect_code expire_block 403 "$(curl -sS -H "Authorization: $EXP_TOK" "$BASE/profile/me")"
pg_cli -c "UPDATE sys_user SET password_changed_at=CURRENT_TIMESTAMP(3), must_change_password=0 WHERE id=$TMP_UID;" >/dev/null
echo "OK   password_expire_and_must_change"

echo "== 4. login lock / session bind / ttl / concurrency =="
assert_ok set_fail_1 "$(sec_update '[{"config_key":"auth.max_fail_attempts","config_value":"1"}]')"
BAD="$(enc 'WrongPass@999')"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$TMP_USER\",\"password\":\"$BAD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}" >/dev/null
LOCK_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
LOCK_CODE="$(printf '%s' "$LOCK_LOGIN" | code_of)"
if [[ "$LOCK_CODE" == "200" ]]; then
  echo "FAIL lock_after_one_fail still logged in: $LOCK_LOGIN" >&2
  exit 1
fi
echo "OK   lock_after_one_fail ($LOCK_CODE)"
expect_code biz_unlock_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/unlock" -d '{"id":"1"}')"
ticket="$(reauth_ticket)"
assert_ok unlock_tmp "$(curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
  "$BASE/user/unlock" -d "{\"id\":\"$TMP_UID\"}")"
assert_ok restore_fail "$(sec_update '[{"config_key":"auth.max_fail_attempts","config_value":"5"}]')"

assert_ok bind_ua_on "$(sec_update '[{"config_key":"auth.session_bind_ua","config_value":"true"}]')"
UA_LOGIN="$(login_ua "$TMP_USER" "$TMP_PASS" "ACOJ-E2E-UA-A")"
assert_ok ua_login "$UA_LOGIN"
UA_TOK="$(printf '%s' "$UA_LOGIN" | json_get "['data']['token']")"
expect_code ua_mismatch 401 "$(curl -sS -H "Authorization: $UA_TOK" -H 'User-Agent: ACOJ-E2E-UA-B' "$BASE/profile/me")"
assert_ok bind_ua_off "$(sec_update '[{"config_key":"auth.session_bind_ua","config_value":"false"}]')"
assert_ok bind_ip_off "$(sec_update '[{"config_key":"auth.session_bind_ip","config_value":"false"}]')"
IP_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok ip_login "$IP_LOGIN"
IP_TOK="$(printf '%s' "$IP_LOGIN" | json_get "['data']['token']")"
expect_code xff_ignored 200 "$(curl -sS -H "Authorization: $IP_TOK" -H 'X-Forwarded-For: 203.0.113.9' "$BASE/profile/me")"
assert_ok bind_ip_on "$(sec_update '[{"config_key":"auth.session_bind_ip","config_value":"true"}]')"

assert_ok set_ttl_120 "$(sec_update '[{"config_key":"auth.token_ttl_seconds","config_value":"120"},{"config_key":"auth.idle_timeout_seconds","config_value":"60"}]')"
TTL_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok ttl_login "$TTL_LOGIN"
TTL_TOK="$(printf '%s' "$TTL_LOGIN" | json_get "['data']['token']")"
TTL="$(redis_cli TTL "admin:auth:token:$TTL_TOK" | tr -d '\r')"
if [[ "$TTL" -lt 1 || "$TTL" -gt 120 ]]; then
  echo "FAIL token ttl=$TTL want 1..120" >&2
  exit 1
fi
echo "OK   token_ttl_hot ($TTL)"
assert_ok restore_ttl "$(sec_update '[{"config_key":"auth.token_ttl_seconds","config_value":"86400"},{"config_key":"auth.idle_timeout_seconds","config_value":"1800"}]')"

assert_ok set_concurrent_1 "$(sec_update '[{"config_key":"auth.max_concurrent_sessions","config_value":"1"}]')"
C1="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok concurrent_first "$C1"
C1T="$(printf '%s' "$C1" | json_get "['data']['token']")"
C2="$(login_sys "$TMP_USER" "$TMP_PASS")"
assert_ok concurrent_second "$C2"
expect_code concurrent_old_kicked 401 "$(curl -sS -H "Authorization: $C1T" "$BASE/profile/me")"
assert_ok restore_concurrent "$(sec_update '[{"config_key":"auth.max_concurrent_sessions","config_value":"5"}]')"

echo "== 5. mail stub/smtp + OTP =="
mailpit_clear
clear_otp
redis_cli DEL "admin:otp:login:email:interval:$TMP_EMAIL" >/dev/null || true
pg_cli -c "UPDATE sys_user SET email='$TMP_EMAIL' WHERE id=$TMP_UID;" >/dev/null
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
assert_ok stub_send "$(curl -sS -X POST "$BASE/auth/email/send/code" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$TMP_EMAIL\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
sleep 1
STUB_MSGS="$(mailpit_latest)"
printf '%s' "$STUB_MSGS" | python3 -c "
import sys,json
d=json.load(sys.stdin)
total=d.get('total') or d.get('messages_count') or len(d.get('messages') or [])
if int(total or 0) != 0:
    raise SystemExit('FAIL stub delivered to mailpit: '+str(d)[:300])
print('OK   stub_not_in_mailpit')
"

assert_ok mail_smtp "$(cfg_update "[{\"config_key\":\"mail.mode\",\"config_value\":\"smtp\"},{\"config_key\":\"mail.host\",\"config_value\":\"mailpit\"},{\"config_key\":\"mail.port\",\"config_value\":\"1025\"},{\"config_key\":\"mail.ssl\",\"config_value\":\"false\"},{\"config_key\":\"mail.from\",\"config_value\":\"noreply@acoj.local\"}]" 1)"
assert_ok otp_len_8 "$(sec_update '[{"config_key":"otp.email_length","config_value":"8"},{"config_key":"otp.send_interval_seconds","config_value":"10"}]')"
[[ "$(public_val "$BASE" otp.email_length)" == "8" ]] || { echo "FAIL public otp length" >&2; exit 1; }
[[ "$(public_val "$POR" otp.send_interval_seconds)" == "10" ]] || { echo "FAIL public otp interval" >&2; exit 1; }
echo "OK   public_otp_length_8"
clear_otp
mailpit_clear
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
assert_ok smtp_send "$(curl -sS -X POST "$BASE/auth/email/send/code" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$TMP_EMAIL\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
OTP=""
for i in 1 2 3 4 5 6 7 8 9 10; do
  MSG_ID="$(mailpit_latest | python3 -c "import sys,json; d=json.load(sys.stdin); ms=d.get('messages') or []; print(ms[0]['ID'] if ms else '')")"
  if [[ -n "$MSG_ID" ]]; then
    OTP="$(curl -sS "$MAILPIT/api/v1/message/$MSG_ID" | python3 -c "
import sys,json,re
d=json.load(sys.stdin)
text=(d.get('Text') or '') + ' ' + (d.get('HTML') or '')
m=re.search(r'(\\d{8})', text)
print(m.group(1) if m else '')
")"
    [[ -n "$OTP" ]] && break
  fi
  sleep 0.4
done
[[ "${#OTP}" -eq 8 ]] || { echo "FAIL mailpit otp='$OTP'" >&2; exit 1; }
echo "OK   mailpit_otp_len_8"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
expect_code otp_interval 429 "$(curl -sS -X POST "$BASE/auth/email/send/code" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$TMP_EMAIL\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
expect_code otp_wrong_keep 401 "$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"email_otp\",\"email\":\"$TMP_EMAIL\",\"otp_code\":\"00000000\",\"channel\":\"email\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
assert_ok otp_login "$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"email_otp\",\"email\":\"$TMP_EMAIL\",\"otp_code\":\"$OTP\",\"channel\":\"email\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
expect_code otp_reuse 401 "$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"email_otp\",\"email\":\"$TMP_EMAIL\",\"otp_code\":\"$OTP\",\"channel\":\"email\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
assert_ok restore_otp "$(sec_update '[{"config_key":"otp.email_length","config_value":"6"},{"config_key":"otp.send_interval_seconds","config_value":"60"}]')"
assert_ok mail_stub "$(cfg_update '[{"config_key":"mail.mode","config_value":"stub"},{"config_key":"mail.host","config_value":""},{"config_key":"mail.port","config_value":"465"},{"config_key":"mail.ssl","config_value":"true"},{"config_key":"mail.from","config_value":""}]' 1)"

echo "== 6. rate limit =="
clear_admin_rl
clear_portal_rl
assert_ok set_rl_b1 "$(sec_update '[{"config_key":"ratelimit.b.login_quota","config_value":"1"},{"config_key":"ratelimit.c.login_quota","config_value":"1"}]')"
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"nobody\",\"password\":\"$(enc "$PASS")\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}" >/dev/null
expect_code b_login_429 429 "$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"nobody\",\"password\":\"$(enc "$PASS")\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
TMP_LOGIN="$(login_sys "$TMP_USER" "$TMP_PASS")"
# login itself may 429 because quota already consumed; ignore and use previous admin token for bind
BIND_TOK="$TOKEN"
clear_admin_rl
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
curl -sS -X POST -H "Authorization: $BIND_TOK" -H 'Content-Type: application/json' \
  "$BASE/auth/email/bind/send/code" \
  -d "{\"email\":\"bind_${TS}@example.com\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}" >/dev/null
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
expect_code bind_send_429 429 "$(curl -sS -X POST -H "Authorization: $BIND_TOK" -H 'Content-Type: application/json' \
  "$BASE/auth/email/bind/send/code" \
  -d "{\"email\":\"bind_${TS}@example.com\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
assert_ok restore_rl "$(sec_update '[{"config_key":"ratelimit.b.login_quota","config_value":"20"},{"config_key":"ratelimit.c.login_quota","config_value":"20"}]')"
clear_admin_rl
clear_portal_rl

echo "== 7. file policy =="
PREV_EXT="$(pg_cli -c "SELECT config_value FROM sys_config WHERE config_key='storage.allowed_extensions';" | tr -d '\r')"
NO_TXT="$(python3 -c "print(','.join([x for x in '''$PREV_EXT'''.split(',') if x and x!='txt']))")"
assert_ok deny_txt "$(cfg_update "[{\"config_key\":\"storage.allowed_extensions\",\"config_value\":\"$NO_TXT\"}]" 1)"
expect_code txt_denied 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" \
  -d '{"original_name":"deny.txt","content_type":"text/plain"}')"
assert_ok restore_ext "$(cfg_update "[{\"config_key\":\"storage.allowed_extensions\",\"config_value\":\"$PREV_EXT\"}]" 1)"
assert_ok txt_allowed "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" \
  -d '{"original_name":"allow.txt","content_type":"text/plain"}')"
expect_code avatar_pdf 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" \
  -d '{"original_name":"a.pdf","content_type":"application/pdf","biz_type":"avatar"}')"
expect_code max_obj_below_chunk 400 "$(cfg_update '[{"config_key":"storage.max_object_bytes","config_value":"1024"}]' 0)"
PREV_CHUNK="$(pg_cli -c "SELECT config_value FROM sys_config WHERE config_key='storage.chunk_size_bytes';" | tr -d '\r')"
PREV_MAX="$(pg_cli -c "SELECT config_value FROM sys_config WHERE config_key='storage.max_object_bytes';" | tr -d '\r')"
assert_ok set_size_limits "$(cfg_update '[{"config_key":"storage.chunk_size_bytes","config_value":"1024"},{"config_key":"storage.max_object_bytes","config_value":"1536"}]' 0)"
INIT="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"big.txt","content_type":"text/plain"}')"
assert_ok max_obj_init "$INIT"
OKEY="$(printf '%s' "$INIT" | json_get "['data']['object_key']")"
UPID="$(printf '%s' "$INIT" | json_get "['data']['upload_id']")"
put_sized_part() {
  local part_no="$1" out_etag="$2"
  dd if=/dev/zero of=/tmp/acoj_rt_part.bin bs=1024 count=1 2>/dev/null
  local hash part put_url etag
  hash="$(sha256sum /tmp/acoj_rt_part.bin | awk '{print $1}')"
  part="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part/url" \
    -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"part_number\":\"$part_no\",\"size\":\"1024\",\"chunk_sha256\":\"$hash\"}")"
  assert_ok "max_obj_part_url_$part_no" "$part"
  put_url="$(abs_api_url "$(printf '%s' "$part" | json_get "['data']['upload_url']")")"
  curl -sS -D /tmp/acoj_rt_put.hdr -o /tmp/acoj_rt_put.json -X PUT "$put_url" \
    -H 'Content-Type: application/octet-stream' -H "X-Chunk-SHA256: $hash" -H 'Content-Length: 1024' \
    --data-binary @/tmp/acoj_rt_part.bin >/dev/null
  assert_ok "max_obj_put_$part_no" "$(cat /tmp/acoj_rt_put.json)"
  etag="$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' /tmp/acoj_rt_put.hdr)"
  [[ -n "$etag" ]] || etag="$hash"
  printf -v "$out_etag" '%s' "$etag"
  PART_HASH="$hash"
}
put_sized_part 1 ETAG1
HASH1="$PART_HASH"
put_sized_part 2 ETAG2
HASH2="$PART_HASH"
expect_code max_object_reject 413 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"parts\":[{\"part_number\":\"1\",\"size\":\"1024\",\"sha256\":\"$HASH1\",\"etag\":\"$ETAG1\"},{\"part_number\":\"2\",\"size\":\"1024\",\"sha256\":\"$HASH2\",\"etag\":\"$ETAG2\"}]}")"
curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/abort" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\"}" >/dev/null || true
assert_ok restore_size_limits "$(cfg_update "[{\"config_key\":\"storage.chunk_size_bytes\",\"config_value\":\"$PREV_CHUNK\"},{\"config_key\":\"storage.max_object_bytes\",\"config_value\":\"$PREV_MAX\"}]" 0)"
rm -f /tmp/acoj_rt_part.bin /tmp/acoj_rt_put.json /tmp/acoj_rt_put.hdr
assert_ok set_expire_60 "$(cfg_update '[{"config_key":"storage.upload_expire_seconds","config_value":"60"}]' 0)"
INIT="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"exp.txt","content_type":"text/plain"}')"
assert_ok expire_init "$INIT"
UPID="$(printf '%s' "$INIT" | json_get "['data']['upload_id']")"
OKEY="$(printf '%s' "$INIT" | json_get "['data']['object_key']")"
pg_cli -c "UPDATE sys_file_upload SET expire_at=CURRENT_TIMESTAMP - INTERVAL '1 second' WHERE upload_id='$UPID';" >/dev/null
expect_code upload_expired 410 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part/url" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"part_number\":\"1\",\"size\":\"4\"}")"
assert_ok restore_expire "$(cfg_update '[{"config_key":"storage.upload_expire_seconds","config_value":"86400"}]' 0)"
expect_code unauth_download 403 "$(curl -sS "$BASE/file/download?key=x")"
expect_code file_public_private 403 "$(curl -sS "$BASE/file/public?key=sys/nope")"
PINIT="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"chunk.txt","content_type":"text/plain"}')"
assert_ok chunk_init "$PINIT"
echo "OK   file_chunk=$(printf '%s' "$PINIT" | json_get "['data']['chunk_size']")"
assert_ok portal_public "$(curl -sS "$POR/config/public")"
POR_CAP="$(public_val "$POR" captcha.length)"
[[ "$POR_CAP" == "4" ]] || { echo "FAIL portal public captcha length=$POR_CAP" >&2; exit 1; }
echo "OK   portal_public_captcha_restored"

echo "== 8. audit switches =="
ME="$(printf '%s' "$BOOT" | json_get "['data']['user']['id']")"
assert_ok audit_read_off "$(sec_update '[{"config_key":"audit.read_enabled","config_value":"false"}]')"
BEFORE="$(pg_cli -c "SELECT count(*) FROM sys_oper_log WHERE path LIKE '%/session/tokens';" | tr -d '\r')"
curl -sS "${AUTH[@]}" "$BASE/session/tokens?realm=admin&user_id=$ME" >/dev/null
sleep 1
AFTER="$(pg_cli -c "SELECT count(*) FROM sys_oper_log WHERE path LIKE '%/session/tokens';" | tr -d '\r')"
[[ "$AFTER" == "$BEFORE" ]] || { echo "FAIL sensitive read still audited before=$BEFORE after=$AFTER" >&2; exit 1; }
echo "OK   audit_read_disabled"
assert_ok audit_read_on "$(sec_update '[{"config_key":"audit.read_enabled","config_value":"true"}]')"

assert_ok audit_login_off "$(sec_update '[{"config_key":"audit.login.enabled","config_value":"false"}]')"
LB="$(pg_cli -c "SELECT count(*) FROM sys_login_log WHERE username='$TMP_USER' AND result='success';" | tr -d '\r')"
login_sys "$TMP_USER" "$TMP_PASS" >/dev/null
LA="$(pg_cli -c "SELECT count(*) FROM sys_login_log WHERE username='$TMP_USER' AND result='success';" | tr -d '\r')"
[[ "$LA" == "$LB" ]] || { echo "FAIL login log still written before=$LB after=$LA" >&2; exit 1; }
echo "OK   audit_login_disabled"
assert_ok audit_login_on "$(sec_update '[{"config_key":"audit.login.enabled","config_value":"true"}]')"

assert_ok audit_off "$(sec_update '[{"config_key":"audit.enabled","config_value":"false"}]')"
OB="$(pg_cli -c "SELECT count(*) FROM sys_oper_log WHERE path LIKE '%/user/unlock';" | tr -d '\r')"
ticket="$(reauth_ticket)"
curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
  "$BASE/user/unlock" -d "{\"id\":\"$TMP_UID\"}" >/dev/null
sleep 1
OA="$(pg_cli -c "SELECT count(*) FROM sys_oper_log WHERE path LIKE '%/user/unlock';" | tr -d '\r')"
[[ "$OA" == "$OB" ]] || { echo "FAIL oper log still written before=$OB after=$OA" >&2; exit 1; }
echo "OK   audit_oper_disabled"
assert_ok audit_on "$(sec_update '[{"config_key":"audit.enabled","config_value":"true"}]')"

assert_ok params_off "$(sec_update '[{"config_key":"audit.params.enabled","config_value":"false"}]')"
ticket="$(reauth_ticket)"
curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
  "$BASE/user/unlock" -d "{\"id\":\"$TMP_UID\"}" >/dev/null
sleep 1
BODY="$(pg_cli -c "SELECT req_body FROM sys_oper_log WHERE path LIKE '%/user/unlock' ORDER BY id DESC LIMIT 1;" | tr -d '\r')"
[[ -z "$BODY" ]] || { echo "FAIL params still stored: $BODY" >&2; exit 1; }
echo "OK   audit_params_disabled"
assert_ok params_on "$(sec_update '[{"config_key":"audit.params.enabled","config_value":"true"}]')"
assert_ok params_len "$(sec_update '[{"config_key":"audit.param.max_length","config_value":"8"}]')"
ticket="$(reauth_ticket)"
curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
  "$BASE/user/unlock" -d "{\"id\":\"$TMP_UID\"}" >/dev/null
sleep 1
BODY="$(pg_cli -c "SELECT req_body FROM sys_oper_log WHERE path LIKE '%/user/unlock' ORDER BY id DESC LIMIT 1;" | tr -d '\r')"
python3 -c "import sys; s='''$BODY''';
assert len(s)<=8, s
print('OK   audit_param_truncated', len(s))"
assert_ok restore_param_len "$(sec_update '[{"config_key":"audit.param.max_length","config_value":"2000"}]')"
FROM="$(date -d '1 day ago' '+%Y-%m-%d%%2000:00:00' 2>/dev/null || date -v-1d '+%Y-%m-%d%%2000:00:00')"
TO="$(date '+%Y-%m-%d%%2023:59:59')"
expect_code export_no_reauth 403 "$(curl -sS "${AUTH[@]}" "$BASE/audit/login/export?created_from=${FROM}&created_to=${TO}")"

echo "== 9. restore defaults check =="
assert_ok restore_sec_defaults "$(sec_update '[{"config_key":"captcha.length","config_value":"4"},{"config_key":"auth.password_min_len","config_value":"8"}]')"
echo "ALL RUNTIME CONFIG CHECKS PASSED"
