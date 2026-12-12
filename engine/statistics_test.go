package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Small synthetic lexical records isolate counting from the real dictionaries.
// In particular, source duplicates, homographs and accent variants must not be
// confused with either distinct phoneme strings or distinct written word forms.
func statisticsFixture(t *testing.T) *Engine {
	t.Helper()
	forms := []FormRecord{
		{Form: "πάτα", Lemma: "πάτα", Key: "pata", Source: "Morpheus"},
		{Form: "πάτα", Lemma: "πατέω", Key: "patew", Source: "Morpheus"},
		{Form: "πατά", Lemma: "πάτα", Key: "pata", Source: "Morpheus"},
		{Form: "πάντα", Lemma: "πᾶς", Key: "pas", Source: "Morpheus"},
		{Form: "φάτα", Lemma: "φημί", Key: "fhmi", Source: "Morpheus"},
		// Both retrieve under ka-wo's coarse key, but /kwo/ fails the exact
		// auxiliary-vowel rule and must still contribute to checked counts.
		{Form: "κϝο", Lemma: "κϝο", Key: "kwo", Source: "Morpheus"},
		{Form: "καϝο", Lemma: "καϝο", Key: "kawo", Source: "Morpheus"},
		// The revised retrieval bucket also includes this unrelated one-stop
		// form. Its vowel mismatch is rejected by the unchanged exact check.
		{Form: "ἔχε", Lemma: "ἔχω", Key: "exw", Source: "Morpheus"},
	}
	data := dataFile{
		Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": len(forms)},
		Entries: []EntryRecord{{ID: "test-pata", Headword: "πάτα", Key: "pata", Text: "Synthetic test record"}},
		Forms:   forms,
	}
	var compressed bytes.Buffer
	z := gzip.NewWriter(&compressed)
	if err := json.NewEncoder(z).Encode(data); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	e, err := New(compressed.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestStatisticsBeforeDisplayLimit(t *testing.T) {
	e := statisticsFixture(t)
	all := e.analyzeWord("pa-ta", Options{Limit: 50}, false)
	want := WordStatistics{
		Status: "complete", SearchKeys: 1, ComputedForms: 3,
		CheckedWords: 4, CheckedEntries: 6, MatchedForms: 3,
		MatchedWords: 4, MatchedEntries: 5, DisplayedEntries: 5,
		CandidateEntries: 6, UnclassifiedEntries: 6,
	}
	if all.Statistics != want {
		t.Fatalf("counts for homographs/accent/source variants: got %+v; want %+v", all.Statistics, want)
	}
	limited := e.analyzeWord("pa-ta", Options{Limit: 1}, false)
	want.DisplayedEntries = 1
	if limited.Statistics != want || !limited.Truncated || limited.TotalMatches != 5 || len(limited.Matches) != 1 {
		t.Fatalf("display limit changed work counts: %+v", limited.Statistics)
	}
	if !reflect.DeepEqual(all.Diagram, limited.Diagram) {
		t.Fatal("display limit must not change the phonetic diagram")
	}
}

func TestStatisticsIncludeRejectedCandidates(t *testing.T) {
	e := statisticsFixture(t)
	word := e.analyzeWord("ka-wo", Options{Limit: 50}, false)
	if word.Statistics.CheckedEntries != 3 || word.Statistics.CheckedWords != 3 || word.Statistics.ComputedForms != 3 {
		t.Fatalf("rejected candidates missing from work counts: %+v", word.Statistics)
	}
	if word.Statistics.MatchedWords != 1 || word.Statistics.MatchedEntries != 1 || word.Matches[0].Form != "καϝο" {
		t.Fatalf("unsupported auxiliary vowel counted as compatible: %+v", word)
	}
	// Remove only the passing row from the retrieval index: no results must
	// not be misreported as no work done.
	key := primaryKey("kwo")
	e.index[key] = []uint32{5}
	word = e.analyzeWord("ka-wo", Options{Limit: 50}, false)
	if word.Statistics.CheckedEntries != 1 || word.Statistics.CheckedWords != 1 || word.Statistics.MatchedWords != 0 {
		t.Fatalf("no-match work count: %+v", word.Statistics)
	}
}

func TestStatisticsBlockedAndPartial(t *testing.T) {
	e := statisticsFixture(t)
	for _, input := range []string{"*47", "pa--ta", strings.Repeat("pa-", 24) + "pa"} {
		t.Run(input, func(t *testing.T) {
			word := e.analyzeWord(input, Options{Limit: 50, Experimental: true}, false)
			if word.Statistics != (WordStatistics{Status: "blocked"}) {
				t.Fatalf("blocked term fabricated work: %+v", word.Statistics)
			}
			if len(word.Diagram.Slots) == 0 {
				t.Fatal("blocked term must still expose its unresolved diagram")
			}
		})
	}
	word := e.analyzeWord(strings.Repeat("*63-", 12)+"*63", Options{Limit: 1, Experimental: true}, false)
	if word.Statistics.Status != "partial" || word.Statistics.SearchKeys != 4096 {
		t.Fatalf("retrieval cap not distinguished from result limit: %+v", word.Statistics)
	}
}

func TestStatisticsOriginalTermTotals(t *testing.T) {
	e := statisticsFixture(t)
	result := e.Analyze(AnalyzeRequest{Input: "pa-ta pa-ta *47", Options: Options{Limit: 1}}).(AnalyzeResult)
	want := AnalysisStatistics{Terms: 3, CompletedTerms: 2, BlockedTerms: 1, ComputedForms: 6,
		CheckedWords: 8, CheckedEntries: 12, MatchedWords: 8, MatchedEntries: 10,
		CandidateEntries: 12, UnclassifiedEntries: 12}
	if result.Statistics != want {
		t.Fatalf("original-term sums: got %+v; want %+v", result.Statistics, want)
	}
	clitic := e.Analyze(AnalyzeRequest{Input: "e-ke-qe", Options: Options{Limit: 50, Clitics: true}}).(AnalyzeResult)
	if len(clitic.Words[0].Segments) != 2 || clitic.Words[0].Segments[0].Statistics.CheckedEntries == 0 {
		t.Fatal("fixture did not exercise separate clitic segment analysis")
	}
	unsplit := e.Analyze(AnalyzeRequest{Input: "e-ke-qe", Options: Options{Limit: 50, Clitics: false}}).(AnalyzeResult)
	if !reflect.DeepEqual(clitic.Statistics, unsplit.Statistics) || clitic.Statistics.Terms != 1 {
		t.Fatalf("speculative segments leaked into original-term totals: %+v", clitic.Statistics)
	}
	empty := e.Analyze(AnalyzeRequest{}).(AnalyzeResult)
	if empty.Statistics != (AnalysisStatistics{}) {
		t.Fatalf("empty input reported work: %+v", empty.Statistics)
	}
}
