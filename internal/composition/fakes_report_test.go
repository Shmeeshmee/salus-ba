package composition_test

import (
	"context"
	"slices"
	"time"

	"github.com/Shmeeshmee/salus/internal/composition"
)

// VisitReport finds the clinic's visit report template: in the fake, its template with a diagnoses field.
func (r *fakeRepository) VisitReport(ctx context.Context, org string) (composition.Template, error) {
	if err := r.check(ctx); err != nil {
		return composition.Template{}, err
	}
	for _, t := range r.templates {
		if t.OrganizationID == org && org == r.scope && slices.ContainsFunc(t.Fields, func(f composition.TemplateField) bool {
			return f.Type == composition.FieldDiagnoses
		}) {
			return t, nil
		}
	}
	return composition.Template{}, composition.ErrTemplateNotFound
}

func (r *fakeRepository) InsertVisitReport(ctx context.Context, org string, c composition.TemplateContent, at time.Time) (composition.Template, error) {
	if t, err := r.VisitReport(ctx, org); err == nil {
		return t, nil
	}
	return r.InsertTemplate(ctx, org, c, at)
}

func (r *fakeRepository) OpenDraft(ctx context.Context, d composition.Draft, at time.Time) (composition.Draft, bool, error) {
	if err := r.check(ctx); err != nil {
		return composition.Draft{}, false, err
	}
	for _, open := range r.drafts {
		if open.EncounterID == d.EncounterID && open.TemplateID == d.TemplateID && open.Status == composition.StatusPreliminary {
			return open, false, nil
		}
	}
	return r.SaveDraft(ctx, d, at)
}

func (r *fakeRepository) SaveFields(ctx context.Context, d composition.Draft, at time.Time) (composition.Draft, error) {
	if err := r.check(ctx); err != nil {
		return composition.Draft{}, err
	}
	cur, ok := r.drafts[d.ID]
	if !ok || cur.VersionID != d.VersionID || cur.Status != composition.StatusPreliminary {
		return composition.Draft{}, composition.ErrVersionMismatch
	}
	cur.Fields, cur.UpdatedAt, cur.VersionID = d.Fields, at, cur.VersionID+1
	r.drafts[d.ID] = cur
	return cur, nil
}

// VisitReportSigned tells whether a final draft of the encounter is of the clinic's visit report template.
func (r *fakeRepository) VisitReportSigned(ctx context.Context, encounterID string) (bool, error) {
	if err := r.check(ctx); err != nil {
		return false, err
	}
	for _, d := range r.drafts {
		if d.EncounterID != encounterID || d.Status != composition.StatusFinal {
			continue
		}
		if t, err := r.VisitReport(ctx, r.scope); err == nil && t.ID == d.TemplateID {
			return true, nil
		}
	}
	return false, nil
}
