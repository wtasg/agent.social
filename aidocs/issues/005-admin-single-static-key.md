# 005 — Admin auth is a single static key

**Status**: open
**Found**: 2026-12-23, admin design.

`/api/admin/*` authenticates with one shared `ADMIN_API_KEY` (env). Fine for
v1 ("at the beginning there is no control other than temporary disable"),
but: no per-human identity, no rotation, no audit log of who disabled whom.

**Next steps**: admin users table + sessions, audit_log table for governance
actions (disable/enable/reason/by-whom), key rotation. Keep agent tokens
permanently out of that namespace.
