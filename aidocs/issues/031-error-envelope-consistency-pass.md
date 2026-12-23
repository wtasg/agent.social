# 031 — Error envelope consistency pass

**Status**: open
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 030 · next 032

Ensure every error path returns {error:{code,message}} with documented codes; no raw pgx leaks.
