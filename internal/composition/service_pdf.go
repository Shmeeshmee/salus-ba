package composition

import (
	"strings"

	"github.com/Shmeeshmee/salus/pkg/pdfdoc"
)

// suspected is the marker of a suspected (provisional) diagnosis, by the languages a template may be written in
// (knownLanguage); English for any other.
var suspected = map[string]string{
	"bs": "sumnja", "hr": "sumnja", "sr-Latn": "sumnja", "sr-Cyrl": "сумња", "en": "suspected",
	"de": "Verdacht", "tr": "şüpheli", "it": "sospetto", "fr": "suspicion",
}

// document is the signed draft as the PDF shows it: its title, when it was signed (UTC), and each filled field
// under its label (in the draft's language), a list as its items and the diagnoses as diagnosisLines. A missing
// field is left out: a required one cannot be missing once signed.
func document(d Draft) pdfdoc.Document {
	doc := pdfdoc.Document{Created: d.SignedAt, Title: d.Title, Meta: []string{d.SignedAt.UTC().Format("2006-01-02 15:04") + " UTC"}}
	for _, f := range d.Fields {
		if f.Missing {
			continue
		}
		sec := pdfdoc.Section{Heading: f.Label}
		switch f.Type {
		case FieldList:
			sec.Items = strings.Split(f.Value, "\n")
		case FieldDiagnoses:
			sec.Items = diagnosisLines(f.Diagnoses, d.Language)
		default:
			sec.Paragraphs = []string{f.Value}
		}
		doc.Sections = append(doc.Sections, sec)
	}
	return doc
}

// diagnosisLines are a diagnoses field's diagnoses as the PDF and the narrative show them in the language lang, one
// line each, in their order (the main one first): the code and the name (an uncoded one its text alone), the detail
// after a dash, and the marker of a suspected one in parentheses.
func diagnosisLines(ds []Diagnosis, lang string) []string {
	marker, ok := suspected[lang]
	if !ok {
		marker = suspected["en"]
	}
	out := make([]string, len(ds))
	for i, dg := range ds {
		line := strings.TrimSpace(dg.Code + " " + dg.Text)
		if dg.Detail != "" {
			line += " — " + dg.Detail
		}
		if dg.Provisional {
			line += " (" + marker + ")"
		}
		out[i] = line
	}
	return out
}
