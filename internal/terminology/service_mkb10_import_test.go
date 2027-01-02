package terminology_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Shmeeshmee/salus/internal/terminology"
)

// fakeMKB10 records what the importer writes; codes are the codes the list holds, for the synonyms.
type fakeMKB10 struct {
	codes    map[string]bool
	synonyms map[string]string // code, language and label to status
	err      error
	source   terminology.MKB10Source
	lists    [][]terminology.MKB10Row
	chapters [][]terminology.MKB10Chapter
	inTx     bool
}

func (f *fakeMKB10) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.inTx = true
	defer func() { f.inTx = false }()
	return fn(ctx)
}

func (f *fakeMKB10) PutMKB10List(_ context.Context, src terminology.MKB10Source, chapters []terminology.MKB10Chapter, rows []terminology.MKB10Row) (terminology.MKB10Report, error) {
	if !f.inTx {
		return terminology.MKB10Report{}, errors.New("not in a transaction")
	}
	if f.err != nil {
		return terminology.MKB10Report{}, f.err
	}
	f.source = src
	f.lists, f.chapters = append(f.lists, rows), append(f.chapters, chapters)
	return terminology.MKB10Report{CodesCreated: len(rows)}, nil
}

func (f *fakeMKB10) PutMKB10Synonym(_ context.Context, s terminology.MKB10SynonymRow) (bool, bool, error) {
	if f.err != nil {
		return false, false, f.err
	}
	if !f.codes[s.Code] {
		return false, false, terminology.ErrMKB10CodeNotFound
	}
	key := s.Code + " " + s.Language + " " + s.Label
	old, found := f.synonyms[key]
	f.synonyms[key] = s.Status
	return !found, found && old != s.Status, nil
}

var src = terminology.MKB10Source{Source: "Placeholder source", Licence: "Placeholder licence"}

// list is a valid synthetic list: two chapters, a three-place code with a four-place child, and a code with no Latin name.
func list() []terminology.MKB10Row {
	return []terminology.MKB10Row{
		{Line: 2, Position: 1, Chapter: 1, ChapterName: "Chapter one", Level: 3, Code: "A00", NameSR: "Placeholder A00", NameLA: "Placeholder la"},
		{Line: 3, Position: 2, Chapter: 1, ChapterName: "Chapter one", Level: 4, Code: "A00.1", NameSR: "Placeholder A00.1"},
		{Line: 4, Position: 5, Chapter: 2, ChapterName: "Chapter two", Level: 3, Code: "C00", NameSR: "Placeholder C00"},
	}
}

func TestImportList_WritesTheRowsAndChaptersInOneTransaction(t *testing.T) {
	f := &fakeMKB10{}
	report, err := terminology.NewMKB10Importer(f, f).ImportList(t.Context(),
		terminology.MKB10Source{Source: " Placeholder source ", Licence: "Placeholder licence\n"}, list())

	if err != nil || report.CodesCreated != 3 || len(report.Refused) != 0 {
		t.Fatalf("ImportList = %+v, %v; want 3 codes written", report, err)
	}
	if f.source != src {
		t.Errorf("source = %+v, want it trimmed", f.source)
	}
	want := []terminology.MKB10Chapter{{Number: 1, Name: "Chapter one"}, {Number: 2, Name: "Chapter two"}}
	if !reflect.DeepEqual(f.chapters[0], want) || !reflect.DeepEqual(f.lists[0], list()) {
		t.Errorf("wrote %+v and %+v", f.chapters, f.lists)
	}
}

func TestImportList_RefusesAnImportWithoutItsSourceOrLicence(t *testing.T) {
	for _, s := range []terminology.MKB10Source{{Licence: "Placeholder"}, {Source: "Placeholder", Licence: "  "}, {}} {
		f := &fakeMKB10{}
		if _, err := terminology.NewMKB10Importer(f, f).ImportList(t.Context(), s, list()); !errors.Is(err, terminology.ErrMKB10Source) {
			t.Errorf("ImportList(%+v) = %v, want ErrMKB10Source", s, err)
		}
		if len(f.lists) != 0 {
			t.Errorf("ImportList(%+v) wrote the list", s)
		}
	}
}

