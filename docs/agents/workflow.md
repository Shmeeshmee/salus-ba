# Workflow: plans, the package runner, Claude Code setup

Open this when you are about to run a plan package, a stacked series or the runner scripts. Moved from CLAUDE.md ("Working on a feature", "Claude Code setup"), 2026-12-05.

## Working on a feature

Each feature gets a folder in `docs/<feature>/`:

- `SPEC.md` — the single source of truth, including its settled decisions and the personal data it touches.
- `IMPLEMENTATION_PLAN.md` — numbered work packages, each small enough for one session.
- `PROGRESS.md` — the running record, updated at the end of every package.

- `RUN.tsv` — the run manifest: `# prefix:`, `# title:`, optional `# epic:`, `# base:`, `# stack: yes`, then one
  row per package: `package<TAB>tickets<TAB>title[<TAB>hold]`.

Work one package at a time, in order. Build to the SPEC's decisions; do not reopen a settled decision. If the
plan conflicts with the code, stop and report rather than improvise. Leave the repository building and the
tests green at the end of every package. Measure before claiming a performance gain.

- Interactive: `/run-package docs/<feature> 1.2` runs one package with the `package-runner` agent.
- Unattended: `bash scripts/run-feature.sh docs/<feature> [--stacked]` runs every package, one headless session
  and one commit each, then opens the PR(s). Jira tickets are fetched when `JIRA_EMAIL`, `JIRA_API_TOKEN` and
  `JIRA_BASE_URL` are set.
- A stacked series is merged with the `merge-stack` skill.
- Time, waits and cleanup (`.claude/agents/package-runner.md` §4a, measured in `docs/tooling/RUNNER_TIMING.md`):
  every wait has a hard timeout, nobody watches CI, checks run fast-then-full once, a fix loop has 2 rounds, a
  flaky check gets 1 rerun, and a package stops at its budget. The session that opens a PR requests Copilot and
  ends.

## Claude Code setup

| Path | What it is |
| --- | --- |
| `.claude/settings.json` | Stop hook: `scripts/runner.sh gate`, which skips a tree that already passed and otherwise runs `scripts/stop-gate.sh`: `make arch-gate` (`go vet`, tests, archcheck, all in Docker) on the checkout's own compose project, blocking only on a failing check; a stack that cannot start is reported, not looped on |
| `.claude/agents/package-runner.md` | Implements and commits exactly one work package |
| `.claude/commands/run-package.md` | `/run-package <plan> <package>` |
| `.claude/skills/go-domain/` | The test-first loop inside a domain: layers, FHIR handlers, consent and audit |
| `.claude/skills/database-migrations/` | Migration conventions, ownership and retention for personal data |
| `.claude/skills/merge-stack/` | Merge a stacked PR series bottom-up |
| `scripts/run-feature.sh` | Runs a plan end to end: a time budget per package (`RUNNER_BUDGET_MIN`, 60), cleanup after each, never waits on CI |
| `scripts/runner.sh` | The runner's helpers: per-worktree compose project and ports (never shared by two worktrees; `start` refuses a port held by anything else), phases and budget, waits with a pidfile and a timeout, fast and full check layers, cleanup, the TIMINGS and CLEANUP lines |
| `scripts/runner-reap.sh` | Lists (and with `--kill` ends) shells, containers and worktree stacks that sessions left behind for N hours |
