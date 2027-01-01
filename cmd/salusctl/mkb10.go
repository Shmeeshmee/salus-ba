package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Shmeeshmee/salus/internal/terminology"
)

const mkb10Usage = "usage: salusctl mkb10 import -source <source> -licence <licence> <mkb10.csv> | mkb10 import-synonyms <synonyms.csv>"

// mkb10Command runs `salusctl mkb10 import|import-synonyms`: Batut's MKB-10 list (assets/mkb10/mkb10.csv) with its
// source and licence, all or nothing, and the everyday names of its codes (assets/mkb10/synonyms.csv). Both are safe
// to run again. Not audited: the list is reference data with no personal data.
func mkb10Command(ctx context.Context, imp *terminology.MKB10Importer, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(mkb10Usage)
	}
	switch args[0] {
	case "import":
		return importMKB10(ctx, imp, args[1:], stdout)
	case "import-synonyms":
		if len(args) != 2 {
			return errors.New(mkb10Usage)
		}
		return importFile(ctx, args, "import-synonyms", terminology.DecodeMKB10Synonyms, imp.ImportSynonyms, stdout)
	default:
		return fmt.Errorf("unknown command %q; %s", args[0], mkb10Usage)
	}
}

// importMKB10 imports the list and prints what it did, or the refused rows, which stop the whole import.
func importMKB10(ctx context.Context, imp *terminology.MKB10Importer, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("mkb10 import", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	source := flags.String("source", "", "where the list comes from, stored with every code")
	licence := flags.String("licence", "", "the terms the list is used on, stored with every code")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		return errors.New(mkb10Usage)
	}
	if strings.TrimSpace(*source) == "" || strings.TrimSpace(*licence) == "" {
		return fmt.Errorf("mkb10 import: -source and -licence are required; %s", mkb10Usage)
	}
	f, err := os.Open(flags.Arg(0))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	rows, refused, err := terminology.DecodeMKB10(f)
	if err != nil {
		return err
	}
	report := terminology.MKB10Report{Refused: refused}
	if len(refused) == 0 {
		if report, err = imp.ImportList(ctx, terminology.MKB10Source{Source: *source, Licence: *licence}, rows); err != nil {
			return err
		}
	}
	if len(report.Refused) > 0 {
		var b strings.Builder
		for _, e := range report.Refused {
			fmt.Fprintf(&b, "line %d: %s\n", e.Line, e.Reason)
		}
		if _, err := io.WriteString(stdout, b.String()); err != nil {
			return err
		}
		return fmt.Errorf("mkb10 import: rows refused: %d; nothing is written", len(report.Refused))
	}
	_, err = fmt.Fprintf(stdout, "chapters renamed %d; codes created %d, updated %d, unchanged %d; names written %d, removed %d\n",
		report.ChaptersRenamed, report.CodesCreated, report.CodesUpdated, report.CodesUnchanged, report.NamesWritten, report.NamesRemoved)
	return err
}
