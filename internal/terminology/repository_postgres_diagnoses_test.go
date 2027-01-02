package terminology_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shmeeshmee/salus/internal/terminology"
	"github.com/Shmeeshmee/salus/pkg/postgres"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// importMKB10 imports Batut's whole list and the synonyms' file as the owner, and returns the app's pool.
func importMKB10(t testing.TB, owner, app *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	open := func(path string) *os.File {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	rows, refused, err := terminology.DecodeMKB10(open("../../assets/mkb10/mkb10.csv"))
	if err != nil || len(refused) != 0 {
		t.Fatalf("decode the list: %v, %v", err, refused)
	}
	synonyms, refused, err := terminology.DecodeMKB10Synonyms(open("../../assets/mkb10/synonyms.csv"))
	if err != nil || len(refused) != 0 {
		t.Fatalf("decode the synonyms: %v, %v", err, refused)
	}
	imp := terminology.NewMKB10Importer(terminology.NewPostgresMKB10CurationRepository(owner), postgres.NewTransactor(owner))
	if _, err := imp.ImportList(t.Context(), src, rows); err != nil {
		t.Fatal(err)
	}
	if _, err := imp.ImportSynonyms(t.Context(), synonyms); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(t.Context(), "VACUUM ANALYZE mkb10_code, mkb10_label"); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestMKB10Entries_GivesEveryCodeInTheSourcesOrderWithItsLabelsFolded(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	repo := terminology.NewPostgresDiagnosisRepository(importMKB10(t, owner, app))

	entries, err := repo.MKB10Entries(t.Context())
	if err != nil || len(entries) != 14291 {
		t.Fatalf("MKB10Entries = %d entries, %v; want 14291", len(entries), err)
	}
	if got := entries[0].Diagnosis; got.Code != "A00" || got.Level != 3 || got.ParentCode != "" || got.Source != src.Source ||
		got.Chapter != (terminology.MKB10Chapter{Number: 1, Name: "Zarazne i parazitarne bolesti"}) {
		t.Errorf("first entry = %+v", got)
	}
	var l72 terminology.MKB10Entry
	for _, e := range entries {
		if e.Diagnosis.Code == "L72" {
			l72 = e
		}
	}
	want := terminology.MKB10Entry{
		Folded: []string{"cystes folliculares cutis et subcutis", "ciste korena dlake koze i potkoznog tkiva", "aterom"},
		Diagnosis: terminology.MKB10Diagnosis{
			Code: "L72", Source: src.Source, Level: 3,
			Chapter: terminology.MKB10Chapter{Number: 12, Name: "Bolesti kože i bolesti potkožnog tkiva"},
			Labels: []terminology.MKB10Label{
				{Language: "la", Label: "Cystes folliculares cutis et subcutis", Status: "reviewed", Preferred: true},
				{Language: "sr-Latn", Label: "Ciste korena dlake kože i potkožnog tkiva", Status: "reviewed", Preferred: true},
				{Language: "bs", Label: "Aterom", Status: "draft"},
			},
		},
	}
	if !reflect.DeepEqual(l72, want) {
		t.Errorf("L72 = %+v\nwant %+v", l72, want)
	}
	chapters, err := repo.MKB10Chapters(t.Context())
	if err != nil || len(chapters) != 22 || chapters[21].Number != 22 {
		t.Errorf("MKB10Chapters = %+v, %v; want the 22", chapters, err)
	}
	if got, err := repo.FoldText(t.Context(), "Šećerna BOLEST"); err != nil || got != "secerna bolest" {
		t.Errorf("FoldText = %q, %v", got, err)
	}
}

// clinicRole is a synthetic clinic with a practitioner role; it returns the clinic and the role.
func clinicRole(t *testing.T, owner *pgxpool.Pool) (string, string) {
	t.Helper()
	var org, role string
	err := owner.QueryRow(t.Context(), `WITH o AS (INSERT INTO organization (name) VALUES ('Synthetic clinic') RETURNING id),
		p AS (INSERT INTO practitioner (organization_id, given_name, family_name) SELECT id, 'Cy', 'Example' FROM o RETURNING id, organization_id),
		r AS (INSERT INTO practitioner_role (organization_id, practitioner_id) SELECT organization_id, id FROM p RETURNING id, organization_id)
		SELECT organization_id::text, id::text FROM r`).Scan(&org, &role)
	if err != nil {
		t.Fatal(err)
	}
	return org, role
}

func TestDiagnosisFavourites_AreAddedOnceRemovedAndKeptToTheClinic(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	if _, err := owner.Exec(t.Context(), `INSERT INTO mkb10_code (code, position, chapter, level, parent_code, source, licence) VALUES
		('K35', 1, 11, 3, NULL, 's', 'l'), ('L72', 2, 12, 3, NULL, 's', 'l'), ('L72.0', 3, 12, 4, 'L72', 's', 'l')`); err != nil {
		t.Fatal(err)
	}
	org, role := clinicRole(t, owner)
	other, otherRole := clinicRole(t, owner)
	repo := terminology.NewPostgresDiagnosisRepository(app)
	tx := postgres.NewTransactor(app)
	in := func(org string, fn func(ctx context.Context) error) error {
		return tx.WithTx(t.Context(), func(ctx context.Context) error {
			if err := repo.SetClinic(ctx, org); err != nil {
				return err
			}
			return fn(ctx)
		})
	}
	favourites := func(org, role string) []string {
		var out []string
		if err := in(org, func(ctx context.Context) (err error) { out, err = repo.Favourites(ctx, role); return err }); err != nil {
			t.Fatal(err)
		}
		return out
	}

	for _, code := range []string{"K35", "L72.0", "K35"} {
		if err := in(org, func(ctx context.Context) error { return repo.AddFavourite(ctx, org, role, code) }); err != nil {
			t.Fatalf("AddFavourite(%s): %v", code, err)
		}
	}
	if got := favourites(org, role); len(got) != 2 || !reflect.DeepEqual(got, []string{"L72.0", "K35"}) && !reflect.DeepEqual(got, []string{"K35", "L72.0"}) {
		t.Fatalf("favourites = %v; want K35 and L72.0 once each", got)
	}
	if got := favourites(other, role); len(got) != 0 {
		t.Fatalf("another clinic's scope sees %v; want none", got)
	}
	if err := in(other, func(ctx context.Context) error { return repo.AddFavourite(ctx, org, role, "L72") }); err == nil {
		t.Fatal("a favourite written for another clinic than the scope's was accepted")
	}
	err := in(org, func(ctx context.Context) error { return repo.AddFavourite(ctx, org, role, "X99") })
	if !errors.Is(err, terminology.ErrMKB10CodeNotFound) {
		t.Fatalf("AddFavourite(X99) = %v; want ErrMKB10CodeNotFound", err)
	}
	if err := in(org, func(ctx context.Context) error { return repo.RemoveFavourite(ctx, role, "K35") }); err != nil {
		t.Fatal(err)
	}
	if err := in(org, func(ctx context.Context) error { return repo.RemoveFavourite(ctx, role, "K35") }); err != nil {
		t.Fatalf("removing one not there: %v", err)
	}
	if got := favourites(org, role); !reflect.DeepEqual(got, []string{"L72.0"}) {
		t.Fatalf("after the removal = %v; want [L72.0]", got)
	}
	if got := favourites(other, otherRole); len(got) != 0 {
		t.Fatalf("the other role's favourites = %v; want none", got)
	}
	if err := in(org, func(ctx context.Context) error { return repo.RemoveFavourite(ctx, "not-a-uuid", "K35") }); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.Favourites(t.Context(), "not-a-uuid"); err != nil || len(got) != 0 {
		t.Fatalf("Favourites(not-a-uuid) = %v, %v; want none", got, err)
	}
}
