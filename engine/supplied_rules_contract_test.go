package engine

import (
	"math"
	"testing"
)

// These contracts are independently derived from the two documents supplied
// on 2026-12-06, with the a/e alternatives revised by LexiB_Complete 1.6.6.
// They test spelling compatibility, not the existence, meaning,
// or preferred interpretation of any lexical item. ASCII phones follow the
// engine's documented convention: E = eta, P = ph, K = kh, T = th.
// Source locators refer to document sections/rules or phonetic-table pages, not implementation details.
func TestSuppliedRulesContract(t *testing.T) {
	cases := []struct {
		name, spelling, source string
		accept, reject         []string
	}{
		{
			name: "ordinary_a_excludes_unwritten_diphthong_u", spelling: "a",
			source: "LexiB_Complete 1.6.6, §2 phonetic table, a row: ā, ă, ai",
			accept: []string{"a", "A", "ai", "E"}, reject: []string{"au", "a:u"},
		},
		{
			name: "ordinary_e_excludes_unwritten_diphthong_u", spelling: "re-ko",
			source: "LexiB_Complete 1.6.6, §2 phonetic table, e row: e, ē, ei",
			accept: []string{"lekos", "lEkos", "leikos"}, reject: []string{"leukos", "le:ukos"},
		},
		{
			name: "ordinary_o_can_omit_diphthong_u", spelling: "o",
			source: "Φωνητικές μετεγγραφές LB, p.1 row3; LB rules(2).docx §4 rule5",
			accept: []string{"ou"}, reject: []string{"o:u"},
		},
		{
			name: "a_includes_eta_realization_of_long_alpha", spelling: "a",
			source: "Φωνητικές μετεγγραφές LB, p.1 row1 (ā > α/η)",
			accept: []string{"a", "A", "E"}, reject: []string{"e", "o"},
		},
		{
			name: "a3_is_fixed_ai", spelling: "a₃",
			source: "Φωνητικές μετεγγραφές LB, p.1 row6",
			accept: []string{"ai"}, reject: []string{"a", "au", "E"},
		},
		{
			name: "a4_is_fixed_au", spelling: "a₄",
			source: "Φωνητικές μετεγγραφές LB, p.1 row7",
			accept: []string{"au"}, reject: []string{"a", "ai", "E"},
		},
		{
			name: "ra2_contains_one_of_two_geminate_liquids", spelling: "ra₂",
			source: "Φωνητικές μετεγγραφές LB, p.2 row18",
			accept: []string{"rra", "lla"}, reject: []string{"rja", "lja", "rla", "lra"},
		},
		{
			name: "ro2_contains_one_of_two_geminate_liquids", spelling: "ro₂",
			source: "Φωνητικές μετεγγραφές LB, p.2 row19",
			accept: []string{"rro", "llo"}, reject: []string{"rjo", "ljo", "rlo", "lro"},
		},
		{
			name: "pu2_is_aspirated_only", spelling: "pu₂",
			source: "Φωνητικές μετεγγραφές LB, p.2 row23",
			accept: []string{"Pu"}, reject: []string{"pu", "bu"},
		},
		{
			name: "z_greek_sequences_preserve_their_i", spelling: "za",
			source: "Φωνητικές μετεγγραφές LB, p.2 row24",
			accept: []string{"za", "kia", "gia", "Kia", "dia", "pia", "bia", "Pia"},
			reject: []string{"ka", "ga", "Ka", "da", "pa", "ba", "Pa", "ki"},
		},
		{
			name: "q_default_context_is_labial", spelling: "qa",
			source: "Φωνητικές μετεγγραφές LB, p.2 row14 (elsewhere)",
			accept: []string{"pa", "ba", "Pa"}, reject: []string{"ta", "da", "Ta", "ka", "ga", "Ka"},
		},
		{
			name: "q_before_i_is_dental", spelling: "qi",
			source: "Φωνητικές μετεγγραφές LB, p.2 row14 (including Aeolic before i)",
			accept: []string{"ti", "di", "Ti"}, reject: []string{"pi", "bi", "Pi", "ki"},
		},
		{
			name: "q_before_e_keeps_dental_and_aeolic_labial", spelling: "qe",
			source: "Φωνητικές μετεγγραφές LB, p.2 row14",
			accept: []string{"te", "de", "Te", "pe", "be", "Pe"}, reject: []string{"ke", "ge", "Ke"},
		},
		{
			name: "q_after_u_is_velar", spelling: "u-qa",
			source: "Φωνητικές μετεγγραφές LB, p.2 row14 (before/after upsilon)",
			accept: []string{"uka", "uga", "uKa"}, reject: []string{"upa", "uba", "uPa", "uta"},
		},
		{
			name: "q_u_context_has_priority_over_front_vowel_context", spelling: "u-qe",
			source: "Φωνητικές μετεγγραφές LB, p.2 row14; explicit implementation resolution of overlapping contexts",
			accept: []string{"uke", "uge", "uKe"}, reject: []string{"upe", "ube", "uPe", "ute"},
		},
		{
			name: "q_before_latent_j_uses_actual_cluster_context", spelling: "qa-ja",
			source: "LB rules(2).docx §3 rule2 plus Φωνητικές μετεγγραφές LB p.2 rows14/21: qja, no postconsonantal j loss",
			accept: []string{"kja"}, reject: []string{"ka", "pa", "ta"},
		},
		{
			name: "q_before_latent_j_rejects_unspecified_auxiliary_i", spelling: "qi-ja",
			source: "Φωνητικές μετεγγραφές LB p.2 rows14/21; LB-rules.docx pp. 2–3: auxiliary i before j is not an exception",
			reject: []string{"ka", "pa", "ta"},
		},
		{
			name: "written_w_can_have_zero_greek_realization", spelling: "wa",
			source: "Φωνητικές μετεγγραφές LB, p.2 row20",
			accept: []string{"wa", "a"}, reject: []string{"o"},
		},
		{
			name: "written_j_has_no_unconditional_initial_loss", spelling: "ja",
			source: "Φωνητικές μετεγγραφές LB, p.2 row21",
			accept: []string{"ja"}, reject: []string{"a", "o"},
		},
		{
			name: "omitted_r_before_w_survives_w_loss", spelling: "ko-wo",
			source: "LB rules(2).docx §3 rule4 korwos example plus Φωνητικές μετεγγραφές LB p.2 row20",
			accept: []string{"korwos", "koros"}, reject: []string{"kosmos"},
		},
		{
			name: "mn_must_retain_written_m", spelling: "a-ni-so",
			source: "LB rules(2).docx §3 rule4 mnV = mV-nV",
			reject: []string{"amnisos"},
		},
		{
			name: "sm_must_retain_written_s", spelling: "do-mo",
			source: "LB rules(2).docx §3 rule4 smV = sV-mV",
			reject: []string{"dosmos"},
		},
		{
			name: "nw_must_retain_written_n", spelling: "ke-se-wi-jo",
			source: "LB rules(2).docx §3 rule4 nwV = nu-wV or nV-wV",
			reject: []string{"ksenwion"},
		},
		{
			name: "sw_must_retain_written_s", spelling: "wi-wo",
			source: "LB rules(2).docx §3 rule4 swV = sV-wV",
			reject: []string{"wiswo"},
		},
		{
			name: "wr_must_retain_written_w_if_w_is_present", spelling: "ri-no",
			source: "LB rules(2).docx §3 rule4 wrV = wV-rV",
			reject: []string{"wrinos"},
		},
		{
			name: "one_written_vowel_can_represent_two_not_unbounded_vowels", spelling: "a",
			source: "LB rules(2).docx §4 rule2: two successive identical vowels",
			accept: []string{"aa"}, reject: []string{"aaa"},
		},
		{
			name: "two_written_vowels_are_not_a_single_long_vowel", spelling: "a-a",
			source: "LB rules(2).docx §4 rules2/3 distinguish succession and quantity",
			accept: []string{"aa"}, reject: []string{"A"},
		},
		{
			name: "final_p_s_uses_previous_vowel", spelling: "ka-pa",
			source: "LB rules(2).docx §3 rule6 includes C = k, p, kʷ",
			accept: []string{"kaps"}, reject: []string{"kap"},
		},
		{
			name: "final_p_s_does_not_take_an_arbitrary_vowel", spelling: "ka-pe",
			source: "LB rules(2).docx §3 rule6 v_dummy = previous real V",
			reject: []string{"kaps"},
		},
		{
			name: "m_table_typo_does_not_change_m_into_n", spelling: "ma",
			source: "Φωνητικές μετεγγραφές LB p.2 row12 sign m and Greek μ; LB rules(2).docx §3 rule4 mn",
			accept: []string{"ma"}, reject: []string{"na", "sma"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			for _, phones := range tc.accept {
				t.Run("accept_"+phones, func(t *testing.T) {
					trace, score, accepted := matchTokens(phones, labels, false)
					if !accepted {
						t.Fatalf("%s → /%s/ rejected; supplied contract: %s", tc.spelling, phones, tc.source)
					}
					if len(trace) == 0 || math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
						t.Errorf("accepted possibility has invalid trace/score: trace=%v score=%v", trace, score)
					}
					// The matching rule is unusable if the dictionary's primary
					// retrieval key never appears in this spelling's query keys.
					assertIndexContains(t, phones, labels)
				})
			}
			for _, phones := range tc.reject {
				t.Run("reject_"+phones, func(t *testing.T) {
					if trace, _, accepted := matchTokens(phones, labels, false); accepted {
						t.Errorf("%s → /%s/ accepted outside supplied contract %s; trace=%v", tc.spelling, phones, tc.source, trace)
					}
				})
			}
		})
	}
}
