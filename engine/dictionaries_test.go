package engine

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func supplementFixtureData() (dataFile, dataFile) {
	primary := dataFile{
		Meta:    map[string]any{"lsjEntries": 1, "morpheusForms": 1},
		Entries: []EntryRecord{{ID: "fixture-lsj", Headword: "πάτα", Key: "pata", Text: "Synthetic LSJ fixture"}},
		Forms:   []FormRecord{{Form: "πάτα", Lemma: "πάτα", Key: "pata", Source: "Morpheus", Analysis: "neut nom sg", EntryIDs: []string{"fixture-lsj"}}},
	}
	supplement := dataFile{Meta: map[string]any{"hesychiusEdition": "Synthetic test package", "lsjEntries": 999}}
	for i, word := range []string{"πάτα", "†πάτα", "πάτα δέ", "πάτας", "†πάτας", "πάτας"} {
		id := fmt.Sprintf("hesychius:pi:%d", i+1)
		supplement.Entries = append(supplement.Entries, EntryRecord{ID: id, Headword: word, Key: id, Text: "Synthetic independent gloss", Source: "Hesychius", Reference: "Fixture reference", URL: "https://example.test/entry"})
		// Even suspicious morphology-looking text must not classify a source
		// whose transcription has no structured grammatical metadata.
		supplement.Forms = append(supplement.Forms, FormRecord{Form: word, Lemma: word, Key: id, Analysis: "prep; adverb; pres ind act", Gloss: "noun; verb", Source: "Hesychius", EntryIDs: []string{id}})
	}
	return primary, supplement
}

