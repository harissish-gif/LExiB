package engine

import (
	"strings"
	"unicode"
)

// Internal phones are ASCII: A/E/I/O/U are long vowels, T/P/K aspirated
// stops, q a voiceless labiovelar. A colon before i/u marks diaeresis and
// must not be discarded by the matcher as an omitted diphthongal element.
// Unmarked alpha/iota/upsilon retain unspecified quantity; no accent is used
// to invent a phonetic length. Accent and breathing on the original lemma
// remain available separately in the dictionary record.
var greekLetters = map[rune]string{
	'α': "a", 'ε': "e", 'η': "E", 'ι': "i", 'ο': "o", 'υ': "u", 'ω': "O",
	'β': "b", 'γ': "g", 'δ': "d", 'ζ': "z", 'θ': "T", 'κ': "k", 'λ': "l",
	'μ': "m", 'ν': "n", 'ξ': "ks", 'π': "p", 'ρ': "r", 'σ': "s", 'ς': "s",
	'τ': "t", 'φ': "P", 'χ': "K", 'ψ': "ps", 'ϝ': "w", 'ͱ': "h", 'ϳ': "j",
	// Common Greek typographical letter forms, not numeral symbols.
	'ϐ': "b", 'ϑ': "T", 'ϕ': "P", 'ϖ': "p", 'ϰ': "k", 'ϱ': "r", 'ϲ': "s", 'ϵ': "e", 'ϒ': "u",
}

type greekCluster struct {
	base  rune
	marks []rune
}

