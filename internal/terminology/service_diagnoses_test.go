package terminology_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/internal/terminology"
)

// fakeDiagnosisRepo holds a small MKB-10 list and a role's favourites, and records the calls.
type fakeDiagnosisRepo struct {
	err        error
	favourites map[string][]string // by role
	calls      []string            // SetClinic, AddFavourite and RemoveFavourite with their arguments
	entries    []terminology.MKB10Entry
	chapters   []terminology.MKB10Chapter
	loads      int // how often the list was read
}

// fold is the fake's term_fold: lower case, the South Slavic letters without their accents.
var fold = strings.NewReplacer("č", "c", "ć", "c", "š", "s", "ž", "z", "đ", "d")

func (f *fakeDiagnosisRepo) FoldText(_ context.Context, text string) (string, error) {
	return fold.Replace(strings.ToLower(text)), f.err
}

func (f *fakeDiagnosisRepo) MKB10Chapters(context.Context) ([]terminology.MKB10Chapter, error) {
	return f.chapters, f.err
}

func (f *fakeDiagnosisRepo) MKB10Entries(context.Context) ([]terminology.MKB10Entry, error) {
	f.loads++
	return f.entries, f.err
}

func (f *fakeDiagnosisRepo) SetClinic(_ context.Context, org string) error {
	f.calls = append(f.calls, "clinic "+org)
	return nil
}

func (f *fakeDiagnosisRepo) Favourites(_ context.Context, role string) ([]string, error) {
	return f.favourites[role], f.err
}

func (f *fakeDiagnosisRepo) AddFavourite(_ context.Context, org, role, code string) error {
	f.calls = append(f.calls, "add "+org+" "+role+" "+code)
	return f.err
}

func (f *fakeDiagnosisRepo) RemoveFavourite(_ context.Context, role, code string) error {
	f.calls = append(f.calls, "remove "+role+" "+code)
	return f.err
}

// movingClock is a clock a test moves on.
type movingClock struct{ t time.Time }

func (c *movingClock) Now() time.Time { return c.t }

var (
	lungs     = terminology.MKB10Chapter{Number: 10, Name: "Bolesti sistema za disanje"}
	digestion = terminology.MKB10Chapter{Number: 11, Name: "Bolesti sistema za varenje"}
	skin      = terminology.MKB10Chapter{Number: 12, Name: "Bolesti kože i bolesti potkožnog tkiva"}
	heart     = terminology.MKB10Chapter{Number: 9, Name: "Bolesti sistema krvotoka"}
)

// entry is a code of the fake list with its labels: "la:…", "sr-Latn:…" are the source's names, "bs~…" a draft
// synonym.
func entry(code string, ch terminology.MKB10Chapter, labels ...string) terminology.MKB10Entry {
	e := terminology.MKB10Entry{Diagnosis: terminology.MKB10Diagnosis{
		Code: code, Chapter: ch, Source: "Placeholder source", Level: terminology.MKB10Level3,
	}}
	if len(code) > 3 {
		e.Diagnosis.Level, e.Diagnosis.ParentCode = terminology.MKB10Level4, code[:3]
	}
	for _, l := range labels {
		lang, text, preferred := l, "", true
		if i := strings.IndexAny(l, ":~"); i > 0 {
			lang, text, preferred = l[:i], l[i+1:], l[i] == ':'
		}
		status := terminology.MKB10LabelReviewed
		if !preferred {
			status = terminology.MKB10LabelDraft
		}
		e.Diagnosis.Labels = append(e.Diagnosis.Labels, terminology.MKB10Label{Language: lang, Label: text, Status: status, Preferred: preferred})
		e.Folded = append(e.Folded, fold.Replace(strings.ToLower(text)))
	}
	return e
}

