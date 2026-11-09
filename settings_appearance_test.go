package mila

import "testing"

func TestSettingsAppearanceNumericBounds(t *testing.T) {
	for _, x := range []struct {
		lo, hi int
		bad    string
	}{{50, 100, "49"}, {0, 500, "501"}, {12, 22, "11"}, {1, 0, "0"}, {1, 100000, "100001"}} {
		if settingsAppearanceNumber(x.lo, x.hi)(x.bad) == "" {
			t.Fatal("invalid setting accepted", x)
		}
	}
}
