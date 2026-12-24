package terrain_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

// Public top-view interaction checks all 168 original coordinates through the
// actual component, including painted caps and its pointer picking path.
func TestTerrainTopViewPicksEveryOriginalHour(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	selected := ""
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), OnSelect: func(h terrain.TerrainHour) { selected = h.ID }}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing native stage")
	}
	fit := (stage.Bounds.W - 72) / 24
	for cell := range 168 {
		x := stage.Bounds.X + stage.Bounds.W/2 + (float32(cell%24)-11.5)*fit
		y := stage.Bounds.Y + stage.Bounds.H/2 + (float32(cell/24)-3)*fit
		tt.MoveTo(ui.Point{X: x, Y: y})
		h, _ := s.Hour(cell/24, cell%24)
		label := fmt.Sprintf("%s %02d:00 · %g sessions", s.Days[cell/24], cell%24, h.Value)
		if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok {
			t.Fatalf("painted cap %d did not identify its original hour", cell)
		}
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.Release(ui.Point{X: x, Y: y})
		if selected != h.ID || s.Selected != h.ID {
			t.Fatalf("coordinate %d selected %q", cell, selected)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyEscape)
	}
}

func TestTerrainResetRestoresOpeningCamera(t *testing.T) {
	for _, top := range []bool{false, true} {
		t.Run(fmt.Sprintf("top=%t", top), func(t *testing.T) {
			s := terrainFixture(t)
			s.SetTopView(top)
			mounted := ui.NewSignal(true)
			tt := newReducedPlotTester(t, func() {
				ui.Show(mounted, func() {
					terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{ShowSummary: true, Unit: prop.Str("runs")})
				})
			}, 1100, 640)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			pixels := func() []byte {
				tt.MoveTo(ui.Point{X: 1, Y: 630})
				tt.Advance(time.Second)
				return tt.Image().Pix
			}
			initial := bytes.Clone(pixels())
			for attempt := range 2 {
				if attempt == 1 {
					s.SetTopView(!top)
					tt.Frame()
				} else if top {
					stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
					if !ok {
						t.Fatal("stage missing")
					}
					p := stage.Bounds.Center()
					tt.Press(p, 0)
					p.X, p.Y = p.X+90, p.Y-60
					tt.MoveTo(p)
					tt.Release(p)
				} else {
					click("俯视")
				}
				if s.TopView == top {
					t.Fatal("camera did not leave the opening preset")
				}
				click("Mon 16:00 · 16 runs")
				click("放大地形")
				if s.Selected != "hour-16" {
					t.Fatalf("peak selection = %q", s.Selected)
				}
				if attempt == 0 {
					// Change the snapshot without changing its projected values.
					hours := s.Hours
					hours[0].Label = "Start"
					if err := s.Replace(s.Days, hours[:]); err != nil {
						t.Fatal(err)
					}
					tt.Resize(800, 900)
					tt.Frame()
					tt.Resize(1100, 640)
					tt.Frame()
				}
				click("重置视角")
				if s.TopView != top || s.Selected != "" || !bytes.Equal(initial, pixels()) {
					t.Fatalf("reset %d left top=%t selected=%q or changed the opening image", attempt+1, s.TopView, s.Selected)
				}
			}
			mounted.Set(false)
			tt.Frame()
			s.TopView = !top
			mounted.Set(true)
			tt.Frame()
			if radio, ok := tt.AccessByRole(ui.RoleRadio, "俯视"); !ok || radio.Checked == top {
				t.Fatal("new mount ignored the requested opening preset")
			}
			s.SetTopView(top)
			tt.Frame()
			click("重置视角")
			if s.TopView == top {
				t.Fatal("new mount reused the previous opening preset")
			}
		})
	}
}

func TestTerrainClearSelectionAfterRemount(t *testing.T) {
	s := terrainFixture(t)
	mounted := ui.NewSignal(true)
	tt := newReducedPlotTester(t, func() {
		ui.Show(mounted, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("runs")})
		})
	}, 800, 600)
	mounted.Set(false)
	tt.Frame()
	s.Selected = "hour-16"
	mounted.Set(true)
	tt.Frame()
	tt.Frame()
	const label = "Mon 16:00 · 16 runs"
	if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok {
		t.Fatal("remount did not adopt the initial hour")
	}
	s.SetSelected("")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, label); ok {
		t.Fatal("clearing the selection left the remounted readout visible")
	}
}

