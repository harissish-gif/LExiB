package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func posFixtureJSON(t *testing.T, value any) []byte {
	t.Helper()
	var output bytes.Buffer
	z := gzip.NewWriter(&output)
	if err := json.NewEncoder(z).Encode(value); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func posFixture(t *testing.T) *Engine {
	t.Helper()
	// Synthetic compatible forms exercise filtering independently of any
	// editorial decision about one real dictionary lemma.
	forms := []FormRecord{
		{Form: "αἶκλον", Lemma: "αἶκλον", Key: "noun-aiklon", Analysis: "neut nom/voc/acc sg", Source: "Morpheus", EntryIDs: []string{"noun-entry"}},
		{Form: "ἄγρω", Lemma: "ἀγρέω", Key: "verb-agrew", Analysis: "pres ind act 1st sg", Source: "Morpheus"},
		{Form: "ἄκρον", Lemma: "ἄκρος", Key: "adj-akros", Analysis: "masc acc sg; neut nom/voc/acc sg", Source: "Morpheus"},
		{Form: "ἄκρως", Lemma: "ἄκρος", Key: "adj-akros", Analysis: "adverb", Source: "Morpheus"},
		{Form: "ἀγρών", Lemma: "ἀγρέω", Key: "verb-agrew", Analysis: "pres part act masc nom sg", Source: "Morpheus"},
		{Form: "ἄκρο", Lemma: "ἄγνωστο", Key: "unclassified", Analysis: "neut nom sg", Source: "Morpheus"},
		{Form: "ἄκρον", Lemma: "οὗτος", Key: "pronoun", Analysis: "neut nom/acc sg", Source: "Morpheus", EntryIDs: []string{"pronoun-entry"}},
		{Form: "ἄκρον", Lemma: "ἄκρος", Key: "mixed-adj", Analysis: "adverbial; neut nom/acc sg", Source: "Morpheus"},
	}
	data := dataFile{Meta: map[string]any{"lsjEntries": 2, "morpheusForms": len(forms)}, Entries: []EntryRecord{
		{ID: "noun-entry", Headword: "αἶκλον", Key: "noun-aiklon", Text: "Fixture"},
		{ID: "pronoun-entry", Headword: "οὗτος", Key: "pronoun", Text: "Fixture"},
	}, Forms: forms}
	metadata := map[string]any{
		"lemmas": map[string][]string{"noun-aiklon": {"nominal"}, "verb-agrew": {"verb"}, "adj-akros": {"nominal"}, "mixed-adj": {"nominal"}, "pronoun": {"other"}},
		// A nominal declension hint must not override explicit pronoun data.
		"entries": map[string][]string{"noun-entry": {"nominal"}, "pronoun-entry": {"nominal"}},
	}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestPOSNominalVerbAndBoth(t *testing.T) {
	e := posFixture(t)
	for _, tc := range []struct {
		selection                  string
		entries, checked, excluded int
	}{
		{"nominal", 3, 4, 5}, {"verb", 2, 2, 7}, {"both", 5, 6, 3},
	} {
		t.Run(tc.selection, func(t *testing.T) {
			w := e.analyzeWord("a-ko-ro", Options{Limit: 100, PartOfSpeech: tc.selection}, false)
			if w.TotalMatches != tc.entries || w.Statistics.CheckedEntries != tc.checked || w.Statistics.ExcludedEntries != tc.excluded {
				t.Fatalf("incorrect filtered counts: %+v", w.Statistics)
			}
			if w.PartOfSpeech != tc.selection || w.Statistics.CandidateEntries != 9 || w.Statistics.UnclassifiedEntries != 1 {
				t.Fatalf("incorrect classification scope: %+v", w.Statistics)
			}
			if w.Statistics.CheckedEntries+w.Statistics.ExcludedEntries != w.Statistics.CandidateEntries {
				t.Fatal("candidate accounting does not balance")
			}
			for _, m := range w.Matches {
				if !selectedPOS(parsePOSLabels(m.PartsOfSpeech), tc.selection) || len(m.PartsOfSpeech) == 0 || strings.Contains(m.Analysis, "adverb") || m.LemmaKey == "pronoun" || m.LemmaKey == "unclassified" {
					t.Fatalf("unselected analysis leaked into results: %+v", m)
				}
			}
		})
	}
}

func TestPOSParticiplesAndInfinitivesAreVerbal(t *testing.T) {
	for _, analysis := range []string{"pres part act masc nom sg", "aor inf act", "perf part mp fem gen pl", "pres ind act 3rd sg"} {
		if got := classifyPOSClause(analysis, posNominal|posVerb); got != posVerb {
			t.Errorf("%q classified as %v", analysis, got)
		}
	}
	if got := classifyPOSClause("fem nom sg", 0); got != 0 {
		t.Fatal("case alone invented a noun/adjective category")
	}
	if got := classifyPOSClause("fem nom sg", posOther); got != posOther {
		t.Fatal("pronoun/article became a noun through case morphology")
	}
}

func TestPOSMixedAdverbialAnalysisIsFilteredPerClause(t *testing.T) {
	e := posFixture(t)
	f := e.data.Forms[7]
	analysis, kind := e.selectAnalysisPOS(f, "nominal")
	if analysis != "neut nom/acc sg" || kind != posNominal {
		t.Fatalf("mixed analysis lost nominal or retained adverb: %q %v", analysis, kind)
	}
	if e.classifyFormPOS(f) != posNominal|posAdverb {
		t.Fatal("original mixed source analyses were not preserved")
	}
	if e.data.Forms[7].Analysis != "adverbial; neut nom/acc sg" {
		t.Fatal("filter mutated source data")
	}
}

func TestPOSFilteringPrecedesPagination(t *testing.T) {
	e := posFixture(t)
	all := e.analyzeWord("a-ko-ro", Options{Limit: 100, PartOfSpeech: "nominal"}, false)
	var combined []Match
	for offset := 0; offset < all.TotalMatches; {
		page := e.analyzeWord("a-ko-ro", Options{Limit: 1, Offset: offset, PartOfSpeech: "nominal"}, false)
		combined = append(combined, page.Matches...)
		want := all.Statistics
		want.DisplayedEntries = len(page.Matches)
		if page.Statistics != want {
			t.Fatal("page changed filtered work counts")
		}
		offset = page.NextOffset
	}
	if !reflect.DeepEqual(combined, all.Matches) {
		t.Fatal("filtered pages lost or repeated matches")
	}
}

func TestPOSLinkedAiklonVariantPreservesLSJHeadword(t *testing.T) {
	data := dataFile{Meta: map[string]any{"lsjEntries": 1, "morpheusForms": 1}, Entries: []EntryRecord{{ID: "n2379", Headword: "αἶκλον", Key: "ai)=klon", Text: "Fixture of the real linked variant"}}, Forms: []FormRecord{{Form: "ἄικλον", Lemma: "ἄικλον", Key: "a)/iklon", Analysis: "neut nom/voc/acc sg", Source: "Morpheus", EntryIDs: []string{"n2379"}}}}
	metadata := map[string]any{"lemmas": map[string][]string{"a)/iklon": {"nominal"}}, "entries": map[string][]string{"n2379": {}}}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
	if err != nil {
		t.Fatal(err)
	}
	w := e.analyzeWord("a-ko-ro", Options{Limit: 100, PartOfSpeech: "nominal"}, false)
	seen := map[string]bool{}
	for _, m := range w.Matches {
		seen[m.Form] = true
	}
	if !seen["αἶκλον"] || !seen["ἄικλον"] {
		t.Fatalf("linked lemma variant lost LSJ noun: %+v", w.Matches)
	}
	if e.posLexicon.entryMorph["n2379"] != posNominal {
		t.Fatal("the unambiguous accent variant did not supply the LSJ category")
	}
}

func TestPOSLinkedEntryPreservesProperNamesAndHomographs(t *testing.T) {
	for _, tc := range []struct {
		name, sourceKey, lemma, entryID, entryKey, headword string
	}{
		// These keys, spellings and the existing entry link occur in the
		// bundled data: the proper name must not inherit the adverb's POS.
		{"proper_name", "*te/ws", "Τέως", "n103740", "te/ws", "τέως"},
		// Synthetic homographs isolate the retained source suffix.
		{"homograph", "lo/gos2", "λόγος", "homograph-entry", "lo/gos", "λόγος"},
	} {
		for _, knownEntry := range []bool{true, false} {
			name := tc.name + "/unknown_LSJ"
			entryLabels := []string{}
			wantEntry := posMask(0)
			if knownEntry {
				name = tc.name + "/explicit_LSJ_other"
				entryLabels = []string{"other"}
				wantEntry = posOther
			}
			t.Run(name, func(t *testing.T) {
				data := dataFile{
					Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": 1},
					Entries: []EntryRecord{{ID: tc.entryID, Headword: tc.headword, Key: tc.entryKey, Text: "POS link fixture"}},
					Forms:   []FormRecord{{Form: tc.lemma, Lemma: tc.lemma, Key: tc.sourceKey, Analysis: "fem nom sg", Source: "Morpheus", EntryIDs: []string{tc.entryID}}},
				}
				metadata := map[string]any{
					"lemmas":  map[string][]string{tc.sourceKey: {"nominal"}},
					"entries": map[string][]string{tc.entryID: entryLabels},
				}
				e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
				if err != nil {
					t.Fatal(err)
				}
				if got := e.formPOS(0); got != posNominal {
					t.Fatalf("%s inherited a different lemma's category: %v", tc.sourceKey, got)
				}
				if got := e.formPOS(1); got != wantEntry {
					t.Fatalf("LSJ self-classification changed or acquired a different lemma's POS: got %v want %v", got, wantEntry)
				}
				if got := e.posLexicon.entryMorph[tc.entryID]; got != 0 {
					t.Fatalf("Morpheus category crossed a capitalization/homograph boundary: %v", got)
				}
			})
		}
	}
}

func TestPOSLinkedVariantRequiresMatchingGreekLemma(t *testing.T) {
	data := dataFile{
		Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": 1},
		Entries: []EntryRecord{{ID: "n2379", Headword: "αἶκλον", Key: "ai)=klon", Text: "POS variant fixture"}},
		Forms:   []FormRecord{{Form: "ἄικλον", Lemma: "ἄικλον", Key: "a)/iklon", Analysis: "neut nom/voc/acc sg", Source: "Morpheus", EntryIDs: []string{"n2379"}}},
	}
	metadata := map[string]any{"entries": map[string][]string{"n2379": {"nominal"}}}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
	if err != nil {
		t.Fatal(err)
	}
	if e.formPOS(0) != posNominal || e.formPOS(1) != posNominal {
		t.Fatal("LSJ evidence did not reach its matching accent variant or its own entry")
	}
	// An equal observed form alone cannot justify reusing an LSJ lemma's POS.
	f := e.data.Forms[0]
	f.Form = "αἶκλον"
	f.Lemma = "ἄκρον"
	if got := e.classifyFormPOS(f); got != 0 {
		t.Fatalf("the surface form supplied a different lemma's category: %v", got)
	}
}

func TestPOSExactHomographAndProperNameKeys(t *testing.T) {
	p, err := loadPOSLexicon(posFixtureJSON(t, map[string]any{"lemmas": map[string][]string{"lo/gos": {"nominal"}, "lo/gos2": {"verb"}, "o(": {"other"}, "*o(": {"nominal"}}}))
	if err != nil {
		t.Fatal(err)
	}
	e := &Engine{posLexicon: p}
	for key, want := range map[string]posMask{"lo/gos": posNominal, "lo/gos2": posVerb, "o(": posOther, "*o(": posNominal, "lo/gos3": 0} {
		if got := e.classifyFormPOS(FormRecord{Key: key, Source: "LSJ"}); got != want {
			t.Errorf("%s got %v want %v", key, got, want)
		}
	}
}
