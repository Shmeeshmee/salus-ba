package terminology_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Shmeeshmee/salus/internal/terminology"
	"github.com/Shmeeshmee/salus/pkg/clock"
	"github.com/Shmeeshmee/salus/pkg/postgres"
	"github.com/Shmeeshmee/salus/pkg/postgres/pgtest"
)

// goldenDiagnoses are what doctors type and the code that must be among the first five (plan visit-record 1.8):
// correct Latin, misspelled Latin, local names and synonyms, and codes with and without the dot.
var goldenDiagnoses = []struct{ q, code string }{
	// Latin as the source spells it.
	{"Cystis epidermalis", "L72.0"},
	{"Appendicitis acuta", "K35"},
	{"Gastritis chronica", "K29.5"},
	// §5 ranks equal scores by the shorter label: the short pneumonias (P23, B05.2, B01.2, J12) come before J18.
	{"Pneumonia", "J12"},
	{"Asthma", "J45"},
	{"Cholelithiasis", "K80"},
	{"Nephrolithiasis", "N20"},
	{"Cystitis", "N30"},
	{"Migraena", "G43"},
	{"Hypertensio arterialis essentialis", "I10"},
	{"Obesitas", "E66"},
	{"Psoriasis", "L40"},
	{"Dermatitis atopica", "L20"},
	{"Conjunctivitis", "H10"},
	{"Insomnia", "G47.0"},
	{"Dorsalgia", "M54"},
	{"Gonarthrosis", "M17"},
	{"Varicella", "B01"},
	{"Haemorrhoides", "I84"},
	// Latin misspelled, or spelled the local way.
	{"cistis epidermalis", "L72.0"},
	{"pnemonia", "J12"},
	{"apendicitis akuta", "K35"},
	{"gastritis hronica", "K29.5"},
	{"hemoroides", "I84"},
	{"holelitiasis", "K80"},
	{"migrena", "G43"},
	{"astma", "J45"},
	{"faringitis akuta", "J02"},
	{"tonsilitis akuta", "J03"},
	{"sinuzitis akuta", "J01"},
	{"bronhitis akuta", "J20"},
	{"konjunktivitis", "H10"},
	{"psorijaza", "L40"},
	// Local names, with and without their accents, and synonyms.
	{"Kamen u žučnoj kesi", "K80"},
	{"Glavobolja", "R51"},
	{"Hemoroidi", "I84"},
	{"Zapaljenje pluća", "J18"},
	{"zapaljenje pluca", "J18"},
	{"Upala pluća", "J18"},
	{"Aterom", "L72"},
	{"Visok pritisak", "I10"},
	{"Šećerna bolest", "E11"},
	{"secerna bolest", "E11"},
	{"Prehlada", "J00"},
	{"Upala slijepog crijeva", "K35"},
	{"Lumbago", "M54.5"},
	{"Vodene kozice", "B01"},
	{"Vrtoglavica", "R42"},
	{"Akutni bronhitis", "J20"},
	// Codes, with and without the dot, in either case.
	{"L72.0", "L72.0"},
	{"L720", "L72.0"},
	{"l72", "L72"},
	{"J18.9", "J18.9"},
	{"j189", "J18.9"},
	{"K35", "K35"},
	{"I10", "I10"},
	{"m545", "M54.5"},
}

// The golden queries against Batut's whole list and the synonyms' file, through the service on the app's role.
func TestDiagnosesSearch_GoldenQueriesOnTheWholeList(t *testing.T) {
	t.Parallel()
	owner, app := pgtest.NewAppDatabase(t)
	svc := terminology.NewDiagnoses(terminology.DiagnosisPorts{
		Repo: terminology.NewPostgresDiagnosisRepository(importMKB10(t, owner, app)), Tx: postgres.NewTransactor(app), Clock: clock.System{},
	})
	for _, g := range goldenDiagnoses {
		got, err := svc.Search(t.Context(), doctor, terminology.MKB10Query{Q: g.q, Limit: 5})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(codes(got), g.code) {
			t.Errorf("Search(%q) = %v; want %s among the first five", g.q, codes(got), g.code)
		}
	}
}

// BenchmarkDiagnosisSearch runs b.N searches through the service on the app's role over Batut's whole list (14,291
// codes and the synonyms), alone and 50 at a time: the golden queries and, as a doctor types them, the first
// three to eight letters of a label. It reports the p50 and p95 of one search (plan visit-record 1.8: p95 under
// 30 ms).
func BenchmarkDiagnosisSearch(b *testing.B) {
	for _, concurrent := range []int{1, 50} {
		b.Run(fmt.Sprintf("concurrent=%d", concurrent), func(b *testing.B) { benchmarkDiagnosisSearch(b, concurrent) })
	}
}

func benchmarkDiagnosisSearch(b *testing.B, concurrent int) {
	owner, app := benchDatabase(b, concurrent)
	repo := terminology.NewPostgresDiagnosisRepository(importMKB10(b, owner, app))
	entries, err := repo.MKB10Entries(b.Context())
	if err != nil {
		b.Fatal(err)
	}
	r := rand.New(rand.NewPCG(7, 8))
	texts := make([]string, b.N)
	for i := range texts {
		if i%2 == 0 {
			texts[i] = goldenDiagnoses[r.IntN(len(goldenDiagnoses))].q
			continue
		}
		l := []rune(entries[r.IntN(len(entries))].Diagnosis.Labels[0].Label)
		texts[i] = string(l[:min(len(l), 3+r.IntN(6))])
	}
	svc := terminology.NewDiagnoses(terminology.DiagnosisPorts{Repo: repo, Tx: postgres.NewTransactor(app), Clock: clock.System{}})
	if _, err := svc.Search(b.Context(), doctor, terminology.MKB10Query{Q: "warm", Limit: 20}); err != nil { // builds the index
		b.Fatal(err)
	}
	latencies := make([]time.Duration, b.N)
	next := make(chan int, b.N)
	for i := range b.N {
		next <- i
	}
	close(next)

	b.ResetTimer()
	var wg sync.WaitGroup
	var failed sync.Once
	for range concurrent {
		wg.Go(func() {
			for i := range next {
				start := clock.System{}.Now()
				_, err := svc.Search(b.Context(), doctor, terminology.MKB10Query{Q: texts[i], Limit: 20})
				latencies[i] = time.Since(start)
				if err != nil {
					failed.Do(func() { b.Error(err) })
				}
			}
		})
	}
	wg.Wait()
	b.StopTimer()

	slices.Sort(latencies)
	ms := func(q float64) float64 {
		return float64(latencies[int(q*float64(len(latencies)-1))].Microseconds()) / 1000
	}
	b.ReportMetric(ms(0.5), "p50-ms")
	b.ReportMetric(ms(0.95), "p95-ms")
}
