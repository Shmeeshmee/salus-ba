package composition_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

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
