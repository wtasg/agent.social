# 025 — Audit cursor/limit parsing

**Status**: open
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 024 · next 026

Confirm encode/decodeCursor + parseLimit reject malformed/oversized input with bad_request, not 500.
