# GDPR and health data

Open this when you are about to touch personal or health data, consent, audit, retention, encryption or a third-party processor. Moved from CLAUDE.md ("GDPR and health data"), 2026-12-05.

## GDPR and health data

Health data is special-category data (GDPR Art. 9). Treat every patient field as sensitive.

- **Lawful basis and consent.** Processing rests on a recorded basis; where that is consent, it is an
  explicit, granular FHIR `Consent`, checked by the service before the data is used or shared, and revocable.
  Revocation takes effect immediately.
- **Data minimisation.** Collect and return only what the use case needs. A new personal-data field needs a
  line in its feature SPEC saying why.
- **Purpose limitation.** Data collected for care is not used for analytics, training or marketing without a
  separate basis.
- **Access control in the service.** Authorization decisions live in the service (`access` holds the pure
  rules): a practitioner sees a patient's data only through a care relationship or an active appointment.
  Break-glass access is allowed, flagged, and audited.
- **Audit every access.** Every read or write of a patient's data writes an `AuditEvent` (who, which resource,
  when, purpose) in the same transaction. Audit records are append-only.
- **Nothing sensitive in logs, metrics or traces.** A log line carries a request id, resource type, opaque
  ids, status and timings only: never names, contact details, birth dates, national IDs, clinical values,
  notes, message text or video metadata. The same holds for error messages and panics.
- **Encryption.** TLS everywhere, including inside the cluster. Postgres and the object store are encrypted
  at rest. Attachments and consultation recordings (if any are kept) are encrypted with keys from the KMS,
  never from config files. Exceptions for the single-server deployment (ADR 0011): traffic between containers on
  the one host may be plaintext (anything leaving the host is encrypted in transit), and without a KMS `BINARY_KEK` and `TOTP_KEY`
  live in a root-only key file on the LUKS-encrypted data volume, never in the env file or a GitHub secret.
- **Subject rights are features, built and tested like any other:** access and portability (export as a FHIR
  `Bundle`, `Patient/$everything`), rectification, restriction, objection, and erasure. Erasure is limited by
  medical-record retention law: the `retention` domain decides per resource what is deleted, what is
  restricted, and when. Requests are tracked in `datarequest` with their legal deadline.
- **Retention.** Every table with personal data has a retention rule in `retention`; a scheduled job applies
  it. No table without one.
- **Residency and processors.** Data stays in the EU/EEA (or the jurisdiction the SPEC names). Every third
  party that touches personal data (video, e-mail, SMS, hosting, any AI service) needs a DPA and an entry in
  `docs/privacy/processors.md` before it is wired in. No patient data is sent to a third-party AI model
  unless the SPEC and the DPA explicitly allow it.
- **Pseudonymise** data used outside direct care (reports, debugging copies, staging). Production data never
  reaches a developer machine or staging.
- A new feature touching personal data adds or updates the DPIA notes in `docs/privacy/`.
- Breach handling (72-hour notification) is documented in `docs/privacy/breach.md`.
