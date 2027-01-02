-- name: SearchTerms :many
-- The terms with a label in any language that matches the folded text: 3 exact, 2 prefix, 1 word similarity
-- (<%, served by the trigram index). Within a match type, a label in Latin or the caller's UI language comes
-- first, then English, then the other languages: a label scores tier * 3 + its language's place (2, 1, 0), and a
-- term counts by its best label. A label that starts with a text of two
-- characters or more is also within word similarity (n of its n+1 trigrams, at least 0.67 against pg_trgm's 0.6),
-- so only a one-character text needs the LIKE in the filter: one index scan, not two. Each candidate label is
-- folded once (folded is materialized). Each term comes with its labels in the languages, as three parallel
-- arrays by language in the enum's order, preferred first, then alphabetically: one round trip per search.
-- Measured in docs/terminology/PROGRESS.md, 1.1.
WITH folded AS MATERIALIZED (
    SELECT l.term_id, l.language, term_fold(l.label) AS label
    FROM term_label l
    WHERE term_fold(@text::text) <% term_fold(l.label)
       OR (char_length(@text::text) < 2 AND term_fold(l.label) LIKE term_fold(@prefix::text) || '%')
), hits AS (
    SELECT f.term_id,
           max(3 * CASE WHEN f.label = term_fold(@text::text) THEN 3
                        WHEN f.label LIKE term_fold(@prefix::text) || '%' THEN 2
                        ELSE 1 END
               + CASE WHEN f.language = 'la' OR f.language::text = @ui_language::text THEN 2
                      WHEN f.language = 'en' THEN 1
                      ELSE 0 END)::integer AS score,
           max(word_similarity(term_fold(@text::text), f.label))::real AS similarity
    FROM folded f
    GROUP BY f.term_id
), best AS (
    SELECT t.id, t.reviewed_at, t.rank, t.category, t.review_status, t.wikidata_id, t.icd10, t.ta98, t.atc, t.pcs,
           h.score, h.similarity
    FROM hits h
    JOIN term t ON t.id = h.term_id
    WHERE sqlc.narg(category)::term_category IS NULL OR t.category = sqlc.narg(category)::term_category
    ORDER BY h.score DESC, h.similarity DESC, t.rank DESC, t.id
    LIMIT @max_terms
)
SELECT b.id, b.reviewed_at, b.rank, b.category, b.review_status, b.wikidata_id, b.icd10, b.ta98, b.atc, b.pcs,
       coalesce(l.languages, '{}')::text[] AS label_languages,
       coalesce(l.labels, '{}')::text[] AS labels,
       coalesce(l.preferred, '{}')::boolean[] AS label_preferred
FROM best b
CROSS JOIN LATERAL (
    SELECT array_agg(language::text ORDER BY language, preferred DESC, label) AS languages,
           array_agg(label ORDER BY language, preferred DESC, label) AS labels,
           array_agg(preferred ORDER BY language, preferred DESC, label) AS preferred
    FROM term_label
    WHERE term_id = b.id AND language::text = ANY(@languages::text[])
) l
ORDER BY b.score DESC, b.similarity DESC, b.rank DESC, b.id;

-- The curation (salusctl, as the owner; salus_app may only read): docs/terminology/SPEC.md §3 "Curation".

-- name: CreateSeedTerm :one
-- A new term from the seed, a draft; nothing when a term already has the Wikidata id (no row back).
INSERT INTO term (category, rank, wikidata_id, icd10, ta98, atc, pcs)
VALUES (@category, @rank, @wikidata_id, sqlc.narg(icd10), sqlc.narg(ta98), sqlc.narg(atc), sqlc.narg(pcs))
ON CONFLICT (wikidata_id) DO NOTHING
RETURNING id;

-- name: InsertLabels :exec
-- A term's labels, as three parallel arrays of one length (unnest in the select list zips them).
INSERT INTO term_label (term_id, language, label, preferred)
SELECT @term_id::uuid, unnest(@languages::text[])::term_language, unnest(@labels::text[]), unnest(@preferred::boolean[]);

-- name: DeleteLabels :exec
DELETE FROM term_label WHERE term_id = @term_id;

-- name: UpdateTerm :execrows
UPDATE term
SET category = @category, rank = @rank, wikidata_id = sqlc.narg(wikidata_id), icd10 = sqlc.narg(icd10),
    ta98 = sqlc.narg(ta98), atc = sqlc.narg(atc), pcs = sqlc.narg(pcs), review_status = @review_status,
    reviewed_at = sqlc.narg(reviewed_at), reviewed_by = sqlc.narg(reviewed_by), note = sqlc.narg(note),
    updated_at = @updated_at
WHERE id = @id;

-- name: ListTerms :many
-- One term (id) or every term of a review status (any when null), each with its labels in every language as three
-- parallel arrays, by language in the enum's order, preferred first, then alphabetically.
SELECT t.id, t.reviewed_at, t.reviewed_by, t.rank, t.category, t.review_status, t.wikidata_id, t.icd10, t.ta98, t.atc,
       t.pcs, t.note,
       coalesce(l.languages, '{}')::text[] AS label_languages,
       coalesce(l.labels, '{}')::text[] AS labels,
       coalesce(l.preferred, '{}')::boolean[] AS label_preferred
FROM term t
CROSS JOIN LATERAL (
    SELECT array_agg(language::text ORDER BY language, preferred DESC, label) AS languages,
           array_agg(label ORDER BY language, preferred DESC, label) AS labels,
           array_agg(preferred ORDER BY language, preferred DESC, label) AS preferred
    FROM term_label
    WHERE term_id = t.id
) l
WHERE (sqlc.narg(id)::uuid IS NULL OR t.id = sqlc.narg(id)::uuid)
  AND (sqlc.narg(review_status)::text IS NULL OR t.review_status = sqlc.narg(review_status)::text)
ORDER BY t.category, t.rank DESC, t.id;

-- name: CountTermsByCategory :many
SELECT category, count(*)::integer AS terms FROM term GROUP BY category ORDER BY category;

-- name: GlossaryTerms :many
-- The terms with a label in the line's language equal to one of the line's candidate phrases, both folded, each
-- by its longest label found (the preferred one of a length), with its label in the target language (the
-- preferred one, else the first alphabetically); none without one. The most common first. One index lookup
-- (term_label_language_folded) per candidate.
WITH found AS (
    SELECT DISTINCT ON (l.term_id) l.term_id, l.label
    FROM (SELECT DISTINCT term_fold(c) AS folded FROM unnest(@candidates::text[]) AS c) AS c
    JOIN term_label l ON l.language = @source_language::term_language AND term_fold(l.label) = c.folded
    ORDER BY l.term_id, char_length(l.label) DESC, l.preferred DESC, l.label
), target AS (
    SELECT DISTINCT ON (l.term_id) l.term_id, l.label
    FROM term_label l
    WHERE l.language = @target_language::term_language AND l.term_id IN (SELECT term_id FROM found)
    ORDER BY l.term_id, l.preferred DESC, l.label
)
SELECT f.label::text AS source, tl.label::text AS target
FROM found f
JOIN target tl ON tl.term_id = f.term_id
JOIN term t ON t.id = f.term_id
ORDER BY t.rank DESC, t.id
LIMIT @max_terms;

-- name: SyncTranslations :exec
-- A term has a translation in exactly the languages it has labels in (docs/terminology/SPEC.md §3 "Review"): one
-- for a language without one, with the term's status and date, and none for a language left without labels.
WITH gone AS (
    DELETE FROM term_translation tr
    WHERE tr.term_id = @term_id
      AND NOT EXISTS (SELECT FROM term_label l WHERE l.term_id = tr.term_id AND l.language = tr.language)
)
INSERT INTO term_translation (term_id, language, review_status, reviewed_at)
SELECT DISTINCT l.term_id, l.language, t.review_status, t.reviewed_at
FROM term_label l JOIN term t ON t.id = l.term_id
WHERE l.term_id = @term_id
ON CONFLICT (term_id, language) DO NOTHING;

-- name: SetTranslationsStatus :exec
-- The curator's file sets one status per term: every translation's, with no reviewer (the file names no one).
UPDATE term_translation
SET review_status = @review_status::text, reviewed_by = NULL,
    reviewed_at = CASE WHEN @review_status::text = 'unreviewed' THEN reviewed_at ELSE @at::timestamptz END,
    version_id = version_id + 1, updated_at = @at::timestamptz
WHERE term_id = @term_id;

-- The review panel (SAL-14), on the app's connection: docs/terminology/SPEC.md §3 "Review".

-- name: ReviewQueue :many
-- An entry per term in the language: status_order 0 needs_changes (either needs changes), 1 unreviewed (no
-- translation, or the translation or the explanation unreviewed), 2 approved; an explanation that does not exist
-- does not count. A page by status, rank descending and id, after the keyset (after_order, after_rank, after_id)
-- when after_id is set; each entry with its labels in the language, Latin and English.
WITH entries AS (
    SELECT t.id, t.reviewed_at, t.rank, t.category, t.review_status, t.wikidata_id, t.icd10, t.ta98, t.atc, t.pcs,
           tr.term_id IS NOT NULL AS has_translation, tr.updated_at AS tr_updated_at, tr.reviewed_at AS tr_reviewed_at,
           tr.reviewed_by AS tr_reviewed_by, tr.version_id AS tr_version_id, tr.review_status AS tr_status, tr.note AS tr_note,
           ex.term_id IS NOT NULL AS has_explanation, ex.updated_at AS ex_updated_at, ex.reviewed_at AS ex_reviewed_at,
           ex.reviewed_by AS ex_reviewed_by, ex.version_id AS ex_version_id, ex.review_status AS ex_status, ex.note AS ex_note,
           ex.text AS ex_text,
           CASE WHEN tr.review_status = 'needs_changes' OR ex.review_status = 'needs_changes' THEN 0
                WHEN tr.term_id IS NULL OR tr.review_status = 'unreviewed' OR ex.review_status = 'unreviewed' THEN 1
                ELSE 2 END AS status_order
    FROM term t
    LEFT JOIN term_translation tr ON tr.term_id = t.id AND tr.language = @language::term_language
    LEFT JOIN term_explanation ex ON ex.term_id = t.id AND ex.language = @language::term_language
), page AS (
    SELECT * FROM entries e
    WHERE (sqlc.narg(status_order)::integer IS NULL OR e.status_order = sqlc.narg(status_order)::integer)
      AND (sqlc.narg(after_id)::uuid IS NULL
           OR e.status_order > @after_order::integer
           OR (e.status_order = @after_order::integer
               AND (e.rank < @after_rank::integer OR (e.rank = @after_rank::integer AND e.id > sqlc.narg(after_id)::uuid))))
    ORDER BY e.status_order, e.rank DESC, e.id
    LIMIT @max_entries
)
SELECT p.id, p.reviewed_at, p.rank, p.category, p.review_status, p.wikidata_id, p.icd10, p.ta98, p.atc, p.pcs,
       p.has_translation::boolean AS has_translation, p.tr_updated_at, p.tr_reviewed_at, p.tr_reviewed_by,
       p.tr_version_id, coalesce(p.tr_status, '')::text AS tr_status, p.tr_note,
       p.has_explanation::boolean AS has_explanation, p.ex_updated_at, p.ex_reviewed_at, p.ex_reviewed_by,
       p.ex_version_id, coalesce(p.ex_status, '')::text AS ex_status, p.ex_note, p.ex_text,
       p.status_order::integer AS status_order,
       coalesce(l.languages, '{}')::text[] AS label_languages,
       coalesce(l.labels, '{}')::text[] AS labels,
       coalesce(l.preferred, '{}')::boolean[] AS label_preferred
FROM page p
CROSS JOIN LATERAL (
    SELECT array_agg(language::text ORDER BY language, preferred DESC, label) AS languages,
           array_agg(label ORDER BY language, preferred DESC, label) AS labels,
           array_agg(preferred ORDER BY language, preferred DESC, label) AS preferred
    FROM term_label
    WHERE term_id = p.id AND (language = @language::term_language OR language IN ('la', 'en'))
) l
ORDER BY p.status_order, p.rank DESC, p.id;

-- name: ReviewProgress :many
-- Per language, every term and how many of its entries there are approved (2) or need changes (0), as ReviewQueue.
SELECT l.language::text AS language, count(*)::integer AS terms,
       (count(*) FILTER (WHERE s.status_order = 2))::integer AS approved,
       (count(*) FILTER (WHERE s.status_order = 0))::integer AS needs_changes
FROM term t
CROSS JOIN unnest(enum_range(NULL::term_language)) AS l(language)
LEFT JOIN term_translation tr ON tr.term_id = t.id AND tr.language = l.language
LEFT JOIN term_explanation ex ON ex.term_id = t.id AND ex.language = l.language
CROSS JOIN LATERAL (
    SELECT CASE WHEN tr.review_status = 'needs_changes' OR ex.review_status = 'needs_changes' THEN 0
                WHEN tr.term_id IS NULL OR tr.review_status = 'unreviewed' OR ex.review_status = 'unreviewed' THEN 1
                ELSE 2 END AS status_order
) s
GROUP BY l.language
ORDER BY l.language;

-- name: LockTerm :one
-- A review write holds the term until it commits, so two reviewers' writes of one term run one after the other.
SELECT review_status, reviewed_at, reviewed_by FROM term WHERE id = @id FOR UPDATE;

-- name: TermLabelsIn :many
SELECT label, preferred FROM term_label WHERE term_id = @term_id AND language = @language::term_language
ORDER BY preferred DESC, label;

-- name: TermTranslations :many
SELECT language::text AS language, updated_at, reviewed_at, reviewed_by, version_id, review_status, note
FROM term_translation WHERE term_id = @term_id ORDER BY term_translation.language;

-- name: TermExplanationIn :many
SELECT updated_at, reviewed_at, reviewed_by, version_id, review_status, note, text
FROM term_explanation WHERE term_id = @term_id AND language = @language::term_language;

-- name: DeleteLabelsIn :exec
DELETE FROM term_label WHERE term_id = @term_id AND language = @language::term_language;

-- name: PutTranslation :exec
INSERT INTO term_translation (term_id, language, updated_at, reviewed_at, reviewed_by, version_id, review_status, note)
VALUES (@term_id, @language::term_language, @updated_at, sqlc.narg(reviewed_at), sqlc.narg(reviewed_by), @version_id,
        @review_status::text, sqlc.narg(note))
ON CONFLICT (term_id, language) DO UPDATE
SET updated_at = excluded.updated_at, reviewed_at = excluded.reviewed_at, reviewed_by = excluded.reviewed_by,
    version_id = excluded.version_id, review_status = excluded.review_status, note = excluded.note;

-- name: PutExplanation :exec
INSERT INTO term_explanation (term_id, language, updated_at, reviewed_at, reviewed_by, version_id, review_status, note, text)
VALUES (@term_id, @language::term_language, @updated_at, sqlc.narg(reviewed_at), sqlc.narg(reviewed_by), @version_id,
        @review_status::text, sqlc.narg(note), @text)
ON CONFLICT (term_id, language) DO UPDATE
SET updated_at = excluded.updated_at, reviewed_at = excluded.reviewed_at, reviewed_by = excluded.reviewed_by,
    version_id = excluded.version_id, review_status = excluded.review_status, note = excluded.note, text = excluded.text;

-- name: SetTermReview :exec
UPDATE term
SET review_status = @review_status::text, reviewed_at = sqlc.narg(reviewed_at), reviewed_by = sqlc.narg(reviewed_by),
    updated_at = @updated_at
WHERE id = @id;

-- name: TagCandidates :many
-- The candidates of the texts being tagged (SAL-13) that equal, both folded, a label in their language of a term
-- with an explanation, each with the most common such term. One index lookup (term_label_language_folded) per
-- distinct candidate.
WITH c AS (
    SELECT DISTINCT l.language, p.phrase, term_fold(p.phrase) AS folded
    FROM unnest(@languages::text[]) WITH ORDINALITY AS l (language, n)
    JOIN unnest(@phrases::text[]) WITH ORDINALITY AS p (phrase, n) ON p.n = l.n
)
SELECT DISTINCT ON (c.language, c.phrase) c.language::text AS language, c.phrase::text AS phrase, l.term_id
FROM c
JOIN term_label l ON l.language = c.language::term_language AND term_fold(l.label) = c.folded
JOIN term t ON t.id = l.term_id
WHERE EXISTS (SELECT FROM term_explanation e WHERE e.term_id = l.term_id)
ORDER BY c.language, c.phrase, t.rank DESC, t.id;

-- name: ExplanationsIn :many
-- Each term's explanation in the language, else its English one; one that needs changes is left out.
SELECT DISTINCT ON (e.term_id) e.term_id, e.language::text AS language, e.updated_at, e.reviewed_at, e.reviewed_by,
       e.version_id, e.review_status, e.note, e.text
FROM term_explanation e
WHERE e.language IN (@language::term_language, 'en') AND e.review_status <> 'needs_changes'
ORDER BY e.term_id, e.language = @language::term_language DESC;

-- name: TermIDByWikidata :one
SELECT id FROM term WHERE wikidata_id = @wikidata_id;

-- name: ListDiagnosisGroups :many
-- Our diagnosis groups (00042, docs/plans/analytics.md appendix A), in their order.
SELECT code, parent_code FROM diagnosis_group ORDER BY position;

-- name: ListDiagnosisGroupNames :many
-- Every group's names with their reviews, by group order and then by language in the enum's order.
SELECT n.group_code, n.language::text AS language, n.text, n.review_status::text AS review_status, n.reviewed_at,
       n.reviewed_by, n.note, n.version_id
FROM diagnosis_group_name n JOIN diagnosis_group g ON g.code = n.group_code
ORDER BY g.position, n.language;

-- name: ListDiagnosisGroupRanges :many
-- Every group's ranges of ICD-10 codes, by group order and then by their first code.
SELECT r.group_code, r.from_code, r.to_code
FROM diagnosis_group_range r JOIN diagnosis_group g ON g.code = r.group_code
ORDER BY g.position, r.from_code;

-- name: ListPlaces :many
-- The places of a clinic's location: the entity, the regions, then the cities, each by parent and Latin name.
SELECT id, kind, parent_id, name_latn, name_cyrl
FROM place
ORDER BY CASE kind WHEN 'entity' THEN 0 WHEN 'region' THEN 1 ELSE 2 END, parent_id NULLS FIRST, name_latn, id;

-- name: LockGroupName :one
-- A group's name in a language, locked for a review write.
SELECT language::text AS language, text, review_status::text AS review_status, reviewed_at, reviewed_by, note, version_id
FROM diagnosis_group_name
WHERE group_code = @group_code AND language::text = @language::text
FOR UPDATE;

-- name: UpdateGroupName :exec
UPDATE diagnosis_group_name
SET text = sqlc.arg(name_text)::text, review_status = sqlc.arg(review_status)::text, reviewed_at = @reviewed_at, reviewed_by = @reviewed_by,
    note = @note, version_id = @version_id, updated_at = @updated_at
WHERE group_code = @group_code AND language::text = @language::text;

-- The drug terms among the ids with their ATC code (null for none): the substances and medications of the patient's
-- allergies and medications (SAL-41).
-- name: DrugCodes :many
SELECT id, atc FROM term WHERE id = ANY(@ids::uuid[]) AND category = 'drug';

-- The drug term id when label is one of its labels, in any language.
-- name: DrugLabelled :one
SELECT atc FROM term
WHERE id = @id AND category = 'drug' AND EXISTS (SELECT 1 FROM term_label l WHERE l.term_id = term.id AND l.label = @label);

-- The MKB-10 list's import (salusctl mkb10 import, on the owner's connection). The chapters' names as the source
-- gives them; the changed ones are returned.
-- name: UpsertMKB10Chapters :many
INSERT INTO mkb10_chapter (number, name)
SELECT n.number, n.name FROM (SELECT unnest(@numbers::smallint[]) AS number, unnest(@names::text[]) AS name) AS n
ON CONFLICT (number) DO UPDATE SET name = excluded.name WHERE mkb10_chapter.name <> excluded.name
RETURNING number;

