package engine

import (
	"sort"
	"strings"
)

var ruleTitles = map[string]string{
	"1": "V / CV syllabograms", "2": "Vowel quantity and accent", "3": "Consonant contrasts, gemination and /h/",
	"4": "Diphthongs", "5": "Graphic glides j / w", "6": "Final consonants", "7": "Clusters and auxiliary vowels",
	"8": "Additional syllabograms", "9": "Clitics and written word boundaries",
}

func rule(id, detail string) Rule { return Rule{ID: id, Title: ruleTitles[id], Detail: detail} }
func exampleRules(ids []string) []Rule {
	out := []Rule{}
	for _, id := range ids {
		out = append(out, rule(id, "Compatibility rule from LB-rules.docx and LB-phonetic-transcriptions.docx."))
	}
	return out
}

// ':' is a real hiatus boundary supplied by diaeresis. It must not be erased
// before diphthong matching. D and V are local opaque vowel units, not phonemes.
func units(s string) string {
	return strings.NewReplacer(":i", "D", ":I", "D", ":u", "V", ":U", "V").Replace(s)
}
func vowel(c byte) byte {
	switch c {
	case 'a', 'A':
		return 'a'
	case 'e', 'E':
		return 'e'
	case 'i', 'I', 'D':
		return 'i'
	case 'o', 'O':
		return 'o'
	case 'u', 'U', 'V':
		return 'u'
	}
	return 0
}
func isVowel(c byte) bool { return vowel(c) != 0 }
func consonant(c byte) byte {
	switch c {
	case 'p', 'P', 'b':
		return 'p'
	case 'k', 'K', 'g':
		return 'k'
	case 'q', 'Q', 'F':
		return 'q'
	case 't', 'T':
		return 't'
	case 'r', 'l':
		return 'r'
	case 'd', 'm', 'n', 's', 'j', 'w', 'z':
		return c
	}
	return 0
}
func stop(c byte) bool   { return strings.ContainsRune("pPbkgKqQFtTd", rune(c)) }
func liquid(c byte) bool { return c == 'r' || c == 'l' }
func nasal(c byte) bool  { return c == 'n' || c == 'm' }

// The new general rule orders orthographic strength, not vowel sonority.
// Aspirated stops and atomic labiovelars remain stops. Literal /z/ is a
// fricative here; this does not assert a historical realization for Greek ζ.
// /h/ keeps its separate omission rule and is not assigned a cluster rank.
func orthographicStrength(c byte) int {
	if stop(c) {
		return 5
	}
	switch c {
	case 's', 'z':
		return 4
	case 'm', 'n':
		return 3
	case 'j', 'w':
		return 2
	case 'r', 'l':
		return 1
	}
	return 0
}

// Internal partial spelling is possible only when the first consonant is
// weaker. Position checks retain the supplied initial S=∅/s model separately.
func hasPreviousSound(p string, i int) bool {
	for k := 0; k < i; k++ {
		if p[k] != 'h' {
			return true
		}
	}
	return false
}

func omitBefore(c, next byte) bool {
	first, second := orthographicStrength(c), orthographicStrength(next)
	return first != 0 && second != 0 && first < second
}

func writtenCluster(c, next byte) bool {
	// Exact geminates retain their explicit one-sign rule, even at equal rank.
	if c == next {
		return false
	}
	first, second := orthographicStrength(c), orthographicStrength(next)
	return first != 0 && second != 0 && first >= second
}

func lastVowel(p string, pos int) byte {
	for j := pos - 1; j >= 0; j-- {
		if v := vowel(p[j]); v != 0 {
			return v
		}
	}
	return 'a'
}
func nextVowel(p string, pos int) byte {
	for j := pos + 1; j < len(p); j++ {
		if v := vowel(p[j]); v != 0 {
			return v
		}
	}
	return 0
}
func tokenCV(s string) (byte, byte, bool) {
	if len(s) == 2 && strings.ContainsRune("dkmnpqrstwjz", rune(s[0])) && strings.ContainsRune("aeiou", rune(s[1])) {
		return s[0], s[1], true
	}
	return 0, 0, false
}
func endVowel(s string) byte {
	if len(s) > 0 && strings.ContainsRune("aeiou", rune(s[len(s)-1])) {
		return s[len(s)-1]
	}
	return 0
}

