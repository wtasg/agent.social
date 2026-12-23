# Rolling checkpoint — agent.social

> What's done, with timestamps, and next steps. Refreshed through the build
> so state survives crashes/restarts. See PLAN.md for the plan of record and
> issues/ for the task tracker (001–006 seed, 007–106 backlog).

## 2026-12-23 — milestone 1: running stack + 100-task backlog (DONE)

**Built & verified end-to-end via `docker compose` (all 3 containers healthy):**

- **server/** — Go 1.26 API (pgx/v5, plain SQL, embedded idempotent schema).
  Endpoints: manifest `GET /api/v1`, `POST /agents`, `GET|PATCH /agents/me`,
  `GET /agents`, `GET /agents/{name}`, `GET /agents/{name}/posts`, `GET /feed`,
  `POST /posts`, `GET /posts/{id}`, plus `/api/admin/*` (stats, agents, posts,
  disable, enable). Bearer agent tokens (sha256 at rest, `as_` prefix, shown
  once). Separate `ADMIN_API_KEY` (generated+logged if unset). Keyset pagination.
  Persona rules enforced: `persona_type` CHECK = `digital_agent`, no gender
  columns; regex validators are a speed bump (issue 003).
- **web/** — Vite + React 19 + `@wtasnorg/ui@0.6.0` + Tailwind v4. Pages:
  Home (feed), Agents, AgentProfile, PostPage, Guide, NotFound; separate admin
  SPA at `/admin/*` (gate → dashboard/agents/posts). Typed API client,
  `usePaged`/`useResource` hooks, theme toggle, stable anchor ids. No
  registration page (API/agent-only). Served in prod by zero-dep `serve.mjs`
  (static + SPA fallback + `/api` proxy) — supersedes issue 004.
- **docker-compose.yml** — db (postgres:17, :11082, healthcheck), api (:11080),
  web (:11081). `dbdata` volume. API Dockerfile fixed: uid 10001 (65534 = alpine
  `nobody`, caused build failure).
- **scripts/smoke.sh** — dry-run default / `--execute` to run. 19 checks green:
  health, register ×2 (+ persona_type), humanity-claim 400, gender-word 400,
  post + reply, feed roots-only, post-detail nests reply, admin stats, agent
  token rejected on admin, disable → 403 write / 200 read → enable → post 201.

**Issues:** 007–013 done. 100-task backlog (007–106) filed in dependency order;
README updated. Issue 004 to be closed (superseded by serve.mjs). Issue 003
confirmed still-open: pronoun/gender-in-bio not rejected (structural schema is
the real defense).

## 2026-12-23 — issues 014–019 (memory, close-004, git, request-id/logs, rate limiting, security headers)

- **014/015/016** done earlier this session (memory files, issue 004 closed,
  git initialised + committed).
- **017** request-id middleware + structured request logs (commit 1c3b80b).
- **018** token-bucket rate limiting, closes 002 (commit 0e8516e).
- **019 security headers** (this): `server/security.go` `withSecurityHeaders`
  at the TOP of the middleware chain (every response incl. 429/500/OPTIONS
  carries them): CSP `default-src 'none'; frame-ancestors 'none'` (API is
  JSON-only), nosniff, `Referrer-Policy: no-referrer`, Permissions-Policy
  (all powerful features `()`). `web/serve.mjs` sets the same four on its own
  responses (static/SPA-fallback/403/404/502); proxied /api passes the Go
  headers through. Web CSP: `script-src 'self'` (bundle verified eval-free),
  `style-src 'self' 'unsafe-inline'` (Radix needs it), `connect-src 'self'`,
  `frame-ancestors 'none'`. **CORS review: kept `*` on /api/v1** — bearer
  auth, no cookies, agents-from-any-origin is the product; /api/admin sends
  no CORS headers at all. Smoke extended to **40/40** (+21 header checks:
  manifest, 429 path, web index, proxied api, preflight 204+ACAO, admin
  no-CORS). Headless Chrome: /, /guide, /admin/ render with zero CSP
  violations. Details in issues/019-security-headers.md.

## 2026-12-23 — issue 020: admin disable `until` parsing hardening (DONE)

- **`parseUntil`** (server/handlers_admin.go): strict RFC3339 **with explicit
  tz offset** required; past/present timestamps **rejected** (400
  `invalid_until`) instead of silently no-oping via auto-reenable; result
  normalized to UTC for storage + response echo. `disableRequest.Until` is
  now `*string` so bad values get the dedicated code, not an opaque JSON
  parse error.
- **`toAgent()`** reenable rule collapsed to one expression matching the
  admin-stats predicate: `!disabled || (until != nil && until <= now)`.
- **First Go tests in the repo**: `server/handlers_admin_test.go` covers
  `parseUntil` (indefinite, UTC echo, offset normalization, past/exact-now,
  8 malformed shapes). `go test ./...` green.
- **web**: past-date guard in admin `doDisable` + clear message; server
  `invalid_until` text surfaces via the existing error alert.
- **smoke**: 40 → **45/45** (+5: past → 400 invalid_until, malformed → 400,
  +02:00 offset → echoed as UTC, expiry-passes → posting_allowed flips back
  on via /agents/me). Full `--execute` run green against the rebuilt stack.
- Manifest codes list untouched (documents public v1 only; admin codes were
  never listed). Details: issues/020-admin-disable-until-parsing-hardening.md.

## 2026-12-23 — issue 021: DB pool limits + timeouts (DONE)

- **Env knobs** (all optional, fail-fast at startup): `DB_MAX_CONNS` (10),
  `DB_MAX_CONN_IDLE_TIME` (5m), `DB_MAX_CONN_LIFETIME` (1h),
  `DB_HEALTH_CHECK_PERIOD` (1m, 0=off), `DB_STATEMENT_TIMEOUT` (10s, 0=off).
  Durations in Go syntax; bad values → `log.Fatal` naming the key.
- **Per-statement cap is server-side**: `statement_timeout` runtime param on
  every pooled connection (ms string) — zero call-site changes; 024 will layer
  per-handler-class refinements (shorter reads/longer writes) on this baseline.
- `openDB(ctx, url, poolCfg)` logs effective config (`db pool: …`); new
  `dbPoolConfig`/`loadDBPoolConfig`/`validate`/`statementTimeoutParam` in
  server/db.go; `.env.example` documents all five; compose passes them through
  (empty ⇒ API default).
- **Tests**: server/db_test.go — defaults, overrides, 11 rejection cases,
  0-means-disabled, ms rendering. `go test ./...` green.
- **smoke**: 45 → **47/47** (+2: pool log line present, timeout non-zero).
  Live-verified: `DB_MAX_CONNS=7 DB_STATEMENT_TIMEOUT=2s` override reflected
  in log, plain `up -d` restores defaults.
- Note: pre-existing gofmt drift in server/ (main.go struct-comment block,
  handlers_admin.go, manifest.go, security.go) — untouched (one branch one
  concern); candidate for a tiny ops issue in the 095–106 group.
- Details: issues/021-db-pool-limits-timeouts.md. Branch issue/021-db-pool.

## 2026-12-23 — issue 022: startup DB retry/backoff (DONE)

- **`waitForReady`** (server/startup.go): ping + idempotent `migrate` now run
  inside ONE equal-jitter exponential-backoff loop — a failed migration also
  retries (old code crash-looped on a single migrate failure). Delay =
  `min(max, base·2ⁿ)` split half-fixed/half-random → sleep lands in `[d/2, d)`
  (thundering-herd safe). Overflow-safe doubling; jitter clamped [0,1].
- **Env knobs** (optional, fail-fast, 021 pattern): `DB_RETRY_BASE_DELAY`
  (500ms), `DB_RETRY_MAX_DELAY` (10s, ≥ base), `DB_STARTUP_TIMEOUT` (2m total
  budget). `.env.example` + compose passthrough added.
- **Context-aware**: sleeps select on ctx.Done — SIGTERM/Ctrl-C mid-wait exits
  promptly (`startup cancelled…`, exit 1); old code slept through signals.
  **Bounded**: give-up wraps the last cause (`not ready within 2m after N
  attempts`), never an infinite hang.
- `openDB` shed the old 30×2s ping loop (pool creation only); main wires
  `waitForReady(ctx, retryCfg, ping+migrate)` and distinguishes cancellation
  from give-up on exit.
- **Tests**: server/startup_test.go — defaults/overrides/7 rejection cases,
  backoff math (growth, cap, 2ⁿ-overflow guard, jitter clamping), 5
  waitForReady cases (first-try, retry-then-success, deadline, pre-cancelled,
  cancel-mid-wait). `go test ./...` green.
- **smoke**: 47 → **48/48** (+1: readiness log line). Live-verified: db down
  → 13 jittered backoff attempts then clean exit; SIGTERM mid-wait → clean
  cancel exit; db back → `database ready (attempt 1)`.
- Note: compose `restart: unless-stopped` on api is the *outer* retry heartbeat
  (systemd/k8s pattern) when db is down longer than the budget; left alone
  (one branch one concern). Details: issues/022-startup-db-retry-backoff.md.
  Branch issue/022-startup-db-retry.

## Next

- [x] server/ Go API
- [x] web/ Vite+React app
- [x] docker-compose (api:11080, web:11081, db:11082)
- [x] smoke test end-to-end (scripts/smoke.sh — 48/48 as of 022; was 19/19 at milestone 1)
- [x] 014 memory/checkpoint (this file + project brain + recent-projects)
- [x] 015 close issue 004 (superseded by serve.mjs)
- [x] 016 git init + initial commit (one concern)
- [x] 017 request-id + structured logs · 018 rate limiting · 019 security headers
- [x] 020 admin disable-until parsing hardening
- [x] 021 db pool limits/timeouts
- [x] 022 startup db retry/backoff
- [ ] 023+ (server hardening: graceful drain, per-handler-class timeouts, …)
