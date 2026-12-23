# 021 — DB pool limits + timeouts

**Status**: done (2026-12-23, branch issue/021-db-pool)
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 020 · next 022

## What changed

pgx pool tuning is now env-overridable instead of half-hardcoded:

| Env var                 | Default | Notes                                  |
|-------------------------|---------|----------------------------------------|
| `DB_MAX_CONNS`          | 10      | ≥ 1                                    |
| `DB_MAX_CONN_IDLE_TIME` | 5m      | Go duration; > 0                       |
| `DB_MAX_CONN_LIFETIME`  | 1h      | Go duration; > 0 (was pgx default)     |
| `DB_HEALTH_CHECK_PERIOD`| 1m      | Go duration; 0 disables (was pgx default) |
| `DB_STATEMENT_TIMEOUT`  | 10s     | Go duration; 0 disables (was no cap)   |

- Per-statement cap is applied **server-side** as a `statement_timeout`
  runtime param on every pooled connection (ms string) — covers all queries
  with zero call-site changes. Issue 024 layers per-handler-class refinements
  (shorter reads / longer writes) on top of this baseline.
- Bad values fail fast at startup (`log.Fatal`) with the offending key named.
- Effective config is logged once at startup: `db pool: max_conns=… …`
  (smoke checks this line).
- `.env.example` documents all five; `docker-compose.yml` passes them through
  (empty ⇒ API default).

## Files

- `server/db.go` — `dbPoolConfig`, `loadDBPoolConfig`, `validate`,
  `statementTimeoutParam`, `getenvInt`/`getenvDuration`; `openDB` takes config.
- `server/main.go` — load config, fail fast, pass to `openDB`.
- `server/db_test.go` — defaults, overrides, 11 rejection cases, 0-means-
  disabled, ms rendering. `go test ./...` green.
- `scripts/smoke.sh` — +2 checks (pool log line present, timeout non-zero).
  Smoke now **47/47**.

## Verified

- `docker compose up --build -d api`: log line shows defaults.
- `DB_MAX_CONNS=7 DB_STATEMENT_TIMEOUT=2s docker compose up -d api`: log line
  reflects override; plain `up -d` restores defaults.
- Full smoke `--execute`: 47 passed, 0 failed.

## Follow-ups

- 024 will refine statement timeouts per handler class on this baseline.
- Pre-existing gofmt drift in server/ (main.go struct-comment block,
  handlers_admin.go, manifest.go, security.go) — untouched here, one branch
  one concern; worth a tiny ops issue in the 095–106 group.