package terminology

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Shmeeshmee/salus/internal/terminology/terminologydb"
	"github.com/Shmeeshmee/salus/pkg/postgres"
)

type postgresMKB10Repository struct {
	db postgres.Querier
}

// NewPostgresMKB10CurationRepository returns the MKB10CurationRepository on db, which must connect as the owner:
// salus_app may only read the list.
func NewPostgresMKB10CurationRepository(db postgres.Querier) MKB10CurationRepository {
	return &postgresMKB10Repository{db: db}
}

func (r *postgresMKB10Repository) q(ctx context.Context) *terminologydb.Queries {
	return terminologydb.New(postgres.Conn(ctx, r.db))
}

func (r *postgresMKB10Repository) PutMKB10List(ctx context.Context, src MKB10Source, chapters []MKB10Chapter, rows []MKB10Row) (MKB10Report, error) {
	q := r.q(ctx)
	ch := terminologydb.UpsertMKB10ChaptersParams{Numbers: make([]int16, len(chapters)), Names: make([]string, len(chapters))}
	for i, c := range chapters {
		ch.Numbers[i], ch.Names[i] = c.Number, c.Name
	}
	renamed, err := q.UpsertMKB10Chapters(ctx, ch)
	if err != nil {
		return MKB10Report{}, err
	}
	codes := terminologydb.UpsertMKB10CodesParams{
		Codes: make([]string, len(rows)), Positions: make([]int32, len(rows)), Chapters: make([]int16, len(rows)),
		Levels: make([]int16, len(rows)), ParentCodes: make([]string, len(rows)), Source: src.Source, Licence: src.Licence,
	}
	namesSR, namesLA := make([]string, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		codes.Codes[i], codes.Positions[i], codes.Chapters[i], codes.Levels[i] = row.Code, int32(row.Position), row.Chapter, row.Level
		if row.Level == MKB10Level4 {
			codes.ParentCodes[i] = row.Code[:3]
		}
		namesSR[i], namesLA[i] = row.NameSR, row.NameLA
	}
	if err := q.ParkMKB10Positions(ctx, terminologydb.ParkMKB10PositionsParams{Codes: codes.Codes, Positions: codes.Positions}); err != nil {
		return MKB10Report{}, err
	}
	changed, err := q.UpsertMKB10Codes(ctx, codes)
	if err != nil {
		return MKB10Report{}, err
	}
	report := MKB10Report{ChaptersRenamed: len(renamed)}
	for _, inserted := range changed {
		if inserted {
			report.CodesCreated++
		} else {
			report.CodesUpdated++
		}
	}
	report.CodesUnchanged = len(rows) - len(changed)
	removed, err := q.DeleteReplacedMKB10Names(ctx, terminologydb.DeleteReplacedMKB10NamesParams{Codes: codes.Codes, NamesSr: namesSR, NamesLa: namesLA})
	if err != nil {
		return MKB10Report{}, err
	}
	written, err := q.UpsertMKB10Names(ctx, terminologydb.UpsertMKB10NamesParams{Codes: codes.Codes, NamesSr: namesSR, NamesLa: namesLA})
	if err != nil {
		return MKB10Report{}, err
	}
	report.NamesRemoved, report.NamesWritten = int(removed), len(written)
	return report, nil
}

func (r *postgresMKB10Repository) PutMKB10Synonym(ctx context.Context, s MKB10SynonymRow) (bool, bool, error) {
	rows, err := r.q(ctx).PutMKB10Synonym(ctx, terminologydb.PutMKB10SynonymParams{
		Code: s.Code, Language: s.Language, Label: s.Label, Status: s.Status,
	})
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.ConstraintName == "mkb10_label_code_fkey" {
		return false, false, ErrMKB10CodeNotFound
	}
	if err != nil || len(rows) == 0 {
		return false, false, err
	}
	return rows[0], !rows[0], nil
}
