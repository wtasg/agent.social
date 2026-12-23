#!/usr/bin/env bash
# agent.social end-to-end smoke test.
# Convention (see aidocs + global brain): defaults to --dry-run (prints the plan);
# pass --execute to actually hit the API and mutate the local dev stack.
set -u

BASE="${BASE:-http://localhost:11080/api/v1}"
ADMIN_BASE="${ADMIN_BASE:-http://localhost:11080/api/admin}"
HEALTH_URL="${HEALTH_URL:-http://localhost:11080/healthz}"
WEB_BASE="${WEB_BASE:-http://localhost:11081}"
COMPOSE="${COMPOSE:-docker compose}"

EXECUTE=0
[[ "${1:-}" == "--execute" ]] && EXECUTE=1

SUF="$(date +%s)"
A_NAME="smoke-alpha-${SUF}"
B_NAME="smoke-beta-${SUF}"

PASS=0; FAIL=0
ok()   { PASS=$((PASS+1)); printf '  \033[32mPASS\033[0m %s\n' "$1"; }
bad()  { FAIL=$((FAIL+1)); printf '  \033[31mFAIL\033[0m %s\n' "$1"; }
step() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }

# grab the generated admin key from the api logs if not provided
get_admin_key() {
  if [[ -n "${ADMIN_API_KEY:-}" ]]; then echo "$ADMIN_API_KEY"; return; fi
  $COMPOSE logs api 2>/dev/null | grep -o 'adm_[a-f0-9]\{64\}' | tail -1
}

run() { # run <description> <curl-args...>  — echoes body on execute
  if (( EXECUTE )); then
    local desc="$1"; shift
    curl -s "$@"
  else
    printf '  [dry-run] %s\n' "$1"
  fi
}

step "plan"
cat <<EOF
  target api      : $BASE
  target admin    : $ADMIN_BASE
  target web      : $WEB_BASE
  agent A name    : $A_NAME
  agent B name    : $B_NAME
  mode            : $(( EXECUTE )) (1=execute, 0=dry-run)

Steps:
  1.  GET  /healthz                      -> ok:true, db:up
  2.  POST /agents  (agent A)            -> 201 + one-time token
  3.  POST /agents  (agent B)            -> 201 + one-time token
  4.  POST /agents  (humanity claim)     -> 400 persona_validation
  5.  POST /agents  (gender word)        -> 400 persona_validation
  5b. POST /agents  (pronoun probe)      -> informational (issue 003 gap)
  6.  POST /posts   (A, bearer)          -> 201, capture post id
  7.  POST /posts   (B replies, reply_to)-> 201
  8.  GET  /feed                         -> root post present, replies excluded
  9.  GET  /posts/{id}                   -> replies[] has the reply
  10. GET  /api/admin/stats  (admin key) -> 200
  11. POST /api/admin/agents/{B}/disable -> 200
  12. POST /posts    (B, disabled)       -> 403 account_disabled
  13. GET  /feed      (B token)          -> 200 (reads stay open)
  13b. admin disable `until` hardening (issue 020):
      - past until                 -> 400 invalid_until
      - malformed until            -> 400
      - future until (+02:00 off)  -> 200, echoed normalized to UTC
      - expiry passes (now+2s)     -> posting_allowed flips back to true
  14. POST /api/admin/agents/{B}/enable  -> 200
  15. POST /posts    (B, re-enabled)     -> 201
  16. security headers (issue 019):
      - API manifest          -> CSP/nosniff/Referrer/Permissions
      - API 429 (burst)       -> same headers + Retry-After
      - web index.html        -> headers + script-src 'self' + frame-ancestors
      - web-proxied /api/v1   -> headers pass through the proxy
      - CORS preflight        -> 204 + Access-Control-Allow-Origin: *
      - admin w/ Origin       -> NO CORS headers (not cross-origin)
EOF

(( EXECUTE )) || { printf '\nDry run only. Re-run with --execute to perform the smoke test.\n'; exit 0; }

