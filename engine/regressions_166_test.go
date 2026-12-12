package engine

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Synthetic records exercise the complete lexical lookup and grouping path.
// Their spellings are test data, not claims that these words are attested or
// preferred interpretations. The expected sets follow the 1.6.6 phonetic
// table and wholly unwritten Y alternatives independently of the index.
func TestLexical166VowelAndFinalClusterContracts(t *testing.T) {
	forms := []FormRecord{
		{Form: "ἄξ", Lemma: "ἄξ", Key: "fixture-aks", Source: "Morpheus"},
		{Form: "ἄψ", Lemma: "ἄψ", Key: "fixture-aps", Source: "Morpheus"},
		{Form: "αἶ", Lemma: "αἶ", Key: "fixture-ai", Source: "Morpheus"},
		{Form: "αὐ", Lemma: "αὐ", Key: "fixture-au", Source: "Morpheus"},
		{Form: "εἶ", Lemma: "εἶ", Key: "fixture-ei", Source: "Morpheus"},
		{Form: "εὐ", Lemma: "εὐ", Key: "fixture-eu", Source: "Morpheus"},
		{Form: "οὐ", Lemma: "οὐ", Key: "fixture-ou", Source: "Morpheus"},
	}
	e, err := New(posFixtureJSON(t, dataFile{
		Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": len(forms)},
		Entries: []EntryRecord{{ID: "fixture-unrelated", Headword: "λόγος", Key: "fixture-logos", Text: "Unrelated control entry"}},
		Forms:   forms,
	}))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"a", []string{"ἄξ", "ἄψ", "αἶ"}},
		{"e", []string{"εἶ"}},
		{"a₄", []string{"αὐ"}},
		{"a-u", []string{"αὐ"}},
		{"e-u", []string{"εὐ"}},
		{"o", []string{"οὐ"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			word := e.analyzeWord(tc.input, Options{Limit: 500, PartOfSpeech: "all"}, false)
			got := make([]string, 0, len(word.Matches))
			for _, match := range word.Matches {
				got = append(got, match.Form)
			}
			want := append([]string(nil), tc.want...)
			sort.Strings(got)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("complete lexical results = %v, want exactly %v", got, want)
			}
			if word.TotalMatches != len(want) || word.TotalLemmas != len(want) || len(word.LemmaGroups) != len(want) {
				t.Fatalf("terminal paths duplicated or lost lexical identities: matches=%d lemmas=%d groups=%d, want %d", word.TotalMatches, word.TotalLemmas, len(word.LemmaGroups), len(want))
			}
			if word.Statistics.MatchedWords != len(want) || word.Statistics.MatchedEntries != len(want) || word.Statistics.MatchedForms != len(want) {
				t.Fatalf("distinct compatible forms were counted incorrectly: %+v", word.Statistics)
			}
			for _, group := range word.LemmaGroups {
				if group.FormCount != 1 || group.MatchCount != 1 || len(group.Forms) != 1 {
					t.Fatalf("one source record acquired duplicate paths in its lemma: %+v", group)
				}
			}
		})
	}
}

