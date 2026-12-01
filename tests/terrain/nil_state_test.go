package terrain_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainNilStateSafeNoOp(t *testing.T) {
	var s *terrain.ActivityTerrainState
	if err := s.Replace([7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, nil); err != nil {
		t.Fatalf("nil Replace returned error: %v", err)
	}
	if sum := s.Summary(); sum != (terrain.TerrainSummary{}) {
		t.Fatalf("nil Summary = %+v, want zero", sum)
	}
	if _, ok := s.Hour(0, 0); ok {
		t.Fatal("nil Hour reported ok")
	}

	var el ui.Element
	tt := ui.NewTester(func(c *ui.Context) {
		el = terrain.ActivityTerrain(c, nil, terrain.ActivityTerrainOptions{Label: "Activity"})
	}, 320, 200)
	tt.Frame()
	if el.Valid() {
		t.Fatal("nil ActivityTerrain state should return zero Element")
	}
}
