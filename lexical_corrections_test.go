package engine

import (
	"reflect"
	"strings"
	"testing"
)

func TestReviewedLexicalCorrections(t *testing.T) {
	d := dataFile{Meta: map[string]any{}, Entries: []EntryRecord{
		{ID: "n14816", Headword: "ἀργός", Key: "a)rgo/s1"},
		{ID: "n14817", Headword: "ἀργός", Key: "a)rgo/s2"},
		{ID: "n74764", Headword: "ὀργάω", Key: "o)rga/w"},
		{ID: "n75470", Headword: "ὀρχάς", Key: "o)rxa/s1"},
		{ID: "n75471", Headword: "ὀρχάς", Key: "o)rxa/s2"},
	}, Forms: []FormRecord{
		{Form: "ὠργᾷ", Lemma: "ἀργός", Key: "a)rgo/s1", Source: "Morpheus", EntryIDs: []string{"n14816"}},
		{Form: "ὠργᾷ", Lemma: "ἀργός", Key: "a)rgo/s2", Source: "Morpheus", EntryIDs: []string{"n14817"}},
		{Form: "ἀργᾷ", Lemma: "ἀργός", Key: "a)rgo/s1", Source: "Morpheus", EntryIDs: []string{"n14816"}},
		{Form: "ὤργα", Lemma: "ὀργάω", Key: "o)rga/w", Source: "Morpheus", Analysis: "imperf ind act 3rd sg", EntryIDs: []string{"n74764"}},
		{Form: "ὀρχάς", Lemma: "ὀρχάς", Key: "o)rxa/s", Source: "Morpheus", EntryIDs: []string{"n75470"}, Analysis: "fem nom sg; fem nom sg"},
		{Form: "ὀρχάς", Lemma: "ὀρχάς", Key: "o)rxa/s1", Source: "Morpheus", EntryIDs: []string{"n75470"}, Analysis: "fem acc pl"},
	}}
	e, err := New(posFixtureJSON(t, d))
	if err != nil {
		t.Fatal(err)
	}
	if e.data.Meta["morpheusReviewedExclusions"] != 2 {
		t.Fatal(e.data.Meta)
	}
	word := e.analyzeWord("o-ka", Options{Limit: 500, PartOfSpeech: "all"}, false)
	count := 0
	keep := false
	for _, m := range word.Matches {
		if m.Form == "ὠργᾷ" && m.Lemma == "ἀργός" {
			t.Fatal("rejected link survived")
		}
		if m.Form == "ὤργα" && m.Lemma == "ὀργάω" {
			keep = true
		}
		if m.Form == "ὀρχάς" {
			count++
			if m.LemmaKey == "o)rxa/s1" && (!strings.Contains(m.Analysis, "fem nom sg") || !strings.Contains(m.Analysis, "fem acc pl") || strings.Count(m.Analysis, "fem nom sg") != 1) {
				t.Fatalf("analysis lost or repeated: %+v", m)
			}
		}
	}
	if !keep || count != 2 {
		t.Fatalf("expected the valid verb and two homonyms, got %+v", word.Matches)
	}
	search := e.Search("ὀρχάς", 100).(SearchResult)
	if search.Total != 2 {
		t.Fatalf("dictionary search duplicates: %+v", search)
	}
	for _, m := range e.Search("ὠργᾷ", 100).(SearchResult).Results {
		if m.Form == "ὠργᾷ" && m.Lemma == "ἀργός" {
			t.Fatal("rejected link leaked to search")
		}
	}
	valid := false
	for _, m := range e.analyzeWord("a-ka", Options{Limit: 500}, false).Matches {
		if m.Form == "ἀργᾷ" && m.Lemma == "ἀργός" {
			valid = true
		}
	}
	if !valid {
		t.Fatal("valid form lost")
	}
	page := e.analyzeWord("o-ka", Options{Limit: 1, Offset: 1}, false)
	if !reflect.DeepEqual(page.LemmaGroups, word.LemmaGroups) {
		t.Fatal("grouping changes with pagination")
	}
}

func TestCanonicalLexicalIdentityDoesNotMergeAmbiguousLinks(t *testing.T) {
	e := &Engine{entries: map[string]int{"a": 0, "b": 1}, data: dataFile{Entries: []EntryRecord{{ID: "a", Headword: "ὀρχάς", Key: "o)rxa/s1", Source: "LSJ"}, {ID: "b", Headword: "ὀρχάς", Key: "o)rxa/s2", Source: "LSJ"}}}}
	for _, f := range []FormRecord{
		{Lemma: "ὀρχάς", Key: "o)rxa/s2", Source: "Morpheus", EntryIDs: []string{"a"}},
		{Lemma: "ὀρχάς", Key: "o)rxa/s", Source: "Morpheus", EntryIDs: []string{"a", "b"}},
		{Lemma: "συνόρχας", Key: "o)rxa/s", Source: "Morpheus", EntryIDs: []string{"a"}},
	} {
		lemma, key := e.canonicalLemma(f)
		if lemma != f.Lemma || key != f.Key {
			t.Fatal("ambiguous or different identity was merged", f)
		}
	}
	if canonicalFormKey("ὀρχάς") != canonicalFormKey("ο\u0313ρχα\u0301ς") || canonicalFormKey("ὀρχάς") == canonicalFormKey("ὁρχάς") {
		t.Fatal("Unicode canonical equivalence or breathing lost")
	}
}
