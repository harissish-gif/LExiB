package engine

import (
	"reflect"
	"testing"
)

func TestMorphologyReviewGeneral(t *testing.T) {
	d := dataFile{Meta: map[string]any{}, Entries: []EntryRecord{
		{ID: "akos", Headword: "ἄκος", Key: "a)/kos", Text: "ἄκος, εος, τό· ἄκη."},
		{ID: "aulax", Headword: "αὖλαξ", Key: "au)=lac", Text: "αὖλαξ, ὦλξ, found only in acc. ὦλκα, ὦλκας."},
		{ID: "orgao", Headword: "ὀργάω", Key: "o)rga/w", Text: "ὀργάω"},
		{ID: "ago", Headword: "ἄγω", Key: "a)/gw", Text: "ἄγω"},
		{ID: "ake", Headword: "ἀκή", Key: "a)kh/", Text: "ἀκή, ὠκάσας"},
	}, Forms: []FormRecord{
		{Form: "ῶκα", Lemma: "ἄκος", Key: "a)/kos", Analysis: "neut nom/voc/acc pl (doric aeolic)", Source: "Morpheus", EntryIDs: []string{"akos"}},
		{Form: "ὦλκα", Lemma: "αὖλαξ", Key: "au)=lac", Analysis: "fem acc sg (epic)", Source: "Morpheus", EntryIDs: []string{"aulax"}},
		{Form: "ὤργα", Lemma: "ὀργάω", Key: "o)rga/w", Analysis: "imperf ind act 3rd sg", Source: "Morpheus", EntryIDs: []string{"orgao"}},
		{Form: "ὤγην", Lemma: "ἄγω", Key: "a)/gw", Analysis: "pres inf act (doric aeolic)", Source: "Morpheus", EntryIDs: []string{"ago"}},
		{Form: "ὠκάς", Lemma: "ἀκή", Key: "a)kh/", Analysis: "fem acc pl", Source: "Morpheus", EntryIDs: []string{"ake"}},
	}}
	e, err := New(posFixtureJSON(t, d))
	if err != nil {
		t.Fatal(err)
	}
	w := e.analyzeWord("o-ka", Options{Limit: 500, PartOfSpeech: "all"}, false)
	good, bad := map[string]bool{}, map[string]bool{}
	for _, m := range w.Matches {
		good[m.Form] = true
		if m.MorphologyReview != "" {
			t.Fatal("doubt leaked", m)
		}
	}
	for _, m := range w.DoubtfulMatches {
		bad[m.Form] = true
		if m.MorphologyReview == "" {
			t.Fatal("no reason", m)
		}
	}
	for _, s := range []string{"ὦλκα", "ὤργα"} {
		if !good[s] || bad[s] {
			t.Fatalf("valid variant lost: %s", s)
		}
	}
	for _, s := range []string{"ῶκα", "ὤγην", "ὠκάς"} {
		if good[s] || !bad[s] {
			t.Fatalf("unreviewed vowel change: %s", s)
		}
	}
	if w.Statistics.DoubtfulEntries != len(w.DoubtfulMatches) {
		t.Fatal("bad counts")
	}
	p := e.analyzeWord("o-ka", Options{Limit: 1, PartOfSpeech: "all"}, false)
	if !reflect.DeepEqual(w.DoubtfulMatches, p.DoubtfulMatches) || w.TotalMatches != p.TotalMatches {
		t.Fatal("pagination changed review")
	}
	// The same written form may have a valid verbal clause and a doubtful nominal clause.
	f := FormRecord{Form: "ὤργα", Lemma: "ὀργάω", Source: "Morpheus", Analysis: "imperf ind act 3rd sg; fem nom sg"}
	a, b, ok, doubt, _, _ := e.reviewMorpheus(f, f.Analysis, posVerb|posNominal)
	if !ok || !doubt || a != "imperf ind act 3rd sg" || b != "fem nom sg" {
		t.Fatal(a, b, ok, doubt)
	}
}
