package terminology

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// MKB10Source is where an MKB-10 list comes from and the terms it is used on, stored with every code
// (assets/mkb10/README.md, ADR 0017).
type MKB10Source struct {
	Source  string
	Licence string
}

// MKB10Row is one line of the MKB-10 list (assets/mkb10/mkb10.csv), every column of the source, and the line it is on.
type MKB10Row struct {
	ChapterName string
	Code        string
	NameSR      string
	NameLA      string // empty when the source has no Latin name
	Position    int
	Line        int
	Chapter     int16
	Level       int16
}

// MKB10SynonymRow is one line of the synonyms' file (assets/mkb10/synonyms.csv): an everyday name of a code in a
// language, draft until a doctor reviews it, and the line it is on.
type MKB10SynonymRow struct {
	Code     string
	Language string
	Label    string
	Status   string
	Line     int
}

// MKB10Report is what an import of the list did: chapters renamed, codes created, updated and left as they were,
// the source's names written and removed. Refused lists the rows refused; when there are any, nothing was written.
type MKB10Report struct {
	Refused         []RowError
	ChaptersRenamed int
	CodesCreated    int
	CodesUpdated    int
	CodesUnchanged  int
	NamesWritten    int
	NamesRemoved    int
}

// mkb10Code is the form of an MKB-10 code: three places, or four with the dot (mkb10_code's check).
var mkb10Code = regexp.MustCompile(`^[A-Z][0-9]{2}(\.[0-9A-Z])?$`)

// The bounds of the list: the chapters, the positions (below the range ParkMKB10Positions moves codes to) and the
// length of a source's or a licence's text.
const (
	mkb10Chapters    = 22
	mkb10MaxPosition = 999999
	maxMKB10Source   = 500
)

// MKB10Importer imports the MKB-10 list and its synonyms: salusctl's, on the owner's connection; the app never
// builds one. Not audited: the list is reference data without personal data.
type MKB10Importer struct {
	repo MKB10CurationRepository
	tx   Transactor
}

// NewMKB10Importer returns the MKB10Importer on repo.
func NewMKB10Importer(repo MKB10CurationRepository, tx Transactor) *MKB10Importer {
	return &MKB10Importer{repo: repo, tx: tx}
}

// ImportList writes the list rows, all or nothing: ErrMKB10Source without a source or a licence; with any row
// refused (a column out of its form, a code repeated, a four-place code whose three-place code is not on an earlier
// line of its chapter, positions not ascending, a chapter named two ways), the report lists them and nothing is
// written. Otherwise the rows are written in one transaction; running it again with the same file changes nothing.
func (m *MKB10Importer) ImportList(ctx context.Context, src MKB10Source, rows []MKB10Row) (MKB10Report, error) {
	src.Source, src.Licence = strings.TrimSpace(src.Source), strings.TrimSpace(src.Licence)
	if !validSourceText(src.Source) || !validSourceText(src.Licence) {
		return MKB10Report{}, ErrMKB10Source
	}
	chapters, refused := checkMKB10Rows(rows)
	if len(refused) > 0 {
		return MKB10Report{Refused: refused}, nil
	}
	var report MKB10Report
	err := m.tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		report, err = m.repo.PutMKB10List(ctx, src, chapters, rows)
		return err
	})
	if err != nil {
		return MKB10Report{}, fmt.Errorf("terminology: MKB-10 import: %w", err)
	}
	return report, nil
}

// ImportSynonyms writes the synonyms, each row on its own: a row with a malformed code, a language that is no term
// language, a label out of its form or a status other than draft or reviewed is refused, as is a row naming a code
// that is not in the list; the rest are applied. A label that is a source's name is left as it is. A database error
// stops the import; running it again is safe.
func (m *MKB10Importer) ImportSynonyms(ctx context.Context, rows []MKB10SynonymRow) (ImportReport, error) {
	var report ImportReport
	for _, r := range rows {
		if reason := synonymRefusal(r); reason != "" {
			report.Refused = append(report.Refused, RowError{Line: r.Line, Reason: reason})
			continue
		}
		created, updated, err := m.repo.PutMKB10Synonym(ctx, r)
		switch {
		case errors.Is(err, ErrMKB10CodeNotFound):
			report.Refused = append(report.Refused, RowError{Line: r.Line, Reason: "code: not in the list"})
		case err != nil:
			return report, fmt.Errorf("terminology: MKB-10 synonyms, line %d: %w", r.Line, err)
		case created:
			report.Created++
		case updated:
			report.Updated++
		default:
			report.Unchanged++
		}
	}
	return report, nil
}

// synonymRefusal is why r is refused, naming its column, or "".
func synonymRefusal(r MKB10SynonymRow) string {
	switch {
	case !mkb10Code.MatchString(r.Code):
		return "code"
	case !slices.Contains(languages, r.Language):
		return "language"
	case !validMKB10Name(r.Label):
		return "label"
	case r.Status != MKB10LabelDraft && r.Status != MKB10LabelReviewed:
		return "status"
	}
	return ""
}

// checkMKB10Rows returns the chapters the rows name, in their order, and the rows refused.
func checkMKB10Rows(rows []MKB10Row) ([]MKB10Chapter, []RowError) {
	var chapters []MKB10Chapter
	var refused []RowError
	names := map[int16]string{}
	chapterOf := map[string]int16{} // the codes on earlier lines
	last := 0
	for _, r := range rows {
		reason := mkb10Refusal(r, last, names, chapterOf)
		if reason != "" {
			refused = append(refused, RowError{Line: r.Line, Reason: reason})
			continue
		}
		last = r.Position
		chapterOf[r.Code] = r.Chapter
		if _, ok := names[r.Chapter]; !ok {
			names[r.Chapter] = r.ChapterName
			chapters = append(chapters, MKB10Chapter{Number: r.Chapter, Name: r.ChapterName})
		}
	}
	return chapters, refused
}

// mkb10Refusal is why r is refused, naming its column, or "": last is the position of the row before, names the
// chapters' names so far and chapterOf the chapter of each code so far.
func mkb10Refusal(r MKB10Row, last int, names map[int16]string, chapterOf map[string]int16) string {
	switch {
	case r.Position <= last || r.Position > mkb10MaxPosition:
		return "position"
	case r.Chapter < 1 || r.Chapter > mkb10Chapters:
		return "chapter"
	case !validMKB10Name(r.ChapterName) || names[r.Chapter] != "" && names[r.Chapter] != r.ChapterName:
		return "chapter_name"
	case !mkb10Code.MatchString(r.Code):
		return "code"
	case chapterOf[r.Code] != 0:
		return "code: repeated"
	case r.Level != MKB10Level3 && r.Level != MKB10Level4 || (r.Level == MKB10Level4) != (len(r.Code) == 5):
		return "level"
	case r.Level == MKB10Level4 && chapterOf[r.Code[:3]] != r.Chapter:
		return "code: no three-place code before it in its chapter"
	case !validMKB10Name(r.NameSR):
		return "name_sr"
	case r.NameLA != "" && !validMKB10Name(r.NameLA):
		return "name_la"
	}
	return ""
}

// validMKB10Name reports whether s can be a label or a chapter's name: trimmed, 1 to 300 characters of valid UTF-8
// with no NUL, and not the source's "#" that stands for no name.
func validMKB10Name(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && utf8.ValidString(s) && utf8.RuneCountInString(s) <= maxLabel &&
		!strings.HasPrefix(s, "#") && !strings.ContainsRune(s, 0)
}

// validSourceText reports whether s can be a code's source or licence.
func validSourceText(s string) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= maxMKB10Source && !strings.ContainsRune(s, 0)
}
