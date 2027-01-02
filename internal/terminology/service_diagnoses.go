package terminology

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Shmeeshmee/salus/pkg/clock"
)

// The bounds of the MKB-10 search, browse and lists (plan visit-record, INTERFACES.md §4).
const (
	maxDiagnosisLimit = 50
	maxChapter        = 22
	// recentCodes is how many of a practitioner's recent codes their list shows.
	recentCodes = 10
	// indexTTL is how long a search index is used before the list is read again: an import by salusctl reaches
	// the search within it.
	indexTTL = 10 * time.Minute
)

// DiagnosisPorts are what Diagnoses is built on. The practitioner's own work (role, recent codes, a patient's
// earlier diagnoses) is read outside the terminology, which the clinical domains depend on: internal/api gives it
// over practitionerrole, condition and history.
type DiagnosisPorts struct {
	Repo  DiagnosisRepository
	Tx    Transactor
	Clock clock.Clock
	// Role is the practitioner role the practitioner caller acts in at their clinic (practitionerrole.Service
	// OfPractitioner), or ErrForbidden when they have none there.
	Role func(ctx context.Context, c Caller) (string, error)
	// Recent is the codes the role recorded at the caller's clinic, most recently used first, at most limit
	// (condition.Reads.Recent).
	Recent func(ctx context.Context, c Caller, role string, limit int) ([]string, error)
	// Earlier is the patient's earlier diagnoses at the caller's clinic, newest first, without their Diagnosis,
	// audited (history.Service.EarlierDiagnoses); ErrPatientNotFound when the caller may not see the patient.
	Earlier func(ctx context.Context, c Caller, patientID string) ([]EarlierDiagnosis, error)
}

// Diagnoses is the MKB-10 list as the diagnosis picker uses it (plan visit-record): the search, the browse by
// chapter and code, and a practitioner's favourites and recent codes. The list is reference data: searching and
// browsing read no patient data and are not audited; the search text is never logged, stored or put into an error.
// The search runs on an index of the whole list in memory (the spelling fold of §5 has no index in Postgres),
// measured in the package's report of plan visit-record 1.8.
type Diagnoses struct {
	ix *mkb10Index
	p  DiagnosisPorts
	mu sync.Mutex
}

// NewDiagnoses returns Diagnoses on p.
func NewDiagnoses(p DiagnosisPorts) *Diagnoses {
	return &Diagnoses{p: p}
}

// Search returns at most q.Limit codes matching q.Q, best first (plan visit-record §5): the code itself, with or
// without its dot, then codes that start with it, then a label that is the whole text, then labels by score, the
// shorter label first on a tie; scores under 0.45 are left out, and a parent code stands before its children. Only in
// chapter q.Chapter unless it is 0. For staff: ErrForbidden for anyone else. ErrInvalidSearch for a text that is blank
// or longer than 100 characters, a limit outside 1 to 50 or a chapter outside 1 to 22.
func (s *Diagnoses) Search(ctx context.Context, c Caller, q MKB10Query) ([]MKB10Diagnosis, error) {
	if !c.Staff {
		return nil, ErrForbidden
	}
	q.Q = strings.TrimSpace(q.Q)
	n := utf8.RuneCountInString(q.Q)
	if n == 0 || n > maxText || !utf8.ValidString(q.Q) || strings.ContainsRune(q.Q, 0) ||
		q.Limit < 1 || q.Limit > maxDiagnosisLimit || q.Chapter < 0 || q.Chapter > maxChapter {
		return nil, ErrInvalidSearch
	}
	ix, err := s.index(ctx)
	if err != nil {
		return nil, err
	}
	folded, err := s.p.Repo.FoldText(ctx, q.Q)
	if err != nil {
		return nil, fmt.Errorf("terminology: diagnoses: fold: %w", err)
	}
	return ix.search(q.Q, folded, q.Chapter, q.Limit), nil
}

// Browse returns, in the source's order, the chapters when chapter is 0 and parent empty, a chapter's three-place
// codes, or a three-place code's four-place ones. For staff: ErrForbidden for anyone else. ErrInvalidSearch for both
// a chapter and a parent, a chapter outside 1 to 22, or a parent that is no three-place code of the list.
func (s *Diagnoses) Browse(ctx context.Context, c Caller, chapter int16, parent string) ([]MKB10Chapter, []MKB10Diagnosis, error) {
	if !c.Staff {
		return nil, nil, ErrForbidden
	}
	if (chapter != 0 && parent != "") || chapter < 0 || chapter > maxChapter {
		return nil, nil, ErrInvalidSearch
	}
	ix, err := s.index(ctx)
	if err != nil {
		return nil, nil, err
	}
	if chapter == 0 && parent == "" {
		return ix.chapters, nil, nil
	}
	if i, ok := ix.byCode[parent]; parent != "" && (!ok || ix.entries[i].Diagnosis.Level != MKB10Level3) {
		return nil, nil, ErrInvalidSearch
	}
	out := []MKB10Diagnosis{}
	for _, e := range ix.entries {
		d := e.Diagnosis
		if (parent != "" && d.ParentCode == parent) || (chapter != 0 && d.Chapter.Number == chapter && d.Level == MKB10Level3) {
			out = append(out, d)
		}
	}
	return nil, out, nil
}