func decomposeGreek(s string) string {
	var out strings.Builder
	for _, r := range s {
		if d, ok := greekNFD[r]; ok {
			out.WriteString(d)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func hasGreekMark(c greekCluster, mark rune) bool {
	for _, r := range c.marks {
		if r == mark {
			return true
		}
	}
	return false
}

func greekVowel(r rune) bool {
	return strings.ContainsRune("αεηιουωϒ", r)
}

// greekPhonemes accepts a single complete Greek form. It rejects Latin text,
// internal spaces, hyphenated fragments and editorial marks. A trailing
// elision apostrophe is allowed. ζ is retained as z as a neutral comparison
// symbol, not a claim about its exact historical realization.
func greekPhonemes(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "'’ʼ᾽᾿")
	if s == "" {
		return "", false
	}
	clusters := make([]greekCluster, 0, len(s)/2)
	for _, r := range decomposeGreek(s) {
		if unicode.Is(unicode.Mn, r) {
			if len(clusters) == 0 {
				return "", false
			}
			switch r {
			case '\u0300', '\u0301', '\u0302', '\u0304', '\u0306', '\u0308', '\u0313', '\u0314', '\u0342', '\u0345':
				clusters[len(clusters)-1].marks = append(clusters[len(clusters)-1].marks, r)
			default:
				return "", false
			}
			continue
		}
		r = unicode.ToLower(r)
		if _, ok := greekLetters[r]; !ok {
			return "", false
		}
		clusters = append(clusters, greekCluster{base: r})
	}
	if len(clusters) == 0 {
		return "", false
	}
	phones := make([]string, len(clusters))
	for i, c := range clusters {
		p := greekLetters[c.base]
		if c.base == 'γ' && i+1 < len(clusters) && strings.ContainsRune("γκχξ", clusters[i+1].base) {
			p = "n"
		}
		if hasGreekMark(c, '\u0304') && len(p) == 1 && strings.Contains("aeiou", p) {
			p = strings.ToUpper(p)
		}
		if hasGreekMark(c, '\u0308') && (c.base == 'ι' || c.base == 'υ') {
			p = ":" + p
		}
		if hasGreekMark(c, '\u0345') {
			p += "i"
		}
		phones[i] = p
	}
	for i, c := range clusters {
		if !hasGreekMark(c, '\u0314') || !greekVowel(c.base) {
			continue
		}
		// In an initial diphthong the breathing is written on its second
		// vowel, although /h/ precedes the whole sequence.
		if i == 1 && greekVowel(clusters[0].base) && (c.base == 'ι' || c.base == 'υ') && !hasGreekMark(c, '\u0308') {
			phones[0] = "h" + phones[0]
		} else {
			phones[i] = "h" + phones[i]
		}
	}
	return strings.Join(phones, ""), true
}

func displayPhonemes(s string) string {
	var out strings.Builder
	diaeresis := false
	for _, r := range s {
		if r == ':' {
			diaeresis = true
			continue
		}
		v := string(r)
		switch r {
		case 'A':
			v = "ā"
		case 'E':
			v = "ē"
		case 'I':
			v = "ī"
		case 'O':
			v = "ō"
		case 'U':
			v = "ū"
		case 'T':
			v = "tʰ"
		case 'P':
			v = "pʰ"
		case 'K':
			v = "kʰ"
		case 'q':
			v = "kʷ"
		case 'Q':
			v = "gʷ"
		case 'F':
			v = "kʷʰ"
		}
		if diaeresis {
			if r == 'i' {
				v = "ï"
			} else if r == 'u' {
				v = "ü"
			} else {
				v += "\u0308"
			}
			diaeresis = false
		}
		out.WriteString(v)
	}
	return out.String()
}

// greekFromPhonemes supplies an unaccented transcription, not a recovered
// classical spelling. Greek outcomes of q and j follow the supplied new
// table; the original phonetic value remains visible in the separate field.
func greekFromPhonemes(s string) string {
	phones := []rune(s)
	var out strings.Builder
	roughAt := -1
	start := 0
	if len(phones) > 1 && phones[0] == 'h' && strings.ContainsRune("aeiouAEIOU", phones[1]) {
		start = 1
		roughAt = 1
		if len(phones) > 2 && strings.ContainsRune("iIuU", phones[2]) {
			roughAt = 2
		}
	}
	diaeresis := false
	for i := start; i < len(phones); i++ {
		r := phones[i]
		if r == ':' {
			diaeresis = true
			continue
		}
		v := string(r)
		switch r {
		case 'a':
			v = "α"
		case 'A':
			v = "α\u0304"
		case 'e':
			v = "ε"
		case 'E':
			v = "η"
		case 'i':
			v = "ι"
		case 'I':
			v = "ι\u0304"
		case 'o':
			v = "ο"
		case 'O':
			v = "ω"
		case 'u':
			v = "υ"
		case 'U':
			v = "υ\u0304"
		case 'b':
			v = "β"
		case 'g':
			v = "γ"
		case 'd':
			v = "δ"
		case 'z':
			v = "ζ"
		case 'T':
			v = "θ"
		case 'k':
			v = "κ"
			if i+1 < len(phones) && phones[i+1] == 's' {
				v = "ξ"
				i++
			}
		case 'l':
			v = "λ"
		case 'm':
			v = "μ"
		case 'n':
			v = "ν"
			if i+1 < len(phones) && strings.ContainsRune("gkK", phones[i+1]) {
				v = "γ"
			}
		case 'p':
			v = "π"
			if i+1 < len(phones) && phones[i+1] == 's' {
				v = "ψ"
				i++
			}
		case 'r':
			v = "ρ"
		case 's':
			v = "σ"
			if i == len(phones)-1 || (i+1 < len(phones) && phones[i+1] == ' ') {
				v = "ς"
			}
		case 't':
			v = "τ"
		case 'P':
			v = "φ"
		case 'K':
			v = "χ"
		case 'w':
			v = "ϝ"
		case 'q', 'Q', 'F':
			series := []string{"π", "β", "φ"}
			next := rune(0)
			if i+1 < len(phones) {
				next = phones[i+1]
			}
			if i > 0 && strings.ContainsRune("uU", phones[i-1]) || strings.ContainsRune("uUj", next) {
				series = []string{"κ", "γ", "χ"}
			} else if strings.ContainsRune("eEiI", next) {
				series = []string{"τ", "δ", "θ"}
			}
			v = series[map[rune]int{'q': 0, 'Q': 1, 'F': 2}[r]]
			// The new terminal /kʷs/ is an atomic labiovelar plus s. Apply
			// the same local q reflex before rendering Greek ξ/ψ, without
			// treating its superscript w as an independently deletable glide.
			if r == 'q' && next == 's' {
				if v == "κ" {
					v = "ξ"
				} else if v == "π" {
					v = "ψ"
				}
				i++
			}
		case 'h':
			v = "ͱ"
		case 'j':
			v = "⟨j⟩" // no specified Greek reflex outside a postvocalic position
			if i > 0 && strings.ContainsRune("iI", phones[i-1]) {
				v = ""
			} else if i > 0 && strings.ContainsRune("aeouAEOU", phones[i-1]) {
				v = "ι"
			}
		}
		if diaeresis {
			v += "\u0308"
			diaeresis = false
		}
		if i == roughAt {
			v += "\u0314"
		}
		out.WriteString(v)
	}
	return out.String()
}

// Search normalization retains distinct vowel letters (ε/η, ο/ω) and
// digamma. It folds case, accents, quantity and final/medial sigma only.
func normalizeGreek(s string) string {
	var out strings.Builder
	for _, r := range decomposeGreek(strings.TrimSpace(s)) {
		if r == '\u0345' {
			out.WriteRune('ι')
			continue
		}
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		switch r {
		case 'ς', 'ϲ':
			r = 'σ'
		case 'ϐ':
			r = 'β'
		case 'ϑ':
			r = 'θ'
		case 'ϕ':
			r = 'φ'
		case 'ϖ':
			r = 'π'
		case 'ϰ':
			r = 'κ'
		case 'ϱ':
			r = 'ρ'
		case 'ϵ':
			r = 'ε'
		}
		out.WriteRune(r)
	}
	return out.String()
}

// Canonical NFD mappings generated by Python unicodedata 15.0.0 for the
// Greek, Greek Extended and combining-mark blocks. No Go dependency or
// runtime network lookup is required.
var greekNFD = map[rune]string{
	'\u0374': "ʹ",
	'\u037e': ";",
	'\u0385': "΅",
	'\u0386': "Ά",
	'\u0387': "·",
	'\u0388': "Έ",
	'\u0389': "Ή",
	'\u038a': "Ί",
	'\u038c': "Ό",
	'\u038e': "Ύ",
	'\u038f': "Ώ",
	'\u0390': "ΐ",
	'\u03aa': "Ϊ",
	'\u03ab': "Ϋ",
	'\u03ac': "ά",
	'\u03ad': "έ",
	'\u03ae': "ή",
	'\u03af': "ί",
	'\u03b0': "ΰ",
	'\u03ca': "ϊ",
	'\u03cb': "ϋ",
	'\u03cc': "ό",
	'\u03cd': "ύ",
	'\u03ce': "ώ",
	'\u03d3': "ϓ",
	'\u03d4': "ϔ",
	'\u1f00': "ἀ",
	'\u1f01': "ἁ",
	'\u1f02': "ἂ",
	'\u1f03': "ἃ",
	'\u1f04': "ἄ",
	'\u1f05': "ἅ",
	'\u1f06': "ἆ",
	'\u1f07': "ἇ",
	'\u1f08': "Ἀ",
	'\u1f09': "Ἁ",
	'\u1f0a': "Ἂ",
	'\u1f0b': "Ἃ",
	'\u1f0c': "Ἄ",
	'\u1f0d': "Ἅ",
	'\u1f0e': "Ἆ",
	'\u1f0f': "Ἇ",
	'\u1f10': "ἐ",
	'\u1f11': "ἑ",
	'\u1f12': "ἒ",
	'\u1f13': "ἓ",
	'\u1f14': "ἔ",
	'\u1f15': "ἕ",
	'\u1f18': "Ἐ",
	'\u1f19': "Ἑ",
	'\u1f1a': "Ἒ",
	'\u1f1b': "Ἓ",
	'\u1f1c': "Ἔ",
	'\u1f1d': "Ἕ",
	'\u1f20': "ἠ",
	'\u1f21': "ἡ",
	'\u1f22': "ἢ",
	'\u1f23': "ἣ",
	'\u1f24': "ἤ",
	'\u1f25': "ἥ",
	'\u1f26': "ἦ",
	'\u1f27': "ἧ",
	'\u1f28': "Ἠ",
	'\u1f29': "Ἡ",
	'\u1f2a': "Ἢ",
	'\u1f2b': "Ἣ",
	'\u1f2c': "Ἤ",
	'\u1f2d': "Ἥ",
	'\u1f2e': "Ἦ",
	'\u1f2f': "Ἧ",
	'\u1f30': "ἰ",
	'\u1f31': "ἱ",
	'\u1f32': "ἲ",
	'\u1f33': "ἳ",
	'\u1f34': "ἴ",
	'\u1f35': "ἵ",
	'\u1f36': "ἶ",
	'\u1f37': "ἷ",
	'\u1f38': "Ἰ",
	'\u1f39': "Ἱ",
	'\u1f3a': "Ἲ",
	'\u1f3b': "Ἳ",
	'\u1f3c': "Ἴ",
	'\u1f3d': "Ἵ",
	'\u1f3e': "Ἶ",
	'\u1f3f': "Ἷ",
	'\u1f40': "ὀ",
	'\u1f41': "ὁ",
	'\u1f42': "ὂ",
	'\u1f43': "ὃ",
	'\u1f44': "ὄ",
	'\u1f45': "ὅ",
	'\u1f48': "Ὀ",
	'\u1f49': "Ὁ",
	'\u1f4a': "Ὂ",
	'\u1f4b': "Ὃ",
	'\u1f4c': "Ὄ",
	'\u1f4d': "Ὅ",
	'\u1f50': "ὐ",
	'\u1f51': "ὑ",
	'\u1f52': "ὒ",
	'\u1f53': "ὓ",
	'\u1f54': "ὔ",
	'\u1f55': "ὕ",
	'\u1f56': "ὖ",
	'\u1f57': "ὗ",
	'\u1f59': "Ὑ",
	'\u1f5b': "Ὓ",
	'\u1f5d': "Ὕ",
	'\u1f5f': "Ὗ",
	'\u1f60': "ὠ",
	'\u1f61': "ὡ",
	'\u1f62': "ὢ",
	'\u1f63': "ὣ",
	'\u1f64': "ὤ",
	'\u1f65': "ὥ",
	'\u1f66': "ὦ",
	'\u1f67': "ὧ",
	'\u1f68': "Ὠ",
	'\u1f69': "Ὡ",
	'\u1f6a': "Ὢ",
	'\u1f6b': "Ὣ",
	'\u1f6c': "Ὤ",
	'\u1f6d': "Ὥ",
	'\u1f6e': "Ὦ",
	'\u1f6f': "Ὧ",
	'\u1f70': "ὰ",
	'\u1f71': "ά",
	'\u1f72': "ὲ",
	'\u1f73': "έ",
	'\u1f74': "ὴ",
	'\u1f75': "ή",
	'\u1f76': "ὶ",
	'\u1f77': "ί",
	'\u1f78': "ὸ",
	'\u1f79': "ό",
	'\u1f7a': "ὺ",
	'\u1f7b': "ύ",
	'\u1f7c': "ὼ",
	'\u1f7d': "ώ",
	'\u1f80': "ᾀ",
	'\u1f81': "ᾁ",
	'\u1f82': "ᾂ",
	'\u1f83': "ᾃ",
	'\u1f84': "ᾄ",
	'\u1f85': "ᾅ",
	'\u1f86': "ᾆ",
	'\u1f87': "ᾇ",
	'\u1f88': "ᾈ",
	'\u1f89': "ᾉ",
	'\u1f8a': "ᾊ",
	'\u1f8b': "ᾋ",
	'\u1f8c': "ᾌ",
	'\u1f8d': "ᾍ",
	'\u1f8e': "ᾎ",
	'\u1f8f': "ᾏ",
	'\u1f90': "ᾐ",
	'\u1f91': "ᾑ",
	'\u1f92': "ᾒ",
	'\u1f93': "ᾓ",
	'\u1f94': "ᾔ",
	'\u1f95': "ᾕ",
	'\u1f96': "ᾖ",
	'\u1f97': "ᾗ",
	'\u1f98': "ᾘ",
	'\u1f99': "ᾙ",
	'\u1f9a': "ᾚ",
	'\u1f9b': "ᾛ",
	'\u1f9c': "ᾜ",
	'\u1f9d': "ᾝ",
	'\u1f9e': "ᾞ",
	'\u1f9f': "ᾟ",
	'\u1fa0': "ᾠ",
	'\u1fa1': "ᾡ",
	'\u1fa2': "ᾢ",
	'\u1fa3': "ᾣ",
	'\u1fa4': "ᾤ",
	'\u1fa5': "ᾥ",
	'\u1fa6': "ᾦ",
	'\u1fa7': "ᾧ",
	'\u1fa8': "ᾨ",
	'\u1fa9': "ᾩ",
	'\u1faa': "ᾪ",
	'\u1fab': "ᾫ",
	'\u1fac': "ᾬ",
	'\u1fad': "ᾭ",
	'\u1fae': "ᾮ",
	'\u1faf': "ᾯ",
	'\u1fb0': "ᾰ",
	'\u1fb1': "ᾱ",
	'\u1fb2': "ᾲ",
	'\u1fb3': "ᾳ",
	'\u1fb4': "ᾴ",
	'\u1fb6': "ᾶ",
	'\u1fb7': "ᾷ",
	'\u1fb8': "Ᾰ",
	'\u1fb9': "Ᾱ",
	'\u1fba': "Ὰ",
	'\u1fbb': "Ά",
	'\u1fbc': "ᾼ",
	'\u1fbe': "ι",
	'\u1fc1': "῁",
	'\u1fc2': "ῂ",
	'\u1fc3': "ῃ",
	'\u1fc4': "ῄ",
	'\u1fc6': "ῆ",
	'\u1fc7': "ῇ",
	'\u1fc8': "Ὲ",
	'\u1fc9': "Έ",
	'\u1fca': "Ὴ",
	'\u1fcb': "Ή",
	'\u1fcc': "ῌ",
	'\u1fcd': "῍",
	'\u1fce': "῎",
	'\u1fcf': "῏",
	'\u1fd0': "ῐ",
	'\u1fd1': "ῑ",
	'\u1fd2': "ῒ",
	'\u1fd3': "ΐ",
	'\u1fd6': "ῖ",
	'\u1fd7': "ῗ",
	'\u1fd8': "Ῐ",
	'\u1fd9': "Ῑ",
	'\u1fda': "Ὶ",
	'\u1fdb': "Ί",
	'\u1fdd': "῝",
	'\u1fde': "῞",
	'\u1fdf': "῟",
	'\u1fe0': "ῠ",
	'\u1fe1': "ῡ",
	'\u1fe2': "ῢ",
	'\u1fe3': "ΰ",
	'\u1fe4': "ῤ",
	'\u1fe5': "ῥ",
	'\u1fe6': "ῦ",
	'\u1fe7': "ῧ",
	'\u1fe8': "Ῠ",
	'\u1fe9': "Ῡ",
	'\u1fea': "Ὺ",
	'\u1feb': "Ύ",
	'\u1fec': "Ῥ",
	'\u1fed': "῭",
	'\u1fee': "΅",
	'\u1fef': "`",
	'\u1ff2': "ῲ",
	'\u1ff3': "ῳ",
	'\u1ff4': "ῴ",
	'\u1ff6': "ῶ",
	'\u1ff7': "ῷ",
	'\u1ff8': "Ὸ",
	'\u1ff9': "Ό",
	'\u1ffa': "Ὼ",
	'\u1ffb': "Ώ",
	'\u1ffc': "ῼ",
	'\u1ffd': "´",
	'\u0340': "̀",
	'\u0341': "́",
	'\u0343': "̓",
	'\u0344': "̈́",
}
