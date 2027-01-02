//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The MKB-10 list (assets/mkb10) is loaded once per run, before the first journey's clinic, with salusctl as the
// operator loads it (make mkb10-import): the diagnosis picker of the documents and of the visit report searches it.
var mkb10Load = sync.OnceValues(func() (string, error) {
	out, err := exec.CommandContext(context.Background(), mkb10Salusctl, "mkb10", "import", "-source", mkb10Source, "-licence", mkb10Licence, "../../assets/mkb10/mkb10.csv").CombinedOutput()
	if err != nil {
		return string(out), err
	}
	more, err := exec.CommandContext(context.Background(), mkb10Salusctl, "mkb10", "import-synonyms", "../../assets/mkb10/synonyms.csv").CombinedOutput()
	return string(out) + string(more), err
})

// mkb10Salusctl is salusctl as make e2e builds it (E2E_SALUSCTL), set by mkb10List before the load.
var mkb10Salusctl string

const (
	mkb10Source  = `Institut za javno zdravlje Srbije "Dr Milan Jovanović Batut", MKB-10 2010 (MKB102010Knjiga1errata2017.xls), data.gov.rs`
	mkb10Licence = "data.gov.rs open data terms, https://data.gov.rs/sr/terms/"
)

// mkb10List loads the MKB-10 list into the stack, once per run; a failed load fails every journey that needs it.
func mkb10List(t *testing.T) {
	t.Helper()
	if mkb10Salusctl == "" {
		mkb10Salusctl = env(t, "E2E_SALUSCTL")
	}
	if out, err := mkb10Load(); err != nil {
		t.Fatalf("salusctl mkb10 import: %v: %s", err, out)
	}
}

// visitDraft is the Draft schema as the journey reads it.
type visitDraft struct {
	DraftID   string `json:"draft_id"`
	Status    string
	Fields    []visitField
	VersionID int32 `json:"version_id"`
}

type visitField struct {
	Key       string
	Value     string
	Diagnoses []struct{ Code, Text, Detail string }
	Missing   bool
}

func (d visitDraft) field(key string) visitField {
	for _, f := range d.Fields {
		if f.Key == key {
			return f
		}
	}
	return visitField{}
}

// TestVisitReport_ThePatientArrivesTheDoctorWritesTheReportWithADiagnosisAndThePatientOpensThePDF (plan
// visit-record, #155 #156): a patient books an in-person visit; at the front desk the receptionist marks the arrival
// and is refused every route of the visit report and the diagnoses; the practitioner starts the visit, opens the
// blank report, types the anamnesis, opens it again (a reload) and finds the typed text, finds a diagnosis typed with
// a spelling mistake in the MKB-10 list, signs the report with it and finishes the visit; the diagnosis is then
// among the practitioner's recent codes and the patient's earlier ones, and the patient opens the signed PDF.
func TestVisitReport_ThePatientArrivesTheDoctorWritesTheReportWithADiagnosisAndThePatientOpensThePDF(t *testing.T) {
	clinic := newBookableClinic(t)
	atTheClinic(t, clinic)
	p := newPatientWithProfile(t)
	appt := p.bookFirstTime(clinic)
	deskAddr := email(t, "reception")
	clinic.admin.must(http.StatusCreated, http.MethodPost, "/invites", map[string]string{"email": deskAddr, "role": "reception"}, nil)
	desk, _ := enrolFromInvite(t, deskAddr)
	desk.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appt.ID+"/arrive", nil, nil)

	doctor := clinic.practitioner
	var started, again struct{ ID, Class, Status string }
	doctor.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appt.ID+"/visit", nil, &started)
	doctor.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appt.ID+"/visit", nil, &again)
	if started.Class != "AMB" || started.Status != "in-progress" || again.ID != started.ID {
		t.Fatalf("the started visit = %+v, then %+v; want one in-progress AMB encounter", started, again)
	}
	var report visitDraft
	doctor.must(http.StatusOK, http.MethodPost, "/encounters/"+started.ID+"/visit-report", nil, &report)
	if report.Status != "preliminary" || !report.field("anamnesis").Missing {
		t.Fatalf("the blank report = %+v", report)
	}
	doctor.mustWith(ifMatch(int(report.VersionID)), http.StatusOK, http.MethodPatch, "/drafts/"+report.DraftID,
		map[string]any{"fields": []map[string]any{{"key": "anamnesis", "value": "Placeholder history typed in the e2e journey"}}}, &report)
	var reloaded visitDraft
	doctor.must(http.StatusOK, http.MethodPost, "/encounters/"+started.ID+"/visit-report", nil, &reloaded)
	if reloaded.DraftID != report.DraftID || reloaded.field("anamnesis").Value != "Placeholder history typed in the e2e journey" {
		t.Fatalf("the report after a reload = %+v, want the typed anamnesis on the same draft", reloaded)
	}

	code := findDiagnosis(t, doctor, "apendicitis akuta", "K35") // Appendicitis acuta, misspelled the local way
	signed := visitDraft{}
	status, raw := doctor.send(ifMatch(int(reloaded.VersionID)), http.MethodPost, "/drafts/"+report.DraftID+"/sign", map[string]any{"fields": []map[string]any{
		{"key": "anamnesis", "value": "Placeholder history typed in the e2e journey"},
		{"key": "status", "value": "Placeholder examination"},
		{"key": "tests", "value": ""},
		{"key": "diagnoses", "value": "", "diagnoses": []map[string]any{{"code": code, "detail": "Placeholder detail"}}},
		{"key": "therapy", "value": ""},
		{"key": "follow_up", "value": ""},
		{"key": "note", "value": ""},
	}})
	if status != http.StatusOK {
		t.Fatalf("POST /drafts/%s/sign = %d %s, want 200", report.DraftID, status, raw)
	}
	if err := json.Unmarshal(raw, &signed); err != nil {
		t.Fatal(err)
	}
	if signed.Status != "final" || len(signed.field("diagnoses").Diagnoses) != 1 || signed.field("diagnoses").Diagnoses[0].Code != code {
		t.Fatalf("the signed report = %+v", signed)
	}
	var finished struct{ ID, Status string }
	doctor.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appt.ID+"/visit/finish", nil, &finished)
	if finished.ID != started.ID || finished.Status != "finished" {
		t.Errorf("the finished visit = %+v", finished)
	}
	if status := p.appointment(appt.ID).Status; status != "fulfilled" {
		t.Errorf("the appointment after the visit is %q, want fulfilled", status)
	}
	doctorsListsHoldTheDiagnosis(t, doctor, p.patientID, code)
	deskIsRefusedTheVisitRecord(t, desk, appt.ID, started.ID, report.DraftID, p.patientID)
	patientOpensTheVisitReport(t, clinic, p, started.ID)
}

