package api_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/clinicstats"
	"github.com/Shmeeshmee/salus/internal/consent"
	"github.com/Shmeeshmee/salus/internal/encounter"
	"github.com/Shmeeshmee/salus/internal/organization"
	"github.com/Shmeeshmee/salus/internal/patient"
	"github.com/Shmeeshmee/salus/internal/practitioner"
	"github.com/Shmeeshmee/salus/internal/practitionerrole"
	"github.com/Shmeeshmee/salus/internal/worker"
	"github.com/Shmeeshmee/salus/pkg/clock"
	"github.com/Shmeeshmee/salus/pkg/postgres"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// A no-show and the start of the same in-person visit at once (plan visit-close, decision 5), on the real database:
// whichever goes first, the other sees it, and the appointment never ends a no-show with a visit started.

// hold pauses a step of one transaction, after it ran, until released: done is closed when the step ran.
type hold struct {
	done, release chan struct{}
}

func newHold() *hold { return &hold{done: make(chan struct{}), release: make(chan struct{})} }

func (h *hold) pause() {
	if h != nil {
		close(h.done)
		<-h.release
	}
}

// heldVisitStates is the encounter service's VisitState for the appointment's status rule, paused by h after it read.
type heldVisitStates struct {
	inner appointment.InPersonVisits
	h     *hold
}

func (v *heldVisitStates) VisitState(ctx context.Context, id string) (appointment.VisitState, error) {
	s, err := v.inner.VisitState(ctx, id)
	v.h.pause()
	return s, err
}

// heldStarts is the encounter repository, paused by h after it stored a start.
type heldStarts struct {
	encounter.Repository
	h *hold
}

func (r heldStarts) Start(ctx context.Context, e encounter.Encounter) (encounter.Encounter, bool, error) {
	out, created, err := r.Repository.Start(ctx, e)
	r.h.pause()
	return out, created, err
}

// unsignedReports has no visit report signed.
type unsignedReports struct{}

func (unsignedReports) VisitReportSigned(context.Context, string) (bool, error) { return false, nil }

// visitServices are the appointment and encounter services as internal/api wires them for an in-person visit, at clk,
// with the status rule's read paused by states and the encounter's start by starts (nil: no pause).
func visitServices(t *testing.T, app *pgxpool.Pool, clk clock.Clock, states, starts *hold) (*appointment.Service, *encounter.Service) {
	t.Helper()
	tx := postgres.NewTransactor(app)
	audit := auditevent.NewService(auditevent.NewPostgresRepository(app), tx, clk)
	clinics := organization.NewService(organization.NewPostgresRepository(app), audit, tx, clk, nil)
	roles := practitionerrole.NewService(practitionerrole.Ports{
		Repo: practitionerrole.NewPostgresRepository(app), Audit: audit, Tx: tx, Clock: clk, Clinics: clinics,
		People: practitioner.NewService(practitioner.NewPostgresRepository(app), audit, tx),
	})
	consents := consent.NewService(consent.NewPostgresRepository(app), audit, tx, clk, nil)
	repo := appointment.NewPostgresRepository(app)
	jobs, err := worker.NewInserter(app)
	if err != nil {
		t.Fatal(err)
	}
	visits := &heldVisitStates{h: states}
	appointments := appointment.NewService(appointment.Ports{
		Repo: repo, Audit: audit, Tx: tx, Clock: clk, Consents: consents, Roles: roles,
		Patients: patient.NewService(patient.NewPostgresRepository(app), audit, tx, clk, consents, appointment.NewFacts(repo)),
		Stats:    clinicstats.NewRiverQueue(jobs), InPerson: visits,
	})
	encounters := encounter.NewService(encounter.Ports{
		Repo: heldStarts{Repository: encounter.NewPostgresRepository(app), h: starts}, Audit: audit, Tx: tx, Clock: clk,
		Appointments: appointments, Reports: unsignedReports{},
	})
	visits.inner = encounters
	return appointments, encounters
}

// arrivedInPerson is seedConsultation's appointment at the clinic, the patient arrived.
func arrivedInPerson(t *testing.T, owner *pgxpool.Pool, at time.Time) consultationSeed {
	t.Helper()
	s := seedConsultation(t, owner, at)
	if _, err := owner.Exec(t.Context(), `UPDATE appointment SET visit_mode = 'in-person', status = 'arrived', arrived_at = $2 WHERE id = $1`,
		s.appointment, at); err != nil {
		t.Fatal(err)
	}
	return s
}

// within waits for done for a moment: a step that waits on a lock does not finish in it.
func within(done <-chan struct{}) {
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
	}
}

// checkNoStartedNoShow fails when the appointment is a no-show with an encounter.
func checkNoStartedNoShow(t *testing.T, owner *pgxpool.Pool, id string) {
	t.Helper()
	var status string
	var started bool
	if err := owner.QueryRow(t.Context(), `SELECT status, EXISTS (SELECT 1 FROM encounter WHERE appointment_id = $1) FROM appointment WHERE id = $1`, id).
		Scan(&status, &started); err != nil {
		t.Fatal(err)
	}
	if status == string(appointment.StatusNoShow) && started {
		t.Errorf("the appointment is a no-show with its visit started")
	}
}

// The no-show reads the visit first: the start waits for it, then finds the appointment closed.
func TestVisit_ANoShowReadFirstClosesTheStart(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	at := time.Date(2030, 1, 7, 9, 0, 0, 0, time.UTC)
	s := arrivedInPerson(t, owner, at)
	h := newHold()
	appointments, encounters := visitServices(t, app, clock.Fixed{T: at.Add(10 * time.Minute)}, h, nil)
	_, pra := callers(s)

	var statusErr, startErr error
	statusDone, startDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(statusDone)
		_, statusErr = appointments.SetStatus(context.Background(), pra, s.appointment, appointment.StatusNoShow)
	}()
	<-h.done
	go func() {
		defer close(startDone)
		_, startErr = encounters.StartVisit(context.Background(), pra, s.appointment)
	}()
	within(startDone)
	close(h.release)
	<-statusDone
	<-startDone
	if statusErr != nil || !errors.Is(startErr, encounter.ErrAppointmentClosed) {
		t.Errorf("SetStatus() = %v, StartVisit() = %v; want the no-show, then %v", statusErr, startErr, encounter.ErrAppointmentClosed)
	}
	checkNoStartedNoShow(t, owner, s.appointment)
}

// The start stores the encounter first: the no-show waits for it, then finds the visit started.
func TestVisit_AStartFirstRefusesTheNoShow(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	at := time.Date(2030, 1, 7, 9, 0, 0, 0, time.UTC)
	s := arrivedInPerson(t, owner, at)
	h := newHold()
	appointments, encounters := visitServices(t, app, clock.Fixed{T: at.Add(10 * time.Minute)}, nil, h)
	_, pra := callers(s)

	var statusErr, startErr error
	statusDone, startDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(startDone)
		_, startErr = encounters.StartVisit(context.Background(), pra, s.appointment)
	}()
	<-h.done
	go func() {
		defer close(statusDone)
		_, statusErr = appointments.SetStatus(context.Background(), pra, s.appointment, appointment.StatusNoShow)
	}()
	within(statusDone)
	close(h.release)
	<-statusDone
	<-startDone
	if startErr != nil || !errors.Is(statusErr, appointment.ErrVisitStarted) {
		t.Errorf("StartVisit() = %v, SetStatus() = %v; want the start, then %v", startErr, statusErr, appointment.ErrVisitStarted)
	}
	checkNoStartedNoShow(t, owner, s.appointment)
}
