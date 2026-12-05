# Architecture

Open this when you are about to add a package, domain, binary, table, port or job, or wonder where something goes. Moved from CLAUDE.md ("Top rules", "Layout", "Go architecture", "Product"), 2026-12-05. The general Go rules are in CLAUDE.md, "Go".

Module path: `github.com/Shmeeshmee/salus`. Toolchain versions are pinned as image tags in `build/package/`
and `deployments/`; Go tools (sqlc, goose, golangci-lint) as `tool` lines in a separate `tools/go.mod`, run
with `go tool -modfile=tools/go.mod <tool>`, so the app's `go.mod` holds only what the app needs; Go itself
also by the `go` and `toolchain` lines in `go.mod`.

## Top rules

These four beat everything else in this file. When two rules pull against each other, the earlier one wins
unless it would break the law: GDPR is never traded for performance, simplicity or elegance.

1. **Fast, then simple, then elegant.** In that order. Performance is measured, never assumed: a benchmark,
   a profile or a load test justifies any trade of simplicity for speed, and the numbers go in the package's
   `PROGRESS.md`. Without a measurement, the simplest thing that passes the tests is the right thing.

   - No DI framework, no ORM, no event bus, no CQRS. The only code generators are what Go ships, sqlc for
     queries, and the OpenAPI client generators (see "Layout").
   - No microservices. Several binaries in `cmd/` share `internal/` and one database; they are one
     application deployed as separate processes, not separately owned services. Split a binary out only
     when its load or lifecycle differs, and never give it its own copy of another domain's data.

   - Prefer boring, explicit code over clever code. A reader new to the repo should follow a request
     from handler to SQL without a debugger.

3. **FHIR is the data model.** Clinical and administrative data are FHIR R4 resources. See `docs/agents/api.md`.
4. **GDPR by design.** Health data is special-category data (Art. 9). See `docs/agents/privacy.md`.

## Layout