-- Moves every code whose position the new list gives to another code, or does not give it, out of the list's range,
-- so that the upsert can take the positions in any order (position is unique).
-- name: ParkMKB10Positions :exec
UPDATE mkb10_code c SET position = c.position + 1000000
WHERE c.position < 1000000 AND NOT EXISTS (
    SELECT 1 FROM (SELECT unnest(@codes::text[]) AS code, unnest(@positions::integer[]) AS position) AS n
    WHERE n.code = c.code AND n.position = c.position);

-- Inserts the codes and updates the changed ones, in one statement (a parent is checked at its end); returns per
-- changed code whether it was inserted.
-- name: UpsertMKB10Codes :many
INSERT INTO mkb10_code (code, position, chapter, level, parent_code, source, licence)
SELECT n.code, n.position, n.chapter, n.level, NULLIF(n.parent_code, ''), @source::text, @licence::text
FROM (SELECT unnest(@codes::text[]) AS code, unnest(@positions::integer[]) AS position, unnest(@chapters::smallint[]) AS chapter, unnest(@levels::smallint[]) AS level, unnest(@parent_codes::text[]) AS parent_code) AS n
ON CONFLICT (code) DO UPDATE
SET position = excluded.position, chapter = excluded.chapter, level = excluded.level, parent_code = excluded.parent_code,
    source = excluded.source, licence = excluded.licence
