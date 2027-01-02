-- name: InsertCondition :exec
-- A Condition without a code (a visit report's diagnosis the practitioner did not code) stores NULL and its text.
INSERT INTO condition (id, recorded_at, organization_id, patient_id, encounter_id, document_draft_id,
                       practitioner_role_id, field_key, code, text, detail, rank, verification_status)
VALUES (@id, @recorded_at, @organization_id, @patient_id, @encounter_id, @document_draft_id,
        @practitioner_role_id, @field_key, NULLIF(@code::text, ''), NULLIF(@text::text, ''), NULLIF(@detail::text, ''),
        @rank, @verification_status);

-- name: ListDiagnoses :many
-- A clinic's confirmed, coded Conditions recorded in [from, to), oldest first: the columns salus_stats may read. A
-- provisional (suspected) or uncoded diagnosis is never counted (plan visit-record). A patient who objected to the
-- analytics, or whose record is restricted at the clinic, is left out (docs/clinic-cms/WAVE5.md S7, S9).
SELECT recorded_at, patient_id, practitioner_role_id, code::text AS code
FROM condition
WHERE condition.organization_id = @organization_id AND recorded_at >= @from_at AND recorded_at < @to_at
  AND verification_status = 'confirmed' AND code IS NOT NULL
  AND NOT analytics_left_out(condition.patient_id, condition.organization_id)
ORDER BY recorded_at, code;

-- name: ListUnconfirmed :many
SELECT id FROM condition WHERE verification_status = 'unconfirmed' ORDER BY recorded_at, id;

-- name: ConditionByID :one
SELECT id, updated_at, recorded_at, organization_id, patient_id, encounter_id, document_draft_id, practitioner_role_id,
       version_id, rank, field_key, COALESCE(code, '')::text AS code, COALESCE(text, '')::text AS text,
       COALESCE(detail, '')::text AS detail, verification_status
FROM condition WHERE id = @id;

-- name: ConfirmedFields :many
-- The coded fields of the signed documents ids whose Condition is confirmed: the clinic's own (condition_clinic),
-- and a visit's shared with it, for a practitioner with an appointment with its patient there (migration 00051).
-- An uncoded diagnosis has the empty code.
SELECT document_draft_id, field_key, COALESCE(code, '')::text AS code FROM condition
WHERE document_draft_id = ANY(@ids::uuid[]) AND verification_status = 'confirmed' AND organization_id = @organization_id
UNION
SELECT h.document_draft_id, h.field_key, COALESCE(h.code, '')::text AS code
FROM history_confirmed_conditions(@ids::uuid[], @practitioner_id::uuid) AS h;

-- name: RecentCodes :many
-- The codes the practitioner role recorded at the clinic, confirmed or suspected, most recently used first.
SELECT code::text AS code FROM condition
WHERE organization_id = @organization_id AND practitioner_role_id = @practitioner_role_id AND code IS NOT NULL
  AND verification_status IN ('confirmed', 'provisional')
GROUP BY code
ORDER BY max(recorded_at) DESC, code
LIMIT @max_rows;

-- name: EncounterConditions :many
-- The clinic's confirmed and suspected Conditions of the encounters, newest first, the main one of a field first.
SELECT id, updated_at, recorded_at, organization_id, patient_id, encounter_id, document_draft_id, practitioner_role_id,
       version_id, rank, field_key, COALESCE(code, '')::text AS code, COALESCE(text, '')::text AS text,
       COALESCE(detail, '')::text AS detail, verification_status
FROM condition
WHERE encounter_id = ANY(@encounter_ids::uuid[]) AND organization_id = @organization_id
  AND verification_status IN ('confirmed', 'provisional')
ORDER BY recorded_at DESC, document_draft_id, field_key, rank;
