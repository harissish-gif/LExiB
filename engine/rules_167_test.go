package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Constructed probes isolate the final Word's restrictions; they do not add
// historical attestations to any dictionary or propose tablet translations.
func TestRules167OmegaIIsImplicitOnlyAtWordEnd(t *testing.T) {
	for _, tc := range []struct {
		spelling, greek string
		want            bool
	}{
		{"o", "ωι", true}, {"o", "ῳ", true}, {"o", "ῷ", true},
		{"o", "ω\u0345", true}, {"o", "ΩΙ", true},
		{"ko", "κωι", true}, {"ko", "κῳ", true},
		{"ko", "κωις", false}, {"ko", "κῳς", false},
		{"ko-ta", "κωιτα", false}, {"ko-ta", "κῳτα", false},
		{"ko-i-ta", "κωιτα", true}, {"ko-i-ta", "κῳτα", true},
		// A written j may supply its specified Greek i; this is not omission.
		{"ko-ja", "κωια", true}, {"ko-a", "κωια", false},
		{"ko-i", "κωις", true},
		{"ko", "κωϊ", false}, {"ko-i", "κωϊ", true},
		// Short oi and ou retain their existing non-final and final-Y paths.
		{"ko-ta", "κοιτα", true}, {"ko-ta", "κουτα", true},
		{"ko", "κοις", true}, {"ko", "κους", true},
		// A spelling with alpha does not gain omega through this addition.
		{"a", "ῳ", false}, {"ka", "κῳ", false},
	} {
		t.Run(tc.spelling+"_"+tc.greek, func(t *testing.T) {
			phones, ok := greekPhonemes(tc.greek)
			if !ok {
				t.Fatalf("invalid constructed Greek probe %q", tc.greek)
			}
			labels := mustLabels(t, tc.spelling)
			trace, _, accepted := matchTokens(phones, labels, false)
			if accepted != tc.want {
				t.Fatalf("%s → %s: accepted=%v want=%v; trace=%+v", tc.spelling, tc.greek, accepted, tc.want, trace)
			}
			if accepted {
				assertIndexContains(t, phones, labels)
			}
		})
	}
	trace, _, ok := matchTokens("kOi", mustLabels(t, "ko"), false)
	if !ok || !strings.Contains(traceText167(trace), "Y = ∅") {
		t.Fatalf("word-final omega-i must carry its specific restriction in the trace: %+v", trace)
	}
}

func TestRules167LexicalGroupingAndRecoveryUseFinalBoundary(t *testing.T) {
	data := dataFile{Meta: map[string]any{}, Entries: []EntryRecord{
		{ID: "fixture-unrelated-167", Headword: "λόγος", Key: "fixture-logos", Text: "Unrelated synthetic test record", Source: "LSJ"},
	}, Forms: []FormRecord{
		{Form: "ακῳ", Lemma: "ακῳ", Key: "fixture-final-167", Source: "Morpheus"},
		{Form: "ακωι", Lemma: "ακῳ", Key: "fixture-final-167", Source: "Morpheus"},
		{Form: "ακῳς", Lemma: "ακῳς", Key: "fixture-y-167", Source: "Morpheus"},
		{Form: "ακωιτα", Lemma: "ακωιτα", Key: "fixture-internal-167", Source: "Morpheus"},
	}}
	e, err := New(posFixtureJSON(t, data))
	if err != nil {
		t.Fatal(err)
	}
	final := e.analyzeWord("a-ko", Options{PartOfSpeech: "all", Limit: 500}, false)
	if final.TotalMatches != 2 || final.TotalLemmas != 1 || len(final.LemmaGroups) != 1 || final.LemmaGroups[0].FormCount != 2 {
		t.Fatalf("equivalent final spellings must retain their forms under one lemma, excluding final-Y: matches=%+v groups=%+v", final.Matches, final.LemmaGroups)
	}
	if final.Statistics.MatchedForms != 1 || final.Statistics.MatchedWords != 2 {
		t.Fatalf("same phonemes/different source spellings must retain distinct counters: %+v", final.Statistics)
	}
	for _, input := range []string{"a-ko-ta", "ka-ko"} {
		if word := e.analyzeWord(input, Options{PartOfSpeech: "all", Limit: 500}, false); word.TotalMatches != 0 {
			t.Fatalf("%s acquired an unsupported interior ωι or initial vowel: %+v", input, word.Matches)
		}
	}
	if word := e.analyzeWord("a-ko-i-ta", Options{PartOfSpeech: "all", Limit: 500}, false); word.TotalMatches != 1 || word.Matches[0].Form != "ακωιτα" {
		t.Fatalf("explicit interior i failed to retrieve the unchanged source form: %+v", word.Matches)
	}
	recovery := e.Analyze(AnalyzeRequest{Input: "a-?", Options: Options{PartOfSpeech: "all", Limit: 500}}).(AnalyzeResult).Words[0]
	completion := recoveryCompletionFor(t, recovery, "a-ko")
	if completion.TotalMatches != final.TotalMatches || !reflect.DeepEqual(completion.Diagram, final.Diagram) || completion.Statistics != final.Statistics {
		t.Fatal("known-position recovery did not use the same final-boundary analysis and diagram")
	}
	internalRecovery := e.Analyze(AnalyzeRequest{Input: "a-ko-?", Options: Options{PartOfSpeech: "all", Limit: 500}}).(AnalyzeResult).Words[0]
	if completion := recoveryCompletionFor(t, internalRecovery, "a-ko-ta"); completion.TotalMatches != 0 {
		t.Fatalf("missing-sign completion bypassed the complete-word finality condition: %+v", completion)
	}
}

