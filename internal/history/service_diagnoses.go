package history

import (
	"context"
	"errors"
	"fmt"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/condition"
	"github.com/Shmeeshmee/salus/internal/encounter"
)

// EarlierDiagnoses returns the patient's earlier diagnoses at the practitioner caller's clinic (plan visit-record,
// GET /me/diagnoses?patient=), newest first, the main one of a field first: the confirmed and suspected Conditions of
// the visits of the caller's history of the patient (access.HistoryVisit, by encounter.Service.History) that are their
// clinic's own, coded or not. A shared visit of another clinic gives none. In one transaction, audited as a search of
// the patient, each Condition by condition.Reads. ErrNotFound, audited without the patient, when the caller has no
// history of the patient (no appointment with them under an active care consent, the admin, reception, a patient).
func (s *Service) EarlierDiagnoses(ctx context.Context, c appointment.Caller, patientID string) ([]condition.Condition, error) {
	var out []condition.Condition
	var refused bool
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		visits, err := s.Encounters.History(ctx, c, patientID)
		switch {
		case errors.Is(err, encounter.ErrNotFound):
			refused = true
			return s.recordView(ctx, c, auditevent.CodeSearchType, "", auditevent.OutcomeMinorFailure)
		case err != nil:
			return err
		}
		var own []string
		for _, v := range visits {
			if v.OrganizationID == c.OrganizationID {
				own = append(own, v.ID)
			}
		}
		if out, err = s.Conditions.OfEncounters(ctx, c, own); err != nil {
			return err
		}
		return s.recordView(ctx, c, auditevent.CodeSearchType, patientID, auditevent.OutcomeSuccess)
	})
	switch {
	case err != nil:
		return nil, fmt.Errorf("history: earlier diagnoses: %w", err)
	case refused:
		return nil, ErrNotFound
	}
	return out, nil
}
