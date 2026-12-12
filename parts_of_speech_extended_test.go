package engine

import (
	"reflect"
	"strings"
	"testing"
)

func TestFunctionWordCategoriesRemainDistinct(t *testing.T) {
	for _, tc := range []struct {
		analysis    string
		hints, want posMask
	}{
		{"adverb", posNominal, posAdverb},
		{"adverbial comp", posNominal, posAdverb},
		{"conj indecl", posOther, posConjunction},
		{"prep", posOther, posPreposition},
		{"adverb conj", 0, posAdverb | posConjunction},
		{"particle", 0, posOther},
		{"connect", 0, posOther},
		{"article neut nom sg", 0, posOther},
		{"fem gen sg", posOther, posOther},
		{"indecl", posPreposition, posPreposition},
		{"", 0, 0},
	} {
		t.Run(tc.analysis, func(t *testing.T) {
			if got := classifyPOSClause(tc.analysis, tc.hints); got != tc.want {
				t.Fatalf("got %v want %v", posLabels(got), posLabels(tc.want))
			}
		})
	}
	for _, selection := range []string{"nominal", "verb", "adverb", "conjunction", "preposition", "both", "all_supported"} {
		if selectedPOS(posOther, selection) || selectedPOS(0, selection) {
			t.Fatalf("%s admitted a residual or unknown category", selection)
		}
	}
	if !selectedPOS(posOther, "all") || !selectedPOS(0, "all") {
		t.Fatal("legacy unfiltered API behavior changed")
	}
}

func TestFunctionWordSelectionKeepsOnlyRelevantClauses(t *testing.T) {
	e := &Engine{}
	f := FormRecord{Source: "Morpheus", Analysis: "adverb; conj; prep; particle; pres ind act 3rd sg"}
	for _, tc := range []struct {
		selection, analysis string
		kind                posMask
	}{
		{"adverb", "adverb", posAdverb},
		{"conjunction", "conj", posConjunction},
		{"preposition", "prep", posPreposition},
		{"verb", "pres ind act 3rd sg", posVerb},
		{"all_supported", "adverb; conj; prep; pres ind act 3rd sg", posAdverb | posConjunction | posPreposition | posVerb},
	} {
		t.Run(tc.selection, func(t *testing.T) {
			analysis, kind := e.selectAnalysisPOS(f, tc.selection)
			if analysis != tc.analysis || kind != tc.kind {
				t.Fatalf("got %q %v", analysis, posLabels(kind))
			}
		})
	}
	if f.Analysis != "adverb; conj; prep; particle; pres ind act 3rd sg" {
		t.Fatal("selection changed source morphology")
	}
}

func TestSpecificFunctionHintsSurviveGenericOtherEvidence(t *testing.T) {
	for _, tc := range []struct {
		morph, lsj []string
		want       posMask
	}{
		{[]string{"nominal"}, []string{"adverb"}, posAdverb},
		{[]string{"other"}, []string{"conjunction"}, posOther | posConjunction},
		{[]string{"preposition"}, []string{"other"}, posPreposition | posOther},
		{[]string{"conjunction"}, []string{"adverb", "conjunction"}, posAdverb | posConjunction},
		{[]string{"nominal"}, []string{"other"}, posOther},
	} {
		p, err := loadPOSLexicon(posFixtureJSON(t, map[string]any{"lemmas": map[string][]string{"word": tc.morph}, "entries": map[string][]string{"id": tc.lsj}}))
		if err != nil {
			t.Fatal(err)
		}
		p.entryKeys["id"] = "word"
		e := &Engine{posLexicon: p}
		if got := e.posHints(FormRecord{Key: "word", EntryIDs: []string{"id"}}); got != tc.want {
			t.Fatalf("morph=%v lsj=%v got %v want %v", tc.morph, tc.lsj, posLabels(got), posLabels(tc.want))
		}
	}
}

