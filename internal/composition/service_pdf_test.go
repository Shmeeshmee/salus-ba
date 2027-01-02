package composition

// An internal test: the PDF's text is set as glyph ids of font subsets, so what it says is checked on the document
// it is rendered from, and the rendering itself (pages, letters) on pdfdoc.Render's bytes.

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/pkg/pdfdoc"
)

var signedAt = time.Date(2027, 1, 2, 9, 30, 0, 0, time.UTC)

// report is a signed visit report in the language, with the template's labels of it and the given fields filled
// (key to value); the diagnoses field holds ds.
func report(lang string, values map[string]string, ds []Diagnosis) Draft {
	c := visitReportContent()
	title, labels := c.Title, map[string]string{}
	for _, f := range c.Fields {
		labels[f.Key] = f.Label
	}
	for _, tr := range c.Translations {
		if tr.Language == lang {
			title = tr.Title
			for k, ft := range tr.Fields {
				labels[k] = ft.Label
			}
		}
	}
	d := Draft{Language: lang, Title: title, SignedAt: signedAt, Status: StatusFinal}
	for _, f := range c.Fields {
		df := DraftField{Type: f.Type, Label: labels[f.Key], Required: f.Required, Field: Field{Key: f.Key, Value: values[f.Key]}}
		switch {
		case f.Type == FieldDiagnoses:
			df.Diagnoses = ds
			df.Missing = len(ds) == 0
		case values[f.Key] == "":
			df.Missing = true
		}
		d.Fields = append(d.Fields, df)
	}
	return d
}

// pages is the number of pages of the PDF b.
func pages(b []byte) int { return bytes.Count(b, []byte("/Type /Page\n")) }

// render renders d's document, failing the test on an error.
func render(t *testing.T, d Draft) []byte {
	t.Helper()
	b, err := pdfdoc.Render(document(d))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatal("not a PDF")
	}
	return b
}