func TestTerrainClickDuringZoomKeepsTheVisibleHour(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	var selected terrain.TerrainHour
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit: prop.Str("sessions"), OnSelect: func(h terrain.TerrainHour) { selected = h },
		}).Label("Activity")
	}, 800, 600)
	tt.Advance(time.Second)
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("stage did not receive native focus")
	}
	tt.Key(0, ui.KeyEqual)
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing native stage")
	}
	fit := (stage.Bounds.W - 72) / 24
	x := stage.Bounds.X + stage.Bounds.W/2 - 9.5*fit
	y := stage.Bounds.Y + stage.Bounds.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	want, _ := s.Hour(3, 2)
	label := fmt.Sprintf("Thu 02:00 · %g sessions", want.Value)
	if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok {
		t.Fatalf("pointer did not identify %q before the press", label)
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
	if selected != want || s.Selected != want.ID {
		t.Fatalf("click selected %+v, want visible hour %+v", selected, want)
	}
}

func TestTerrainDragFollowsGrabOncePerInput(t *testing.T) {
	s := terrainFixture(t)
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	stage, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	x, y := stage.Bounds.X+300, stage.Bounds.Y+200
	tt.Press(ui.Point{X: x, Y: y}, 0)
	before := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(ui.Point{X: x + 100, Y: y + 20})
	held := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(before, held) {
		t.Fatal("grab did not change the displayed camera")
	}
	for range 5 {
		tt.Frame()
	}
	if !bytes.Equal(held, tt.Image().Pix) {
		t.Fatal("extra builds reapplied the held drag")
	}
	tt.Release(ui.Point{X: x + 100, Y: y + 20})
	released := bytes.Clone(tt.Image().Pix)
	for range 5 {
		tt.Frame()
	}
	if !bytes.Equal(released, tt.Image().Pix) {
		t.Fatal("release velocity was applied repeatedly")
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 50, Y: y})
	tt.CancelPress()
	tt.Frame()
	canceled := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(canceled, tt.Image().Pix) || pending(tt) {
		t.Fatal("canceled grab kept dragging or flung the camera")
	}
}

func TestTerrainWindowHideCancelsOrbitAndActivation(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	calls := 0
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{OnSelect: func(terrain.TerrainHour) { calls++ }})
	}, 800, 600)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("stage missing")
	}
	r := stage.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	tt.MoveTo(ui.Point{X: x + 12, Y: y + 4})
	tt.Release(ui.Point{X: x + 12, Y: y + 4})
	if !s.TopView || calls != 0 || s.Selected != "" {
		t.Fatalf("stale grab survived window hide: top=%v, activations=%d, selected=%q", s.TopView, calls, s.Selected)
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 20, Y: y + 10})
	tt.Release(ui.Point{X: x + 20, Y: y + 10})
	if s.TopView {
		t.Fatal("fresh press could not orbit")
	}
}

func TestTerrainScaledPointerPicksPaintedHour(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	var selected terrain.TerrainHour
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Style(style.Scale(.5)).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{OnSelect: func(h terrain.TerrainHour) { selected = h }})
		})
	}, 800, 600)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("stage missing")
	}
	r := stage.Bounds
	fit := (r.W - 36) / 24
	x, y := r.X+r.W/2-9.5*fit, r.Y+r.H/2
	if want, _ := s.Hour(3, 2); want.ID == "" {
		t.Fatal("fixture has no expected hour")
	} else if tt.ClickAt(ui.Point{X: x, Y: y}); selected.ID != want.ID {
		t.Fatalf("scaled stage clicked %q, want %q", selected.ID, want.ID)
	}
}

func TestTerrainSceneCacheInvalidatesPresentationInputs(t *testing.T) {
	s := terrainFixture(t)
	reduced := ui.NewSignal(false)
	width := ui.NewSignal(float32(800))
	tt := newPlotTester(t, func() {
		motion.Adopt(func() motion.Policy { return motion.Policy{ReduceMotion: reduced.Get()} })
		ui.Box().Style(style.Width(width)).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		})
	}, 800, 600)
	wave := bytes.Clone(tt.Image().Pix)
	reduced.Set(true)
	tt.Frame()
	settled := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(wave, settled) {
		t.Fatal("same-time reduced-motion toggle reused a wave scene")
	}
	tt.Advance(time.Second)
	if !bytes.Equal(settled, tt.Image().Pix) {
		t.Fatal("settled geometry changes without new inputs")
	}
	if err := tt.Click("放大地形"); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(settled, tt.Image().Pix) {
		t.Fatal("camera change reused stale geometry")
	}
	h := []terrain.TerrainHour{{ID: "replacement", Day: 3, Hour: 12, Value: 7}}
	if err := s.Replace(s.Days, h); err != nil {
		t.Fatal(err)
	}
	old := bytes.Clone(tt.Image().Pix)
	width.Set(390)
	tt.Frame()
	if bytes.Equal(old, tt.Image().Pix) {
		t.Fatal("snapshot/size change reused stale geometry")
	}
	stage, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if stage.Bounds.W > 390 {
		t.Fatal("resized stage retained the old viewport")
	}
}
