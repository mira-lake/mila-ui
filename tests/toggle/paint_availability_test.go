package toggle_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestBusyPaintAvailability(t *testing.T) {
	for _, kind := range []string{"switch", "row", "autosave"} {
		t.Run(kind, func(t *testing.T) {
			on := false
			field := status.PreferenceField[bool]{Known: true, State: status.Saving}
			var paused string
			build := func(c *ui.Context) ui.Element {
				o := toggle.SwitchOptions{Busy: true, Disabled: paused == "explicit"}
				switch kind {
				case "switch":
					return toggle.Switch(c, &on, o)
				case "row":
					return toggle.SwitchRow(c, &on, toggle.SwitchRowOptions{Title: "Setting", Switch: o})
				default:
					return toggle.AutoSaveSwitch(c, &field, toggle.AutoSaveSwitchOptions{
						Title: "Setting", Disabled: o.Disabled, OnSave: func(status.PreferenceChange) { t.Fatal("paint dispatched a save") },
					})
				}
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
				on = !on
				field.Value = on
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

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		var on bool
		paints := 0
		tt := ui.NewTester(func(c *ui.Context) {
			motion.Adopt(c, motion.Policy{MaxFPS: fps})
			ui.Box(c).Fill().Children(func() {
				toggle.Switch(c, &on, toggle.SwitchOptions{Busy: true})
			}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				paints++
				p.After(time.Hour)
			})
		}, 400, 250)
		// Measure across 3 s, an exact multiple of both 75 ms (40 paints) and 500 ms (6 paints).
		tt.Advance(time.Second)
		before := paints
		tt.Advance(3 * time.Second)
		want := 40
		if fps == 2 {
			want = 6
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in 3s, want %d", fps, got, want)
		}
	}
}
