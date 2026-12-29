package terrain_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestOffscreenKey(t *testing.T) {
	for name, key := range map[string]ui.Key{"Enter": ui.KeyEnter, "Space": ui.KeySpace} {
		for device, precise := range map[string]bool{"wheel": false, "pad": true} {
			t.Run(name+"/"+device, func(t *testing.T) {
				st := terrainFixture(t)
				page := ui.NewScrollState()
				chart, window := 0, 0
				h := testkit.New(t, func() {
					ui.Shortcut(0, key, func() { window++ })
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(page).Children(func() {
						terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
							OnSelect: func(terrain.TerrainHour) { chart++ },
						})
						ui.Box().Style(s.Height(1000), s.NoShrink(true))
					})
				})
				h.SettleMotion(0)
				focusTerrainStage(t, h.Tester)
				h.Key(0, ui.KeyHome)
				h.Key(0, key)
				h.SettleMotion(0)
				if chart != 1 || window != 0 {
					t.Fatalf("visible: chart=%d window=%d", chart, window)
				}
				const stage = "活动地形舞台"
				r := h.MustAccessByRole(ui.RoleGroup, stage).Bounds
				bottom := r.Y + r.H
				p := ui.Point{X: r.X + 100, Y: bottom + 12}
				h.MoveTo(p)
				for range 8 {
					h.Wheel(p, 0, 90, precise, 0)
				}
				h.SettleMotion(0)
				if !h.Focused(stage) || page.Y() <= bottom {
					t.Fatalf("focus=%v y=%v bottom=%v", h.Focused(stage), page.Y(), bottom)
				}
				h.Key(0, key)
				if chart != 1 || window != 0 {
					t.Errorf("offscreen: chart=%d window=%d", chart, window)
				}
			})
		}
	}
}
