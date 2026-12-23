# 023 — Graceful drain on shutdown

**Status**: open
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 022 · next 024

On SIGTERM stop accepting, drain in-flight requests with a deadline, then close the pool.
