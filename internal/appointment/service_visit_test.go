package appointment_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/schedule"
)

// An in-person visit already started never becomes a no-show, also by a correction (plan visit-close, decision 5); one
// never started does. The practitioner marks an in-person visit fulfilled by hand only once its visit report is signed
// (decision 8), and the correction of a wrong no-show stays as it was. A video visit has no such rule. Each refusal changes nothing and is audited.
func TestSetStatus_InPersonVisitRules(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		want  error
		name  string
		mode  schedule.VisitMode
		from  appointment.Status
		to    appointment.Status
		state appointment.VisitState
	}{
		{name: "a no-show of a started visit", mode: schedule.ModeInPerson, from: appointment.StatusArrived, to: appointment.StatusNoShow,
			state: appointment.VisitState{Started: true}, want: appointment.ErrVisitStarted},
		{name: "a no-show of a visit never started", mode: schedule.ModeInPerson, from: appointment.StatusBooked, to: appointment.StatusNoShow},
		{name: "fulfilled once the report is signed", mode: schedule.ModeInPerson, from: appointment.StatusArrived, to: appointment.StatusFulfilled,
			state: appointment.VisitState{Started: true, ReportSigned: true}},
		{name: "fulfilled without a signed report", mode: schedule.ModeInPerson, from: appointment.StatusArrived, to: appointment.StatusFulfilled,
			state: appointment.VisitState{Started: true}, want: appointment.ErrReportRequired},
		{name: "fulfilled never started", mode: schedule.ModeInPerson, from: appointment.StatusBooked, to: appointment.StatusFulfilled,
			want: appointment.ErrReportRequired},
		{name: "an attendance corrected into a no-show once started", mode: schedule.ModeInPerson, from: appointment.StatusFulfilled,
			to: appointment.StatusNoShow, state: appointment.VisitState{Started: true}, want: appointment.ErrVisitStarted},
		{name: "a wrong no-show corrected without a report", mode: schedule.ModeInPerson, from: appointment.StatusNoShow, to: appointment.StatusFulfilled},
		{name: "a video visit fulfilled", mode: schedule.ModeVideo, from: appointment.StatusBooked, to: appointment.StatusFulfilled},
		{name: "a video visit a no-show", mode: schedule.ModeVideo, from: appointment.StatusBooked, to: appointment.StatusNoShow,
			state: appointment.VisitState{Started: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := booked(apptA, patientA, roleA1, clinicA, now.Add(-time.Hour))
			a.Status, a.Mode = tt.from, tt.mode
			f := withNoShows(newFixture(a), 0, 180)
			f.visits[apptA] = tt.state
			got, err := f.svc.SetStatus(t.Context(), pract, apptA, tt.to)
			if tt.want != nil {
				if !errors.Is(err, tt.want) {
					t.Fatalf("SetStatus(%s) = %+v, %v; want %v", tt.to, got, err, tt.want)
				}
				if f.repo.appts[0].Status != tt.from || len(f.repo.changes) != 0 {
					t.Errorf("status %s, changes %v; want it left %s", f.repo.appts[0].Status, f.repo.changes, tt.from)
				}
				checkEvents(t, tt.name, f.audit, event(pract, auditevent.CodeUpdate, "", "", auditevent.OutcomeMinorFailure))
				return
			}
			if err != nil || got.Status != tt.to {
				t.Errorf("SetStatus(%s) = %+v, %v; want it %s", tt.to, got, err, tt.to)
			}
		})
	}
}

// The visit rule reads the visit with the appointment locked, so that a start at the same time waits for the status or
// is seen by it (plan visit-close, decision 5); a video visit is not locked for it.
func TestSetStatus_InPersonVisitRuleLocksTheAppointment(t *testing.T) {
	t.Parallel()
	for _, mode := range []schedule.VisitMode{schedule.ModeInPerson, schedule.ModeVideo} {
		a := booked(apptA, patientA, roleA1, clinicA, now.Add(-time.Hour))
		a.Mode = mode
		f := withNoShows(newFixture(a), 0, 180)
		if _, err := f.svc.SetStatus(t.Context(), pract, apptA, appointment.StatusNoShow); err != nil {
			t.Fatalf("%s: SetStatus() = %v", mode, err)
		}
		if locked := slices.Contains(f.repo.calls, "ByIDForUpdate"); locked != (mode == schedule.ModeInPerson) {
			t.Errorf("%s: calls %v, locked %v", mode, f.repo.calls, locked)
		}
	}
}
