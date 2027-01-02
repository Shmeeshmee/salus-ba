// Package encounter is the FHIR R4 Encounter of an appointment's video consultation
// (docs/consultation/SPEC.md §2 "Encounter"): class VR (virtual), started when the practitioner first joins
// and finished when the consultation ends. It holds no clinical content, only that a consultation took place
// and when. The lifecycle (videosession) drives it; there is no FHIR create or update. A finished encounter
// never changes again. Who sees it follows its appointment (access.Appointment); every read and write is
// audited.
package encounter

import "time"

// Status is Encounter.status, the two the consultation uses.
type Status string

// The statuses.
const (
	StatusInProgress Status = "in-progress"
	StatusFinished   Status = "finished"
)

// Class is Encounter.class (http://terminology.hl7.org/CodeSystem/v3-ActCode): a video consultation or an
// in-person visit.
type Class string

// The classes.
const (
	ClassVirtual    Class = "VR"
	ClassAmbulatory Class = "AMB"
)

// Encounter is one consultation. PatientID and PractitionerRoleID are its subject and participant, copied
// once from the appointment when it starts.
type Encounter struct {
	PeriodStart        time.Time // Encounter.period.start: the practitioner's first join
	PeriodEnd          time.Time // Encounter.period.end; zero while in progress
	LastUpdated        time.Time // meta.lastUpdated
	ID                 string
	AppointmentID      string // Encounter.appointment
	OrganizationID     string // Encounter.serviceProvider
	PatientID          string // Encounter.subject
	PractitionerRoleID string // Encounter.participant.individual
	Status             Status
	Class              Class // VR for a video consultation, AMB for an in-person visit
	// ClosedReason and ClosedNote say why an in-person visit was finished without its signed report (plan visit-close):
	// set only by the visit's own reads and writes (Repository.Visit, Finish, Close), for its practitioner; every
	// other read leaves them empty, so that the desk, the patient and another clinic never receive them (decision 4).
	ClosedReason ClosedReason
	ClosedNote   string
	VersionID    int32 // meta.versionId
}

// ClosedReason is why an in-person visit was closed without a signed visit report (plan visit-close, decision 2).
type ClosedReason string

// The reasons.
const (
	ClosedPatientLeft ClosedReason = "patient_left"
	ClosedOther       ClosedReason = "other" // with a note of 1 to MaxClosedNote characters
)

// MaxClosedNote is the longest note of the reason other, in characters.
const MaxClosedNote = 200

// Visit is an encounter in a practitioner's view of the patient's history (ADR 0014): Shared marks another
// clinic's visit the patient shared with the practitioner's clinic.
type Visit struct {
	Encounter
	Shared bool
}

// Filter narrows a search: the appointment, the patient and the practitioner behind the role, when set. A page of it
// starts after the position (AfterStart, AfterID) in the search's order, by period start then id, when AfterID is set,
// and holds Limit encounters at most when Limit is (SearchPage).
type Filter struct {
	AfterStart     time.Time
	AppointmentID  string
	PatientID      string
	PractitionerID string
	AfterID        string
	Limit          int // set by the service; 0 for every match
}

// Page is one page of a search: its encounters, and whether more may follow the last (the next page starts after it).
type Page struct {
	Encounters []Encounter
	More       bool
}
