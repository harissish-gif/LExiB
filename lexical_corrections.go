package engine

import (
	"sort"
	"strings"
	"unicode"
)

// Keep the source database intact. Suppress only the reviewed, unsupported
// form–lemma links, before the index, POS classification and all searches.
func rejectedLexicalLink(f FormRecord) bool {
	if f.Source != "Morpheus" || canonicalFormKey(f.Form) != canonicalFormKey("ὠργᾷ") || canonicalFormKey(f.Lemma) != canonicalFormKey("ἀργός") {
		return false
	}
	if len(f.EntryIDs) != 1 {
		return false
	}
	return (f.Key == "a)rgo/s1" && f.EntryIDs[0] == "n14816") || (f.Key == "a)rgo/s2" && f.EntryIDs[0] == "n14817")
}

// Greek canonical equivalence only: retain accents, breathing, quantity,
// iota subscript, diaeresis, capitalization and every editorial character.
func canonicalFormKey(value string) string {
	var out strings.Builder
	var marks []rune
	flush := func() {
		sort.Slice(marks, func(i, j int) bool { return marks[i] < marks[j] })
		for _, r := range marks {
			out.WriteRune(r)
		}
		marks = marks[:0]
	}
	for _, r := range decomposeGreek(value) {
		if unicode.Is(unicode.Mn, r) {
			marks = append(marks, r)
			continue
		}
		flush()
		out.WriteRune(r)
	}
	flush()
	return out.String()
}

// The explicit single LSJ link is necessary, but not sufficient: the exact
// headword and unnumbered/numbered Beta-code identity must also agree.
// A compound/base link or a link to a different numbered homonym is NOT an alias.
func (e *Engine) canonicalLemma(f FormRecord) (string, string) {
	if f.Source != "Morpheus" || len(f.EntryIDs) != 1 {
		return f.Lemma, f.Key
	}
	i, ok := e.entries[f.EntryIDs[0]]
	if !ok {
		return f.Lemma, f.Key
	}
	entry := e.data.Entries[i]
	if entry.Source != "LSJ" || canonicalFormKey(f.Lemma) != canonicalFormKey(entry.Headword) {
		return f.Lemma, f.Key
	}
	if f.Key == entry.Key || (f.Key != "" && f.Key == strings.TrimRight(entry.Key, "0123456789")) {
		return entry.Headword, entry.Key
	}
	return f.Lemma, f.Key
}

func mergeAnalysisClauses(a, b string) string {
	parts := append(strings.Split(a, ";"), strings.Split(b, ";")...)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(uniqueStrings(parts), "; ")
}

func matchIdentity(m Match) string { return canonicalFormKey(m.Form) + "\x00" + lemmaIdentity(m) }
