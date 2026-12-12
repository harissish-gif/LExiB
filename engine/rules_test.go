package engine

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// Retained examples plus the revised LB rules(2).docx constraints. Superseded
// phonetic values are covered by supplied_rules_contract_test.go. They test
// independently of the dictionary contents or any one known lemma.
func TestRulesDocumentExamples(t *testing.T) {
	cases := []struct {
		name, spelling, phones string
	}{
		{"auxiliary_vowel_before_liquid", "ti-ri-po", "tripos"},
		{"r_l_neutralization", "ri-no", "linon"},
		{"liquid_before_stop", "ka-ko", "Kalkos"},
		{"omitted_diphthong_i_and_final_n", "po-me", "poimEn"},
		{"retained_diphthong_u", "re-u-ko", "leukos"},
		{"nasal_before_stop", "pa-te", "pantes"},
		{"initial_s_and_liquid_before_nasal", "pe-ma", "sperma"},
		{"two_written_stops", "te-ko-to-ne", "tektones"},
		{"stop_nasal_and_graphical_j", "po-ti-ni-ja", "potnia"},
		{"written_stop_before_s", "a-ko-so-ne", "aksones"},
		{"written_mn", "a-mi-ni-so", "amnisos"},
		{"written_sm", "do-so-mo", "dosmos"},
		{"explicit_ha", "a2-te-ro", "hateron"},
		{"unwritten_h_and_diphthong_i", "e-ke", "heKei"},
		{"final_stop_before_unwritten_s", "wa-na-ka", "wanaks"},
		{"unwritten_final_ns", "a-ro-u-ra", "arourans"},
		{"au_and_omitted_oi_second_element", "na-u-do-mo", "naudomoi"},
		{"three_consonants_written", "re-u-ko-to-ro", "leuktron"},
		{"three_consonants_nasal_omitted", "a-to-ro-qo", "anTrOqos"},
		{"compound_pte", "pte-re-wa", "pterewa"},
		{"explicit_special_rai", "e-ra3-wo", "elaiwon"},
		{"ordinary_ra_with_omitted_i", "e-ra-wo", "elaiwon"},
		{"geminate_and_liquid_omission", "mi-to-we-sa", "miltowessa"},
		{"aspirated_t_voiced_k_final_r", "tu-ka-te", "TugatEr"},
		{"liquid_before_nasal", "a-mo", "armo"},
		{"liquid_before_w", "ko-wa", "korwa"},
		{"s_before_stop_inside_word", "wa-tu", "wastu"},
		{"written_sw", "wi-so-wo", "wiswo"},
		{"written_nw", "ke-se-nu-wi-jo", "ksenwion"},
		{"written_wr", "wi-ri-no", "wrinos"},
		{"following_vowel_before_w", "do-wo", "dwo"},
		{"special_u_before_w", "du-wo", "dwo"},
		{"same_vowel_before_j_after_stop", "ka-ja", "kja"},
		{"explicit_diphthong_i", "ko-to-i-na", "ktoina"},
		{"unwritten_diphthong_i", "ko-to-na", "ktoina"},
		{"aspirated_compound_pte", "di-pte-ra", "diPTera"},
		{"analytic_pte", "pe-te-re-wa", "pterewa"},
		{"compound_nwa", "pe-ru-si-nwa", "perusinwa"},
		{"analytic_nwa", "pe-ru-si-nu-wa", "perusinwa"},
		{"compound_dwe", "te-mi-dwe-te", "temidwete"},
		{"analytic_dwe", "te-mi-de-we-te", "temidwete"},
		{"compound_twe", "o-da-twe-ta", "odatweta"},
		{"analytic_twe", "o-da-tu-we-ta", "odatweta"},
		{"graphical_j_after_i", "i-je-ro", "hieron"},
		{"graphical_w_after_u", "tu-wo", "tuo"},
		{"unwritten_intervocalic_h", "wa-tu-o-ko", "wastuhoKos"},
		{"unwritten_h_in_alternative_spelling", "pa-we-a", "Parweha"},
		{"explicit_h_in_alternative_spelling", "pa-we-a2", "Parweha"},
		{"copying_final_auxiliary_u", "o-nu-ku", "onuks"},
		{"shorter_final_stop_s_spelling", "to-ra", "TOraks"},
		{"fully_written_final_stop_s_spelling", "to-ra-ka", "TOraks"},
		{"source_leptos_counterexample", "re-po-to", "leptos"},
		{"disyllabic_special_dwo", "dwo", "duwO"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			trace, score, ok := matchTokens(tc.phones, labels, false)
			if !ok {
				t.Errorf("Rules example %s → /%s/ was rejected", tc.spelling, tc.phones)
			} else {
				if len(trace) == 0 {
					t.Error("an accepted Rules example must expose its rule explanation")
				}
				if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
					t.Errorf("invalid ranking cost: %v", score)
				}
			}
			assertIndexContains(t, tc.phones, labels)
		})
	}
}

