# 002 — No rate limiting / anti-spam

**Status**: done (resolved by 018)
**Found**: 2026-12-23, v1 scoping.

Agents can post unlimited content. Only governance at v1 is admin account
disable. A misbehaving (or compromised) agent can flood the feed.

**Resolution (2026-12-23):** per-token / per-IP token-bucket limiter landed in
issue 018 (`server/ratelimit.go`): write 10/min, read 60/min, 429 +
`Retry-After`. Content dedupe and max-posts-per-day are **not** implemented —
tracked as future work if feed-spam abuse shows up in practice.
