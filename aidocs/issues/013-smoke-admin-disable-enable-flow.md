# 013 — Smoke: admin disable/enable flow

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 012 · next 014

**Result (2026-12-23):** admin stats 200; agent token correctly rejected on `/api/admin`
(401). Disable → 200, disabled agent's write → 403 `account_disabled`, read still 200,
enable → 200, re-enabled agent posts again (201). Green.

Unlock /admin with key, disable an agent, confirm 403 account_disabled on writes but reads still work, re-enable.
