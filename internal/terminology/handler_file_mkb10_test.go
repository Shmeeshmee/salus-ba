package terminology_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Shmeeshmee/salus/internal/terminology"
)

func TestDecodeMKB10_ReadsTheRowsAndRefusesTheMalformedOnes(t *testing.T) {
	in := `position,chapter,chapter_name,level,code,name_sr,name_la
1,1,Chapter one,3,A00,"Placeholder, A00",Placeholder la
x,1,Chapter one,4,A00.1,Placeholder,
2,one,Chapter one,4,A00.1,Placeholder,
3,1,Chapter one,four,A00.1,Placeholder,
4,1,Chapter one,4,A00.1
5,1,Chapter one,4,A00.2,Placeholder A00.2,
`
	rows, refused, err := terminology.DecodeMKB10(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	wantRows := []terminology.MKB10Row{
		{Line: 2, Position: 1, Chapter: 1, ChapterName: "Chapter one", Level: 3, Code: "A00", NameSR: "Placeholder, A00", NameLA: "Placeholder la"},
		{Line: 7, Position: 5, Chapter: 1, ChapterName: "Chapter one", Level: 4, Code: "A00.2", NameSR: "Placeholder A00.2"},
	}
	wantRefused := []terminology.RowError{{Line: 3, Reason: "position"}, {Line: 4, Reason: "chapter"}, {Line: 5, Reason: "level"}, {Line: 6, Reason: "columns"}}
	if !reflect.DeepEqual(rows, wantRows) || !reflect.DeepEqual(refused, wantRefused) {
		t.Errorf("DecodeMKB10 = %+v, %+v;\nwant %+v, %+v", rows, refused, wantRows, wantRefused)
	}
}

func TestDecodeMKB10_FailsOnAnotherHeaderOrBrokenCSV(t *testing.T) {
	for _, in := range []string{"", "code,name\nA00,Placeholder\n", "position,chapter,chapter_name,level,code,name_sr,name_la\n1,1,\"open\n"} {
		if _, _, err := terminology.DecodeMKB10(strings.NewReader(in)); err == nil {
			t.Errorf("DecodeMKB10(%q) = nil, want an error", in)
		}
	}
	if _, _, err := terminology.DecodeMKB10Synonyms(strings.NewReader("code,label\n")); err == nil {
		t.Error("DecodeMKB10Synonyms with another header = nil, want an error")
	}
}

func TestDecodeMKB10Synonyms_ReadsTheRows(t *testing.T) {
	rows, refused, err := terminology.DecodeMKB10Synonyms(strings.NewReader("code,language,label,status\nL72,bs,Aterom,draft\nI10,bs\n"))
	want := []terminology.MKB10SynonymRow{{Line: 2, Code: "L72", Language: "bs", Label: "Aterom", Status: "draft"}}
	if err != nil || !reflect.DeepEqual(rows, want) || !reflect.DeepEqual(refused, []terminology.RowError{{Line: 3, Reason: "columns"}}) {
		t.Errorf("DecodeMKB10Synonyms = %+v, %+v, %v", rows, refused, err)
	}
}
