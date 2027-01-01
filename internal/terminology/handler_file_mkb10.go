package terminology

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

// mkb10Header and synonymsHeader are the columns of the MKB-10 list and of its synonyms' file (assets/mkb10/).
var (
	mkb10Header    = []string{"position", "chapter", "chapter_name", "level", "code", "name_sr", "name_la"}
	synonymsHeader = []string{"code", "language", "label", "status"}
)

// DecodeMKB10 reads the MKB-10 list (assets/mkb10/mkb10.csv): its header, then a row per line. A row with another
// number of columns or a number that is not one is refused; a file that is not CSV or has another header is an
// error. The values are checked by the import.
func DecodeMKB10(r io.Reader) ([]MKB10Row, []RowError, error) {
	var rows []MKB10Row
	var refused []RowError
	err := readCSV(r, mkb10Header, func(line int, rec []string) {
		position, perr := strconv.Atoi(rec[0])
		chapter, cerr := strconv.ParseInt(rec[1], 10, 16)
		level, lerr := strconv.ParseInt(rec[3], 10, 16)
		switch {
		case perr != nil:
			refused = append(refused, RowError{Line: line, Reason: "position"})
		case cerr != nil:
			refused = append(refused, RowError{Line: line, Reason: "chapter"})
		case lerr != nil:
			refused = append(refused, RowError{Line: line, Reason: "level"})
		default:
			rows = append(rows, MKB10Row{
				Line: line, Position: position, Chapter: int16(chapter), ChapterName: rec[2], Level: int16(level),
				Code: rec[4], NameSR: rec[5], NameLA: rec[6],
			})
		}
	}, &refused)
	if err != nil {
		return nil, nil, fmt.Errorf("terminology: reading the MKB-10 list: %w", err)
	}
	return rows, refused, nil
}

// DecodeMKB10Synonyms reads the synonyms' file (assets/mkb10/synonyms.csv): its header, then a row per line. A row
// with another number of columns is refused; a file that is not CSV or has another header is an error.
func DecodeMKB10Synonyms(r io.Reader) ([]MKB10SynonymRow, []RowError, error) {
	var rows []MKB10SynonymRow
	var refused []RowError
	err := readCSV(r, synonymsHeader, func(line int, rec []string) {
		rows = append(rows, MKB10SynonymRow{Line: line, Code: rec[0], Language: rec[1], Label: rec[2], Status: rec[3]})
	}, &refused)
	if err != nil {
		return nil, nil, fmt.Errorf("terminology: reading the MKB-10 synonyms: %w", err)
	}
	return rows, refused, nil
}

// errHeader is a file whose first line is not the header it must have.
var errHeader = errors.New("the header is not the expected one")

// readCSV checks the header of r and calls row with each later record of its length and the line it starts on; a
// record of another length is added to refused.
func readCSV(r io.Reader, header []string, row func(line int, rec []string), refused *[]RowError) error {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	first, err := cr.Read()
	if err != nil {
		return err
	}
	if !slices.Equal(first, header) {
		return errHeader
	}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		line, _ := cr.FieldPos(0)
		if len(rec) != len(header) {
			*refused = append(*refused, RowError{Line: line, Reason: "columns"})
			continue
		}
		row(line, rec)
	}
}
