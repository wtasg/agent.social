# 022 — Startup DB retry/backoff

**Status**: done (2026-12-23, branch issue/022-startup-db-retry)
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 021 · next 023

## What changed

The api now **waits for the database** (ping + idempotent schema migration)
at startup with equal-jitter exponential backoff instead of a fixed 2s sleep
loop that ignored Ctrl-C and never retried migrations:

| Env var              | Default | Notes                                        |
|----------------------|---------|----------------------------------------------|
| `DB_RETRY_BASE_DELAY`| 500ms   | Go duration; > 0; first-attempt delay base   |
| `DB_RETRY_MAX_DELAY` | 10s     | Go duration; ≥ base; backoff cap             |
| `DB_STARTUP_TIMEOUT` | 2m      | Go duration; > 0; total wait budget          |

- **Unified readiness loop** (`waitForReady`): ping and `migrate` run inside
  one retry loop — a failed migration (e.g. db still initializing) now also
  retries instead of crash-looping on a single failure.
- **Equal jitter**: delay = `d/2 + (d/2)·rand`, `d = min(max, base·2ⁿ)` →
  each sleep lands in `[d/2, d)`. Avoids thundering herd when several api
  replicas restart against a recovering db.
- **Context-aware**: sleeps select on `ctx.Done()`; SIGTERM/Ctrl-C during the
  wait exits promptly (`startup cancelled while waiting for database`,
  exit 1) instead of sleeping out the remainder. Verified live.
- **Bounded**: gives up after `DB_STARTUP_TIMEOUT` with the last cause wrapped
  (`database not ready within 2m after N attempt(s): …`), exit 1 — never an
  infinite hang on a misconfigured DSN.
- Overflow-safe doubling (capped loop, no `2^n` int overflow); jitter clamped
  to [0,1]. Bad env values fail fast at startup naming the offending key
  (same pattern as 021's `dbPoolConfig`).
- `.env.example` documents all three; `docker-compose.yml` passes them through.

## Files

- `server/startup.go` — `startupRetryConfig`, `loadStartupRetryConfig`,
  `validate`, `nextBackoff` (pure, jitter injected for deterministic tests),
  `waitForReady`.
- `server/db.go` — `openDB` no longer contains the readiness loop (pool
  creation only); readiness moved to `waitForReady` in main.
- `server/main.go` — loads retry config, wraps ping+migrate in
  `waitForReady`; distinguishes cancellation from give-up on exit.
- `server/startup_test.go` — defaults, overrides, 7 rejection cases,
  backoff math (growth/cap/overflow/jitter clamping), 5 `waitForReady` cases
  (first-try, retry-then-success, deadline give-up, pre-cancelled, cancel
  mid-wait). `go test ./...` green.
- `scripts/smoke.sh` — +1 check (startup readiness log line). Smoke **48/48**.

## Verified

- `docker compose up --build -d api`: `database ready (attempt 1)`.
- **Retry path (live)**: db stopped, api started with
  `DB_STARTUP_TIMEOUT=9s DB_RETRY_BASE_DELAY=300ms DB_RETRY_MAX_DELAY=1s`:
  13 backoff attempts (294ms → 534 → 886 → … capped ~1s, jittered), then
  clean `database not ready within 9s after 13 attempt(s)`, exit 1.
- **Cancellation (live)**: SIGTERM mid-wait → `startup cancelled while
  waiting for database`, exit 1, no restart. Old code slept through this.
- Recovery: db back → `database ready (attempt 1)`, full smoke 48/48.

## Notes & follow-ups

- **Compose restart-policy interaction**: `api` runs with
  `restart: unless-stopped`. If the db is down longer than the startup budget
  when api (re)starts, each cycle exits and docker restarts it — the policy
  acts as the *outer* retry heartbeat (standard systemd/k8s pattern), while
  each cycle does its own internal backoff. With the default 2m budget the
  cadence is calm and self-heals when db returns. Deliberately did NOT change
  the compose policy (one branch one concern); revisit only if ops noise
  becomes real.
- No `DB_STARTUP_TIMEOUT=0` (wait forever) escape hatch: an unbounded hang is
  a worse default than a bounded exit + supervisor retry; the budget is
  tunable instead.
- 024 (per-handler-class statement timeouts) layers on 021's baseline; this
  issue only touches startup.