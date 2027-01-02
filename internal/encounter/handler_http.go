package encounter

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/pkg/fhir"
	"github.com/Shmeeshmee/salus/pkg/httpx"
)

// InPersonVisits starts, finishes and closes an in-person visit for a caller (Service).
type InPersonVisits interface {
	StartVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error)
	FinishVisit(ctx context.Context, c appointment.Caller, appointmentID string) (Encounter, error)
	CloseVisit(ctx context.Context, c appointment.Caller, appointmentID string, reason ClosedReason, note string) (Encounter, error)
}

// maxCloseBody is the largest close request read: a reason and a note of 200 characters fit many times over.
const maxCloseBody = 4 << 10

// VisitHandler serves the start and finish of an in-person visit in the JSON API (the VisitEncounter schema of
// api/openapi.yaml): errors as {"error": code}.
type VisitHandler struct {
	svc InPersonVisits
	// caller is who is signed in for the request, and false for nobody (internal/api).
	caller func(ctx context.Context) (appointment.Caller, bool, error)
	log    *slog.Logger
}

// NewVisitHandler returns the handler on svc.
func NewVisitHandler(svc InPersonVisits, caller func(ctx context.Context) (appointment.Caller, bool, error), log *slog.Logger) *VisitHandler {
	return &VisitHandler{svc: svc, caller: caller, log: log}
}

// Routes declares the visit routes on mux.
func (h *VisitHandler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /clinic/appointments/{id}/visit", h.start)
	mux.HandleFunc("POST /clinic/appointments/{id}/visit/finish", h.finish)
	mux.HandleFunc("POST /clinic/appointments/{id}/visit/close", h.close)
}

// visitJSON is the VisitEncounter schema. Only the visit's practitioner gets it, with the reason of a visit closed
// without its report (plan visit-close, decision 4).
type visitJSON struct {
	ID            string       `json:"id"`
	AppointmentID string       `json:"appointmentId"`
	Class         Class        `json:"class"`
	Status        Status       `json:"status"`
	PeriodStart   string       `json:"periodStart"`
	PeriodEnd     string       `json:"periodEnd,omitempty"`
	ClosedReason  ClosedReason `json:"closedReason,omitempty"`
	ClosedNote    string       `json:"closedNote,omitempty"`
	VersionID     int32        `json:"versionId"`
}

// closeRequest is the CloseVisitRequest schema.
type closeRequest struct {
	Reason ClosedReason `json:"reason"`
	Note   string       `json:"note"`
}

func (h *VisitHandler) start(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, h.svc.StartVisit)
}

func (h *VisitHandler) finish(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, h.svc.FinishVisit)
}

// close reads the reason and the note; a body that is not the request is an invalid reason, as the service would
// find it.
func (h *VisitHandler) close(w http.ResponseWriter, r *http.Request) {
	var req closeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCloseBody)).Decode(&req); err != nil {
		req = closeRequest{}
	}
	h.serve(w, r, func(ctx context.Context, c appointment.Caller, id string) (Encounter, error) {
		return h.svc.CloseVisit(ctx, c, id, req.Reason, req.Note)
	})
}

// serve answers the signed-in caller with the encounter fn gives for the appointment of the path.
func (h *VisitHandler) serve(w http.ResponseWriter, r *http.Request, fn func(context.Context, appointment.Caller, string) (Encounter, error)) {
	c, ok, err := h.caller(r.Context())
	switch {
	case err != nil:
		httpx.InternalError(w, r, h.log, err)
		return
	case !ok:
		writeCode(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	e, err := fn(r.Context(), c, r.PathValue("id"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("ETag", fhir.ETag(strconv.FormatInt(int64(e.VersionID), 10)))
	httpx.JSON(w, http.StatusOK, visitJSON{
		ID: e.ID, AppointmentID: e.AppointmentID, Class: classOf(e), Status: e.Status,
		PeriodStart: instant(e.PeriodStart), PeriodEnd: instant(e.PeriodEnd), ClosedReason: e.ClosedReason, ClosedNote: e.ClosedNote,
		VersionID: e.VersionID,
	})
}

// visitErrors are the codes and statuses of the visit's refusals.
var visitErrors = []struct {
	err    error
	code   string
	status int
}{
	{ErrNotFound, "not_found", http.StatusNotFound},
	{ErrForbidden, "forbidden", http.StatusForbidden},
	{ErrConsentRequired, "consent_required", http.StatusForbidden},
	{ErrNotInPerson, "not_in_person", http.StatusConflict},
	{ErrNotArrived, "not_arrived", http.StatusConflict},
	{ErrAppointmentClosed, "appointment_closed", http.StatusConflict},
	{ErrNotStarted, "not_started", http.StatusConflict},
	{ErrReportRequired, "report_required", http.StatusConflict},
	{ErrInvalidReason, "invalid_reason", http.StatusBadRequest},
}

func (h *VisitHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	for _, v := range visitErrors {
		if errors.Is(err, v.err) {
			writeCode(w, v.status, v.code)
			return
		}
	}
	httpx.InternalError(w, r, h.log, err)
}

func writeCode(w http.ResponseWriter, status int, code string) {
	httpx.JSON(w, status, map[string]string{"error": code})
}
