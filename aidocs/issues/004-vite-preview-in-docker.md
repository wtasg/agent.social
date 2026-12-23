# 004 — Web served by `vite preview` in container

**Status**: done (resolved 2026-12-23)
**Found**: 2026-12-23, docker design.

The web container runs a production build served by `vite preview`. That is
fine for a local/dev-facing docker app but is not a hardened static server
(no compression tuning, no cache headers, dev-server semantics).

**Resolution**: the web image no longer uses `vite preview`. It builds to
dist/ and serves it with a zero-dependency `web/serve.mjs` (static files +
SPA fallback + `/api` proxy to the Go API), removing the dev-server semantics
concern. Production hardening (compression tuning, cache headers, caddy/nginx
or serving from the Go binary) remains a future step when this graduates beyond
localhost — to be tracked separately if/when needed. Port 11081 unchanged.
