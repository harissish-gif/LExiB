package engine

import (
	"sort"
	"strings"
	"unicode"
)

// sourceHeadwordKey compares dictionary headwords, never generated forms or
// definitions. Only presentation differences are ignored. In particular,
// accents, breathings, diaeresis and iota subscript remain part of the key.
// Outer editorial wrappers do not introduce a second lemma, but internal
// editorial marks, digits and punctuation remain significant.
func sourceHeadwordKey(value string) string {
	value = strings.TrimFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("*†[]<>⟨⟩", r)
	})
	value = strings.Join(strings.Fields(value), " ")
	var out strings.Builder
	var marks []rune
	flush := func() {
		sort.Slice(marks, func(i, j int) bool { return marks[i] < marks[j] })
		for _, mark := range marks {
			out.WriteRune(mark)
		}
		marks = marks[:0]
	}
	for _, r := range decomposeGreek(value) {
		if unicode.Is(unicode.Mn, r) {
			marks = append(marks, r)
			continue
		}
		flush()
		r = unicode.ToLower(r)
		if r == 'ς' {
			r = 'σ'
		}
		out.WriteRune(r)
	}
	flush()
	return out.String()
}

// lsjPriorityExclusions indexes the complete primary LSJ entry inventory.
// Distinct Hesychius identities remain independent whenever their headword is
// absent from LSJ, even when two Hesychius entries have the same headword.
func lsjPriorityExclusions(entries, supplemental []EntryRecord) map[string]bool {
	lsj := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.Source == "LSJ" {
			if key := sourceHeadwordKey(entry.Headword); key != "" {
				lsj[key] = true
			}
		}
	}
	excluded := make(map[string]bool)
	for _, entry := range supplemental {
		if key := sourceHeadwordKey(entry.Headword); key != "" && lsj[key] {
			excluded[entry.ID] = true
		}
	}
	return excluded
}
