package history_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/Shmeeshmee/salus/internal/composition"
	"github.com/Shmeeshmee/salus/internal/condition"
	"github.com/Shmeeshmee/salus/internal/encounter"
	"github.com/Shmeeshmee/salus/internal/history"
)

// The patient's earlier diagnoses at the practitioner's clinic are the Conditions of the visits of their history that
// are the clinic's own, uncoded and suspected ones with their text and detail: a shared visit of another clinic is
// not asked for. Audited as a search of the patient, in the transaction.
func TestEarlierDiagnoses_GivesTheClinicsDiagnosesOfTheHistorysVisits(t *testing.T) {
	t.Parallel()
	f := newPractFixture()
	main := condition.Condition{ID: "c1000000-0000-4000-8000-0000000000c1", OrganizationID: pvClinicA, EncounterID: visit1, Code: "J06.9",
		VerificationStatus: condition.VerificationConfirmed, Rank: 1, RecordedAt: pvDay(1, 10)}
	uncoded := condition.Condition{ID: "c2000000-0000-4000-8000-0000000000c2", OrganizationID: pvClinicA, EncounterID: visit1,
		Text: "Placeholder diagnosis text", Detail: "Placeholder detail", VerificationStatus: condition.VerificationProvisional, Rank: 2, RecordedAt: pvDay(1, 10)}
	f.conditions.earlier = map[string][]condition.Condition{visit1: {main, uncoded}, visit2: {{ID: "c3000000-0000-4000-8000-0000000000c3", OrganizationID: pvClinicB, Code: "I10"}}}
	got, err := f.svc.EarlierDiagnoses(t.Context(), pvPract, pvPatientA)
	if err != nil || !reflect.DeepEqual(got, []condition.Condition{main, uncoded}) {
		t.Fatalf("EarlierDiagnoses = %+v, %v; want visit 1's two", got, err)
	}
	if !slices.Equal(f.conditions.asked, []string{visit1}) {
		t.Errorf("asked the conditions for %v, want visit 1 only", f.conditions.asked)
	}
	if want := []string{"history search-type Patient/" + pvPatientA}; !slices.Equal(*f.log, want) {
		t.Errorf("audit log %q, want %q", *f.log, want)
	}
}

// Without a history of the patient nothing is read and the refusal is audited without the patient; a failure of the
// conditions rolls the view back.
func TestEarlierDiagnoses_RefusesWithoutAHistory(t *testing.T) {
	t.Parallel()
	f := newPractFixture()
	f.encounters.err = encounter.ErrNotFound
	if got, err := f.svc.EarlierDiagnoses(t.Context(), pvPract, pvPatientA); !errors.Is(err, history.ErrNotFound) || got != nil {
		t.Errorf("EarlierDiagnoses = %v, %v; want ErrNotFound", got, err)
	}
	if want := []string{"history search-type "}; !slices.Equal(*f.log, want) || len(f.conditions.asked) != 0 {
		t.Errorf("audit log %q, asked %v; want only the refusal", *f.log, f.conditions.asked)
	}
	f = newPractFixture()
	f.conditions.err = errPvBackend
	if _, err := f.svc.EarlierDiagnoses(t.Context(), pvPract, pvPatientA); !errors.Is(err, errPvBackend) || len(f.audit.events) != 0 {
		t.Errorf("conditions down: %v, %d events; want the failure, none", err, len(f.audit.events))
	}
}

// A visit report's diagnoses field shows each diagnosis in order with its text, detail and suspicion: confirmed only
// by a confirmed Condition of the field and code, a suspected one never.
func TestForPractitioner_ShowsAVisitReportsDiagnoses(t *testing.T) {
	t.Parallel()
	f := newPractFixture()
	ds := []composition.Diagnosis{
		{Code: "J06.9", Detail: "Placeholder detail"},
		{Text: "Placeholder diagnosis text"},
		{Code: "I10", Provisional: true},
	}
	f.compositions.signed[visit1][0].Fields = []composition.DraftField{
		{Type: composition.FieldDiagnoses, Label: "Placeholder diagnoses", Field: composition.Field{Key: "diagnoses", Diagnoses: ds}},
		{Type: composition.FieldDiagnoses, Label: "Placeholder empty", Field: composition.Field{Key: "none", Diagnoses: []composition.Diagnosis{}}},
	}
	f.conditions.confirmed = map[string][]condition.FieldCode{doc1: {{Key: "diagnoses", Code: "J06.9"}, {Key: "diagnoses", Code: ""}, {Key: "diagnoses", Code: "I10"}}}
	got, err := f.svc.ForPractitioner(t.Context(), pvPract, pvPatientA, history.Cursor{}, 1)
	if err != nil || len(got.Items) != 1 {
		t.Fatalf("ForPractitioner() = %v, %v", refs(got.Items), err)
	}
	want := []history.Diagnosis{
		{Code: "J06.9", Label: "Placeholder diagnoses", Detail: "Placeholder detail", Confirmed: true},
		{Label: "Placeholder diagnoses", Text: "Placeholder diagnosis text", Confirmed: true},
		{Code: "I10", Label: "Placeholder diagnoses", Provisional: true},
	}
	if !reflect.DeepEqual(got.Items[0].Diagnoses, want) {
		t.Errorf("diagnoses %+v,\nwant %+v", got.Items[0].Diagnoses, want)
	}
}
