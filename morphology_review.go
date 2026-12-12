package engine

import (
	"strings"
	"unicode"
)

// A conservative lexical quality gate, not a reconstruction of Greek paradigms.
// Compare the initial nucleus and, for nominal clauses, the first consonant
// of the stem. Do not equate different vowel qualities in the spelling matcher.
func initialNucleus(phones string) (string, string) {
	p := strings.TrimPrefix(phones, "h")
	if len(p) == 0 || !strings.ContainsRune("aeiouAEIOU", rune(p[0])) {
		return "", p
	}
	n := 1
	if len(p) > 1 && strings.ContainsRune("iuIU", rune(p[1])) && strings.ContainsRune("aeoAEO", rune(p[0])) {
		n++
	}
	// α/ι/υ quantity is often not specified by the source spelling.
	nucleus := strings.NewReplacer("A", "a", "I", "i", "U", "u").Replace(p[:n])
	return nucleus, p[n:]
}

func firstStemConsonant(phones string) byte {
	for i := 0; i < len(phones); i++ {
		if !strings.ContainsRune("aeiouAEIOU:h", rune(phones[i])) {
			return phones[i]
		}
	}
	return 0
}

// Only the ordinary temporal augment/reduplication in an explicitly verbal
// past/perfect clause. In particular a/ai/au -> O is never licensed here.
func ordinaryTemporalAugment(lemma, form, clause string) bool {
	t := analysisTokens(clause)
	if !anyPOSToken(t, "imperf", "aor", "perf", "plup", "pluperf") {
		return false
	}
	if !anyPOSToken(t, "ind", "perf", "plup", "pluperf") {
		return false
	}
	l, lr := initialNucleus(lemma)
	f, fr := initialNucleus(form)
	if l == "" || f == "" {
		return false
	}
	// The initial stem consonant must agree. More complicated changes are
	// deliberately left for lexicographic/manual review.
	if firstStemConsonant(lr) != firstStemConsonant(fr) {
		return false
	}
	switch l {
	case "a", "e":
		return f == "E"
	case "o":
		return f == "O"
	case "ai", "ei":
		return f == "Ei"
	case "oi":
		return f == "Oi"
	case "au", "eu":
		return f == "Eu"
	}
	return false
}

func citationFormKey(s string) string {
	// Grave accent in continuous text may correspond to the acute in an
	// isolated form. Preserve breathing, diaeresis and subscript; no loose
	// accentless substring search and no phonetic guesses.
	return strings.ReplaceAll(canonicalFormKey(s), "\u0300", "\u0301")
}

func (e *Engine) linkedLSJMention(f FormRecord) string {
	// Require a single, identified article, not a compound/base or a guessed
	// neighbouring article. A mention is evidence of a form, not proof of POS.
	if len(f.EntryIDs) != 1 {
		return ""
	}
	i, ok := e.entries[f.EntryIDs[0]]
	if !ok {
		return ""
	}
	entry := e.data.Entries[i]
	if entry.Source != "LSJ" || canonicalFormKey(entry.Headword) != canonicalFormKey(f.Lemma) {
		return ""
	}
	if f.Key != entry.Key && (f.Key == "" || f.Key != strings.TrimRight(entry.Key, "0123456789")) {
		return ""
	}
	key := citationFormKey(f.Form)
	for _, token := range strings.FieldsFunc(entry.Text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) }) {
		if citationFormKey(token) == key {
			return entry.ID
		}
	}
	return ""
}

// Returns clauses separated into primary and doubtful lists. The absence of
// an LSJ mention does not prove a form wrong. The original data are retained.
func (e *Engine) reviewMorpheus(f FormRecord, analysis string, kind posMask) (accepted, doubtful string, accept, doubt bool, reason, evidence string) {
	if f.Source != "Morpheus" {
		return analysis, "", true, false, "", ""
	}
	lp, lok := greekPhonemes(f.Lemma)
	fp, fok := greekPhonemes(f.Form)
	if !lok || !fok {
		return analysis, "", true, false, "", ""
	}
	l, lr := initialNucleus(lp)
	v, vr := initialNucleus(fp)
	changedVowel := l != "" && v != "" && l != v
	changedOnset := (l == "") != (v == "")
	changedStem := firstStemConsonant(lr) != 0 && firstStemConsonant(vr) != 0 && firstStemConsonant(lr) != firstStemConsonant(vr)
	if !changedVowel && !changedOnset && !changedStem {
		return analysis, "", true, false, "", ""
	}
	hints := e.posHints(f)
	for _, raw := range strings.Split(analysis, ";") {
		clause := strings.TrimSpace(raw)
		ck := classifyPOSClause(clause, hints)
		if ck == 0 {
			ck = kind
		}
		nominal := ck&posNominal != 0 && ck&posVerb == 0
		suspect := changedVowel || (nominal && (changedOnset || changedStem))
		if suspect && ck&posVerb != 0 && !nominal && ordinaryTemporalAugment(lp, fp, clause) {
			suspect = false
			evidence = "Regular temporal augment/lengthening in a verbal analysis; not confirmation of a Mycenaean form."
		}
		if suspect {
			if id := e.linkedLSJMention(f); id != "" {
				suspect = false
				evidence = "The exact form occurs in the linked LSJ entry (" + id + "). The occurrence does not automatically verify every grammatical analysis."
			}
		}
		if suspect {
			doubt = true
			doubtful = mergeAnalysisClauses(doubtful, clause)
		} else {
			accept = true
			accepted = mergeAnalysisClauses(accepted, clause)
		}
	}
	if doubt {
		if changedVowel {
			reason = "Different initial vowel group between form and lemma (" + displayPhonemes(l) + " → " + displayPhonemes(v) + "). Not supported by the linked LSJ entry or regular verbal augment."
		} else {
			reason = "Different initial nominal stem between form and lemma, without an exact occurrence in the linked LSJ entry."
		}
	}
	return
}