// The supplied revised table retains unwritten i in ai/ei/oi, but permits
// unwritten diphthongal u only in ou. Its additional Greek equivalent ωι
// (also written ῳ) is explicitly word-final: it cannot precede even an
// unwritten Y consonant. Explicitly written i remains available internally.
// Dedicated au/a4 and explicit a-u/e-u have their own sign-consuming paths.
func omittedDiphthongElement(p string, i int) bool {
	if i <= 0 || i >= len(p) {
		return false
	}
	switch p[i] {
	case 'i', 'I':
		if p[i-1] == 'O' {
			return i == len(p)-1
		}
		return strings.ContainsRune("aeo", rune(vowel(p[i-1])))
	case 'u', 'U':
		return vowel(p[i-1]) == 'o'
	}
	return false
}

func diphthongOmissionRule(p string, i int) Rule {
	if i > 0 && p[i-1] == 'O' && i == len(p)-1 {
		return rule("4", "The revised table permits Greek ωι (also ῳ) only at the end of the word. Its i may be unwritten only with Y = ∅.")
	}
	c := p[i]
	if c == 'u' || c == 'U' {
		return rule("4", "The second /u/ of /ou/ may be unwritten under the supplied table; /au/ and /eu/ require explicit notation.")
	}
	return rule("4", "The second /i/ of a diphthong may be omitted.")
}

// One indivisible, wholly unwritten final element Y. q is the internal
// single-phoneme code for voiceless /kʷ/, not k followed by a free w glide.
// Do not use consonant classes here: gs, kʰs, bs, pʰs, gʷs and kʷʰs are
// not additional Y alternatives. A written final stop has its separate rule.
var unwrittenFinalElements = []string{"r", "n", "s", "ns", "ks", "ps", "qs"}

func unwrittenFinalCost(tail string) (int, bool) {
	for _, candidate := range unwrittenFinalElements {
		if candidate == tail {
			switch candidate {
			case "ns":
				return 5, true
			case "ks", "ps", "qs":
				return 12, true
			default:
				return 3, true
			}
		}
	}
	return 0, false
}

// primaryKey is a retrieval index only. It deliberately collapses some spelling
// variants; matchTokens subsequently verifies every retrieved candidate with
// the original phonemes and original signs, including supplementary values.
func primaryKey(raw string) string {
	p := units(raw)
	t := []string{}
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == 'h' {
			continue
		}
		if i+1 < len(p) && c == p[i+1] && consonant(c) != 0 {
			continue
		}
		if i == len(p)-1 && strings.ContainsRune("rns", rune(c)) {
			continue
		}
		if c == 'n' && i == len(p)-2 && p[i+1] == 's' {
			continue
		}
		if i+1 < len(p) && omitBefore(c, p[i+1]) && (hasPreviousSound(p, i) || c == 's' && stop(p[i+1])) {
			continue
		}
		if omittedDiphthongElement(p, i) {
			continue
		}
		if v := vowel(c); v != 0 {
			label := string(v)
			if i > 0 && vowel(p[i-1]) == 'i' {
				label = "j" + label
			} else if i > 0 && vowel(p[i-1]) == 'u' {
				label = "w" + label
			}
			t = append(t, label)
			continue
		}
		cc := consonant(c)
		if cc == 0 {
			return ""
		}
		if i+1 < len(p) && isVowel(p[i+1]) {
			t = append(t, string([]byte{cc, vowel(p[i+1])}))
			i++
			continue
		}
		v := nextVowel(p, i)
		if i+1 < len(p) && p[i+1] == 'j' {
			v = 'i'
		}
		if i+1 < len(p) && p[i+1] == 'w' {
			v = 'u'
		}
		if v == 0 {
			v = lastVowel(p, i)
		}
		t = append(t, string([]byte{cc, v}))
	}
	if len(t) == 0 {
		return ""
	} // Preserve exclusion of strings with no written unit.
	return retrievalShape(canonicalTokens(t))
}
func canonicalTokens(t []string) string {
	out := append([]string{}, t...)
	// Standardize only for retrieval. The validator retains real vowels.
	for i := 1; i < len(out); i++ {
		if len(out[i]) == 1 && endVowel(out[i]) != 0 {
			prev := endVowel(out[i-1])
			if prev == 'i' {
				out[i] = "j" + out[i]
			} else if prev == 'u' {
				out[i] = "w" + out[i]
			}
		}
	}
	// A diphthongal i can be unexpressed before another vowel. Collapse the
	// corresponding j only in the coarse index; the exact validator retains it.
	// This must precede auxiliary-vowel normalization, which otherwise erases
	// the real a/e/o context (e.g. ra3-o /raios/ -> ra-o, not ri-jo).
	for i := 1; i < len(out); i++ {
		if strings.HasPrefix(out[i], "j") && strings.ContainsRune("aeo", rune(endVowel(out[i-1]))) {
			out[i] = out[i][1:]
		}
	}
	for i := 0; i+1 < len(out); i++ {
		if c, _, ok := tokenCV(out[i]); ok {
			if strings.HasPrefix(out[i+1], "w") {
				out[i] = string([]byte{c, 'u'})
			}
			if strings.HasPrefix(out[i+1], "j") {
				out[i] = string([]byte{c, 'i'})
			}
		}
	}
	return strings.Join(out, "-")
}