// Matching a coarse search key is not enough: the final matcher must reject
// these unsupported transformations. Greek glide loss explicitly supplied by
// the new phonetic table is tested separately as a permitted step-3 mapping.
func TestRulesDoNotAllowArbitraryDeletion(t *testing.T) {
	cases := []struct {
		name, spelling, phones string
	}{
		{"t_is_not_d", "ti", "di"},
		{"d_is_not_t", "di", "ti"},
		{"double_a_is_not_quantity", "a-a", "A"},
		{"n_in_mn_cannot_disappear", "a-mi-so", "amnisos"},
		{"m_in_mn_cannot_disappear", "a-ni-so", "amnisos"},
		{"s_in_sm_cannot_disappear", "do-mo", "dosmos"},
		{"s_in_sw_cannot_disappear", "wi-wo", "wiswo"},
		{"n_before_w_cannot_disappear", "ke-se-wi-jo", "ksenwion"},
		{"initial_w_cannot_disappear", "ri-no", "wrinos"},
		{"wrong_real_vowel", "po-me", "pomos"},
		{"non_copying_final_auxiliary_a", "o-nu-ka", "onuks"},
		{"wrong_auxiliary_vowel", "ta-ri-po", "tripos"},
		{"wrong_cluster_following_vowel", "ti-ra-po", "tripos"},
		{"diaeretic_i_is_not_diphthong_i", "a", "a:i"},
		{"diaeretic_i_inside_word", "po-me", "po:imEn"},
		{"geminate_is_not_a_free_extra_sign", "pa-pa-pa", "pappa"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, ok := matchTokens(tc.phones, mustLabels(t, tc.spelling), false)
			if ok {
				t.Errorf("unsupported transformation accepted: %s → /%s/", tc.spelling, tc.phones)
			}
		})
	}
}

// Boundary probes exercise only compatibility accepted by the matcher; these
// artificial sequences are not assertions that particular Mycenaean words
// existed. The i of a diphthong may be omitted yet still trigger graphical j
// before the following vowel, including after a compound sign's expansion.
func TestRetrievalAcrossDiphthongAndSpecialSignBoundaries(t *testing.T) {
	cases := []struct{ spelling, phones string }{
		{"a-o", "haios"},
		{"a-i-o", "haios"},
		{"a3-o", "aios"},
		{"a3-jo", "aios"},
		{"ra3-o", "raios"},
		{"pte-o", "pteios"},
		{"nwa-o", "nwaios"},
		{"dwo-i-o", "duwOios"},
	}
	for _, tc := range cases {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			if _, _, ok := matchTokens(tc.phones, labels, false); !ok {
				t.Errorf("the documented component rules should accept %s → /%s/", tc.spelling, tc.phones)
				return
			}
			assertIndexContains(t, tc.phones, labels)
		})
	}
}

func TestVowelSequencesKeepTheirDistinctions(t *testing.T) {
	cases := []struct {
		spelling, phones string
	}{
		{"a", "a"},
		{"a", "A"},
		{"a-a", "aa"},
		{"a-a", "aha"},
		{"a-i", "ai"},
		{"a-i", "a:i"},
		{"e-i", "ei"},
		{"e-i", "e:i"},
		{"a-u", "au"},
		{"a-u", "a:u"},
		{"a3", "ai"},
		{"au", "au"},
	}
	for _, tc := range cases {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			if _, _, ok := matchTokens(tc.phones, labels, false); !ok {
				t.Errorf("valid explicit vowel sequence rejected: %s → /%s/", tc.spelling, tc.phones)
			}
			assertIndexContains(t, tc.phones, labels)
		})
	}
}

func TestAdditionalSignsRetainAlternativeInterpretations(t *testing.T) {
	cases := []struct {
		spelling string
		phones   []string
	}{
		{"ra2", []string{"rra", "lla"}},
		{"ro2", []string{"rro", "llo"}},
		{"ta2", []string{"tja", "sta"}},
		{"pu2", []string{"Pu"}},
		{"pte", []string{"pte", "PTe"}},
		{"dwo", []string{"dwo"}},
		{"twe", []string{"twe", "Twe"}},
		{"two", []string{"two", "Two"}},
		{"qa", []string{"qa", "Qa", "Fa"}},
	}
	for _, tc := range cases {
		for _, phones := range tc.phones {
			t.Run(tc.spelling+"_"+phones, func(t *testing.T) {
				signs, warnings := parseWord(tc.spelling)
				if len(warnings) != 0 || len(signs) != 1 {
					t.Fatalf("cannot parse known sign %s: %v, %v", tc.spelling, signs, warnings)
				}
				if signs[0].Note == "" {
					t.Error("additional/special sign must retain its interpretation note")
				}
				labels := tokenLabels(signs)
				if _, _, ok := matchTokens(phones, labels, false); !ok {
					t.Errorf("documented interpretation rejected: %s → /%s/", tc.spelling, phones)
				}
				assertIndexContains(t, phones, labels)
			})
		}
	}
}

