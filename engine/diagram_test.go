package engine

import (
	"reflect"
	"strings"
	"testing"
)

func diagramFor(t *testing.T, word string, experimental bool) Diagram {
	t.Helper()
	tokens, _ := parseWord(word)
	return buildDiagram(tokens, experimental)
}

func diagramSlot(t *testing.T, d Diagram, label string) DiagramSlot {
	t.Helper()
	for _, slot := range d.Slots {
		if slot.Label == label {
			return slot
		}
	}
	t.Fatalf("diagram has no slot %q: %#v", label, d.Slots)
	return DiagramSlot{}
}

func TestDiagramReferencePaTa(t *testing.T) {
	d := diagramFor(t, "pa-ta", false)
	labels := []string{}
	for _, s := range d.Slots {
		labels = append(labels, s.Label)
	}
	if want := []string{"S", "P", "A", "X", "T", "A", "Y"}; !reflect.DeepEqual(labels, want) {
		t.Fatalf("reference slots = %v, want %v", labels, want)
	}
	if want := []DiagramGroup{{Label: "pa", Start: 1, End: 2}, {Label: "ta", Start: 4, End: 5}}; !reflect.DeepEqual(d.Groups, want) {
		t.Errorf("syllable brackets = %#v, want %#v", d.Groups, want)
	}
	// Check by position: both A slots must be present and correct despite
	// sharing the same display label.
	for index, want := range [][]string{
		{"s", "∅"}, {"p", "b", "pʰ"}, {"a", "ā", "ai"},
		{"r", "l", "m", "n", "s", "w", "j", "z", "same C", "∅"}, {"t", "tʰ"}, {"a", "ā", "ai"}, {"r", "n", "s", "ns", "ks", "ps", "kʷs", "∅"},
	} {
		if got := d.Slots[index].Values; !reflect.DeepEqual(got, want) {
			t.Errorf("slot %d (%s) values = %v, want %v", index, d.Slots[index].Label, got, want)
		}
	}
	for _, label := range []string{"S", "X", "Y"} {
		if !diagramSlot(t, d, label).Optional {
			t.Errorf("%s must be explicitly optional", label)
		}
	}
	if d.Status != "ready" || len(d.Notes) == 0 {
		t.Errorf("missing readiness/conditional schema explanation: %#v", d)
	}
}

func TestDiagramConsonantAndVowelConstraints(t *testing.T) {
	for _, tc := range []struct {
		word, label string
		want        []string
	}{
		{"ta", "T", []string{"t", "tʰ"}},
		{"da", "D", []string{"d"}},
		{"qa", "Q", []string{"kʷ", "gʷ", "kʷʰ"}},
		{"ka", "K", []string{"k", "g", "kʰ"}},
		{"ra", "R", []string{"r", "l"}},
		{"u", "U", []string{"u", "ū"}},
		{"i", "I", []string{"i", "ī"}},
		{"e", "E", []string{"e", "ē", "ei"}},
	} {
		t.Run(tc.word, func(t *testing.T) {
			if got := diagramSlot(t, diagramFor(t, tc.word, false), tc.label).Values; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("values = %v, want %v", got, tc.want)
			}
		})
	}
	// Quantity belongs to each written vowel, never a collapse of two signs.
	if d := diagramFor(t, "a-a", false); len(d.Groups) != 2 || d.Groups[0].Start == d.Groups[1].Start {
		t.Errorf("a-a must retain two distinct vowel slots: %#v", d)
	}
}