WHERE (mkb10_code.position, mkb10_code.chapter, mkb10_code.level, mkb10_code.parent_code, mkb10_code.source, mkb10_code.licence)
    IS DISTINCT FROM (excluded.position, excluded.chapter, excluded.level, excluded.parent_code, excluded.source, excluded.licence)
RETURNING (xmax = 0)::boolean AS inserted;

-- Deletes the source's names (the preferred sr-Latn and la labels) of the codes that the new list names otherwise,
-- or, for la, not at all (an empty name_la).
-- name: DeleteReplacedMKB10Names :execrows
DELETE FROM mkb10_label l
USING (SELECT unnest(@codes::text[]) AS code, unnest(@names_sr::text[]) AS name_sr, unnest(@names_la::text[]) AS name_la) AS n
WHERE l.code = n.code AND l.preferred
    AND ((l.language = 'sr-Latn' AND l.label <> n.name_sr) OR (l.language = 'la' AND l.label <> n.name_la));

-- Writes the source's names as the preferred, reviewed sr-Latn and la labels (none for an empty name_la); a synonym
-- with the same text becomes the name. Returns a row per label written.
-- name: UpsertMKB10Names :many
INSERT INTO mkb10_label (code, language, label, preferred, status)
SELECT n.code, v.language::term_language, v.label, true, 'reviewed'
FROM (SELECT unnest(@codes::text[]) AS code, unnest(@names_sr::text[]) AS name_sr, unnest(@names_la::text[]) AS name_la) AS n
CROSS JOIN LATERAL (VALUES ('sr-Latn', n.name_sr), ('la', n.name_la)) AS v (language, label)
WHERE v.label <> ''
ON CONFLICT (code, language, label) DO UPDATE SET preferred = true, status = 'reviewed'
WHERE NOT mkb10_label.preferred OR mkb10_label.status <> 'reviewed'
RETURNING code;

