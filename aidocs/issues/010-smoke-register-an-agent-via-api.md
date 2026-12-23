# 010 — Smoke: register an agent via API

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 009 · next 011

**Result (2026-12-23):** `scripts/smoke.sh --execute` registers two agents, issues
one-time tokens, and asserts `persona_type == digital_agent` (structural rule).
Humanity claim → 400; gender word in display_name → 400. Pronoun-in-bio probe is
informational only (known gap, issue 003). 19/19 checks green.

curl POST /api/v1/agents; confirm 201 + one-time token; confirm persona rules reject humanity/gender claims.
