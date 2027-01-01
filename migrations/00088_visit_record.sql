-- +goose Up
-- The visit report and the MKB-10 diagnoses (plan visit-record, issues #155 and #156):
--   - encounter.class: VR for a video consultation (every encounter so far), AMB for an in-person visit its
--     practitioner starts once the patient has arrived (FHIR v3-ActCode).
--   - document_template.kind: a clinic's own documents, or its one active visit report with fixed fields (anamnesis,
--     status, tests, diagnoses, therapy, follow_up, note). Every clinic that exists gets its visit report here; a new
--     clinic gets it with its first report (composition). Its wording is in Bosnian with the other staff languages.
--   - mkb10_chapter, mkb10_code, mkb10_label (owner terminology): the MKB-10 list of Batut's open data
--     (assets/mkb10/, ADR 0017), every column of the source. The chapters are written here; the codes and labels by
--     salusctl as the owner. A four-place code's parent is its three-place code. A label is the Serbian (sr-Latn) or
--     Latin (la) name of the source, preferred and reviewed, or a synonym, draft until a doctor reviews it. Reference
--     data with no personal data: salus_app reads only.
--   - diagnosis_favourite (owner terminology): a practitioner role's favourite codes, in its clinic's scope. Deleted
--     with the role (retention).
--   - condition: a diagnosis of a visit report has a code, or no code and a text of its own; a detail text (side,
--     place, size); a rank in its field (1 is the main diagnosis); and may be provisional (suspected). The
--     statistics count confirmed, coded ones only. Existing Conditions are rank 1 of their field.
-- NULLIF: an unset setting reads as '' on a pooled connection and must match nothing.

ALTER TABLE encounter ADD COLUMN class text DEFAULT 'VR' NOT NULL CHECK (class IN ('VR', 'AMB'));

ALTER TABLE document_template
    ADD COLUMN kind text DEFAULT 'document' NOT NULL CHECK (kind IN ('document', 'visit-report'));

CREATE UNIQUE INDEX document_template_one_visit_report ON document_template (organization_id)
    WHERE kind = 'visit-report' AND status = 'active';

-- +goose StatementBegin
WITH t AS (
    INSERT INTO document_template (organization_id, title, fields, language, status, type_code, kind)
    SELECT o.id, 'Izvještaj o pregledu', '[
            {"key": "anamnesis", "type": "text", "label": "Anamneza", "required": true},
            {"key": "status", "type": "text", "label": "Status", "required": true},
            {"key": "tests", "type": "text", "label": "Nalazi", "required": false},
            {"key": "diagnoses", "type": "diagnoses", "label": "Dijagnoze", "required": true},
            {"key": "therapy", "type": "text", "label": "Terapija", "required": false},
            {"key": "follow_up", "type": "text", "label": "Kontrola", "required": false},
            {"key": "note", "type": "text", "label": "Napomena", "required": false}
        ]'::jsonb, 'bs', 'active', '34108-1', 'visit-report'
    FROM organization o
    RETURNING id
)
INSERT INTO document_template_translation (template_id, language, texts)
SELECT t.id, tr.language::language, tr.texts::jsonb FROM t CROSS JOIN (VALUES
    ('hr', '{"title": "Izvješće o pregledu", "fields": {"anamnesis": {"label": "Anamneza"}, "status": {"label": "Status"},
        "tests": {"label": "Nalazi"}, "diagnoses": {"label": "Dijagnoze"}, "therapy": {"label": "Terapija"},
        "follow_up": {"label": "Kontrola"}, "note": {"label": "Napomena"}}}'),
    ('sr-Latn', '{"title": "Izvještaj o pregledu", "fields": {"anamnesis": {"label": "Anamneza"}, "status": {"label": "Status"},
        "tests": {"label": "Nalazi"}, "diagnoses": {"label": "Dijagnoze"}, "therapy": {"label": "Terapija"},
        "follow_up": {"label": "Kontrola"}, "note": {"label": "Napomena"}}}'),
    ('sr-Cyrl', '{"title": "Извјештај о прегледу", "fields": {"anamnesis": {"label": "Анамнеза"}, "status": {"label": "Статус"},
        "tests": {"label": "Налази"}, "diagnoses": {"label": "Дијагнозе"}, "therapy": {"label": "Терапија"},
        "follow_up": {"label": "Контрола"}, "note": {"label": "Напомена"}}}'),
    ('en', '{"title": "Visit report", "fields": {"anamnesis": {"label": "History"}, "status": {"label": "Examination"},
        "tests": {"label": "Test results"}, "diagnoses": {"label": "Diagnoses"}, "therapy": {"label": "Therapy"},
        "follow_up": {"label": "Follow-up"}, "note": {"label": "Note"}}}')
) AS tr (language, texts);
-- +goose StatementEnd

CREATE TABLE mkb10_chapter (
    number smallint NOT NULL PRIMARY KEY CHECK (number BETWEEN 1 AND 22),
    name text NOT NULL CHECK (name <> '' AND name = btrim(name))
);

