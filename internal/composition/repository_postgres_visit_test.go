package composition_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/internal/composition"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// reportContent is a visit report template's content: a text and a diagnoses field, with a translation.
func reportContent() composition.TemplateContent {
	return composition.TemplateContent{
		Title: "Placeholder visit report", Language: "bs", Status: composition.TemplateActive, TypeCode: "34108-1",
		Fields: []composition.TemplateField{
			{Key: "anamnesis", Type: composition.FieldText, Label: "Placeholder history", Required: true},
			{Key: "diagnoses", Type: composition.FieldDiagnoses, Label: "Placeholder diagnoses", Required: true},
		},
		Translations: []composition.Translation{{Language: "en", Title: "Placeholder report", Fields: map[string]composition.FieldTexts{
			"anamnesis": {Label: "Placeholder history"}, "diagnoses": {Label: "Placeholder diagnoses"},
		}}},
	}
}

// A clinic made after the migration has no visit report template until its first report stores it, once: a second
// insert returns the first. Another clinic does not see it.
func TestVisitReport_StoresTheClinicsTemplateOnce(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	s, other := seedEncounter(t, owner), seedEncounter(t, owner)
	var first, again, read composition.Template
	err := inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
		if _, err := r.VisitReport(ctx, s.clinic); !errors.Is(err, composition.ErrTemplateNotFound) {
			return errors.New("a visit report before the first: " + errString(err))
		}
		var err error
		if first, err = r.InsertVisitReport(ctx, s.clinic, reportContent(), at); err != nil {
			return err
		}
		if again, err = r.InsertVisitReport(ctx, s.clinic, reportContent(), at.Add(time.Minute)); err != nil {
			return err
		}
		read, err = r.VisitReport(ctx, s.clinic)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || read.ID != first.ID || read.Status != composition.TemplateActive || len(read.Fields) != 2 ||
		read.Fields[1].Type != composition.FieldDiagnoses || len(read.Translations) != 1 || read.Translations[0].Language != "en" {
		t.Errorf("first %+v, again %s, read %+v", first, again.ID, read)
	}
	var kind string
	if err := owner.QueryRow(t.Context(), `SELECT kind FROM document_template WHERE id = $1`, first.ID).Scan(&kind); err != nil || kind != "visit-report" {
		t.Errorf("kind %q, %v", kind, err)
	}
	err = inClinic(t, app, other.clinic, func(ctx context.Context, r composition.Repository) error {
		_, err := r.VisitReport(ctx, s.clinic)
		return err
	})
	if !errors.Is(err, composition.ErrTemplateNotFound) {
		t.Errorf("another clinic: %v, want ErrTemplateNotFound", err)
	}
}

func errString(err error) string {
	if err == nil {
		return "none"
	}
	return err.Error()
}

// The open report is stored once and returned unchanged after; a save of its fields at the version read stores the
// diagnoses as its next version, and one at an older version is ErrVersionMismatch.
func TestOpenDraft_OpensOnceAndSavesAtTheVersionRead(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	s := seedEncounter(t, owner)
	var opened, reopened, saved composition.Draft
	var created [2]bool
	err := inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
		tpl, err := r.InsertVisitReport(ctx, s.clinic, reportContent(), at)
		if err != nil {
			return err
		}
		blank := composition.Draft{EncounterID: s.encounter, TemplateID: tpl.ID, Language: "bs", Title: tpl.Title, TypeCode: tpl.TypeCode}
		for _, f := range tpl.Fields {
			blank.Fields = append(blank.Fields, composition.DraftField{Type: f.Type, Label: f.Label, Required: f.Required, Field: composition.Field{Key: f.Key, Missing: true}})
		}
		if opened, created[0], err = r.OpenDraft(ctx, blank, at); err != nil {
			return err
		}
		if reopened, created[1], err = r.OpenDraft(ctx, blank, at.Add(time.Minute)); err != nil {
			return err
		}
		edit := reopened
		edit.Fields = slices.Clone(edit.Fields)
		edit.Fields[1].Field = composition.Field{Key: "diagnoses", Diagnoses: []composition.Diagnosis{{Code: "L72.0", Detail: "Placeholder"}, {Text: "Placeholder", Provisional: true}}}
		saved, err = r.SaveFields(ctx, edit, at.Add(2*time.Minute))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if created != [2]bool{true, false} || reopened.ID != opened.ID || reopened.VersionID != 1 || !reopened.UpdatedAt.Equal(at) {
		t.Errorf("opened %+v, reopened %+v, created %v", opened, reopened, created)
	}
	want := []composition.Diagnosis{{Code: "L72.0", Detail: "Placeholder"}, {Text: "Placeholder", Provisional: true}}
	if saved.VersionID != 2 || !slices.Equal(saved.Fields[1].Diagnoses, want) || saved.Fields[1].Missing || !saved.UpdatedAt.Equal(at.Add(2*time.Minute)) {
		t.Errorf("saved %+v", saved)
	}
	err = inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
		_, err := r.SaveFields(ctx, reopened, at)
		return err
	})
	if !errors.Is(err, composition.ErrVersionMismatch) {
		t.Errorf("a stale save: %v, want ErrVersionMismatch", err)
	}
}

