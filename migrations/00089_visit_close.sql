-- +goose Up
-- A visit is finished with a signed report, or closed with a reason (plan visit-close, issue #168):
--   - encounter.closed_reason: why an in-person visit (AMB) was finished without a signed visit report, patient_left
--     or other; only on a finished AMB encounter. Null for every encounter so far, for a video visit and for a visit
--     finished with its report.
--   - encounter.closed_note: the practitioner's text of 1 to 200 characters, exactly when the reason is other.
-- Both are part of the encounter's clinical record: the same legal basis and retention (keep) as the encounter.
-- The practitioner and the clinic's admin see them; the app never sends them to the desk, the patient or another
-- clinic (the queries that serve those leave them out).

ALTER TABLE encounter
    ADD COLUMN closed_reason text CHECK (closed_reason IN ('patient_left', 'other')),
    ADD COLUMN closed_note text,
    ADD CONSTRAINT encounter_closed_note CHECK (CASE WHEN closed_reason = 'other'
                                                     THEN closed_note IS NOT NULL AND char_length(closed_note) BETWEEN 1 AND 200
                                                     ELSE closed_note IS NULL END),
    ADD CONSTRAINT encounter_closed_visit CHECK (closed_reason IS NULL OR (status = 'finished' AND class = 'AMB'));

GRANT UPDATE (closed_reason, closed_note) ON encounter TO salus_app;
