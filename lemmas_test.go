package engine

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestLemmaGroupsCollectNonAdjacentFormsAndPreserveHomonyms(t *testing.T) {
	// These are grouping fixtures, not lexical records added to the application.
	matches := []Match{
		{Form: "ἀγρός", Lemma: "ἀγρός", LemmaKey: "a)gro/s", Phonetic: "agros", Sources: []string{"LSJ"}, EntryIDs: []string{"agros-entry"}, Analysis: "nom sg", Score: 1},
		{Form: "ἦ", Lemma: "ἦ", LemmaKey: "h)=1", Sources: []string{"LSJ"}, EntryIDs: []string{"eta-1"}},
		{Form: "ἀγροῦ", Lemma: "ἀγρός", LemmaKey: "a)gro/s", Phonetic: "agrou", Sources: []string{"Morpheus", "LSJ"}, EntryIDs: []string{"agros-entry"}, Analysis: "gen sg", Score: 2},
		{Form: "ἦ", Lemma: "ἦ", LemmaKey: "h)=2", Sources: []string{"LSJ"}, EntryIDs: []string{"eta-2"}},
		{Form: "ἦ", Lemma: "ἦ", LemmaKey: "hesychius:eta:1", Sources: []string{"Hesychius"}, EntryIDs: []string{"hesychius:eta:1"}},
	}
	before, _ := json.Marshal(matches)
	e := &Engine{}
	groups := e.groupLemmas(matches)
	if len(groups) != 4 {
		t.Fatalf("distinct lemma identities were merged or split: %+v", groups)
	}
	agros := groups[0]
	if agros.Lemma != "ἀγρός" || agros.FormCount != 2 || agros.MatchCount != 2 || !agros.LemmaKnown {
		t.Fatalf("expected one lemma with its two compatible forms: %+v", agros)
	}
	if agros.Forms[0].Form != "ἀγρός" || agros.Forms[1].Form != "ἀγροῦ" || agros.Forms[1].FirstMatchOffset != 2 {
		t.Fatalf("a form on a later raw-result page was lost or misplaced: %+v", agros.Forms)
	}
	if agros.Forms[1].Analysis != "gen sg" || !reflect.DeepEqual(agros.Sources, []string{"LSJ", "Morpheus"}) {
		t.Fatal("grouping lost morphology or attribution")
	}
	seen := map[string]bool{}
	for _, group := range groups {
		if seen[group.ID] {
			t.Fatal("homonyms share a group ID")
		}
		seen[group.ID] = true
		if group.Etymology.Status != "unavailable" {
			t.Fatal("a missing source produced an invented etymology")
		}
	}
	after, _ := json.Marshal(matches)
	if string(before) != string(after) {
		t.Fatal("building the lemma view mutated original lexical results")
	}
}

func TestLemmaGroupsRemainCompleteAcrossAllResultPages(t *testing.T) {
	e := statisticsFixture(t)
	all := e.analyzeWord("pa-ta", Options{Limit: 500, PartOfSpeech: "all"}, false)
	if len(all.LemmaGroups) == 0 || all.TotalLemmas != len(all.LemmaGroups) {
		t.Fatal("compatible results have no lemma index")
	}
	for _, offset := range []int{0, 1, 3, 500} {
		page := e.analyzeWord("pa-ta", Options{Limit: 1, Offset: offset, PartOfSpeech: "all"}, false)
		if !reflect.DeepEqual(page.LemmaGroups, all.LemmaGroups) || page.TotalLemmas != all.TotalLemmas {
			t.Fatalf("raw page offset %d changed or truncated the lemma index", offset)
		}
	}
	count := 0
	for _, group := range all.LemmaGroups {
		count += group.MatchCount
		for _, form := range group.Forms {
			match := all.Matches[form.FirstMatchOffset]
			if match.Form != form.Form || match.LemmaKey != group.LemmaKey {
				t.Fatal("a lemma form points to a different lexical identity")
			}
			if len(form.MatchOffsets) != form.MatchCount || form.MatchOffsets[0] != form.FirstMatchOffset {
				t.Fatal("a lemma form lost the offsets needed for its full original details")
			}
			for _, offset := range form.MatchOffsets {
				if all.Matches[offset].Form != form.Form || all.Matches[offset].LemmaKey != group.LemmaKey {
					t.Fatal("a form detail points to another result identity")
				}
			}
		}
	}
	if count != all.TotalMatches {
		t.Fatal("lemma grouping duplicated or lost compatible entries")
	}
	blocked := e.analyzeWord("*47", Options{Limit: 1}, false)
	if blocked.LemmaGroups == nil || len(blocked.LemmaGroups) != 0 || blocked.TotalLemmas != 0 {
		t.Fatal("an unanalysable sign acquired a lemma")
	}
}

func TestLemmaFormRetainsNonAdjacentDetailOffsets(t *testing.T) {
	// Independent source analyses of the same form must remain reachable inside
	// its lemma even when they are not next to one another in the ranked results.
	matches := []Match{
		{Form: "ἀγρός", Lemma: "ἀγρός", LemmaKey: "a)gro/s", Analysis: "first analysis", Note: "first note"},
		{Form: "ἄκρος", Lemma: "ἄκρος", LemmaKey: "a)/kros", Analysis: "another lemma"},
		{Form: "ἀγρός", Lemma: "ἀγρός", LemmaKey: "a)gro/s", Analysis: "second analysis", Note: "second note"},
	}
	before, _ := json.Marshal(matches)
	groups := (&Engine{}).groupLemmas(matches)
	if len(groups) != 2 || groups[0].FormCount != 1 || groups[0].MatchCount != 2 {
		t.Fatalf("unexpected grouped identities: %+v", groups)
	}
	form := groups[0].Forms[0]
	if form.FirstMatchOffset != 0 || !reflect.DeepEqual(form.MatchOffsets, []int{0, 2}) || form.MatchCount != 2 {
		t.Fatalf("nonadjacent details became unreachable: %+v", form)
	}
	if matches[form.MatchOffsets[0]].Note != "first note" || matches[form.MatchOffsets[1]].Note != "second note" {
		t.Fatal("detail offsets no longer identify both original analyses")
	}
	after, _ := json.Marshal(matches)
	if string(before) != string(after) {
		t.Fatal("indexing inline details changed the original results")
	}
}

func TestLemmaFallbackKeepsIndependentEntriesAndUnknownLemmas(t *testing.T) {
	e := &Engine{}
	groups := e.groupLemmas([]Match{
		{Form: "τύπος", Lemma: "τύπος", EntryIDs: []string{"entry-1"}, Sources: []string{"LSJ"}},
		{Form: "τύπου", Lemma: "τύπος", EntryIDs: []string{"entry-1"}, Sources: []string{"LSJ"}},
		{Form: "τύπος", Lemma: "τύπος", EntryIDs: []string{"entry-2"}, Sources: []string{"LSJ"}},
		{Form: "α", Sources: []string{"Morpheus"}},
		{Form: "β", Sources: []string{"Morpheus"}},
	})
	if len(groups) != 4 || groups[0].FormCount != 2 || groups[1].FormCount != 1 {
		t.Fatalf("missing lemma keys erased entry identities: %+v", groups)
	}
	if groups[2].LemmaKnown || groups[3].LemmaKnown || groups[2].ID == groups[3].ID {
		t.Fatal("unknown lemmas were fabricated or coalesced")
	}
}
