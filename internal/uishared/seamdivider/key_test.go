package seamdivider

import "testing"

func TestDividerKey(t *testing.T) {
	for rail, want := range map[string]string{
		"":      "split-divider",
		"split": "split-divider",
		"side":  "side-divider",
	} {
		if got := dividerKey(rail); got != want {
			t.Errorf("dividerKey(%q) = %q, want %q", rail, got, want)
		}
	}
}