// diagnosisList is a few codes of the list, in the source's order (synthetic: names as the source has them).
func diagnosisList() *fakeDiagnosisRepo {
	return &fakeDiagnosisRepo{
		chapters:   []terminology.MKB10Chapter{heart, lungs, digestion, skin},
		favourites: map[string][]string{"role-1": {"L72.0", "X99", "K35"}},
		entries: []terminology.MKB10Entry{
			entry("I10", heart, "la:Hypertensio arterialis essentialis (primaria)", "sr-Latn:Povišen krvni pritisak, nepoznatog porekla"),
			entry("I15", heart, "la:Hypertensio secundaria", "sr-Latn:Sekundarni povišen krvni pritisak"),
			entry("J18", lungs, "la:Pneumonia per microorganismum non specificatum",
				"sr-Latn:Zapaljenje pluća uzrokovano neoznačenim mikroorganizom", "bs~Upala pluća"),
			entry("J18.9", lungs, "la:Pneumonia, non specificata", "sr-Latn:Zapaljenje pluća, neoznačeno"),
			entry("K29", digestion, "la:Gastritis et duedenitis", "sr-Latn:Zapaljenje želuca i dvanaestopalačnog creva"),
			entry("K29.5", digestion, "la:Gastritis chronica, non specificata", "sr-Latn:Hronično zapaljenje želuca, neoznačeno"),
			entry("K35", digestion, "la:Appendicitis acuta", "sr-Latn:Akutno zapaljenje slepog creva"),
			entry("L72", skin, "la:Cystes folliculares cutis et subcutis", "sr-Latn:Ciste korena dlake kože i potkožnog tkiva", "bs~Aterom"),
			entry("L72.0", skin, "la:Cystis epidermalis", "sr-Latn:Potkožna cista"),
		},
	}
}

var (
	doctor = terminology.Caller{AccountID: "acc-1", OrganizationID: "org-1", PractitionerID: "prac-1", Staff: true}
	admin  = terminology.Caller{AccountID: "acc-2", OrganizationID: "org-1", Staff: true}
)

// practice is the ports outside the terminology: the doctor's role is role-1, their recent codes and the
// patient's earlier diagnoses are given.
type practice struct {
	earlierErr error
	asked      string // the patient Earlier was asked for
	recent     []string
	earlier    []terminology.EarlierDiagnosis
}

func newDiagnoses(repo *fakeDiagnosisRepo, clk *movingClock, p *practice) *terminology.Diagnoses {
	return terminology.NewDiagnoses(terminology.DiagnosisPorts{
		Repo: repo, Tx: &fakeReviewTx{}, Clock: clk,
		Role: func(_ context.Context, c terminology.Caller) (string, error) {
			if c.PractitionerID != "prac-1" {
				return "", terminology.ErrForbidden
			}
			return "role-1", nil
		},
		Recent: func(_ context.Context, _ terminology.Caller, role string, limit int) ([]string, error) {
			if role != "role-1" || limit != 10 {
				return nil, errors.New("unexpected recent call")
			}
			return p.recent, nil
		},
		Earlier: func(_ context.Context, _ terminology.Caller, patientID string) ([]terminology.EarlierDiagnosis, error) {
			p.asked = patientID
			return p.earlier, p.earlierErr
		},
	})
}

func codes(list []terminology.MKB10Diagnosis) []string {
	out := make([]string, len(list))
	for i, d := range list {
		out[i] = d.Code
	}
	return out
}