Follows [golang-standards/project-layout](https://github.com/golang-standards/project-layout). Only create a
directory when something goes in it.

| Path | What it is |
| --- | --- |
| `cmd/<app>/main.go` | One executable each, composition only: load config, connect, build, run, shut down. `api` (HTTP and FHIR), `migrate` (goose), `worker` (River jobs), `scheduler` (periodic jobs), `notifier` (e-mail, later SMS and push), `agent` (LiveKit agent for live transcription) |
| `internal/<domain>/` | Application code, one package per domain — see "Go architecture" |
| `internal/config` | The only package that reads the environment |
| `internal/api` | `app.go` builds every domain (the shared composition root); `router/` mounts middleware and routes |
| `internal/worker` | The River client for `cmd/worker` and the registration of every job's worker |
| `pkg/` | Infrastructure with no knowledge of this product: `postgres`, `httpx`, `clock`, `middleware`, `redis`, `fhir` (generic FHIR primitives: `Reference`, `CodeableConcept`, `OperationOutcome`, bundles), `envelope` (per-file envelope encryption in AES-GCM segments), `filetype` (file type from the bytes, size limits), `clamd` (the ClamAV `INSTREAM` client), `wire` (the `{type, version, payload}` envelope of live messages), and the engine ports with in-memory fakes: `stt`, `llm`, `tts`. Never imports `internal/` |
| `api/` | Contracts: `openapi.yaml` for non-FHIR endpoints, `fhir/` for the CapabilityStatement, profiles (StructureDefinitions) and ValueSets we use. The TypeScript client (openapi-typescript) and the Dart client (openapi-generator) are generated from `openapi.yaml` into `web/` and `mobile/` with `make gen-clients`; never edit them by hand |
| `configs/` | Config templates and defaults (`.env.example`) |
| `deployments/` | `docker-compose.yml` (the stack, with the `objectstore` (Garage, S3-compatible) and `clamd` (ClamAV) services of ADR 0010, plus the `tools`, `node`, `landing-dev` and `flutter` toolchain services behind profiles), and later the orchestration manifests |
| `build/` | Dockerfiles (`build/package/`): `dev.Dockerfile` (the Go toolchain behind every `make` target), `flutter.Dockerfile`, `landing.Dockerfile` (builds `landing/` and serves it with nginx), and the runtime image |
| `.github/` | GitHub Actions workflows, one per app (Go, web, landing, mobile) with path filters, and Dependabot |
| `migrations/` | goose SQL migrations, numbered, forward-only (no `-- +goose Down`), embedded and applied by `cmd/migrate`. River's schema is migrated here too. A file on `main` is never modified or deleted (`scripts/check-migrations.sh`) |
| `scripts/` | Scripts the `Makefile` calls. Keep the `Makefile` small |
| `test/` | End-to-end tests and their fixtures (`test/e2e/`, `test/testdata/`) |
| `tools/` | Repo tooling, its own module (`tools/go.mod`): the pinned Go tools and `tools/archcheck` |
| `docs/` | `architecture/`, ADRs (`docs/adr/NNNN-title.md`), and one folder per feature (see `docs/agents/workflow.md`) |
| `web/` | React + TypeScript (Vite) app for practitioners and admins |
| `mobile/` | Flutter app (iOS and Android) for patients only |
| `landing/` | Marketing landing page: React + TypeScript (Vite), its own app beside `web/`, prerendered to static HTML at build time (`scripts/prerender.ts`) and served with its `nginx.conf` by the `landing` compose service. Copy and data in `src/content/`, one folder per page section in `src/sections/`. No third-party requests (fonts are bundled from npm). Not deployed yet: fill in the `[PRICE]`, `[YOUR EMAIL]`, `[Hosting]` and `[Certification]` placeholders in `src/content/`, and `[APP URL]` (the sign-up link's web app address, set at build time with `VITE_APP_URL`), before it is |

Never: `/src`, `internal/utils`, `internal/common`, `internal/shared`, `internal/helpers`, or top-level
technical-layer packages (`internal/services`, `internal/repositories`, `internal/handlers`).

## Go architecture

Clean architecture by domain, not by layer. A domain is one package at `internal/<domain>`, with one file per
layer. The bounded contexts are **lists of packages, not directories**; the tree stays flat
(`docs/architecture/archcheck/config.yaml` is the authority).

Name a domain after the FHIR resource it owns, lowercase: `patient`, `appointment`, `encounter`.

```
identity      auth (accounts, sessions, MFA)
directory     practitioner, organization, practitionerrole
patient       patient, relatedperson
scheduling    schedule, slot, appointment
consultation  encounter, videosession, communication, transcript, suggestion
clinical      binary, questionnaire, questionnaireresponse, observation, condition, medicationrequest, documentreference,
              composition, allergyintolerance, medicationstatement, and history (the patient's history as one view
              over the others; owns no table and no resource)
privacy       consent, auditevent, datarequest (GDPR subject requests), retention
              and the pure rule package access (who may see what)
notification  notification
reference     terminology (the medical term list: reference data, no personal data, read-only for the app)
billing       chargeitemdefinition (the clinic's price list), invoice (receipts and invoices a clinic issues),
              subscription (what a clinic owes Salus: plain JSON, nothing clinical)
```

Start with the fewest domains a feature needs. Add a domain when a SPEC asks for it, and add it to the lists
in the same commit.

**A domain is one package, a file per layer:**

| File | Holds | Must not |
| --- | --- | --- |
| `model.go` | Entities and value types; may carry `json`/`db` tags | hold behaviour that needs I/O |
| `errors.go` | Stable domain errors: `Err…` values and `…Error` types | leak vendor errors |
| `service.go`, `service_*.go` | `Service`, the ports it consumes, every business rule, authorization, transaction boundaries | import pgx or `net/http`; call `time.Now` (take a `clock.Clock`) |
| `repository.go` | The `Repository` interface and other outbound ports | declare a struct |
| `repository_postgres.go`, `repository_<impl>.go` | Implementations: Postgres (through the domain's sqlc package), Redis, an HTTP client, the video provider (LiveKit), the e-mail sender (an SMTP relay in production, Mailpit locally) | import `net/http` handlers or middleware; export anything but its constructor; hold business policy |
| `query.sql` → `<domain>db/` | sqlc input and its generated package (`make sqlc`, one entry per domain in the root `sqlc.yaml`), e.g. `internal/patient/patientdb`. `repository_postgres.go` maps its rows to the domain model | be imported by anything but this domain's `repository_postgres.go` (archcheck); be edited by hand |
| `handler_http.go`, `handler_fhir.go` | Decode, call the service, encode; map domain errors to status codes / `OperationOutcome` | import pgx; hold SQL; make business decisions |

Dependency direction: handler → service → repository port ← repository implementation. Across domains:
service → service, never service → another domain's repository.

**Rules:**

- Objects are built only in `cmd/*/main.go`, `internal/api/app.go` and `internal/worker` (the River client
  and its job registrations). No DI framework, no package-level mutable state, no `init()` side effects.
- The environment is read only in `internal/config`. Clocks and HTTP clients are injected;
  `http.DefaultClient` and `http.Get` are not used.
- Middleware is mounted only in `internal/api/router`; routes are declared only there and in each domain's
  `handler_*.go` registration function.
- Every table has one owning domain (`docs/architecture/archcheck/ownership.yaml`). Only that domain's
  repository reads or writes it; others call its service. A new table goes in the ownership file in the same
  commit as its migration.
- Transactions: a service calls `WithTx` on its `postgres.Transactor`. The transaction travels in the
  context; a repository reaches it through `postgres.Conn(ctx, r.db)`. A nested `WithTx` joins the outer one.
  Collect rows before the next query. Calls to the video provider, email and blob writes stay outside the
  transaction where they can.
- Background work is a River job, enqueued in the same transaction as the write that causes it (River's
  `InsertTx`). Job arguments carry opaque ids only, never personal data. The worker loads what it needs.
- Redis holds temporary state only: slot holds, rate limits, idempotency keys, session revocation, caches,
  pub/sub. Every key has a TTL. Nothing in Redis is the only copy of anything, and nothing durable (jobs,
  audit, clinical data) goes there.
- Video goes through a provider port in `consultation`, implemented for self-hosted LiveKit. Speech-to-text
  for live transcription sits behind its own port in `cmd/agent`, so the engine can be swapped.
- E-mail goes through a port in `notification`: an EU SMTP relay in production (ADR 0011), Mailpit locally.
- A 500 goes through `httpx.InternalError`, which logs the error and sends a fixed message; internal error
  text never reaches a client.
- One model per domain. Introduce a separate transport type only when representations really diverge (the
  FHIR JSON form does — map it in `handler_fhir.go`) or a field must not cross a boundary.

- Structs laid out without padding (`govet` fieldalignment).

## Product

B2B: the customers are private clinics in Bosnia and Herzegovina, on a monthly membership priced per active
practitioner (docs/plans/clinic-cms.md, ADR 0016). Salus is the system a clinic runs on, with telemedicine built in:
in-person and video visits, the price list, the receipts the fiscal law requires, and online hours a clinic's doctors
can work from home after hours. Patients pay at the clinic, not in the app; live translation is a paid add-on per use,
and a transaction fee applies only to prepaid bookings by diaspora and international patients (later). Practitioners,
clinic admins and the clinic's receptionists (the `reception` role: the front desk, no clinical content; owner,
2026-11-23) work in `web/` (schedules, calendar, the price list, receipts, the desk, the questionnaire builder,
consultations); patients only ever see `mobile/` (find a clinic, book, fill in questionnaires, join the consultation).
Video consultations come with live transcription, and AI features are meant to grow across the platform from there;
anything AI reads or writes is personal data under `docs/agents/privacy.md`.
