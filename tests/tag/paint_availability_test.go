package tag_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestSpinningIconPaintAvailability(t *testing.T) {
	for _, kind := range []string{"tag", "checkable"} {
		t.Run(kind, func(t *testing.T) {
			on := true
			var paused string
			build := func(c *ui.Context) ui.Element {
				o := tag.Options{Icon: icons.ArrowRight(), Spin: true, Disabled: paused == "explicit"}
				if kind == "tag" {
					return tag.Tag(c, "Active", o)
				}
				return tag.CheckableTag(c, &on, "Active", o)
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

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {

		paints := 0
		tt := ui.NewTester(func(c *ui.Context) {
			motion.Adopt(c, motion.Policy{MaxFPS: fps})
			ui.Box(c).Fill().Children(func() {
				tag.Tag(c, "Spin", tag.Options{Icon: icons.ArrowRight(), Spin: true})
			}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				paints++
				p.After(time.Hour)
			})
		}, 400, 250)
		tt.Advance(time.Second)
		before := paints
		tt.Advance(time.Second)
		want := 20
		if fps == 2 {
			want = 2
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in one second, want %d", fps, got, want)
		}
	}
}
