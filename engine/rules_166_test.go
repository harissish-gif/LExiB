package engine

import (
	"reflect"
	"strings"
	"testing"
)

// These are constructed phonetic probes of the supplied 1.6.6 table, not
// proposed Greek dictionary entries or interpretations of any tablet.
func TestRules166TerminalYIsOneExactElement(t *testing.T) {
	labels := mustLabels(t, "pa")
	for _, tail := range []string{"r", "n", "s", "ns", "ks", "ps", "qs"} {
		t.Run(displayPhonemes(tail), func(t *testing.T) {
			phones := "pa" + tail
			trace, _, accepted := matchTokens(phones, labels, false)
			if !accepted {
				t.Fatalf("pa must allow the complete unwritten Y=/%s/", displayPhonemes(tail))
			}
			assertIndexContains(t, phones, labels)
			found := false
			for _, r := range trace {
				if r.ID == "6" && strings.Contains(r.Detail, "/"+displayPhonemes(tail)+"/") {
					found = true
				}
			}
			if !found {
				t.Fatalf("the indivisible Y choice must be visible in the rule trace: %+v", trace)
			}
		})
	}
	for _, tail := range []string{
		"gs", "Ks", "bs", "Ps", "Qs", "Fs", "ts", "ds", "Ts",
		"kws", "gws", "kWs", "nks", "rps", "sks", "nqs", "ksns", "ss", "rr", "m", "l",
	} {
		t.Run("reject_"+tail, func(t *testing.T) {
			if trace, _, accepted := matchTokens("pa"+tail, labels, false); accepted {
				t.Fatalf("Y must not expand stop classes, split q or stack omissions: /pa%s/: %+v", tail, trace)
			}
		})
	}
}

func TestRules166FinalDiphthongAndYStayIndependent(t *testing.T) {
	for _, tc := range []struct {
		spelling, phones string
		want             bool
	}{
		{"a", "aiks", true}, {"e", "eips", true}, {"o", "oiqs", true}, {"o", "oups", true},
		{"a", "auks", false}, {"e", "eups", false},
		{"pa", "pauks", false}, {"pe", "peups", false},
		{"a-u", "auks", true}, {"e-u", "eups", true},
		{"a₄", "auqs", true}, {"au", "aups", true},
		{"a", "a:iks", false}, {"o", "o:ups", false},
		{"a-i", "a:iks", true}, {"o-u", "o:ups", true},
	} {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			trace, _, accepted := matchTokens(tc.phones, labels, false)
			if accepted != tc.want {
				t.Fatalf("accepted=%v want=%v; trace=%+v", accepted, tc.want, trace)
			}
			if accepted {
				assertIndexContains(t, tc.phones, labels)
			}
		})
	}
}

func TestRules166WrittenFinalStopRetainsItsSeparateConditions(t *testing.T) {
	for _, tc := range []struct {
		spelling, phones string
		want             bool
	}{
		// A written final stop may select its normal consonant series. Its
		// auxiliary vowel must copy the real preceding vowel, not a default a.
		{"a-ka", "aks", true}, {"a-ka", "ags", true}, {"a-ka", "aKs", true},
		{"a-pa", "aps", true}, {"a-pa", "abs", true}, {"a-pa", "aPs", true},
		{"a-qa", "aqs", true}, {"a-qa", "aQs", true}, {"a-qa", "aFs", true},
		{"a-ke", "aks", false}, {"a-pe", "aps", false}, {"a-qe", "aqs", false},
		{"e-ke", "eks", true}, {"e-ka", "eks", false},
		{"u-ku", "uks", true}, {"u-ka", "uks", false},
		// q context is the actual following s, not the written auxiliary
		// vowel. Thus the default labial reflex survives before that s.
		{"a-qa", "aps", true}, {"a-qa", "abs", true}, {"a-qa", "aPs", true},
		{"a-qa", "aks", false}, {"e-qe", "eps", true}, {"e-qe", "ets", false},
	} {
		t.Run(tc.spelling+"_"+tc.phones, func(t *testing.T) {
			labels := mustLabels(t, tc.spelling)
			trace, _, accepted := matchTokens(tc.phones, labels, false)
			if accepted != tc.want {
				t.Fatalf("accepted=%v want=%v; trace=%+v", accepted, tc.want, trace)
			}
			if accepted {
				assertIndexContains(t, tc.phones, labels)
			}
		})
	}
}

func TestRules166ShortFinalIndexOnlyAddsListedStopClusters(t *testing.T) {
	for _, tail := range []string{"ks", "ps", "qs"} {
		phones := "pata" + tail
		if got := shortFinalKey(phones, primaryKey(phones)); got != primaryKey("pata") {
			t.Errorf("the complete %s tail must have a shorter retrieval key: %q", tail, got)
		}
	}
	for _, tail := range []string{"gs", "Ks", "bs", "Ps", "Qs", "Fs", "ts", "kws"} {
		phones := "pata" + tail
		if got := shortFinalKey(phones, primaryKey(phones)); got != "" {
			t.Errorf("unlisted whole tail %s obtained a shorter retrieval key: %q", tail, got)
		}
	}
}

func TestRules166AtomicLabiovelarFinalOutput(t *testing.T) {
	for _, tc := range []struct{ phones, greek string }{
		{"aqs", "αψ"}, {"eqs", "εψ"}, {"oqs", "οψ"}, {"uqs", "υξ"},
		{"aQs", "αβς"}, {"aFs", "αφς"}, {"uQs", "υγς"}, {"uFs", "υχς"},
		{"akws", "ακϝς"},
	} {
		if got := greekFromPhonemes(tc.phones); got != tc.greek {
			t.Errorf("Greek output of /%s/ = %q, want %q", displayPhonemes(tc.phones), got, tc.greek)
		}
	}
	if got := displayPhonemes("qs"); got != "kʷs" {
		t.Fatalf("atomic terminal q must remain explicit in phonetic output: %q", got)
	}
	d := diagramFor(t, "qa", false)
	if got := diagramSlot(t, d, "Y").Values; !reflect.DeepEqual(got, []string{"r", "n", "s", "ns", "ks", "ps", "kʷs", "∅"}) {
		t.Fatalf("Y must present atomic choices: %v", got)
	}
	if d.Groups[len(d.Groups)-1].End >= len(d.Slots)-1 {
		t.Fatal("the unwritten Y slot must stay outside the written sign bracket")
	}
}