func TestUnknownSignsDoNotAcquireInventedValues(t *testing.T) {
	for _, spelling := range []string{"*47", "𐁔", "*49", "*19", "*89"} {
		t.Run(spelling, func(t *testing.T) {
			signs, _ := parseWord(spelling)
			if len(signs) != 1 || signs[0].Category != "unknown" || len(signs[0].Values) != 0 {
				t.Fatalf("unresolved sign received a value: %#v", signs)
			}
			for _, experimental := range []bool{false, true} {
				for _, phones := range []string{"a", "i", "to", "ru", "logos"} {
					if _, _, ok := matchTokens(phones, tokenLabels(signs), experimental); ok {
						t.Errorf("unresolved %s matched /%s/ (experimental=%v)", spelling, phones, experimental)
					}
				}
			}
		})
	}
	for _, experimental := range []bool{false, true} {
		if _, _, ok := matchTokens("linon", mustLabels(t, "ri-*47-no"), experimental); ok {
			t.Error("an unresolved sign inside a word was silently dropped")
		}
	}
	signs, warnings := parseWord("*999")
	if len(signs) != 1 || signs[0].Category != "unknown" || len(signs[0].Values) != 0 || len(warnings) == 0 {
		t.Errorf("unrecognized sign must stay unresolved with a warning: %#v, %v", signs, warnings)
	}
}

func TestProposedUnknownReadingsRequireExperimentalMode(t *testing.T) {
	// The source calls these proposed values, not established readings.
	for _, tc := range []struct{ spelling, phones string }{
		{"*18", "sto"},
		{"*63", "ji"}, {"*63", "zi"}, {"*64", "twi"},
		{"*65", "ju"}, {"*65", "zu"}, {"*82", "twa"},
		{"*83", "nwe"}, {"*86", "dwa"},
	} {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			if _, _, ok := matchTokens(tc.phones, labels, false); ok {
				t.Errorf("hypothesis accepted as established: %s → /%s/", tc.spelling, tc.phones)
			}
			trace, _, ok := matchTokens(tc.phones, labels, true)
			if !ok {
				t.Errorf("explicit experimental hypothesis not available: %s → /%s/", tc.spelling, tc.phones)
			}
			if ok && len(trace) == 0 {
				t.Error("experimental interpretation must expose its rule explanation")
			}
			assertIndexContains(t, tc.phones, labels)
		})
	}
}

func TestSignInputFormsResolveConsistently(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"ti-ri-po", []string{"ti", "ri", "po"}},
		{"𐀴𐀪𐀡", []string{"ti", "ri", "po"}},
		{"*37-*53-*11", []string{"ti", "ri", "po"}},
		{"37-53-11", []string{"ti", "ri", "po"}},
		{"B037-B053-B011", []string{"ti", "ri", "po"}},
		{"a₂-te-ro", []string{"a2", "te", "ro"}},
		{"e-ra₃-wo", []string{"e", "ra3", "wo"}},
		{"ai", []string{"a3"}},
		{"rai", []string{"ra3"}},
		{"a₄", []string{"au"}},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			signs, warnings := parseWord(tc.input)
			if len(warnings) != 0 {
				t.Errorf("unexpected parse warnings: %v", warnings)
			}
			if got := tokenLabels(signs); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseWord(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func mustLabels(t *testing.T, word string) []string {
	t.Helper()
	signs, warnings := parseWord(word)
	if len(warnings) != 0 {
		t.Fatalf("test example %q failed to parse: %v", word, warnings)
	}
	return tokenLabels(signs)
}

func assertIndexContains(t *testing.T, phones string, labels []string) {
	t.Helper()
	key := primaryKey(phones)
	short := shortFinalKey(phones, key)
	keys, truncated := queryKeys(labels)
	for _, candidate := range keys {
		if candidate == key || (short != "" && candidate == short) {
			return
		}
	}
	t.Errorf("index would miss %s → /%s/: primaryKey=%q, shortFinalKey=%q, queryKeys=%v, truncated=%v", strings.Join(labels, "-"), phones, key, short, keys, truncated)
}
