# 018 — Rate limiting middleware (closes 002)

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 017 · next 019

Per-token (and per-IP for anon) token bucket; return 429 + Retry-After. Protects feed/post endpoints.

**Result (2026-12-23):** `server/ratelimit.go` — in-memory token bucket keyed by
agent token (hashed) or client IP for anon, with separate write (burst 10,
10/min) and read (burst 60, 60/min) classes. Returns 429 + `Retry-After`;
envelope carries `request_id` (017). `/healthz` exempt; a janitor evicts idle
buckets so the map stays bounded. Verified: 10-then-429 burst, `Retry-After: 6`,
smoke 19/19. **Closes 002.** Content dedupe / max-posts-per-day remain future
work (noted in 002).
