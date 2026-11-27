package spoiler_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spoiler"
)

func TestCoverPaintAvailability(t *testing.T) {
	for _, kind := range []string{"grain", "veil", "pixel"} {
		t.Run(kind, func(t *testing.T) {
			var state spoiler.State
			var paused string
			build := func(c *ui.Context) ui.Element {
				variant := map[string]spoiler.Variant{"grain": spoiler.Grain, "veil": spoiler.Veil, "pixel": spoiler.Pixel}[kind]
				return spoiler.Text(c, &state, "Concealed value", spoiler.Options{Width: 140, Variant: variant, Disabled: paused == "explicit"})
			}
			const clipW, clipH = 160, 64
			var left, top float32
			paints := 0
			tt := ui.NewTester(func(c *ui.Context) {
				// Participate in paint-only frames without waking the window
				// during the observation interval.
				ui.Box(c).Fill().DrawOver(func(p *ui.Painter, _ ui.Rect) {
					paints++
					p.After(time.Hour)
				}).Children(func() {
					scroll := ui.ScrollBoth(c).Size(clipW, clipH).Scrollbars(false).Disabled(paused == "ancestor")
					scroll.Children(func() {
						el := build(c).Absolute().Left(left).Top(top)
						if paused == "chained" {
							el.Disabled(true)
						}
					})
					if paused == "late ancestor" {
						scroll.Disabled(true)
					}
				})
			}, clipW+20, clipH+24)
			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"} {
				paused = reason
				switch reason {
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					tt.SetWindowHidden(true)
				case "past right":
					left = clipW + 2
				case "past bottom":
					top = clipH + 2
				}
				tt.Frame()
				before := paints
				tt.Advance(250 * time.Millisecond)
				if paints != before || tt.FramePending() {
					t.Fatalf("%s: %d further paints, pending=%t", reason, paints-before, tt.FramePending())
				}
				paused, left, top = "", 0, 0
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				tt.Frame()
				before = paints
				tt.Advance(250 * time.Millisecond)
				if paints == before {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}