func TestDiagnosesSearch_OrdersByCodeThenWholeLabelThenScore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, q string
		want    []string
	}{
		{"the code", "K35", []string{"K35"}},
		{"the code in lower case and without its dot", "l720", []string{"L72.0"}},
		{"a code with its children, the parent first", "k29", []string{"K29", "K29.5"}},
		{"a code prefix in the source's order", "L7", []string{"L72", "L72.0"}},
		{"a synonym as the whole label before a score", "aterom", []string{"L72"}},
		{"misspelled Latin: y as i", "cistis epidermalis", []string{"L72.0"}},
		{"misspelled Latin: ch as h; the parent, at half the score, before", "gastritis hronica", []string{"K29", "K29.5"}},
		{"misspelled Latin: double letters and c as k", "apendicitis akuta", []string{"K35"}},
		{"a local name, accents aside, then half a match", "upala pluca", []string{"J18", "J18.9"}},
		{"on a tie the shorter label first", "hypertensio", []string{"I15", "I10"}},
		{"a parent before its child that scores better", "pneumonia", []string{"J18", "J18.9"}},
		{"nothing under the threshold", "xyzzy", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
			got, err := svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: tc.q, Limit: 10})
			if err != nil || !reflect.DeepEqual(codes(got), tc.want) {
				t.Fatalf("Search(%q) = %v, %v; want %v", tc.q, codes(got), err, tc.want)
			}
		})
	}
}

func TestDiagnosesSearch_GivesTheEntryWithItsSimilarityAndLimit(t *testing.T) {
	t.Parallel()
	svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
	got, err := svc.Search(t.Context(), admin, terminology.MKB10Query{Q: "Cystis epidermalis", Limit: 1})
	want := diagnosisList().entries[8].Diagnosis
	want.Similarity = 1
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("Search = %+v, %v; want [%+v]", got, err, want)
	}
	got, _ = svc.Search(t.Context(), admin, terminology.MKB10Query{Q: "pnemonia", Limit: 10})
	if len(got) == 0 || got[0].Similarity < 0.45 || got[0].Similarity >= 1 {
		t.Fatalf("a misspelled word's similarity = %+v; want between 0.45 and 1", got)
	}
}

func TestDiagnosesSearch_NarrowsToTheChapter(t *testing.T) {
	t.Parallel()
	svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
	got, err := svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: "zapaljenje", Limit: 10, Chapter: 10})
	if want := []string{"J18", "J18.9"}; err != nil || !reflect.DeepEqual(codes(got), want) {
		t.Fatalf("Search in chapter 10 = %v, %v; want %v", codes(got), err, want)
	}
	got, _ = svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: "K35", Limit: 10, Chapter: 10})
	if len(got) != 0 {
		t.Fatalf("a code of another chapter = %v; want none", codes(got))
	}
}

func TestDiagnosesSearch_RefusesAPatientAndInvalidSearches(t *testing.T) {
	t.Parallel()
	svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
	if _, err := svc.Search(t.Context(), terminology.Caller{AccountID: "p"}, terminology.MKB10Query{Q: "K35", Limit: 5}); !errors.Is(err, terminology.ErrForbidden) {
		t.Fatalf("a patient's search = %v; want ErrForbidden", err)
	}
	for name, q := range map[string]terminology.MKB10Query{
		"blank":        {Q: "  ", Limit: 5},
		"too long":     {Q: strings.Repeat("a", 101), Limit: 5},
		"limit 0":      {Q: "a", Limit: 0},
		"limit 51":     {Q: "a", Limit: 51},
		"chapter 23":   {Q: "a", Limit: 5, Chapter: 23},
		"chapter -1":   {Q: "a", Limit: 5, Chapter: -1},
		"invalid utf8": {Q: "\xff", Limit: 5},
	} {
		if _, err := svc.Search(t.Context(), doctor, q); !errors.Is(err, terminology.ErrInvalidSearch) {
			t.Errorf("%s: Search = %v; want ErrInvalidSearch", name, err)
		}
	}
	if _, err := svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: strings.Repeat("ž", 100), Limit: 50, Chapter: 22}); err != nil {
		t.Fatalf("100 characters, limit 50, chapter 22: %v", err)
	}
}