func TestImportList_RefusesTheWholeFileForAMalformedRow(t *testing.T) {
	cases := []struct {
		edit   func(r *terminology.MKB10Row)
		name   string
		reason string
	}{
		{name: "a code without its dot", reason: "code", edit: func(r *terminology.MKB10Row) { r.Code, r.Level = "A001", 3 }},
		{name: "a lower-case code", reason: "code", edit: func(r *terminology.MKB10Row) { r.Code = "a00.1" }},
		{name: "a level that does not fit the code", reason: "level", edit: func(r *terminology.MKB10Row) { r.Level = 3 }},
		{name: "a level of 5", reason: "level", edit: func(r *terminology.MKB10Row) { r.Level = 5 }},
		{name: "a four-place code before its parent", reason: "code: no three-place code before it in its chapter", edit: func(r *terminology.MKB10Row) { r.Code = "B00.1" }},
		{name: "a repeated code", reason: "code: repeated", edit: func(r *terminology.MKB10Row) { r.Code, r.Level = "A00", 3 }},
		{name: "a position that goes back", reason: "position", edit: func(r *terminology.MKB10Row) { r.Position = 1 }},
		{name: "a chapter out of range", reason: "chapter", edit: func(r *terminology.MKB10Row) { r.Chapter = 23 }},
		{name: "a chapter named two ways", reason: "chapter_name", edit: func(r *terminology.MKB10Row) { r.ChapterName = "Chapter 1" }},
		{name: "an empty Serbian name", reason: "name_sr", edit: func(r *terminology.MKB10Row) { r.NameSR = "" }},
		{name: "the source's # for no Latin name", reason: "name_la", edit: func(r *terminology.MKB10Row) { r.NameLA = "#Placeholder" }},
		{name: "an untrimmed Latin name", reason: "name_la", edit: func(r *terminology.MKB10Row) { r.NameLA = "Placeholder " }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows := list()
			c.edit(&rows[1])
			f := &fakeMKB10{}
			report, err := terminology.NewMKB10Importer(f, f).ImportList(t.Context(), src, rows)
			want := []terminology.RowError{{Line: 3, Reason: c.reason}}
			if err != nil || !reflect.DeepEqual(report.Refused, want) {
				t.Errorf("ImportList = %+v, %v; want %+v refused", report, err, want)
			}
			if len(f.lists) != 0 {
				t.Error("a file with a refused row was written")
			}
		})
	}
}

func TestImportList_ReturnsADatabaseError(t *testing.T) {
	f := &fakeMKB10{err: errors.New("placeholder")}
	if _, err := terminology.NewMKB10Importer(f, f).ImportList(t.Context(), src, list()); err == nil {
		t.Error("ImportList = nil, want the error")
	}
}

func TestImportSynonyms_RefusesAnUnknownCodeAndAppliesTheRest(t *testing.T) {
	f := &fakeMKB10{codes: map[string]bool{"L72": true, "I10": true}, synonyms: map[string]string{}}
	imp := terminology.NewMKB10Importer(f, f)
	rows := []terminology.MKB10SynonymRow{
		{Line: 2, Code: "L72", Language: "bs", Label: "Aterom", Status: "draft"},
		{Line: 3, Code: "Q99.9", Language: "bs", Label: "Placeholder", Status: "draft"},
		{Line: 4, Code: "I10", Language: "bs", Label: "Visok pritisak", Status: "draft"},
		{Line: 5, Code: "I10", Language: "xx", Label: "Placeholder", Status: "draft"},
		{Line: 6, Code: "I 10", Language: "bs", Label: "Placeholder", Status: "draft"},
		{Line: 7, Code: "I10", Language: "bs", Label: "#Placeholder", Status: "draft"},
		{Line: 8, Code: "I10", Language: "bs", Label: "Placeholder", Status: "approved"},
	}

	report, err := imp.ImportSynonyms(t.Context(), rows)

	want := terminology.ImportReport{Created: 2, Refused: []terminology.RowError{
		{Line: 3, Reason: "code: not in the list"}, {Line: 5, Reason: "language"}, {Line: 6, Reason: "code"},
		{Line: 7, Reason: "label"}, {Line: 8, Reason: "status"},
	}}
	if err != nil || !reflect.DeepEqual(report, want) {
		t.Errorf("ImportSynonyms = %+v, %v;\nwant %+v", report, err, want)
	}

	rows[2].Status = terminology.MKB10LabelReviewed
	report, err = imp.ImportSynonyms(t.Context(), rows[:3])
	if err != nil || report.Created != 0 || report.Updated != 1 || report.Unchanged != 1 || len(report.Refused) != 1 {
		t.Errorf("ImportSynonyms again = %+v, %v; want one updated, one unchanged", report, err)
	}

	f.err = errors.New("placeholder")
	if _, err := imp.ImportSynonyms(t.Context(), rows[:1]); err == nil {
		t.Error("ImportSynonyms = nil, want the database error")
	}
}
