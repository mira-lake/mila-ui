package tag_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestAnimatedTagsDeleteDuringCatalogRefresh(t *testing.T) {
	for _, mode := range []string{
		"direct", "directReduced", "watch", "post", "later",
	} {
		t.Run(mode, func(t *testing.T) {
			sel := ui.NewSignalFunc([]string{"search", "terminal"}, slices.Equal)
			items := ui.NewSignalFunc(sampleAnimatedItems()[:2], slices.Equal)
			replace := func() { items.Set([]tag.AnimatedItem{{ID: "fresh", Label: "Fresh"}}) }
			var root ui.Element
			var next []string
			var host []bool
			h := testkit.New(t, func() {
				c := ui.Current()
				ui.Shortcut(0, ui.KeyDelete, func() {
					host = append(host, ui.Current().ShortcutRepeated())
				})
				if mode == "watch" {
					ui.Watch(func() bool { return len(sel.Get()) == 1 }, func(ok, _ bool) {
						if ok {
							replace()
						}
					})
				}
				root = tag.AnimatedTags(sel, items, tag.AnimatedTagsOptions{
					OnChange: func(ids []string) {
						next = ids
						switch mode {
						case "direct", "directReduced":
							replace()
						case "post":
							c.Post(replace)
						}
					},
				})
			}, testkit.WithReduceMotion(mode == "directReduced"))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Remove Code Search") {
				t.Fatal("missing initial focus")
			}
			h.KeyPress(0, ui.KeyDelete)
			if mode == "later" {
				if !h.Focused("Remove Terminal") {
					t.Fatal("missing neighbor focus")
				}
				replace()
				h.Frame()
			}
			h.SettleFrames(30)
			if !slices.Equal(next, []string{"terminal"}) || len(host) != 0 {
				t.Fatal("bad first Delete")
			}
			h.MustAccessNamed("Add Fresh")
			within := root.FocusWithin()
			fresh := h.Focused("Add Fresh")
			h.KeyRepeat(0, ui.KeyDelete)
			h.KeyRelease(0, ui.KeyDelete)
			if !within || !fresh || len(host) != 0 {
				t.Fatalf("next=%v within=%t fresh=%t hostRepeat=%v", next, within, fresh, host)
			}
		})
	}
}
