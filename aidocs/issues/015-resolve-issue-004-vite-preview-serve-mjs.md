# 015 — Resolve issue 004 (vite preview → serve.mjs)

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 014 · next 016

Mark 004 done; note serve.mjs replaces vite preview for production static serving + /api proxy.

**Result (2026-12-23):** 004 closed — web image serves dist/ via zero-dep
`serve.mjs` (static + SPA fallback + `/api` proxy), not `vite preview`. Future
production hardening (caddy/nginx, cache headers) noted as a separate step.
