package engine

// These are the Greek alphabetic equivalents in the supplied Word's table,
// not additional phonemes or freely composable reconstruction alternatives.
// Their contextual restrictions are enforced by greekPhonemes/matchTokens.
// In particular γ in the n row is nasal γ, not a general n/g equivalence.
func consonantGreekEquivalents(c byte) []string {
	switch c {
	case 'k':
		return []string{"κ", "γ", "χ", "κκ"}
	case 't':
		return []string{"τ", "θ", "ττ"}
	case 'd':
		return []string{"δ"}
	case 'm':
		return []string{"μ", "μμ"}
	case 'n':
		return []string{"ν", "νν", "γ"}
	case 'p':
		return []string{"π", "φ", "β", "ππ"}
	case 'r':
		return []string{"ρ", "λ", "λλ", "ρρ"}
	case 's':
		return []string{"σ", "σσ"}
	case 'q':
		return []string{"κ", "γ", "χ", "τ", "δ", "θ", "π", "β", "φ"}
	case 'w':
		return []string{"ϝ", "∅"}
	case 'z':
		return []string{"κι", "γι", "χι", "δι", "πι", "βι", "φι"}
	}
	// The contextual j equivalents are described by their own slot note.
	return nil
}

func vowelGreekEquivalents(v byte) []string {
	switch v {
	case 'a':
		return []string{"α", "η", "αι"}
	case 'e':
		return []string{"ε", "η", "ει"}
	case 'i':
		return []string{"ι", "ῑ"}
	case 'o':
		return []string{"ω", "ο", "οι", "ου"}
	case 'u':
		return []string{"υ"}
	}
	return nil
}
