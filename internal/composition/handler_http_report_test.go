package composition_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/composition"
)

func (s *stubDocuments) OpenVisitReport(_ context.Context, _ appointment.Caller, id string) (composition.Draft, error) {
	s.got.id = id
	return s.draft, s.err
}

func (s *stubDocuments) Save(_ context.Context, _ appointment.Caller, id string, values []composition.Value, v int32) (composition.Draft, error) {
	s.got.id, s.got.values, s.got.version = id, values, v
	return s.draft, s.err
}

// The visit report opens with a POST on its encounter and answers with the draft and its version.
func TestHTTP_OpensTheVisitReport(t *testing.T) {
	t.Parallel()
	svc := stubbed()
	w := serve(t, svc, true, "POST", "/encounters/"+encA+"/visit-report", "", nil)
	if w.Code != 200 || svc.got.id != encA || w.Header().Get("ETag") != `W/"3"` || w.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(w.Body.String(), `"draft_id":"d0000000-0000-4000-8000-000000000001"`) {
		t.Errorf("POST visit-report = %d %v %s", w.Code, w.Header(), w.Body)
	}
	svc.err = composition.ErrConsentRequired
	if w := serve(t, svc, true, "POST", "/encounters/"+encA+"/visit-report", "", nil); w.Code != 403 || !strings.Contains(w.Body.String(), "consent_required") {
		t.Errorf("without consent = %d %s", w.Code, w.Body)
	}
}

// A PATCH saves the fields given at the version of If-Match, diagnoses included; without If-Match or fields it is a
// 400, and an older version a 412.
func TestHTTP_SavesADraft(t *testing.T) {
	t.Parallel()
	svc := stubbed()
	body := `{"fields":[{"key":"anamnesis","value":"x"},{"key":"diagnoses","value":"","diagnoses":[{"code":"L72.0","detail":"y"},{"text":"z","provisional":true}]}]}`
	w := serve(t, svc, true, "PATCH", "/drafts/"+svc.draft.ID, body, map[string]string{"If-Match": `W/"3"`})
	if w.Code != 200 || svc.got.id != svc.draft.ID || svc.got.version != 3 || len(svc.got.values) != 2 || w.Header().Get("ETag") != `W/"3"` {
		t.Fatalf("PATCH = %d %s, got %+v", w.Code, w.Body, svc.got)
	}
	if d := svc.got.values[1].Diagnoses; d == nil || len(*d) != 2 || (*d)[0] != (composition.Diagnosis{Code: "L72.0", Detail: "y"}) ||
		(*d)[1] != (composition.Diagnosis{Text: "z", Provisional: true}) {
		t.Errorf("diagnoses = %+v", svc.got.values[1].Diagnoses)
	}
	for name, tc := range map[string]struct {
		header map[string]string
		body   string
	}{
		"no If-Match":    {nil, body},
		"no fields":      {map[string]string{"If-Match": `W/"3"`}, `{"fields":[]}`},
		"unknown member": {map[string]string{"If-Match": `W/"3"`}, `{"fields":[{"key":"a","value":"b","extra":1}]}`},
	} {
		if w := serve(t, stubbed(), true, "PATCH", "/drafts/"+svc.draft.ID, tc.body, tc.header); w.Code != 400 {
			t.Errorf("%s = %d, want 400", name, w.Code)
		}
	}
	svc.err = composition.ErrVersionMismatch
	if w := serve(t, svc, true, "PATCH", "/drafts/"+svc.draft.ID, body, map[string]string{"If-Match": `W/"2"`}); w.Code != 412 {
		t.Errorf("stale = %d, want 412", w.Code)
	}
	svc.err = &composition.FieldsError{Err: composition.ErrInvalidValues, Keys: []string{"diagnoses"}}
	if w := serve(t, svc, true, "PATCH", "/drafts/"+svc.draft.ID, body, map[string]string{"If-Match": `W/"3"`}); w.Code != 422 ||
		strings.TrimSpace(w.Body.String()) != `{"error":"invalid_values","keys":["diagnoses"]}` {
		t.Errorf("invalid = %d %s", w.Code, w.Body)
	}
}
