package composition_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/composition"
	"github.com/Shmeeshmee/salus/internal/condition"
	"github.com/Shmeeshmee/salus/pkg/llm"
)

// reportKeys are the visit report's fixed fields in their order (docs/visit-record/SPEC.md decision 2).
var reportKeys = []string{"anamnesis", "status", "tests", "diagnoses", "therapy", "follow_up", "note"}

// withoutTranscription makes the practitioner's attendance one with the care consent but no transcription consent.
func (f *fixture) withoutTranscription() {
	a := attendance(true, false, true)
	a.TranscriptionConsent = false
	f.encounters.attendances[practAcc] = []appointment.Attendance{a}
}

// report opens the visit report as the practitioner, without the transcription consent, and clears what was
// recorded.
func (f *fixture) report(t *testing.T) composition.Draft {
	t.Helper()
	f.withoutTranscription()
	d, err := f.svc.OpenVisitReport(t.Context(), pract, encA)
	if err != nil {
		t.Fatal(err)
	}
	f.audit.events, f.publisher.envelopes, f.publisher.streams = nil, nil, nil
	return d
}

// diags is a diagnoses value.
func diags(ds ...composition.Diagnosis) composition.Value {
	return composition.Value{Key: "diagnoses", Diagnoses: &ds}
}

// reportValues are a whole report: the two required texts, a main coded diagnosis with a detail, a suspected one
// without a code, and the rest empty. Placeholders.
func reportValues() []composition.Value {
	return []composition.Value{
		{Key: "anamnesis", Value: "Placeholder history"},
		{Key: "status", Value: "Placeholder examination"},
		{Key: "tests", Value: ""},
		diags(
			composition.Diagnosis{Code: "l72.0", Detail: "Placeholder detail"},
			composition.Diagnosis{Text: "Placeholder diagnosis without a code", Provisional: true},
		),
		{Key: "therapy", Value: ""},
		{Key: "follow_up", Value: ""},
		{Key: "note", Value: ""},
	}
}

// The practitioner opens a blank visit report with the care consent only: no transcript is read, the clinic's
// first report creates its visit report template with the fixed fields, every field is missing, and the creations
// are audited. Opening it again returns the same report, audited as a read, and creates no second template.
func TestOpenVisitReport_OpensABlankReportWithoutTranscriptionConsent(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withoutTranscription()

	d, err := f.svc.OpenVisitReport(t.Context(), pract, encA)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != composition.StatusPreliminary || d.EncounterID != encA || d.Language != "bs" || d.TypeCode != "34108-1" || d.VersionID != 1 {
		t.Fatalf("OpenVisitReport() = %+v", d)
	}
	var keys []string
	for _, fl := range d.Fields {
		keys = append(keys, fl.Key)
		if !fl.Missing || fl.Value != "" || fl.Diagnoses != nil {
			t.Errorf("field %s = %+v, want missing", fl.Key, fl.Field)
		}
		if want := fl.Key == "anamnesis" || fl.Key == "status" || fl.Key == "diagnoses"; fl.Required != want {
			t.Errorf("field %s required = %v", fl.Key, fl.Required)
		}
	}
	if !slices.Equal(keys, reportKeys) || d.Fields[3].Type != composition.FieldDiagnoses {
		t.Errorf("fields %v, diagnoses type %s", keys, d.Fields[3].Type)
	}
	if f.transcripts.calls != 0 || len(f.drafter.Calls()) != 0 {
		t.Errorf("%d transcript reads, %d drafts asked; want none", f.transcripts.calls, len(f.drafter.Calls()))
	}
	if codes := f.codes(); !slices.Equal(codes, []string{"create 0 ", "create 0 Composition/" + d.ID}) || f.audit.events[0].EntityName != "document_template" {
		t.Errorf("audit = %q, want the template's and the report's creation", codes)
	}
	if len(f.publisher.envelopes) != 1 {
		t.Errorf("%d pushes, want the new report's", len(f.publisher.envelopes))
	}

	f.audit.events = nil
	again, err := f.svc.OpenVisitReport(t.Context(), pract, encA)
	if err != nil || again.ID != d.ID || again.VersionID != 1 || len(f.repo.templates) != 1 || len(f.repo.drafts) != 1 {
		t.Errorf("again: %+v, %v; %d templates, %d drafts", again, err, len(f.repo.templates), len(f.repo.drafts))
	}
	if codes := f.codes(); !slices.Equal(codes, []string{"read 0 Composition/" + d.ID}) {
		t.Errorf("audit = %q, want the open report's read", codes)
	}
}

