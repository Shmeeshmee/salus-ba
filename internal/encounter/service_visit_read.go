package encounter

import (
	"context"
	"errors"
	"fmt"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/schedule"
)

// VisitOutcome is what the visit's practitioner and the clinic's administrator read of an in-person visit (plan
// visit-close, decision 4): its state, the reason it was closed without its signed report, and whether the report is
// signed; nothing of the report itself.
type VisitOutcome struct {
	Status       Status
	ClosedReason ClosedReason
	ClosedNote   string
	ReportSigned bool
}

// ReadVisit gives the outcome of the in-person visit of the appointment id, audited as the caller's read of its
// encounter. Only the appointment's practitioner and the clinic's administrator, while they see the appointment
// (access.Appointment: after a revocation too, once it has passed); no consent is asked, as the finish asks none.
// Refusals, audited without an entity: ErrForbidden (reception, a patient, another doctor), ErrNotFound (no such
// appointment the caller may see, or a visit not started), ErrNotInPerson.
func (s *Service) ReadVisit(ctx context.Context, c appointment.Caller, appointmentID string) (VisitOutcome, error) {
	var out VisitOutcome
	var refused error
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.readVisit(ctx, c, appointmentID)
		if refused = refusal(err); refused != nil {
			return s.record(ctx, c, auditevent.CodeRead, "", auditevent.OutcomeMinorFailure)
		}
		return err
	})
	switch {
	case err != nil:
		return VisitOutcome{}, fmt.Errorf("encounter: read visit: %w", err)
	case refused != nil:
		return VisitOutcome{}, refused
	}
	return out, nil
}

// readVisit is ReadVisit in its transaction, audited but for a refusal.
func (s *Service) readVisit(ctx context.Context, c appointment.Caller, appointmentID string) (VisitOutcome, error) {
	if c.OrganizationID == "" || c.Reception {
		return VisitOutcome{}, ErrForbidden
	}
	if err := s.Repo.SetClinic(ctx, c.OrganizationID); err != nil {
		return VisitOutcome{}, err
	}
	att, err := s.Appointments.Attendance(ctx, c, appointmentID)
	switch {
	case errors.Is(err, appointment.ErrNotFound):
		return VisitOutcome{}, ErrNotFound
	case err != nil:
		return VisitOutcome{}, err
	case !att.Practitioner && !c.Admin:
		return VisitOutcome{}, ErrForbidden
	case att.Appointment.Mode != schedule.ModeInPerson:
		return VisitOutcome{}, ErrNotInPerson
	}
	e, err := s.Repo.Visit(ctx, appointmentID)
	if err != nil {
		return VisitOutcome{}, err
	}
	signed, err := s.Reports.VisitReportSigned(ctx, e.ID)
	if err != nil {
		return VisitOutcome{}, err
	}
	out := VisitOutcome{Status: e.Status, ClosedReason: e.ClosedReason, ClosedNote: e.ClosedNote, ReportSigned: signed}
	return out, s.record(ctx, c, auditevent.CodeRead, e.ID, auditevent.OutcomeSuccess)
}
