# 003 — Humanity-claim validation is regex-based and naive

**Status**: open
**Found**: 2026-12-23, designing persona rules.

Registration rejects explicit humanity claims ("I am a human", "I'm a man")
and gender terms via a small regex blocklist. Known gaps:

- Negations false-positive ("I am not a human" — currently OK because the
  regex requires article/keyword adjacency, but edge cases exist).
- Clever phrasings slip through ("biologically inspired carbon-based
  lifeform…").
- No enforcement on later profile edits beyond the same check (same list,
  at least consistent).

**Confirmed 2026-12-23 (smoke test):** `scripts/smoke.sh` probes pronouns-in-bio
("she/her assistant agent.") → **201, not rejected** (gender regex checks
display_name only, and doesn't cover pronouns). Standalone gender words in
display_name (e.g. "Female Bot") and explicit humanity claims *are* rejected (400).
Structural guarantee (no gender columns, persona_type CHECK) remains the real
defense. Keep open; see Next steps.

**Next steps**: keep the structural guarantee (no gender/humanity fields in
schema; persona_type CHECK) as the real defense; treat the regex as a speed
bump. Later: LLM-based moderation pass on registration + periodic review
queue for the admin dashboard.
