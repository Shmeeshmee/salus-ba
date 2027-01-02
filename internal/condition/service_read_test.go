package condition_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auditevent"
	"github.com/Shmeeshmee/salus/internal/condition"
	"github.com/Shmeeshmee/salus/internal/encounter"
)

type txKey struct{}

// fakeTx runs fn in a marked context.
type fakeTx struct{}

func (fakeTx) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

// fakeReadRepo holds one Condition, seen in the scope of its clinic or its patient.
type fakeReadRepo struct {
	scope  string
	c      condition.Condition
	asked  []string // the practitioners Confirmed was asked for
	shared bool     // another clinic's Condition reads as shared with the scope's clinic
}

func (f *fakeReadRepo) SetClinic(_ context.Context, id string) error {
	f.scope = "clinic " + id
	return nil
}
func (f *fakeReadRepo) SetPatient(_ context.Context, id string) error {
	f.scope = "patient " + id
	return nil
}

// Confirmed gives the held Condition's document and field when it is confirmed, of the clinic org, or, standing in
// for history_confirmed_conditions, when the scope's practitioner is shared.
func (f *fakeReadRepo) Confirmed(ctx context.Context, org, practitionerID string, documentIDs []string) (map[string][]condition.FieldCode, error) {
	if ctx.Value(txKey{}) == nil || f.scope != "clinic "+org {
		return nil, errors.New("read outside the clinic's scope or transaction")
	}
	f.asked = append(f.asked, practitionerID)
	out := map[string][]condition.FieldCode{}
	for _, id := range documentIDs {
		if id == f.c.DocumentID && f.c.VerificationStatus == condition.VerificationConfirmed && (f.c.OrganizationID == org || f.shared) {
			out[id] = append(out[id], condition.FieldCode{Key: f.c.FieldKey, Code: f.c.Code})
		}
	}
	return out, nil
}

// Recent gives the held Condition's code when it is the role's at the clinic org and counts (confirmed or provisional).
func (f *fakeReadRepo) Recent(ctx context.Context, org, role string, limit int) ([]string, error) {
	if ctx.Value(txKey{}) == nil || f.scope != "clinic "+org {
		return nil, errors.New("read outside the clinic's scope or transaction")
	}
	f.asked = append(f.asked, role)
	if f.c.OrganizationID != org || f.c.PractitionerRoleID != role || f.c.VerificationStatus == condition.VerificationUnconfirmed || limit < 1 {
		return []string{}, nil
	}
	return []string{f.c.Code}, nil
}

// OfEncounters gives the held Condition when its encounter is asked for at its clinic org.
func (f *fakeReadRepo) OfEncounters(ctx context.Context, org string, encounterIDs []string) ([]condition.Condition, error) {
	if ctx.Value(txKey{}) == nil || f.scope != "clinic "+org {
		return nil, errors.New("read outside the clinic's scope or transaction")
	}
	if f.c.OrganizationID != org || !slices.Contains(encounterIDs, f.c.EncounterID) {
		return []condition.Condition{}, nil
	}
	return []condition.Condition{f.c}, nil
}

func (f *fakeReadRepo) ByID(_ context.Context, id string) (condition.Condition, error) {
	if id != f.c.ID || (f.scope != "clinic "+f.c.OrganizationID && f.scope != "patient "+f.c.PatientID) {
		return condition.Condition{}, condition.ErrNotFound
	}
	return f.c, nil
}

// fakeEncounters gives the encounter with the caller's attendance.
type fakeEncounters struct{ att appointment.Attendance }

func (f fakeEncounters) Access(context.Context, appointment.Caller, string) (encounter.Encounter, appointment.Attendance, error) {
	return encounter.Encounter{ID: other, OrganizationID: clinic, PatientID: patient}, f.att, nil
}

type fakeAudit struct{ events []auditevent.AuditEvent }

func (a *fakeAudit) Record(ctx context.Context, e auditevent.AuditEvent) error {
	if ctx.Value(txKey{}) == nil {
		return errors.New("audited outside a transaction")
	}
	a.events = append(a.events, e)
	return nil
}

const (
	condID    = "00000000-0000-4000-8000-0000000000c9"
	account   = "00000000-0000-4000-8000-0000000000a9"
	unrelated = "00000000-0000-4000-8000-0000000000ee"
)

var (
	practitioner = appointment.Caller{AccountID: account, OrganizationID: clinic, PractitionerID: unrelated}
	thePatient   = appointment.Caller{AccountID: account, PatientID: patient}
)

func attendance(isPractitioner, isPatient, consent bool) appointment.Attendance {
	return appointment.Attendance{
		Appointment:   appointment.Appointment{PatientID: patient, PractitionerRoleID: role, OrganizationID: clinic, Start: signedAt.Add(-time.Hour)},
		ConsentActive: consent, Practitioner: isPractitioner, Patient: isPatient,
	}
}

