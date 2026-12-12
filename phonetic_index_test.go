package engine

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func indexedPhonetic(t *testing.T, word WordResult, phonetic string) MatchedPhonetic {
	t.Helper()
	for _, item := range word.MatchedPhonetics {
		if item.Phonetic == phonetic {
			return item
		}
	}
	t.Fatalf("complete phonetic index is missing %q", phonetic)
	return MatchedPhonetic{}
}

func TestMatchedPhoneticsCountMergedEntriesAndUniqueSpellings(t *testing.T) {
	e := statisticsFixture(t)
	w := e.analyzeWord("pa-ta", Options{Limit: 100}, false)
	if len(w.MatchedPhonetics) != 3 || len(w.MatchedPhonetics) != w.Statistics.MatchedForms {
		t.Fatalf("index and distinct matched phonemes disagree: %+v", w.MatchedPhonetics)
	}
	pata := indexedPhonetic(t, w, "pata")
	if pata.MatchCount != 3 || !reflect.DeepEqual(pata.GreekForms, []string{"πάτα", "πατά"}) {
		t.Fatalf("source duplicates, homographs or accents counted incorrectly: %+v", pata)
	}
	if indexedPhonetic(t, w, "panta").MatchCount != 1 || indexedPhonetic(t, w, "pʰata").MatchCount != 1 {
		t.Fatal("distinct compatible phonetic groups were lost")
	}
	total, previous := 0, -1
	for _, item := range w.MatchedPhonetics {
		total += item.MatchCount
		if item.FirstMatchOffset <= previous || item.FirstMatchOffset >= len(w.Matches) || w.Matches[item.FirstMatchOffset].Phonetic != item.Phonetic {
			t.Fatalf("index order or first result offset is incorrect: %+v", item)
		}
		for _, earlier := range w.Matches[:item.FirstMatchOffset] {
			if earlier.Phonetic == item.Phonetic {
				t.Fatalf("offset skipped an earlier result for %q", item.Phonetic)
			}
		}
		previous = item.FirstMatchOffset
	}
	if total != 5 || total != w.TotalMatches || w.Statistics.CheckedEntries != 6 {
		t.Fatal("index must count merged matches rather than source rows")
	}
}

func phoneticPagingFixture(t *testing.T) *Engine {
	t.Helper()
	// Repeat compatible Greek spellings under synthetic lemma identities to
	// place aiklon beyond the old preview and page limits without changing data.
	spellings := []string{"ἀκόρως", "ἄκορον", "ἄκορος", "ἀκόρῳ", "ἀχόλω", "ἄκρω", "ἀγορῶν", "ἀκόλων", "ἀκόλως", "ἀχώρων", "ἄγορον", "ἄγορος", "ἄκολον", "ἄκολος"}
	forms := []FormRecord{}
	lemmas := map[string][]string{}
	for i := 0; i < 112; i++ {
		form := spellings[i%len(spellings)]
		key := fmt.Sprintf("fixture-%03d", i)
		forms = append(forms, FormRecord{Form: form, Lemma: form, Key: key, Analysis: "neut nom sg", Source: "Morpheus"})
		lemmas[key] = []string{"nominal"}
	}
	forms = append(forms, FormRecord{Form: "ἄικλον", Lemma: "ἄικλον", Key: "a)/iklon", Analysis: "neut nom/voc/acc sg", Source: "Morpheus", EntryIDs: []string{"fixture-aiklon"}})
	lemmas["a)/iklon"] = []string{"nominal"}
	data := dataFile{
		Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": len(forms)},
		Entries: []EntryRecord{{ID: "fixture-aiklon", Headword: "αἶκλον", Key: "ai)=klon", Text: "Phonetic pagination fixture"}},
		Forms:   forms,
	}
	metadata := map[string]any{"lemmas": lemmas, "entries": map[string][]string{"fixture-aiklon": {"nominal"}}}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestMatchedPhoneticsCompleteBeforePagination(t *testing.T) {
	e := phoneticPagingFixture(t)
	full := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{Limit: 500, PartOfSpeech: "nominal"}}).(AnalyzeResult).Words[0]
	if full.TotalMatches != 114 || len(full.MatchedPhonetics) != 15 || len(full.MatchedPhonetics) != full.Statistics.MatchedForms {
		t.Fatalf("fixture did not exercise a complete index beyond twelve alternatives: matches=%d index=%d", full.TotalMatches, len(full.MatchedPhonetics))
	}
	aiklon := indexedPhonetic(t, full, "aiklon")
	if aiklon.FirstMatchOffset != 112 || aiklon.MatchCount != 2 || !reflect.DeepEqual(aiklon.GreekForms, []string{"αἶκλον", "ἄικλον"}) {
		t.Fatalf("lower-ranked aiklon entries are not fully indexed: %+v", aiklon)
	}
	if len(full.Phonetics) != 12 {
		t.Fatal("legacy preview contract unexpectedly changed")
	}
	for _, preview := range full.Phonetics {
		if preview.Phonetic == "aiklon" {
			t.Fatal("fixture did not reproduce aiklon's omission from the legacy preview")
		}
	}
	for _, limit := range []int{20, 50, 100} {
		for _, offset := range []int{0, 17, 50, 200} {
			t.Run(fmt.Sprintf("limit_%d_offset_%d", limit, offset), func(t *testing.T) {
				w := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{Limit: limit, Offset: offset, PartOfSpeech: "nominal"}}).(AnalyzeResult).Words[0]
				if !reflect.DeepEqual(w.MatchedPhonetics, full.MatchedPhonetics) || len(w.MatchedPhonetics) != w.Statistics.MatchedForms {
					t.Fatal("a lexical display limit or offset changed the complete phonetic index")
				}
			})
		}
	}
	jump := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{Limit: 1, Offset: aiklon.FirstMatchOffset, PartOfSpeech: "nominal"}}).(AnalyzeResult).Words[0]
	if len(jump.Matches) != 1 || jump.Matches[0].Form != "αἶκλον" {
		t.Fatal("index offset does not retrieve the indexed lexical result")
	}
	defaults := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{PartOfSpeech: "nominal"}}).(AnalyzeResult).Words[0]
	if len(defaults.Matches) != 100 || !reflect.DeepEqual(defaults.MatchedPhonetics, full.MatchedPhonetics) {
		t.Fatal("default page size must be 100 with an unchanged complete index")
	}
}