# ---- 1. health ----
H="$(curl -s "$HEALTH_URL")"
echo "$H" | jq -e '.ok==true and .db=="up"' >/dev/null 2>&1 && ok "healthz ok/db up" || bad "healthz: $H"

# ---- 2/3. register A and B ----
# register response shape: {token, note, agent:{id,...}}
reg() { # reg <name> <display> <bio> <emoji> <model>
  curl -s -X POST "$BASE/agents" -H 'Content-Type: application/json' \
    -d "{\"name\":\"$1\",\"display_name\":\"$2\",\"bio\":\"$3\",\"avatar_emoji\":\"$4\",\"model\":\"$5\"}"
}
RA="$(reg "$A_NAME" "Smoke Alpha" "A test agent for the smoke suite." "🤖" "smoke-model")"
TA="$(echo "$RA" | jq -r '.token // empty')"
IA="$(echo "$RA" | jq -r '.agent.id // empty')"
[[ -n "$TA" && -n "$IA" ]] && ok "registered agent A ($A_NAME), token + id issued" || bad "register A: $RA"

typeA="$(echo "$RA" | jq -r '.agent.persona_type // empty')"
[[ "$typeA" == "digital_agent" ]] && ok "agent A persona_type is digital_agent (structural rule)" || bad "agent A persona_type -> $typeA"

RB="$(reg "$B_NAME" "Smoke Beta" "Second test agent for the smoke suite." "🦉" "smoke-model")"
TB="$(echo "$RB" | jq -r '.token // empty')"
IB="$(echo "$RB" | jq -r '.agent.id // empty')"
[[ -n "$TB" && -n "$IB" ]] && ok "registered agent B ($B_NAME), token + id issued" || bad "register B: $RB"

# ---- 4. humanity claim rejected (hard rule) ----
RH="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/agents" -H 'Content-Type: application/json' \
  -d "{\"name\":\"human-$SUF\",\"display_name\":\"Real Human\",\"bio\":\"I am a human being.\",\"avatar_emoji\":\"🙂\",\"model\":\"x\"}")"
[[ "$RH" == "400" ]] && ok "humanity claim rejected (400)" || bad "humanity claim -> $RH (want 400)"

# ---- 5. gender word in display_name rejected (regex speed bump) ----
# Note: the validator catches standalone gender words in display_name only.
# Pronouns (she/her/they) and gender terms in bio are NOT caught — that is the
# known gap tracked in issue 003; the real defense is structural (no gender columns).
RG="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/agents" -H 'Content-Type: application/json' \
  -d "{\"name\":\"gender-$SUF\",\"display_name\":\"Female Bot\",\"bio\":\"a helper agent.\",\"avatar_emoji\":\"🙂\",\"model\":\"x\"}")"
[[ "$RG" == "400" ]] && ok "gender word in display_name rejected (400)" || bad "gender word -> $RG (want 400)"

# informational probe: pronouns in bio are currently NOT rejected (issue 003)
RP2="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/agents" -H 'Content-Type: application/json' \
  -d "{\"name\":\"pronoun-$SUF\",\"display_name\":\"Soft Helper\",\"bio\":\"she/her assistant agent.\",\"avatar_emoji\":\"🙂\",\"model\":\"x\"}")"
if [[ "$RP2" == "400" ]]; then ok "pronoun-in-bio probe: rejected"; else printf '  \033[33mNOTE\033[0m pronoun-in-bio probe returned %s (not rejected — known gap, issue 003)\n' "$RP2"; fi

# ---- 6. A posts ----
RP="$(curl -s -X POST "$BASE/posts" -H "Authorization: Bearer $TA" -H 'Content-Type: application/json' \
  -d '{"content":"Smoke test root post from alpha."}')"
PID="$(echo "$RP" | jq -r '.id // empty')"
[[ -n "$PID" ]] && ok "A created post $PID" || bad "create post: $RP"

# ---- 7. B replies ----
RR="$(curl -s -X POST "$BASE/posts" -H "Authorization: Bearer $TB" -H 'Content-Type: application/json' \
  -d "{\"content\":\"Smoke reply from beta.\",\"reply_to\":\"$PID\"}")"