// signIn signs d as the seed's role at when, with placeholder ids n.
func signIn(ctx context.Context, r composition.Repository, s seed, d composition.Draft, when time.Time, n string) (composition.Draft, error) {
	d.Status, d.SignedAt, d.SignerRoleID = composition.StatusFinal, when, s.role
	d.DocumentReferenceID, d.ProvenanceID = "d0c00000-0000-4000-8000-00000000000"+n, "9e000000-0000-4000-8000-00000000000"+n
	d.PDF = composition.PDF{KEKID: "k1", SHA1: bytes.Repeat([]byte{1}, 20), WrappedKey: []byte{2, 3}, Size: 1234}
	return r.Sign(ctx, d, when)
}

// VisitReportSigned is true only for a signed visit report: not without a report, not for the report's open draft,
// not for another signed document (plan visit-close, decision 1). The report is still signed after the visit was
// closed with a reason, which stays (decision 3).
func TestVisitReportSigned_OnlyASignedVisitReport(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	s := seedEncounter(t, owner)
	steps, err := signedBeforeTheReport(t, app, s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(t.Context(), `UPDATE encounter SET status = 'finished', class = 'AMB', period_end = now(),
			closed_reason = 'other', closed_note = 'Placeholder note' WHERE id = $1`, s.encounter); err != nil {
		t.Fatal(err)
	}
	err = inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
		drafts, err := r.Drafts(ctx, s.encounter)
		if err != nil {
			return err
		}
		for _, d := range drafts {
			if d.Status == composition.StatusPreliminary {
				if _, err := signIn(ctx, r, s, d, at.Add(time.Hour), "2"); err != nil {
					return err
				}
			}
		}
		ok, err := r.VisitReportSigned(ctx, s.encounter)
		steps = append(steps, ok)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(steps, []bool{false, false, false, true}) {
		t.Errorf("signed at each step %v, want false, false, false, then true once the report is signed after the close", steps)
	}
	var reason, note string
	if err := owner.QueryRow(t.Context(), `SELECT closed_reason, closed_note FROM encounter WHERE id = $1`, s.encounter).Scan(&reason, &note); err != nil ||
		reason != "other" || note != "Placeholder note" {
		t.Errorf("the reason after the sign %q %q, %v; want it kept", reason, note, err)
	}
	for _, id := range []string{"x", "00000000-0000-4000-8000-000000000000"} {
		err := inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
			ok, err := r.VisitReportSigned(ctx, id)
			if ok {
				return errors.New("signed")
			}
			return err
		})
		if err != nil {
			t.Errorf("VisitReportSigned(%s): %v, want false", id, err)
		}
	}
}

// signedBeforeTheReport gives VisitReportSigned for the seed's encounter without a report, with the report's open draft
// only, and with another document signed; it leaves the report's draft open.
func signedBeforeTheReport(t *testing.T, app *pgxpool.Pool, s seed) ([]bool, error) {
	t.Helper()
	var steps []bool
	err := inClinic(t, app, s.clinic, func(ctx context.Context, r composition.Repository) error {
		signed := func() error {
			ok, err := r.VisitReportSigned(ctx, s.encounter)
			steps = append(steps, ok)
			return err
		}
		if err := signed(); err != nil { // no report
			return err
		}
		doc, err := r.InsertTemplate(ctx, s.clinic, content(), at)
		if err != nil {
			return err
		}
		tpl, err := r.InsertVisitReport(ctx, s.clinic, reportContent(), at)
		if err != nil {
			return err
		}
		blank := composition.Draft{EncounterID: s.encounter, TemplateID: tpl.ID, Language: "bs", Title: tpl.Title, TypeCode: tpl.TypeCode}
		for _, f := range tpl.Fields {
			blank.Fields = append(blank.Fields, composition.DraftField{Type: f.Type, Label: f.Label, Required: f.Required, Field: composition.Field{Key: f.Key, Missing: true}})
		}
		if _, _, err := r.OpenDraft(ctx, blank, at); err != nil {
			return err
		}
		if err := signed(); err != nil { // the report's draft only
			return err
		}
		d, _, err := r.SaveDraft(ctx, draftOf(s.encounter, doc.ID), at)
		if err != nil {
			return err
		}
		if _, err := signIn(ctx, r, s, d, at.Add(time.Minute), "1"); err != nil {
			return err
		}
		return signed() // another document signed
	})
	return steps, err
}
