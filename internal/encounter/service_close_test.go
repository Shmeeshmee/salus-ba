package encounter_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Shmeeshmee/salus/internal/access"
	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/encounter"
)

// startedVisit is the in-person fixture with appointment A's visit started by its practitioner, the audit emptied.
func startedVisit(t *testing.T) (*fixture, encounter.Encounter) {
	t.Helper()
	f := inPerson(appointment.StatusArrived, true)
	e, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil {
		t.Fatal(err)
	}
	f.audit.events = nil
	return f, e
}

// Without a signed visit report (none, or only a draft: composition.VisitReportSigned tells them apart) the finish is
// refused with ErrReportRequired: the encounter stays in progress, no outcome is recorded, and the refusal is audited
// (plan visit-close, decision 1). Once the report is signed the same finish goes through.
func TestFinishVisit_NeedsTheSignedReport(t *testing.T) {
	f, started := startedVisit(t)
	if _, err := f.svc.FinishVisit(t.Context(), pract, apptA); !errors.Is(err, encounter.ErrReportRequired) {
		t.Fatalf("FinishVisit() without a signed report = %v, want ErrReportRequired", err)
	}
	if f.repo.encounters[0].Status != encounter.StatusInProgress || len(f.appts.outcomes) != 0 {
		t.Errorf("encounter %+v, outcomes %v; want it in progress and no outcome", f.repo.encounters[0], f.appts.outcomes)
	}
	checkEvents(t, "FinishVisit without a report", f.audit, event(pract, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure))

	f.reports.signed[started.ID] = true
	f.audit.events = nil
	got, err := f.svc.FinishVisit(t.Context(), pract, apptA)
	if err != nil || got.Status != encounter.StatusFinished || got.ClosedReason != "" || len(f.appts.outcomes) != 1 {
		t.Fatalf("FinishVisit() with the signed report = %+v, %v, outcomes %v; want it finished without a reason", got, err, f.appts.outcomes)
	}
	checkEvents(t, "FinishVisit with the report", f.audit, event(pract, auditevent.CodeUpdate, got.ID, auditevent.OutcomeSuccess))
}

// Closing finishes the visit now with its reason, without a report, as the finish does otherwise: audited as the
// practitioner's update, the appointment fulfilled (decision 2). The note of other is trimmed and may hold 200
// characters. A repeated close or finish gives the closed encounter, reason and all, and changes nothing (decision 6).
func TestCloseVisit_ClosesWithTheReason(t *testing.T) {
	for _, tt := range []struct {
		name, note, wantNote string
		reason               encounter.ClosedReason
	}{
		{name: "the patient left", reason: encounter.ClosedPatientLeft},
		{name: "another reason", reason: encounter.ClosedOther, note: "  Placeholder note ", wantNote: "Placeholder note"},
		{name: "a note of 200 characters", reason: encounter.ClosedOther, note: strings.Repeat("ž", 200), wantNote: strings.Repeat("ž", 200)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, started := startedVisit(t)
			got, err := f.svc.CloseVisit(t.Context(), pract, apptA, tt.reason, tt.note)
			if err != nil || got.ID != started.ID || got.Status != encounter.StatusFinished || !got.PeriodEnd.Equal(now) || got.VersionID != 2 ||
				got.ClosedReason != tt.reason || got.ClosedNote != tt.wantNote {
				t.Fatalf("CloseVisit() = %+v, %v; want it finished now with its reason", got, err)
			}
			if want := encounter.VisitAgent + " " + apptA + " fulfilled"; len(f.appts.outcomes) != 1 || f.appts.outcomes[0] != want {
				t.Errorf("outcomes %v, want [%s]", f.appts.outcomes, want)
			}
			if f.reports.asked != 0 {
				t.Errorf("the report was asked %d times, want never", f.reports.asked)
			}
			checkEvents(t, "CloseVisit", f.audit, event(pract, auditevent.CodeUpdate, got.ID, auditevent.OutcomeSuccess))

			f.audit.events = nil
			again, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedOther, "Placeholder other")
			if err != nil || again != got {
				t.Errorf("CloseVisit() again = %+v, %v; want the closed %+v", again, err, got)
			}
			fin, err := f.svc.FinishVisit(t.Context(), pract, apptA)
			if err != nil || fin != got || len(f.appts.outcomes) != 1 {
				t.Errorf("FinishVisit() after the close = %+v, %v with outcomes %v; want the closed %+v", fin, err, f.appts.outcomes, got)
			}
			checkEvents(t, "a repeat", f.audit, event(pract, auditevent.CodeRead, got.ID, auditevent.OutcomeSuccess),
				event(pract, auditevent.CodeRead, got.ID, auditevent.OutcomeSuccess))
		})
	}
}

