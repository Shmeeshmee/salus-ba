package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/internal/appointment"
	"github.com/Shmeeshmee/salus/internal/auth"
	"github.com/Shmeeshmee/salus/internal/condition"
	"github.com/Shmeeshmee/salus/internal/history"
	"github.com/Shmeeshmee/salus/internal/practitionerrole"
	"github.com/Shmeeshmee/salus/internal/terminology"
	"github.com/Shmeeshmee/salus/pkg/clock"
	"github.com/Shmeeshmee/salus/pkg/postgres"
)

// diagnosisPorts are what the MKB-10 search, browse and a practitioner's diagnosis lists are built on (plan
// visit-record): the practitioner's own work is read over practitionerrole, condition and history.
type diagnosisPorts struct {
	pool     *pgxpool.Pool
	tx       *postgres.Transactor
	accounts *auth.Service
	roles    *practitionerrole.Service
	reads    *condition.Reads
	history  *history.Service
}

// diagnosisRoutes builds the one Diagnoses of the process (its search index lives in it) and returns its routes.
func diagnosisRoutes(p diagnosisPorts, log *slog.Logger) func(*http.ServeMux) {
	diags := terminology.NewDiagnoses(terminology.DiagnosisPorts{
		Repo: terminology.NewPostgresDiagnosisRepository(p.pool), Tx: p.tx, Clock: clock.System{},
		Role: func(ctx context.Context, c terminology.Caller) (string, error) {
			r, err := p.roles.OfPractitioner(ctx, c.OrganizationID, c.PractitionerID)
			if errors.Is(err, practitionerrole.ErrNotFound) {
				return "", terminology.ErrForbidden
			}
			return r.ID, err
		},
		Recent: func(ctx context.Context, c terminology.Caller, role string, limit int) ([]string, error) {
			return p.reads.Recent(ctx, careCaller(c), role, limit)
		},
		Earlier: func(ctx context.Context, c terminology.Caller, patientID string) ([]terminology.EarlierDiagnosis, error) {
			found, err := p.history.EarlierDiagnoses(ctx, careCaller(c), patientID)
			if errors.Is(err, history.ErrNotFound) {
				return nil, terminology.ErrPatientNotFound
			}
			if err != nil {
				return nil, err
			}
			out := make([]terminology.EarlierDiagnosis, 0, len(found))
			for _, d := range found {
				out = append(out, terminology.EarlierDiagnosis{
					RecordedAt: d.RecordedAt, Code: d.Code, Text: d.Text, Provisional: d.VerificationStatus == "provisional",
				})
			}
			return out, nil
		},
	})
	return terminology.NewDiagnosisHandler(diags, terminologyCaller(p.accounts), log).PendingRoutes
}

// careCaller is the care record's view of a terminology caller: the practitioner at their clinic.
func careCaller(c terminology.Caller) appointment.Caller {
	return appointment.Caller{AccountID: c.AccountID, OrganizationID: c.OrganizationID, PractitionerID: c.PractitionerID}
}
