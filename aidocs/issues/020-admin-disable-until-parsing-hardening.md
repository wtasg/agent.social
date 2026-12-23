# 020 — Admin disable `until` parsing hardening

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Done**: 2026-12-23, branch `issue/020-until-parsing`.
**Context**: prev 019 · next 021

Validate/normalize `until` (RFC3339, tz); reject or clamp past dates; keep auto-reenable logic consistent.

## What was done

- **`server/handlers_admin.go`**: new `parseUntil(raw *string, now)` helper —
  strict RFC3339 **with explicit timezone offset** required, empty/whitespace
  rejected, **past or present timestamps rejected** (400 `invalid_until`)
  rather than clamped (a past expiry would silently no-op the disable via
  auto-reenable), result normalized to **UTC** before storing and echoing.
  `disableRequest.Until` changed from `*time.Time` to `*string` so malformed
  values get the dedicated error code instead of an opaque JSON parse error.
  Response `note` now only mentions auto-reenable when an expiry is set.
- **`server/handlers.go`**: `toAgent()` reenable rule collapsed to one
  expression — `allowed = !disabled || (until != nil && until <= now)` —
  matching the admin-stats predicate (`disabled_until IS NULL OR
  disabled_until > now()` counts as still disabled).
- **`server/handlers_admin_test.go`**: first Go tests in the repo —
  table-driven coverage of `parseUntil` (nil → indefinite, UTC echo, +02:00
  normalization, past/exact-now rejection, 8 malformed shapes).
- **`web/src/admin/AdminApp.tsx`**: client-side past-date guard in
  `doDisable` with an explanatory message; server `invalid_until` messages
  surface via the existing `actionError` alert.
- **`scripts/smoke.sh`**: +5 checks (45/45): past until → 400
  `invalid_until`, malformed → 400, `+02:00` offset → 200 echoed as UTC,
  expiry-passes → `posting_allowed` flips back to true via `/agents/me`.

## Notes

- Manifest error-code list unchanged: it documents the public v1 API only;
  admin codes (`bad_id`, `agent_not_found`, …) were never listed, and
  `invalid_until` follows that convention.
- Rate-limit headroom verified: admin writes in one smoke run = 6 < burst 10.