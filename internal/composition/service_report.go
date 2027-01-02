package composition

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/encounter"
	"github.com/Shmeeshmee/salus/pkg/pdfdoc"
)

// The limits of a diagnoses field (api/openapi.yaml VisitDiagnosis, DraftValue).
const (
	maxDiagnoses = 30
	maxDiagText  = 500
	maxDetail    = 1000
)

// mkb10Pattern is a code of the MKB-10 list: three places, or four with a dot (mkb10_code.code).
var mkb10Pattern = regexp.MustCompile(`^[A-Z][0-9]{2}(\.[0-9A-Z])?$`)

// visitReportContent is the visit report template a clinic gets with its first report, as migration 00088 gave the
// clinics that existed: fixed fields (docs/visit-record/SPEC.md decision 2), in Bosnian with the other staff
// languages.
func visitReportContent() TemplateContent {
	keys := []string{"anamnesis", "status", "tests", "diagnoses", "therapy", "follow_up", "note"}
	labels := map[string][]string{
		"bs":      {"Izvještaj o pregledu", "Anamneza", "Status", "Nalazi", "Dijagnoze", "Terapija", "Kontrola", "Napomena"},
		"hr":      {"Izvješće o pregledu", "Anamneza", "Status", "Nalazi", "Dijagnoze", "Terapija", "Kontrola", "Napomena"},
		"sr-Latn": {"Izvještaj o pregledu", "Anamneza", "Status", "Nalazi", "Dijagnoze", "Terapija", "Kontrola", "Napomena"},
		"sr-Cyrl": {"Извјештај о прегледу", "Анамнеза", "Статус", "Налази", "Дијагнозе", "Терапија", "Контрола", "Напомена"},
		"en":      {"Visit report", "History", "Examination", "Test results", "Diagnoses", "Therapy", "Follow-up", "Note"},
	}
	c := TemplateContent{Title: labels["bs"][0], Language: "bs", Status: TemplateActive, TypeCode: "34108-1"}
	for i, key := range keys {
		f := TemplateField{Key: key, Type: FieldText, Label: labels["bs"][i+1], Required: key == "anamnesis" || key == "status"}
		if key == "diagnoses" {
			f.Type, f.Required = FieldDiagnoses, true
		}
		c.Fields = append(c.Fields, f)
	}
	for _, lang := range []string{"hr", "sr-Latn", "sr-Cyrl", "en"} {
		tr := Translation{Language: lang, Title: labels[lang][0], Fields: make(map[string]FieldTexts, len(keys))}
		for i, key := range keys {
			tr.Fields[key] = FieldTexts{Label: labels[lang][i+1]}
		}
		c.Translations = append(c.Translations, tr)
	}
	return c
}

// OpenVisitReport opens the blank visit report of the encounter from its clinic's visit report template (created
// with the clinic's first report), or returns the open one, for the encounter's practitioner with the patient's
// active care consent. No transcript is read, so the transcription consent is not needed (decision 4). The report
// is in the template's original language. The creation (or the read of the open one) is audited, as is a new
// template.
//
// Refusals, audited: ErrNotFound, ErrForbidden, ErrConsentRequired.
func (s *Service) OpenVisitReport(ctx context.Context, c appointment.Caller, encounterID string) (Draft, error) {
	var d Draft
	var created bool
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		e := entry{c: c, interaction: auditevent.CodeCreate}
		enc, err := s.allowed(ctx, c, encounterID, false)
		if refused = refusal(err); refused != nil {
			e.reference, e.outcome = encounterRef(enc.ID), auditevent.OutcomeMinorFailure
			return s.record(ctx, e)
		}
		if err != nil {
			return err
		}
		t, err := s.visitReport(ctx, c, enc.OrganizationID)
		if err != nil {
			return err
		}
		if d, created, err = s.Repo.OpenDraft(ctx, blankDraft(enc, t), s.Clock.Now()); err != nil {
			return err
		}
		if !created {
			e.interaction = auditevent.CodeRead
		}
		e.reference, e.org = "Composition/"+d.ID, enc.OrganizationID
		return s.record(ctx, e)
	})
	if err := wrapErr("open visit report", err, refused); err != nil {
		return Draft{}, err
	}
	if created {
		s.publish(ctx, d)
	}
	return d, nil
}

// VisitReportSigned tells whether the encounter id has a signed visit report, read in the caller's transaction and
// scope, unaudited: for the finish of an in-person visit and the appointment's status rules (encounter.Reports, plan
// visit-close), which decide and audit themselves.
func (s *Service) VisitReportSigned(ctx context.Context, encounterID string) (bool, error) {
	signed, err := s.Repo.VisitReportSigned(ctx, encounterID)
	if err != nil {
		return false, fmt.Errorf("composition: visit report signed: %w", err)
	}
	return signed, nil
}

// visitReport returns the clinic's visit report template, storing it (audited) when the clinic has none yet.
func (s *Service) visitReport(ctx context.Context, c appointment.Caller, org string) (Template, error) {
	t, err := s.Repo.VisitReport(ctx, org)
	if !errors.Is(err, ErrTemplateNotFound) {
		return t, err
	}
	if t, err = s.Repo.InsertVisitReport(ctx, org, visitReportContent(), s.Clock.Now()); err != nil {
		return Template{}, err
	}
	return t, s.record(ctx, entry{c: c, interaction: auditevent.CodeCreate, template: true, org: org})
}

