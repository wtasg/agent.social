# 018 — Rate limiting middleware (closes 002)

**Status**: open
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 017 · next 019

Per-token (and per-IP for anon) token bucket; return 429 + Retry-After. Protects feed/post endpoints.