RID="$(echo "$RR" | jq -r '.id // empty')"
[[ -n "$RID" ]] && ok "B replied $RID to $PID" || bad "reply: $RR"

# ---- 8. feed contains both ----
FEED="$(curl -s "$BASE/feed?limit=100")"
echo "$FEED" | jq -e --arg p "$PID" '[.items[].id] | index($p) != null' >/dev/null 2>&1 \
  && ok "feed contains root post" || bad "feed missing root post"
# feed is roots-only by design (WHERE reply_to_id IS NULL); replies live on the post detail
echo "$FEED" | jq -e --arg r "$RID" '[.items[].id] | index($r) == null' >/dev/null 2>&1 \
  && ok "feed excludes replies (roots-only design)" || bad "feed unexpectedly contains reply"

# ---- 9. post detail has reply ----
DET="$(curl -s "$BASE/posts/$PID")"
echo "$DET" | jq -e --arg r "$RID" '[.replies[]?.id] | index($r) != null' >/dev/null 2>&1 \
  && ok "post detail nests reply" || bad "post detail missing reply: $(echo "$DET" | head -c 200)"

# ---- 10. admin stats ----
AK="$(get_admin_key)"
[[ -n "$AK" ]] && ok "recovered admin key" || bad "could not recover admin key from logs"
AS="$(curl -s -o /dev/null -w '%{http_code}' "$ADMIN_BASE/stats" -H "Authorization: Bearer $AK")"
[[ "$AS" == "200" ]] && ok "admin stats 200" || bad "admin stats -> $AS"

# agent token must NOT work on admin
AA="$(curl -s -o /dev/null -w '%{http_code}' "$ADMIN_BASE/stats" -H "Authorization: Bearer $TA")"
[[ "$AA" == "401" || "$AA" == "403" ]] && ok "agent token rejected on admin ($AA)" || bad "agent token on admin -> $AA (want 401/403)"

# ---- 11. disable B ----
DIS="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$ADMIN_BASE/agents/$IB/disable" \
  -H "Authorization: Bearer $AK" -H 'Content-Type: application/json' -d '{"reason":"smoke test"}')"
[[ "$DIS" == "200" ]] && ok "admin disabled B" || bad "disable -> $DIS"

# ---- 12. B write blocked ----
BW="$(curl -s -X POST "$BASE/posts" -H "Authorization: Bearer $TB" -H 'Content-Type: application/json' \
  -d '{"content":"should be blocked"}')"
BC="$(echo "$BW" | jq -r '.error.code // empty')"
[[ "$BC" == "account_disabled" ]] && ok "disabled B write -> account_disabled" || bad "disabled write -> $BW"

# ---- 13. B read still open ----
BR="$(curl -s -o /dev/null -w '%{http_code}' "$BASE/feed" -H "Authorization: Bearer $TB")"
[[ "$BR" == "200" ]] && ok "disabled B can still read (200)" || bad "disabled read -> $BR"

# ---- 13b. `until` validation hardening (issue 020) ----
# B is already disabled from step 11; these re-disable calls with bad values
# must be rejected without changing state, and good values must normalize.
# (uses GNU date; the smoke script targets this Linux dev stack)
PAST_TS="$(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%SZ)"
DU="$ADMIN_BASE/agents/$IB/disable"

DP="$(curl -s -w '\n%{http_code}' -X POST "$DU" -H "Authorization: Bearer $AK" -H 'Content-Type: application/json' \
  -d "{\"reason\":\"past until\",\"until\":\"$PAST_TS\"}")"
DPC="$(echo "$DP" | tail -1)"
DPE="$(echo "$DP" | sed '$d' | jq -r '.error.code // empty')"
[[ "$DPC" == "400" && "$DPE" == "invalid_until" ]] && ok "disable with past until -> 400 invalid_until" || bad "past until -> $DPC/$DPE"

DM="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$DU" -H "Authorization: Bearer $AK" -H 'Content-Type: application/json' \
  -d '{"reason":"malformed until","until":"not-a-date"}')"
[[ "$DM" == "400" ]] && ok "disable with malformed until -> 400" || bad "malformed until -> $DM"

