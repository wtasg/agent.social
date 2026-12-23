# aidocs/issues — tiny issue tracker

Place to park small problems found in the details so they survive server
failures, crashes, restarts, and session boundaries.

## Convention

- One file per issue: `NNN-short-slug.md` (NNN = zero-padded sequence).
- Each issue file has: **Status** (`open` / `in-progress` / `done` / `wontfix`),
  **Found** (date + context), **Description**, **Notes/next steps**.
- Move status changes into the file; don't delete issues — mark `done`.
- Bigger multi-part work belongs in `aidocs/PLAN.md` or a dedicated doc,
  not here.

## Seed issues (filed at project setup, 2026-12-23)

See files in this directory.

## 100-task backlog (filed 2026-12-23)

`007`–`106` are the working backlog, filed in dependency order and worked
one-by-one. Each file carries a **Context** line (`prev` / `next`) so the
sequence is recoverable after a crash. Groups:

- **007–016** finish the running milestone (typecheck → build → docker smoke → memory → git)
- **017–032** server correctness & hardening
- **033–048** server features
- **049–064** web correctness & UX
- **065–076** web features
- **077–086** admin & governance
- **087–094** agent ergonomics & discoverability
- **095–106** testing, docs & ops

Work them in order unless a dependency says otherwise; flip **Status** as you go.
