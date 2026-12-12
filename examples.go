package engine

import "strings"

type documentedExample struct {
	Phones string
	Rules  []string
}

// These are explicitly attributed examples from the two user-supplied documents.
// They do not create synthetic dictionary records or imply lexical attestation.
var documentExamples = map[string]documentedExample{
	"ti-ri-po":       {"tripos", []string{"1", "6", "7"}},
	"ri-no":          {"linon", []string{"3", "6"}},
	"mi-to-we-sa":    {"miltowessa", []string{"3", "7"}},
	"a2-te-ro":       {"hateron", []string{"3", "6"}},
	"pa-we-a":        {"Parweha", []string{"3", "7"}},
	"pa-we-a2":       {"Parweha", []string{"3", "7", "8"}},
	"e-ra-wo":        {"elaiwon", []string{"3", "4", "6"}},
	"e-ra3-wo":       {"elaiwon", []string{"3", "4", "6", "8"}},
	"e-ke":           {"heKei", []string{"3", "4"}},
	"po-me":          {"poimEn", []string{"2", "4", "6"}},
	"na-u-do-mo":     {"naudomoi", []string{"4"}},
	"re-u-ko":        {"leukos", []string{"3", "4", "6"}},
	"a-ro-u-ra":      {"arourans", []string{"4", "6"}},
	"ko-to-i-na":     {"ktoina", []string{"4", "7"}},
	"ko-to-na":       {"ktoina", []string{"4", "7"}},
	"i-je-ro":        {"hieros", []string{"3", "5", "6"}},
	"wa-tu-o-ko":     {"wastuhoKos", []string{"3", "5", "6", "7"}},
	"tu-ka-te":       {"TugatEr", []string{"2", "3", "6"}},
	"wa-na-ka":       {"wanaks", []string{"6", "7"}},
	"ka-ko":          {"Kalkos", []string{"3", "6", "7"}},
	"pa-te":          {"pantes", []string{"6", "7"}},
	"a-mo":           {"armo", []string{"7"}},
	"ko-wa":          {"korwa", []string{"7"}},
	"pe-ma":          {"pemma", []string{"3"}},
	"wa-tu":          {"wastu", []string{"7"}},
	"te-ko-to-ne":    {"tektones", []string{"6", "7"}},
	"po-ti-ni-ja":    {"potnia", []string{"5", "7"}},
	"a-ko-so-ne":     {"aksones", []string{"6", "7"}},
	"a-mi-ni-so":     {"amnisos", []string{"6", "7"}},
	"do-so-mo":       {"dosmos", []string{"6", "7"}},
	"ke-se-nu-wi-jo": {"ksenwion", []string{"5", "6", "7"}},
	"wi-ri-no":       {"wrinos", []string{"6", "7"}},
	"re-u-ko-to-ro":  {"leuktron", []string{"4", "6", "7"}},
	"a-to-ro-qo":     {"anTrOqos", []string{"2", "3", "6", "7"}},
	"e-ke-qe":        {"heKei qe", []string{"9"}},
	"da-mo-de-mi":    {"damos de min", []string{"9"}},
}

func baseReadings(s Sign, experimental bool) []string {
	if s.Category == "unknown" && !experimental {
		return nil
	}
	if values, ok := specialValues[s.Label]; ok {
		out := []string{}
		for _, v := range values {
			out = append(out, v.phone)
		}
		return out
	}
	l := s.Label
	if len(l) == 1 && strings.Contains("aeiou", l) {
		return []string{l}
	}
	if len(l) != 2 {
		return nil
	}
	c, v := l[0], string(l[1])
	var cons []string
	switch c {
	case 'r':
		cons = []string{"r", "l"}
	case 'p':
		cons = []string{"p", "P", "b"}
	case 'k':
		cons = []string{"k", "g", "K"}
	case 't':
		cons = []string{"t", "T"}
	case 'q':
		cons = []string{"q", "Q", "F"}
	case 'w':
		cons = []string{"w", ""}
	case 'j':
		cons = []string{"j"}
	case 'z':
		cons = []string{"z", "ki", "gi", "Ki", "di", "pi", "bi", "Pi"}
	default:
		cons = []string{string(c)}
	}
	out := []string{}
	for _, cc := range cons {
		out = append(out, cc+v)
	}
	return out
}

// This bounded list is explicitly illustrative. The dictionary search does NOT
// use this list or its cap: it verifies all records retrieved by the spelling index.
func literalReadings(tokens []Sign, experimental bool) []Phonetic {
	parts := make([][]string, len(tokens))
	for i, s := range tokens {
		parts[i] = baseReadings(s, experimental)
		if len(parts[i]) == 0 {
			return []Phonetic{}
		}
	}
	out := []Phonetic{}
	seen := map[string]bool{}
	add := func(p string, detail string) {
		if len(out) >= 12 || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, Phonetic{Phonetic: displayPhonemes(p), Greek: greekFromPhonemes(p), Rules: []Rule{rule("1", detail)}, Note: "Illustrative possibility and Greek equivalent under the revised table, without lexical confirmation. Phonetic hypothesis and Greek equivalent are distinguished; no historical identity is asserted."})
	}
	base := []string{}
	for _, p := range parts {
		base = append(base, p[0])
	}
	full := strings.Join(base, "")
	add(full, "Retain written vowels as the syllabic starting point.")
	if len(full) > 0 && stop(full[0]) {
		add("s"+full, "Optional initial s only before a stop.")
	}
	// Show a few rule-licensed auxiliary-vowel readings in addition to the full one.
	for i := 0; i+1 < len(base); i++ {
		cur, next := base[i], base[i+1]
		if len(cur) == 2 && len(next) >= 2 && writtenCluster(cur[0], next[0]) && cur[1] == next[len(next)-1] {
			copyParts := append([]string{}, base...)
			copyParts[i] = cur[:1]
			p := strings.Join(copyParts, "")
			add(p, "Possible auxiliary vowel before the cluster (rule 7).")
			add(p+"s", "Same possibility with unwritten final /s/ (rule 6).")
		}
	}
	for i, p := range parts {
		for _, v := range p[1:] {
			other := append([]string{}, base...)
			other[i] = v
			add(strings.Join(other, ""), "Alternative consonant value of the same written series (rule 3).")
		}
	}
	for _, c := range []string{"s", "n", "r"} {
		add(full+c, "Possible unwritten final consonant (rule 6).")
	}
	return out
}