-- A synonym of a code: inserted, or its status updated; a source's name (preferred) is left as it is. Returns a row
-- when it wrote one, and whether it inserted it.
-- name: PutMKB10Synonym :many
INSERT INTO mkb10_label (code, language, label, preferred, status)
VALUES (@code, CAST(@language::text AS term_language), @label, false, @status)
ON CONFLICT (code, language, label) DO UPDATE SET status = excluded.status
WHERE NOT mkb10_label.preferred AND mkb10_label.status <> excluded.status
RETURNING (xmax = 0)::boolean AS inserted;

-- The MKB-10 list as the diagnosis picker reads it (plan visit-record, salus_app).

-- name: FoldText :one
SELECT term_fold(@text::text)::text AS folded;

-- name: MKB10Chapters :many
SELECT number, name FROM mkb10_chapter ORDER BY number;

-- Every label of every code, with its code, in the source's order: the preferred labels first, then by language and
-- label. Each label also folded, for the search's index.
-- name: MKB10Entries :many
SELECT c.code, c.chapter, ch.name AS chapter_name, c.level, coalesce(c.parent_code, '')::text AS parent_code, c.source,
       l.language::text AS language, l.label, term_fold(l.label)::text AS folded, l.preferred, l.status
FROM mkb10_code c
JOIN mkb10_chapter ch ON ch.number = c.chapter
JOIN mkb10_label l ON l.code = c.code
ORDER BY c.position, l.preferred DESC, l.language, l.label;

-- A practitioner role's favourite codes, the newest first (row-level secured to the clinic).
-- name: DiagnosisFavourites :many
SELECT code FROM diagnosis_favourite
WHERE practitioner_role_id = @practitioner_role_id
ORDER BY created_at DESC, code;

-- name: AddDiagnosisFavourite :exec
INSERT INTO diagnosis_favourite (practitioner_role_id, organization_id, code)
VALUES (@practitioner_role_id, @organization_id, @code)
ON CONFLICT (practitioner_role_id, code) DO NOTHING;

-- name: RemoveDiagnosisFavourite :exec
DELETE FROM diagnosis_favourite WHERE practitioner_role_id = @practitioner_role_id AND code = @code;