func supplementFixture(t *testing.T) *Engine {
	t.Helper()
	primary, supplement := supplementFixtureData()
	pos := map[string]any{"lemmas": map[string][]string{"pata": {"nominal"}}, "entries": map[string][]string{"fixture-lsj": {"nominal"}}}
	e, err := NewWithSupplement(posFixtureJSON(t, primary), posFixtureJSON(t, supplement), posFixtureJSON(t, pos))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestSupplementIdentityAttributionAndFiltering(t *testing.T) {
	e := supplementFixture(t)
	all := e.analyzeWord("pa-ta", Options{PartOfSpeech: "all", Limit: 100}, false)
	if all.TotalMatches != 3 || all.Statistics.CheckedEntries != 4 || all.Statistics.UnclassifiedEntries != 2 {
		t.Fatalf("independent headword forms were lost or duplicated: %+v", all)
	}
	hesychiusIDs := map[string]bool{}
	for _, match := range all.Matches {
		if len(match.EntryReferences) != 1 || !reflect.DeepEqual(match.EntryIDs, []string{match.EntryReferences[0].ID}) {
			t.Fatalf("entry reference merge disagrees with entry IDs: %+v", match)
		}
		if match.Source == "Hesychius" {
			hesychiusIDs[match.EntryIDs[0]] = true
			if !reflect.DeepEqual(match.Sources, []string{"Hesychius"}) || len(match.PartsOfSpeech) != 0 || match.EntryReferences[0].Source != "Hesychius" || match.EntryReferences[0].Reference != "Fixture reference" {
				t.Fatalf("supplement acquired another source or invented morphology: %+v", match)
			}
		} else if !reflect.DeepEqual(match.Sources, []string{"Morpheus", "LSJ"}) || match.EntryReferences[0].Source != "LSJ" {
			t.Fatalf("existing source merge changed: %+v", match)
		}
	}
	if !reflect.DeepEqual(hesychiusIDs, map[string]bool{"hesychius:pi:4": true, "hesychius:pi:6": true}) {
		t.Fatalf("LSJ overlaps survived or independent Hesychius-only glosses merged: %+v", hesychiusIDs)
	}
	for _, selection := range []string{"nominal", "all_supported"} {
		filtered := e.analyzeWord("pa-ta", Options{PartOfSpeech: selection, Limit: 100}, false)
		if filtered.TotalMatches != 1 || filtered.Statistics.ExcludedEntries != 2 || filtered.Matches[0].Source == "Hesychius" || !strings.Contains(strings.Join(filtered.Warnings, " "), "No filter") {
			t.Fatalf("unknown supplement bypassed %s filter or lacks access guidance: %+v", selection, filtered)
		}
	}
	entry := e.Entry("hesychius:pi:1").(EntryRecord)
	if entry.Source != "Hesychius" || entry.Reference != "Fixture reference" || entry.URL != "https://example.test/entry" || entry.Text != "Synthetic independent gloss" {
		t.Fatalf("full entry lost source information: %+v", entry)
	}
}

func TestSupplementLookupOnlyFormsAndMetadata(t *testing.T) {
	e := supplementFixture(t)
	if e.data.Meta["hesychiusEntries"] != 6 || e.data.Meta["hesychiusForms"] != 6 || e.data.Meta["hesychiusExcludedByLSJEntries"] != 2 || e.data.Meta["hesychiusExcludedByLSJForms"] != 2 || e.data.Meta["hesychiusAvailableEntries"] != 4 || e.data.Meta["hesychiusAvailableForms"] != 4 || e.data.Meta["hesychiusIndexedForms"] != 2 || e.data.Meta["hesychiusLookupOnlyForms"] != 2 || e.data.Meta["lsjEntries"] != float64(1) {
		t.Fatalf("supplement coverage or metadata ownership incorrect: %+v", e.data.Meta)
	}
	result := e.Search("πάτα", 100).(SearchResult)
	if result.Total != 5 {
		t.Fatalf("lookup-only source entries disappeared: %+v", result)
	}
	found := map[string]bool{}
	for _, match := range result.Results {
		found[match.Form] = true
		if match.Source == "Hesychius" && (match.Form == "πάτα" || match.Form == "†πάτα") {
			t.Fatalf("LSJ overlap leaked into dictionary search: %+v", match)
		}
		if match.Form == "†πάτας" || match.Form == "πάτα δέ" {
			if match.Phonetic != "" || len(match.PartsOfSpeech) != 0 || match.Source != "Hesychius" {
				t.Fatalf("editorial or multiword form was silently normalised for matching: %+v", match)
			}
		}
	}
	if !found["†πάτας"] || !found["πάτα δέ"] {
		t.Fatal("normal Greek lookup lost the original editorial headword or phrase")
	}
	marked := e.Search("†πάτας", 100).(SearchResult)
	markedFound := false
	for _, match := range marked.Results {
		if match.Source != "Hesychius" {
			t.Fatalf("Hesychius-only query normalization changed base dictionary lookup: %+v", match)
		}
		if match.Form == "†πάτας" && match.Phonetic == "" && len(match.PartsOfSpeech) == 0 {
			markedFound = true
		}
	}
	if !markedFound {
		t.Fatalf("marked query did not retain the editorial headword: %+v", marked)
	}
	if got := e.Search("†[]", 100).(SearchResult); got.Total != 0 {
		t.Fatal("an empty editorial-only query matched every supplemental entry")
	}
	for input, want := range map[string]string{"  *†[<⟨πάτα⟩>]†* ": "πατα", "πά[τ]α": "πα[τ]α", "πά†τα": "πα†τα", "πάτα δέ": "πατα δε"} {
		if got := normalizeHesychiusLookup(input); got != want {
			t.Fatalf("lookup-only normalization %q produced %q, want %q", input, got, want)
		}
	}
}

func TestSupplementRejectsIdentityAndLinkErrors(t *testing.T) {
	for _, name := range []string{"duplicate-primary", "duplicate-supplement", "missing-primary-link", "missing-supplement-link", "cross-source-link", "foreign-source", "foreign-key"} {
		t.Run(name, func(t *testing.T) {
			primary, supplement := supplementFixtureData()
			switch name {
			case "duplicate-primary":
				primary.Entries = append(primary.Entries, primary.Entries[0])
			case "duplicate-supplement":
				supplement.Entries = append(supplement.Entries, supplement.Entries[0])
			case "missing-primary-link":
				primary.Forms[0].EntryIDs = []string{"absent"}
			case "missing-supplement-link":
				supplement.Forms[0].EntryIDs = []string{"hesychius:absent"}
			case "cross-source-link":
				supplement.Forms[0].EntryIDs = []string{"fixture-lsj"}
			case "foreign-source":
				supplement.Entries[0].Source = "LSJ"
			case "foreign-key":
				supplement.Forms[0].Key = "pata"
			}
			if _, err := NewWithSupplement(posFixtureJSON(t, primary), posFixtureJSON(t, supplement)); err == nil {
				t.Fatal("invalid dictionary identity or link accepted")
			}
		})
	}
}

func TestSupplementGreekHeadwordUsesExistingRules(t *testing.T) {
	primary, supplement := supplementFixtureData()
	id := "hesychius:nu:728"
	supplement.Entries = []EntryRecord{{ID: id, Key: id, Source: "Hesychius", Headword: "νῦν", Text: "Fixture for the attested source headword"}}
	supplement.Forms = []FormRecord{{Form: "νῦν", Lemma: "νῦν", Key: id, Source: "Hesychius", EntryIDs: []string{id}}}
	e, err := NewWithSupplement(posFixtureJSON(t, primary), posFixtureJSON(t, supplement))
	if err != nil {
		t.Fatal(err)
	}
	word := e.analyzeWord("nu", Options{PartOfSpeech: "all", Limit: 100}, false)
	if word.TotalMatches != 1 || word.Matches[0].Form != "νῦν" || word.Matches[0].Source != "Hesychius" || word.Matches[0].Phonetic != "nun" || len(word.Matches[0].Rules) == 0 {
		t.Fatalf("ordinary source headword did not pass existing spelling rules: %+v", word)
	}
	if got := e.analyzeWord("nu", Options{PartOfSpeech: "adverb", Limit: 100}, false); got.TotalMatches != 0 {
		t.Fatal("the source gloss was used to invent an adverb classification")
	}
}
