package migrations_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// visitRecord is the version of 00088 (plan visit-record).
const visitRecord = 88

// Every clinic that exists before 00088 gets one active visit report template, in Bosnian with the other staff
// languages, with the fixed fields of the plan; its other templates are documents. Existing encounters are video
// consultations.
func TestVisitRecord_EveryClinicGetsItsVisitReportAndEncountersStayVideo(t *testing.T) {
	t.Parallel()
	dbURL := pgtest.NewEmptyDatabaseURL(t)
	provider := gooseProvider(t, dbURL)
	if _, err := provider.UpTo(t.Context(), visitRecord-1); err != nil {
		t.Fatal(err)
	}
	owner := open(t, dbURL)
	c := seedConsult(t, owner)
	if _, err := provider.UpTo(t.Context(), visitRecord); err != nil {
		t.Fatal(err)
	}
	rows, err := owner.Query(t.Context(), `SELECT t.organization_id::text || ' ' || t.kind || ' ' || t.status || ' ' || t.language || ' ' ||
			t.type_code || ' ' || (SELECT string_agg(f->>'key' || ':' || (f->>'type') || ':' || (f->>'required'), ',' ORDER BY n)
				FROM jsonb_array_elements(t.fields) WITH ORDINALITY AS x (f, n)) || ' ' ||
			(SELECT string_agg(language::text, ',' ORDER BY language) FROM document_template_translation WHERE template_id = t.id)
		FROM document_template t WHERE t.kind = 'visit-report' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := collectStrings(rows)
	if err != nil {
		t.Fatal(err)
	}
	const fields = "anamnesis:text:true,status:text:true,tests:text:false,diagnoses:diagnoses:true,therapy:text:false," +
		"follow_up:text:false,note:text:false"
	const rest = " visit-report active bs 34108-1 " + fields + " hr,sr-Latn,sr-Cyrl,en"
	if want := []string{clinicA + rest, clinicB + rest}; !slices.Equal(got, want) {
		t.Errorf("visit report templates\n%v\nwant\n%v", got, want)
	}
	if n := count(t, owner, `SELECT count(*) FROM document_template WHERE kind = 'document'`); n != len(c.templates) {
		t.Errorf("%d document templates, want the %d seeded", n, len(c.templates))
	}
	if n := count(t, owner, `SELECT count(*) FROM encounter WHERE class <> 'VR'`); n != 0 {
		t.Errorf("%d encounters not VR, want none", n)
	}
}

// The checks of 00088: an encounter's class, a template's kind and one active visit report per clinic, the MKB-10
// codes' levels and parents, and a Condition's code or text, rank and verification status.
func TestVisitRecord_Checks(t *testing.T) {
	t.Parallel()
	owner, _ := pgtest.NewAppDatabase(t)
	c := seedConsult(t, owner)
	enc := c.encounters[c.a.aPast] // patient A in clinic A
	ctx := t.Context()
	seedMKB10(t, owner)
	draft := signWithCodes(t, owner, enc)
	// A Condition of the encounter's signed document: field key, rank, code, text, detail, verification status.
	const condition = `INSERT INTO condition (recorded_at, organization_id, patient_id, encounter_id, document_draft_id,
			practitioner_role_id, field_key, rank, code, text, detail, verification_status)
		SELECT now(), e.organization_id, e.patient_id, e.id, $2, e.practitioner_role_id, $3, $4, $5, $6, $7, $8
		FROM encounter e WHERE e.id = $1`
	diagnosis := func(field string, rank int, code, text, detail any, status string) []any {
		return []any{enc, draft, field, rank, code, text, detail, status}
	}
	const code = `INSERT INTO mkb10_code (code, position, chapter, level, parent_code, source, licence)
		VALUES ($1, 10, $2, $3, $4, 'Synthetic source', 'Synthetic licence')`
	for _, tt := range []struct {
		name  string
		stmt  string
		state string // "" for no error
		args  []any
	}{
		{"an in-person encounter", `UPDATE encounter SET class = 'AMB' WHERE id = $1`, "", []any{enc}},
		{"another class", `UPDATE encounter SET class = 'HH' WHERE id = $1`, "23514", []any{enc}},
		{"another kind", `INSERT INTO document_template (organization_id, title, fields, kind)
			VALUES ($1, 'Placeholder', '[{"key":"a"}]', 'letter')`, "23514", []any{clinicA}},
		{"the main diagnosis", condition, "", diagnosis("diagnoses", 1, "L72.0", nil, nil, "confirmed")},
		{"a suspected second one with a detail", condition, "", diagnosis("diagnoses", 2, "L72", nil, "Placeholder detail", "provisional")},
		{"one without a code, with its text", condition, "", diagnosis("diagnoses", 3, nil, "Placeholder diagnosis", nil, "confirmed")},
		{"neither a code nor a text", condition, "23514", diagnosis("diagnoses", 4, nil, nil, nil, "confirmed")},
		{"an empty text", condition, "23514", diagnosis("diagnoses", 4, nil, "", nil, "confirmed")},
		{"an empty detail", condition, "23514", diagnosis("diagnoses", 4, "J00", nil, "", "confirmed")},
		{"a rank taken in its field", condition, "23505", diagnosis("diagnoses", 1, "J00", nil, nil, "confirmed")},
		{"rank 0", condition, "23514", diagnosis("other", 0, "J00", nil, nil, "confirmed")},
		{"another verification status", condition, "23514", diagnosis("other", 1, "J00", nil, nil, "refuted")},
		{"a three-place code with a parent", code, "23514", []any{"L73", 12, 3, "L72"}},
		{"a four-place code of another parent", code, "23514", []any{"L72.1", 12, 4, "J00"}},
		{"a four-place code without a parent", code, "23514", []any{"L72.1", 12, 4, nil}},
		{"a four-place code as level 3", code, "23514", []any{"L72.1", 12, 3, nil}},
		{"chapter 23", code, "23503", []any{"L74", 23, 3, nil}},
		{"a four-place code", code, "", []any{"L72.1", 12, 4, "L72"}},
		{"a second preferred label in a language", `INSERT INTO mkb10_label (code, language, label, preferred, status)
			VALUES ('L72', 'sr-Latn', 'Placeholder other', true, 'reviewed')`, "23505", nil},
		{"a synonym", `INSERT INTO mkb10_label (code, language, label) VALUES ('L72', 'bs', 'Aterom')`, "", nil},
	} {
		if _, err := owner.Exec(ctx, tt.stmt, tt.args...); sqlState(err) != tt.state {
			t.Errorf("%s: %v, want state %q", tt.name, err, tt.state)
		}
	}
	if n := count(t, owner, `SELECT count(*) FROM mkb10_chapter`); n != 22 {
		t.Errorf("%d chapters, want 22", n)
	}
	var status string
	if err := owner.QueryRow(ctx, `SELECT status FROM mkb10_label WHERE label = 'Aterom'`).Scan(&status); err != nil || status != "draft" {
		t.Errorf("a synonym's status %q, %v; want draft", status, err)
	}
	// One active visit report per clinic; a draft beside it, and another clinic's, are allowed.
	const visitReport = `INSERT INTO document_template (organization_id, title, fields, kind, status)
		VALUES ($1, 'Placeholder report', '[{"key":"note","type":"text","label":"Placeholder"}]', 'visit-report', $2)`
	for _, step := range []struct{ org, status, state string }{
		{clinicA, "active", ""}, {clinicA, "draft", ""}, {clinicA, "active", "23505"}, {clinicB, "active", ""},
	} {
		if _, err := owner.Exec(ctx, visitReport, step.org, step.status); sqlState(err) != step.state {
			t.Errorf("a %s visit report of %s: %v, want state %q", step.status, step.org, err, step.state)
		}
	}
}

// The MKB-10 list is reference data: the application reads it in any scope and never writes it.
func TestVisitRecord_TheAppRoleOnlyReadsTheMKB10List(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	seedMKB10(t, owner)
	for _, q := range []string{
		"SELECT code FROM mkb10_code", "SELECT code FROM mkb10_label", "SELECT name FROM mkb10_chapter",
	} {
		if got := idsIn(t, app, map[string]string{}, q); len(got) == 0 {
			t.Errorf("%s: nothing, want the seeded rows", q)
		}
	}
	for _, stmt := range []string{
		`INSERT INTO mkb10_chapter (number, name) VALUES (1, 'X')`,
		`UPDATE mkb10_code SET source = 'X'`,
		`DELETE FROM mkb10_label`,
		`INSERT INTO mkb10_label (code, language, label) VALUES ('J00', 'bs', 'Placeholder')`,
	} {
		if err := execIn(t, app, map[string]string{"app.organization_id": clinicA}, stmt); sqlState(err) != "42501" {
			t.Errorf("%s = %v, want permission denied", stmt, err)
		}
	}
}

// A practitioner role's favourites are its clinic's: a clinic sees and writes only its own roles' favourites, of a
// code of the list; a patient, an account and a video room see none, and a favourite is never changed.
func TestVisitRecord_FavouritesAreTheClinics(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	_, dirs, _ := seedAppointments(t, owner)
	seedMKB10(t, owner)
	const add = `INSERT INTO diagnosis_favourite (practitioner_role_id, organization_id, code) VALUES ($1, $2, $3)`
	scopeA := map[string]string{"app.organization_id": clinicA}
	roleA, roleB := dirs[clinicA].role, dirs[clinicB].role
	if err := execIn(t, app, scopeA, add, roleA, clinicA, "L72"); err != nil {
		t.Fatalf("clinic A adds its role's favourite: %v", err)
	}
	if err := execIn(t, app, map[string]string{"app.organization_id": clinicB}, add, roleB, clinicB, "J00"); err != nil {
		t.Fatalf("clinic B adds its role's favourite: %v", err)
	}
	for _, tt := range []struct {
		name  string
		state string
		args  []any
	}{
		{"another clinic's favourite", "42501", []any{roleB, clinicB, "L72"}},
		{"another clinic's role as its own", "23503", []any{roleB, clinicA, "L72"}},
		{"a code not in the list", "23503", []any{roleA, clinicA, "Z99"}},
		{"the same code twice", "23505", []any{roleA, clinicA, "L72"}},
	} {
		if err := execIn(t, app, scopeA, add, tt.args...); sqlState(err) != tt.state {
			t.Errorf("%s: %v, want state %q", tt.name, err, tt.state)
		}
	}
	for _, tt := range []struct {
		name  string
		scope map[string]string
		want  []string
	}{
		{"clinic A", scopeA, []string{"L72"}},
		{"clinic B", map[string]string{"app.organization_id": clinicB}, []string{"J00"}},
		{"a patient with clinic A set", map[string]string{"app.patient_id": "c0000000-0000-4000-8000-000000000001", "app.organization_id": clinicA}, nil},
		{"an account with clinic A set", map[string]string{"app.account_id": "c0000000-0000-4000-8000-000000000002", "app.organization_id": clinicA}, nil},
		{"a video room with clinic A set", map[string]string{"app.video_room": "r_x", "app.organization_id": clinicA}, nil},
		{"no scope", map[string]string{}, nil},
	} {
		if got := idsIn(t, app, tt.scope, "SELECT code FROM diagnosis_favourite"); !slices.Equal(got, tt.want) {
			t.Errorf("%s sees %v, want %v", tt.name, got, tt.want)
		}
	}
	if err := execIn(t, app, scopeA, `UPDATE diagnosis_favourite SET code = 'J00'`); sqlState(err) != "42501" {
		t.Errorf("a favourite changed = %v, want permission denied", err)
	}
	if err := execIn(t, app, scopeA, `DELETE FROM diagnosis_favourite WHERE code = 'L72'`); err != nil {
		t.Errorf("clinic A removes its favourite: %v", err)
	}
	if n := count(t, owner, `SELECT count(*) FROM diagnosis_favourite`); n != 1 {
		t.Errorf("%d favourites after the removal, want clinic B's one", n)
	}
}

// seedMKB10 inserts, as the owner (salusctl's import), the codes J00, L72 and L72.0 with the source's two names of L72.
func seedMKB10(t *testing.T, owner *pgxpool.Pool) {
	t.Helper()
	_, err := owner.Exec(t.Context(), `INSERT INTO mkb10_code (code, position, chapter, level, parent_code, source, licence) VALUES
			('J00', 1, 10, 3, NULL, 'Synthetic source', 'Synthetic licence'),
			('L72', 2, 12, 3, NULL, 'Synthetic source', 'Synthetic licence'),
			('L72.0', 3, 12, 4, 'L72', 'Synthetic source', 'Synthetic licence');
		INSERT INTO mkb10_label (code, language, label, preferred, status) VALUES
			('L72', 'sr-Latn', 'Placeholder Serbian name', true, 'reviewed'),
			('L72', 'la', 'Placeholder Latin name', true, 'reviewed')`)
	if err != nil {
		t.Fatal(err)
	}
}
