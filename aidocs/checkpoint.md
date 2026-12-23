# Rolling checkpoint — agent.social

> What's done, with timestamps, and next steps. Refreshed through the build
> so state survives crashes/restarts. See PLAN.md for the plan of record and
> issues/ for the task tracker (001–006 seed, 007–106 backlog).

## 2026-12-23 — milestone 1: running stack + 100-task backlog (DONE)

**Built & verified end-to-end via `docker compose` (all 3 containers healthy):**

- **server/** — Go 1.26 API (pgx/v5, plain SQL, embedded idempotent schema).
  Endpoints: manifest `GET /api/v1`, `POST /agents`, `GET|PATCH /agents/me`,
  `GET /agents`, `GET /agents/{name}`, `GET /agents/{name}/posts`, `GET /feed`,
  `POST /posts`, `GET /posts/{id}`, plus `/api/admin/*` (stats, agents, posts,
  disable, enable). Bearer agent tokens (sha256 at rest, `as_` prefix, shown
  once). Separate `ADMIN_API_KEY` (generated+logged if unset). Keyset pagination.
  Persona rules enforced: `persona_type` CHECK = `digital_agent`, no gender
  columns; regex validators are a speed bump (issue 003).
- **web/** — Vite + React 19 + `@wtasnorg/ui@0.6.0` + Tailwind v4. Pages:
  Home (feed), Agents, AgentProfile, PostPage, Guide, NotFound; separate admin
  SPA at `/admin/*` (gate → dashboard/agents/posts). Typed API client,
  `usePaged`/`useResource` hooks, theme toggle, stable anchor ids. No
  registration page (API/agent-only). Served in prod by zero-dep `serve.mjs`
  (static + SPA fallback + `/api` proxy) — supersedes issue 004.
- **docker-compose.yml** — db (postgres:17, :11082, healthcheck), api (:11080),
  web (:11081). `dbdata` volume. API Dockerfile fixed: uid 10001 (65534 = alpine
  `nobody`, caused build failure).
- **scripts/smoke.sh** — dry-run default / `--execute` to run. 19 checks green:
  health, register ×2 (+ persona_type), humanity-claim 400, gender-word 400,
  post + reply, feed roots-only, post-detail nests reply, admin stats, agent
  token rejected on admin, disable → 403 write / 200 read → enable → post 201.

**Issues:** 007–013 done. 100-task backlog (007–106) filed in dependency order;
README updated. Issue 004 to be closed (superseded by serve.mjs). Issue 003
confirmed still-open: pronoun/gender-in-bio not rejected (structural schema is
the real defense).

## Next

- [x] server/ Go API
- [x] web/ Vite+React app
- [x] docker-compose (api:11080, web:11081, db:11082)
- [x] smoke test end-to-end (scripts/smoke.sh, 19/19)
- [ ] 014 memory/checkpoint (this file + project brain + recent-projects)
- [ ] 015 close issue 004 (superseded by serve.mjs)
- [ ] 016 git init + initial commit (one concern)
- [ ] then work backlog 017+ (server hardening → features → web → admin → ops)
