package terrain_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestTerrainHeldActivation(t *testing.T) {
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		st := terrainFixture(t)
		var picks []string

		h := newReducedPlotTester(t, func() {
			terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				OnSelect: func(hr terrain.TerrainHour) { picks = append(picks, hr.ID) },
			})
		}, 800, 620)
		focusTerrainStage(t, h)
		h.Key(0, ui.KeyHome)
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)

		if len(picks) != 1 {
			t.Errorf("held %v selected %v", key, picks)
		}
		h.Key(0, ui.KeyRight)
		h.Key(0, key)
		if len(picks) != 2 || picks[1] != "hour-1" {
			t.Errorf("two presses of %v selected %v", key, picks)
		}
	}
}
