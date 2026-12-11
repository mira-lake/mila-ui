package terrain_test

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainRankedHours(t *testing.T) {
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	for _, tc := range []struct {
		name   string
		count  int
		values []float64
	}{
		{"empty", 0, nil},
		{"one", 1, []float64{4}},
		{"two", 3, []float64{2, 0, 5}},
		{"three", 3, []float64{2, 5, 4}},
		{"zero-week", 168, []float64{0}},
		{"tied-week", 168, []float64{5}},
		{"mixed-week", 168, []float64{0, 3, 1, 5, 9, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hours []terrain.TerrainHour
			var slots [168]terrain.TerrainHour
			var want terrain.TerrainSummary
			var ranked []terrain.TerrainHour
			for i := range tc.count {
				cell := (167 - i*47%168)
				h := terrain.TerrainHour{ID: fmt.Sprint(cell), Label: fmt.Sprintf("Hour %d", cell), Day: cell / 24, Hour: cell % 24, Value: tc.values[i%len(tc.values)]}
				hours = append(hours, h)
				slots[cell] = h
				want.Total += h.Value
				want.DayTotals[h.Day] += h.Value
				want.KnownHours++
				if h.Value > 0 {
					want.ActiveHours++
					ranked = append(ranked, h)
				}
			}
			slices.SortFunc(ranked, func(a, b terrain.TerrainHour) int {
				return cmp.Or(cmp.Compare(b.Value, a.Value), cmp.Compare(a.Day, b.Day), cmp.Compare(a.Hour, b.Hour))
			})
			if len(ranked) != 0 {
				want.Peak = ranked[0]
			}
			var s terrain.ActivityTerrainState
			var delivered []terrain.TerrainHour
			tt := newPlotTester(t, func() {
				terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{ShowSummary: true, ReduceMotion: true, Height: 150,
					OnSelect: func(h terrain.TerrainHour) { delivered = append(delivered, h) }})
			}, 1000, 540)
			if _, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台"); ok {
				t.Fatal("stage present before first adoption")
			}
			if err := s.Replace(days, hours); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台"); !ok {
				t.Fatal("accepted week has no stage")
			}
			for _, invalid := range [][]terrain.TerrainHour{
				{{ID: "first", Value: 99}, {ID: "last", Hour: 1, Value: math.NaN()}},
				{{ID: "first", Value: math.MaxFloat64}, {ID: "last", Day: 6, Hour: 23, Value: math.MaxFloat64}},
			} {
				if err := s.Replace(days, invalid); err == nil {
					t.Fatal("accepted invalid week")
				}
			}
			if got := s.Summary(); got != want || s.Revision != 1 {
				t.Fatalf("revision %d, summary %+v, want %+v", s.Revision, got, want)
			}
			for i, h := range slots {
				if got, known := s.Hour(i/24, i%24); got != h || known != (h.ID != "") {
					t.Fatalf("slot %d = %+v (%t), want %+v", i, got, known, h)
				}
			}
			tt.Frame()
			rows := make([]ui.AccessInfo, 0, 3)
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleToggleButton && !node.Segment {
					rows = append(rows, node)
				}
			}
			top := ranked[:min(3, len(ranked))]
			if len(rows) != len(top) {
				t.Fatalf("%d peak controls, want %d", len(rows), len(top))
			}
			for i, row := range rows {
				if row.Name != top[i].Label {
					t.Fatalf("rank %d named %q, want %q", i+1, row.Name, top[i].Label)
				}
				r := row.Bounds
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			if !slices.Equal(delivered, top) {
				t.Fatalf("peak clicks delivered %+v, want %+v", delivered, top)
			}
		})
	}
}