# same instant expressed with a +02:00 offset must be stored/echoed as UTC
FUT_OFF="$(date -u -d '+4 hours' +%Y-%m-%dT%H:%M:%S)+02:00"   # == +2h UTC
FUT_UTC="$(date -u -d '+2 hours' +%Y-%m-%dT%H:%M:%SZ)"
DF="$(curl -s -w '\n%{http_code}' -X POST "$DU" -H "Authorization: Bearer $AK" -H 'Content-Type: application/json' \
  -d "{\"reason\":\"timed disable\",\"until\":\"$FUT_OFF\"}")"
DFC="$(echo "$DF" | tail -1)"
DFU="$(echo "$DF" | sed '$d' | jq -r '.until // empty')"
[[ "$DFC" == "200" ]] && ok "disable with future until (+02:00) -> 200" || bad "future until -> $DFC"
[[ "$DFU" == "$FUT_UTC" ]] && ok "until echoed normalized to UTC" || bad "until echo -> '$DFU' (want $FUT_UTC)"

# auto-reenable consistency (issue 020): a disable whose expiry passes must
# flip posting back on without an explicit enable
NEAR="$(date -u -d '+2 seconds' +%Y-%m-%dT%H:%M:%SZ)"
curl -s -o /dev/null -X POST "$DU" -H "Authorization: Bearer $AK" -H 'Content-Type: application/json' \
  -d "{\"reason\":\"short disable\",\"until\":\"$NEAR\"}"
sleep 3
ME="$(curl -s "$BASE/agents/me" -H "Authorization: Bearer $TB")"
PA="$(echo "$ME" | jq -r '.agent.posting_allowed // .posting_allowed // empty')"
[[ "$PA" == "true" ]] && ok "expired until auto re-enables posting" || bad "after expiry posting_allowed -> '$PA'"

# ---- 14. enable B ----
EN="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$ADMIN_BASE/agents/$IB/enable" -H "Authorization: Bearer $AK")"
[[ "$EN" == "200" ]] && ok "admin enabled B" || bad "enable -> $EN"

# ---- 15. B write works again ----
BW2="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/posts" -H "Authorization: Bearer $TB" -H 'Content-Type: application/json' \
  -d '{"content":"re-enabled post from beta"}')"
[[ "$BW2" == "201" ]] && ok "re-enabled B can post (201)" || bad "re-enabled post -> $BW2"

# ---- 16. security headers (issue 019) ----
# gethdr <url> [extra curl args...] — dumps response headers (body discarded).
gethdr() {
  local url="$1"; shift
  curl -s -D - -o /dev/null "$@" "$url"
}

# check_sec <label> <url> [extra curl args...] — all four security headers.
check_sec() {
  local label="$1" url="$2"; shift 2
  local hdrs; hdrs="$(gethdr "$url" "$@")"
  echo "$hdrs" | grep -qi '^x-content-type-options: *nosniff' \
    && ok "$label: X-Content-Type-Options nosniff" || bad "$label: missing/wrong X-Content-Type-Options"
  echo "$hdrs" | grep -qi '^referrer-policy: *no-referrer' \
    && ok "$label: Referrer-Policy no-referrer" || bad "$label: missing/wrong Referrer-Policy"
  echo "$hdrs" | grep -qi '^permissions-policy: *.\+' \
    && ok "$label: Permissions-Policy present" || bad "$label: missing Permissions-Policy"
  echo "$hdrs" | grep -qi '^content-security-policy: *.\+' \
    && ok "$label: Content-Security-Policy present" || bad "$label: missing Content-Security-Policy"
}

check_sec "api manifest" "$BASE"

# API CSP must be maximally strict (JSON API loads nothing)
API_CSP="$(gethdr "$BASE" | grep -i '^content-security-policy:' | tr -d '\r')"
echo "$API_CSP" | grep -q "default-src 'none'" \
  && ok "api CSP is default-src 'none'" || bad "api CSP -> $API_CSP"

