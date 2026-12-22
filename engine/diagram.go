package engine

import (
	"fmt"
	"strings"
)

// Diagram is a compact rule schema for a spelling, not an enumeration of
// reconstructions. In particular its choices are not independent factors:
// matchTokens remains the authority on auxiliary vowels and cluster omissions.
type Diagram struct {
	Slots  []DiagramSlot  `json:"slots"`
	Groups []DiagramGroup `json:"groups"`
	Notes  []string       `json:"notes"`
	Status string         `json:"status"`
}

type DiagramSlot struct {
	Label     string   `json:"label"`
	Kind      string   `json:"kind"`
	Values    []string `json:"values"`
	Greek     []string `json:"greek,omitempty"`
	Optional  bool     `json:"optional"`
	Auxiliary bool     `json:"auxiliary,omitempty"`
	Note      string   `json:"note,omitempty"`
	Rules     []string `json:"rules,omitempty"`
}

// Start and End are zero-based, inclusive slot indices. Only slots belonging
// to the written syllabogram lie inside its bracket; restored sounds do not.
type DiagramGroup struct {
	Label string `json:"label"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

func buildDiagram(tokens []Sign, experimental bool) Diagram {
	d := Diagram{Slots: []DiagramSlot{}, Groups: []DiagramGroup{}, Notes: []string{}, Status: "empty"}
	if len(tokens) == 0 {
		return d
	}
	d.Status = "ready"
	// The analyser declines words longer than 24 signs. Keep their diagram
	// bounded too, while making the preserved but undisplayed remainder clear.
	omitted := 0
	if len(tokens) > 24 {
		omitted = len(tokens) - 24
		tokens = tokens[:24]
		d.Status = "blocked"
		d.Notes = append(d.Notes, "Diagram shows the first 24 signs. The term exceeds the analysis limit and is not checked against dictionaries.")
	}
	phones := make([][]string, len(tokens))
	for i, s := range tokens {
		phones[i] = diagramSignPhones(s, experimental)
		if len(phones[i]) == 0 {
			d.Status = "blocked"
		} else if s.Category == "unknown" && d.Status != "blocked" {
			d.Status = "experimental"
		}
	}
	boundaries := make([][]string, len(tokens))
	for i := 1; i < len(tokens); i++ {
		if len(phones[i-1]) > 0 {
			boundaries[i] = diagramOmissions(phones[i])
		}
	}
	// S follows the supplied illustration's common initial /s/ option. This is
	// intentionally not an exhaustive list of every initial epsilon path.
	for _, phone := range phones[0] {
		if len(phone) > 0 && stop(phone[0]) {
			d.Slots = append(d.Slots, DiagramSlot{
				Label: "S", Kind: "optional", Values: []string{"s", "∅"}, Optional: true, Rules: []string{"7"},
				Note: "Optional initial /s/ only before p, b, pʰ, t, d, tʰ, k, g, kʰ, kʷ, gʷ, kʷʰ. For complex signs this applies only to values beginning with a stop.",
			})
			break
		}
	}
	for i, sign := range tokens {
		if len(boundaries[i]) > 0 {
			d.Slots = append(d.Slots, DiagramSlot{
				Label: "X", Kind: "optional", Values: boundaries[i], Optional: true, Rules: []string{"7"},
				Note: "X = ∅, exactly the same following consonant (gemination), or a consonant of lower orthographic strength: stop > fricative > nasal > glide > liquid. Choices depend on the actual cluster. “same C” depends on the selected following consonant.",
			})
		}
		start := len(d.Slots)
		if len(phones[i]) == 0 {
			d.Slots = append(d.Slots, DiagramSlot{
				Label: sign.Label, Kind: "unknown", Values: []string{"?"},
				Note: "No active, sufficiently established phonetic value. " + sign.Note,
			})
		} else if c, v, ok := tokenCV(sign.Label); ok && sign.Category != "unknown" {
			values := diagramConsonantValues(c)
			cs := DiagramSlot{Label: strings.ToUpper(string(c)), Kind: "consonant", Values: values, Greek: consonantGreekEquivalents(c), Rules: []string{"1", "3"}, Note: sign.Note}
			if c == 'w' {
				cs.Values = append(cs.Values, "∅")
				cs.Optional = true
				cs.Rules = append(cs.Rules, "5")
				cs.Note += " ∅ concerns the Greek equivalent in the revised table, not arbitrary omission of the written vowel."
			}
			if c == 'j' {
				cs.Rules = append(cs.Rules, "5")
				cs.Note += " Phonetic value j. Greek equivalent: ∅ after i; ι after another real vowel. After a consonant or initially it is unspecified."
				if i > 0 {
					for _, prev := range phones[i-1] {
						if len(prev) == 0 {
							continue
						}
						v := vowel(prev[len(prev)-1])
						if v == 'i' {
							cs.Values = appendUniqueString(cs.Values, "∅ after i")
							cs.Optional = true
						} else if v != 0 {
							cs.Values = appendUniqueString(cs.Values, "ι after another V")
							if strings.ContainsRune("aeo", rune(v)) {
								cs.Values = appendUniqueString(cs.Values, "∅ after i")
								cs.Optional = true
							}
						}
					}
				}
			}
			if c == 'z' {
				cs.Values = []string{"z", "kj", "gj", "dj", "kʷj", "gʷj"}
			}
			if c == 'n' {
				cs.Values = []string{"n", "ŋ"}
			}

			d.Slots = append(d.Slots, cs)
			vs := diagramVowel(v)
			applyFinalVowelGreek(&vs, v, i == len(tokens)-1 && omitted == 0)
			if diagramAuxiliary(phones, i, v) {
				vs.Auxiliary = true
				vs.Note += " Possible vᵦ: written but silent, only if the cluster rule is satisfied."
			}
			d.Slots = append(d.Slots, vs)
		} else if len(sign.Label) == 1 && vowel(sign.Label[0]) != 0 && sign.Category != "unknown" {
			vs := diagramVowel(sign.Label[0])
			applyFinalVowelGreek(&vs, sign.Label[0], i == len(tokens)-1 && omitted == 0)
			d.Slots = append(d.Slots, vs)
		} else {
			values := []string{}
			for _, phone := range phones[i] {
				values = append(values, displayPhonemes(phone))
			}
			note := "Indivisible alternatives of the additional sign; their parts are not mixed. Vowel quantity is not specified. " + sign.Note
			if sign.Category == "unknown" {
				note = "Experimental hypothesis, not an established reading. " + note
			}
			d.Slots = append(d.Slots, DiagramSlot{Label: diagramSignLabel(sign.Label), Kind: "special", Values: values, Note: note, Rules: []string{"2", "8"}})
		}
		d.Groups = append(d.Groups, DiagramGroup{Label: sign.Label, Start: start, End: len(d.Slots) - 1})
	}
	if omitted > 0 {
		d.Slots = append(d.Slots, DiagramSlot{Label: "…", Kind: "unknown", Values: []string{fmt.Sprintf("%d more signs", omitted)}, Note: "The rest of the input is retained in the transliteration field."})
	} else if len(phones[len(phones)-1]) > 0 {
		values := make([]string, 0, len(unwrittenFinalElements)+1)
		for _, tail := range unwrittenFinalElements {
			values = append(values, displayPhonemes(tail))
		}
		values = append(values, "∅")
		d.Slots = append(d.Slots, DiagramSlot{Label: "Y", Kind: "optional", Values: values, Optional: true, Rules: []string{"6"}, Note: "One wholly unwritten final element: r, n, s, ns, ks, ps or kʷs. kʷ is one labiovelar consonant. ∅ denotes no final element. A written final stop with an auxiliary vowel is checked separately."})
	}
	d.Notes = append(d.Notes,
		"Summary of options, not an exhaustive reconstruction list. Options are not freely combined; each candidate word is checked against the rules.",
		"∅ = absence. Quantity and accent are not marked. The 1.6.6 table permits ai/ei/oi and ou in ordinary a/e/o signs. au requires its dedicated au/a₄ sign or an explicitly written sequence; eu requires an explicitly written sequence. ā can correspond to Greek η.",
		"Auxiliary vowels may be silent only in permitted clusters with the appropriate vowel (rules 6–7). vᵦ → ∅ indicates only a possible auxiliary vowel: copy the following real vowel, u before w, or copy the preceding vowel in final stop+s. h and special values are checked separately.",
		"The Greek row shows the supplied alphabetic correspondences, separately from phonetic values. The listed geminates κκ, ττ, μμ, νν, ππ, λλ, ρρ and σσ remain subject to the same spelling checks. Nasal γ corresponds to /ŋ/ only before γ, κ, χ or ξ. Final ωι (also ῳ) requires Y = ∅; the i of internal ωι must be represented explicitly (by i or a licensed written j), not omitted.",
	)
	if d.Status == "blocked" && omitted == 0 {
		d.Notes = append(d.Notes, "The term contains an unresolved sign. The diagram retains known parts but is not a complete phonetic reconstruction.")
	} else if d.Status == "experimental" {
		d.Notes = append(d.Notes, "Hypothetical values are displayed because experimental mode is enabled.")
	}
	return d
}

// Derive alternatives from the same classes/supplementary arcs as the exact
// matcher, rather than Sign.Values, which also documents unsupported hypotheses.
func diagramSignPhones(sign Sign, experimental bool) []string {
	if sign.Category == "unknown" && (!experimental || !supportedHypothesis(sign.ID)) {
		return nil
	}
	if variants := specialValues[sign.Label]; len(variants) > 0 {
		out := make([]string, 0, len(variants))
		for _, v := range variants {
			out = append(out, v.phone)
		}
		return out
	}
	if sign.Category == "unknown" {
		return nil
	}
	if c, v, ok := tokenCV(sign.Label); ok {
		if c == 'z' {
			// These source values start with different consonant classes.
			// The diagram is their conditional union, not only literal /z/.
			return []string{"z" + string(v), "kj" + string(v), "gj" + string(v), "dj" + string(v), "qj" + string(v), "Qj" + string(v)}
		}
		out := []string{}
		for _, phone := range diagramConsonantPhones(c) {
			out = append(out, string([]byte{phone, v}))
		}
		return out
	}
	if len(sign.Label) == 1 && vowel(sign.Label[0]) != 0 {
		return []string{sign.Label}
	}
	return nil
}

func diagramConsonantPhones(class byte) []byte {
	out := []byte{}
	for _, c := range []byte("pbPkgKqQFtTdrlmnsjwz") {
		if consonant(c) == class {
			out = append(out, c)
		}
	}
	return out
}

func diagramConsonantValues(class byte) []string {
	out := []string{}
	for _, c := range diagramConsonantPhones(class) {
		out = append(out, displayPhonemes(string(c)))
	}
	return out
}

func diagramOmissions(next []string) []string {
	out := []string{}
	for _, c := range []byte("rlmnswjz") {
		for _, phone := range next {
			if len(phone) > 0 && omitBefore(c, phone[0]) {
				out = append(out, string(c))
				break
			}
		}
	}
	for _, phone := range next {
		if len(phone) > 0 && consonant(phone[0]) != 0 {
			out = append(out, "same C")
			break
		}
	}
	if len(out) > 0 {
		out = append(out, "∅")
	}
	return out
}

func appendUniqueString(values []string, value string) []string {
	for _, x := range values {
		if x == value {
			return values
		}
	}
	return append(values, value)
}

func diagramGraphicalSemivowel(c byte, previous []string) bool {
	if c != 'j' && c != 'w' {
		return false
	}
	for _, phone := range previous {
		if len(phone) == 0 {
			continue
		}
		v := vowel(phone[len(phone)-1])
		// A preceding a/e/o can also stand for a diphthong with unwritten i.
		if c == 'j' && strings.ContainsRune("aeoi", rune(v)) || c == 'w' && v == 'u' {
			return true
		}
	}
	return false
}

func diagramVowel(v byte) DiagramSlot {
	values := []string{string(v), displayPhonemes(strings.ToUpper(string(v)))}
	rules := []string{"1", "2"}
	if strings.ContainsRune("aeo", rune(v)) {
		values = append(values, string(v)+"i")
		if v == 'o' {
			values = append(values, "ou")
		}
		rules = append(rules, "4")
	}
	return DiagramSlot{
		Label: strings.ToUpper(string(v)), Kind: "vowel", Values: values, Greek: vowelGreekEquivalents(v), Rules: rules,
		Note: "Quantity and accent are not marked. ā of A may correspond to Greek η. Diphthongs are distinguished from hiatus. Any auxiliary vowel is checked separately under rules 6–7.",
	}
}

func applyFinalVowelGreek(slot *DiagramSlot, v byte, wordFinal bool) {
	if v == 'o' && wordFinal {
		slot.Greek = append(slot.Greek, "ωι")
		slot.Note += " Greek ωι (also ῳ) is allowed only at the word end, with Y = ∅ and a pronounced vowel."
	}
}

func diagramSignLabel(label string) string {
	if strings.HasPrefix(label, "*") {
		return label
	}
	label = strings.ToUpper(label)
	return strings.NewReplacer("2", "₂", "3", "₃").Replace(label)
}

// A conditional schema, not a reconstruction: matching still checks the full path.
func diagramAuxiliary(phones [][]string, i int, v byte) bool {
	for _, current := range phones[i] {
		if len(current) < 2 {
			continue
		}
		c := current[len(current)-2]
		if i+1 < len(phones) {
			for _, next := range phones[i+1] {
				if len(next) < 2 || !writtenCluster(c, next[0]) {
					continue
				}
				nv := vowel(next[len(next)-1])
				if v == nv || (v == 'u' && next[0] == 'w') {
					return true
				}
			}
		} else if i > 0 && strings.ContainsRune("kpq", rune(consonant(c))) {
			for _, prev := range phones[i-1] {
				if len(prev) > 0 && vowel(prev[len(prev)-1]) == v {
					return true
				}
			}
		}
	}
	return false
}
