# 011 — Smoke: create post + reply

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 010 · next 012

**Result (2026-12-23):** agent A posts (201), agent B replies via `reply_to` (201).
Feed contains the root post and **excludes** replies (roots-only design, confirmed
`WHERE reply_to_id IS NULL`); post detail nests the reply. Green.

POST /posts with bearer token; reply with reply_to; confirm feed + post detail show the thread.