// Only the encounter's practitioner with the patient's active care consent opens a report; a refusal is audited
// and stores nothing.
func TestOpenVisitReport_Refusals(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		want   error
		enc    string
		c      appointment.Caller
		active bool
	}{
		"another practitioner": {composition.ErrForbidden, encA, pract2, true},
		"the admin":            {composition.ErrForbidden, encA, admin, true},
		"the patient":          {composition.ErrForbidden, encA, me, true},
		"no consent":           {composition.ErrConsentRequired, encA, pract, false},
		"no such encounter":    {composition.ErrNotFound, unknownID, pract, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			f.encounters.attendances[practAcc] = []appointment.Attendance{attendance(true, false, tc.active)}

			if _, err := f.svc.OpenVisitReport(t.Context(), tc.c, tc.enc); !errors.Is(err, tc.want) {
				t.Fatalf("OpenVisitReport() = %v, want %v", err, tc.want)
			}
			if len(f.repo.drafts)+len(f.repo.templates) != 0 || len(f.audit.events) != 1 || f.audit.events[0].Outcome == 0 {
				t.Errorf("%d drafts, %d templates, audit %q", len(f.repo.drafts), len(f.repo.templates), f.codes())
			}
		})
	}
}

// A save stores the fields given as the next version, typed values without sources and the diagnoses in their
// order; the others keep theirs, and nothing is checked for completeness. A save at an older version is refused,
// audited, and changes nothing.
func TestSave_StoresTheFieldsGivenAndRefusesAStaleVersion(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	d := f.report(t)

	got, err := f.svc.Save(t.Context(), pract, d.ID, []composition.Value{
		{Key: "anamnesis", Value: "  Placeholder history  "},
		diags(composition.Diagnosis{Code: " j06.9 "}),
	}, d.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.VersionID != 2 || got.Fields[0].Value != "Placeholder history" || got.Fields[0].Missing || !got.Fields[1].Missing ||
		got.Fields[3].Missing || !slices.Equal(got.Fields[3].Diagnoses, []composition.Diagnosis{{Code: "J06.9"}}) {
		t.Fatalf("Save() = %+v", got.Fields)
	}
	if codes := f.codes(); !slices.Equal(codes, []string{"update 0 Composition/" + d.ID}) || len(f.publisher.envelopes) != 1 {
		t.Errorf("audit = %q, %d pushes", codes, len(f.publisher.envelopes))
	}

	f.audit.events = nil
	_, err = f.svc.Save(t.Context(), pract, d.ID, []composition.Value{{Key: "anamnesis", Value: "Placeholder overwritten"}}, d.VersionID)
	if !errors.Is(err, composition.ErrVersionMismatch) {
		t.Fatalf("a stale save: %v, want ErrVersionMismatch", err)
	}
	if cur := f.repo.drafts[d.ID]; cur.VersionID != 2 || cur.Fields[0].Value != "Placeholder history" {
		t.Errorf("after a stale save: version %d, anamnesis %q", cur.VersionID, cur.Fields[0].Value)
	}
	if len(f.audit.events) != 1 || f.audit.events[0].Outcome == 0 {
		t.Errorf("audit = %q, want the refusal", f.codes())
	}
}

// A save of a value that is not its field's names the field and changes nothing: a diagnosis with neither a code
// nor a text, a code not of the list's form, a text for the diagnoses, a field of no draft's, one given twice.
func TestSave_RefusesInvalidValues(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		values []composition.Value
		keys   []string
	}{
		"neither code nor text": {[]composition.Value{diags(composition.Diagnosis{Detail: "Placeholder detail"})}, []string{"diagnoses"}},
		"not a code":            {[]composition.Value{diags(composition.Diagnosis{Code: "L72.01"})}, []string{"diagnoses"}},
		"a text value":          {[]composition.Value{{Key: "diagnoses", Value: "L72"}}, []string{"diagnoses"}},
		"no such field":         {[]composition.Value{{Key: "findings", Value: "Placeholder"}}, nil},
		"twice":                 {[]composition.Value{{Key: "note", Value: "a"}, {Key: "note", Value: "b"}}, []string{"note"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			d := f.report(t)

			_, err := f.svc.Save(t.Context(), pract, d.ID, tc.values, d.VersionID)
			var fe *composition.FieldsError
			if !errors.Is(err, composition.ErrInvalidValues) || !errors.As(err, &fe) || !slices.Equal(fe.Keys, tc.keys) {
				t.Fatalf("Save() = %v, want ErrInvalidValues for %v", err, tc.keys)
			}
			if f.repo.drafts[d.ID].VersionID != 1 || len(f.audit.events) != 1 || f.audit.events[0].Outcome == 0 {
				t.Errorf("version %d, audit %q", f.repo.drafts[d.ID].VersionID, f.codes())
			}
		})
	}
}

