package encounter_test

import (
	"errors"
	"testing"

	"github.com/Shmeeshmee/salus/internal/access"
	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/encounter"
	"github.com/Shmeeshmee/salus/internal/schedule"
)

var reception = appointment.Caller{AccountID: "ac300000-0000-4000-8000-0000000000a3", OrganizationID: clinicA, Reception: true}

// inPerson is the fixture with appointment A an in-person visit in the given status: its practitioner (role A1) attends
// it with patient A's active consent unless consent is false; the other practitioner, the admin and the desk see it.
func inPerson(status appointment.Status, consent bool) *fixture {
	f := newFixture()
	a := f.appts.appts[apptA]
	a.Mode, a.Status = schedule.ModeInPerson, status
	f.appts.appts[apptA] = a
	f.appts.attendance[practAcc+apptA] = appointment.Attendance{
		Appointment: a, PractitionerID: practA1, Level: access.Full, Practitioner: true, ConsentActive: consent,
	}
	f.appts.attendance[pract2Acc+apptA] = appointment.Attendance{Appointment: a, PractitionerID: practA1, Level: access.Full, ConsentActive: consent}
	f.appts.attendance[adminAcc+apptA] = appointment.Attendance{Appointment: a, PractitionerID: practA1, Level: access.Full, ConsentActive: consent}
	f.appts.attendance[reception.AccountID+apptA] = appointment.Attendance{Appointment: a, PractitionerID: practA1, Level: access.Name, ConsentActive: consent}
	return f
}

// The appointment's practitioner starts the arrived patient's visit: an AMB encounter in progress from now, with the
// appointment's patient, role and clinic, audited as their create; the appointment's status is left as it is.
func TestStartVisit_StartsAnAmbulatoryEncounterForTheArrivedPatient(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	got, err := f.svc.StartVisit(t.Context(), pract, apptA)
	want := encounter.Encounter{
		ID: got.ID, AppointmentID: apptA, OrganizationID: clinicA, PatientID: patientA, PractitionerRoleID: roleA1,
		Status: encounter.StatusInProgress, Class: encounter.ClassAmbulatory, PeriodStart: now, LastUpdated: now, VersionID: 1,
	}
	if err != nil || got != want || got.ID == "" {
		t.Fatalf("StartVisit() = %+v, %v;\nwant %+v", got, err, want)
	}
	if len(f.appts.outcomes) != 0 {
		t.Errorf("outcomes %v, want none at the start", f.appts.outcomes)
	}
	checkEvents(t, "StartVisit", f.audit, event(pract, auditevent.CodeCreate, got.ID, auditevent.OutcomeSuccess))
}

// Starting again gives the same encounter, also once finished, audited as a read.
func TestStartVisit_RepeatGivesTheSameEncounter(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	first, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil || again != first || len(f.repo.encounters) != 1 {
		t.Fatalf("StartVisit() again = %+v, %v with %d encounters; want the first %+v", again, err, len(f.repo.encounters), first)
	}
	checkEvents(t, "StartVisit twice", f.audit,
		event(pract, auditevent.CodeCreate, first.ID, auditevent.OutcomeSuccess), event(pract, auditevent.CodeRead, first.ID, auditevent.OutcomeSuccess))

	f.reports.signed[first.ID] = true
	if _, err := f.svc.FinishVisit(t.Context(), pract, apptA); err != nil {
		t.Fatal(err)
	}
	a := f.appts.appts[apptA]
	a.Status = appointment.StatusFulfilled
	att := f.appts.attendance[practAcc+apptA]
	att.Appointment = a
	f.appts.attendance[practAcc+apptA] = att
	got, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil || got.ID != first.ID || got.Status != encounter.StatusFinished {
		t.Errorf("StartVisit() after the finish = %+v, %v; want the finished encounter", got, err)
	}
}