func traceText167(rules []Rule) string {
	var text strings.Builder
	for _, rule := range rules {
		text.WriteString(rule.Detail)
		text.WriteByte('\n')
	}
	return text.String()
}

func TestRules167ListedGeminatesRetainExactSpellingCheck(t *testing.T) {
	for _, tc := range []struct{ sign, greek string }{
		{"ka", "κκ"}, {"ta", "ττ"}, {"ma", "μμ"}, {"na", "νν"},
		{"pa", "ππ"}, {"ra", "λλ"}, {"ra", "ρρ"}, {"sa", "σσ"},
	} {
		t.Run(tc.greek, func(t *testing.T) {
			phones, ok := greekPhonemes("α" + tc.greek + "α")
			if !ok {
				t.Fatal("constructed geminate probe was rejected")
			}
			labels := mustLabels(t, "a-"+tc.sign)
			trace, _, accepted := matchTokens(phones, labels, false)
			if !accepted || !strings.Contains(traceText167(trace), "geminate") {
				t.Fatalf("listed Greek geminate %s lost its spelling path: %+v", tc.greek, trace)
			}
			assertIndexContains(t, phones, labels)
		})
	}
	for _, tc := range []struct{ spelling, phones string }{
		{"a-ta", "atda"}, {"a-ka", "akga"}, {"a-ma", "amna"},
	} {
		if _, _, ok := matchTokens(tc.phones, mustLabels(t, tc.spelling), false); ok {
			t.Fatalf("a listed geminate must not permit arbitrary equal-strength consonants: %s → %s", tc.spelling, tc.phones)
		}
	}
}

func TestRules167NasalGammaRetainsItsContext(t *testing.T) {
	for _, tc := range []struct{ greek, phones, spelling string }{
		{"ἀγκα", "anka", "a-ka"}, {"ἀγγα", "anga", "a-ka"},
		{"ἀγχα", "anKa", "a-ka"}, {"ἀγξα", "anksa", "a-ka-sa"},
	} {
		phones, ok := greekPhonemes(tc.greek)
		if !ok || phones != tc.phones {
			t.Fatalf("nasal γ context in %q: got %q want %q", tc.greek, phones, tc.phones)
		}
		labels := mustLabels(t, tc.spelling)
		if trace, _, accepted := matchTokens(phones, labels, false); !accepted {
			t.Fatalf("contextual nasal γ lost its existing spelling path: %q %+v", tc.greek, trace)
		}
		assertIndexContains(t, phones, labels)
	}
	if phones, ok := greekPhonemes("γα"); !ok || phones != "ga" {
		t.Fatalf("γ before a vowel must remain g: %q", phones)
	}
	if _, _, ok := matchTokens("ga", mustLabels(t, "na"), false); ok {
		t.Fatal("n must not gain a general Greek γ equivalence")
	}
	if _, _, ok := matchTokens("na", mustLabels(t, "ka"), false); ok {
		t.Fatal("a velar series must not acquire ordinary ν")
	}
}

func TestRules167DiagramSeparatesGreekFromPhoneticValues(t *testing.T) {
	for _, tc := range []struct {
		word, label string
		greek       []string
	}{
		{"ka", "K", []string{"κ", "γ", "χ", "κκ"}},
		{"ta", "T", []string{"τ", "θ", "ττ"}},
		{"ma", "M", []string{"μ", "μμ"}},
		{"na", "N", []string{"ν", "νν", "γ"}},
		{"pa", "P", []string{"π", "φ", "β", "ππ"}},
		{"ra", "R", []string{"ρ", "λ", "λλ", "ρρ"}},
		{"sa", "S", []string{"σ", "σσ"}},
	} {
		slot := diagramSlot(t, diagramFor(t, tc.word, false), tc.label)
		if !reflect.DeepEqual(slot.Greek, tc.greek) {
			t.Errorf("%s Greek correspondences = %v want %v", tc.word, slot.Greek, tc.greek)
		}
		for _, phone := range slot.Values {
			for _, greek := range tc.greek {
				if phone == greek {
					t.Errorf("Greek %q was mixed into phonetic values", greek)
				}
			}
		}
	}
	d := diagramFor(t, "ko-ro", false)
	var oSlots []DiagramSlot
	for _, slot := range d.Slots {
		if slot.Kind == "vowel" && slot.Label == "O" {
			oSlots = append(oSlots, slot)
		}
	}
	if len(oSlots) != 2 || !reflect.DeepEqual(oSlots[0].Greek, []string{"ω", "ο", "οι", "ου"}) || !reflect.DeepEqual(oSlots[1].Greek, []string{"ω", "ο", "οι", "ου", "ωι"}) {
		t.Fatalf("only the true final O slot may offer ωι: %+v", oSlots)
	}
	if !strings.Contains(oSlots[1].Note, "Y = ∅") || !strings.Contains(oSlots[1].Note, "ῳ") {
		t.Fatal("the final slot must identify the condition and iota-subscript spelling")
	}
	for _, slot := range oSlots {
		if !reflect.DeepEqual(slot.Values, []string{"o", "ō", "oi", "ou"}) {
			t.Fatalf("Greek correspondence changed the supplied phonetic column: %v", slot.Values)
		}
	}
	encoded, err := json.Marshal(d)
	if err != nil || !strings.Contains(string(encoded), `"greek":[`) {
		t.Fatal("Greek metadata must be available to the rendered and exported diagrams")
	}
	long := diagramFor(t, strings.TrimSuffix(strings.Repeat("ko-", 25), "-"), false)
	for _, slot := range long.Slots {
		for _, greek := range slot.Greek {
			if greek == "ωι" {
				t.Fatal("the end of a truncated diagram is not the end of the actual word")
			}
		}
	}
}