// A close after the finish with the report keeps the finished visit without a reason.
func TestCloseVisit_AfterTheFinishKeepsNoReason(t *testing.T) {
	f, started := startedVisit(t)
	f.reports.signed[started.ID] = true
	fin, err := f.svc.FinishVisit(t.Context(), pract, apptA)
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedPatientLeft, "")
	if err != nil || got != fin || got.ClosedReason != "" {
		t.Errorf("CloseVisit() after the finish = %+v, %v; want the finished %+v without a reason", got, err, fin)
	}
}

// A close without a known reason, or with a note where none belongs or of the wrong length, is ErrInvalidReason before
// anything is read; only the visit's practitioner closes it, a video visit ends with its call, and a visit not started
// is not closed. Every refusal changes nothing and is audited without an entity.
func TestCloseVisit_Refusals(t *testing.T) {
	for _, tt := range []struct {
		want   error
		name   string
		appt   string
		note   string
		reason encounter.ClosedReason
		caller appointment.Caller
	}{
		{name: "no reason", caller: pract, appt: apptA, want: encounter.ErrInvalidReason},
		{name: "an unknown reason", caller: pract, appt: apptA, reason: "weather", want: encounter.ErrInvalidReason},
		{name: "other without a note", caller: pract, appt: apptA, reason: encounter.ClosedOther, want: encounter.ErrInvalidReason},
		{name: "other with a blank note", caller: pract, appt: apptA, reason: encounter.ClosedOther, note: "   ", want: encounter.ErrInvalidReason},
		{name: "a note too long", caller: pract, appt: apptA, reason: encounter.ClosedOther, note: strings.Repeat("ž", 201), want: encounter.ErrInvalidReason},
		{name: "the patient left, with a note", caller: pract, appt: apptA, reason: encounter.ClosedPatientLeft, note: "Placeholder", want: encounter.ErrInvalidReason},
		{name: "another doctor", caller: pract2, appt: apptA, reason: encounter.ClosedPatientLeft, want: encounter.ErrForbidden},
		{name: "the admin", caller: admin, appt: apptA, reason: encounter.ClosedPatientLeft, want: encounter.ErrForbidden},
		{name: "reception", caller: reception, appt: apptA, reason: encounter.ClosedPatientLeft, want: encounter.ErrForbidden},
		{name: "a patient", caller: me, appt: apptA, reason: encounter.ClosedPatientLeft, want: encounter.ErrForbidden},
		{name: "a video visit", caller: pract, appt: apptB, reason: encounter.ClosedPatientLeft, want: encounter.ErrNotInPerson},
		{name: "unknown", caller: pract, appt: unknownID, reason: encounter.ClosedPatientLeft, want: encounter.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, _ := startedVisit(t)
			b := f.appts.appts[apptB]
			f.appts.attendance[practAcc+apptB] = appointment.Attendance{Appointment: b, PractitionerID: practA1, Level: access.Full, Practitioner: true, ConsentActive: true}
			f.repo.locked = 0
			if _, err := f.svc.CloseVisit(t.Context(), tt.caller, tt.appt, tt.reason, tt.note); !errors.Is(err, tt.want) {
				t.Fatalf("CloseVisit() = %v, want %v", err, tt.want)
			}
			if f.repo.encounters[0].Status != encounter.StatusInProgress || len(f.repo.closed) != 0 || len(f.appts.outcomes) != 0 {
				t.Errorf("encounter %+v, closed %v, outcomes %v; want nothing changed", f.repo.encounters[0], f.repo.closed, f.appts.outcomes)
			}
			if tt.want == encounter.ErrInvalidReason && f.repo.locked != 0 {
				t.Errorf("an invalid reason read the visit %d times, want never", f.repo.locked)
			}
			checkEvents(t, "CloseVisit", f.audit, event(tt.caller, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure))
		})
	}

	f := inPerson(appointment.StatusArrived, true)
	if _, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedPatientLeft, ""); !errors.Is(err, encounter.ErrNotStarted) {
		t.Errorf("CloseVisit() of a visit not started = %v, want ErrNotStarted", err)
	}
}

