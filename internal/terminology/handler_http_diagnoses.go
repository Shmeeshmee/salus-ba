package terminology

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/Shmeeshmee/salus/pkg/httpx"
)

// defaultDiagnosisLimit is the number of codes a search without limit returns.
const defaultDiagnosisLimit = 20

// uuidForm is the form of a patient id in a query.
var uuidForm = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// DiagnosisService is what the diagnosis routes call (Diagnoses).
type DiagnosisService interface {
	Search(ctx context.Context, c Caller, q MKB10Query) ([]MKB10Diagnosis, error)
	Browse(ctx context.Context, c Caller, chapter int16, parent string) ([]MKB10Chapter, []MKB10Diagnosis, error)
	Mine(ctx context.Context, c Caller, patientID string) (MyDiagnoses, error)
	AddFavourite(ctx context.Context, c Caller, code string) error
	RemoveFavourite(ctx context.Context, c Caller, code string) error
}

// DiagnosisHandler serves the MKB-10 search, browse and a practitioner's lists of the JSON API (plan visit-record,
// docs/visit-record/pending-paths.yaml). Errors are {"error": "<code>"}. The search text is in no log line and no
// error.
type DiagnosisHandler struct {
	svc DiagnosisService
	// caller is who is signed in, with their clinic and the practitioner they are, and false for nobody (internal/api).
	caller func(ctx context.Context) (Caller, bool, error)
	log    *slog.Logger
}

// NewDiagnosisHandler returns the handler on svc.
func NewDiagnosisHandler(svc DiagnosisService, caller func(ctx context.Context) (Caller, bool, error), log *slog.Logger) *DiagnosisHandler {
	return &DiagnosisHandler{svc: svc, caller: caller, log: log}
}

// PendingRoutes declares the diagnosis routes on mux (plan visit-record, package 1.8). They are not mounted until
// package 2.1 adds them to api/openapi.yaml and the role matrix.
func (h *DiagnosisHandler) PendingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /terminology/diagnoses", h.search)
	mux.HandleFunc("GET /terminology/diagnoses/browse", h.browse)
	mux.HandleFunc("GET /me/diagnoses", h.mine)
	mux.HandleFunc("PUT /me/diagnoses/favourites/{code}", h.addFavourite)
	mux.HandleFunc("DELETE /me/diagnoses/favourites/{code}", h.removeFavourite)
}

type mkb10ChapterJSON struct {
	Name   string `json:"name"`
	Number int16  `json:"number"`
}

type mkb10LabelJSON struct {
	Language  string `json:"language"`
	Label     string `json:"label"`
	Preferred bool   `json:"preferred"`
	Draft     bool   `json:"draft,omitempty"`
}

// mkb10DiagnosisJSON is the MKB10Diagnosis schema; similarity only for a search hit.
type mkb10DiagnosisJSON struct {
	Code       string           `json:"code"`
	ParentCode string           `json:"parentCode,omitempty"`
	Source     string           `json:"source"`
	Chapter    mkb10ChapterJSON `json:"chapter"`
	Labels     []mkb10LabelJSON `json:"labels"`
	Similarity float32          `json:"similarity,omitempty"`
	Level      int16            `json:"level"`
}

type earlierDiagnosisJSON struct {
	RecordedAt  time.Time           `json:"recordedAt"`
	Diagnosis   *mkb10DiagnosisJSON `json:"diagnosis,omitempty"`
	Code        string              `json:"code,omitempty"`
	Text        string              `json:"text,omitempty"`
	Provisional bool                `json:"provisional"`
}