func TestMatchedPhoneticsRespectSelectedPartsOfSpeech(t *testing.T) {
	e := posFixture(t)
	for _, tc := range []struct {
		selection string
		groups    int
		aiklon    bool
	}{{"nominal", 2, true}, {"verb", 2, false}, {"both", 4, true}} {
		t.Run(tc.selection, func(t *testing.T) {
			w := e.analyzeWord("a-ko-ro", Options{Limit: 1, PartOfSpeech: tc.selection}, false)
			if len(w.MatchedPhonetics) != tc.groups || len(w.MatchedPhonetics) != w.Statistics.MatchedForms {
				t.Fatalf("index retained unselected phonetic groups: %+v", w.MatchedPhonetics)
			}
			found, count := false, 0
			for _, item := range w.MatchedPhonetics {
				found = found || item.Phonetic == "aiklon"
				count += item.MatchCount
			}
			if found != tc.aiklon || count != w.TotalMatches {
				t.Fatal("index and selected lexical results disagree")
			}
		})
	}
}

func TestMatchedPhoneticsEmptyArrayWithoutLexicalMatches(t *testing.T) {
	e := statisticsFixture(t)
	for _, input := range []string{"", "*47", "pu-pu", "ti-ri-po"} {
		t.Run(input, func(t *testing.T) {
			w := e.analyzeWord(input, Options{Limit: 100}, false)
			if w.MatchedPhonetics == nil || len(w.MatchedPhonetics) != 0 || w.Statistics.MatchedForms != 0 {
				t.Fatalf("empty, blocked or unmatched input invented lexical phonetics: %+v", w.MatchedPhonetics)
			}
			encoded, err := json.Marshal(w)
			if err != nil || !strings.Contains(string(encoded), `"matchedPhonetics":[]`) {
				t.Fatal("empty phonetic index must serialize as []")
			}
		})
	}
}

func TestPhoneticKindsSeparateLexicalDocumentedAndLiteralReadings(t *testing.T) {
	e := statisticsFixture(t)
	for _, tc := range []struct{ input, kind string }{{"pa-ta", "lexicon"}, {"ti-ri-po", "documented"}, {"pu-pu", "literal"}} {
		t.Run(tc.kind, func(t *testing.T) {
			w := e.analyzeWord(tc.input, Options{Limit: 100}, false)
			if len(w.Phonetics) == 0 {
				t.Fatal("fixture must supply a legacy phonetic reading")
			}
			for _, p := range w.Phonetics {
				if p.Kind != tc.kind {
					t.Fatalf("wrong provenance kind: got %q want %q", p.Kind, tc.kind)
				}
			}
		})
	}
	clitic := e.Analyze(AnalyzeRequest{Input: "e-ke-qe", Options: Options{Limit: 100, Clitics: true}}).(AnalyzeResult).Words[0]
	if len(clitic.Segments) != 2 || len(clitic.Segments[1].Phonetics) != 1 || clitic.Segments[1].Phonetics[0].Kind != "documented" {
		t.Fatal("the documented clitic example lost its provenance kind")
	}
}

func TestMatchedPhoneticDisplayPreservesQuantityAspirationAndHiatus(t *testing.T) {
	// Constructed Greek sequences exercise distinct valid internal encodings;
	// these are normalization fixtures, not additional dictionary attestations.
	forms := []string{"αι", "αϊ", "αῑ", "αῑ\u0308", "αυ", "αϋ", "αῡ", "αῡ\u0308", "τα", "θα", "τͱα", "κα", "χα", "κͱα"}
	matches := []Match{}
	seen := map[string]string{}
	for _, form := range forms {
		phones, ok := greekPhonemes(form)
		if !ok {
			t.Fatalf("invalid phonetic distinction fixture: %q", form)
		}
		display := displayPhonemes(phones)
		if other, exists := seen[display]; exists {
			t.Fatalf("distinct encodings %q and %q collapsed to %q", other, phones, display)
		}
		seen[display] = phones
		matches = append(matches, Match{Form: form, Phonetic: display})
	}
	if len(matchedPhoneticIndex(matches)) != len(forms) {
		t.Fatal("phonetic index collapsed a quantity, aspiration or hiatus distinction")
	}
}
