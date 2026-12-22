// Revised values follow LexiB_Complete 1.6.6.docx.
// Unspecified additional/experimental signs retain their previous registry entries.
// Unicode names supply glyph identity only, never scholarly certainty.
package engine

import (
	"fmt"
	"strconv"
	"strings"
)

type Sign struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Glyph    string   `json:"glyph"`
	Category string   `json:"category"`
	Values   []string `json:"values"`
	Note     string   `json:"note"`
}

var signTable = []Sign{
	{ID: "*08", Label: "a", Glyph: "𐀀", Category: "basic", Values: []string{"a", "ā", "ai"}, Note: "Revised table: /ā, ă, ai/ → α/η, α, αι. The Greek equivalent η applies to ā. /au/ requires the dedicated au/a₄ sign or an explicitly written sequence."},
	{ID: "*38", Label: "e", Glyph: "𐀁", Category: "basic", Values: []string{"e", "ē", "ei"}, Note: "Revised table: /e, ē, ei/ → ε, η, ει. /eu/ requires an explicitly written sequence."},
	{ID: "*28", Label: "i", Glyph: "𐀂", Category: "basic", Values: []string{"i", "ī"}, Note: "Vowel quantity and accent are not marked (rule 2)."},
	{ID: "*61", Label: "o", Glyph: "𐀃", Category: "basic", Values: []string{"o", "ō", "oi", "ou"}, Note: "Revised table: /ō, ŏ, oi, ou/ → ω, ο, οι, ου; Greek ωι (also ῳ) only at the word end, with no following Y element."},
	{ID: "*10", Label: "u", Glyph: "𐀄", Category: "basic", Values: []string{"u"}, Note: "Vowel quantity and accent are not marked (rule 2)."},
	{ID: "*01", Label: "da", Glyph: "𐀅", Category: "basic", Values: []string{"da"}, Note: "No distinction of vowel quantity or accent. The d series is distinct from t."},
	{ID: "*45", Label: "de", Glyph: "𐀆", Category: "basic", Values: []string{"de"}, Note: "No distinction of vowel quantity or accent. The d series is distinct from t."},
	{ID: "*07", Label: "di", Glyph: "𐀇", Category: "basic", Values: []string{"di"}, Note: "No distinction of vowel quantity or accent. The d series is distinct from t."},
	{ID: "*14", Label: "do", Glyph: "𐀈", Category: "basic", Values: []string{"do"}, Note: "No distinction of vowel quantity or accent. The d series is distinct from t. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*51", Label: "du", Glyph: "𐀉", Category: "basic", Values: []string{"du"}, Note: "No distinction of vowel quantity or accent. The d series is distinct from t."},
	{ID: "*57", Label: "ja", Glyph: "𐀊", Category: "basic", Values: []string{"ja"}, Note: "Revised table, row 21: /j/ → ∅ after i, → ι after any other vowel. Other environments are not specified."},
	{ID: "*46", Label: "je", Glyph: "𐀋", Category: "basic", Values: []string{"je"}, Note: "Revised table, row 21: /j/ → ∅ after i, → ι after any other vowel. Other environments are not specified."},
	{ID: "*36", Label: "jo", Glyph: "𐀍", Category: "basic", Values: []string{"jo"}, Note: "Revised table, row 21: /j/ → ∅ after i, → ι after any other vowel. Other environments are not specified. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*77", Label: "ka", Glyph: "𐀏", Category: "basic", Values: []string{"ka", "ga", "kʰa"}, Note: "The k series represents /k, kʰ, g/ → κ, γ, χ, κκ in the revised table. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*44", Label: "ke", Glyph: "𐀐", Category: "basic", Values: []string{"ke", "ge", "kʰe"}, Note: "The k series represents /k, kʰ, g/ → κ, γ, χ, κκ in the revised table. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*67", Label: "ki", Glyph: "𐀑", Category: "basic", Values: []string{"ki", "gi", "kʰi"}, Note: "The k series represents /k, kʰ, g/ → κ, γ, χ, κκ in the revised table. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*70", Label: "ko", Glyph: "𐀒", Category: "basic", Values: []string{"ko", "go", "kʰo"}, Note: "The k series represents /k, kʰ, g/ → κ, γ, χ, κκ in the revised table. Gemination retains its separate spelling check. Vowel quantity and accent are not marked. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*81", Label: "ku", Glyph: "𐀓", Category: "basic", Values: []string{"ku", "gu", "kʰu"}, Note: "The k series represents /k, kʰ, g/ → κ, γ, χ, κκ in the revised table. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*80", Label: "ma", Glyph: "𐀔", Category: "basic", Values: []string{"ma"}, Note: "Revised table: /m/ → μ or μμ. Gemination is not independently distinguished in the written sign."},
	{ID: "*13", Label: "me", Glyph: "𐀕", Category: "basic", Values: []string{"me"}, Note: "Revised table: /m/ → μ or μμ. Gemination is not independently distinguished in the written sign."},
	{ID: "*73", Label: "mi", Glyph: "𐀖", Category: "basic", Values: []string{"mi"}, Note: "Revised table: /m/ → μ or μμ. Gemination is not independently distinguished in the written sign."},
	{ID: "*15", Label: "mo", Glyph: "𐀗", Category: "basic", Values: []string{"mo"}, Note: "Revised table: /m/ → μ or μμ. Gemination is not independently distinguished in the written sign. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*23", Label: "mu", Glyph: "𐀘", Category: "basic", Values: []string{"mu"}, Note: "Revised table: /m/ → μ or μμ. Gemination is not independently distinguished in the written sign."},
	{ID: "*06", Label: "na", Glyph: "𐀙", Category: "basic", Values: []string{"na"}, Note: "Revised table: /n, ŋ/ → ν, νν, γ. Nasal γ is recognized before γ/κ/χ/ξ, without a general equivalence of ν and γ."},
	{ID: "*24", Label: "ne", Glyph: "𐀚", Category: "basic", Values: []string{"ne"}, Note: "Revised table: /n, ŋ/ → ν, νν, γ. Nasal γ is recognized before γ/κ/χ/ξ, without a general equivalence of ν and γ."},
	{ID: "*30", Label: "ni", Glyph: "𐀛", Category: "basic", Values: []string{"ni"}, Note: "Revised table: /n, ŋ/ → ν, νν, γ. Nasal γ is recognized before γ/κ/χ/ξ, without a general equivalence of ν and γ."},
	{ID: "*52", Label: "no", Glyph: "𐀜", Category: "basic", Values: []string{"no"}, Note: "Revised table: /n, ŋ/ → ν, νν, γ. Nasal γ is recognized before γ/κ/χ/ξ, without a general equivalence of ν and γ. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*55", Label: "nu", Glyph: "𐀝", Category: "basic", Values: []string{"nu"}, Note: "Revised table: /n, ŋ/ → ν, νν, γ. Nasal γ is recognized before γ/κ/χ/ξ, without a general equivalence of ν and γ."},
	{ID: "*03", Label: "pa", Glyph: "𐀞", Category: "basic", Values: []string{"pa", "pʰa", "ba"}, Note: "The p series represents /p, pʰ, b/ → π, φ, β, ππ in the revised table; gemination retains its separate spelling check."},
	{ID: "*72", Label: "pe", Glyph: "𐀟", Category: "basic", Values: []string{"pe", "pʰe", "be"}, Note: "The p series represents /p, pʰ, b/ → π, φ, β, ππ in the revised table; gemination retains its separate spelling check."},
	{ID: "*39", Label: "pi", Glyph: "𐀠", Category: "basic", Values: []string{"pi", "pʰi", "bi"}, Note: "The p series represents /p, pʰ, b/ → π, φ, β, ππ in the revised table; gemination retains its separate spelling check."},
	{ID: "*11", Label: "po", Glyph: "𐀡", Category: "basic", Values: []string{"po", "pʰo", "bo"}, Note: "The p series represents /p, pʰ, b/ → π, φ, β, ππ in the revised table; gemination retains its separate spelling check. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*50", Label: "pu", Glyph: "𐀢", Category: "basic", Values: []string{"pu", "pʰu", "bu"}, Note: "The p series represents /p, pʰ, b/ → π, φ, β, ππ in the revised table; gemination retains its separate spelling check."},
	{ID: "*16", Label: "qa", Glyph: "𐀣", Category: "basic", Values: []string{"kʷa", "gʷa", "kʷʰa"}, Note: "q is a single labiovelar phoneme. Greek equivalents κ/γ/χ next to υ or before j, τ/δ/θ before ε/ι (Aeolic only ι), π/β/φ elsewhere. Local hypothesized stem context is checked after auxiliary vowels."},
	{ID: "*78", Label: "qe", Glyph: "𐀤", Category: "basic", Values: []string{"kʷe", "gʷe", "kʷʰe"}, Note: "q is a single labiovelar phoneme. Greek equivalents κ/γ/χ next to υ or before j, τ/δ/θ before ε/ι (Aeolic only ι), π/β/φ elsewhere. Local hypothesized stem context is checked after auxiliary vowels."},
	{ID: "*21", Label: "qi", Glyph: "𐀥", Category: "basic", Values: []string{"kʷi", "gʷi", "kʷʰi"}, Note: "q is a single labiovelar phoneme. Greek equivalents κ/γ/χ next to υ or before j, τ/δ/θ before ε/ι (Aeolic only ι), π/β/φ elsewhere. Local hypothesized stem context is checked after auxiliary vowels."},
	{ID: "*32", Label: "qo", Glyph: "𐀦", Category: "basic", Values: []string{"kʷo", "gʷo", "kʷʰo"}, Note: "q is a single labiovelar phoneme. Greek equivalents κ/γ/χ next to υ or before j, τ/δ/θ before ε/ι (Aeolic only ι), π/β/φ elsewhere. Local hypothesized stem context is checked after auxiliary vowels. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*60", Label: "ra", Glyph: "𐀨", Category: "basic", Values: []string{"ra", "la"}, Note: "The r series represents /r, l/ → ρ, λ, λλ, ρρ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*27", Label: "re", Glyph: "𐀩", Category: "basic", Values: []string{"re", "le"}, Note: "The r series represents /r, l/ → ρ, λ, λλ, ρρ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*53", Label: "ri", Glyph: "𐀪", Category: "basic", Values: []string{"ri", "li"}, Note: "The r series represents /r, l/ → ρ, λ, λλ, ρρ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*02", Label: "ro", Glyph: "𐀫", Category: "basic", Values: []string{"ro", "lo"}, Note: "The r series represents /r, l/ → ρ, λ, λλ, ρρ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*26", Label: "ru", Glyph: "𐀬", Category: "basic", Values: []string{"ru", "lu"}, Note: "The r series represents /r, l/ → ρ, λ, λλ, ρρ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*31", Label: "sa", Glyph: "𐀭", Category: "basic", Values: []string{"sa"}, Note: "The s series represents /s/ → σ, σσ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*09", Label: "se", Glyph: "𐀮", Category: "basic", Values: []string{"se"}, Note: "The s series represents /s/ → σ, σσ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*41", Label: "si", Glyph: "𐀯", Category: "basic", Values: []string{"si"}, Note: "The s series represents /s/ → σ, σσ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*12", Label: "so", Glyph: "𐀰", Category: "basic", Values: []string{"so"}, Note: "The s series represents /s/ → σ, σσ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*58", Label: "su", Glyph: "𐀱", Category: "basic", Values: []string{"su"}, Note: "The s series represents /s/ → σ, σσ. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*59", Label: "ta", Glyph: "𐀲", Category: "basic", Values: []string{"ta", "tʰa"}, Note: "The t series represents /t, tʰ/ → τ, θ, ττ, separately from d. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*04", Label: "te", Glyph: "𐀳", Category: "basic", Values: []string{"te", "tʰe"}, Note: "The t series represents /t, tʰ/ → τ, θ, ττ, separately from d. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*37", Label: "ti", Glyph: "𐀴", Category: "basic", Values: []string{"ti", "tʰi"}, Note: "The t series represents /t, tʰ/ → τ, θ, ττ, separately from d. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*05", Label: "to", Glyph: "𐀵", Category: "basic", Values: []string{"to", "tʰo"}, Note: "The t series represents /t, tʰ/ → τ, θ, ττ, separately from d. Gemination retains its separate spelling check. Vowel quantity and accent are not marked. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*69", Label: "tu", Glyph: "𐀶", Category: "basic", Values: []string{"tu", "tʰu"}, Note: "The t series represents /t, tʰ/ → τ, θ, ττ, separately from d. Gemination retains its separate spelling check. Vowel quantity and accent are not marked."},
	{ID: "*54", Label: "wa", Glyph: "𐀷", Category: "basic", Values: []string{"wa"}, Note: "Revised table: /w/ → Ϝ or absence in Greek. Graphic transition after u is also tested."},
	{ID: "*75", Label: "we", Glyph: "𐀸", Category: "basic", Values: []string{"we"}, Note: "Revised table: /w/ → Ϝ or absence in Greek. Graphic transition after u is also tested."},
	{ID: "*40", Label: "wi", Glyph: "𐀹", Category: "basic", Values: []string{"wi"}, Note: "Revised table: /w/ → Ϝ or absence in Greek. Graphic transition after u is also tested."},
	{ID: "*42", Label: "wo", Glyph: "𐀺", Category: "basic", Values: []string{"wo"}, Note: "Revised table: /w/ → Ϝ or absence in Greek. Graphic transition after u is also tested. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*17", Label: "za", Glyph: "𐀼", Category: "basic", Values: []string{"za", "kja", "gja", "dja", "kʷja", "gʷja"}, Note: "Revised table: /z, kj, gj, dj, kʷj, gʷj/ with Greek κι/γι/χι/δι/πι/βι/φι. Sequences with ι are checked as units. Explicit /z/ from the phonetic column is retained."},
	{ID: "*74", Label: "ze", Glyph: "𐀽", Category: "basic", Values: []string{"ze", "kje", "gje", "dje", "kʷje", "gʷje"}, Note: "Revised table: /z, kj, gj, dj, kʷj, gʷj/ with Greek κι/γι/χι/δι/πι/βι/φι. Sequences with ι are checked as units. Explicit /z/ from the phonetic column is retained."},
	{ID: "*20", Label: "zo", Glyph: "𐀿", Category: "basic", Values: []string{"zo", "kjo", "gjo", "djo", "kʷjo", "gʷjo"}, Note: "Revised table: /z, kj, gj, dj, kʷj, gʷj/ with Greek κι/γι/χι/δι/πι/βι/φι. Sequences with ι are checked as units. Explicit /z/ from the phonetic column is retained. The o-quality vowel retains ου and may correspond to ωι (also ῳ) only word-finally, with Y = ∅."},
	{ID: "*25", Label: "a2", Glyph: "𐁀", Category: "additional", Values: []string{"ha"}, Note: "Revised table: /ha/ → ἁ or α. Greek may have rough or smooth breathing."},
	{ID: "*43", Label: "a3", Glyph: "𐁁", Category: "additional", Values: []string{"ai"}, Note: "Also ai. Separate notation of initial /h/ is not required. Rule 4."},
	{ID: "*85", Label: "au", Glyph: "𐁂", Category: "additional", Values: []string{"au"}, Note: "Also a4: alternative name for the same recognized sign, distinct from hypothetical a5."},
	{ID: "*71", Label: "dwe", Glyph: "𐁃", Category: "additional", Values: []string{"dwe"}, Note: "Additional sign. Analytic spelling de-we: rule 8."},
	{ID: "*90", Label: "dwo", Glyph: "𐁄", Category: "additional", Values: []string{"dwo", "duwō"}, Note: "The /duwō/ analysis depends on the word; it is not a universal equivalence."},
	{ID: "*48", Label: "nwa", Glyph: "𐁅", Category: "additional", Values: []string{"nwa"}, Note: "Additional sign. Analytic spelling nu-wa: rule 8."},
	{ID: "*29", Label: "pu2", Glyph: "𐁆", Category: "additional", Values: []string{"pʰu"}, Note: "The revised table specifies /pʰu/ → φυ."},
	{ID: "*62", Label: "pte", Glyph: "𐁇", Category: "additional", Values: []string{"pte", "pʰtʰe"}, Note: "Also analytic pe-te in particular words. Older /pje/ is a historical hypothesis."},
	{ID: "*76", Label: "ra2", Glyph: "𐁈", Category: "additional", Values: []string{"rra", "lla"}, Note: "The revised table specifies only geminate liquids rr/ll for this special sign."},
	{ID: "*68", Label: "ro2", Glyph: "𐁊", Category: "additional", Values: []string{"rro", "llo"}, Note: "The revised table specifies only geminate liquids rr/ll for this special sign."},
	{ID: "*33", Label: "ra3", Glyph: "𐁉", Category: "additional", Values: []string{"rai", "lai"}, Note: "Also rai. More explicit notation of diphthongal /i/ than ra."},
	{ID: "*66", Label: "ta2", Glyph: "𐁋", Category: "additional", Values: []string{"tja", "sta"}, Note: "Established conventional identity, disputed pronunciation: /tja/ or /sta/ according to Melena."},
	{ID: "*87", Label: "twe", Glyph: "𐁌", Category: "additional", Values: []string{"twe", "tʰwe"}, Note: "Additional sign; the general aspiration option of the t series applies."},
	{ID: "*91", Label: "two", Glyph: "𐁍", Category: "additional", Values: []string{"two", "tʰwo"}, Note: "Additional sign; the general aspiration option of the t series applies."},
	{ID: "*18", Label: "*18", Glyph: "𐁐", Category: "unknown", Values: []string{"sto"}, Note: "Hypothetical to2??, perhaps /sto/. This transliteration is not established."},
	{ID: "*19", Label: "*19", Glyph: "𐁑", Category: "unknown", Values: []string{}, Note: "Hypothetical ru2??. The table does not specify exact articulation."},
	{ID: "*22", Label: "*22", Glyph: "𐁒", Category: "unknown", Values: []string{"mbi", "mbʰi"}, Note: "Hypothetical pi2??. Prenasalized /mb(h)/ is an interpretive proposal, not an established reading."},
	{ID: "*34", Label: "*34", Glyph: "𐁓", Category: "unknown", Values: []string{"ˣai"}, Note: "Hypothetical a5??, formerly also *35. ˣ indicates a special onset, not established /x/."},
	{ID: "*47", Label: "*47", Glyph: "𐁔", Category: "unknown", Values: []string{}, Note: "Untranscribed in Melena’s table. Salgarella reports the alternative i2? separately."},
	{ID: "*49", Label: "*49", Glyph: "𐁕", Category: "unknown", Values: []string{}, Note: "Untranscribed; no proposed value in this table."},
	{ID: "*56", Label: "*56", Glyph: "𐁖", Category: "unknown", Values: []string{"mba", "mbʰa"}, Note: "Hypothetical pa2??. The prenasalized /mb(h)/ series is an interpretive proposal."},
	{ID: "*63", Label: "*63", Glyph: "𐁗", Category: "unknown", Values: []string{"ji", "zi"}, Note: "ji?? or zi??: two hypothetical values of the same sign."},
	{ID: "*64", Label: "*64", Glyph: "𐁘", Category: "unknown", Values: []string{"twi"}, Note: "Hypothetical twi??. Alternative swi? is not treated as established."},
	{ID: "*65", Label: "*65", Glyph: "𐀎", Category: "unknown", Values: []string{"ju", "zu"}, Note: "ju?? or zu??: two hypothetical values of the same sign. The Unicode name JU does not establish a reading under the rule document."},
	{ID: "*79", Label: "*79", Glyph: "𐁙", Category: "unknown", Values: []string{"wjo"}, Note: "Hypothetical wo2??, tentatively associated with /wjo/."},
	{ID: "*82", Label: "*82", Glyph: "𐁚", Category: "unknown", Values: []string{"twa"}, Note: "Hypothetical twa??. Alternative swa? is not treated as established."},
	{ID: "*83", Label: "*83", Glyph: "𐁛", Category: "unknown", Values: []string{"nwe"}, Note: "Hypothetical nwe??. Alternative ste? is not treated as established."},
	{ID: "*86", Label: "*86", Glyph: "𐁜", Category: "unknown", Values: []string{"dwa"}, Note: "Hypothetical dwa??."},
	{ID: "*92", Label: "*92", Glyph: "", Category: "unknown", Values: []string{"sja"}, Note: "sja?? / sa2??: different proposals for the same sign. There is no separate Unicode character in the basic block."},
	{ID: "*89", Label: "*89", Glyph: "𐁝", Category: "unknown", Values: []string{}, Note: "Encoded Unicode sign B089 not included in the Rules tables. It remains untranscribed."},
}