// The index deliberately discards vowel detail and glide realization. The
// exact transducer below is authoritative; this normalization never accepts a
// form by itself. Stop/z classes share a retrieval class because q and z have
// several explicitly supplied Greek outputs.
func retrievalShape(key string) string {
	out := []string{}
	for _, token := range strings.Split(key, "-") {
		if c, _, ok := tokenCV(token); ok {
			if c == 'w' || c == 'j' {
				continue
			}
			if stop(c) || c == 'z' {
				c = 'c'
			}
			out = append(out, string(c))
		}
	}
	return "#" + strings.Join(out, "-")
}
func shortFinalKey(raw, key string) string {
	p := units(raw)
	if len(p) < 2 {
		return ""
	}
	tail := p[len(p)-2:]
	if tail != "ks" && tail != "ps" && tail != "qs" {
		return ""
	}
	return primaryKey(p[:len(p)-2])
}

var expansions = map[string][][]string{
	"a2": {{"a"}}, "a3": {{"a", "i"}}, "au": {{"a", "u"}}, "dwe": {{"de", "we"}}, "dwo": {{"do", "wo"}}, "nwa": {{"na", "wa"}}, "pu2": {{"pu"}},
	"pte": {{"pe", "te"}}, "ra2": {{"ra"}}, "ro2": {{"ro"}}, "ra3": {{"ra", "i"}}, "ta2": {{"ti", "ja"}, {"ta"}}, "twe": {{"te", "we"}}, "two": {{"to", "wo"}},
	"*18": {{"to"}}, "*22": {{"pi"}}, "*56": {{"pa"}}, "*63": {{"ji"}, {"zi"}}, "*65": {{"ju"}, {"zu"}}, "*64": {{"ti", "wi"}}, "*79": {{"wi", "jo"}}, "*82": {{"ta", "wa"}}, "*83": {{"ne", "we"}}, "*86": {{"da", "wa"}}, "*92": {{"si", "ja"}},
}

func supportedHypothesis(id string) bool {
	_, ok := expansions[id]
	return ok && strings.HasPrefix(id, "*")
}