func (h *DiagnosisHandler) search(w http.ResponseWriter, r *http.Request) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	v := r.URL.Query()
	q := MKB10Query{Q: v.Get("q"), Limit: defaultDiagnosisLimit}
	limit, okLimit := intParam(v.Get("limit"), v.Has("limit"))
	chapter, okChapter := intParam(v.Get("chapter"), v.Has("chapter"))
	if !v.Has("q") || !okLimit || !okChapter || (v.Has("chapter") && chapter == 0) {
		writeCode(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if v.Has("limit") {
		q.Limit = int(limit)
	}
	q.Chapter = chapter
	list, err := h.svc.Search(r.Context(), c, q)
	if h.failed(w, r, err) {
		return
	}
	w.Header().Set("Cache-Control", "no-store") // the URL holds the search text
	httpx.JSON(w, http.StatusOK, map[string][]mkb10DiagnosisJSON{"diagnoses": diagnosesOut(list)})
}

func (h *DiagnosisHandler) browse(w http.ResponseWriter, r *http.Request) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	v := r.URL.Query()
	chapter, okChapter := intParam(v.Get("chapter"), v.Has("chapter"))
	if !okChapter || (v.Has("chapter") && chapter == 0) || (v.Has("parent") && v.Get("parent") == "") {
		writeCode(w, http.StatusBadRequest, "invalid_request")
		return
	}
	chapters, list, err := h.svc.Browse(r.Context(), c, chapter, v.Get("parent"))
	if h.failed(w, r, err) {
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=300") // reference data
	if list == nil {
		out := make([]mkb10ChapterJSON, len(chapters))
		for i, ch := range chapters {
			out[i] = mkb10ChapterJSON(ch)
		}
		httpx.JSON(w, http.StatusOK, map[string][]mkb10ChapterJSON{"chapters": out})
		return
	}
	httpx.JSON(w, http.StatusOK, map[string][]mkb10DiagnosisJSON{"diagnoses": diagnosesOut(list)})
}

func (h *DiagnosisHandler) mine(w http.ResponseWriter, r *http.Request) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	v := r.URL.Query()
	if v.Has("patient") && !uuidForm.MatchString(v.Get("patient")) {
		writeCode(w, http.StatusBadRequest, "invalid_request")
		return
	}
	my, err := h.svc.Mine(r.Context(), c, v.Get("patient"))
	if h.failed(w, r, err) {
		return
	}
	patient := make([]earlierDiagnosisJSON, len(my.Patient))
	for i, e := range my.Patient {
		patient[i] = earlierDiagnosisJSON{RecordedAt: e.RecordedAt, Code: e.Code, Text: e.Text, Provisional: e.Provisional}
		if e.Diagnosis != nil {
			d := diagnosisOut(*e.Diagnosis)
			patient[i].Diagnosis = &d
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, struct {
		Favourites []mkb10DiagnosisJSON   `json:"favourites"`
		Recent     []mkb10DiagnosisJSON   `json:"recent"`
		Patient    []earlierDiagnosisJSON `json:"patient"`
	}{diagnosesOut(my.Favourites), diagnosesOut(my.Recent), patient})
}

func (h *DiagnosisHandler) addFavourite(w http.ResponseWriter, r *http.Request) {
	h.writeFavourite(w, r, h.svc.AddFavourite)
}

func (h *DiagnosisHandler) removeFavourite(w http.ResponseWriter, r *http.Request) {
	h.writeFavourite(w, r, h.svc.RemoveFavourite)
}

func (h *DiagnosisHandler) writeFavourite(w http.ResponseWriter, r *http.Request, write func(ctx context.Context, c Caller, code string) error) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	if h.failed(w, r, write(r.Context(), c, r.PathValue("code"))) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// signedIn returns the caller, or answers 401 (or 500) and false.
func (h *DiagnosisHandler) signedIn(w http.ResponseWriter, r *http.Request) (Caller, bool) {
	c, ok, err := h.caller(r.Context())
	switch {
	case err != nil:
		httpx.InternalError(w, r, h.log, err)
		return Caller{}, false
	case !ok:
		writeCode(w, http.StatusUnauthorized, "unauthenticated")
		return Caller{}, false
	}
	return c, true
}

// failed answers a service error with its status and code, and reports whether there was one.
func (h *DiagnosisHandler) failed(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrForbidden):
		writeCode(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, ErrInvalidSearch):
		writeCode(w, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, ErrMKB10CodeNotFound), errors.Is(err, ErrPatientNotFound):
		writeCode(w, http.StatusNotFound, "not_found")
	default:
		httpx.InternalError(w, r, h.log, err)
	}
	return true
}

// intParam parses a query parameter that is present as an int16 (0 when absent), and false when it is not one.
func intParam(s string, present bool) (int16, bool) {
	if !present {
		return 0, true
	}
	n, err := strconv.ParseInt(s, 10, 16)
	return int16(n), err == nil
}

func diagnosesOut(list []MKB10Diagnosis) []mkb10DiagnosisJSON {
	out := make([]mkb10DiagnosisJSON, len(list))
	for i, d := range list {
		out[i] = diagnosisOut(d)
	}
	return out
}

func diagnosisOut(d MKB10Diagnosis) mkb10DiagnosisJSON {
	out := mkb10DiagnosisJSON{
		Code: d.Code, ParentCode: d.ParentCode, Source: d.Source, Level: d.Level, Similarity: d.Similarity,
		Chapter: mkb10ChapterJSON(d.Chapter), Labels: make([]mkb10LabelJSON, len(d.Labels)),
	}
	for i, l := range d.Labels {
		out.Labels[i] = mkb10LabelJSON{Language: l.Language, Label: l.Label, Preferred: l.Preferred, Draft: l.Status == MKB10LabelDraft}
	}
	return out
}
