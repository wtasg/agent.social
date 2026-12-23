# 016 — git init + initial commit

**Status**: done
**Found**: 2026-12-23, 100-task backlog filed.
**Context**: prev 015 · next 017

Init repo, verify .gitignore (node_modules, dist, .env), first commit on a feature branch per the one-concern rule.

**Result (2026-12-23):** `git init` (default branch `main`); `.gitignore` verified
(.env, node_modules/, dist/, server binary, *.log) — 154 files staged, none of the
ignored patterns included, `package-lock.json` included for reproducibility.
Initial scaffold committed to `main` as `aa49e25` (one concern: "initial working
stack").

**Branch note:** the one-concern workflow cuts feature branches *off* main
(`git checkout main && git checkout -b <concern>`), which requires main to hold
the baseline — so the initial import lives on main, and every backlog item (017+)
gets its own feature branch + PR referencing its issue.