// A signed report never changes: a save is refused.
func TestSave_RefusesASignedReport(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	d := f.report(t)
	signed, err := f.svc.Sign(t.Context(), pract, d.ID, reportValues(), d.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Save(t.Context(), pract, d.ID, []composition.Value{{Key: "note", Value: "Placeholder"}}, signed.VersionID); !errors.Is(err, composition.ErrNotPreliminary) {
		t.Errorf("Save() = %v, want ErrNotPreliminary", err)
	}
}

// A report typed by hand is signed without the transcription consent. Its diagnoses become Conditions through the
// port, ranked in their order (the main one first): a coded one confirmed with its detail, one without a code with
// its own text, provisional as it was suspected. The statistics are refreshed for the confirmed coded one.
func TestSign_AReportWithoutTranscriptionConsent(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	d := f.report(t)

	got, err := f.svc.Sign(t.Context(), pract, d.ID, reportValues(), d.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != composition.StatusFinal || f.transcripts.calls != 0 {
		t.Fatalf("status %s, %d transcript reads", got.Status, f.transcripts.calls)
	}
	if len(f.conditions.recorded) != 2 {
		t.Fatalf("recorded %+v, want two Conditions", f.conditions.recorded)
	}
	base := condition.Condition{
		RecordedAt: now, OrganizationID: clinicA, PatientID: patientA, EncounterID: encA, DocumentID: d.ID,
		PractitionerRoleID: roleA1, FieldKey: "diagnoses",
	}
	main, second := base, base
	main.ID, main.Code, main.Detail, main.VerificationStatus, main.Rank = f.conditions.recorded[0].ID, "L72.0", "Placeholder detail", condition.VerificationConfirmed, 1
	second.ID, second.Text, second.VerificationStatus, second.Rank = f.conditions.recorded[1].ID, "Placeholder diagnosis without a code", condition.VerificationProvisional, 2
	if f.conditions.recorded[0] != main || f.conditions.recorded[1] != second {
		t.Errorf("recorded\n%+v\n%+v\nwant\n%+v\n%+v", f.conditions.recorded[0], f.conditions.recorded[1], main, second)
	}
	if len(f.jobs.refreshes) != 1 {
		t.Errorf("refreshes %v, want one", f.jobs.refreshes)
	}
	if pdf := f.openPDF(t, got); len(pdf) == 0 {
		t.Error("no PDF")
	}
}

// A diagnosis without a code is the practitioner's choice and signs with its own text; being uncounted by the
// statistics (decision 8), it refreshes none.
func TestSign_ADiagnosisWithoutACode(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	d := f.report(t)
	values := reportValues()
	values[3] = diags(composition.Diagnosis{Text: "  Placeholder diagnosis  "})

	if _, err := f.svc.Sign(t.Context(), pract, d.ID, values, d.VersionID); err != nil {
		t.Fatal(err)
	}
	if len(f.conditions.recorded) != 1 || f.conditions.recorded[0].Code != "" || f.conditions.recorded[0].Text != "Placeholder diagnosis" ||
		f.conditions.recorded[0].VerificationStatus != condition.VerificationConfirmed || f.conditions.recorded[0].Rank != 1 {
		t.Errorf("recorded %+v", f.conditions.recorded)
	}
	if len(f.jobs.refreshes) != 0 {
		t.Errorf("refreshes %v, want none", f.jobs.refreshes)
	}
}

// A report is not signed without a diagnosis, nor without its required texts; a diagnosis with neither a code nor a
// text is refused as invalid. Each refusal names the fields and signs nothing.
func TestSign_RefusesAMissingDiagnosis(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		edit func(v []composition.Value)
		want error
		keys []string
	}{
		"no diagnosis":       {func(v []composition.Value) { v[3] = diags() }, composition.ErrRequiredMissing, []string{"diagnoses"}},
		"diagnoses left out": {func(v []composition.Value) { v[3] = composition.Value{Key: "diagnoses"} }, composition.ErrRequiredMissing, []string{"diagnoses"}},
		"no anamnesis":       {func(v []composition.Value) { v[0].Value = " " }, composition.ErrRequiredMissing, []string{"anamnesis"}},
		"an empty diagnosis": {func(v []composition.Value) { v[3] = diags(composition.Diagnosis{Code: "L72"}, composition.Diagnosis{}) }, composition.ErrInvalidValues, []string{"diagnoses"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			d := f.report(t)
			values := reportValues()
			tc.edit(values)

			_, err := f.svc.Sign(t.Context(), pract, d.ID, values, d.VersionID)
			var fe *composition.FieldsError
			if !errors.Is(err, tc.want) || !errors.As(err, &fe) || !slices.Equal(fe.Keys, tc.keys) {
				t.Fatalf("Sign() = %v, want %v for %v", err, tc.want, tc.keys)
			}
			if f.repo.drafts[d.ID].Status != composition.StatusPreliminary || len(f.conditions.recorded) != 0 || len(f.store.objects) != 0 {
				t.Errorf("status %s, %d Conditions, %d objects", f.repo.drafts[d.ID].Status, len(f.conditions.recorded), len(f.store.objects))
			}
		})
	}
}

// Drafting a visit report from the transcript leaves its diagnoses to the practitioner: the model is not asked for
// them, and a value it gives anyway is not taken.
func TestGenerate_LeavesAVisitReportsDiagnosesToThePractitioner(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	d := f.report(t)
	f.encounters.attendances[practAcc] = []appointment.Attendance{attendance(true, false, true)}
	f.drafter.Fields = map[string]llm.DraftField{
		"anamnesis": {Value: "Placeholder history", SourceIDs: []string{seg1}},
		"diagnoses": {Value: "L72.0", SourceIDs: []string{seg2}},
	}

	got, err := generate(t, f, pract, d.TemplateID, "")
	if err != nil {
		t.Fatal(err)
	}
	calls := f.drafter.Calls()
	if len(calls) != 1 || slices.ContainsFunc(calls[0].Fields, func(s llm.FieldSpec) bool { return s.Key == "diagnoses" }) || len(calls[0].Fields) != len(reportKeys)-1 {
		t.Errorf("asked the model %+v", calls)
	}
	if got.Fields[0].Missing || !got.Fields[3].Missing || got.Fields[3].Value != "" {
		t.Errorf("fields %+v", got.Fields)
	}
}
