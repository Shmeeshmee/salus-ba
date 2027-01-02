package encounter_test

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

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/encounter"
)

// stubVisits answers StartVisit and FinishVisit with out or err and keeps what it was asked.
type stubVisits struct {
	err    error
	caller appointment.Caller
	call   string
	out    encounter.Encounter
}

func (s *stubVisits) StartVisit(_ context.Context, c appointment.Caller, id string) (encounter.Encounter, error) {
	s.caller, s.call = c, "StartVisit "+id
	return s.out, s.err
}

func (s *stubVisits) FinishVisit(_ context.Context, c appointment.Caller, id string) (encounter.Encounter, error) {
	s.caller, s.call = c, "FinishVisit "+id
	return s.out, s.err
}

func (s *stubVisits) CloseVisit(_ context.Context, c appointment.Caller, id string, reason encounter.ClosedReason, note string) (encounter.Encounter, error) {
	s.caller, s.call = c, "CloseVisit "+id+" "+string(reason)+" "+note
	return s.out, s.err
}

func postVisit(t *testing.T, svc *stubVisits, caller func(context.Context) (appointment.Caller, bool, error), log *bytes.Buffer, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	encounter.NewVisitHandler(svc, caller, slog.New(slog.NewJSONHandler(log, nil))).Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))
	return rec
}

// The start and the finish pass the caller and the appointment of the path and send the VisitEncounter with its
// version as the ETag, not to be stored.
func TestVisitHandler_SendsTheEncounter(t *testing.T) {
	fin := ambulatory
	fin.Status, fin.PeriodEnd, fin.VersionID = encounter.StatusFinished, joined.Add(20*time.Minute), 2
	for _, tt := range []struct {
		path, call, etag, body string
		out                    encounter.Encounter
	}{
		{
			path: "/clinic/appointments/" + apptA + "/visit", call: "StartVisit " + apptA, etag: `W/"1"`, out: ambulatory,
			body: `{"id":"` + encA + `","appointmentId":"` + apptA + `","class":"AMB","status":"in-progress","periodStart":"2030-01-07T09:02:00Z","versionId":1}`,
		},
		{
			path: "/clinic/appointments/" + apptA + "/visit/finish", call: "FinishVisit " + apptA, etag: `W/"2"`, out: fin,
			body: `{"id":"` + encA + `","appointmentId":"` + apptA + `","class":"AMB","status":"finished","periodStart":"2030-01-07T09:02:00Z","periodEnd":"2030-01-07T09:22:00Z","versionId":2}`,
		},
	} {
		var log bytes.Buffer
		svc := &stubVisits{out: tt.out}
		rec := postVisit(t, svc, as(pract), &log, tt.path)
		if rec.Code != http.StatusOK || rec.Header().Get("ETag") != tt.etag || rec.Header().Get("Cache-Control") != "no-store" ||
			rec.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s = %d %s %v, want 200 with %s", tt.path, rec.Code, rec.Body, rec.Header(), tt.etag)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != tt.body {
			t.Errorf("%s body = %s,\nwant %s", tt.path, got, tt.body)
		}
		if svc.caller != pract || svc.call != tt.call {
			t.Errorf("called %q for %+v, want %q for the caller", svc.call, svc.caller, tt.call)
		}
	}
}

// The refusals map to their codes; another error is a 500 that sends no detail; nobody signed in is a 401.
func TestVisitHandler_Errors(t *testing.T) {
	for _, tt := range []struct {
		err    error
		code   string
		status int
	}{
		{encounter.ErrNotFound, "not_found", http.StatusNotFound},
		{encounter.ErrForbidden, "forbidden", http.StatusForbidden},
		{encounter.ErrConsentRequired, "consent_required", http.StatusForbidden},
		{encounter.ErrNotInPerson, "not_in_person", http.StatusConflict},
		{encounter.ErrNotArrived, "not_arrived", http.StatusConflict},
		{encounter.ErrAppointmentClosed, "appointment_closed", http.StatusConflict},
		{encounter.ErrNotStarted, "not_started", http.StatusConflict},
		{errBackend, "internal error", http.StatusInternalServerError},
	} {
		var log bytes.Buffer
		rec := postVisit(t, &stubVisits{err: tt.err}, as(pract), &log, "/clinic/appointments/"+apptA+"/visit")
		if want := `{"error":"` + tt.code + `"}`; rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != want {
			t.Errorf("%v = %d %s, want %d %s", tt.err, rec.Code, rec.Body, tt.status, want)
		}
		if strings.Contains(rec.Body.String(), "database") {
			t.Errorf("%v leaked %s", tt.err, rec.Body)
		}
	}

	var log bytes.Buffer
	svc := &stubVisits{}
	nobody := func(context.Context) (appointment.Caller, bool, error) { return appointment.Caller{}, false, nil }
	if rec := postVisit(t, svc, nobody, &log, "/clinic/appointments/"+apptA+"/visit/finish"); rec.Code != http.StatusUnauthorized || svc.call != "" {
		t.Errorf("nobody = %d after %q, want 401 and no call", rec.Code, svc.call)
	}
	broken := func(context.Context) (appointment.Caller, bool, error) {
		return appointment.Caller{}, false, errors.New("session store down")
	}
	if rec := postVisit(t, svc, broken, &log, "/clinic/appointments/"+apptA+"/visit"); rec.Code != http.StatusInternalServerError || svc.call != "" {
		t.Errorf("a broken session = %d after %q, want 500 and no call", rec.Code, svc.call)
	}
}

// The close passes the reason and the note of the body; a body that is not the request passes no reason, for the
// service to refuse. The closed encounter carries its reason to the practitioner; the new refusals map to their codes.
func TestVisitHandler_Close(t *testing.T) {
	closed := ambulatory
	closed.Status, closed.PeriodEnd, closed.VersionID = encounter.StatusFinished, joined.Add(20*time.Minute), 2
	closed.ClosedReason, closed.ClosedNote = encounter.ClosedOther, "Placeholder note"
	path := "/clinic/appointments/" + apptA + "/visit/close"
	for _, tt := range []struct{ body, call string }{
		{`{"reason":"other","note":"Placeholder note"}`, "CloseVisit " + apptA + " other Placeholder note"},
		{`{"reason":"patient_left"}`, "CloseVisit " + apptA + " patient_left "},
		{`not json`, "CloseVisit " + apptA + "  "},
	} {
		svc := &stubVisits{out: closed}
		mux := http.NewServeMux()
		encounter.NewVisitHandler(svc, as(pract), slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))).Routes(mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(tt.body)))
		want := `{"id":"` + encA + `","appointmentId":"` + apptA + `","class":"AMB","status":"finished","periodStart":"2030-01-07T09:02:00Z",` +
			`"periodEnd":"2030-01-07T09:22:00Z","closedReason":"other","closedNote":"Placeholder note","versionId":2}`
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want || svc.call != tt.call || svc.caller != pract {
			t.Errorf("%s = %d %s after %q, want 200 %s after %q", tt.body, rec.Code, rec.Body, svc.call, want, tt.call)
		}
	}
	for _, tt := range []struct {
		err    error
		code   string
		status int
	}{
		{encounter.ErrReportRequired, "report_required", http.StatusConflict},
		{encounter.ErrInvalidReason, "invalid_reason", http.StatusBadRequest},
	} {
		rec := postVisit(t, &stubVisits{err: tt.err}, as(pract), &bytes.Buffer{}, path)
		if want := `{"error":"` + tt.code + `"}`; rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != want {
			t.Errorf("%v = %d %s, want %d %s", tt.err, rec.Code, rec.Body, tt.status, want)
		}
	}
}