// blankDraft is the template's draft for the encounter with every field missing, in the template's language.
func blankDraft(enc encounter.Encounter, t Template) Draft {
	d := Draft{EncounterID: enc.ID, TemplateID: t.ID, Language: t.Language, Title: t.Title, TypeCode: t.TypeCode, Fields: make([]DraftField, len(t.Fields))}
	for i, f := range t.Fields {
		d.Fields[i] = DraftField{Field: Field{Key: f.Key, Missing: true}, Type: f.Type, Label: f.Label, Instruction: f.Instruction, Required: f.Required}
	}
	return d
}

// Save stores the values of the fields given in the draft id, read at version, as its next version, for its
// encounter's practitioner with the patient's active consent (no transcription consent needed): a value as it was
// keeps its sources, a typed one has none, an empty one is missing; the other fields keep theirs. Nothing is checked
// for completeness or confirmation until the sign. Audited, and the draft is pushed on the encounter's stream.
//
// Refusals, audited: ErrNotFound, ErrForbidden, ErrConsentRequired, ErrNotPreliminary (a signed report never
// changes), ErrVersionMismatch, and a *FieldsError of ErrInvalidValues (a value of no field, a field given twice, a
// value not of its field's type, a diagnosis with neither a code nor a text).
func (s *Service) Save(ctx context.Context, c appointment.Caller, id string, values []Value, version int32) (Draft, error) {
	var d Draft
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		cur, enc, r, err := s.signable(ctx, c, id, version)
		if refused = r; r != nil || err != nil {
			return err
		}
		if cur.Fields, refused = apply(cur.Fields, values, false); refused != nil {
			return s.record(ctx, entry{c: c, interaction: auditevent.CodeUpdate, reference: "Composition/" + cur.ID, outcome: auditevent.OutcomeMinorFailure})
		}
		if d, err = s.Repo.SaveFields(ctx, cur, s.Clock.Now()); err != nil {
			return err
		}
		return s.record(ctx, entry{c: c, interaction: auditevent.CodeUpdate, reference: "Composition/" + d.ID, org: enc.OrganizationID})
	})
	if err := wrapErr("save", err, refused); err != nil {
		return Draft{}, err
	}
	s.publish(ctx, d)
	return d, nil
}

// apply sets each field given a value to it, or returns the *FieldsError of ErrInvalidValues. With whole, every
// field needs a value (a sign); else the fields given none keep theirs (a save).
func apply(fields []DraftField, values []Value, whole bool) ([]DraftField, error) {
	byKey := make(map[string]Value, len(values))
	var bad []string
	unknown := false
	for _, v := range values {
		if _, twice := byKey[v.Key]; twice {
			bad = append(bad, v.Key)
		}
		byKey[v.Key] = v
		if !slices.ContainsFunc(fields, func(f DraftField) bool { return f.Key == v.Key }) {
			unknown = true
		}
	}
	out := slices.Clone(fields)
	for i, f := range out {
		v, ok := byKey[f.Key]
		switch {
		case !ok && whole:
			bad = append(bad, f.Key)
		case !ok, slices.Contains(bad, f.Key):
		default:
			field, typed := fieldOf(f, v)
			if !typed {
				bad = append(bad, f.Key)
			}
			out[i].Field = field
		}
	}
	if len(bad) > 0 || unknown {
		return nil, &FieldsError{Err: ErrInvalidValues, Keys: inOrder(fields, bad)}
	}
	return out, nil
}

// fieldOf returns the field f as the practitioner's value v leaves it, and false when v is not of f's type.
func fieldOf(f DraftField, v Value) (Field, bool) {
	if f.Type == FieldDiagnoses {
		ds, ok := diagnosesOf(v)
		switch {
		case !ok:
			return Field{}, false
		case len(ds) == 0:
			return Field{Key: f.Key, Missing: true}, true
		}
		return Field{Key: f.Key, Diagnoses: ds}, true
	}
	if strings.TrimSpace(v.Value) == "" {
		return Field{Key: f.Key, Missing: true}, true
	}
	value, typed := normalise(f.Type, v.Value)
	switch {
	case !typed:
		return Field{}, false
	case value == f.Value && !f.Missing:
		return f.Field, true
	}
	return Field{Key: f.Key, Value: value}, true
}

// diagnosesOf returns a diagnoses field's value, each diagnosis trimmed and its code upper-cased, and false when it is
// not one: a text value, more than maxDiagnoses, or a diagnosis with neither a code of the list's form nor a text (a
// code is not needed: decision 7), over its limits, or with a letter the PDF cannot set.
func diagnosesOf(v Value) ([]Diagnosis, bool) {
	if strings.TrimSpace(v.Value) != "" {
		return nil, false
	}
	if v.Diagnoses == nil {
		return nil, true
	}
	in := *v.Diagnoses
	if len(in) > maxDiagnoses {
		return nil, false
	}
	out := make([]Diagnosis, len(in))
	for i, dg := range in {
		dg.Code = strings.ToUpper(strings.TrimSpace(dg.Code))
		dg.Text, dg.Detail = strings.TrimSpace(dg.Text), strings.TrimSpace(dg.Detail)
		switch {
		case dg.Code == "" && dg.Text == "",
			dg.Code != "" && !mkb10Pattern.MatchString(dg.Code),
			chars(dg.Text) > maxDiagText, chars(dg.Detail) > maxDetail,
			!pdfdoc.Supported(dg.Text + dg.Detail):
			return nil, false
		}
		out[i] = dg
	}
	return out, true
}