func TestDiagramOmissionsRespectFollowingCluster(t *testing.T) {
	for _, tc := range []struct {
		word string
		want []string
	}{
		{"a-ta", []string{"r", "l", "m", "n", "s", "w", "j", "z", "same C", "∅"}},
		{"a-na", []string{"r", "l", "w", "j", "same C", "∅"}},
		{"a-wa", []string{"r", "l", "same C", "∅"}},
		{"a-ra", []string{"same C", "∅"}},
		{"a-sa", []string{"r", "l", "m", "n", "w", "j", "same C", "∅"}},
		{"a-a", nil},
		{"a-*47", nil},
	} {
		t.Run(tc.word, func(t *testing.T) {
			d := diagramFor(t, tc.word, false)
			var got []string
			for _, slot := range d.Slots {
				if slot.Label == "X" {
					got = slot.Values
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("omissions = %v, want %v", got, tc.want)
			}
		})
	}
	d := diagramFor(t, "pa-ta-ka", false)
	xPositions := []int{}
	for index, slot := range d.Slots {
		if slot.Label == "X" {
			xPositions = append(xPositions, index)
			if !slot.Optional {
				t.Errorf("X at position %d must be optional", index)
			}
		}
	}
	if want := []int{3, 6}; !reflect.DeepEqual(xPositions, want) {
		t.Errorf("multiple boundaries must retain separate positions with plain X labels: %v, want %v", xPositions, want)
	}
}

func TestDiagramRepeatedVowelsHavePlainLabelsAndSeparateGroups(t *testing.T) {
	for _, tc := range []struct {
		word string
		want []string
	}{
		{"a-a", []string{"A", "A"}},
		{"o-po-ro", []string{"O", "O", "O"}},
		{"ti-ri-po", []string{"I", "I", "O"}},
	} {
		t.Run(tc.word, func(t *testing.T) {
			d := diagramFor(t, tc.word, false)
			labels := []string{}
			for _, group := range d.Groups {
				for i := group.Start; i <= group.End; i++ {
					if d.Slots[i].Kind == "vowel" {
						labels = append(labels, d.Slots[i].Label)
					}
				}
			}
			if !reflect.DeepEqual(labels, tc.want) {
				t.Errorf("vowels within syllable groups = %v, want %v", labels, tc.want)
			}
			for _, slot := range d.Slots {
				if (slot.Kind == "vowel" || slot.Kind == "optional") && strings.ContainsAny(slot.Label, "0123456789₀₁₂₃₄₅₆₇₈₉") {
					t.Errorf("positional label must not have a number: %q", slot.Label)
				}
			}
		})
	}
}

func TestDiagramSpecialSignsRemainCoupled(t *testing.T) {
	for _, tc := range []struct {
		word, label string
		want        []string
	}{
		{"pte", "PTE", []string{"pte", "pʰtʰe"}},
		{"pu2", "PU₂", []string{"pʰu"}},
		{"dwo", "DWO", []string{"dwo", "duwo", "duo"}},
		{"a2", "A₂", []string{"ha", "a"}},
		{"ra2", "RA₂", []string{"rra", "lla"}},
		{"ra3", "RA₃", []string{"rai", "lai"}},
	} {
		t.Run(tc.word, func(t *testing.T) {
			d := diagramFor(t, tc.word, false)
			slot := diagramSlot(t, d, tc.label)
			if slot.Kind != "special" || !reflect.DeepEqual(slot.Values, tc.want) {
				t.Errorf("special slot = %#v, want coupled %v", slot, tc.want)
			}
			if len(d.Groups) != 1 || d.Groups[0].Start != d.Groups[0].End {
				t.Errorf("special values must occupy one coupled slot: %#v", d.Groups)
			}
		})
	}
}

func TestDiagramUnknownAndExperimentalValues(t *testing.T) {
	for _, word := range []string{"*19", "*34", "*47", "*49", "*89", "nonsense"} {
		for _, experimental := range []bool{false, true} {
			d := diagramFor(t, word, experimental)
			if d.Status != "blocked" || len(d.Slots) != 1 || d.Slots[0].Kind != "unknown" || !reflect.DeepEqual(d.Slots[0].Values, []string{"?"}) {
				t.Errorf("%s experimental=%v must remain unresolved: %#v", word, experimental, d)
			}
		}
	}
	for _, word := range []string{"*22", "*56", "*65"} {
		if d := diagramFor(t, word, false); d.Status != "blocked" {
			t.Errorf("%s must require experimental mode", word)
		}
		if d := diagramFor(t, word, true); d.Status != "experimental" {
			t.Errorf("%s must clearly mark the experimental diagram", word)
		}
	}
	// The source discusses aspirated voiced mb(h), but the matcher only
	// implements mbi/mba. Do not copy unsupported Sign.Values into the schema.
	d := diagramFor(t, "*22", true)
	if got := diagramSlot(t, d, "*22").Values; !reflect.DeepEqual(got, []string{"mbi"}) {
		t.Errorf("experimental values must be exactly the implemented arcs: %v", got)
	}
}

func TestDiagramGreekGlideAbsenceIsExplicit(t *testing.T) {
	for _, tc := range []struct {
		word, label string
		optional    bool
	}{
		{"i-ja", "J", true}, {"a-ja", "J", true}, {"u-ja", "J", false},
		{"u-wa", "W", true}, {"a-wa", "W", true}, {"ja", "J", false}, {"wa", "W", true},
	} {
		t.Run(tc.word, func(t *testing.T) {
			if got := diagramSlot(t, diagramFor(t, tc.word, false), tc.label); got.Optional != tc.optional {
				t.Errorf("optional=%v, want %v for %#v", got.Optional, tc.optional, got)
			}
		})
	}
}

func TestDiagramEmptyLongAndGroupBounds(t *testing.T) {
	if d := buildDiagram(nil, false); d.Status != "empty" || len(d.Slots) != 0 || len(d.Groups) != 0 {
		t.Errorf("unexpected empty diagram: %#v", d)
	}
	long := strings.TrimSuffix(strings.Repeat("pa-", 30), "-")
	d := diagramFor(t, long, false)
	if d.Status != "blocked" || len(d.Groups) != 24 || d.Slots[len(d.Slots)-1].Label != "…" {
		t.Errorf("long diagram must be bounded and clearly blocked: status=%s, groups=%d", d.Status, len(d.Groups))
	}
	for _, word := range []string{"pa-ta", "ti-ri-po", "a2-ra3-wo", "e-ke-qe", "a-*47-ta", long} {
		d := diagramFor(t, word, false)
		lastEnd := -1
		for _, g := range d.Groups {
			if g.Start < 0 || g.End < g.Start || g.End >= len(d.Slots) || g.Start <= lastEnd {
				t.Errorf("%s has invalid or overlapping group %#v with %d slots", word, g, len(d.Slots))
			}
			lastEnd = g.End
		}
	}
}
