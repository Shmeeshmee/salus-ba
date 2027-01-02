package encounter

import "errors"

// The errors of the encounter domain. Their text carries no id or personal data.
var (
	// ErrNotFound is returned for an encounter, or an appointment, that does not exist or that the caller
	// may not see: its existence is not disclosed.
	ErrNotFound = errors.New("encounter: not found")
	// ErrForbidden is returned when a practitioner searches for another practitioner's encounters.
	ErrForbidden = errors.New("encounter: forbidden")
)

// The refusals of an in-person visit's start and finish (service_visit.go).
var (
	// ErrConsentRequired is returned to the appointment's practitioner when the patient has no active care consent
	// with the clinic.
	ErrConsentRequired = errors.New("encounter: consent required")
	// ErrNotInPerson is returned for a video visit, whose encounter its call drives.
	ErrNotInPerson = errors.New("encounter: not an in-person visit")
	// ErrNotArrived is returned for an in-person visit whose patient has not arrived yet.
	ErrNotArrived = errors.New("encounter: the patient has not arrived")
	// ErrAppointmentClosed is returned for an appointment cancelled, a no-show, or fulfilled without an encounter.
	ErrAppointmentClosed = errors.New("encounter: the appointment is closed")
	// ErrNotStarted is returned for the finish of a visit that was never started.
	ErrNotStarted = errors.New("encounter: the visit has not been started")
	// ErrReportRequired is returned for the finish of an in-person visit whose visit report is not signed (plan
	// visit-close, decision 1): it is closed with a reason instead.
	ErrReportRequired = errors.New("encounter: the visit report is not signed")
	// ErrInvalidReason is returned for a close without a known reason, or with a note where none belongs or of
	// the wrong length.
	ErrInvalidReason = errors.New("encounter: invalid closing reason")
)
