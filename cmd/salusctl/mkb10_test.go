package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Shmeeshmee/salus/internal/terminology"
	"github.com/Shmeeshmee/salus/pkg/postgres"
)

const mkb10List = `position,chapter,chapter_name,level,code,name_sr,name_la
1,10,Bolesti sistema za disanje,3,J18,Placeholder J18,Placeholder la
2,12,Bolesti kože i bolesti potkožnog tkiva,3,L72,Placeholder L72,
3,12,Bolesti kože i bolesti potkožnog tkiva,4,L72.1,Placeholder L72.1,
`

func mkb10Importer(t *testing.T) (*terminology.MKB10Importer, func(q string, args ...any) int) {
	t.Helper()
	db, count := ownerDB(t)
	return terminology.NewMKB10Importer(terminology.NewPostgresMKB10CurationRepository(db), postgres.NewTransactor(db)), count
}

func TestMKB10Import_ImportsTheListAndItsSynonymsAgainWithoutChange(t *testing.T) {
	imp, count := mkb10Importer(t)
	list := writeFile(t, "mkb10.csv", mkb10List)
	args := []string{"import", "-source", "Placeholder source", "-licence", "Placeholder licence", list}
	var out bytes.Buffer

	if err := mkb10Command(t.Context(), imp, args, &out); err != nil {
		t.Fatalf("import: %v", err)
	}
	if want := "chapters renamed 0; codes created 3, updated 0, unchanged 0; names written 4, removed 0\n"; out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := mkb10Command(t.Context(), imp, args, &out); err != nil || !strings.Contains(out.String(), "codes created 0, updated 0, unchanged 3; names written 0") {
		t.Errorf("import again: %v, %q; want nothing changed", err, out.String())
	}
	if n := count(`SELECT count(*) FROM mkb10_code WHERE source = 'Placeholder source' AND licence = 'Placeholder licence'`); n != 3 {
		t.Errorf("%d codes with their source and licence, want 3", n)
	}

	out.Reset()
	synonyms := writeFile(t, "synonyms.csv", "code,language,label,status\nL72,bs,Aterom,draft\nK99,bs,Placeholder,draft\n")
	err := mkb10Command(t.Context(), imp, []string{"import-synonyms", synonyms}, &out)
	if err == nil || !strings.Contains(err.Error(), "rows refused: 1") {
		t.Errorf("import-synonyms = %v, want the refused row", err)
	}
	if want := "created 1, updated 0, unchanged 0, refused 1\nline 3: code: not in the list\n"; out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
}

func TestMKB10Import_RefusesAMissingSourceOrAMalformedCode(t *testing.T) {
	imp, count := mkb10Importer(t)
	list := writeFile(t, "mkb10.csv", mkb10List)
	for _, args := range [][]string{
		{"import", "-licence", "Placeholder licence", list},
		{"import", "-source", "Placeholder source", list},
		{"import", "-source", " ", "-licence", "Placeholder licence", list},
	} {
		if err := mkb10Command(t.Context(), imp, args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "-source and -licence are required") {
			t.Errorf("mkb10 %v = %v, want the source and licence asked for", args, err)
		}
	}

	malformed := writeFile(t, "mkb10.csv", strings.Replace(mkb10List, "L72.1", "L721", 1))
	var out bytes.Buffer
	err := mkb10Command(t.Context(), imp, []string{"import", "-source", "S", "-licence", "L", malformed}, &out)
	if err == nil || !strings.Contains(err.Error(), "nothing is written") || out.String() != "line 4: code\n" {
		t.Errorf("malformed code: %v, %q; want line 4 refused", err, out.String())
	}
	broken := writeFile(t, "mkb10.csv", strings.Replace(mkb10List, "3,12", "x,12", 1))
	out.Reset()
	if err := mkb10Command(t.Context(), imp, []string{"import", "-source", "S", "-licence", "L", broken}, &out); err == nil || out.String() != "line 4: position\n" {
		t.Errorf("a position that is no number: %v, %q", err, out.String())
	}
	if n := count(`SELECT count(*) FROM mkb10_code`); n != 0 {
		t.Errorf("%d codes written from refused files, want 0", n)
	}

	for _, args := range [][]string{nil, {"export"}, {"import-synonyms"}, {"import", list}, {"import", "-source", "S", "-licence", "L", "/nonexistent/mkb10.csv"}} {
		if err := mkb10Command(t.Context(), imp, args, &bytes.Buffer{}); err == nil {
			t.Errorf("mkb10 %v = nil, want an error", args)
		}
	}
}