// A full report prints every field under its heading in the report's language, in the template's order, and the
// diagnoses as code, name, detail and the suspected marker, the main one first; an uncoded one shows its text.
func TestDocument_FullReport(t *testing.T) {
	t.Parallel()
	full := map[string]string{
		"anamnesis": "Kašalj tri dana.", "status": "Afebrilan.", "tests": "CRP 12", "therapy": "Mirovanje.",
		"follow_up": "Za sedam dana.", "note": "Placeholder napomena.",
	}
	ds := []Diagnosis{
		{Code: "J18.9", Text: "Pneumonija, nespecificirana", Detail: "lijevo bazalno", Provisional: true},
		{Code: "I10", Text: "Esencijalna hipertenzija"},
		{Text: "Umor", Detail: "dvije sedmice"},
	}
	got := document(report("bs", full, ds))
	want := pdfdoc.Document{
		Created: signedAt, Title: "Izvještaj o pregledu", Meta: []string{"2027-01-02 09:30 UTC"},
		Sections: []pdfdoc.Section{
			{Heading: "Anamneza", Paragraphs: []string{"Kašalj tri dana."}},
			{Heading: "Status", Paragraphs: []string{"Afebrilan."}},
			{Heading: "Nalazi", Paragraphs: []string{"CRP 12"}},
			{Heading: "Dijagnoze", Items: []string{
				"J18.9 Pneumonija, nespecificirana — lijevo bazalno (sumnja)",
				"I10 Esencijalna hipertenzija",
				"Umor — dvije sedmice",
			}},
			{Heading: "Terapija", Paragraphs: []string{"Mirovanje."}},
			{Heading: "Kontrola", Paragraphs: []string{"Za sedam dana."}},
			{Heading: "Napomena", Paragraphs: []string{"Placeholder napomena."}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("document =\n%+v\nwant\n%+v", got, want)
	}
	if b := render(t, report("bs", full, ds)); pages(b) != 1 {
		t.Errorf("%d pages, want 1", pages(b))
	}
}

// A minimal report prints its required fields and leaves the empty optional ones out, with no dash for them.
func TestDocument_MinimalReport(t *testing.T) {
	t.Parallel()
	d := report("sr-Latn", map[string]string{"anamnesis": "Glavobolja.", "status": "Uredan."}, []Diagnosis{{Code: "R51", Text: "Glavobolja"}})
	got := document(d).Sections
	want := []pdfdoc.Section{
		{Heading: "Anamneza", Paragraphs: []string{"Glavobolja."}},
		{Heading: "Status", Paragraphs: []string{"Uredan."}},
		{Heading: "Dijagnoze", Items: []string{"R51 Glavobolja"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sections =\n%+v\nwant\n%+v", got, want)
	}
	render(t, d)
}

// A report in Cyrillic script prints its Cyrillic headings and marker, and the fonts set every letter.
func TestDocument_Cyrillic(t *testing.T) {
	t.Parallel()
	d := report("sr-Cyrl", map[string]string{"anamnesis": "Кашаљ три дана.", "status": "Афебрилан.", "note": "Пример."},
		[]Diagnosis{{Code: "J18.9", Text: "Пнеумонија", Detail: "лијево", Provisional: true}, {Text: "Умор"}})
	doc := document(d)
	var headings []string
	for _, s := range doc.Sections {
		headings = append(headings, s.Heading)
	}
	if want := []string{"Анамнеза", "Статус", "Дијагнозе", "Напомена"}; !reflect.DeepEqual(headings, want) || doc.Title != "Извјештај о прегледу" {
		t.Errorf("title %q, headings %q, want %q", doc.Title, headings, want)
	}
	if want := []string{"J18.9 Пнеумонија — лијево (сумња)", "Умор"}; !reflect.DeepEqual(doc.Sections[2].Items, want) {
		t.Errorf("diagnoses %q, want %q", doc.Sections[2].Items, want)
	}
	if b := render(t, d); pages(b) != 1 {
		t.Errorf("%d pages, want 1", pages(b))
	}
}

// A long anamnesis runs over two pages, in both scripts.
func TestDocument_LongAnamnesisOverTwoPages(t *testing.T) {
	t.Parallel()
	for lang, sentence := range map[string]string{
		"bs":      "Pacijent navodi bol u grudima koji traje nekoliko dana i pojačava se pri naporu. ",
		"sr-Cyrl": "Пацијент наводи бол у грудима који траје неколико дана и појачава се при напору. ",
	} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			long := strings.Repeat(sentence, 80)
			d := report(lang, map[string]string{"anamnesis": long, "status": "—"}, []Diagnosis{{Code: "R07.4", Text: "Bol"}})
			if got := document(d).Sections[0].Paragraphs; len(got) != 1 || got[0] != long {
				t.Fatalf("anamnesis not printed whole")
			}
			if b := render(t, d); pages(b) != 2 {
				t.Errorf("%d pages, want 2", pages(b))
			}
		})
	}
}

// The marker is in the report's language, English for a language it has no word in.
func TestDiagnosisLines_MarkerPerLanguage(t *testing.T) {
	t.Parallel()
	ds := []Diagnosis{{Code: "I10", Text: "Hypertension", Provisional: true}}
	for lang, want := range map[string]string{
		"bs": "I10 Hypertension (sumnja)", "hr": "I10 Hypertension (sumnja)", "en": "I10 Hypertension (suspected)",
		"de": "I10 Hypertension (Verdacht)", "xx": "I10 Hypertension (suspected)",
	} {
		if got := diagnosisLines(ds, lang); len(got) != 1 || got[0] != want {
			t.Errorf("%s: %q, want %q", lang, got, want)
		}
	}
}

// The FHIR narrative lists the diagnoses as the PDF does, in the draft's language.
func TestDiv_Diagnoses(t *testing.T) {
	t.Parallel()
	f := DraftField{Type: FieldDiagnoses, Field: Field{Key: "diagnoses", Diagnoses: []Diagnosis{
		{Code: "J18.9", Text: "Pneumonia", Detail: "left & basal", Provisional: true}, {Text: "Fatigue"},
	}}}
	want := `<div xmlns="http://www.w3.org/1999/xhtml"><ol><li>J18.9 Pneumonia — left &amp; basal (suspected)</li><li>Fatigue</li></ol></div>`
	if got := div(f, "en"); got != want {
		t.Errorf("div =\n%s\nwant\n%s", got, want)
	}
}
