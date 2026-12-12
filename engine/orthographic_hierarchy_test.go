package engine

import (
	"reflect"
	"strings"
	"testing"
)

// Independently specified 5×5 contract from LB rules(2).docx §3 general rule:
// stop > fricative > nasal > glide > liquid. These are artificial compatibility
// probes, not invented dictionary entries or claims of lexical attestation.
// Different representatives within each class avoid the geminate exception.
func TestNewHierarchyInternalSpellingMatrix(t *testing.T) {
	first := []string{"k", "s", "m", "w", "r"}
	second := []string{"t", "z", "n", "j", "l"}
	secondSign := []string{"ta", "za", "na", "ja", "ra"}
	plenary := [][]bool{
		{true, true, true, true, true},
		{false, true, true, true, true},
		{false, false, true, true, true},
		{false, false, false, true, true},
		{false, false, false, false, true},
	}
	for a, c1 := range first {
		for b, c2 := range second {
			phones := "a" + c1 + c2 + "a"
			full := "a-" + c1 + "a-" + secondSign[b]
			partial := "a-" + secondSign[b]
			t.Run(c1+c2, func(t *testing.T) {
				for _, tc := range []struct {
					spelling string
					want     bool
				}{{full, plenary[a][b]}, {partial, !plenary[a][b]}} {
					labels := mustLabels(t, tc.spelling)
					trace, _, accepted := matchTokens(phones, labels, false)
					if accepted != tc.want {
						t.Errorf("/%s/ → %s: accepted=%v, want=%v; trace=%v", phones, tc.spelling, accepted, tc.want, trace)
					}
					if accepted {
						assertIndexContains(t, phones, labels)
					}
				}
			})
		}
	}
}

func TestHierarchyKeepsExplicitSourceExceptions(t *testing.T) {
	cases := []struct {
		spelling, phones string
		want             bool
	}{
		// Initial S scope is retained as the explicit 1.5.1 schema permits.
		{"ka", "ska", true}, {"ka", "nka", false}, {"ka", "rka", false}, {"ka", "wka", false},
		// Exact geminates are not two unequal consonants of equal strength.
		{"a-ka", "akka", true}, {"a-ka-ka", "akka", false},
		{"a-sa", "assa", true}, {"a-sa-sa", "assa", false},
		{"a-ma", "amma", true}, {"a-ma-ma", "amma", false},
		{"a-ra", "arra", true}, {"a-ra-ra", "arra", false},
		// Existing final clusters retain left-copying and the shorter option.
		{"to-ra-ka", "TOraks", true}, {"to-ra", "TOraks", true}, {"to-ra-ki", "TOraks", false},
		// Special values stay indivisible under their own explicit rules.
		{"ra2", "rra", true}, {"pte", "pte", true}, {"dwo", "dwo", true},
		// The new iff removes the unsourced old full liquid-before-stop path.
		{"ka-ko", "Kalkos", true}, {"ka-ra-ko", "Kalkos", false},
		// The new hierarchy also forbids the old unconditional C+j extension.
		{"a-ja", "arja", true}, {"a-ri-ja", "arja", false},
		// Full-liquid spellings with real vowels remain valid, independently.
		{"ka-ra-ko", "Karako", true}, {"a-ri-ja", "aria", true},
		// q stays one stop; it is not silently split into k + w.
		{"qa", "qa", true}, {"ku-wa", "qa", false}, {"ku-wa", "kwa", true},
	}
	for _, tc := range cases {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			trace, _, accepted := matchTokens(tc.phones, labels, false)
			if accepted != tc.want {
				t.Fatalf("accepted=%v want=%v; trace=%v", accepted, tc.want, trace)
			}
			if accepted {
				assertIndexContains(t, tc.phones, labels)
			}
		})
	}
}

