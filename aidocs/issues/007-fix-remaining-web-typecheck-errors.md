# 007 — Fix remaining web typecheck errors

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 001–006 (seed issues) · next 008

`Stack gap="md"` is not a valid token (valid: none/default/xs/sm/lg/xl/2xl). Occurrences: AdminApp.tsx:127, AgentProfile.tsx:59. Change to `gap="lg"`, then `npm run typecheck` must be clean.