func TestDiagnosesSearch_ReadsTheListAgainAfterTenMinutes(t *testing.T) {
	t.Parallel()
	repo := diagnosisList()
	clk := &movingClock{t: time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)}
	svc := newDiagnoses(repo, clk, &practice{})
	search := func() {
		if _, err := svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: "K35", Limit: 5}); err != nil {
			t.Fatal(err)
		}
	}
	search()
	clk.t = clk.t.Add(10*time.Minute - time.Second)
	search()
	if repo.loads != 1 {
		t.Fatalf("within ten minutes the list was read %d times; want 1", repo.loads)
	}
	clk.t = clk.t.Add(time.Second)
	search()
	if repo.loads != 2 {
		t.Fatalf("after ten minutes the list was read %d times; want 2", repo.loads)
	}
}

func TestDiagnosesSearch_ReturnsTheRepositoryError(t *testing.T) {
	t.Parallel()
	repo := diagnosisList()
	repo.err = errors.New("down")
	if _, err := newDiagnoses(repo, &movingClock{}, &practice{}).Search(t.Context(), doctor, terminology.MKB10Query{Q: "a", Limit: 5}); !errors.Is(err, repo.err) {
		t.Fatalf("Search = %v; want the repository's error", err)
	}
}

func TestDiagnosesBrowse_GivesChaptersTheirCodesAndAParentsChildren(t *testing.T) {
	t.Parallel()
	svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
	chapters, list, err := svc.Browse(t.Context(), doctor, 0, "")
	if err != nil || list != nil || !reflect.DeepEqual(chapters, diagnosisList().chapters) {
		t.Fatalf("Browse() = %v, %v, %v; want the chapters", chapters, list, err)
	}
	_, list, err = svc.Browse(t.Context(), admin, 11, "")
	if want := []string{"K29", "K35"}; err != nil || !reflect.DeepEqual(codes(list), want) {
		t.Fatalf("Browse(11) = %v, %v; want %v", codes(list), err, want)
	}
	_, list, err = svc.Browse(t.Context(), doctor, 0, "L72")
	if want := []string{"L72.0"}; err != nil || !reflect.DeepEqual(codes(list), want) {
		t.Fatalf("Browse(L72) = %v, %v; want %v", codes(list), err, want)
	}
	_, list, err = svc.Browse(t.Context(), doctor, 0, "I10")
	if err != nil || list == nil || len(list) != 0 {
		t.Fatalf("Browse(I10) = %v, %v; want an empty list", list, err)
	}
}

func TestDiagnosesBrowse_RefusesAPatientAndInvalidRequests(t *testing.T) {
	t.Parallel()
	svc := newDiagnoses(diagnosisList(), &movingClock{}, &practice{})
	if _, _, err := svc.Browse(t.Context(), terminology.Caller{AccountID: "p"}, 0, ""); !errors.Is(err, terminology.ErrForbidden) {
		t.Fatalf("a patient's browse = %v; want ErrForbidden", err)
	}
	for _, tc := range []struct {
		parent  string
		chapter int16
	}{{"L72", 12}, {"", 23}, {"", -1}, {"X99", 0}, {"L72.0", 0}} {
		if _, _, err := svc.Browse(t.Context(), doctor, tc.chapter, tc.parent); !errors.Is(err, terminology.ErrInvalidSearch) {
			t.Errorf("Browse(%d, %q) = %v; want ErrInvalidSearch", tc.chapter, tc.parent, err)
		}
	}
}

