package imageviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestScrollAfterImageChangeOrBlur(t *testing.T) {
	for _, reset := range []string{"image", "window"} {
		t.Run(reset, func(t *testing.T) {
			var state imageviewer.State
			bitmap := solidBitmap(1600, 1200)
			open := func(id string) {
				state.Open(imageviewer.Item{Origin: imageviewer.Origin{Window: "w", Source: "book", Item: id}, Image: bitmap})
				state.ActualSize()
			}
			open("first")
			h := testkit.New(t, func() { imageviewer.Viewer(&state, imageviewer.Options{}) }, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			scroll := func(e ui.ScrollEvent) { h.SendScroll(pt(400, 320), e) }
			tail := ui.ScrollEvent{Precise: true, Momentum: true, DY: -16}
			for _, first := range []ui.ScrollEvent{
				{Precise: true, Phase: ui.ScrollBegan, DY: -20},
				{Precise: true, Phase: ui.ScrollMoved, DY: -20},
				{Precise: true, DY: -20},
				{DY: -40},
			} {
				scroll(ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
				scroll(ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -40})
				if first.Phase != ui.ScrollMoved {
					scroll(ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
				}
				if reset == "window" {
					h.SetWindowActive(false)
					h.SetWindowActive(true)
				} else {
					open("next")
				}
				h.SettleFrames(2)
				_, before := state.Pan()
				if first.Phase != ui.ScrollMoved {
					scroll(tail)
					if _, y := state.Pan(); y != before {
						t.Errorf("orphan momentum moved pan from %g to %g", before, y)
					}
				}
				scale := state.EffectiveScale()
				scroll(first)
				if !first.Precise {
					if state.EffectiveScale() <= scale {
						t.Error("first wheel tick did not zoom")
					}
					continue
				}
				_, after := state.Pan()
				if after != before+20 {
					t.Errorf("phase %v: first pan moved by %g", first.Phase, after-before)
				}
				scroll(ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
				scroll(tail)
				if _, y := state.Pan(); y != after+16 {
					t.Errorf("phase %v: pan momentum moved by %g", first.Phase, y-after)
				}
			}
		})
	}
}
