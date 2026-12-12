package tabs_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsEqualSourceSwapKeepsSlideAndTracksRemoval(t *testing.T) {
	items := []tabs.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	// Compare the same ticks with and without a change of source mid-slide.
	var reference [3]image.Rectangle
	for _, swap := range []bool{false, true} {
		selected := ui.NewSignal("a")
		first := ui.NewSignalFunc(items, nil)
		second := ui.NewSignalFunc(slices.Clone(items), nil)
		source := ui.NewSignal(first)
		reads := 0
		h := testkit.New(t, func() {
			pages := ui.NewMemoFunc(func() []tabs.Item {
				reads++
				return source.Get().Get()
			}, nil)
			tabs.Tabs(selected, pages, tabs.Options{})
		}, testkit.WithSize(480, 160))

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyRight)
		if !h.Focused("Beta") || !h.Animating() {
			t.Fatal("keyboard selection did not start a slide to Beta")
		}
		bounds := h.MustFind("Beta")
		span := func() image.Rectangle { return indicatorSpan(t, h, bounds, h.Tokens().Peek().Selection.Mark) }
		h.SettleFrames(2)
		mid := span()
		if swap {
			source.Set(second)
		}
		h.Frame()
		if !h.Animating() || !h.Focused("Beta") || selected.Peek() != "b" {
			t.Fatalf("equal items interrupted selection: animating=%t focused=%t selected=%q", h.Animating(), h.Focused("Beta"), selected.Peek())
		}
		after := span()
		h.SettleMotion(time.Second)
		end := span()
		assertIndicatorAt(t, h, "Beta")
		assertZeroComponentTimersAndIdle(t, h, 0)
		if mid.Min.X >= after.Min.X || after.Min.X >= end.Min.X {
			t.Fatalf("slide did not advance continuously: %v, %v, %v", mid, after, end)
		}
		trace := [3]image.Rectangle{mid, after, end}
		if !swap {
			reference = trace
			continue
		}
		if trace != reference {
			t.Errorf("source swap changed slide: %v, want %v", trace, reference)
		}

		before := reads
		first.Set(nil)
		h.Frame()
		if reads != before || !h.Focused("Beta") || selected.Peek() != "b" {
			t.Fatalf("previous source still affects the strip: reads=%d, was %d", reads, before)
		}
		second.Set([]tabs.Item{items[0], items[2]})
		h.Frame()
		if reads == before || !h.Focused("Gamma") || selected.Peek() != "c" {
			t.Fatalf("removing Beta from the new source did not recover focus: reads=%d, was %d, focused=%t selected=%q", reads, before, h.Focused("Gamma"), selected.Peek())
		}
	}
}
