package encounter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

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
	_, existing, err := s.visit(ctx, c, appointmentID, true)
	switch {
	case err != nil:
		return Encounter{}, err
	case existing.ID != "":
		return existing, s.record(ctx, c, auditevent.CodeRead, existing.ID, auditevent.OutcomeSuccess)
	}
	// The appointment is read again locked, so that a status set at the same time, which locks it too, either waits
	// for the start or is seen here (plan visit-close, decision 5).
	a, err := s.Appointments.LookupLocked(ctx, appointmentID)
	switch {
	case errors.Is(err, appointment.ErrNotFound):
		return Encounter{}, ErrNotFound
	case err != nil:
		return Encounter{}, err
	}
	switch a.Status {
	case appointment.StatusArrived:
	case appointment.StatusBooked:
		return Encounter{}, ErrNotArrived
	default:
		return Encounter{}, ErrAppointmentClosed
	}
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
// the appointment's outcome as the video path does (fulfilled: the patient came). Only the appointment's practitioner,
// once its visit report is signed (plan visit-close, decision 1); the finish needs no active consent, so that a visit
// started before a revocation can still be closed. Idempotent: a finished encounter is given back unchanged (audited as
// a read) and nothing more is recorded. Refusals, audited without an entity: ErrForbidden, ErrNotFound, ErrNotInPerson,
// ErrNotStarted, ErrReportRequired.
func (s *Service) FinishVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error) {
	return s.end(ctx, c, appointmentID, "finish visit", nil, func(ctx context.Context, e Encounter) (Encounter, bool, error) {
		signed, err := s.Reports.VisitReportSigned(ctx, e.ID)
		switch {
		case err != nil:
			return Encounter{}, false, err
		case !signed:
			return Encounter{}, false, ErrReportRequired
		}
		return s.Repo.Finish(ctx, appointmentID, s.Clock.Now())
	})
}

// CloseVisit finishes the in-person visit of the appointment id now without its signed report, with the reason and,
// for other, its note of 1 to MaxClosedNote characters (trimmed), as FinishVisit does otherwise (plan visit-close,
// decision 2): audited, the appointment fulfilled, idempotent (a finished visit keeps what it has, reason or none).
// The report can still be signed after. Refusals, audited without an entity: ErrForbidden, ErrNotFound, ErrNotInPerson,
// then ErrInvalidReason, ErrNotStarted.
func (s *Service) CloseVisit(ctx context.Context, c appointment.Caller, appointmentID string, reason ClosedReason, note string) (Encounter, error) {
	note = strings.TrimSpace(note)
	invalid := ErrInvalidReason
	switch n := utf8.RuneCountInString(note); {
	case reason == ClosedPatientLeft && n == 0, reason == ClosedOther && n >= 1 && n <= MaxClosedNote:
		invalid = nil
	}
	return s.end(ctx, c, appointmentID, "close visit", invalid, func(ctx context.Context, _ Encounter) (Encounter, bool, error) {
		return s.Repo.Close(ctx, appointmentID, s.Clock.Now(), reason, note)
	})
}

// finisher finishes the in-progress, locked encounter e of a visit, and gives it and whether it changed, or a refusal.
type finisher func(ctx context.Context, e Encounter) (Encounter, bool, error)

// end ends the in-person visit of the appointment id with finish in a transaction, unless the caller may not or
// invalid refuses it; op names the operation in an error.
func (s *Service) end(ctx context.Context, c appointment.Caller, appointmentID, op string, invalid error, finish finisher) (Encounter, error) {
	var out Encounter
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.endVisit(ctx, c, appointmentID, invalid, finish)
		if refused = refusal(err); refused != nil {
			return s.record(ctx, c, auditevent.CodeUpdate, "", auditevent.OutcomeMinorFailure)
		}
		return err
	})
	switch {
	case err != nil:
		return Encounter{}, fmt.Errorf("encounter: %s: %w", op, err)
	case refused != nil:
		return Encounter{}, refused
	}
	return out, nil
}

// endVisit is end in its transaction, audited but for a refusal. The encounter stays locked from its read to the
// commit, so that a finish and a close at once give one result: the second finds it finished.
func (s *Service) endVisit(ctx context.Context, c appointment.Caller, appointmentID string, invalid error, finish finisher) (Encounter, error) {
	_, existing, err := s.visit(ctx, c, appointmentID, false)
	switch {
	case err != nil:
		return Encounter{}, err
	case invalid != nil: // only the visit's practitioner learns that the request was invalid
		return Encounter{}, invalid
	case existing.ID == "":
		return Encounter{}, ErrNotStarted
	case existing.Status == StatusFinished:
		return existing, s.record(ctx, c, auditevent.CodeRead, existing.ID, auditevent.OutcomeSuccess)
	}
	e, changed, err := finish(ctx, existing)
	switch {
	case err != nil:
		return Encounter{}, err
	case !changed:
		return Encounter{}, errors.New("the locked encounter did not change")
	}
	if err := s.record(ctx, c, auditevent.CodeUpdate, e.ID, auditevent.OutcomeSuccess); err != nil {
		return Encounter{}, err
	}
	return e, s.Appointments.RecordConsultationOutcome(ctx, VisitAgent, appointmentID, true)
}

// visit scopes the transaction in ctx to the caller's clinic and gives the caller's attendance of the in-person
// appointment id and its encounter with its reason (none: a zero ID), locked until the transaction ends, when the
// caller is its practitioner, with the patient's active consent when consent is asked.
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
	e, err := s.Repo.Visit(ctx, id)
	if errors.Is(err, ErrNotFound) {
		err = nil
	}
	return att, e, err
}

// VisitState tells whether the visit of the appointment id was started (it has an encounter) and its visit report
// signed, read in the caller's transaction and scope, unaudited: for the appointment's status rule (plan visit-close,
// decisions 5 and 8), which decides and audits itself.
func (s *Service) VisitState(ctx context.Context, appointmentID string) (appointment.VisitState, error) {
	e, err := s.existing(ctx, appointmentID)
	switch {
	case errors.Is(err, ErrNotFound):
		return appointment.VisitState{}, nil
	case err != nil:
		return appointment.VisitState{}, fmt.Errorf("encounter: visit state: %w", err)
	}
	signed, err := s.Reports.VisitReportSigned(ctx, e.ID)
	if err != nil {
		return appointment.VisitState{}, fmt.Errorf("encounter: visit state: %w", err)
	}
	return appointment.VisitState{Started: true, ReportSigned: signed}, nil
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

// refusal gives err when it is a refusal of a visit's start, finish or close, else nil.
func refusal(err error) error {
	for _, r := range []error{
		ErrForbidden, ErrNotFound, ErrConsentRequired, ErrNotInPerson, ErrNotArrived, ErrAppointmentClosed, ErrNotStarted,
		ErrReportRequired, ErrInvalidReason,
	} {
		if errors.Is(err, r) {
			return r
		}
	}
	return nil
}
