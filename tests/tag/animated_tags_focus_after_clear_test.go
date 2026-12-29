package tag_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestAnimatedTagsFocusAfterClear(t *testing.T) {
	for _, mode := range []string{
		"default", "custom", "later", "reduced", "space",
	} {
		t.Run(mode, func(t *testing.T) {
			sel := ui.NewSignalFunc([]string{"search"}, slices.Equal)
			var root ui.Element
			var requested bool
			var host []bool
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEnter, func() {
					host = append(host, ui.Current().ShortcutRepeated())
				})
				ui.Button("Before")
				opts := tag.AnimatedTagsOptions{ShowClear: true}
				if mode != "default" {
					opts.OnClear = func() {
						requested = true
						if mode != "later" {
							sel.Set(nil)
						}
					}
				}

				root = tag.AnimatedTags(sel, []tag.AnimatedItem{
					{ID: "search", Label: "Code Search"},
				}, opts)
				ui.Button("After")
			}, testkit.WithReduceMotion(mode == "reduced"))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Clear") {
				t.Fatal("missing Clear focus")
			}
			if mode == "space" {
				h.Key(0, ui.KeySpace)
			} else {
				h.KeyPress(0, ui.KeyEnter)
			}
			if mode == "later" && requested {
				if !h.Focused("Clear") {
					t.Fatal("lost focus before update")
				}
				sel.Set(nil)
				h.Frame()
			}
			h.SettleFrames(30)

			_, clear := h.AccessNamed("Clear")
			if len(sel.Peek()) != 0 || clear || len(host) != 0 {
				t.Fatal("bad clear or initial shortcut")
			}
			h.MustAccessNamed("Add Code Search")
			inside := root.FocusWithin()
			first := h.Focused("Add Code Search")
			if mode != "space" {
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
			}
			h.Key(0, ui.KeyTab)
			if !inside || !first || len(host) != 0 || !h.Focused("After") {
				t.Fatalf("within=%t first=%t hostRepeat=%v tabBefore=%t", inside, first, host, h.Focused("Before"))
			}
		})
	}
}

func TestAnimatedTagsClearDisabled(t *testing.T) {
	sel := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	items := ui.NewSignalFunc(sampleAnimatedItems()[:2], slices.Equal)
	h := testkit.New(t, func() {
		tag.AnimatedTags(sel, items, tag.AnimatedTagsOptions{ShowClear: true})
	})
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear") {
		t.Fatal("missing Clear focus")
	}
	next := sampleAnimatedItems()[:2]
	next[0].Disabled = true
	items.Set(next)
	h.SettleFrames(3)
	h.MustAccessNamed("Clear")
	if !h.Focused("Add Terminal") {
		t.Fatal("disabled Clear did not hand focus to Terminal")
	}
}

func TestAnimatedTagsInterruptedFocus(t *testing.T) {
	for _, mode := range []string{"empty", "disabled", "restored", "host"} {
		t.Run(mode, func(t *testing.T) {
			sel := ui.NewSignalFunc([]string{"search"}, slices.Equal)
			items := ui.NewSignalFunc(sampleAnimatedItems()[:1], slices.Equal)
			var root, host ui.Element
			h := testkit.New(t, func() {
				root = tag.AnimatedTags(sel, items, tag.AnimatedTagsOptions{})
				host = ui.Button("After")
			})
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Remove Code Search") {
				t.Fatal("missing initial focus")
			}
			items.Set(sampleAnimatedItems()[1:2])
			ui.Flush()
			switch mode {
			case "empty", "restored":
				items.Set(nil)
				if mode == "restored" {
					ui.Flush()
					items.Set(sampleAnimatedItems())
				}
			case "disabled":
				items.Set([]tag.AnimatedItem{{ID: "terminal", Label: "Terminal", Disabled: true}})
			case "host":
				host.Focus()
			}
			h.SettleFrames(3)
			if root.FocusWithin() {
				t.Error("focus stayed in the control")
			}
			items.Set(sampleAnimatedItems())
			h.SettleFrames(3)
			if root.FocusWithin() || mode == "host" && !h.Focused("After") {
				t.Error("catalog refresh took focus")
			}
		})
	}
}
