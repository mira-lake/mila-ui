package status_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestRunningPaintAvailability(t *testing.T) {
	for _, kind := range []string{"symbol", "indicator"} {
		t.Run(kind, func(t *testing.T) {
			var paused string
			build := func(c *ui.Context) ui.Element {
				if kind == "indicator" {
					return status.StatusIndicator(c, status.StatusIndicatorOptions{State: status.StatusRunning, Label: "Job"})
				}
				marker := ui.Box(c).Size(22, 22).Center().Disabled(paused == "explicit")
				glyph, ink := status.StatusRunning.Glyph(), status.StatusRunning.Color(c)
				status.Symbol(c, marker, status.StatusRunning, glyph, "", ink, 17, false)
				return marker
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
						if paused == "chained" || paused == "explicit" && kind == "indicator" {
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

func TestDisabledCompletionSkipsReveal(t *testing.T) {
	for _, placement := range []string{"direct", "late marker", "late ancestor"} {
		state := status.StatusPending
		var disabled bool
		tt := ui.NewTester(func(c *ui.Context) {
			parent := ui.Row(c)
			parent.Children(func() {
				marker := ui.Box(c).Size(24, 24).Center().Disabled(disabled && placement == "direct")
				glyph, ink := state.Glyph(), state.Color(c)
				status.Symbol(c, marker, state, glyph, "", ink, 16, false)
				if placement == "late marker" && disabled {
					marker.Disabled(true)
				}
			})
			if placement == "late ancestor" {
				parent.Disabled(disabled)
			}
		}, 64, 48)
		disabled, state = true, status.StatusDone
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("%s: disabled completion requested a reveal", placement)
		}
		disabled = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("%s: enabling a completed marker replayed its reveal", placement)
		}
		state = status.StatusPending
		tt.Frame()
		state = status.StatusDone
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("%s: a later enabled completion did not animate", placement)
		}
	}
}

func TestTransparentRunningSymbolKeepsItsSpace(t *testing.T) {
	var mounted, visible bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Children(func() {
			marker := ui.Box(c).Center()
			if mounted {
				glyph, ink := status.StatusRunning.Glyph(), status.StatusRunning.Color(c)
				if !visible {
					ink = ui.Transparent
				}
				status.Symbol(c, marker, status.StatusRunning, glyph, "", ink, 17, false)
			} else {
				marker.Children(func() { ui.Box(c).Size(17, 17) })
			}
			ui.Box(c).Size(6, 6).Background(ui.RGB(255, 255, 255))
		})
	}, 64, 40)
	blank := bytes.Clone(tt.Image().Pix)
	mounted = true
	tt.Frame()
	if !bytes.Equal(blank, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("transparent symbol changed the painted row or requested a frame")
	}
	visible = true
	tt.Frame()
	if bytes.Equal(blank, tt.Image().Pix) || !tt.FramePending() {
		t.Fatal("running symbol did not resume with visible ink")
	}
}

func TestRunningSymbolFadesTrackAndArcTogether(t *testing.T) {
	var reference bool
	tt := ui.NewTester(func(c *ui.Context) {
		marker := ui.Box(c).Size(28, 28).Center()
		glyph, ink := status.StatusRunning.Glyph(), status.StatusRunning.Color(c)
		const alpha = 64
		if reference {
			marker.Children(func() {
				spinner.Spinner(c, spinner.Options{Color: ink}).Size(18, 18).Opacity(float32(alpha) / 255)
			})
			return
		}
		ink.A = alpha
		status.Symbol(c, marker, status.StatusRunning, glyph, "", ink, 18, false)
	}, 60, 40)
	tt.SetWindowActive(false)
	first := bytes.Clone(tt.Image().Pix)
	reference = true
	tt.Frame()
	if !bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("translucent ink did not fade the complete running symbol")
	}
}