func TestExtendedPOSFiltersPrecedePagingAndPhoneticIndex(t *testing.T) {
	// Compatible synthetic spellings isolate category behavior from the
	// historical interpretation of any particular Linear B word.
	forms := []FormRecord{
		{Form: "πάτα", Lemma: "πάτα", Key: "nom", Source: "Morpheus", Analysis: "neut nom sg"},
		{Form: "πατά", Lemma: "πατά", Key: "verb", Source: "Morpheus", Analysis: "pres ind act 3rd sg"},
		{Form: "πάντα", Lemma: "πάντα", Key: "adv", Source: "Morpheus", Analysis: "adverb"},
		{Form: "πάτα", Lemma: "πάτα", Key: "conj", Source: "Morpheus", Analysis: "conj"},
		{Form: "πατά", Lemma: "πατά", Key: "prep", Source: "Morpheus", Analysis: "prep"},
		{Form: "πάντα", Lemma: "πάντα", Key: "mixed", Source: "Morpheus", Analysis: "adverb; conj"},
		{Form: "πάτα", Lemma: "πάτα", Key: "other", Source: "Morpheus", Analysis: "particle"},
		{Form: "πατά", Lemma: "πατά", Key: "unknown", Source: "Morpheus", Analysis: "neut acc sg"},
	}
	data := dataFile{Meta: map[string]any{"lsjEntries": 1, "morpheusForms": len(forms)}, Entries: []EntryRecord{{ID: "unrelated", Headword: "οὗτος", Key: "pron"}}, Forms: forms}
	metadata := map[string]any{"lemmas": map[string][]string{"nom": {"nominal"}, "verb": {"verb"}, "adv": {"adverb"}, "conj": {"conjunction"}, "prep": {"preposition"}, "mixed": {"adverb", "conjunction"}, "other": {"other"}, "pron": {"other"}}}
	e, err := New(posFixtureJSON(t, data), posFixtureJSON(t, metadata))
	if err != nil {
		t.Fatal(err)
	}
	union := map[string]bool{}
	for selection, want := range map[string]int{"nominal": 1, "verb": 1, "adverb": 2, "conjunction": 2, "preposition": 1, "both": 2, "all_supported": 6} {
		full := e.analyzeWord("pa-ta", Options{PartOfSpeech: selection, Limit: 100}, false)
		if full.TotalMatches != want || full.Statistics.CheckedEntries != want || full.Statistics.CandidateEntries != 8 || full.Statistics.ExcludedEntries != 8-want || full.Statistics.UnclassifiedEntries != 1 {
			t.Fatalf("%s wrong counts: %+v", selection, full.Statistics)
		}
		for _, m := range full.Matches {
			if len(m.PartsOfSpeech) == 0 || parsePOSLabels(m.PartsOfSpeech)&^selectedPOSMask(selection) != 0 {
				t.Fatalf("%s wrong kinds: %+v", selection, m)
			}
			if selection != "both" && selection != "all_supported" {
				union[m.Form+"\x00"+m.LemmaKey] = true
			}
			if strings.Contains(m.Analysis, "particle") {
				t.Fatal("residual analysis leaked into supported selection")
			}
		}
		for offset := 0; offset < want; offset++ {
			page := e.analyzeWord("pa-ta", Options{PartOfSpeech: selection, Limit: 1, Offset: offset}, false)
			if len(page.Matches) != 1 || !reflect.DeepEqual(page.Matches[0], full.Matches[offset]) || !reflect.DeepEqual(page.MatchedPhonetics, full.MatchedPhonetics) {
				t.Fatalf("%s changed with paging", selection)
			}
			if page.Statistics.CheckedEntries != full.Statistics.CheckedEntries {
				t.Fatal("paging changed counts")
			}
		}
	}
	all := e.analyzeWord("pa-ta", Options{PartOfSpeech: "all_supported", Limit: 100}, false)
	if len(union) != all.TotalMatches {
		t.Fatal("union double counted a multicategory row")
	}
	for _, m := range all.Matches {
		if !union[m.Form+"\x00"+m.LemmaKey] {
			t.Fatal("union contains unsupported row")
		}
	}
}
