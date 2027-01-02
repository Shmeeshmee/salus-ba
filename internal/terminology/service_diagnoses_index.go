package terminology

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// minScore is the lowest score a label match is kept at (INTERFACES.md §5 of plan visit-record).
const minScore = 0.45

// The match types of a search hit, best first: the code itself, a code that starts with the text, a label that is
// the whole text, and a label that scores.
const (
	tierCode = iota
	tierCodePrefix
	tierWholeLabel
	tierScore
)

// mkb10Index is the MKB-10 list held in memory for the search (plan visit-record §5): every code in the source's
// order, each label split into spelling-folded words, and the trigrams of every distinct word. It is built once from
// the repository and never changed; Diagnoses builds a new one when it is older than indexTTL.
type mkb10Index struct {
	loadedAt time.Time
	byCode   map[string]int32
	chapters []MKB10Chapter
	entries  []MKB10Entry
	labels   []indexedLabel
	// trigrams are the sorted trigrams of each distinct label word, by word id.
	trigrams [][]uint64
}

// indexedLabel is one label of an entry, as words of the index, the words joined by a space (for the whole-label
// match), and the label's length as shown (the tie-break: the shorter label first).
type indexedLabel struct {
	whole  string
	words  []int32
	entry  int32
	length int32
}

// newMKB10Index builds the index of chapters and entries (the source's order).
func newMKB10Index(chapters []MKB10Chapter, entries []MKB10Entry, at time.Time) *mkb10Index {
	ix := &mkb10Index{loadedAt: at, chapters: chapters, entries: entries, byCode: make(map[string]int32, len(entries))}
	ids := map[string]int32{}
	for i, e := range entries {
		ix.byCode[e.Diagnosis.Code] = int32(i)
		for j, l := range e.Diagnosis.Labels {
			words := spellWords(e.Folded[j])
			il := indexedLabel{whole: strings.Join(words, " "), words: make([]int32, len(words)), entry: int32(i),
				length: int32(utf8.RuneCountInString(l.Label))}
			for k, w := range words {
				id, ok := ids[w]
				if !ok {
					id = int32(len(ix.trigrams))
					ids[w] = id
					ix.trigrams = append(ix.trigrams, trigrams(w))
				}
				il.words[k] = id
			}
			ix.labels = append(ix.labels, il)
		}
	}
	return ix
}

// hit is an entry a search found, by its best match.
type hit struct {
	score  float32
	entry  int32
	length int32
	tier   int8
}

// better reports whether h ranks before o: a better match type, then a higher score, then a shorter label, then
// the source's order.
func (h hit) better(o hit) bool {
	return hitOrder(h, o) < 0
}

func hitOrder(h, o hit) int {
	return cmp.Or(cmp.Compare(h.tier, o.tier), cmp.Compare(o.score, h.score), cmp.Compare(h.length, o.length),
		cmp.Compare(h.entry, o.entry))
}

// search returns at most limit entries for the text as typed and as term_fold folds it, in chapter unless it is 0,
// best first, a parent code before its children (plan visit-record §5).
func (ix *mkb10Index) search(text, folded string, chapter int16, limit int) []MKB10Diagnosis {
	best := make(map[int32]hit)
	keep := func(h hit) {
		if chapter != 0 && ix.entries[h.entry].Diagnosis.Chapter.Number != chapter {
			return
		}
		if old, ok := best[h.entry]; !ok || h.better(old) {
			best[h.entry] = h
		}
	}
	if key, ok := codeKey(text); ok {
		for i, e := range ix.entries {
			switch c := strings.Replace(e.Diagnosis.Code, ".", "", 1); {
			case c == key:
				keep(hit{entry: int32(i), tier: tierCode, score: 1})
			case strings.HasPrefix(c, key):
				keep(hit{entry: int32(i), tier: tierCodePrefix, score: 1})
			}
		}
	}
	ix.scoreLabels(spellWords(folded), keep)
	hits := make([]hit, 0, len(best))
	for _, h := range best {
		hits = append(hits, h)
	}
	slices.SortFunc(hits, hitOrder)
	return ix.diagnosesOf(parentsFirst(ix, hits), limit)
}

// scoreLabels offers keep every label that is the whole text or scores at least minScore against its words: each
// word of the text against its best word of the label (trigram similarity), averaged.
func (ix *mkb10Index) scoreLabels(words []string, keep func(hit)) {
	if len(words) == 0 {
		return
	}
	whole := strings.Join(words, " ")
	sims := make([][]float32, len(words))
	for i, w := range words {
		t := trigrams(w)
		sims[i] = make([]float32, len(ix.trigrams))
		for id, u := range ix.trigrams {
			sims[i][id] = similarity(t, u)
		}
	}
	for _, l := range ix.labels {
		if l.whole == whole {
			keep(hit{entry: l.entry, tier: tierWholeLabel, score: 1, length: l.length})
			continue
		}
		var sum float32
		for i := range words {
			var m float32
			for _, id := range l.words {
				m = max(m, sims[i][id])
			}
			sum += m
		}
		if score := sum / float32(len(words)); score >= minScore {
			keep(hit{entry: l.entry, tier: tierScore, score: score, length: l.length})
		}
	}
}

