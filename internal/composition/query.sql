-- name: Templates :many
-- The clinic's templates, by title. By its id, not only row-level security: salusctl runs as the owner.
SELECT id, organization_id, title, language, status, type_code, fields, version_id, updated_at
FROM document_template
WHERE organization_id = @organization_id
ORDER BY title, id;

-- name: Template :one
SELECT id, organization_id, title, language, status, type_code, fields, version_id, updated_at
FROM document_template
WHERE id = @id;

-- name: TemplateForUpdate :one
SELECT id, organization_id, title, language, status, type_code, fields, version_id, updated_at
FROM document_template
WHERE id = @id
FOR UPDATE;

-- name: Translations :many
-- The translations of the templates, in the enum's order.
SELECT template_id, language, texts
FROM document_template_translation
WHERE template_id = ANY(@template_ids::uuid[])
ORDER BY template_id, language;

-- name: InsertTemplate :one
INSERT INTO document_template (organization_id, title, language, status, type_code, fields, created_at, updated_at)
VALUES (@organization_id, @title, @language::language, @status, @type_code, @fields, @at, @at)
RETURNING id, organization_id, title, language, status, type_code, fields, version_id, updated_at;

-- name: UpdateTemplate :one
UPDATE document_template
SET title = @title, language = @language::language, status = @status, type_code = @type_code, fields = @fields,
    updated_at = @at, version_id = version_id + 1
WHERE id = @id
RETURNING id, organization_id, title, language, status, type_code, fields, version_id, updated_at;

-- name: DeleteTranslations :exec
DELETE FROM document_template_translation WHERE template_id = @template_id;

-- name: InsertTranslation :exec
INSERT INTO document_template_translation (template_id, language, texts)
VALUES (@template_id, @language::language, @texts);

-- name: SaveDraft :one
-- The encounter's open draft of the template: a new one, or the open one's drafted content replaced as its next
-- version. inserted tells which.
INSERT INTO document_draft (encounter_id, template_id, language, title, type_code, fields, created_at, updated_at)
VALUES (@encounter_id, @template_id, @language::language, @title, @type_code, @fields, @at, @at)
ON CONFLICT (encounter_id, template_id) WHERE status = 'preliminary'
DO UPDATE SET language = EXCLUDED.language, title = EXCLUDED.title, type_code = EXCLUDED.type_code, fields = EXCLUDED.fields,
    updated_at = EXCLUDED.updated_at, version_id = document_draft.version_id + 1
RETURNING id, (xmax = 0)::bool AS inserted;

-- name: Draft :one
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE id = @id;

-- name: DraftForUpdate :one
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE id = @id
FOR UPDATE;

-- name: ByDocumentReference :one
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE document_reference_id = @id;

-- name: ByProvenance :one
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE provenance_id = @id;

-- name: Drafts :many
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE encounter_id = @encounter_id
ORDER BY created_at, id;

-- name: Signed :many
-- The encounter's signed documents, in the order they were signed.
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE encounter_id = @encounter_id AND status = 'final'
ORDER BY signed_at, id;

-- name: SignedOfEncounters :many
-- The signed documents of the encounters, by encounter, in the order they were signed (the history, SAL-40).
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE encounter_id = ANY(@encounter_ids::uuid[]) AND status = 'final'
ORDER BY encounter_id, signed_at, id;

-- name: Sign :one
-- The draft's fields as signed, final, with its signature; only from the version read.
UPDATE document_draft
SET status = 'final', fields = @fields, signed_at = @at, signer_role_id = @signer_role_id,
    document_reference_id = @document_reference_id, provenance_id = @provenance_id, pdf_size = @pdf_size,
    pdf_kek_id = @pdf_kek_id, pdf_sha1 = @pdf_sha1, pdf_wrapped_key = @pdf_wrapped_key,
    updated_at = @at, version_id = version_id + 1
WHERE id = @id AND version_id = @version_id AND status = 'preliminary'
RETURNING id;

-- name: SignedOf :many
-- The patient's timeline (SAL-39): the signed documents of their encounters after the page's position, newest
-- first by signature, the reference ("Composition/<id>", compared byte by byte) breaking a tie; a null bound does
-- not narrow.
SELECT id, encounter_id, template_id, status, language, title, type_code, fields, version_id, updated_at,
       signed_at, signer_role_id, document_reference_id, provenance_id, pdf_size, pdf_kek_id, pdf_sha1, pdf_wrapped_key
FROM document_draft
WHERE encounter_id = ANY(@encounter_ids::uuid[]) AND status = 'final'
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR signed_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR signed_at < sqlc.narg(to_at)::timestamptz)
  AND (sqlc.narg(after_at)::timestamptz IS NULL
       OR signed_at < sqlc.narg(after_at)::timestamptz
       OR (signed_at = sqlc.narg(after_at)::timestamptz
           AND ('Composition/' || id::text) COLLATE "C" < sqlc.arg(after_ref)::text COLLATE "C"))
ORDER BY signed_at DESC, id DESC
LIMIT @lim;

-- name: VisitReportTemplate :one
-- The clinic's one active visit report template (document_template_one_visit_report).
SELECT id, organization_id, title, language, status, type_code, fields, version_id, updated_at
FROM document_template
WHERE organization_id = @organization_id AND kind = 'visit-report' AND status = 'active';

-- name: InsertVisitReportTemplate :one
-- The clinic's visit report template, unless it has one already (then no row).
INSERT INTO document_template (organization_id, title, language, status, type_code, fields, kind, created_at, updated_at)
VALUES (@organization_id, @title, @language::language, 'active', @type_code, @fields, 'visit-report', @at, @at)
ON CONFLICT (organization_id) WHERE kind = 'visit-report' AND status = 'active' DO NOTHING
RETURNING id, organization_id, title, language, status, type_code, fields, version_id, updated_at;

-- name: InsertOpenDraft :one
-- A new open draft of the template for the encounter, unless it has one already (then no row).
INSERT INTO document_draft (encounter_id, template_id, language, title, type_code, fields, created_at, updated_at)
VALUES (@encounter_id, @template_id, @language::language, @title, @type_code, @fields, @at, @at)
ON CONFLICT (encounter_id, template_id) WHERE status = 'preliminary' DO NOTHING
RETURNING id;

-- name: OpenDraft :one
SELECT id
FROM document_draft
WHERE encounter_id = @encounter_id AND template_id = @template_id AND status = 'preliminary';

-- name: SaveFields :one
-- The open draft's fields as the practitioner typed them; only from the version read.
UPDATE document_draft
SET fields = @fields, updated_at = @at, version_id = version_id + 1
WHERE id = @id AND version_id = @version_id AND status = 'preliminary'
RETURNING id;

-- name: VisitReportSigned :one
-- Whether the encounter has a signed visit report: a final document of a visit-report template (plan visit-close).
SELECT EXISTS (SELECT 1
               FROM document_draft d
               JOIN document_template t ON t.id = d.template_id
               WHERE d.encounter_id = @encounter_id AND d.status = 'final' AND t.kind = 'visit-report') AS signed;