func reads(att appointment.Attendance) (*condition.Reads, *fakeAudit) {
	c := valid()
	c.ID, c.VersionID, c.LastUpdated = condID, 1, signedAt
	audit := &fakeAudit{}
	return condition.NewReads(condition.ReadPorts{
		Repo: &fakeReadRepo{c: c}, Encounters: fakeEncounters{att: att}, Audit: audit, Tx: fakeTx{},
	}), audit
}

// The encounter's practitioner with the patient's consent, and the patient whatever the consent, read a
// Condition: it is part of the signed document (access.SignedDocument). Audited as a read of it.
func TestGet_ThePractitionerAndThePatientReadTheCondition(t *testing.T) {
	for name, tt := range map[string]struct {
		c   appointment.Caller
		att appointment.Attendance
	}{
		"the practitioner":                   {practitioner, attendance(true, false, true)},
		"the patient":                        {thePatient, attendance(false, true, true)},
		"the patient after their revocation": {thePatient, attendance(false, true, false)},
	} {
		svc, audit := reads(tt.att)
		got, err := svc.Get(context.Background(), tt.c, condID)
		if err != nil || got.Code != "J06.9" {
			t.Errorf("%s: Get = %+v, %v", name, got, err)
			continue
		}
		if len(audit.events) != 1 || audit.events[0].EntityReference != "Condition/"+condID || audit.events[0].Outcome != auditevent.OutcomeSuccess ||
			audit.events[0].Subtype.Code != auditevent.CodeRead || audit.events[0].OrganizationID != clinic {
			t.Errorf("%s: audit = %+v", name, audit.events)
		}
	}
}

// Anyone else is refused, audited: another practitioner of the clinic and its admin (forbidden), the practitioner
// after a revocation (consent required), a Condition the caller's scope does not see (not found).
func TestGet_Refusals(t *testing.T) {
	admin := appointment.Caller{AccountID: account, OrganizationID: clinic, Admin: true}
	for name, tt := range map[string]struct {
		want error
		id   string
		c    appointment.Caller
		att  appointment.Attendance
	}{
		"another practitioner":     {condition.ErrForbidden, condID, practitioner, attendance(false, false, true)},
		"the admin":                {condition.ErrForbidden, condID, admin, attendance(false, false, true)},
		"after a revocation":       {condition.ErrConsentRequired, condID, practitioner, attendance(true, false, false)},
		"another clinic":           {condition.ErrNotFound, condID, appointment.Caller{AccountID: account, OrganizationID: unrelated}, attendance(true, false, true)},
		"another patient":          {condition.ErrNotFound, condID, appointment.Caller{AccountID: account, PatientID: unrelated}, attendance(false, true, true)},
		"no such Condition":        {condition.ErrNotFound, unrelated, practitioner, attendance(true, false, true)},
		"an account with no scope": {condition.ErrNotFound, condID, appointment.Caller{AccountID: account}, attendance(true, false, true)},
	} {
		svc, audit := reads(tt.att)
		if _, err := svc.Get(context.Background(), tt.c, tt.id); !errors.Is(err, tt.want) {
			t.Errorf("%s: Get = %v, want %v", name, err, tt.want)
		}
		if len(audit.events) != 1 || audit.events[0].Outcome == auditevent.OutcomeSuccess {
			t.Fatalf("%s: audit = %+v, want the refusal", name, audit.events)
		}
		// A refusal of a Condition the caller sees names it, under its clinic; one it does not see names nothing.
		ref, org := "", tt.c.OrganizationID
		if !errors.Is(tt.want, condition.ErrNotFound) {
			ref, org = "Condition/"+condID, clinic
		}
		if e := audit.events[0]; e.EntityReference != ref || e.OrganizationID != org {
			t.Errorf("%s: audited %q under %q, want %q under %q", name, e.EntityReference, e.OrganizationID, ref, org)
		}
	}
}

// Confirmed gives, for the history's documents, the keys of the coded fields whose Condition is confirmed, read in
// the practitioner's clinic scope for them; an unconfirmed one, or any for a caller without a practitioner of a
// clinic, gives none. Unaudited: the documents it qualifies are.
func TestConfirmed_GivesTheConfirmedFieldsOfTheDocuments(t *testing.T) {
	t.Parallel()
	c := valid()
	repo := &fakeReadRepo{c: c}
	audit := &fakeAudit{}
	svc := condition.NewReads(condition.ReadPorts{Repo: repo, Encounters: fakeEncounters{}, Audit: audit, Tx: fakeTx{}})
	got, err := svc.Confirmed(t.Context(), practitioner, []string{c.DocumentID, unrelated})
	if err != nil || len(got) != 1 || len(got[c.DocumentID]) != 1 || got[c.DocumentID][0] != (condition.FieldCode{Key: c.FieldKey, Code: c.Code}) {
		t.Errorf("Confirmed() = %v, %v; want the document's field", got, err)
	}
	if len(repo.asked) != 1 || repo.asked[0] != practitioner.PractitionerID || len(audit.events) != 0 {
		t.Errorf("asked for %v, audited %v; want the practitioner, nothing", repo.asked, audit.events)
	}
	repo.c.VerificationStatus = condition.VerificationUnconfirmed
	if got, err := svc.Confirmed(t.Context(), practitioner, []string{c.DocumentID}); err != nil || len(got) != 0 {
		t.Errorf("unconfirmed: %v, %v; want none", got, err)
	}
	repo.c.VerificationStatus = condition.VerificationConfirmed
	for _, caller := range []appointment.Caller{thePatient, {AccountID: account, OrganizationID: clinic, Admin: true}, {AccountID: account, OrganizationID: clinic}} {
		if got, err := svc.Confirmed(t.Context(), caller, []string{c.DocumentID}); err != nil || len(got) != 0 {
			t.Errorf("%+v: %v, %v; want none", caller, got, err)
		}
	}
}

