package appointment

import "errors"

// The errors of the appointment domain. Their text carries no id, time or personal data.
var (
	// ErrNotFound is returned for an appointment that does not exist or that the caller may not see: its
	// existence is not disclosed.
	ErrNotFound = errors.New("appointment: not found")
	// ErrForbidden is returned when the caller may see the appointment but not do what they asked (staff
	// booking, an admin marking a status), or searches outside their own.
	ErrForbidden = errors.New("appointment: forbidden")
	// ErrProfileRequired is returned when a patient without a profile books.
	ErrProfileRequired = errors.New("appointment: profile required")
	// ErrConsentRequired is returned when a patient books with a clinic that holds no active consent of
	// theirs.
	ErrConsentRequired = errors.New("appointment: consent required")
	// ErrSlotUnavailable is returned when the slot is not free, not ahead, not of a listed clinic, or its time
	// is booked with the practitioner already.
	ErrSlotUnavailable = errors.New("appointment: slot unavailable")
	// ErrCancellationWindowClosed is returned when a patient cancels less than 24 hours before the start.
	ErrCancellationWindowClosed = errors.New("appointment: cancellation window closed")
	// ErrClosed is returned when an appointment that is no longer booked is changed.
	ErrClosed = errors.New("appointment: no longer booked")
	// ErrVersionConflict is returned when staff change an appointment at a version that is not its current one.
	ErrVersionConflict = errors.New("appointment: version conflict")
	// ErrNotInPerson is returned when a video visit is marked arrived at the desk.
	ErrNotInPerson = errors.New("appointment: not in person")
	// ErrNotStarted is returned when an appointment is marked fulfilled or no-show before its start.
	ErrNotStarted = errors.New("appointment: not started")
	// ErrInvalidService is returned for a booking that names a service its clinic does not offer, active, in the
	// slot's visit mode (docs/plans/clinic-cms.md, E).
	ErrInvalidService = errors.New("appointment: invalid service")
	// ErrInvalidStatus is returned for a status a practitioner may not set (only fulfilled and noshow).
	ErrInvalidStatus = errors.New("appointment: invalid status")
	// ErrRescheduleWindowClosed is returned when a patient reschedules inside the clinic's notice (SAL-34).
	ErrRescheduleWindowClosed = errors.New("appointment: reschedule window closed")
	// ErrRescheduleLimit is returned when the appointment was rescheduled as often as the clinic allows (SAL-34).
	ErrRescheduleLimit = errors.New("appointment: reschedule limit reached")
	// ErrNotReschedulable is returned for a reschedule the clinic's rules never allow: another role's slot, a slot of the other visit mode, the
	// consultation's join window open, or self-service rescheduling off (SAL-34).
	ErrNotReschedulable = errors.New("appointment: not reschedulable")
	// ErrPaymentDeclined is returned when the payment of a priced booking is declined: nothing was booked.
	ErrPaymentDeclined = errors.New("appointment: payment declined")
	// ErrLinkInvalid is returned for a one-time link that is unknown, used or expired, alike (SAL-34).
	ErrLinkInvalid = errors.New("appointment: link invalid")
	// ErrInvalidEntry is returned for a waitlist request with neither or both of a role and a specialty, an unknown one,
	// dates out of order or more than 90 days ahead, or times out of order (SAL-35).
	ErrInvalidEntry = errors.New("appointment: invalid waitlist entry")
	// ErrWaitlistOff is returned when the clinic offers no waitlist (SAL-35).
	ErrWaitlistOff = errors.New("appointment: waitlist off")
	// ErrTooManyEntries is returned when the patient has as many active entries with the clinic as allowed (SAL-35).
	ErrTooManyEntries = errors.New("appointment: too many waitlist entries")
	// ErrOfferExpired is returned when an offer is accepted after its hold, or once it closed (SAL-35).
	ErrOfferExpired = errors.New("appointment: offer expired")
	// ErrOfferNotDue is returned when an offer's expiry runs before the offer's end (SAL-35).
	ErrOfferNotDue = errors.New("appointment: offer not due to expire")
	// ErrInvalidPriority is returned for a waitlist priority outside 0 to 100 (SAL-35).
	ErrInvalidPriority = errors.New("appointment: invalid priority")
	// ErrLinkRateLimited is returned when an address looked up too many links in a short time (SAL-34).
	ErrLinkRateLimited = errors.New("appointment: too many link lookups")
	// ErrConfirmCancelRequired is returned for a link's cancel without its ticked box (ADR 0015 "Scanners that click").
	ErrConfirmCancelRequired = errors.New("appointment: cancel not confirmed")
	// ErrReminderGone is returned for a reminder that is no longer to be sent: already dispatched, cancelled or skipped,
	// or its appointment no longer booked at the start it was scheduled for, or started (SAL-33).
	ErrReminderGone = errors.New("appointment: reminder no longer applies")
	// ErrCorrectionWindowClosed is returned when a no-show or an attendance is corrected more than 30 days after the
	// start (SAL-36, Q6).
	ErrCorrectionWindowClosed = errors.New("appointment: correction window closed")
	// ErrInvalidRange is returned for a range of the no-show flags that is missing, reversed or too long (SAL-36).
	ErrInvalidRange = errors.New("appointment: invalid range")
	// ErrResourceBusy is returned when the visit's service needs a device another visit holds at an overlapping time
	// (U4 of docs/clinic-cms/WAVE6.md, RM1).
	ErrResourceBusy = errors.New("appointment: device busy")
	// ErrVisitStarted is returned for a no-show of an in-person visit already started: it is closed with a reason
	// instead (plan visit-close, decision 5).
	ErrVisitStarted = errors.New("appointment: the visit has started")
	// ErrReportRequired is returned when the practitioner marks an in-person visit fulfilled by hand before its visit
	// report is signed (plan visit-close, decision 8).
	ErrReportRequired = errors.New("appointment: the visit report is not signed")
)

// ErrShortKey is returned for a pseudonym key shorter than 32 bytes (nil asks for no pseudonyms at all).
var ErrShortKey = errors.New("appointment: the pseudonym key is shorter than 32 bytes")
