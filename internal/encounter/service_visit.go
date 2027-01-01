package encounter

import (
	"context"
	"errors"
	"fmt"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/schedule"
)

// VisitAgent is the agent an in-person visit's outcome is recorded as on its appointment
// (appointment.RecordConsultationOutcome), as the video path records it as its own; the practitioner's finish itself is
// audited as theirs on the encounter.
const VisitAgent = "in_person_visit_finish"

// StartVisit starts the in-person visit of the appointment id at the clinic (docs/visit-record): an encounter of class
// AMB in progress from now, with the appointment's patient, role and clinic. Only the appointment's practitioner, with
// the patient's active care consent, once the patient has arrived. Idempotent: an appointment with an encounter gets it
// back unchanged, also when finished (audited as a read). The appointment's status is left as it is. Refusals, audited
// without an entity: ErrForbidden (anyone but its practitioner: another doctor, the admin, the desk, a patient),
// ErrNotFound, ErrConsentRequired, ErrNotInPerson, ErrNotArrived, ErrAppointmentClosed.
func (s *Service) StartVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error) {
	var out Encounter
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.startVisit(ctx, c, appointmentID)
		if refused = refusal(err); refused != nil {
			return s.record(ctx, c, auditevent.CodeCreate, "", auditevent.OutcomeMinorFailure)
		}
		return err
	})
	switch {
	case err != nil:
		return Encounter{}, fmt.Errorf("encounter: start visit: %w", err)
	case refused != nil:
		return Encounter{}, refused
	}
	return out, nil
}

// startVisit is StartVisit in its transaction, audited but for a refusal.
func (s *Service) startVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error) {
	att, existing, err := s.visit(ctx, c, appointmentID, true)
	switch {
	case err != nil:
		return Encounter{}, err
	case existing.ID != "":
		return existing, s.record(ctx, c, auditevent.CodeRead, existing.ID, auditevent.OutcomeSuccess)
	}
	switch att.Appointment.Status {
	case appointment.StatusArrived:
	case appointment.StatusBooked:
		return Encounter{}, ErrNotArrived
	default:
		return Encounter{}, ErrAppointmentClosed
	}
	a := att.Appointment
	e, created, err := s.Repo.Start(ctx, Encounter{
		AppointmentID: a.ID, OrganizationID: a.OrganizationID, PatientID: a.PatientID, PractitionerRoleID: a.PractitionerRoleID,
		Status: StatusInProgress, Class: ClassAmbulatory, PeriodStart: s.Clock.Now(),
	})
	if err != nil {
		return Encounter{}, err
	}
	interaction := auditevent.CodeRead // a concurrent start created it
	if created {
		interaction = auditevent.CodeCreate
	}
	return e, s.record(ctx, c, interaction, e.ID, auditevent.OutcomeSuccess)
}

// FinishVisit finishes the in-person visit of the appointment id now, audited as the practitioner's update, and records
// the appointment's outcome as the video path does (fulfilled: the patient came). Only the appointment's practitioner;
// the finish needs no active consent, so that a visit started before a revocation can still be closed. Idempotent: a
// finished encounter is given back unchanged (audited as a read) and nothing more is recorded. Refusals, audited
// without an entity: ErrForbidden, ErrNotFound, ErrNotInPerson, ErrNotStarted.
func (s *Service) FinishVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error) {
	var out Encounter
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.finishVisit(ctx, c, appointmentID)
		if refused = refusal(err); refused != nil {
			return s.record(ctx, c, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure)
		}
		return err
	})
	switch {
	case err != nil:
		return Encounter{}, fmt.Errorf("encounter: finish visit: %w", err)
	case refused != nil:
		return Encounter{}, refused
	}
	return out, nil
}

// finishVisit is FinishVisit in its transaction, audited but for a refusal.
func (s *Service) finishVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error) {
	_, existing, err := s.visit(ctx, c, appointmentID, false)
	switch {
	case err != nil:
		return Encounter{}, err
	case existing.ID == "":
		return Encounter{}, ErrNotStarted
	case existing.Status == StatusFinished:
		return existing, s.record(ctx, c, auditevent.CodeRead, existing.ID, auditevent.OutcomeSuccess)
	}
	e, changed, err := s.Repo.Finish(ctx, appointmentID, s.Clock.Now())
	switch {
	case err != nil:
		return Encounter{}, err
	case !changed: // finished concurrently
		if e, err = s.existing(ctx, appointmentID); err != nil {
			return Encounter{}, err
		}
		return e, s.record(ctx, c, auditevent.CodeRead, e.ID, auditevent.OutcomeSuccess)
	}
	if err := s.record(ctx, c, auditevent.CodeUpdate, e.ID, auditevent.OutcomeSuccess); err != nil {
		return Encounter{}, err
	}
	return e, s.Appointments.RecordConsultationOutcome(ctx, VisitAgent, appointmentID, true)
}

// visit scopes the transaction in ctx to the caller's clinic and gives the caller's attendance of the in-person
// appointment id and its encounter (none: a zero ID), when the caller is its practitioner, with the patient's active
// consent when consent is asked.
func (s *Service) visit(ctx context.Context, c appointment.Caller, id string, consent bool) (appointment.Attendance, Encounter, error) {
	if c.OrganizationID == "" || c.Reception {
		return appointment.Attendance{}, Encounter{}, ErrForbidden
	}
	if err := s.Repo.SetClinic(ctx, c.OrganizationID); err != nil {
		return appointment.Attendance{}, Encounter{}, err
	}
	att, err := s.Appointments.Attendance(ctx, c, id)
	switch {
	case errors.Is(err, appointment.ErrNotFound):
		return appointment.Attendance{}, Encounter{}, ErrNotFound
	case err != nil:
		return appointment.Attendance{}, Encounter{}, err
	case !att.Practitioner:
		return appointment.Attendance{}, Encounter{}, ErrForbidden
	case consent && !att.ConsentActive:
		return appointment.Attendance{}, Encounter{}, ErrConsentRequired
	case att.Appointment.Mode != schedule.ModeInPerson:
		return appointment.Attendance{}, Encounter{}, ErrNotInPerson
	}
	e, err := s.existing(ctx, id)
	if errors.Is(err, ErrNotFound) {
		err = nil
	}
	return att, e, err
}

// existing gives the appointment's encounter the scope shows, or ErrNotFound.
func (s *Service) existing(ctx context.Context, appointmentID string) (Encounter, error) {
	found, err := s.Repo.Search(ctx, Filter{AppointmentID: appointmentID})
	switch {
	case err != nil:
		return Encounter{}, err
	case len(found) == 0:
		return Encounter{}, ErrNotFound
	}
	return found[0], nil
}

// refusal gives err when it is a refusal of a visit's start or finish, else nil.
func refusal(err error) error {
	for _, r := range []error{ErrForbidden, ErrNotFound, ErrConsentRequired, ErrNotInPerson, ErrNotArrived, ErrAppointmentClosed, ErrNotStarted} {
		if errors.Is(err, r) {
			return r
		}
	}
	return nil
}
