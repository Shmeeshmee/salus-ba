package terminology_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/Shmeeshmee/salus/internal/terminology"
	"github.com/Shmeeshmee/salus/pkg/postgres"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// mkb10DB returns the importer on the owner's connection to a fresh database, and a count query on it.
func mkb10DB(t *testing.T) (*terminology.MKB10Importer, func(q string, args ...any) int) {
	t.Helper()
	db := pgtest.NewDatabase(t)
	return terminology.NewMKB10Importer(terminology.NewPostgresMKB10CurationRepository(db), postgres.NewTransactor(db)),
		func(q string, args ...any) int {
			t.Helper()
			var n int
			if err := db.QueryRow(t.Context(), q, args...).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
}

func decodeFile[R any](t *testing.T, path string, decode func(f *os.File) ([]R, []terminology.RowError, error)) []R {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	rows, refused, err := decode(f)
	if err != nil || len(refused) != 0 {
		t.Fatalf("decode %s: %v, refused %+v", path, err, refused)
	}
	return rows
}

// The whole list imported twice: every code with every column, its Serbian name and its Latin one where the source
// has one, the same after the second run, which changes nothing; then the synonyms' file, twice.
func TestImportMKB10_TheWholeListTwiceGivesTheSameResult(t *testing.T) {
	t.Parallel()
	imp, count := mkb10DB(t)
	rows := decodeFile(t, "../../assets/mkb10/mkb10.csv", func(f *os.File) ([]terminology.MKB10Row, []terminology.RowError, error) {
		return terminology.DecodeMKB10(f)
	})

	report, err := imp.ImportList(t.Context(), src, rows)
	want := terminology.MKB10Report{CodesCreated: 14291, NamesWritten: 14291 + 9825}
	if err != nil || !reflect.DeepEqual(report, want) {
		t.Fatalf("first import = %+v, %v; want %+v", report, err, want)
	}
	assertWholeList(t, count, rows)

	report, err = imp.ImportList(t.Context(), src, rows)
	if want := (terminology.MKB10Report{CodesUnchanged: 14291}); err != nil || !reflect.DeepEqual(report, want) {
		t.Fatalf("second import = %+v, %v; want %+v", report, err, want)
	}
	assertWholeList(t, count, rows)

	synonyms := decodeFile(t, "../../assets/mkb10/synonyms.csv", func(f *os.File) ([]terminology.MKB10SynonymRow, []terminology.RowError, error) {
		return terminology.DecodeMKB10Synonyms(f)
	})
	for i, wantReport := range []terminology.ImportReport{{Created: len(synonyms)}, {Unchanged: len(synonyms)}} {
		if got, err := imp.ImportSynonyms(t.Context(), synonyms); err != nil || !reflect.DeepEqual(got, wantReport) {
			t.Errorf("synonyms import %d = %+v, %v; want %+v", i+1, got, err, wantReport)
		}
	}
	for _, s := range [][2]string{{"L72", "Aterom"}, {"J18", "Upala pluća"}, {"I10", "Visok pritisak"}} {
		if n := count(`SELECT count(*) FROM mkb10_label WHERE code = $1 AND language = 'bs' AND label = $2 AND NOT preferred AND status = 'draft'`, s[0], s[1]); n != 1 {
			t.Errorf("synonym %s of %s: %d draft rows, want 1", s[1], s[0], n)
		}
	}
	if n := count(`SELECT count(*) FROM mkb10_label WHERE status = 'draft'`); n != len(synonyms) {
		t.Errorf("%d draft labels, want %d", n, len(synonyms))
	}
}

// assertWholeList checks the database against Batut's list of rows.
func assertWholeList(t *testing.T, count func(q string, args ...any) int, rows []terminology.MKB10Row) {
	t.Helper()
	positions, chapters, levels, codes := make([]int32, len(rows)), make([]int16, len(rows)), make([]int16, len(rows)), make([]string, len(rows))
	namesSR, namesLA, chapterNames := make([]string, len(rows)), make([]string, len(rows)), make([]string, len(rows))
	for i, r := range rows {
		positions[i], chapters[i], levels[i], codes[i] = int32(r.Position), r.Chapter, r.Level, r.Code
		namesSR[i], namesLA[i], chapterNames[i] = r.NameSR, r.NameLA, r.ChapterName
	}
	checks := []struct {
		name  string
		query string
		args  []any
		want  int
	}{
		{"chapters", `SELECT count(*) FROM mkb10_chapter`, nil, 22},
		{"codes", `SELECT count(*) FROM mkb10_code`, nil, 14291},
		{"codes with every column of their row", `SELECT count(*) FROM mkb10_code c
			JOIN unnest($1::text[], $2::int[], $3::smallint[], $4::smallint[], $5::text[]) AS n (code, position, chapter, level, chapter_name)
				ON n.code = c.code AND n.position = c.position AND n.chapter = c.chapter AND n.level = c.level
			JOIN mkb10_chapter ch ON ch.number = c.chapter AND ch.name = n.chapter_name
			WHERE c.source = $6 AND c.licence = $7`, []any{codes, positions, chapters, levels, chapterNames, src.Source, src.Licence}, 14291},
		{"Serbian names", `SELECT count(*) FROM mkb10_label l JOIN unnest($1::text[], $2::text[]) AS n (code, name) ON n.code = l.code AND n.name = l.label
			WHERE l.language = 'sr-Latn' AND l.preferred AND l.status = 'reviewed'`, []any{codes, namesSR}, 14291},
		{"Latin names", `SELECT count(*) FROM mkb10_label l JOIN unnest($1::text[], $2::text[]) AS n (code, name) ON n.code = l.code AND n.name = l.label
			WHERE l.language = 'la' AND l.preferred AND l.status = 'reviewed'`, []any{codes, namesLA}, 9825},
		{"labels", `SELECT count(*) FROM mkb10_label WHERE status = 'reviewed'`, nil, 14291 + 9825},
		{"empty or # labels", `SELECT count(*) FROM mkb10_label WHERE btrim(label) = '' OR label LIKE '#%'`, nil, 0},
		{"level 4 codes with their parent", `SELECT count(*) FROM mkb10_code c JOIN mkb10_code p ON p.code = c.parent_code
			WHERE c.level = 4 AND p.level = 3 AND c.parent_code = left(c.code, 3) AND p.chapter = c.chapter`, nil,
			count(`SELECT count(*) FROM mkb10_code WHERE level = 4`)},
		{"level 3 codes with a parent", `SELECT count(*) FROM mkb10_code WHERE level = 3 AND parent_code IS NOT NULL`, nil, 0},
	}
	for _, c := range checks {
		if n := count(c.query, c.args...); n != c.want {
			t.Errorf("%s: %d, want %d", c.name, n, c.want)
		}
	}
}

// A new edition: a name changed, a Latin name dropped, a synonym that became the name, positions swapped and a new
// source; the codes stay (a favourite may name one), the synonyms too.
func TestImportMKB10_ANewEditionUpdatesTheCodesAndTheirNames(t *testing.T) {
	t.Parallel()
	imp, count := mkb10DB(t)
	if _, err := imp.ImportList(t.Context(), src, list()); err != nil {
		t.Fatal(err)
	}
	synonyms := []terminology.MKB10SynonymRow{
		{Line: 2, Code: "A00", Language: "sr-Latn", Label: "Placeholder new A00", Status: "draft"},
		{Line: 3, Code: "C00", Language: "bs", Label: "Placeholder synonym", Status: "draft"},
		{Line: 4, Code: "A00", Language: "sr-Latn", Label: "Placeholder A00", Status: "draft"},
		{Line: 5, Code: "Z99.9", Language: "bs", Label: "Placeholder", Status: "draft"},
	}
	report, err := imp.ImportSynonyms(t.Context(), synonyms)
	want := terminology.ImportReport{Created: 2, Unchanged: 1, Refused: []terminology.RowError{{Line: 5, Reason: "code: not in the list"}}}
	if err != nil || !reflect.DeepEqual(report, want) {
		t.Fatalf("synonyms = %+v, %v; want %+v (a source's name left as it is)", report, err, want)
	}

	rows := list()
	rows[0].NameSR, rows[0].NameLA = "Placeholder new A00", ""
	rows[1].Position, rows[2].Position = 3, 2
	rows[1], rows[2] = rows[2], rows[1]
	rows[1].Chapter, rows[1].ChapterName = 1, "Chapter one" // C00 moves into chapter one to keep positions ascending
	edition := terminology.MKB10Source{Source: "Placeholder source 2", Licence: src.Licence}
	report2, err := imp.ImportList(t.Context(), edition, rows)

	want2 := terminology.MKB10Report{CodesUpdated: 3, NamesRemoved: 2, NamesWritten: 1}
	if err != nil || !reflect.DeepEqual(report2, want2) {
		t.Fatalf("new edition = %+v, %v; want %+v", report2, err, want2)
	}
	for _, c := range []struct {
		query string
		want  int
	}{
		{`SELECT count(*) FROM mkb10_code WHERE source = 'Placeholder source 2'`, 3},
		{`SELECT count(*) FROM mkb10_code WHERE (code, position, chapter) IN (('A00', 1, 1), ('C00', 2, 1), ('A00.1', 3, 1))`, 3},
		{`SELECT count(*) FROM mkb10_label WHERE code = 'A00' AND language = 'sr-Latn' AND label = 'Placeholder new A00' AND preferred AND status = 'reviewed'`, 1},
		{`SELECT count(*) FROM mkb10_label WHERE code = 'A00' AND language IN ('sr-Latn', 'la')`, 1},
		{`SELECT count(*) FROM mkb10_label WHERE code = 'C00' AND label = 'Placeholder synonym' AND status = 'draft'`, 1},
	} {
		if n := count(c.query); n != c.want {
			t.Errorf("%s: %d, want %d", c.query, n, c.want)
		}
	}
}
