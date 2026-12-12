package engine

import (
	"fmt"
	"reflect"
	"testing"
)

func TestAnalysisPagesPreserveOrderAndCounts(t *testing.T) {
	e := statisticsFixture(t)
	all := e.analyzeWord("pa-ta", Options{Limit: 50}, false)
	var combined []Match
	for offset := 0; offset < all.TotalMatches; {
		page := e.analyzeWord("pa-ta", Options{Limit: 2, Offset: offset}, false)
		end := offset + len(page.Matches)
		if page.MatchOffset != offset || page.NextOffset != end || page.HasMore != (end < all.TotalMatches) {
			t.Fatalf("incorrect page bounds at %d: offset=%d next=%d more=%v", offset, page.MatchOffset, page.NextOffset, page.HasMore)
		}
		if !reflect.DeepEqual(page.Matches, all.Matches[offset:end]) {
			t.Fatalf("page at %d changed deterministic order", offset)
		}
		want := all.Statistics
		want.DisplayedEntries = len(page.Matches)
		if page.Statistics != want {
			t.Fatalf("pagination changed work counts: got %+v; want %+v", page.Statistics, want)
		}
		if !reflect.DeepEqual(page.Diagram, all.Diagram) {
			t.Fatal("pagination changed the phonetic schema")
		}
		combined = append(combined, page.Matches...)
		offset = page.NextOffset
	}
	if !reflect.DeepEqual(combined, all.Matches) {
		t.Fatal("combining pages lost or repeated matches")
	}
}

func TestAnalysisPageOffsetBounds(t *testing.T) {
	e := statisticsFixture(t)
	first := e.Analyze(AnalyzeRequest{Input: "pa-ta", Options: Options{Limit: 2, Offset: -20}}).(AnalyzeResult).Words[0]
	if first.MatchOffset != 0 || first.NextOffset != 2 || len(first.Matches) != 2 {
		t.Fatalf("negative offset did not start at the beginning: %+v", first)
	}
	last := e.Analyze(AnalyzeRequest{Input: "pa-ta", Options: Options{Limit: 2, Offset: 100}}).(AnalyzeResult).Words[0]
	if last.MatchOffset != 5 || last.NextOffset != 5 || last.HasMore || len(last.Matches) != 0 || last.Statistics.MatchedEntries != 5 {
		t.Fatalf("offset beyond end fabricated/missed counts: %+v", last)
	}
	blocked := e.Analyze(AnalyzeRequest{Input: "*47", Options: Options{Limit: 2, Offset: 100}}).(AnalyzeResult).Words[0]
	if blocked.HasMore || blocked.NextOffset != 0 || blocked.Statistics.Status != "blocked" {
		t.Fatal("an unresolved term must not offer more pages")
	}
}

func TestAnalysisPaginationReachesBeyondFiveHundred(t *testing.T) {
	// Synthetic homographs isolate paging from a display ceiling. These are
	// fixture records, not additional entries inserted into the real lexicon.
	e := &Engine{index: make(map[string][]uint32)}
	key := primaryKey("aiklon")
	for i := 0; i < 503; i++ {
		e.data.Forms = append(e.data.Forms, FormRecord{Form: "αἶκλον", Lemma: "αἶκλον", Key: fmt.Sprintf("test-homograph-%03d", i), Source: "Morpheus"})
		e.phones = append(e.phones, "aiklon")
		e.index[key] = append(e.index[key], uint32(i))
	}
	first := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{Limit: 1000}}).(AnalyzeResult).Words[0]
	if len(first.Matches) != 500 || first.NextOffset != 500 || !first.HasMore || first.TotalMatches != 503 {
		t.Fatalf("first page cap incorrect: shown=%d next=%d total=%d", len(first.Matches), first.NextOffset, first.TotalMatches)
	}
	second := e.Analyze(AnalyzeRequest{Input: "a-ko-ro", Options: Options{Limit: 500, Offset: first.NextOffset}}).(AnalyzeResult).Words[0]
	if len(second.Matches) != 3 || second.NextOffset != 503 || second.HasMore {
		t.Fatalf("remaining matches inaccessible: shown=%d next=%d more=%v", len(second.Matches), second.NextOffset, second.HasMore)
	}
	seen := make(map[string]bool)
	for _, match := range append(first.Matches, second.Matches...) {
		if seen[match.LemmaKey] {
			t.Fatal("paging repeated a homograph")
		}
		seen[match.LemmaKey] = true
	}
	if len(seen) != 503 || first.Statistics.CheckedEntries != 503 || second.Statistics.CheckedEntries != 503 {
		t.Fatal("pagination lost matches or changed checked counts")
	}
}

func TestAnalysisSegmentPaginationIsIndependent(t *testing.T) {
	e := statisticsFixture(t)
	result := e.Analyze(AnalyzeRequest{Input: "e-ke-qe", Options: Options{Limit: 2, Offset: 100, Clitics: true}}).(AnalyzeResult)
	if len(result.Words[0].Segments) != 2 {
		t.Fatal("expected documented clitic segmentation")
	}
	base := result.Words[0].Segments[0]
	if base.MatchOffset != 0 || len(base.Matches) != 1 || base.Statistics.DisplayedEntries != 1 {
		t.Fatal("full-word offset leaked into the separate base analysis")
	}
}
