package encounter_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/internal/encounter"
	"github.com/Shmeeshmee/salus/pkg/keyset"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// startAMB starts the in-person visit of the seed's appointment i at at.
func startAMB(t *testing.T, app *pgxpool.Pool, s seeded, i int, at time.Time) encounter.Encounter {
	t.Helper()
	e := s.encounter(i, at)
	e.Class = encounter.ClassAmbulatory
	got, _, err := startIn(t, app, s, e)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Close finishes an in-person visit in progress with its reason and note, once; only the visit's own reads (Visit,
// and Close and Finish themselves) give the reason back: ByID, Search, OfPatient and PatientHistory, in the clinic's
// scope and in the patient's, never do (plan visit-close, decision 4).
func TestClose_StoresTheReasonOnlyTheVisitReadsBack(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	at := time.Date(2030, 1, 7, 9, 2, 0, 0, time.UTC)
	s := seedDB(t, owner, at)
	started := startAMB(t, app, s, 0, at)
	startAMB(t, app, s, 1, at.Add(time.Hour))
	end := at.Add(20 * time.Minute)
	var closed, again, visit encounter.Encounter
	var changed [2]bool
	err := inScope(t, app, s.clinic, "", func(ctx context.Context, r encounter.Repository) error {
		var err error
		if closed, changed[0], err = r.Close(ctx, s.appts[0], end, encounter.ClosedOther, "Placeholder note"); err != nil {
			return err
		}
		if again, changed[1], err = r.Close(ctx, s.appts[0], end.Add(time.Minute), encounter.ClosedPatientLeft, ""); err != nil {
			return err
		}
		visit, err = r.Visit(ctx, s.appts[0])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed != [2]bool{true, false} || closed.ID != started.ID || closed.Status != encounter.StatusFinished || !closed.PeriodEnd.Equal(end) ||
		closed.VersionID != 2 || closed.ClosedReason != encounter.ClosedOther || closed.ClosedNote != "Placeholder note" || again.ID != "" {
		t.Fatalf("Close() = %+v, again %+v, changed %v", closed, again, changed)
	}
	if visit != closed {
		t.Errorf("Visit() = %+v, want the closed %+v", visit, closed)
	}
	for _, scope := range []struct{ name, clinic, patient string }{{"the clinic", s.clinic, ""}, {"the patient", "", s.patient}} {
		var reads []encounter.Encounter
		err := inScope(t, app, scope.clinic, scope.patient, func(ctx context.Context, r encounter.Repository) error {
			byID, err := r.ByID(ctx, closed.ID)
			if err != nil {
				return err
			}
			found, err := r.Search(ctx, encounter.Filter{AppointmentID: s.appts[0]})
			if err != nil {
				return err
			}
			own, err := r.OfPatient(ctx, s.patient)
			if err != nil {
				return err
			}
			history, err := r.PatientHistory(ctx, s.patient, "", keyset.Page{Limit: 10})
			reads = append(append(append([]encounter.Encounter{byID}, found...), own...), history...)
			return err
		})
		if err != nil || len(reads) != 6 {
			t.Fatalf("%s: %d reads, %v", scope.name, len(reads), err)
		}
		for _, e := range reads {
			if e.ClosedReason != "" || e.ClosedNote != "" {
				t.Errorf("%s read %+v with the reason, want none", scope.name, e)
			}
		}
	}
}

// Visit gives nothing for an appointment without an encounter, and for an id that is not a UUID.
func TestVisit_NotFound(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	at := time.Date(2030, 1, 7, 9, 2, 0, 0, time.UTC)
	s := seedDB(t, owner, at)
	for _, appt := range []string{s.appts[0], "x"} {
		err := inScope(t, app, s.clinic, "", func(ctx context.Context, r encounter.Repository) error {
			_, err := r.Visit(ctx, appt)
			return err
		})
		if !errors.Is(err, encounter.ErrNotFound) {
			t.Errorf("Visit(%s) = %v, want ErrNotFound", appt, err)
		}
	}
}

// Visit locks the encounter until its transaction ends: a second one waits, and then finds the visit finished by the
// first, so that a finish and a close at once give one result.
func TestVisit_LocksTheEncounterUntilTheTransactionEnds(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	at := time.Date(2030, 1, 7, 9, 2, 0, 0, time.UTC)
	s := seedDB(t, owner, at)
	startAMB(t, app, s, 0, at)
	locked, release := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- inScope(t, app, s.clinic, "", func(ctx context.Context, r encounter.Repository) error {
			if _, err := r.Visit(ctx, s.appts[0]); err != nil {
				close(locked)
				return err
			}
			close(locked)
			<-release
			_, _, err := r.Close(ctx, s.appts[0], at.Add(time.Minute), encounter.ClosedPatientLeft, "")
			return err
		})
	}()
	<-locked
	second := make(chan encounter.Encounter, 1)
	secondErr := make(chan error, 1)
	go func() {
		secondErr <- inScope(t, app, s.clinic, "", func(ctx context.Context, r encounter.Repository) error {
			e, err := r.Visit(ctx, s.appts[0])
			second <- e
			return err
		})
	}()
	select {
	case e := <-second:
		t.Fatalf("a second Visit() read %+v while the first held the lock", e)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if e := <-second; e.Status != encounter.StatusFinished || e.ClosedReason != encounter.ClosedPatientLeft {
		t.Errorf("the second Visit() = %+v, want the visit the first closed", e)
	}
	if err := <-secondErr; err != nil {
		t.Error(err)
	}
}
