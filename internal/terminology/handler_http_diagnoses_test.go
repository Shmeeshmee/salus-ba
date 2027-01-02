package terminology_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/internal/terminology"
)

// stubDiagnoses records its calls and answers with its list, chapters, lists or error.
type stubDiagnoses struct {
	err      error
	called   string
	list     []terminology.MKB10Diagnosis
	chapters []terminology.MKB10Chapter
	my       terminology.MyDiagnoses
	query    terminology.MKB10Query
}

func (s *stubDiagnoses) Search(_ context.Context, _ terminology.Caller, q terminology.MKB10Query) ([]terminology.MKB10Diagnosis, error) {
	s.called, s.query = "search", q
	return s.list, s.err
}

func (s *stubDiagnoses) Browse(_ context.Context, _ terminology.Caller, chapter int16, parent string) ([]terminology.MKB10Chapter, []terminology.MKB10Diagnosis, error) {
	s.called, s.query = "browse "+parent, terminology.MKB10Query{Chapter: chapter}
	return s.chapters, s.list, s.err
}

func (s *stubDiagnoses) Mine(_ context.Context, _ terminology.Caller, patientID string) (terminology.MyDiagnoses, error) {
	s.called = "mine " + patientID
	return s.my, s.err
}

func (s *stubDiagnoses) AddFavourite(_ context.Context, _ terminology.Caller, code string) error {
	s.called = "add " + code
	return s.err
}

func (s *stubDiagnoses) RemoveFavourite(_ context.Context, _ terminology.Caller, code string) error {
	s.called = "remove " + code
	return s.err
}

// serveDiagnoses sends method target to the diagnosis routes on svc for the doctor, and returns the response and
// everything logged.
func serveDiagnoses(t *testing.T, svc terminology.DiagnosisService, caller func(context.Context) (terminology.Caller, bool, error), method, target string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	mux := http.NewServeMux()
	terminology.NewDiagnosisHandler(svc, caller, slog.New(slog.NewJSONHandler(&logs, nil))).PendingRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))
	return rec, logs.String()
}

var l720 = terminology.MKB10Diagnosis{
	Code: "L72.0", ParentCode: "L72", Source: "Placeholder source", Level: 4, Similarity: 0.75,
	Chapter: terminology.MKB10Chapter{Number: 12, Name: "Bolesti kože i bolesti potkožnog tkiva"},
	Labels: []terminology.MKB10Label{
		{Language: "la", Label: "Cystis epidermalis", Status: "reviewed", Preferred: true},
		{Language: "bs", Label: "Aterom", Status: "draft"},
	},
}

const l720JSON = `{"code":"L72.0","parentCode":"L72","source":"Placeholder source",` +
	`"chapter":{"name":"Bolesti kože i bolesti potkožnog tkiva","number":12},` +
	`"labels":[{"language":"la","label":"Cystis epidermalis","preferred":true},{"language":"bs","label":"Aterom","preferred":false,"draft":true}],` +
	`"similarity":0.75,"level":4}`

func TestDiagnosisHandler_SearchAnswersTheHitsAndStoresNothing(t *testing.T) {
	t.Parallel()
	svc := &stubDiagnoses{list: []terminology.MKB10Diagnosis{l720}}
	rec, _ := serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/terminology/diagnoses?q=cistis&limit=5&chapter=12")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"diagnoses":[`+l720JSON+`]}` {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if want := (terminology.MKB10Query{Q: "cistis", Limit: 5, Chapter: 12}); svc.query != want {
		t.Errorf("query = %+v; want %+v", svc.query, want)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q; want no-store", rec.Header().Get("Cache-Control"))
	}
	serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/terminology/diagnoses?q=x")
	if svc.query.Limit != 20 || svc.query.Chapter != 0 {
		t.Errorf("defaults = %+v; want limit 20, no chapter", svc.query)
	}
}

