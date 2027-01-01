# Salus

Clinic system with telemedicine for private clinics in Bosnia and Herzegovina: booking, video consultations and the
clinical record as FHIR R4 resources. Go binaries, Postgres, Redis and an object store; React `web/` for staff,
Flutter `mobile/` for patients, `landing/`. One monorepo; the host needs only Docker and make.

## Commands

- Build and run locally: `make up` (builds and starts the stack, migrations first), `make down`; `make web-dev`.
- Before a commit: `make check` (the check sets for the files changed). Before saying a change is done: `make lint`,
  `make test` and `make archcheck` pass.
- Anything without a target: `docker compose -f deployments/docker-compose.yml run --rm tools <command>`.

## Go

- Simple first: the simplest thing that passes the tests. No abstraction without a second real use or a test
  seam that needs it; no interface with one implementation unless a test fakes it. No DI framework, no ORM. No
  dependency for what the standard library does in under ~50 lines. Delete unused code; build only what a SPEC
  asks for.
- Test first: no production code without a failing test that asks for it; a bug fix starts with a test that
  reproduces the bug. Tests sit next to the file they cover: services with hand-written fakes and a fixed clock,
  handlers with `httptest`, repositories against a real throwaway database, never mocked SQL. Never weaken, skip
  or delete a test to make the build pass.
- One package per domain, `internal/<domain>`, not per layer. A port is declared by the package that consumes
  it; if a sibling service already has a method of that shape, wire it in rather than writing an adapter.
- Objects are built only in the composition roots (`cmd/*/main.go` and the app file). No package-level mutable
  state, no `init()` side effects. Only `internal/config` reads the environment. Clocks and HTTP clients are
  injected: no `time.Now` in a service, no `http.DefaultClient`.
- Transactions: the service owns the boundary (`WithTx`); the transaction travels in the context; a nested
  `WithTx` joins the outer one. Collect rows before the next query. Provider calls, sends and file writes stay
  outside a transaction where they can.
- A 500 logs the error and sends a fixed message; internal error text never reaches a client.
- Functions under 80 lines, cognitive complexity under 30, files under about 400 lines. `gofmt` every file you
  touch.
- Logs carry ids, counts, statuses and timings, never personal or client content.

## TypeScript and Dart

- No hard-coded user-facing string: every one goes through the catalogs, in every language of its app in the same
  commit, as ICU MessageFormat. The API returns codes, never sentences.
- The API clients in `web/` and `mobile/packages/salus_api` are generated (`make gen-clients`); never edit them.

## Never

- Never trade GDPR for speed or simplicity: health data is special-category data. No personal data in a log,
  metric, error, panic, job argument or test; test data is synthetic. Production data never reaches a developer
  machine or staging.
- Never run `go`, `npm`, `npx`, `node` or `flutter` on the host.
- Never modify or delete a migration that is on `main`; never add an entry to archcheck's `allowlist.yaml`.
- Never run `git stash`; compare with `git worktree add` or `git diff`.

## Where to read more

| File | Open this when you are about to ... |
| --- | --- |
| `docs/agents/architecture.md` | add a package, domain, binary, table, port or job |
| `docs/agents/testing.md` | write a test, or run a check other than `make check` |
| `docs/agents/api.md` | add or change an endpoint or a FHIR resource |
| `docs/agents/privacy.md` | touch personal or health data, consent, audit or retention |
| `docs/agents/frontend.md` | change a screen, add copy, or add a language |
| `docs/agents/workflow.md` | run a plan package or the runner scripts |