// Freeze the pre-1.6.6, unmemoized query-key traversal so an optimization
// cannot silently alter retrieval order at the cap, keys, or the cut flag.
// Cases are intentionally tractable for the old implementation; the existing
// TestStatisticsBlockedAndPartial separately exercises the 4,096-key cap.
func TestQueryKeys166MemoizationPreservesReferenceOutput(t *testing.T) {
	// An artificial expansion with two distinct, non-glide outputs reaches
	// the traversal cap cheaply even in the frozen implementation. It is
	// scoped to this non-parallel test and is not a supported script sign.
	const capFixture = "fixture-166-cap"
	if _, exists := expansions[capFixture]; exists {
		t.Fatal("test expansion unexpectedly already exists")
	}
	expansions[capFixture] = [][]string{{"ma"}, {"na"}}
	t.Cleanup(func() { delete(expansions, capFixture) })
	capLabels := make([]string, 13)
	for i := range capLabels {
		capLabels[i] = capFixture
	}
	cases := []struct {
		name   string
		labels []string
	}{
		{"empty", nil},
		{"plain", []string{"pa", "ta"}},
		{"explicit_diphthong", []string{"a", "i", "o"}},
		{"explicit_hiatus", []string{"a", "a", "i", "o"}},
		{"diphthong_before_glide", []string{"a3", "jo"}},
		{"liquid_diphthong_before_glide", []string{"ra3", "wo"}},
		{"final_stop_alias", []string{"o", "nu", "ka"}},
		{"final_q_alias", []string{"e", "qa"}},
		{"lost_w_boundary", []string{"ka", "wa"}},
		{"successive_glides", []string{"a", "ja", "wa", "jo"}},
		{"special_glides", []string{"*79", "*92", "a"}},
		{"special_stop_clusters", []string{"pte", "dwo", "ra2"}},
		{"supplementary_expansions", []string{"*63", "*65", "*64", "*83"}},
		{"repeated_alternatives", []string{"*63", "*63", "*63", "*63", "*63"}},
		{"separated_alternatives", []string{"*63", "ma", "*63", "na", "*63"}},
		{"capped_traversal_order", capLabels},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantKeys, wantCut := unmemoizedQueryKeys166Reference(tc.labels)
			gotKeys, gotCut := queryKeys(tc.labels)
			if !reflect.DeepEqual(gotKeys, wantKeys) || gotCut != wantCut {
				t.Fatalf("retrieval optimization changed output for %v: keys=%v cut=%v; reference keys=%v cut=%v", tc.labels, gotKeys, gotCut, wantKeys, wantCut)
			}
			if tc.name == "capped_traversal_order" && (len(wantKeys) != 4096 || !wantCut) {
				t.Fatalf("reference fixture failed to exercise the exact key cap: keys=%d cut=%v", len(wantKeys), wantCut)
			}
		})
	}
}

func TestQueryKeys166MaximumLengthGlideSequence(t *testing.T) {
	// At the supported 24-sign boundary, each noninitial glide may restore
	// r/l. Both liquids share one retrieval class, and glides themselves are
	// discarded there, so the complete answer is exactly 0..23 liquids.
	// This previously revisited millions of equivalent normalization paths.
	labels := make([]string, 24)
	for i := range labels {
		labels[i] = "ja"
	}
	want := []string{"#"}
	for count := 1; count < len(labels); count++ {
		want = append(want, "#"+strings.TrimSuffix(strings.Repeat("r-", count), "-"))
	}
	sort.Strings(want)
	got, cut := queryKeys(labels)
	if cut || !reflect.DeepEqual(got, want) {
		t.Fatalf("24 glide signs must retain exactly 24 distinct retrieval shapes without truncation: keys=%v cut=%v", got, cut)
	}
}

func unmemoizedQueryKeys166Reference(labels []string) ([]string, bool) {
	const max = 4096
	cut := false
	variants := [][]string{{}}
	for _, label := range labels {
		pieces, ok := expansions[label]
		if !ok {
			pieces = [][]string{{label}}
		}
		next := [][]string{}
		for _, v := range variants {
			for _, piece := range pieces {
				if len(next) >= max {
					cut = true
					break
				}
				n := append(append([]string{}, v...), piece...)
				next = append(next, n)
			}
		}
		variants = next
	}
	all := map[string]bool{}
	var normalize func([]string, int, []string)
	normalize = func(t []string, i int, out []string) {
		if len(all) >= max {
			cut = true
			return
		}
		if i == len(t) {
			all[retrievalShape(canonicalTokens(out))] = true
			return
		}
		if gc, gv, ok := tokenCV(t[i]); ok && (gc == 'w' || gc == 'j') && i > 0 {
			for _, x := range []byte("rlmns") {
				if omitBefore(x, gc) {
					branch := append(append([]string{}, out...), string([]byte{consonant(x), gv}), t[i])
					normalize(t, i+1, branch)
				}
			}
		}
		if t[i] == "i" && i > 0 && strings.ContainsRune("aeo", rune(endVowel(t[i-1]))) {
			normalize(t, i+1, out)
		}
		if c, v, ok := tokenCV(t[i]); ok && i == len(t)-1 && i > 0 && (c == 'k' || c == 'q') && v == 'a' {
			pv := endVowel(t[i-1])
			if pv != 0 && pv != 'a' {
				normalize(t, i+1, append(append([]string{}, out...), string([]byte{c, pv})))
			}
		}
		normalize(t, i+1, append(append([]string{}, out...), t[i]))
	}
	for _, v := range variants {
		normalize(v, 0, nil)
	}
	out := make([]string, 0, len(all))
	for k := range all {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, cut
}
