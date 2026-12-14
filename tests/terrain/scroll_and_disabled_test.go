package terrain_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestTerrainLeadingControlEscapeRouting(t *testing.T) {
	s := new(terrain.ActivityTerrainState)
	status := ui.NewSignal("")
	escapes, shiftEscapes := 0, 0
	view := newReducedPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		ui.Shortcut(ui.Shift, ui.KeyEscape, func() { shiftEscapes++ })
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Loading: func() bool { return status.Get() == "loading" },
			Error: func() string {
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
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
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
		{"root disabled", false, true, false, ""},
		{"ancestor disabled", true, false, false, ""},
		{"loading", false, false, true, ""},
		{"error", false, false, false, "Refresh failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := terrainFixture(t)
			active := ui.NewSignal(false)
			tt := newPlotTester(t, func() {
				o := terrain.ActivityTerrainOptions{
					Loading: func() bool { return active.Get() && tc.loading },
					Error: func() string {
						if active.Get() {
							return tc.errText
						}
						return ""
					},
				}
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Disabled(func() bool { return active.Get() && tc.ancestor }).Children(func() {
					terrain.ActivityTerrain(s, o).Label("Activity").Disabled(func() bool { return active.Get() && tc.disabled })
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

func TestActivityTerrainDisabledContract(t *testing.T) {
	fires := 0
	var s *terrain.ActivityTerrainState
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			s = terrainFixture(t)
			s.TopView = true
			return terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
				Height: 120,
				Unit:   prop.Str("sessions"),
				OnSelect: func(terrain.TerrainHour) {
					fires++
				},
			}).Label("Activity")
		},
		Trigger: func(h *testkit.Harness) {
			if stage, ok := h.AccessByRole(ui.RoleGroup, "活动地形舞台"); ok && stage.Bounds.W > 0 && stage.Bounds.H > 0 {
				pt := testkit.AccessCenter(stage)
				pt.X += (stage.Bounds.W - 72) / 48
				h.ClickAt(pt)
			}
		},
		Fires: func() int { return fires },
	})
}
