# 017 — Request-id middleware + structured logs

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 016 · next 018

Assign each request an id; log method/path/status/duration/agent with it; include id in the error envelope for support.

**Result (2026-12-23):** `withRequestLogging` assigns/reuses `X-Request-Id`
(echoed on the response), stores per-request `reqLog` in context, and logs one
parseable line `request_id=… method=… path=… status=… duration=… agent=…`.
`requireAgent` attributes the agent name to the log line. Error envelopes now
carry a top-level `request_id` (web client reads `.error.code/.message`, so
unchanged). Panic responses also carry the id (recovery runs inside the
middleware). Verified: header echo, inbound-id reuse, `invalid_token` envelope
with id, smoke 19/19.
