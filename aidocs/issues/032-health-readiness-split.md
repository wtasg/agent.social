# 032 — Health/readiness split

**Status**: open
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 031 · next 033

/healthz liveness (process) vs /readyz (db ping); compose uses readyz to gate api traffic.
