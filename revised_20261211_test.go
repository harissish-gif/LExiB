package engine

import "testing"

func TestDecember11AuxiliaryRule(t *testing.T) {
	for _, c := range []struct {
		word, phones string
		want         bool
	}{
		{"ka-ja", "kja", true}, {"ki-ja", "kja", false}, {"ki-ja", "kia", true},
		{"du-wo", "dwo", true}, {"do-wo", "dwo", true}, {"di-wo", "dwo", false},
		{"o-ka", "arga", false}, {"o-ka", "Orga", true},
		{"pe-ma", "pemma", true}, {"a-ra", "arra", true},
	} {
		t.Run(c.word+"_"+c.phones, func(t *testing.T) {
			_, _, ok := matchTokens(c.phones, mustLabels(t, c.word), false)
			if ok != c.want {
				t.Fatalf("got %v want %v", ok, c.want)
			}
		})
	}
}
func TestDecember11DiagramAuxiliary(t *testing.T) {
	for _, c := range []struct {
		word string
		want bool
	}{{"ka-ja", true}, {"ki-ja", false}, {"du-wo", true}, {"di-wo", false}, {"o-ka", false}, {"o-ko", true}, {"ti-ri-po", true}} {
		d := diagramFor(t, c.word, false)
		found := false
		for _, s := range d.Slots {
			if s.Auxiliary {
				found = true
			}
		}
		if found != c.want {
			t.Errorf("%s auxiliary %v want %v", c.word, found, c.want)
		}
	}
}
