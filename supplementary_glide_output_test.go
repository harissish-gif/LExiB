package engine

import "testing"

func TestSupplementaryGlidesHaveIndependentGreekOutputs(t *testing.T) {
	labels := mustLabels(t, "*79")
	for _, raw := range []string{"wjo", "jo"} {
		if _, _, ok := matchTokens(raw, labels, true); !ok {
			t.Errorf("experimental *79 must permit independent glide output %q", raw)
		}
		assertIndexContains(t, raw, labels)
		if _, _, ok := matchTokens(raw, labels, false); ok {
			t.Errorf("*79 must remain blocked without experimental mode for %q", raw)
		}
	}
	for _, raw := range []string{"wo", "o"} {
		if _, _, ok := matchTokens(raw, labels, true); ok {
			t.Errorf("unexpected unconditional j loss: %q", raw)
		}
	}
	for label, values := range specialValues {
		for _, value := range values {
			if got := len(specialOutputVariants(value)); got > 4 {
				t.Errorf("supplementary value %s/%s exceeds audited finite glide bound: %d", label, value.phone, got)
			}
		}
	}
}