// parentsFirst puts a parent code that is among the hits right before the first of its children that ranks above
// it; the order is otherwise kept.
func parentsFirst(ix *mkb10Index, hits []hit) []hit {
	at := make(map[string]int, len(hits))
	for i, h := range hits {
		at[ix.entries[h.entry].Diagnosis.Code] = i
	}
	out := make([]hit, 0, len(hits))
	done := make([]bool, len(hits))
	for i, h := range hits {
		if done[i] {
			continue
		}
		if p, ok := at[ix.entries[h.entry].Diagnosis.ParentCode]; ok && !done[p] {
			out, done[p] = append(out, hits[p]), true
		}
		out, done[i] = append(out, h), true
	}
	return out
}

// diagnosesOf returns the first limit hits as diagnoses with their score.
func (ix *mkb10Index) diagnosesOf(hits []hit, limit int) []MKB10Diagnosis {
	out := make([]MKB10Diagnosis, 0, min(limit, len(hits)))
	for _, h := range hits[:min(limit, len(hits))] {
		d := ix.entries[h.entry].Diagnosis
		d.Similarity = h.score
		out = append(out, d)
	}
	return out
}

// diagnoses returns the entries of codes, in that order, leaving out a code the list does not have.
func (ix *mkb10Index) diagnoses(codes []string) []MKB10Diagnosis {
	out := make([]MKB10Diagnosis, 0, len(codes))
	for _, c := range codes {
		if i, ok := ix.byCode[c]; ok {
			out = append(out, ix.entries[i].Diagnosis)
		}
	}
	return out
}

// codeKey is the text as an MKB-10 code without its dot, upper case, and false when it cannot start one: a letter
// and a digit, then at most two more places.
func codeKey(text string) (string, bool) {
	k := strings.ToUpper(strings.Replace(strings.TrimSpace(text), ".", "", 1))
	if len(k) < 2 || len(k) > 4 || k[0] < 'A' || k[0] > 'Z' || k[1] < '0' || k[1] > '9' {
		return "", false
	}
	for _, r := range k[2:] {
		if (r < '0' || r > '9') && (r < 'A' || r > 'Z') {
			return "", false
		}
	}
	return k, true
}

// spellWords splits a term_fold-ed text into its words, each spelling-folded (spell).
func spellWords(folded string) []string {
	words := strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range words {
		words[i] = spell(w)
	}
	return words
}

// spell folds the spelling of a word that term_fold has folded (plan visit-record §5), so that Latin spelled the
// Latin or the local way meets: ch to h, ph to f, th to t, y to i, c before a, o, u or a consonant to k, ae and oe to
// e, and a doubled letter to one.
func spell(w string) string {
	r := []rune(w)
	out := make([]rune, 0, len(r))
	for i := 0; i < len(r); i++ {
		c, next := r[i], rune(0)
		if i+1 < len(r) {
			next = r[i+1]
		}
		switch {
		case c == 'c' && next == 'h':
			c, i = 'h', i+1
		case c == 'p' && next == 'h':
			c, i = 'f', i+1
		case c == 't' && next == 'h':
			i++
		case (c == 'a' || c == 'o') && next == 'e':
			c, i = 'e', i+1
		case c == 'y':
			c = 'i'
		case c == 'c' && (next == 'a' || next == 'o' || next == 'u' || consonant(next)):
			c = 'k'
		}
		if n := len(out); n > 0 && out[n-1] == c && unicode.IsLetter(c) {
			continue
		}
		out = append(out, c)
	}
	return string(out)
}

// consonant reports whether r is a Latin letter other than a vowel (y counts as a vowel).
func consonant(r rune) bool {
	return r >= 'a' && r <= 'z' && !strings.ContainsRune("aeiouy", r)
}

// trigrams returns the sorted distinct trigrams of a word as pg_trgm takes them: the word padded with two spaces
// before and one after, each trigram packed into a uint64.
func trigrams(w string) []uint64 {
	r := append([]rune("  "+w), ' ')
	out := make([]uint64, 0, len(r)-2)
	for i := 0; i+2 < len(r); i++ {
		out = append(out, uint64(r[i])<<42|uint64(r[i+1])<<21|uint64(r[i+2]))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// similarity is the trigram similarity of two sorted trigram sets: those they share over those of either.
func similarity(a, b []uint64) float32 {
	shared := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			shared++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return float32(shared) / float32(len(a)+len(b)-shared)
}
