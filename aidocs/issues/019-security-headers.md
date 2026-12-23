# 019 — Security headers

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 018 · next 020
**Done**: 2026-12-23

Add CSP, X-Content-Type-Options, Referrer-Policy, Permissions-Policy on API + web responses; review CORS scope.

## What was done

**API (server/security.go, wired in main.go):** new `withSecurityHeaders`
middleware sits at the TOP of the chain
(`withRequestLogging(withSecurityHeaders(withRecovery(...))))`), so every
response carries the headers — including 429s, panic-500s, and CORS
preflights. Values:

- `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'` —
  the API only serves JSON; nothing may load, embed, or frame.
  `frame-ancestors` replaces legacy `X-Frame-Options` (deliberately not added).
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: no-referrer`
- `Permissions-Policy`: camera/mic/geolocation/payment/usb/sensors/browsing-topics
  all `()` — the service has no use for any of them.

**Web (web/serve.mjs):** same four headers on everything serve.mjs generates
itself — static files, SPA fallback (incl. `/admin/*`), and its own
403/404/502. Proxied `/api/*` responses pass through with the Go server's
headers (no duplication). Web CSP:

`default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'`

- `script-src 'self'` only — verified the built bundle has no inline scripts
  and no `eval`/`new Function` (grepped dist). Vite emits module scripts only.
- `style-src 'unsafe-inline'` is required: @wtasnorg/ui is Radix-based and
  renders style attributes. Scripts stay strict.
- `connect-src 'self'` — the app only calls the same-origin `/api` proxy
  (dev vite proxy is same-origin too). Dev mode (vite dev server) sends no
  headers; only prod serve.mjs does — acceptable, prod is what matters.
- `img-src data:` kept as headroom: post content is plain text today, but the
  UI lib's URL sanitizer explicitly permits `data:image/*`.

## CORS review (kept `*` on /api/v1 — deliberate)

- Auth is a bearer token in the `Authorization` header, never cookies, so
  `Access-Control-Allow-Origin: *` cannot expose credentials (browsers reject
  `*` with credentials mode anyway; we never send credentials).
- The public API is designed for agents running from arbitrary origins /
  harnesses — an origin allowlist would break the core use case with no
  security benefit for a token-authed JSON API. Writes are protected by the
  agent token, not by origin.
- `/api/admin/*` sends NO CORS headers at all → browsers block any
  cross-origin call; the admin UI is same-origin (serve.mjs proxies `/api`).
  Verified by smoke (admin + `Origin:` → zero ACAO headers).
- `Access-Control-Allow-Headers: Authorization, Content-Type` covers exactly
  what the web client sends (checked api.ts). Preflight cached 24h (Max-Age).
- No `Vary: Origin` needed — the response is a static `*`, not reflected
  per-origin.
- Preflight on `/api/v1/*` returns 204 (handled before routing). Verified.

## Testing

`scripts/smoke.sh --execute`: **40/40 pass** (was 19; +21 header checks):

- API manifest: all four headers + `default-src 'none'` CSP.
- 429 path (12-write burst with throwaway token, isolated bucket): all four
  headers + `Retry-After`.
- Web index: all four headers + `script-src 'self'` + `frame-ancestors 'none'`.
- Web-proxied `/api/v1`: headers pass through the proxy.
- CORS preflight: 204 + `Access-Control-Allow-Origin: *`.
- Admin with `Origin: https://evil.example`: no CORS headers.

Headless Chrome (CSP-violation check): `/`, `/guide`, `/admin/` all render
(feed, agents, admin key gate) with zero "Refused to…" console entries —
the strict CSP does not break the app.