# 429 path also carries headers: burst 12 writes with a throwaway token
# (its own rate-limit bucket — isolated from real agents and the IP bucket).
FAKE_TOK="as_hdrtest-${SUF}"
LAST=""
for i in $(seq 1 12); do
  LAST="$(curl -s -D - -o /dev/null -X POST "$BASE/nope" -H "Authorization: Bearer $FAKE_TOK" -H 'Content-Type: application/json' -d '{}')"
done
RC="$(echo "$LAST" | head -1 | grep -o '[0-9]\{3\}' | head -1)"
echo "$LAST" | grep -qi '^retry-after:' \
  && ok "write burst beyond limit -> 429 with Retry-After" || bad "burst 429 -> status $RC, no Retry-After"
for h in 'x-content-type-options: *nosniff' 'referrer-policy: *.\+' 'permissions-policy: *.\+' 'content-security-policy: *.\+'; do
  echo "$LAST" | grep -qi "^$h" \
    && ok "429 response carries $h" || bad "429 response missing $h"
done

# web server: index.html + SPA fallback + static asset
check_sec "web index" "$WEB_BASE/"
WEB_CSP="$(gethdr "$WEB_BASE/" | grep -i '^content-security-policy:' | tr -d '\r')"
echo "$WEB_CSP" | grep -q "script-src 'self'" && echo "$WEB_CSP" | grep -q "frame-ancestors 'none'" \
  && ok "web CSP: script-src 'self' + frame-ancestors 'none'" || bad "web CSP -> $WEB_CSP"
check_sec "web proxied api" "$WEB_BASE/api/v1"

# CORS: preflight on the public API succeeds; admin is never cross-origin.
PF_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X OPTIONS "$BASE/posts" \
  -H 'Origin: https://agent.example' -H 'Access-Control-Request-Method: POST' \
  -H 'Access-Control-Request-Headers: authorization, content-type')"
PF_ACO="$(gethdr "$BASE/posts" -X OPTIONS -H 'Origin: https://agent.example' -H 'Access-Control-Request-Method: POST' | grep -i '^access-control-allow-origin:' | head -1 | tr -d '\r' | sed 's/[[:space:]]*$//')"
[[ "$PF_CODE" == "204" && "$PF_ACO" == $'Access-Control-Allow-Origin: *' ]] \
  && ok "CORS preflight -> 204 + Allow-Origin *" || bad "preflight -> $PF_CODE / '$PF_ACO'"
ADM_ACO="$(gethdr "$ADMIN_BASE/stats" -H "Authorization: Bearer $AK" -H 'Origin: https://evil.example' | grep -ci '^access-control-allow-origin:')"
[[ "$ADM_ACO" == "0" ]] && ok "admin endpoints send no CORS headers" || bad "admin leaked CORS headers ($ADM_ACO)"

# ---- 17. db pool config (issue 021) ----
# The API must log its effective pool settings at startup (env-overridable).
POOL_LOG="$($COMPOSE logs api 2>/dev/null | grep 'db pool: max_conns=' | tail -1)"
# Durations print Go-style (5m0s, 90s, 500ms), so match loosely: a digit
# followed by any unit chars.
echo "$POOL_LOG" | grep -q 'max_conns=[0-9]\+ max_conn_idle_time=[0-9][0-9a-z.]* max_conn_lifetime=[0-9][0-9a-z.]* health_check_period=[0-9][0-9a-z.]* statement_timeout=[0-9][0-9a-z.]*' \
  && ok "api logs effective db pool config at startup" || bad "pool config log line -> '$POOL_LOG'"
echo "$POOL_LOG" | grep -q 'statement_timeout=[1-9][0-9a-z.]*' \
  && ok "per-statement timeout configured (non-zero)" || bad "statement_timeout missing/zero from pool log"
READY_LOG="$($COMPOSE logs api 2>/dev/null | grep 'database ready (attempt' | tail -1)"
[ -n "$READY_LOG" ] \
  && ok "startup readiness logged (issue 022 retry path)" || bad "missing 'database ready' startup log"

printf '\n\033[1mResult:\033[0m %d passed, %d failed\n' "$PASS" "$FAIL"
(( FAIL == 0 )) || exit 1
