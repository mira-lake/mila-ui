package terrain_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func topStage(t *testing.T) (*terrain.ActivityTerrainState, *ui.Tester, ui.Point, *string) {
	t.Helper()
	s := terrainFixture(t)
	s.SetTopView(true)
	var id string
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{OnSelect: func(hour terrain.TerrainHour) { id = hour.ID }})
	}, 800, 600)
	focusTerrainStage(t, tt)
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing stage")
	}
	p := stage.Bounds.Center()
	p.X += 5.5 * (stage.Bounds.W - 72) / 24
	tt.MoveTo(p)
	if r, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok || !strings.Contains(r.Name, "Thu 17:00") {
		t.Fatalf("unexpected initial hour %q", r.Name)
	}
	return s, tt, p, &id
}

func TestStagePressInterrupted(t *testing.T) {
	for _, action := range []string{"view", "wheel", "resize", "escape", "zoom"} {
		t.Run(action, func(t *testing.T) {
			s, tt, p, id := topStage(t)
			tt.Press(p, 0)
			switch action {
			case "view":
				s.SetTopView(false)
			case "wheel":
				tt.Wheel(p, 0, -240, false, 0)
			case "resize":
				tt.Resize(950, 600)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "zoom":
				tt.Key(0, ui.KeyEqual)
			}
			tt.Frame()
			tt.Release(p)
			if s.Selected != "" || *id != "" {
				t.Fatalf("%s activated %q, selected %q", action, *id, s.Selected)
			}
		})
	}
}

func TestStageClickTolerance(t *testing.T) {
	for _, dx := range []float32{1, 4, 5, 20} {
		s, tt, p, id := topStage(t)
		tt.Press(p, 0)
		end := ui.Point{X: p.X + dx, Y: p.Y}
		tt.MoveTo(end)
		if dx > 5 {
			end = p
			tt.MoveTo(end)
		}
		tt.Release(end)
		if dx <= 4 && (!s.TopView || *id != "hour-89") || dx > 4 && (s.TopView || *id != "") {
			t.Errorf("move %g, top=%t selected=%q", dx, s.TopView, *id)
		}
	}
}

func TestStageHoverRefresh(t *testing.T) {
	for _, op := range []string{"zoom", "return", "returnAfterKey", "data", "keyData"} {
		t.Run(op, func(t *testing.T) {
			s, tt, p, id := topStage(t)
			want := "Thu 17:00"
			switch op {
			case "zoom":
				tt.Wheel(p, 0, -240, false, 0)
				want = "Thu 14:00"
			case "return", "returnAfterKey":
				if op == "returnAfterKey" {
					tt.Key(0, ui.KeyRight)
				}
				tt.MoveTo(ui.Point{})
				tt.MoveTo(p)
			case "data", "keyData":
				if op == "keyData" {
					tt.Key(0, ui.KeyRight)
					want = "Thu 18:00"
				}
				hours := s.Hours
				hours[1].Value++
				replaceWeek(t, s, hours[:])
			}
			tt.Frame()
			if r, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok || !strings.Contains(r.Name, want) {
				t.Errorf("status %q, want %q", r.Name, want)
			}
			if op == "keyData" {
				tt.Key(0, ui.KeyEnter)
				if *id != "hour-90" {
					t.Errorf("activated %q", *id)
				}
			}
		})
	}
}

func TestPeakFocusAfterRankingChange(t *testing.T) {
	for _, drop := range []bool{false, true} {
		s := terrainFixture(t)
		var id string
		tt := newReducedPlotTester(t, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{ShowSummary: true, OnSelect: func(hour terrain.TerrainHour) { id = hour.ID }})
		}, 1100, 680)
		if err := tt.Focus("Mon 16:00 · 16"); err != nil {
			t.Fatal(err)
		}
		hours := s.Hours
		hours[33].Value = 17
		want := "hour-16"
		if drop {
			hours[16].Value = 0
			want = ""
		}
		replaceWeek(t, s, hours[:])
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if id != want {
			t.Errorf("drop %t: activated %q, want %q", drop, id, want)
		}
	}
}

func TestActiveBadgesClearControls(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, height := range []float32{180, 240} {
			s := terrainFixture(t)
			s.SetTopView(true)
			s.SetSelected("hour-0")
			tt := newReducedPlotTester(t, func() {
				ui.Column().Style(style.Size(style.Fill)).Direction(dir).Children(func() { terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Height: height}) })
			}, 720, 500)
			for _, name := range []string{"Mon", "00:00", "Mon 00:00 · 0"} {
				r, ok := tt.Find(name)
				if !ok {
					t.Fatalf("missing %s", name)
				}
				for _, tool := range []string{"缩小地形", "放大地形", "重置视角"} {
					b, ok := tt.Find(tool)
					if !ok {
						t.Fatalf("missing %s", tool)
					}
					if rectOverlap(r, b) {
						t.Errorf("%v height %g: %s %v covers %s %v", dir, height, name, r, tool, b)
					}
				}
			}
		}
	}
}
