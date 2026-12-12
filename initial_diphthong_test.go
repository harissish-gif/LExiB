package engine

import "testing"

// The reported a-ko-ro case is present in the bundled sources: LSJ n2379
// has headword αἶκλον and Morpheus has the surface form ἄικλον. Preserve
// their retrieval and exact-rule compatibility independently of UI paging.
func TestInitialAIDiphthongAiklon(t *testing.T) {
	for _, tc := range []struct {
		name, greek string
	}{
		{"LSJ_headword", "αἶκλον"},
		{"Morpheus_surface_form", "ἄικλον"},
		{"LSJ_decomposed_marks", "αι\u0313\u0342κλον"},
		{"Morpheus_decomposed_marks", "α\u0313\u0301ικλον"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phones, ok := greekPhonemes(tc.greek)
			if !ok || phones != "aiklon" {
				t.Fatalf("greekPhonemes(%q) = %q, %v; want aiklon, true", tc.greek, phones, ok)
			}
			labels := mustLabels(t, "a-ko-ro")
			assertIndexContains(t, phones, labels)
			trace, _, accepted := matchTokens(phones, labels, false)
			if !accepted {
				t.Fatalf("initial ai in %q must be compatible with a-ko-ro", tc.greek)
			}
			seen := make(map[string]bool)
			for _, r := range trace {
				seen[r.ID] = true
			}
			for _, id := range []string{"4", "7", "3", "6"} {
				if !seen[id] {
					t.Errorf("missing required rule %s in a-ko-ro → /aiklon/: %#v", id, trace)
				}
			}
		})
	}
}

// LSJ also records the explicitly diaeretic alternative ἄϊκλον in the entry
// text. Its hiatus cannot be collapsed by the omitted-diphthong-i rule.
func TestInitialAiklonDiaeresisRetainsI(t *testing.T) {
	for _, tc := range []struct {
		name, greek string
	}{
		{"precomposed", "ἄϊκλον"},
		{"decomposed", "α\u0313\u0301ι\u0308κλον"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phones, ok := greekPhonemes(tc.greek)
			if !ok || phones != "a:iklon" {
				t.Fatalf("greekPhonemes(%q) = %q, %v; want a:iklon, true", tc.greek, phones, ok)
			}
			if _, _, accepted := matchTokens(phones, mustLabels(t, "a-ko-ro"), false); accepted {
				t.Errorf("a-ko-ro must not erase the explicit hiatus in %q", tc.greek)
			}
			labels := mustLabels(t, "a-i-ko-ro")
			if _, _, accepted := matchTokens(phones, labels, false); !accepted {
				t.Errorf("a-i-ko-ro must retain both vowels of %q", tc.greek)
			}
			assertIndexContains(t, phones, labels)
		})
	}
}