// findDiagnosis searches the MKB-10 list for q as the picker does and returns want, which must come first.
func findDiagnosis(t *testing.T, doctor *api, q, want string) string {
	t.Helper()
	var found struct {
		Diagnoses []struct {
			Code    string
			Chapter struct{ Number int }
		}
	}
	doctor.must(http.StatusOK, http.MethodGet, "/terminology/diagnoses?"+url.Values{"q": {q}, "limit": {"5"}}.Encode(), nil, &found)
	if len(found.Diagnoses) == 0 || found.Diagnoses[0].Code != want {
		t.Fatalf("the search for %q = %+v, want %s first", q, found.Diagnoses, want)
	}
	return want
}

// doctorsListsHoldTheDiagnosis: the signed code is among the practitioner's recent codes and the patient's earlier
// diagnoses at the clinic.
func doctorsListsHoldTheDiagnosis(t *testing.T, doctor *api, patientID, code string) {
	t.Helper()
	var mine struct {
		Recent  []struct{ Code string }
		Patient []struct{ Code string }
	}
	doctor.must(http.StatusOK, http.MethodGet, "/me/diagnoses?patient="+patientID, nil, &mine)
	has := func(list []struct{ Code string }) bool {
		return slices.ContainsFunc(list, func(d struct{ Code string }) bool { return d.Code == code })
	}
	if !has(mine.Recent) || !has(mine.Patient) {
		t.Errorf("the practitioner's lists = %+v, want %s among the recent and the patient's earlier diagnoses", mine, code)
	}
}

// deskIsRefusedTheVisitRecord: the receptionist is refused every route of the visit report and the diagnoses, on the
// clinic's own visit, report and patient, with none of the patient's data.
func deskIsRefusedTheVisitRecord(t *testing.T, desk *api, appointmentID, encounterID, draftID, patientID string) {
	t.Helper()
	for _, r := range []struct{ method, path string }{
		{http.MethodPost, "/clinic/appointments/" + appointmentID + "/visit"},
		{http.MethodPost, "/clinic/appointments/" + appointmentID + "/visit/finish"},
		{http.MethodPost, "/encounters/" + encounterID + "/visit-report"},
		{http.MethodPatch, "/drafts/" + draftID},
		{http.MethodGet, "/terminology/diagnoses?q=apendicitis"},
		{http.MethodGet, "/terminology/diagnoses/browse"},
		{http.MethodGet, "/me/diagnoses?patient=" + patientID},
		{http.MethodPut, "/me/diagnoses/favourites/K35"},
		{http.MethodDelete, "/me/diagnoses/favourites/K35"},
	} {
		var body any
		header := http.Header{}
		if r.method == http.MethodPatch {
			header.Set("If-Match", `W/"1"`)
			body = map[string]any{"fields": []map[string]any{{"key": "note", "value": "Placeholder"}}}
		}
		code, raw := desk.send(header, r.method, r.path, body)
		if code != http.StatusForbidden && code != http.StatusNotFound {
			t.Errorf("%s %s as the receptionist = %d %s, want a refusal", r.method, r.path, code, raw)
		}
		if bytes.Contains(raw, []byte("Syntheticova")) || bytes.Contains(raw, []byte("Placeholder history")) {
			t.Errorf("%s %s as the receptionist: the body holds the patient's data", r.method, r.path)
		}
	}
}

// patientOpensTheVisitReport: the e-mail that a document is ready names the clinic; the encounter's search finds the
// signed report; its PDF downloads.
func patientOpensTheVisitReport(t *testing.T, clinic *bookableClinic, p *patient, encounterID string) {
	t.Helper()
	if text := mailText(t, p.addr, "A document from your appointment is ready"); !strings.Contains(text, clinic.name) {
		t.Errorf("the document e-mail does not name the clinic:\n%s", text)
	}
	var found struct {
		Entry []struct{ Resource struct{ ID string } }
	}
	p.must(http.StatusOK, http.MethodGet, "/fhir/R4/DocumentReference?encounter="+encounterID, nil, &found)
	if len(found.Entry) != 1 {
		t.Fatalf("the patient's documents of the visit = %+v, want the signed report", found)
	}
	status, pdf := p.send(nil, http.MethodGet, "/document-references/"+found.Entry[0].Resource.ID+"/content", nil)
	if status != http.StatusOK || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Errorf("the patient's PDF of the visit report = %d, %d bytes", status, len(pdf))
	}
}
