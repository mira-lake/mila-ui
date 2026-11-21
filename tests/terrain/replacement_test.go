package terrain_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainReplacementUsesCurrentHourAndCallbackAfterHide(t *testing.T) {
	s := terrainFixture(t)
	oldCalls := 0
	var selected []terrain.TerrainHour
	o := terrain.ActivityTerrainOptions{Label: "Activity", Unit: "sessions", ReduceMotion: true, OnSelect: func(terrain.TerrainHour) { oldCalls++ }}
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Children(func() { terrain.ActivityTerrain(c, s, o) })
	}, 800, 600)
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("stage did not receive native focus")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if oldCalls != 1 || s.Selected != "hour-0" {
		t.Fatalf("initial activation: calls=%d selected=%q", oldCalls, s.Selected)
	}
	hidden = true
	tt.Frame()
	hour := terrain.TerrainHour{ID: "hour-0", Day: 6, Hour: 23, Value: 123.125, Label: "Moved hour"}
	if err := s.Replace(s.Days, []terrain.TerrainHour{hour}); err != nil {
		t.Fatal(err)
	}
	o.OnSelect = func(h terrain.TerrainHour) { selected = append(selected, h) }
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if oldCalls != 1 || len(selected) != 0 || s.Selected != hour.ID {
		t.Fatal("hidden stage dispatched a callback or lost retained original-ID selection")
	}
	hidden = false
	tt.Frame()
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("shown stage did not receive native focus")
	}
	tt.Key(0, ui.KeyEnter)
	if oldCalls != 1 || len(selected) != 1 || selected[0] != hour {
		t.Fatalf("replacement activation used stale coordinates/value/callback: old=%d selected=%+v", oldCalls, selected)
	}
	tt.Key(0, ui.KeyEnter)
	if len(selected) != 1 {
		t.Fatal("returning from the active fly target dispatched another selection")
	}
}

func TestActivityTerrainSceneInvalidationMatchesFreshGeometry(t *testing.T) {
	s := terrainFixture(t)
	o := terrain.ActivityTerrainOptions{Label: "Activity", ReduceMotion: true}
	tt := ui.NewTester(func(c *ui.Context) { terrain.ActivityTerrain(c, s, o) }, 800, 600)
	tt.Frame()
	_ = tt.Image()
	for _, change := range []struct {
		name          string
		width, height int
		apply         func()
	}{
		{"snapshot-heights", 800, 600, func() {
			if err := s.Replace(s.Days, []terrain.TerrainHour{{ID: "edge", Day: 6, Hour: 23, Value: 10}, {ID: "zero"}}); err != nil {
				t.Fatal(err)
			}
		}},
		{"top-camera", 800, 600, func() { s.TopView = true }},
		{"viewport", 390, 600, func() {}},
		{"stage-height", 390, 650, func() { o.Height = 320 }},
		{"paint-options", 390, 650, func() { o.Color = ui.RGB(30, 100, 170) }},
		{"perspective-camera", 390, 650, func() { s.TopView = false }},
	} {
		t.Run(change.name, func(t *testing.T) {
			change.apply()
			tt.SetSize(change.width, change.height)
			tt.Frame()
			got := tt.Image()
			fresh := ui.NewTester(func(c *ui.Context) { terrain.ActivityTerrain(c, s, o) }, change.width, change.height)
			fresh.Frame()
			want := fresh.Image()
			if got.Rect != want.Rect || !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("retained scene differs from a fresh chart with identical data, camera, dimensions and options")
			}
		})
	}
}

func TestActivityTerrainSameRevisionStateSwapUsesCurrentScene(t *testing.T) {
	first := terrainFixture(t)
	var second terrain.ActivityTerrainState
	if err := second.Replace(first.Days, []terrain.TerrainHour{{ID: "only", Day: 3, Hour: 12, Value: 80}}); err != nil {
		t.Fatal(err)
	}
	if first.Revision != second.Revision {
		t.Fatal("fixture must have matching revisions")
	}
	bound := first
	view := func(c *ui.Context) {
		terrain.ActivityTerrain(c, bound, terrain.ActivityTerrainOptions{ReduceMotion: true})
	}
	tt := ui.NewTester(view, 760, 580)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	bound = &second
	tt.Frame()
	fresh := ui.NewTester(view, 760, 580)
	fresh.Frame()
	if bytes.Equal(before, tt.Image().Pix) || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("terrain reused scene heights from the previously bound snapshot")
	}
}