func TestDiagnosesMine_GivesFavouritesRecentAndThePatientsEarlierDiagnoses(t *testing.T) {
	t.Parallel()
	repo := diagnosisList()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	p := &practice{recent: []string{"J18.9", "I10"}, earlier: []terminology.EarlierDiagnosis{
		{RecordedAt: at, Code: "K35"},
		{RecordedAt: at, Text: "Placeholder diagnosis text", Provisional: true},
		{RecordedAt: at, Code: "X99"},
	}}
	svc := newDiagnoses(repo, &movingClock{}, p)

	got, err := svc.Mine(t.Context(), doctor, "patient-1")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"L72.0", "K35"}; !reflect.DeepEqual(codes(got.Favourites), want) {
		t.Errorf("favourites = %v; want %v (a code the list lacks left out)", codes(got.Favourites), want)
	}
	if want := []string{"J18.9", "I10"}; !reflect.DeepEqual(codes(got.Recent), want) {
		t.Errorf("recent = %v; want %v", codes(got.Recent), want)
	}
	k35 := repo.entries[6].Diagnosis
	want := []terminology.EarlierDiagnosis{
		{RecordedAt: at, Code: "K35", Diagnosis: &k35},
		{RecordedAt: at, Text: "Placeholder diagnosis text", Provisional: true},
		{RecordedAt: at, Code: "X99"},
	}
	if p.asked != "patient-1" || !reflect.DeepEqual(got.Patient, want) {
		t.Errorf("patient = %+v (asked %q); want %+v", got.Patient, p.asked, want)
	}
	if want := []string{"clinic org-1"}; !reflect.DeepEqual(repo.calls, want) {
		t.Errorf("calls = %v; want %v", repo.calls, want)
	}

	got, err = svc.Mine(t.Context(), doctor, "")
	if err != nil || got.Patient == nil || len(got.Patient) != 0 {
		t.Fatalf("without a patient = %+v, %v; want an empty patient list", got.Patient, err)
	}
}

func TestDiagnosesMine_RefusesAnyoneButAPractitionerAndAnUnseenPatient(t *testing.T) {
	t.Parallel()
	p := &practice{earlierErr: terminology.ErrPatientNotFound}
	svc := newDiagnoses(diagnosisList(), &movingClock{}, p)
	for name, c := range map[string]terminology.Caller{
		"the admin": admin, "a patient": {AccountID: "p"},
		"a practitioner without a role here": {AccountID: "a", OrganizationID: "org-1", PractitionerID: "prac-2", Staff: true},
	} {
		if _, err := svc.Mine(t.Context(), c, ""); !errors.Is(err, terminology.ErrForbidden) {
			t.Errorf("%s: Mine = %v; want ErrForbidden", name, err)
		}
	}
	if _, err := svc.Mine(t.Context(), doctor, "patient-2"); !errors.Is(err, terminology.ErrPatientNotFound) {
		t.Fatalf("an unseen patient: Mine = %v; want ErrPatientNotFound", err)
	}
}

func TestDiagnosesFavourites_AddAndRemoveInTheClinicsScope(t *testing.T) {
	t.Parallel()
	repo := diagnosisList()
	svc := newDiagnoses(repo, &movingClock{}, &practice{})
	if err := svc.AddFavourite(t.Context(), doctor, "J18.9"); err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveFavourite(t.Context(), doctor, "K35"); err != nil {
		t.Fatal(err)
	}
	want := []string{"clinic org-1", "add org-1 role-1 J18.9", "clinic org-1", "remove role-1 K35"}
	if !reflect.DeepEqual(repo.calls, want) {
		t.Fatalf("calls = %v; want %v", repo.calls, want)
	}
}

func TestDiagnosesFavourites_RefuseAnyoneButAPractitionerAndAMalformedCode(t *testing.T) {
	t.Parallel()
	repo := diagnosisList()
	svc := newDiagnoses(repo, &movingClock{}, &practice{})
	if err := svc.AddFavourite(t.Context(), admin, "K35"); !errors.Is(err, terminology.ErrForbidden) {
		t.Errorf("the admin's AddFavourite = %v; want ErrForbidden", err)
	}
	if err := svc.RemoveFavourite(t.Context(), terminology.Caller{AccountID: "p"}, "K35"); !errors.Is(err, terminology.ErrForbidden) {
		t.Errorf("a patient's RemoveFavourite = %v; want ErrForbidden", err)
	}
	if err := svc.AddFavourite(t.Context(), doctor, "k35"); !errors.Is(err, terminology.ErrMKB10CodeNotFound) {
		t.Errorf("AddFavourite(k35) = %v; want ErrMKB10CodeNotFound", err)
	}
	if len(repo.calls) != 0 {
		t.Fatalf("calls = %v; want none", repo.calls)
	}
}
