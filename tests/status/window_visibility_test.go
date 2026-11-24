package status_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestStatusRevealSkipsMotionWhenWindowHiddenInactiveOrOffscreen(t *testing.T) {
	for _, kind := range []string{"indicator", "symbol", "taskmarker"} {
		for _, mode := range []string{"hidden", "inactive", "offscreen"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				state := status.StatusPending
				var scroll ui.ScrollState
				tt := ui.NewTester(func(c *ui.Context) {
					render := func() {
						c.Key("target")
						switch kind {
						case "indicator":
							status.StatusIndicator(c, status.StatusIndicatorOptions{State: state, Label: "Job"})
						case "symbol":
							marker := ui.Box(c).Size(status.IndicatorSize, status.IndicatorSize).Center()
							_, glyph, col := status.Presentation(c, state)
							status.Symbol(c, marker, state, glyph, "", col, 16, false)
						case "taskmarker":
							status.TaskMarker(c, status.TaskMarkerOptions{State: state})
						}
					}
					if mode == "offscreen" {
						ui.Scroll(c).Size(240, 80).TrackScroll(&scroll).Children(func() {
							ui.Box(c).Height(320)
							render()
						})
					} else {
						ui.Column(c).Padding(12).Children(render)
					}
				}, 260, 100)
				tt.Frame()

				switch mode {
				case "hidden":
					tt.SetWindowHidden(true)
				case "inactive":
					tt.SetWindowActive(false)
				}
				tt.Frame()

				state = status.StatusDone
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s (%s) scheduled reveal frames on completion", kind, mode)
				}

				if mode == "hidden" {
					tt.SetWindowHidden(false)
					tt.Frame()
					if tt.FramePending() {
						t.Fatalf("%s replayed completion reveal after window became visible", kind)
					}
				}
				if mode == "inactive" || mode == "hidden" {
					settled := bytes.Clone(tt.Image().Pix)
					tt.Advance(250 * time.Millisecond)
					if tt.FramePending() || !bytes.Equal(settled, tt.Image().Pix) {
						t.Fatalf("%s (%s) did not land on its final settled Done frame", kind, mode)
					}
				}
			})
		}
	}
}
