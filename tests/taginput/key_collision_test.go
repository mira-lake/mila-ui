package taginput_test

import (
	"fmt"
	"hash/fnv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagInputAdversarialSiblingKeysDoNotCollide(t *testing.T) {
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00tag"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())

	var state taginput.State
	values := []string{"bad\x00tag", hashLookalike, "editor"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			taginput.Input(c, &state, &values, taginput.Options{
				Label: "Tags",
			})
		})
	}, 480, 160)
	tt.SetLocale("en")
	tt.Frame()

	if len(values) != 3 {
		t.Fatalf("values = %v, want 3 distinct tags", values)
	}
}
