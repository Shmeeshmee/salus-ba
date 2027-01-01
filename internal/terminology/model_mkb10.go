package terminology

import "time"

// The MKB-10 list (ICD-10 as Batut publishes it, assets/mkb10/, ADR 0017): its chapters, its three- and four-place
// codes in the source's order, and their labels. Reference data, no personal data.

// The levels of an MKB-10 code: its number of places.
const (
	MKB10Level3 = 3
	MKB10Level4 = 4
)

// The statuses of an MKB-10 label: the source's names are reviewed; a synonym is a draft until a doctor reviews it.
const (
	MKB10LabelDraft    = "draft"
	MKB10LabelReviewed = "reviewed"
)

// MKB10Chapter is one of the list's 22 chapters, by its number, with its name in the source.
type MKB10Chapter struct {
	Name   string
	Number int16
}

// MKB10Label is a name of a code in one language (a term_language tag): the source's Serbian (sr-Latn) and Latin
// (la) names are preferred, the others synonyms.
type MKB10Label struct {
	Language  string
	Label     string
	Status    string
	Preferred bool
}

// MKB10Diagnosis is a code of the list with its chapter and labels: a search hit (Similarity, best first) or an
// entry of a browse or of a practitioner's list. ParentCode is a four-place code's three-place code, empty for a
// three-place one.
type MKB10Diagnosis struct {
	Code       string
	ParentCode string
	Source     string
	Chapter    MKB10Chapter
	Labels     []MKB10Label
	Similarity float32 // a search's; 0 elsewhere
	Level      int16
}

// MKB10Query is a search of the list: the typed text, the most hits to return, and the chapter it is narrowed to
// when Chapter is not 0.
type MKB10Query struct {
	Q       string
	Limit   int
	Chapter int16
}

// EarlierDiagnosis is a diagnosis a patient had at the caller's clinic: an MKB-10 code (with its entry) or a text of
// its own, when it was recorded, and whether it was only suspected. Health data (GDPR Art. 9).
type EarlierDiagnosis struct {
	RecordedAt  time.Time
	Diagnosis   *MKB10Diagnosis // nil for a diagnosis without a code
	Code        string
	Text        string
	Provisional bool
}

// MyDiagnoses is what a practitioner's diagnosis picker shows before anything is typed: their favourites, the codes
// they recently used, and, for a patient they may see, the patient's earlier diagnoses at the clinic.
type MyDiagnoses struct {
	Favourites []MKB10Diagnosis
	Recent     []MKB10Diagnosis
	Patient    []EarlierDiagnosis
}