// Finishing with the visit report signed ends the encounter now, audited as the practitioner's update, and records the
// appointment's outcome as the video path does: fulfilled, the patient having come. A repeat gives the finished
// encounter and records nothing more.
func TestFinishVisit_FinishesTheEncounterAndRecordsTheOutcome(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	started, err := f.svc.StartVisit(t.Context(), pract, apptA)
	if err != nil {
		t.Fatal(err)
	}
	f.reports.signed[started.ID] = true
	f.audit.events = nil
	got, err := f.svc.FinishVisit(t.Context(), pract, apptA)
	if err != nil || got.ID != started.ID || got.Status != encounter.StatusFinished || !got.PeriodEnd.Equal(now) || got.VersionID != 2 ||
		got.Class != encounter.ClassAmbulatory {
		t.Fatalf("FinishVisit() = %+v, %v; want the encounter finished now at version 2", got, err)
	}
	if want := encounter.VisitAgent + " " + apptA + " fulfilled"; len(f.appts.outcomes) != 1 || f.appts.outcomes[0] != want {
		t.Errorf("outcomes %v, want [%s]", f.appts.outcomes, want)
	}
	checkEvents(t, "FinishVisit", f.audit, event(pract, auditevent.CodeUpdate, got.ID, auditevent.OutcomeSuccess))

	f.audit.events = nil
	again, err := f.svc.FinishVisit(t.Context(), pract, apptA)
	if err != nil || again != got || len(f.appts.outcomes) != 1 {
		t.Errorf("FinishVisit() again = %+v, %v with outcomes %v; want the finished %+v and one outcome", again, err, f.appts.outcomes, got)
	}
	checkEvents(t, "FinishVisit again", f.audit, event(pract, auditevent.CodeRead, got.ID, auditevent.OutcomeSuccess))
}

// A visit that was never started is not finished: nothing is created or recorded, and the refusal is audited.
func TestFinishVisit_RefusesAVisitNotStarted(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	if _, err := f.svc.FinishVisit(t.Context(), pract, apptA); !errors.Is(err, encounter.ErrNotStarted) {
		t.Fatalf("FinishVisit() = %v, want ErrNotStarted", err)
	}
	if len(f.repo.encounters) != 0 || len(f.appts.outcomes) != 0 {
		t.Errorf("stored %v and outcomes %v, want nothing", f.repo.encounters, f.appts.outcomes)
	}
	checkEvents(t, "FinishVisit", f.audit, event(pract, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure))
}

// Only the appointment's practitioner, with the patient's active consent, starts an arrived in-person visit. Every
// refusal creates nothing and is audited without an entity.
func TestStartVisit_Refusals(t *testing.T) {
	for _, tt := range []struct {
		want    error
		name    string
		appt    string
		status  appointment.Status
		caller  appointment.Caller
		consent bool
	}{
		{name: "not arrived", caller: pract, appt: apptA, status: appointment.StatusBooked, consent: true, want: encounter.ErrNotArrived},
		{name: "cancelled", caller: pract, appt: apptA, status: appointment.StatusCancelled, consent: true, want: encounter.ErrAppointmentClosed},
		{name: "no-show", caller: pract, appt: apptA, status: appointment.StatusNoShow, consent: true, want: encounter.ErrAppointmentClosed},
		{name: "fulfilled without an encounter", caller: pract, appt: apptA, status: appointment.StatusFulfilled, consent: true, want: encounter.ErrAppointmentClosed},
		{name: "another doctor", caller: pract2, appt: apptA, status: appointment.StatusArrived, consent: true, want: encounter.ErrForbidden},
		{name: "the admin", caller: admin, appt: apptA, status: appointment.StatusArrived, consent: true, want: encounter.ErrForbidden},
		{name: "reception", caller: reception, appt: apptA, status: appointment.StatusArrived, consent: true, want: encounter.ErrForbidden},
		{name: "a patient", caller: me, appt: apptA, status: appointment.StatusArrived, consent: true, want: encounter.ErrForbidden},
		{name: "a withdrawn consent", caller: pract, appt: apptA, status: appointment.StatusArrived, consent: false, want: encounter.ErrConsentRequired},
		{name: "a video visit", caller: pract, appt: apptB, status: appointment.StatusArrived, consent: true, want: encounter.ErrNotInPerson},
		{name: "unknown", caller: pract, appt: unknownID, status: appointment.StatusArrived, consent: true, want: encounter.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := inPerson(tt.status, tt.consent)
			b := f.appts.appts[apptB]
			f.appts.attendance[practAcc+apptB] = appointment.Attendance{Appointment: b, PractitionerID: practA1, Level: access.Full, Practitioner: true, ConsentActive: true}
			if _, err := f.svc.StartVisit(t.Context(), tt.caller, tt.appt); !errors.Is(err, tt.want) {
				t.Fatalf("StartVisit() = %v, want %v", err, tt.want)
			}
			if len(f.repo.encounters) != 0 {
				t.Errorf("stored %v, want nothing", f.repo.encounters)
			}
			checkEvents(t, "StartVisit", f.audit, event(tt.caller, auditevent.CodeCreate, "", auditevent.OutcomeMinorFailure))
		})
	}
}

