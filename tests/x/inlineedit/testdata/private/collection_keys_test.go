package inlineedit

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestPresetCollectionKeys(t *testing.T) {
	p := Preset{Label: "Rewrite", Instruction: strings.Repeat("instruction\n\x00", 128)}
	keys := []option{
		{p, 0}, {p, 1},
		{Preset{Label: p.Label, Instruction: "Shorten"}, 0},
		{Preset{Label: "Revise", Instruction: p.Instruction}, 0},
	}
	valid := regexp.MustCompile(`^inlineedit-preset-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, k := range keys {
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(k) {
			t.Errorf("invalid or repeated preset key %q", got)
		}
		seen[got] = true
	}
}
