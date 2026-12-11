package terrain_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestTerrainLeadingControlEscapeRouting(t *testing.T) {
	s := new(terrain.ActivityTerrainState)
	status := ui.NewSignal("")
	escapes, shiftEscapes := 0, 0
	view := newPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		ui.Shortcut(ui.Shift, ui.KeyEscape, func() { shiftEscapes++ })
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			ReduceMotion: true,
			LoadingFunc:  func() bool { return status.Get() == "loading" },
			ErrorFunc: func() string {
				if status.Get() == "error" {
					return "Unavailable"
				}
				return ""
			},
			LeadingControls: func() { button.Button("Metric", button.Options{}) },
		})
	}, 800, 620)
	if err := view.Focus("Metric"); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"empty", "loading", "error"} {
		status.Set(phase)
		if phase == "loading" {
			data := terrainFixture(t)
			if err := s.Replace(data.Days, data.Hours[:]); err != nil {
				t.Fatal(err)
			}
			s.SetSelected("hour-16")
		}
		view.Frame()
		if !view.Focused("Metric") {
			t.Fatalf("%s lost focus", phase)
		}
		before, selected := escapes, s.Selected
		view.Key(0, ui.KeyEscape)
		if escapes != before+1 || s.Selected != selected {
			t.Errorf("%s did not pass Escape to the host unchanged", phase)
		}
	}
	status.Set("")
	view.Frame()
	before := escapes
	view.Key(ui.Shift, ui.KeyEscape)
	if shiftEscapes != 1 || s.Selected != "hour-16" {
		t.Fatal("modified Escape must pass through")
	}
	view.Key(0, ui.KeyEscape)
	if escapes != before || s.Selected != "" {
		t.Fatal("available terrain did not handle Escape locally")
	}
}

func TestActivityTerrainNonFiniteScrollDYIgnored(t *testing.T) {
	s := terrainFixture(t)
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Label: "Activity", ReduceMotion: true})
	}, 720, 520)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing terrain stage")
	}
	cx, cy := stage.Bounds.X+stage.Bounds.W/2, stage.Bounds.Y+stage.Bounds.H/2
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Frame()
	baseline := bytes.Clone(tt.Image().Pix)

	for _, badDY := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		tt.Wheel(ui.Point{X: cx, Y: cy}, 0, badDY, false, 0)
		tt.Frame()
		if !bytes.Equal(baseline, tt.Image().Pix) {
			t.Fatalf("non-finite wheel scroll DY=%v mutated terrain camera or poisoned render", badDY)
		}
	}

	// Normal wheel scroll still zooms cleanly after non-finite events were rejected.
	tt.Wheel(ui.Point{X: cx, Y: cy}, 0, -120, false, 0)
	tt.Frame()
	if bytes.Equal(baseline, tt.Image().Pix) {
		t.Fatal("normal wheel scroll stopped working after non-finite scroll events")
	}
}

func TestActivityTerrainUnavailableMidRiseSettlesImmediately(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ancestor bool
		disabled bool
		loading  bool
		errText  string
	}{
		{"option disabled", false, true, false, ""},
		{"ancestor disabled", true, false, false, ""},
		{"loading", false, false, true, ""},
		{"error", false, false, false, "Refresh failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := terrainFixture(t)
			active := ui.NewSignal(false)
			tt := newPlotTester(t, func() {
				o := terrain.ActivityTerrainOptions{Label: "Activity"}
				o.DisabledFunc = func() bool { return active.Get() && tc.disabled }
				o.LoadingFunc = func() bool { return active.Get() && tc.loading }
				o.ErrorFunc = func() string {
					if active.Get() {
						return tc.errText
					}
					return ""
				}
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Disabled(func() bool { return active.Get() && tc.ancestor }).Children(func() {
					terrain.ActivityTerrain(s, o)
				})
			}, 720, 520)
			tt.Frame()
			if !pending(tt) {
				t.Fatal("expected active mount wave before making terrain unavailable")
			}
			active.Set(true)
			tt.Frame()
			tt.Frame()
			if pending(tt) {
				t.Fatalf("terrain (%s) kept scheduling frames while unavailable", tc.name)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if pending(tt) || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("terrain (%s) continued animating while unavailable", tc.name)
			}
		})
	}
}