func TestZNewPalatalizedLabiovelarValues(t *testing.T) {
	for _, v := range []string{"a", "e", "o"} {
		label := "z" + v
		sign, ok := resolveSign(label)
		if !ok {
			t.Fatalf("missing sign %s", label)
		}
		want := []string{"z" + v, "kj" + v, "gj" + v, "dj" + v, "kʷj" + v, "gʷj" + v}
		if !reflect.DeepEqual(sign.Values, want) {
			t.Errorf("%s values=%v want=%v", label, sign.Values, want)
		}
		if got := diagramSlot(t, diagramFor(t, label, false), "Z").Values; !reflect.DeepEqual(got, []string{"z", "kj", "gj", "dj", "kʷj", "gʷj"}) {
			t.Errorf("%s diagram omitted corrected j: %v", label, got)
		}
		for _, prefix := range []string{"kj", "gj", "dj", "qj", "Qj", "ki", "gi", "Ki", "di", "pi", "bi", "Pi", "z"} {
			phones := prefix + v
			labels := mustLabels(t, label)
			if _, _, accepted := matchTokens(phones, labels, false); !accepted {
				t.Errorf("%s must accept supplied source/output /%s/", label, phones)
			} else {
				assertIndexContains(t, phones, labels)
			}
		}
		for _, prefix := range []string{"q", "Q", "F", "kw", "gw", "k", "g", "d", "p", "b", "P"} {
			if trace, _, accepted := matchTokens(prefix+v, mustLabels(t, label), false); accepted {
				t.Errorf("%s accepted obsolete/unpalatalized /%s%s/: %v", label, prefix, v, trace)
			}
		}
		previews := map[string]string{}
		for _, preview := range literalReadings([]Sign{sign}, false) {
			previews[preview.Phonetic] = preview.Greek
		}
		for _, prefix := range []string{"ki", "gi", "Ki", "di", "pi", "bi", "Pi"} {
			// Preserve the existing Greek-output previews with their explicit i;
			// the new source values do not license a generic j→zero path here.
			phone := displayPhonemes(prefix + v)
			if greek, exists := previews[phone]; !exists || !strings.Contains(greek, "ι") {
				t.Errorf("%s is missing a Greek-output preview with i: %s (%q)", label, phone, greek)
			}
		}
	}
	// z has multiple starting classes. The schematic union must allow s
	// before the k/g/d/q+j alternatives, but not imply s+literal-z omission.
	for _, tc := range []struct {
		phones string
		want   bool
	}{{"skia", true}, {"sza", false}} {
		_, _, accepted := matchTokens(tc.phones, mustLabels(t, "za"), false)
		if accepted != tc.want {
			t.Errorf("initial /%s/ → za: accepted=%v want=%v", tc.phones, accepted, tc.want)
		}
	}
	if got := diagramSlot(t, diagramFor(t, "za", false), "S").Values; !reflect.DeepEqual(got, []string{"s", "∅"}) {
		t.Errorf("z source alternatives require conditional initial S: %v", got)
	}
}

// Corrected z source sequences end in j. Their outgoing hierarchy comparison
// cannot use the initial stop after the complete sequence has been consumed.
func TestZSourceSequenceOutgoingBoundary(t *testing.T) {
	for _, tc := range []struct {
		spelling, phones string
		want             bool
	}{
		{"a-za-ta", "aqjta", false}, {"a-za-ta", "akjta", false},
		{"a-za-ta", "aQjta", false}, {"a-za-ta", "agjta", false},
		{"a-za-ra", "aqjra", true}, {"a-za-ra", "akjra", true},
		{"a-za-ra", "aQjra", true}, {"a-za-ra", "agjra", true},
		// With j omitted before a stronger stop, its preceding stop survives
		// independently; it is no longer the complete /qj/ alternative of z.
		{"a-qa-ta", "aqjta", true}, {"a-ka-ta", "akjta", true},
		// The same boundary applies before a written, later-lost glide.
		{"a-za-ja", "aqja", false}, {"a-za-wa", "aqja", true},
		// Preserve the inherited Greek-column mapping, distinct from source j.
		{"a-za-ta", "akita", true},
	} {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			trace, _, accepted := matchTokens(tc.phones, labels, false)
			if accepted != tc.want {
				t.Errorf("accepted=%v want=%v; trace=%v", accepted, tc.want, trace)
			}
			if accepted {
				assertIndexContains(t, tc.phones, labels)
			}
		})
	}
}
