package encounter

import (
	"context"
	"time"

	"github.com/Shmeeshmee/salus/pkg/keyset"
)

// Repository stores the encounters. Row-level security shows a transaction the encounters of the patient set
// by SetPatient, and of the clinic set by SetClinic those of its appointments with an active consent and,
// after a revocation, of those that started before it.
type Repository interface {
	// SetPatient scopes the rest of the transaction in ctx to the patient id.
	SetPatient(ctx context.Context, id string) error
	// SetClinic scopes the rest of the transaction in ctx to the clinic id.
	SetClinic(ctx context.Context, id string) error
	// Start stores e in progress unless its appointment has an encounter already, and returns the
	// appointment's encounter and whether this call created it: two starts at once give one.
	Start(ctx context.Context, e Encounter) (Encounter, bool, error)
	// Finish finishes the appointment's encounter at at when it is in progress, and returns it and whether
	// it changed; nothing when there is none or it is finished.
	Finish(ctx context.Context, appointmentID string, at time.Time) (Encounter, bool, error)
	// Close is Finish for an in-person visit closed without its signed report, storing the reason and the note
	// ("" for none) with it.
	Close(ctx context.Context, appointmentID string, at time.Time, reason ClosedReason, note string) (Encounter, bool, error)
	// Visit returns the appointment's encounter with its reason, locked against another finish or close until the
	// transaction ends, or ErrNotFound.
	Visit(ctx context.Context, appointmentID string) (Encounter, error)
	// ByID returns the encounter, or ErrNotFound (also outside the scope, or for an id that is not a UUID).
	ByID(ctx context.Context, id string) (Encounter, error)
	// Organization returns the clinic of the encounter id whatever the scope (encounter_organization), and
	// nothing else of it: ErrNotFound for an unknown id or one that is not a UUID.
	Organization(ctx context.Context, id string) (string, error)
	// Search returns the encounters of the appointment and the patient of f, when set, that the scope shows.
	Search(ctx context.Context, f Filter) ([]Encounter, error)
	// PatientHistory returns the patient's encounters the scope shows, at the clinic org when set, after the page's
	// position (by start, then "Encounter/<id>"), newest first, p.Limit at most.
	// OfPatient returns the patient's encounters the scope shows, oldest first.
	OfPatient(ctx context.Context, patientID string) ([]Encounter, error)
	PatientHistory(ctx context.Context, patientID, org string, p keyset.Page) ([]Encounter, error)
}
