//go:build e2e

package e2e_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestVisitClose_TheDoctorClosesAVisitThePatientLeftSignsItsReportAfterAndOnlyTheAdminSeesTheReason (plan visit-close,
// #168): the patient arrives at the clinic for an in-person visit; at 390 px the practitioner starts it, finds "Finish
// visit" off until the report is signed, types the anamnesis and closes the visit because the patient left; the reason
// and the report, open to write, are still there after a reload. The practitioner then signs the report; the reason
// stays. The administrator reads the visit's state and reason, and sees them on the appointment at 390 px; reception
// and the patient never receive the reason.
func TestVisitClose_TheDoctorClosesAVisitThePatientLeftSignsItsReportAfterAndOnlyTheAdminSeesTheReason(t *testing.T) {
	clinic := newBookableClinic(t)
	atTheClinic(t, clinic)
	p := newPatientWithProfile(t)
	appt := p.bookFirstTime(clinic)
	deskAddr := email(t, "reception")
	clinic.admin.must(http.StatusCreated, http.MethodPost, "/invites", map[string]string{"email": deskAddr, "role": "reception"}, nil)
	desk, _ := enrolFromInvite(t, deskAddr)
	desk.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appt.ID+"/arrive", nil, nil)

	runVisitCloseJourney(t, clinic.practitionerAddr, clinic.totp, "practitioner", appt.ID)
	if status := p.appointment(appt.ID).Status; status != "fulfilled" {
		t.Fatalf("the appointment after the close is %q, want fulfilled", status)
	}
	doctorSignsTheClosedVisitsReport(t, clinic.practitioner, appt.ID)

	var outcome struct {
		Status, ClosedReason, ClosedNote string
		ReportSigned                     bool
	}
	status, raw := clinic.admin.send(nil, http.MethodGet, "/clinic/appointments/"+appt.ID+"/visit", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /clinic/appointments/%s/visit as the admin = %d %s", appt.ID, status, raw)
	}
	if err := json.Unmarshal(raw, &outcome); err != nil {
		t.Fatal(err)
	}
	if outcome.Status != "finished" || outcome.ClosedReason != "patient_left" || !outcome.ReportSigned || strings.Contains(string(raw), "Placeholder") {
		t.Errorf("the admin's read of the visit = %s, want finished, patient_left, signed, and nothing of the report", raw)
	}
	runVisitCloseJourney(t, clinic.adminAddr, clinic.adminTOTP, "admin", appt.ID)

	start, err := time.Parse(time.RFC3339, appt.Start)
	if err != nil {
		t.Fatal(err)
	}
	neverTheReason(t, "the receptionist", desk, []string{
		"/clinic/appointments/" + appt.ID + "/visit",
		"/fhir/R4/Appointment/" + appt.ID,
		"/fhir/R4/Encounter?appointment=Appointment/" + appt.ID,
		"/clinic/desk/today?date=" + start.In(clinic.zone).Format(time.DateOnly),
	})
	neverTheReason(t, "the patient", p.api, []string{
		"/clinic/appointments/" + appt.ID + "/visit",
		"/fhir/R4/Appointment/" + appt.ID,
		"/fhir/R4/Encounter?appointment=" + appt.ID,
	})
	if code, _ := desk.send(nil, http.MethodGet, "/clinic/appointments/"+appt.ID+"/visit", nil); code != http.StatusForbidden && code != http.StatusNotFound {
		t.Errorf("the receptionist's read of the visit = %d, want a refusal", code)
	}
}

// doctorSignsTheClosedVisitsReport: the visit closed, its report opens as typed in the web journey and is signed with
// a diagnosis of the MKB-10 list; a finish after it changes nothing.
func doctorSignsTheClosedVisitsReport(t *testing.T, doctor *api, appointmentID string) {
	t.Helper()
	var found struct {
		Entry []struct{ Resource struct{ ID string } }
	}
	doctor.must(http.StatusOK, http.MethodGet, "/fhir/R4/Encounter?appointment="+appointmentID, nil, &found)
	if len(found.Entry) != 1 {
		t.Fatalf("the practitioner's encounters of the visit = %+v, want one", found)
	}
	encounterID := found.Entry[0].Resource.ID
	var report visitDraft
	doctor.must(http.StatusOK, http.MethodPost, "/encounters/"+encounterID+"/visit-report", nil, &report)
	if report.Status != "preliminary" || report.field("anamnesis").Value != "Placeholder history typed in the e2e journey" {
		t.Fatalf("the closed visit's report = %+v, want the typed anamnesis, not signed", report)
	}
	code := findDiagnosis(t, doctor, "apendicitis akuta", "K35")
	var signed visitDraft
	doctor.mustWith(ifMatch(int(report.VersionID)), http.StatusOK, http.MethodPost, "/drafts/"+report.DraftID+"/sign", map[string]any{"fields": []map[string]any{
		{"key": "anamnesis", "value": "Placeholder history typed in the e2e journey"},
		{"key": "status", "value": "Placeholder examination"},
		{"key": "tests", "value": ""},
		{"key": "diagnoses", "value": "", "diagnoses": []map[string]any{{"code": code}}},
		{"key": "therapy", "value": ""},
		{"key": "follow_up", "value": ""},
		{"key": "note", "value": ""},
	}}, &signed)
	if signed.Status != "final" {
		t.Fatalf("the signed report = %+v", signed)
	}
	var again struct{ ID, Status, ClosedReason string }
	doctor.must(http.StatusOK, http.MethodPost, "/clinic/appointments/"+appointmentID+"/visit/finish", nil, &again)
	if again.ID != encounterID || again.Status != "finished" || again.ClosedReason != "patient_left" {
		t.Errorf("a finish after the close = %+v, want the closed encounter unchanged", again)
	}
}

// neverTheReason: none of the paths answers who with the reason the visit was closed.
func neverTheReason(t *testing.T, who string, a *api, paths []string) {
	t.Helper()
	for _, path := range paths {
		code, raw := a.send(nil, http.MethodGet, path, nil)
		if strings.Contains(string(raw), "patient_left") || strings.Contains(string(raw), "closedReason") {
			t.Errorf("GET %s as %s = %d: the body holds the visit's reason", path, who, code)
		}
	}
}

// runVisitCloseJourney runs test/e2e/web/visit-close.spec.ts as role (practitioner or admin), signed in as addr.
func runVisitCloseJourney(t *testing.T, addr string, totp *authenticator, role, appointmentID string) {
	t.Helper()
	clearLoginLimits(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "web/node_modules/.bin/playwright", "test", "--config", "web/playwright.config.ts", "visit-close.spec.ts", "--grep", "as the "+role)
	cmd.Env = append(os.Environ(),
		"E2E_PRACTITIONER_EMAIL="+addr, "E2E_PASSWORD="+password,
		"E2E_TOTP_SECRET="+hex.EncodeToString(totp.secret), fmt.Sprintf("E2E_TOTP_LAST_STEP=%d", totp.last),
		"E2E_APPOINTMENT_ID="+appointmentID,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the web journey visit-close.spec.ts as the %s failed: %v\nPlaywright:\n%s", role, err, out)
	}
}
