package migrations_test

import (
	"strings"
	"testing"

	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// The checks of 00089 (plan visit-close): a reason only on a finished in-person encounter, patient_left or other, and
// a note of 1 to 200 characters exactly when it is other.
func TestVisitClose_Checks(t *testing.T) {
	t.Parallel()
	owner, _ := pgtest.NewAppDatabase(t)
	c := seedConsult(t, owner)
	enc := c.encounters[c.a.aPast]
	ctx := t.Context()
	const set = `UPDATE encounter SET status = $2, class = $3, period_end = now(), closed_reason = $4, closed_note = $5 WHERE id = $1`
	for _, tt := range []struct {
		name, status, class string
		reason, note        any
		state               string // "" for no error
	}{
		{"finished without a reason", "finished", "AMB", nil, nil, ""},
		{"the patient left", "finished", "AMB", "patient_left", nil, ""},
		{"another reason with its note", "finished", "AMB", "other", "Placeholder note", ""},
		{"a note of 200 characters", "finished", "AMB", "other", strings.Repeat("ž", 200), ""},
		{"a note of 201 characters", "finished", "AMB", "other", strings.Repeat("ž", 201), "23514"},
		{"another reason without a note", "finished", "AMB", "other", nil, "23514"},
		{"another reason with an empty note", "finished", "AMB", "other", "", "23514"},
		{"the patient left with a note", "finished", "AMB", "patient_left", "Placeholder note", "23514"},
		{"a note without a reason", "finished", "AMB", nil, "Placeholder note", "23514"},
		{"an unknown reason", "finished", "AMB", "weather", nil, "23514"},
		{"a reason on a visit in progress", "in-progress", "AMB", "patient_left", nil, "23514"},
		{"a reason on a video visit", "finished", "VR", "patient_left", nil, "23514"},
	} {
		if _, err := owner.Exec(ctx, set, enc, tt.status, tt.class, tt.reason, tt.note); sqlState(err) != tt.state {
			t.Errorf("%s: %v, want state %q", tt.name, err, tt.state)
		}
	}
	var grant bool
	if err := owner.QueryRow(ctx, `SELECT has_column_privilege('salus_app', 'encounter', 'closed_reason', 'UPDATE')
			AND has_column_privilege('salus_app', 'encounter', 'closed_note', 'UPDATE')`).Scan(&grant); err != nil || !grant {
		t.Errorf("salus_app updates the reason: %v, %v; want true", grant, err)
	}
}
