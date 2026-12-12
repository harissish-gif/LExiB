package engine

import (
	"reflect"
	"testing"
)

func TestLSJPriorityCanonicalHeadwords(t *testing.T) {
	for _, pair := range [][2]string{
		{"ἄλφα", "α\u0313\u0301λφα"},
		{"ἄλφα", "ἌΛΦΑ"},
		{"λόγος", "λόγοσ"},
		{"ἄλφα", "  *†[<⟨ἄλφα⟩>]†* "},
		{"ἐν μέρει", "\tἐν  \nμέρει\u00a0"},
	} {
		if sourceHeadwordKey(pair[0]) != sourceHeadwordKey(pair[1]) {
			t.Errorf("presentation-equivalent headwords differ: %q / %q", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{
		{"ἄλλα", "ἀλλά"},
		{"ἄβρα", "ἅβρα"},
		{"ἄλφα", "ἆλφα"},
		{"τά", "τὰ"},
		{"αϊ", "αι"},
		{"ᾳ", "α"},
		{"ᾳ", "αι"},
		{"πά[τ]α", "πάτα"},
		{"πά†τα", "πάτα"},
		{"πάτα δέ", "πάτα"},
		{"ἄλφα2", "ἄλφα"},
		{"ἄλφα²", "ἄλφα"},
		{"λόγοϲ", "λόγος"},
	} {
		if sourceHeadwordKey(pair[0]) == sourceHeadwordKey(pair[1]) {
			t.Errorf("distinct source spellings were conflated: %q / %q", pair[0], pair[1])
		}
	}
	if sourceHeadwordKey(" †[<>] * ") != "" {
		t.Fatal("an editorial-only source label became a lemma")
	}
}

func TestLSJPriorityUsesCompleteEntryHeadwords(t *testing.T) {
	primary, _ := supplementFixtureData()
	primary.Entries[0].Text = "Definition mentions πάτα δέ; this is not an entry headword."
	primary.Entries = append(primary.Entries, EntryRecord{ID: "fixture-other", Headword: "ἄβρα", Key: "abra"})
	primary.Forms = append(primary.Forms, FormRecord{Form: "πάτας", Lemma: "πάτα", Key: "pata", Source: "Morpheus", EntryIDs: []string{"fixture-lsj"}})
	supplement := dataFile{Meta: map[string]any{}}
	for i, sample := range []struct{ headword, form, lemma string }{
		// The LSJ heading need not occur among the current word's results.
		{"ἄβρα", "πάταρ", "πάταρ"},
		// A Morpheus inflection and a definition mention are not LSJ headings.
		{"πάτας", "πάτας", "πάτα"},
		{"πάτα δέ", "πάτα δέ", "πάτα δέ"},
	} {
		id := []string{"hesychius:test:1", "hesychius:test:2", "hesychius:test:3"}[i]
		supplement.Entries = append(supplement.Entries, EntryRecord{ID: id, Key: id, Headword: sample.headword, Source: "Hesychius"})
		supplement.Forms = append(supplement.Forms, FormRecord{Form: sample.form, Lemma: sample.lemma, Key: id, Source: "Hesychius", EntryIDs: []string{id}})
	}
	e, err := NewWithSupplement(posFixtureJSON(t, primary), posFixtureJSON(t, supplement))
	if err != nil {
		t.Fatal(err)
	}
	if e.data.Meta["hesychiusExcludedByLSJEntries"] != 1 || e.data.Meta["hesychiusAvailableEntries"] != 2 {
		t.Fatalf("source preference did not use only primary entry headings: %+v", e.data.Meta)
	}
	result := e.Search("πάτα", 100).(SearchResult)
	available := map[string]bool{}
	for _, match := range result.Results {
		if match.Source == "Hesychius" {
			available[match.LemmaKey] = true
		}
	}
	if result.Total != 4 || !reflect.DeepEqual(available, map[string]bool{"hesychius:test:2": true, "hesychius:test:3": true}) {
		t.Fatalf("Morpheus/body text affected LSJ preference or excluded form survived search: %+v", result)
	}
	word := e.analyzeWord("pa-ta", Options{PartOfSpeech: "all", Limit: 100}, false)
	if word.TotalMatches != 3 {
		t.Fatalf("global LSJ heading failed to exclude a locally compatible Hesychius form: %+v", word)
	}
	for _, match := range word.Matches {
		if match.LemmaKey == "hesychius:test:1" {
			t.Fatal("source preference depended on the LSJ heading matching the current input")
		}
	}
	if got := e.Entry("hesychius:test:1").(EntryRecord); got.Headword != "ἄβρα" {
		t.Fatal("original source entry was removed from direct provenance lookup")
	}
}

func TestLSJPriorityBeforePaginationAndCounting(t *testing.T) {
	e := supplementFixture(t)
	full := e.analyzeWord("pa-ta", Options{PartOfSpeech: "all", Limit: 100}, false)
	if full.TotalMatches != 3 || full.TotalLemmas != 3 || full.Statistics.CheckedEntries != 4 {
		t.Fatalf("overlapping forms affected complete result totals: %+v", full)
	}
	for offset, expected := range full.Matches {
		page := e.analyzeWord("pa-ta", Options{PartOfSpeech: "all", Limit: 1, Offset: offset}, false)
		expectedStatistics := full.Statistics
		expectedStatistics.DisplayedEntries = 1
		if len(page.Matches) != 1 || !reflect.DeepEqual(page.Matches[0], expected) || page.TotalMatches != full.TotalMatches || page.TotalLemmas != full.TotalLemmas || !reflect.DeepEqual(page.Statistics, expectedStatistics) || !reflect.DeepEqual(page.LemmaGroups, full.LemmaGroups) || !reflect.DeepEqual(page.MatchedPhonetics, full.MatchedPhonetics) {
			t.Fatalf("source preference left a pagination/counting/grouping inconsistency at offset %d: %+v", offset, page)
		}
	}
	for _, group := range full.LemmaGroups {
		for _, form := range group.Forms {
			for _, offset := range form.MatchOffsets {
				if offset < 0 || offset >= len(full.Matches) || full.Matches[offset].Form != form.Form || full.Matches[offset].LemmaKey != group.LemmaKey {
					t.Fatalf("lemma form offset references an excluded or different entry: %+v", group)
				}
			}
		}
	}
	for _, phonetic := range full.MatchedPhonetics {
		if phonetic.FirstMatchOffset < 0 || phonetic.FirstMatchOffset >= len(full.Matches) || full.Matches[phonetic.FirstMatchOffset].Phonetic != phonetic.Phonetic {
			t.Fatalf("phonetic offset references an excluded or different entry: %+v", phonetic)
		}
	}
}