// Mine returns what a practitioner's picker shows before anything is typed: their favourites (the newest first),
// the codes they recently used, and, when patientID is given, that patient's earlier diagnoses at the clinic, each
// coded one with its entry of the list (the read is authorized and audited by Earlier). A code the list no longer has
// is left out of the favourites and the recent codes. ErrForbidden for anyone but a practitioner of a clinic;
// ErrPatientNotFound when they may not see the patient.
func (s *Diagnoses) Mine(ctx context.Context, c Caller, patientID string) (MyDiagnoses, error) {
	role, err := s.role(ctx, c)
	if err != nil {
		return MyDiagnoses{}, err
	}
	ix, err := s.index(ctx)
	if err != nil {
		return MyDiagnoses{}, err
	}
	var favourites []string
	err = s.p.Tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.p.Repo.SetClinic(ctx, c.OrganizationID); err != nil {
			return err
		}
		favourites, err = s.p.Repo.Favourites(ctx, role)
		return err
	})
	if err != nil {
		return MyDiagnoses{}, fmt.Errorf("terminology: favourites: %w", err)
	}
	recent, err := s.p.Recent(ctx, c, role, recentCodes)
	if err != nil {
		return MyDiagnoses{}, fmt.Errorf("terminology: recent codes: %w", err)
	}
	out := MyDiagnoses{Favourites: ix.diagnoses(favourites), Recent: ix.diagnoses(recent), Patient: []EarlierDiagnosis{}}
	if patientID == "" {
		return out, nil
	}
	earlier, err := s.p.Earlier(ctx, c, patientID)
	if err != nil {
		return MyDiagnoses{}, err
	}
	for _, e := range earlier {
		if i, ok := ix.byCode[e.Code]; ok && e.Code != "" {
			d := ix.entries[i].Diagnosis
			e.Diagnosis = &d
		}
		out.Patient = append(out.Patient, e)
	}
	return out, nil
}

// AddFavourite makes code one of the practitioner caller's favourites; one already there stays as it is.
// ErrForbidden for anyone but a practitioner of a clinic; ErrMKB10CodeNotFound for a code the list does not have.
func (s *Diagnoses) AddFavourite(ctx context.Context, c Caller, code string) error {
	return s.favourite(ctx, c, code, func(ctx context.Context, role string) error {
		return s.p.Repo.AddFavourite(ctx, c.OrganizationID, role, code)
	})
}

// RemoveFavourite takes code out of the practitioner caller's favourites; one not there changes nothing.
// ErrForbidden for anyone but a practitioner of a clinic.
func (s *Diagnoses) RemoveFavourite(ctx context.Context, c Caller, code string) error {
	return s.favourite(ctx, c, code, func(ctx context.Context, role string) error {
		return s.p.Repo.RemoveFavourite(ctx, role, code)
	})
}

// favourite runs write on the caller's role in a transaction scoped to their clinic.
func (s *Diagnoses) favourite(ctx context.Context, c Caller, code string, write func(ctx context.Context, role string) error) error {
	role, err := s.role(ctx, c)
	if err != nil {
		return err
	}
	if !mkb10Code.MatchString(code) {
		return ErrMKB10CodeNotFound
	}
	return s.p.Tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.p.Repo.SetClinic(ctx, c.OrganizationID); err != nil {
			return fmt.Errorf("terminology: favourite: %w", err)
		}
		return write(ctx, role)
	})
}

// role is the practitioner role of a practitioner of a clinic, or ErrForbidden for anyone else (the admin, a
// patient, a receptionist).
func (s *Diagnoses) role(ctx context.Context, c Caller) (string, error) {
	if !c.Staff || c.OrganizationID == "" || c.PractitionerID == "" {
		return "", ErrForbidden
	}
	return s.p.Role(ctx, c)
}

// index returns the search index, reading the list again when there is none or it is older than indexTTL.
func (s *Diagnoses) index(ctx context.Context) (*mkb10Index, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.p.Clock.Now()
	if s.ix != nil && now.Sub(s.ix.loadedAt) < indexTTL {
		return s.ix, nil
	}
	chapters, err := s.p.Repo.MKB10Chapters(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminology: mkb10 chapters: %w", err)
	}
	entries, err := s.p.Repo.MKB10Entries(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminology: mkb10 list: %w", err)
	}
	s.ix = newMKB10Index(chapters, entries, now)
	return s.ix, nil
}
