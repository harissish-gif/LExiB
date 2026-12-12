package engine

import "testing"

func TestJContext165(t *testing.T) {
	for _, c := range []struct {
		word, raw string
		want      bool
	}{
		{"i-ja", "ia", true}, {"i-ja", "ija", true}, {"i-ja", "a", false}, {"a-ja", "aia", true}, {"a-ja", "aa", false}, {"e-je", "eie", true}, {"e-je", "ee", false}, {"o-jo", "oio", true}, {"o-jo", "oo", false}, {"u-ja", "uia", true}, {"u-ja", "ua", false}, {"ja", "a", false}, {"ka-ja", "ka", false}, {"qa-ja", "ka", false}, {"a-za", "akia", true}, {"a-ja", "aja", true}, {"a-ja", "ara", false},
	} {
		t.Run(c.word+"_"+c.raw, func(t *testing.T) {
			l := mustLabels(t, c.word)
			_, _, ok := matchTokens(c.raw, l, false)
			if ok != c.want {
				t.Fatalf("got %v want %v", ok, c.want)
			}
			if ok {
				assertIndexContains(t, c.raw, l)
			}
		})
	}
	for _, c := range []struct{ word, raw string }{{"pa", "spa"}, {"pa", "sba"}, {"pa", "sPa"}, {"ta", "sta"}, {"da", "sda"}, {"ta", "sTa"}, {"ka", "ska"}, {"ka", "sga"}, {"ka", "sKa"}, {"qa", "sqa"}, {"qa", "sQa"}, {"qa", "sFa"}} {
		l := mustLabels(t, c.word)
		if _, _, ok := matchTokens(c.raw, l, false); !ok {
			t.Errorf("initial s rejected %s", c.raw)
		}
		assertIndexContains(t, c.raw, l)
	}
	for _, c := range []struct{ word, raw string }{{"ma", "sma"}, {"na", "sna"}, {"ra", "sra"}, {"ra", "sla"}, {"wa", "swa"}, {"ja", "sja"}, {"za", "sza"}, {"a", "sa"}, {"ta", "nta"}} {
		if _, _, ok := matchTokens(c.raw, mustLabels(t, c.word), false); ok {
			t.Errorf("unexpected initial omission %s", c.raw)
		}
	}
}
