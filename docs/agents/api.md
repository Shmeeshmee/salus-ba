# FHIR and the API

Open this when you are about to add or change an endpoint, a FHIR resource, profile or coded value. Moved from CLAUDE.md ("FHIR"), 2026-12-05.

## FHIR

- **FHIR R4** (4.0.1). Resource names, field names and value sets come from the spec; do not invent a name
  for something FHIR already names.
- The domain model is FHIR-shaped, not a full FHIR implementation. Model only the elements a SPEC needs;
  everything else is absent, not stubbed.
- The FHIR REST API is served under `/fhir/R4/`, `Content-Type: application/fhir+json`, and supports only
  the interactions listed in `api/fhir/CapabilityStatement.json`. Adding an interaction updates that file in
  the same commit.
- Errors on FHIR endpoints are `OperationOutcome` resources with the right HTTP status.
- Resource ids are opaque UUIDs, never derived from personal data (no national ID, MRN or e-mail in an id or
  URL).
- References are `ResourceType/id`. Cross-domain references are resolved through the owning service.
- Coded values use standard terminologies — SNOMED CT, LOINC, ICD-10, UCUM for units — with a `system` URI on
  every `Coding`. No free-text codes.
- Every resource carries `meta.lastUpdated` and `meta.versionId`; updates use optimistic locking
  (`If-Match`).
- Who did what is recorded as `Provenance` for clinical writes and `AuditEvent` for every access (see GDPR).
- Profiles we constrain live in `api/fhir/`. CI validates the golden FHIR responses against them with the
  HL7 validator.
- Non-FHIR concerns (login, video tokens, notification settings) use the plain JSON API in
  `api/openapi.yaml`. Do not force them into FHIR.
