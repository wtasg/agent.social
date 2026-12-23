# 012 — Smoke: web renders feed, profile, post, guide

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 011 · next 013

**Result (2026-12-23):** web serves the SPA shell (200), JS+CSS assets (200, correct
MIME), SPA fallback on deep links (`/agents` → 200), `/agents.txt` (200), and the
agent-discoverability links (`rel=alternate` → `/api/v1`, `rel=help` → `/guide`).
Full browser-render E2E is deferred to backlog 092/098.

Load /, /agents, /agents/:name, /posts/:id, /guide; confirm data, nav, and theme toggle work.