// The finish and the close read the visit locked (Repository.Visit), so that a finish and a close at once give one
// result: the second finds the visit finished and gives it back unchanged.
func TestFinishAndClose_ReadTheVisitLocked(t *testing.T) {
	f, started := startedVisit(t)
	f.reports.signed[started.ID] = true
	f.repo.locked = 0
	closed, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedPatientLeft, "")
	if err != nil {
		t.Fatal(err)
	}
	fin, err := f.svc.FinishVisit(t.Context(), pract, apptA)
	if err != nil || fin != closed || f.repo.locked != 2 || len(f.appts.outcomes) != 1 {
		t.Errorf("FinishVisit() after a close = %+v, %v with %d locked reads and outcomes %v; want the closed %+v, two locked reads, one outcome",
			fin, err, f.repo.locked, f.appts.outcomes, closed)
	}
}

// VisitState tells the appointment's status rules whether the visit was started and its report signed.
func TestVisitState(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	state := func() appointment.VisitState {
		t.Helper()
		var got appointment.VisitState
		if err := f.inClinic(t.Context(), func(ctx context.Context) error {
			var err error
			got, err = f.svc.VisitState(ctx, apptA)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := state(); got != (appointment.VisitState{}) {
		t.Errorf("VisitState() before the start = %+v, want nothing", got)
	}
	e, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil {
		t.Fatal(err)
	}
	if got := state(); got != (appointment.VisitState{Started: true}) {
		t.Errorf("VisitState() started = %+v, want started only", got)
	}
	f.reports.signed[e.ID] = true
	if got := state(); got != (appointment.VisitState{Started: true, ReportSigned: true}) {
		t.Errorf("VisitState() signed = %+v, want started and signed", got)
	}
}

// A video visit ends with its call as before (decision 7): no report is asked for, and the outcome follows the join.
func TestFinish_VideoVisitNeedsNoReport(t *testing.T) {
	f := newFixture()
	if _, err := f.start(t, apptA); err != nil {
		t.Fatal(err)
	}
	if err := f.finish(t, apptA, true); err != nil {
		t.Fatal(err)
	}
	if f.repo.encounters[0].Status != encounter.StatusFinished || f.reports.asked != 0 {
		t.Errorf("encounter %+v, report asked %d times; want it finished, never asked", f.repo.encounters[0], f.reports.asked)
	}
	if want := agent + " " + apptA + " fulfilled"; len(f.appts.outcomes) != 1 || f.appts.outcomes[0] != want {
		t.Errorf("outcomes %v, want [%s]", f.appts.outcomes, want)
	}
}

// The FHIR Encounter, which the patient, the desk, another clinic and the exports receive, never carries the reason
// (decision 4).
func TestFHIR_LeavesTheReasonOut(t *testing.T) {
	e := ambulatory
	e.Status, e.ClosedReason, e.ClosedNote = encounter.StatusFinished, encounter.ClosedOther, "Placeholder note"
	b, err := json.Marshal(encounter.FHIR(e))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Placeholder note", "closed", "Closed"} {
		if strings.Contains(string(b), s) {
			t.Errorf("FHIR(%+v) = %s, holds %q", e, b, s)
		}
	}
}