// The start re-reads the appointment locked before it decides: a no-show that committed after the attendance was read
// (the desk's arrival still shown) closes the visit, and nothing is started (plan visit-close, decision 5).
func TestStartVisit_RefusesANoShowThatCommittedFirst(t *testing.T) {
	f := inPerson(appointment.StatusArrived, true)
	a := f.appts.appts[apptA]
	a.Status = appointment.StatusNoShow
	f.appts.appts[apptA] = a
	if _, err := f.svc.StartVisit(t.Context(), pract, apptA); !errors.Is(err, encounter.ErrAppointmentClosed) {
		t.Fatalf("StartVisit() = %v, want %v", err, encounter.ErrAppointmentClosed)
	}
	if len(f.repo.encounters) != 0 || !f.appts.locked[apptA] {
		t.Errorf("stored %v, locked %v; want nothing stored and the appointment locked", f.repo.encounters, f.appts.locked)
	}
}

// Only the appointment's practitioner finishes the visit; a video visit ends with its call, not here.
func TestFinishVisit_Refusals(t *testing.T) {
	for _, tt := range []struct {
		want   error
		name   string
		appt   string
		caller appointment.Caller
	}{
		{name: "another doctor", caller: pract2, appt: apptA, want: encounter.ErrForbidden},
		{name: "reception", caller: reception, appt: apptA, want: encounter.ErrForbidden},
		{name: "a video visit", caller: pract, appt: apptB, want: encounter.ErrNotInPerson},
		{name: "unknown", caller: pract, appt: unknownID, want: encounter.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := inPerson(appointment.StatusArrived, true)
			if _, err := f.svc.StartVisit(t.Context(), pract, apptA); err != nil {
				t.Fatal(err)
			}
			b := f.appts.appts[apptB]
			f.appts.attendance[practAcc+apptB] = appointment.Attendance{Appointment: b, PractitionerID: practA1, Level: access.Full, Practitioner: true, ConsentActive: true}
			f.audit.events = nil
			if _, err := f.svc.FinishVisit(t.Context(), tt.caller, tt.appt); !errors.Is(err, tt.want) {
				t.Fatalf("FinishVisit() = %v, want %v", err, tt.want)
			}
			if f.repo.encounters[0].Status != encounter.StatusInProgress || len(f.appts.outcomes) != 0 {
				t.Errorf("encounter %+v, outcomes %v; want it in progress and no outcome", f.repo.encounters[0], f.appts.outcomes)
			}
			checkEvents(t, "FinishVisit", f.audit, event(tt.caller, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure))
		})
	}
}

// The video path is unchanged by the visit: its encounter is of class VR, and its finish records the outcome by the
// patient's join.
func TestStart_VideoEncounterIsVirtual(t *testing.T) {
	f := newFixture()
	got, err := f.start(t, apptA)
	if err != nil || got.Class != encounter.ClassVirtual {
		t.Fatalf("Start() = %+v, %v; want class VR", got, err)
	}
	if err := f.finish(t, apptA, false); err != nil {
		t.Fatal(err)
	}
	if want := agent + " " + apptA + " noshow"; len(f.appts.outcomes) != 1 || f.appts.outcomes[0] != want {
		t.Errorf("outcomes %v, want [%s]", f.appts.outcomes, want)
	}
}