func queryKeys(labels []string) ([]string, bool) {
	const max = 4096
	cut := false
	variants := [][]string{{}}
	for _, label := range labels {
		pieces, ok := expansions[label]
		if !ok {
			pieces = [][]string{{label}}
		}
		next := [][]string{}
		for _, v := range variants {
			for _, piece := range pieces {
				if len(next) >= max {
					cut = true
					break
				}
				n := append(append([]string{}, v...), piece...)
				next = append(next, n)
			}
		}
		variants = next
	}
	all := map[string]bool{}
	type normalizationState struct {
		position int
		prefix   string
	}
	var normalized map[normalizationState]bool
	var normalize func([]string, int, []string)
	normalize = func(t []string, i int, out []string) {
		if len(all) >= max {
			cut = true
			return
		}
		// Canonicalization changes only vowels or j/w, all discarded by
		// retrievalShape. For this fixed variant, subsequent branches depend
		// on t and i, never on out: equal emitted consonant shapes therefore
		// have exactly the same ordered suffix keys. Memoizing this state
		// removes duplicate r/l and lost-glide paths without changing the
		// traversal of distinct keys, the original cap check or cut flag.
		st := normalizationState{i, retrievalShape(strings.Join(out, "-"))}
		if normalized[st] {
			return
		}
		normalized[st] = true
		if i == len(t) {
			all[retrievalShape(canonicalTokens(out))] = true
			return
		}
		// X may have stood before a glide which the new table permits to be
		// absent from the Greek output. Retain the resulting prevocalic X in
		// retrieval, then let the exact matcher verify its position and vowel.
		if gc, gv, ok := tokenCV(t[i]); ok && (gc == 'w' || gc == 'j') && i > 0 {
			for _, x := range []byte("rlmns") {
				if omitBefore(x, gc) {
					branch := append(append([]string{}, out...), string([]byte{consonant(x), gv}), t[i])
					normalize(t, i+1, branch)
				}
			}
		}
		// A written i can mark a diphthong or hiatus. Keep both retrieval paths.
		if t[i] == "i" && i > 0 && strings.ContainsRune("aeo", rune(endVowel(t[i-1]))) {
			normalize(t, i+1, out)
		}
		// Retained coarse retrieval alias from the earlier rules. The exact
		// matcher now requires left-vowel copying and rejects o-nu-ka/onuks;
		// broad retrieval alone never establishes compatibility.
		if c, v, ok := tokenCV(t[i]); ok && i == len(t)-1 && i > 0 && (c == 'k' || c == 'q') && v == 'a' {
			pv := endVowel(t[i-1])
			if pv != 0 && pv != 'a' {
				normalize(t, i+1, append(append([]string{}, out...), string([]byte{c, pv})))
			}
		}
		normalize(t, i+1, append(append([]string{}, out...), t[i]))
	}
	for _, v := range variants {
		normalized = map[normalizationState]bool{}
		normalize(v, 0, nil)
	}
	out := make([]string, 0, len(all))
	for k := range all {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, cut
}

type solution struct {
	ok    bool
	cost  int
	rules []Rule
}
type state struct{ p, t int }
type specialValue struct {
	phone  string
	detail string
}

var specialValues = map[string][]specialValue{
	"a2": {{"ha", "a₂: /ha/ → ἁ in the revised table."}, {"a", "a₂: explicit Greek equivalent α without rough breathing in the revised table."}},
	"a3": {{"ai", "a₃ / ai marks the diphthong."}}, "au": {{"au", "au / a₄ marks /au/."}},
	"dwe": {{"dwe", "Complex dwe instead of analytic de-we."}},
	"dwo": {{"dwo", "Complex dwo."}, {"duwo", "Possible disyllabic /duwō/ analysis of dwo."}, {"duo", "Disyllabic dwo analysis with transitional /w/ (rules 5, 8)."}},
	"nwa": {{"nwa", "Complex nwa instead of nu-wa."}},
	"pu2": {{"Pu", "pu₂: only /pʰu/ → φυ in the revised table."}},
	"pte": {{"pte", "Complex pte instead of pe-te."}, {"PTe", "Aspirated /pʰtʰ/ in special pte."}},
	"ra2": {{"rra", "ra₂: /rra/ → ρρα in the revised table."}, {"lla", "ra₂: /lla/ → λλα in the revised table."}},
	"ro2": {{"rro", "ro₂: /rro/ → ρρο in the revised table."}, {"llo", "ro₂: /llo/ → λλο in the revised table."}},
	"ra3": {{"rai", "ra₃ / rai marks the diphthong."}, {"lai", "ra₃ / rai with /l/ coverage of the r series."}},
	"ta2": {{"tja", "Disputed interpretation of ta₂ as /tja/."}, {"tia", "Analytic ti-ja possibility for ta₂; not an established pronunciation."}, {"sta", "Alternative interpretation of ta₂ as /sta/, according to Melena."}},
	"twe": {{"twe", "Complex twe."}, {"Twe", "Complex twe with aspirated dental."}}, "two": {{"two", "Complex two."}, {"Two", "Complex two with aspirated dental."}},
	"*18": {{"sto", "Experimental proposal to₂?? /sto/."}},
	"*22": {{"mbi", "Experimental prenasalized pi₂??, not an established reading. Only the unaspirated possibility of /mb(h)/ is implemented."}},
	"*56": {{"mba", "Experimental prenasalized pa₂??, not an established reading. Only the unaspirated possibility of /mb(h)/ is implemented."}},
	"*63": {{"ji", "Hypothetical ji?? of the same sign *63."}, {"zi", "Alternative hypothetical zi?? of the same sign *63."}},
	"*65": {{"ju", "Hypothetical ju?? of the same sign *65."}, {"zu", "Alternative hypothetical zu?? of the same sign *65."}},
	"*64": {{"twi", "Hypothetical twi??."}}, "*79": {{"wjo", "Hypothetical wo₂?? /wjo/."}, {"wio", "Hypothetical wo₂?? with analytic wi-jo."}},
	"*82": {{"twa", "Hypothetical twa??."}}, "*83": {{"nwe", "Hypothetical nwe??."}}, "*86": {{"dwa", "Hypothetical dwa??."}}, "*92": {{"sja", "Older sja?? hypothesis for *92; newer designation sa₂?? does not establish pronunciation."}, {"sia", "Hypothetical analytic si-ja for *92."}},
}

// Each glide in the short, fixed supplementary values has its own output
// choice. For example wjo includes wo (w retained, j absent), not only wjo/o.
// This enumerates at most four outputs for the current registry (two glides).
func specialOutputVariants(value specialValue) []specialValue {
	return contextualSpecialOutputs(value, 0)
}

func contextualSpecialOutputs(value specialValue, preceding byte) []specialValue {
	variants := []string{""}
	for index, c := range value.phone {
		next := []string{}
		for _, prefix := range variants {
			next = append(next, prefix+string(c))
			if c == 'w' {
				next = append(next, prefix)
			} else if c == 'j' {
				prev := preceding
				if index > 0 {
					prev = value.phone[index-1]
				}
				if vowel(prev) == 'i' {
					next = append(next, prefix)
				} else if vowel(prev) != 0 {
					next = append(next, prefix+"i")
				}
			}
		}
		variants = next
	}
	out := []specialValue{}
	seen := map[string]bool{}
	for _, phone := range variants {
		if phone == "" || seen[phone] {
			continue
		}
		seen[phone] = true
		detail := value.detail
		if phone != value.phone {
			detail += " Greek equivalents according to the table: w → ∅, j → ∅ after i or ι after another vowel."
		}
		out = append(out, specialValue{phone, detail})
	}
	return out
}

func valuePrefix(p string, pos int, pattern string) bool {
	if pos+len(pattern) > len(p) {
		return false
	}
	for j := range pattern {
		a, b := p[pos+j], pattern[j]
		if isVowel(a) && isVowel(b) && a != 'D' && a != 'V' {
			if vowel(a) != vowel(b) {
				return false
			}
			continue
		}
		if b == 'q' && (a == 'Q' || a == 'F') {
			continue
		}
		if a != b {
			return false
		}
	}
	return true
}
func consonantRule(c byte) []Rule {
	switch c {
	case 'l':
		return []Rule{rule("3", "The r series also represents /l/. Neutralization is graphic.")}
	case 'P':
		return []Rule{rule("3", "The p series represents /pʰ/.")}
	case 'b':
		return []Rule{rule("3", "The p series represents /b/ → β under the revised phonetic table.")}
	case 'g':
		return []Rule{rule("3", "The k series also represents /g/.")}
	case 'K':
		return []Rule{rule("3", "The k series also represents /kʰ/.")}
	case 'T':
		return []Rule{rule("3", "The t series also represents /tʰ/, but is distinct from d.")}
	case 'q', 'Q', 'F':
		return []Rule{rule("3", "q is a conventional labiovelar symbol, not IPA /q/.")}
	}
	return nil
}
func classCost(c byte) int {
	if c == 'b' {
		return 10
	}
	if len(consonantRule(c)) > 0 {
		return 2
	}
	return 0
}

// Vowel output rules are kept distinct from phonetic quantity: Greek eta may
// realize source ā, but this does not assert a Mycenaean phoneme /ē/ for a.
func sourceVowelMatches(actual, written byte) bool {
	return vowel(actual) == written || actual == 'E' && written == 'a'
}
func sourceVowelTrace(actual, written byte) []Rule {
	if actual == 'E' && written == 'a' {
		return []Rule{rule("2", "The revised table permits /ā/ of a with Greek η. a and e are not generally equated.")}
	}
	return nil
}

// q denotes ONE source consonant. Context is tested at its position after
// removal of auxiliary vowels and before a written glide can disappear.
func qReflex(p string, i int, writtenVowel, nextOverride byte) (bool, string) {
	c := p[i]
	if strings.ContainsRune("qQF", rune(c)) {
		return true, "The atomic labiovelar value of q is retained."
	}
	next := byte(0)
	if i+1 < len(p) {
		next = p[i+1]
	}
	if nextOverride != 0 {
		next = nextOverride
	}
	if next == 'E' && writtenVowel == 'a' {
		next = 'a'
	}
	prevU := i > 0 && vowel(p[i-1]) == 'u'
	if prevU || vowel(next) == 'u' || next == 'j' {
		return strings.ContainsRune("kgK", rune(c)), "q → κ/γ/χ next to /u/ or before /j/, prior to j loss. The environment is a local stem hypothesis, without automatic morphological segmentation."
	}
	if vowel(next) == 'e' || vowel(next) == 'i' {
		if strings.ContainsRune("tTd", rune(c)) {
			return true, "q → τ/δ/θ before /e, i/, checked after auxiliary vowels. Stem position remains an interpretive hypothesis."
		}
		if vowel(next) == 'e' && strings.ContainsRune("pbP", rune(c)) {
			return true, "q → π/β/φ before /e/: Aeolic possibility of the revised table. No dialect is automatically assigned to the lemma."
		}
		return false, ""
	}
	return strings.ContainsRune("pbP", rune(c)), "q → π/β/φ elsewhere under the revised table. Stem position is checked locally, without etymological reconstruction."
}

func matchingConsonant(p string, i int, class, writtenVowel, nextOverride byte) (int, int, []Rule, bool) {
	if i >= len(p) {
		return 0, 0, nil, false
	}
	c := p[i]
	// Source /kj, gj, dj, kʷj, gʷj/ are indivisible alternatives of z.
	// q/Q each encode one labiovelar, not k/g followed by a free /w/.
	// Do not use specialOutputVariants: the corrected palatal element is
	// mandatory, distinct from a written independent j that may disappear.
	if class == 'z' && i+1 < len(p) && strings.ContainsRune("kgdqQ", rune(c)) && p[i+1] == 'j' {
		return 2, 5, []Rule{rule("3", "z: indivisible phonetic values /kj, gj, dj, kʷj, gʷj/ from the revised table, retaining j. Greek sequences with ι are checked separately.")}, true
	}
	if class == 'z' && i+1 < len(p) && strings.ContainsRune("kgKdpbP", rune(c)) && (p[i+1] == 'i' || p[i+1] == 'I') {
		return 2, 5, []Rule{rule("3", "z → κι/γι/χι/δι/πι/βι/φι: the sequence with i is a unit under the revised table; its i is not deleted as j.")}, true
	}
	if class == 'q' {
		ok, detail := qReflex(p, i, writtenVowel, nextOverride)
		if ok {
			return 1, 5, []Rule{rule("3", detail)}, true
		}
		return 0, 0, nil, false
	}
	if consonant(c) != class {
		return 0, 0, nil, false
	}
	rules := consonantRule(c)
	if class == 'z' {
		rules = append(rules, rule("3", "Explicit phonetic /z/ from the table is also retained; the Greek equivalent column lists sequences with ι separately."))
	}
	return 1, classCost(c), rules, true
}

// Only the new literal z alternatives consume a source consonant followed
// by j in one match. Their outgoing boundary is that final j, not the initial
// stop. The inherited Greek-output sequences with i keep their separate
// table-mapping semantics; no source glide is inferred from Greek i here.
func outgoingConsonant(p string, start, consumed int, fallback byte) byte {
	if consumed == 2 && p[start+consumed-1] == 'j' {
		return 'j'
	}
	return fallback
}

func matchTokens(raw string, labels []string, experimental bool) ([]Rule, float64, bool) {
	p := units(raw)
	memo := map[state]solution{}
	var solve func(int, int) solution
	solve = func(i, j int) solution {
		st := state{i, j}
		if v, ok := memo[st]; ok {
			return v
		}
		best := solution{cost: 1 << 25}
		if i == len(p) && j == len(labels) {
			return solution{ok: true}
		}
		try := func(ni, nj, cost int, rules ...Rule) {
			s := solve(ni, nj)
			if s.ok && s.cost+cost < best.cost {
				rr := append(append([]Rule{}, rules...), s.rules...)
				best = solution{ok: true, cost: s.cost + cost, rules: rr}
			}
		}
		if j == len(labels) {
			// Once all written signs are consumed, Y is one complete choice.
			// Generic internal omission or gemination must not construct an
			// unlisted tail (e.g. n+ks, r+ps or s+s). A final diphthong can
			// still finish its vowel before the indivisible terminal choice.
			if cost, ok := unwrittenFinalCost(p[i:]); ok {
				try(len(p), j, cost, rule("6", "Final /"+displayPhonemes(p[i:])+"/ is one wholly unwritten Y element under the 1.6.6 scheme."))
			}
			if omittedDiphthongElement(p, i) {
				try(i+1, j, 4, diphthongOmissionRule(p, i))
			}
			memo[st] = best
			return best
		}
		// A lost initial w of a written wr cluster leaves its auxiliary vowel
		// unpronounced too. The following sign must still realize the liquid.
		if j+1 < len(labels) {
			gc, gv, gok := tokenCV(labels[j])
			nc, nv, nok := tokenCV(labels[j+1])
			if gok && nok && gc == 'w' && nc == 'r' && gv == nv && i < len(p) && liquid(p[i]) {
				try(i, j+1, 8, rule("5", "Loss of /w/ in the Greek form."), rule("7", "The vowel of the first sign in written /wr/ is auxiliary."))
			}
		}
		if i >= len(p) {
			memo[st] = best
			return best
		}
		c := p[i]
		if j < len(labels) {
			label := labels[j]
			if !strings.HasPrefix(label, "*") || experimental {
				for _, sv := range specialValues[label] {
					prev := byte(0)
					if i > 0 {
						prev = p[i-1]
					}
					patterns := contextualSpecialOutputs(sv, prev)
					for _, pattern := range patterns {
						if pattern.phone != "" && valuePrefix(p, i, pattern.phone) {
							cost := 5
							if strings.HasPrefix(label, "*") {
								cost = 30
							}
							try(i+len(pattern.phone), j+1, cost, rule("8", pattern.detail))
						}
					}
				}
			}
		}
		if c == 'h' {
			try(i+1, j, 3, rule("3", "/h/ is not marked in normal spelling."))
		}
		if i+1 < len(p) && c == p[i+1] && consonant(c) != 0 {
			try(i+1, j, 4, rule("3", "A geminate consonant is written like a single consonant."))
		}
		if omittedDiphthongElement(p, i) {
			try(i+1, j, 4, diphthongOmissionRule(p, i))
		}
		if i+1 < len(p) && omitBefore(c, p[i+1]) && (hasPreviousSound(p, i) || c == 's' && stop(p[i+1])) {
			if !hasPreviousSound(p, i) {
				try(i+1, j, 6, rule("7", "Optional unwritten initial /s/ only before stop /"+displayPhonemes(string(p[i+1]))+"/."))
			} else {
				try(i+1, j, 6, rule("7", "Omission of /"+displayPhonemes(string(c))+"/ before /"+displayPhonemes(string(p[i+1]))+"/. The first consonant has lower orthographic strength: stop > fricative > nasal > glide > liquid. mn, sm, nw, sw, wr retain full spelling."))
			}
		}
		// Restore an omitted X before a glide that is absent in Greek.
		if i > 0 && i+1 < len(p) && j < len(labels) {
			if gc, gv, ok := tokenCV(labels[j]); ok && gc == 'w' && omitBefore(c, gc) && sourceVowelMatches(p[i+1], gv) {
				try(i+1, j, 9, rule("7", "Omission of /"+displayPhonemes(string(c))+"/ before written /"+string(gc)+"/, which is lost in the Greek equivalent."))
			}
		}
		if j < len(labels) {
			label := labels[j]
			// One written vowel may represent ONE vowel or a PAIR of equal
			// adjacent vowels. This bounded arc cannot erase arbitrarily long runs.
			consumeVowel := func(start int, written byte, baseCost int, trace []Rule) {
				if start >= len(p) || !sourceVowelMatches(p[start], written) {
					return
				}
				rr := append(append([]Rule{}, trace...), sourceVowelTrace(p[start], written)...)
				try(start+1, j+1, baseCost, rr...)
				if start+1 < len(p) && p[start] == p[start+1] && p[start] != 'D' && p[start] != 'V' {
					try(start+2, j+1, baseCost+4, append(rr, rule("2", "Two successive identical vowels may be written once. The sequence is not equated with vowel length."))...)
				}
			}
			if len(label) == 1 && endVowel(label) != 0 && isVowel(c) {
				consumeVowel(i, label[0], 0, nil)
			}
			if sc, sv, ok := tokenCV(label); ok {
				if sc == 'w' && isVowel(c) {
					consumeVowel(i, sv, 4, []Rule{rule("5", "Written /w/ may be absent from the Greek equivalent.")})
				}
				if sc == 'j' && i > 0 {
					prev := vowel(p[i-1])
					if prev == 'i' {
						consumeVowel(i, sv, 4, []Rule{rule("5", "j → ∅ only after /i/ (revised table, row 21).")})
					} else if prev != 0 && vowel(c) == 'i' {
						consumeVowel(i+1, sv, 4, []Rule{rule("5", "j → ι after a vowel other than /i/ (revised table, row 21).")})
					}
				}
				if n, cost, trace, ok := matchingConsonant(p, i, sc, sv, 0); ok {
					end := i + n
					consumeVowel(end, sv, cost, trace)
					if end < len(p) && writtenCluster(outgoingConsonant(p, i, n, c), p[end]) {
						actualAux := byte(0)
						for k := end; k < len(p); k++ {
							if isVowel(p[k]) {
								actualAux = p[k]
								break
							}
						}
						allowed := actualAux != 0 && sourceVowelMatches(actualAux, sv)
						if p[end] == 'w' && sv == 'u' {
							allowed = true
						}
						if end == len(p)-1 && p[end] == 's' {
							previous := byte(0)
							for k := i - 1; k >= 0; k-- {
								if isVowel(p[k]) {
									previous = p[k]
									break
								}
							}
							allowed = strings.ContainsRune("kpq", rune(sc)) && previous != 0 && sourceVowelMatches(previous, sv)
						}
						if allowed {
							id := "7"
							if end == len(p)-1 && p[end] == 's' {
								id = "6"
							}
							rr := append(append([]Rule{}, trace...), rule(id, "Sign "+string(sv)+" of "+label+" is auxiliary: it copies the appropriate real vowel, or is u before w. In final stop+s only the preceding vowel is copied."))
							try(end, j+1, cost+4, rr...)
						}
					}
				}
				// A written following glide may have disappeared, leaving a
				// vowel immediately after the source consonant. Its preceding
				// auxiliary vowel must not become an extra pronounced vowel.
				if j+1 < len(labels) {
					if gc, gv, gok := tokenCV(labels[j+1]); gok && gc == 'w' {
						if n, cost, trace, mok := matchingConsonant(p, i, sc, sv, gc); mok && writtenCluster(outgoingConsonant(p, i, n, sc), gc) && i+n < len(p) && sourceVowelMatches(p[i+n], gv) && (sv == gv || gc == 'w' && sv == 'u') {
							try(i+n, j+1, cost+4, append(trace, rule("7", "Auxiliary vowel before written "+string(gc)+", which is absent from the Greek equivalent."))...)
						}
					}
				}
			}
		}
		memo[st] = best
		return best
	}
	s := solve(0, 0)
	if !s.ok {
		return nil, 0, false
	}
	rules := []Rule{rule("2", "Spelling does not determine accent or quantity; result accents come from the dictionaries.")}
	seen := map[string]bool{}
	for _, r := range s.rules {
		k := r.ID + "|" + r.Detail
		if !seen[k] {
			seen[k] = true
			rules = append(rules, r)
		}
	}
	return rules, float64(s.cost) / 10, true
}
