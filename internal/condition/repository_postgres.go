package condition

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Shmeeshmee/salus/internal/condition/conditiondb"
	"github.com/Shmeeshmee/salus/pkg/postgres"
)

type postgresRepository struct {
	db postgres.Querier
}

// NewPostgresRepository returns the Repository on db, using the transaction in the context when there is one:
// salus_app writes in the signing transaction, salus_stats reads the diagnoses, the owner lists the unconfirmed.
func NewPostgresRepository(db postgres.Querier) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) q(ctx context.Context) *conditiondb.Queries {
	return conditiondb.New(postgres.Conn(ctx, r.db))
}

func (r *postgresRepository) Insert(ctx context.Context, cs []Condition) error {
	q := r.q(ctx)
	for _, c := range cs {
		ids, err := uuids(c.ID, c.OrganizationID, c.PatientID, c.EncounterID, c.DocumentID, c.PractitionerRoleID)
		if err != nil {
			return err
		}
		err = q.InsertCondition(ctx, conditiondb.InsertConditionParams{
			ID: ids[0], RecordedAt: pgtype.Timestamptz{Time: c.RecordedAt, Valid: true}, OrganizationID: ids[1],
			PatientID: ids[2], EncounterID: ids[3], DocumentDraftID: ids[4], PractitionerRoleID: ids[5],
			FieldKey: c.FieldKey, Code: c.Code, Text: c.Text, Detail: c.Detail, Rank: c.Rank, VerificationStatus: c.VerificationStatus,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *postgresRepository) Diagnoses(ctx context.Context, orgID string, from, to time.Time) ([]Diagnosis, error) {
	org, err := uuids(orgID)
	if err != nil {
		return nil, err
	}
	rows, err := r.q(ctx).ListDiagnoses(ctx, conditiondb.ListDiagnosesParams{
		OrganizationID: org[0], FromAt: pgtype.Timestamptz{Time: from, Valid: true}, ToAt: pgtype.Timestamptz{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]Diagnosis, len(rows))
	for i, row := range rows {
		out[i] = Diagnosis{RecordedAt: row.RecordedAt.Time.UTC(), PatientID: row.PatientID.String(),
			PractitionerRoleID: row.PractitionerRoleID.String(), Code: row.Code}
	}
	return out, nil
}

func (r *postgresRepository) Unconfirmed(ctx context.Context) ([]string, error) {
	rows, err := r.q(ctx).ListUnconfirmed(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, id := range rows {
		out[i] = id.String()
	}
	return out, nil
}

// uuids parses the ids.
func uuids(ids ...string) ([]pgtype.UUID, error) {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		if err := out[i].Scan(id); err != nil {
			return nil, fmt.Errorf("condition: an id that is not a UUID: %w", ErrInvalid)
		}
	}
	return out, nil
}

// NewPostgresReadRepository returns the ReadRepository on db (salus_app), using the transaction in the context.
func NewPostgresReadRepository(db postgres.Querier) ReadRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) SetClinic(ctx context.Context, id string) error {
	return postgres.SetLocal(ctx, "app.organization_id", id)
}

func (r *postgresRepository) SetPatient(ctx context.Context, id string) error {
	return postgres.SetLocal(ctx, "app.patient_id", id)
}

func (r *postgresRepository) ByID(ctx context.Context, id string) (Condition, error) {
	var u pgtype.UUID
	if u.Scan(id) != nil {
		return Condition{}, ErrNotFound
	}
	row, err := r.q(ctx).ConditionByID(ctx, u)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Condition{}, ErrNotFound
	case err != nil:
		return Condition{}, err
	}
	return fromRow(conditiondb.EncounterConditionsRow(row)), nil
}

// fromRow maps a stored Condition; an uncoded one reads with the empty code.
func fromRow(row conditiondb.EncounterConditionsRow) Condition {
	return Condition{
		RecordedAt: row.RecordedAt.Time.UTC(), LastUpdated: row.UpdatedAt.Time.UTC(), ID: row.ID.String(),
		OrganizationID: row.OrganizationID.String(), PatientID: row.PatientID.String(), EncounterID: row.EncounterID.String(),
		DocumentID: row.DocumentDraftID.String(), PractitionerRoleID: row.PractitionerRoleID.String(), FieldKey: row.FieldKey,
		Code: row.Code, Text: row.Text, Detail: row.Detail, VerificationStatus: row.VerificationStatus, VersionID: row.VersionID,
		Rank: row.Rank,
	}
}

func (r *postgresRepository) Confirmed(ctx context.Context, org, practitionerID string, documentIDs []string) (map[string][]FieldCode, error) {
	ids, err := uuids(org, practitionerID)
	if err != nil {
		return nil, err
	}
	docs := make([]pgtype.UUID, 0, len(documentIDs))
	for _, id := range documentIDs {
		var u pgtype.UUID
		if u.Scan(id) == nil {
			docs = append(docs, u)
		}
	}
	rows, err := r.q(ctx).ConfirmedFields(ctx, conditiondb.ConfirmedFieldsParams{Ids: docs, OrganizationID: ids[0], PractitionerID: ids[1]})
	if err != nil {
		return nil, err
	}
	out := make(map[string][]FieldCode, len(rows))
	for _, row := range rows {
		doc := row.DocumentDraftID.String()
		out[doc] = append(out[doc], FieldCode{Key: row.FieldKey, Code: row.Code})
	}
	return out, nil
}

func (r *postgresRepository) Recent(ctx context.Context, org, role string, limit int) ([]string, error) {
	ids, err := uuids(org, role)
	if err != nil {
		return nil, err
	}
	codes, err := r.q(ctx).RecentCodes(ctx, conditiondb.RecentCodesParams{
		OrganizationID: ids[0], PractitionerRoleID: ids[1], MaxRows: int32(min(max(limit, 0), maxRecent)), //nolint:gosec // bounded
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func (r *postgresRepository) OfEncounters(ctx context.Context, org string, encounterIDs []string) ([]Condition, error) {
	ids, err := uuids(org)
	if err != nil {
		return nil, err
	}
	encs := make([]pgtype.UUID, 0, len(encounterIDs))
	for _, id := range encounterIDs {
		var u pgtype.UUID
		if u.Scan(id) == nil {
			encs = append(encs, u)
		}
	}
	rows, err := r.q(ctx).EncounterConditions(ctx, conditiondb.EncounterConditionsParams{EncounterIds: encs, OrganizationID: ids[0]})
	if err != nil {
		return nil, err
	}
	out := make([]Condition, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
	}
	return out, nil
}
