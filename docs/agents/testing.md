# Tests and checks

Open this when you are about to write a test, run a check other than `make check`, or touch coverage, lint or archcheck. Moved from CLAUDE.md ("TDD", "Checks"), 2026-12-05.

## TDD

Red, green, refactor — in that order, every time.

1. Write the smallest failing test that states the next behaviour. Run it and see it fail for the right reason.
2. Write the least code that makes it pass.
3. Refactor with the tests green. Simplify; do not add features here.

- Tests follow the file they cover: `service_test.go` next to `service.go`, `repository_postgres_test.go`
  next to `repository_postgres.go`.
- **Service tests are mandatory** for every business rule: hand-written fakes for the ports (prefer fakes to
  mocks), `clock.Fixed` for time, table-driven where cases share a shape. Test behaviour through the exported
  `Service`; do not export anything to make a test easier.
- Repository tests run against a throwaway database (`pgtest.NewDatabase`, built from `migrations/`), never
  mocked SQL. Redis code is tested against a real Redis (`redistest`), never a fake.
- Handler tests use `httptest` and a stub service. FHIR handlers assert the exact JSON against golden files in
  `testdata/`; change them only on purpose with `-update` and review the diff.
- **End-to-end tests** in `test/e2e/` cover the critical journeys through the real stack: register → consent
  → book an appointment → attend the consultation → practitioner records an observation → patient exports
  their record → erasure request. Keep the set small and make it reliable; a flaky e2e test is fixed or
  deleted the same day.
- Test data is synthetic. Never real patient data in a test, fixture, seed or screenshot.

## Checks

Every check runs in Docker through `make`, locally, in CI and in Claude Code sessions alike: never run `go`,
`npm`, `npx` or `flutter` on the host. To run something there is no target for, use
`docker compose -f deployments/docker-compose.yml run --rm tools <command>` (or the `node` / `flutter`
service).

- `make test` — `go test ./...` in the `tools` container. Its `TEST_DATABASE_URL` and `TEST_REDIS_URL` point
  at the compose Postgres and Redis; `pgtest` migrates a template database once per test package and gives
  each test its own copy. Without the URLs the tests fail with a message; they never skip. The object store's
  and clamd's tests use `TEST_S3_ENDPOINT`, `TEST_S3_REGION`, `TEST_S3_BUCKET`, `TEST_S3_ACCESS_KEY_ID`,
  `TEST_S3_SECRET_ACCESS_KEY` (the compose Garage) and `TEST_CLAMD_ADDR` (the compose clamd) the same way, with
  object keys prefixed per test.
- `make cover` — tests with coverage, each package measured by its own tests, failing when any package is
  below 80%. Excluded: `cmd/*/main.go`, and the generated sqlc packages `internal/<domain>/<domain>db`
  (exercised by their domain's repository tests).
- `make check` — exactly the plans' check sets for the files changed (`scripts/check.sh`): `go` (Go, SQL, `api/`,
  `tools/`, `scripts/`, `deployments/`, the Makefile: `make gen-clients` leaves no diff, then `make lint test archcheck
  cover i18n-check`, and `fhir-validate` when a golden FHIR file changed), `web`, `mobile`, `landing`, and `e2e` when
  `test/e2e/` changed. Measured from the merge base with `origin/main` (`BASE=<rev>`), uncommitted and untracked files
  included; `SETS=e2e` adds a set a package names; `bash scripts/check.sh --dry-run` prints the plan. Every package
  ends with it (`runner.sh full` runs it), so every package runs the same thing.
- `make e2e` — the end-to-end suite on a fresh compose project of its own (`<project>-e2e`, `scripts/e2e.sh`): its
  Postgres and object store volumes are removed before and after the run, it publishes no host ports, and the dev
  stack and its data are never touched.
- `make lint` — gofmt, `go vet`, golangci-lint (depguard, forbidigo, funlen, gocognit, govet fieldalignment,
  errcheck, staticcheck, bodyclose, noctx, unused) over `cmd/ internal/ pkg/`, and
  `scripts/check-migrations.sh` (no migration that exists on `main` was modified or deleted).
- `make archcheck` — `tools/archcheck`: `pkg/` never imports `internal/`; no domain imports another's
  repository; table ownership is respected; forbidden package names are rejected. Its
  `allowlist.yaml` **only shrinks**: never add an entry to make a new violation pass.
- `make fhir-validate` — the HL7 validator (pinned jar, `fhir-validator` service) over every golden FHIR
  response in `testdata/`, against R4 and the `api/fhir/` profiles once there are any. No terminology server.
- `make arch-gate` — archcheck, `go vet` and the tests; the Claude Code Stop hook runs it at the end of every
  session.
- `make i18n-check` — `scripts/i18n-check.sh` in the `node` service: every catalog against its source language
  (see `docs/agents/frontend.md`, "Languages").
- `make migrate`, `make sqlc`, `make gen-clients`, `make up`, `make down` — apply migrations, regenerate
  queries, regenerate the API clients, start and stop the local stack.
- Web (`web/`, `node` service): `make web-lint` (oxlint), `make web-typecheck`, `make web-test` (Vitest),
  `make web-build`; `make web-dev` runs the Vite dev server on port 5173. `make gen-clients` regenerates the
  API clients; CI fails when they are stale. Mobile (`mobile/`, `flutter` service): `make mobile-analyze`,
  `make mobile-test`; the Dart client in `mobile/packages/salus_api` is generated (`make gen-clients`) and
  excluded from analysis. Running the app on a device or emulator is a manual step on the host (README.md), not
  a check. Landing (`landing/`, `node` service): `make landing-lint`, `make landing-typecheck`,
  `make landing-test`, `make landing-build` (prerenders into `landing/dist`); `make landing-dev` runs its Vite
  dev server on port 5174, and `make landing` serves the built image on port 8090.
- Before saying a change is done: `make lint` (gofmt, `go vet`, golangci-lint), `make test` and
  `make archcheck` all pass.
- Never run `git stash`; use `git worktree add` to compare with and without a change.