// notPractitioners are the callers Recent and OfEncounters give nothing: a patient, the clinic's admin, its
// reception, and an account of a clinic that is no practitioner.
var notPractitioners = []appointment.Caller{
	thePatient, {AccountID: account, OrganizationID: clinic, Admin: true},
	{AccountID: account, OrganizationID: clinic, PractitionerID: unrelated, Reception: true}, {AccountID: account, OrganizationID: clinic},
}

// Recent gives the codes the caller's role recorded at their clinic, read in its scope and unaudited (codes only);
// nothing for anyone but a practitioner of a clinic.
func TestRecent_GivesTheRolesCodes(t *testing.T) {
	t.Parallel()
	c := valid()
	c.VerificationStatus = condition.VerificationProvisional
	repo := &fakeReadRepo{c: c}
	audit := &fakeAudit{}
	svc := condition.NewReads(condition.ReadPorts{Repo: repo, Encounters: fakeEncounters{}, Audit: audit, Tx: fakeTx{}})
	got, err := svc.Recent(t.Context(), practitioner, role, 10)
	if err != nil || !slices.Equal(got, []string{"J06.9"}) || len(audit.events) != 0 {
		t.Errorf("Recent = %v, %v, audited %v; want J06.9 unaudited", got, err, audit.events)
	}
	if got, err := svc.Recent(t.Context(), practitioner, unrelated, 10); err != nil || len(got) != 0 {
		t.Errorf("another role: %v, %v", got, err)
	}
	repo.asked = nil
	for _, caller := range append(notPractitioners, practitioner) {
		limit := 10
		if caller == practitioner {
			limit = 0
		}
		if got, err := svc.Recent(t.Context(), caller, role, limit); err != nil || got == nil || len(got) != 0 {
			t.Errorf("%+v, limit %d: %v, %v; want none", caller, limit, got, err)
		}
	}
	if len(repo.asked) != 0 {
		t.Errorf("the repository was asked for %v", repo.asked)
	}
}

// OfEncounters gives the clinic's Conditions of the encounters, uncoded and provisional ones with their text and
// detail, each audited as the practitioner's read; nothing, and nothing audited, for anyone else or no encounter.
func TestOfEncounters_GivesAndAuditsTheClinicsConditions(t *testing.T) {
	t.Parallel()
	c := valid()
	c.ID, c.Code, c.Text, c.Detail, c.VerificationStatus = condID, "", "Placeholder diagnosis text", "Placeholder detail", condition.VerificationProvisional
	audit := &fakeAudit{}
	svc := condition.NewReads(condition.ReadPorts{Repo: &fakeReadRepo{c: c}, Encounters: fakeEncounters{}, Audit: audit, Tx: fakeTx{}})
	got, err := svc.OfEncounters(t.Context(), practitioner, []string{c.EncounterID})
	if err != nil || len(got) != 1 || got[0] != c {
		t.Fatalf("OfEncounters = %+v, %v; want the Condition", got, err)
	}
	if len(audit.events) != 1 || audit.events[0].EntityReference != "Condition/"+condID || audit.events[0].OrganizationID != clinic ||
		audit.events[0].AgentAccountID != account || audit.events[0].Outcome != auditevent.OutcomeSuccess || audit.events[0].Action != auditevent.ActionRead {
		t.Errorf("audit = %+v, want the read of the Condition", audit.events)
	}
	audit.events = nil
	for _, caller := range notPractitioners {
		if got, err := svc.OfEncounters(t.Context(), caller, []string{c.EncounterID}); err != nil || len(got) != 0 {
			t.Errorf("%+v: %v, %v; want none", caller, got, err)
		}
	}
	if got, err := svc.OfEncounters(t.Context(), practitioner, nil); err != nil || len(got) != 0 || len(audit.events) != 0 {
		t.Errorf("no encounter: %v, %v, audited %v", got, err, audit.events)
	}
}
