package encounter_test

import (
	"errors"
	"testing"

	"github.com/Shmeeshmee/salus/internal/access"
	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/encounter"
)

// The visit's practitioner and the clinic's administrator read the state of an in-person visit closed without its
// report: its status, its reason and note, and whether the report is signed, nothing of the report (plan visit-close,
// decision 4). The read is audited as theirs on the encounter and changes nothing.
func TestReadVisit_ThePractitionerAndTheAdminReadTheReason(t *testing.T) {
	for name, c := range map[string]appointment.Caller{"the practitioner": pract, "the admin": admin} {
		t.Run(name, func(t *testing.T) {
			f, _ := startedVisit(t)
			closed, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedOther, "Placeholder note")
			if err != nil {
				t.Fatal(err)
			}
			f.audit.events, f.appts.outcomes = nil, nil
			before := f.repo.encounters[0]
			got, err := f.svc.ReadVisit(t.Context(), c, apptA)
			want := encounter.VisitOutcome{Status: encounter.StatusFinished, ClosedReason: encounter.ClosedOther, ClosedNote: "Placeholder note"}
			if err != nil || got != want {
				t.Fatalf("ReadVisit() = %+v, %v; want %+v", got, err, want)
			}
			if f.repo.encounters[0] != before || len(f.appts.outcomes) != 0 {
				t.Errorf("encounter %+v, outcomes %v; want nothing changed", f.repo.encounters[0], f.appts.outcomes)
			}
			checkEvents(t, "ReadVisit", f.audit, event(c, auditevent.CodeRead, closed.ID, auditevent.OutcomeSuccess))
		})
	}
}

// The report signed after the close shows as signed, the reason staying (decision 3); a visit in progress has none.
func TestReadVisit_TellsTheReportSigned(t *testing.T) {
	f, started := startedVisit(t)
	got, err := f.svc.ReadVisit(t.Context(), admin, apptA)
	if want := (encounter.VisitOutcome{Status: encounter.StatusInProgress}); err != nil || got != want {
		t.Errorf("ReadVisit() in progress = %+v, %v; want %+v", got, err, want)
	}
	if _, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedPatientLeft, ""); err != nil {
		t.Fatal(err)
	}
	f.reports.signed[started.ID] = true
	got, err = f.svc.ReadVisit(t.Context(), admin, apptA)
	want := encounter.VisitOutcome{Status: encounter.StatusFinished, ClosedReason: encounter.ClosedPatientLeft, ReportSigned: true}
	if err != nil || got != want {
		t.Errorf("ReadVisit() signed after the close = %+v, %v; want %+v", got, err, want)
	}
}

// Reception, the patient, another doctor and another clinic's administrator never read it; a video visit has no such
// read and a visit not started is not found (ErrNotFound: 404 before a visit was started). Each refusal is audited as
// a read without an entity.
func TestReadVisit_Refusals(t *testing.T) {
	for _, tt := range []struct {
		want   error
		name   string
		appt   string
		caller appointment.Caller
	}{
		{name: "reception", caller: reception, appt: apptA, want: encounter.ErrForbidden},
		{name: "the patient", caller: me, appt: apptA, want: encounter.ErrForbidden},
		{name: "another doctor", caller: pract2, appt: apptA, want: encounter.ErrForbidden},
		{name: "another clinic's admin", caller: adminB, appt: apptA, want: encounter.ErrNotFound},
		{name: "a video visit", caller: pract, appt: apptB, want: encounter.ErrNotInPerson},
		{name: "unknown", caller: admin, appt: unknownID, want: encounter.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, _ := startedVisit(t)
			if _, err := f.svc.CloseVisit(t.Context(), pract, apptA, encounter.ClosedOther, "Placeholder note"); err != nil {
				t.Fatal(err)
			}
			f.audit.events = nil
			b := f.appts.appts[apptB]
			f.appts.attendance[practAcc+apptB] = appointment.Attendance{Appointment: b, PractitionerID: practA1, Level: access.Full, Practitioner: true, ConsentActive: true}
			got, err := f.svc.ReadVisit(t.Context(), tt.caller, tt.appt)
			if !errors.Is(err, tt.want) || got != (encounter.VisitOutcome{}) {
				t.Fatalf("ReadVisit() = %+v, %v; want nothing and %v", got, err, tt.want)
			}
			checkEvents(t, "ReadVisit", f.audit, event(tt.caller, auditevent.CodeRead, "", auditevent.OutcomeMinorFailure))
		})
	}

	f := inPerson(appointment.StatusArrived, true)
	if _, err := f.svc.ReadVisit(t.Context(), admin, apptA); !errors.Is(err, encounter.ErrNotFound) {
		t.Errorf("ReadVisit() of a visit not started = %v, want ErrNotFound", err)
	}
	checkEvents(t, "ReadVisit not started", f.audit, event(admin, auditevent.CodeRead, "", auditevent.OutcomeMinorFailure))
}