CREATE TABLE mkb10_code (
    code text NOT NULL PRIMARY KEY CHECK (code ~ '^[A-Z][0-9]{2}(\.[0-9A-Z])?$'),
    position integer NOT NULL UNIQUE CHECK (position >= 1),
    chapter smallint NOT NULL REFERENCES mkb10_chapter (number),
    level smallint NOT NULL CHECK (level IN (3, 4)),
    parent_code text REFERENCES mkb10_code (code),
    source text NOT NULL CHECK (source <> ''),
    licence text NOT NULL CHECK (licence <> ''),
    -- A three-place code has no parent; a four-place one is its three-place code's, whose first three places it has.
    CONSTRAINT mkb10_code_level CHECK ((level = 3 AND code ~ '^[A-Z][0-9]{2}$' AND parent_code IS NULL)
        OR (level = 4 AND code ~ '^[A-Z][0-9]{2}\.[0-9A-Z]$' AND parent_code IS NOT DISTINCT FROM left(code, 3)))
);

-- A chapter's codes and a code's children, in the source's order.
CREATE INDEX mkb10_code_chapter_position ON mkb10_code (chapter, position);
CREATE INDEX mkb10_code_parent_position ON mkb10_code (parent_code, position);

CREATE TABLE mkb10_label (
    code text NOT NULL REFERENCES mkb10_code (code) ON DELETE CASCADE,
    language term_language NOT NULL,
    preferred boolean DEFAULT false NOT NULL,
    status text DEFAULT 'draft' NOT NULL CHECK (status IN ('draft', 'reviewed')),
    label text NOT NULL CHECK (label <> '' AND label = btrim(label) AND length(label) <= 300),
    PRIMARY KEY (code, language, label)
);

CREATE UNIQUE INDEX mkb10_label_one_preferred ON mkb10_label (code, language) WHERE preferred;
CREATE INDEX mkb10_label_folded_trgm ON mkb10_label USING gin (term_fold(label) gin_trgm_ops);

GRANT SELECT ON mkb10_chapter, mkb10_code, mkb10_label TO salus_app;

INSERT INTO mkb10_chapter (number, name) VALUES
    (1, 'Zarazne i parazitarne bolesti'),
    (2, 'Tumori'),
    (3, 'Bolesti krvi i bolesti krvotvornih organa i poremećaji imuniteta'),
    (4, 'Bolesti žlezda sa unutrašnjim lučenjem, ishrane i metabolizma'),
    (5, 'Duševni poremećaji i poremećaji ponašanja'),
    (6, 'Bolesti nervnog sistema'),
    (7, 'Bolesti oka i pripojaka oka'),
    (8, 'Bolesti uva i mastoidnog nastavka'),
    (9, 'Bolesti sistema krvotoka'),
    (10, 'Bolesti sistema za disanje'),
    (11, 'Bolesti sistema za varenje'),
    (12, 'Bolesti kože i bolesti potkožnog tkiva'),
    (13, 'Bolesti mišićno-koštanog sistema i vezivnog tkiva'),
    (14, 'Bolesti mokraćno-polnog sistema'),
    (15, 'Trudnoća, rađanje i babinje'),
    (16, 'Određena stanja nastala u perinatalnom periodu'),
    (17, 'Urođene malformacije, deformacije i hromozomske nenormalnosti'),
    (18, 'Simptomi, znaci i patološki klinički i laboratorijski nalazi, neklasifikovani na drugom mestu'),
    (19, 'Povrede, trovanja i ostale posledice spoljašnjih uzroka'),
    (20, 'Spoljašnji uzroci obolevanja i umiranja'),
    (21, 'Faktori koji utiču na zdravstveno stanje i kontakt sa zdravstvenom službom'),
    (22, 'Šifre za posebne namene');

CREATE TABLE diagnosis_favourite (
    created_at timestamptz DEFAULT now() NOT NULL,
    practitioner_role_id uuid NOT NULL,
    organization_id uuid NOT NULL,
    code text NOT NULL REFERENCES mkb10_code (code),
    PRIMARY KEY (practitioner_role_id, code),
    CONSTRAINT diagnosis_favourite_practitioner_role_fkey FOREIGN KEY (practitioner_role_id, organization_id)
        REFERENCES practitioner_role (id, organization_id) ON DELETE CASCADE
);

ALTER TABLE diagnosis_favourite ENABLE ROW LEVEL SECURITY;
CREATE POLICY diagnosis_favourite_clinic ON diagnosis_favourite
    USING (NULLIF(current_setting('app.patient_id', true), '') IS NULL
           AND NULLIF(current_setting('app.account_id', true), '') IS NULL
           AND NULLIF(current_setting('app.video_room', true), '') IS NULL
           AND organization_id = NULLIF(current_setting('app.organization_id', true), '')::uuid);

-- A favourite is added or removed, never changed.
GRANT SELECT, INSERT, DELETE ON diagnosis_favourite TO salus_app;

ALTER TABLE condition
    ALTER COLUMN code DROP NOT NULL,
    ADD COLUMN rank smallint DEFAULT 1 NOT NULL CHECK (rank >= 1),
    ADD COLUMN text text CHECK (text <> '' AND text = btrim(text) AND length(text) <= 500),
    ADD COLUMN detail text CHECK (detail <> '' AND detail = btrim(detail) AND length(detail) <= 1000),
    ADD CONSTRAINT condition_code_or_text CHECK (code IS NOT NULL OR text IS NOT NULL),
    DROP CONSTRAINT condition_verification_status_check,
    ADD CONSTRAINT condition_verification_status_check
        CHECK (verification_status IN ('confirmed', 'unconfirmed', 'provisional')),
    DROP CONSTRAINT condition_document_field_key;

-- One diagnosis per rank of a document's field; the name stays, as condition maps its violation.
ALTER TABLE condition ADD CONSTRAINT condition_document_field_key UNIQUE (document_draft_id, field_key, rank);