func TestDiagnosisHandler_MapsTheErrorsWithoutTheSearchText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		err    error
		target string
		body   string
		status int
	}{
		{nil, "/terminology/diagnoses", "invalid_request", 400},
		{nil, "/terminology/diagnoses?q=a&limit=x", "invalid_request", 400},
		{nil, "/terminology/diagnoses?q=a&chapter=0", "invalid_request", 400},
		{nil, "/terminology/diagnoses/browse?chapter=x", "invalid_request", 400},
		{nil, "/terminology/diagnoses/browse?parent=", "invalid_request", 400},
		{nil, "/me/diagnoses?patient=not-an-id", "invalid_request", 400},
		{terminology.ErrInvalidSearch, "/terminology/diagnoses?q=a", "invalid_request", 400},
		{terminology.ErrForbidden, "/terminology/diagnoses?q=" + strings.ReplaceAll(secret, " ", "+"), "forbidden", 403},
		{terminology.ErrPatientNotFound, "/me/diagnoses?patient=4b1d0a52-6f7e-4f54-9d7b-0c2b7a6f1e11", "not_found", 404},
		{errors.New("boom " + secret), "/terminology/diagnoses?q=a", "", 500},
	} {
		rec, logs := serveDiagnoses(t, &stubDiagnoses{err: tc.err}, signedIn(doctor), http.MethodGet, tc.target)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("%s: got %d %s; want %d %s", tc.target, rec.Code, rec.Body, tc.status, tc.body)
		}
		if tc.status == 403 && strings.Contains(logs+rec.Body.String(), "Marko") {
			t.Errorf("%s: the search text reached the log or the body", tc.target)
		}
	}
	rec, _ := serveDiagnoses(t, &stubDiagnoses{}, func(context.Context) (terminology.Caller, bool, error) { return terminology.Caller{}, false, nil },
		http.MethodGet, "/me/diagnoses")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("nobody signed in: %d; want 401", rec.Code)
	}
	rec, _ = serveDiagnoses(t, &stubDiagnoses{}, func(context.Context) (terminology.Caller, bool, error) {
		return terminology.Caller{}, false, errors.New("session store down")
	}, http.MethodGet, "/terminology/diagnoses/browse")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("a caller error: %d; want 500", rec.Code)
	}
}

func TestDiagnosisHandler_BrowseAnswersChaptersOrCodes(t *testing.T) {
	t.Parallel()
	svc := &stubDiagnoses{chapters: []terminology.MKB10Chapter{{Number: 1, Name: "Zarazne i parazitarne bolesti"}}}
	rec, _ := serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/terminology/diagnoses/browse")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"chapters":[{"name":"Zarazne i parazitarne bolesti","number":1}]}` {
		t.Fatalf("chapters: %d %s", rec.Code, rec.Body)
	}
	svc = &stubDiagnoses{list: []terminology.MKB10Diagnosis{}}
	rec, _ = serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/terminology/diagnoses/browse?parent=L72")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"diagnoses":[]}` || svc.called != "browse L72" {
		t.Fatalf("a parent's codes: %d %s (%s)", rec.Code, rec.Body, svc.called)
	}
	serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/terminology/diagnoses/browse?chapter=12")
	if svc.query.Chapter != 12 {
		t.Fatalf("chapter = %d; want 12", svc.query.Chapter)
	}
}

func TestDiagnosisHandler_MineAnswersTheThreeLists(t *testing.T) {
	t.Parallel()
	d := l720
	d.Similarity = 0
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	svc := &stubDiagnoses{my: terminology.MyDiagnoses{
		Favourites: []terminology.MKB10Diagnosis{d}, Recent: []terminology.MKB10Diagnosis{},
		Patient: []terminology.EarlierDiagnosis{{RecordedAt: at, Code: "L72.0", Diagnosis: &d}, {RecordedAt: at, Text: "Placeholder", Provisional: true}},
	}}
	rec, _ := serveDiagnoses(t, svc, signedIn(doctor), http.MethodGet, "/me/diagnoses?patient=4b1d0a52-6f7e-4f54-9d7b-0c2b7a6f1e11")
	entry := strings.Replace(l720JSON, `"similarity":0.75,`, "", 1)
	want := `{"favourites":[` + entry + `],"recent":[],"patient":[` +
		`{"recordedAt":"2026-12-01T10:00:00Z","diagnosis":` + entry + `,"code":"L72.0","provisional":false},` +
		`{"recordedAt":"2026-12-01T10:00:00Z","text":"Placeholder","provisional":true}]}`
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("got %d %s\nwant %s", rec.Code, rec.Body, want)
	}
	if svc.called != "mine 4b1d0a52-6f7e-4f54-9d7b-0c2b7a6f1e11" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("called %q, Cache-Control %q", svc.called, rec.Header().Get("Cache-Control"))
	}
}

func TestDiagnosisHandler_FavouritesAnswerNoContent(t *testing.T) {
	t.Parallel()
	for method, want := range map[string]string{http.MethodPut: "add L72.0", http.MethodDelete: "remove L72.0"} {
		svc := &stubDiagnoses{}
		rec, _ := serveDiagnoses(t, svc, signedIn(doctor), method, "/me/diagnoses/favourites/L72.0")
		if rec.Code != http.StatusNoContent || svc.called != want {
			t.Errorf("%s: %d, called %q; want 204, %q", method, rec.Code, svc.called, want)
		}
	}
	rec, _ := serveDiagnoses(t, &stubDiagnoses{err: terminology.ErrMKB10CodeNotFound}, signedIn(doctor), http.MethodPut, "/me/diagnoses/favourites/X99.9")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("an unknown code: %d; want 404", rec.Code)
	}
}