// Signs returns independent copies so callers cannot mutate the registry.
func Signs() []Sign {
	out := make([]Sign, len(signTable))
	for i, s := range signTable {
		out[i] = s
		out[i].Values = append([]string{}, s.Values...)
	}
	return out
}

var signIndex = func() map[string]int {
	out := make(map[string]int)
	for i, s := range signTable {
		out[s.ID] = i
		out[s.Label] = i
		if s.Glyph != "" {
			out[s.Glyph] = i
		}
	}
	aliases := map[string]string{
		"ai": "*43", "a3": "*43", "a4": "*85", "rai": "*33",
		"to2": "*18", "ru2": "*19", "pi2": "*22", "a5": "*34",
		"*35": "*34", "pa2": "*56", "ji": "*63", "zi": "*63", "ji/zi": "*63",
		"twi": "*64", "ju": "*65", "zu": "*65", "ju/zu": "*65",
		"wo2": "*79", "twa": "*82", "nwe": "*83", "dwa": "*86",
		"sa2": "*92", "sja": "*92",
	}
	for alias, id := range aliases {
		out[alias] = out[id]
	}
	return out
}()

func resolveSign(token string) (Sign, bool) {
	token = strings.ToLower(strings.TrimSpace(token))
	token = strings.NewReplacer("₀", "0", "₁", "1", "₂", "2", "₃", "3", "₄", "4", "₅", "5", "₆", "6", "₇", "7", "₈", "8", "₉", "9").Replace(token)
	token = strings.TrimRight(token, "?")
	digits := token
	if strings.HasPrefix(digits, "*") || strings.HasPrefix(digits, "b") {
		digits = digits[1:]
	}
	if n, err := strconv.Atoi(digits); err == nil && n > 0 {
		token = fmt.Sprintf("*%02d", n)
	}
	i, ok := signIndex[token]
	if !ok {
		return Sign{}, false
	}
	s := signTable[i]
	s.Values = append([]string{}, s.Values...)
	return s, true
}
