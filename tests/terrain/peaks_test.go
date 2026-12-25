package terrain_test

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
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
			tt := newReducedPlotTester(t, func() {
				terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{ShowSummary: true, Height: 150,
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

func hasLeadingSelectionMark(tt *ui.Tester, bounds ui.Rect, mark style.Color) bool {
	slot := ui.Rect{X: bounds.X + 5, Y: bounds.Y + 2, W: 10, H: max(0, bounds.H-4)}
	return testkit.AreaHasColor(tt.Image(), slot, mark, 16)
}

func TestActivityTerrainDistinguishesCameraFocusFromSelectedReading(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tok := app.Tokens()
		s := terrainFixture(t)
		tt := newReducedPlotTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas)).Children(func() {
				terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
					Unit:        prop.Str("tokens"),
					ShowSummary: true,
				}).Label("Activity")
			})
		}, 1100, 620)
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()

		peak := s.Summary().Peak
		peakLabel := fmt.Sprintf("%s %02d:00 · %g tokens", s.Days[peak.Day], peak.Hour, peak.Value)
		btn, ok := tt.AccessByRole(ui.RoleToggleButton, peakLabel)
		if !ok {
			t.Fatalf("missing top peak button %q", peakLabel)
		}
		if btn.Checked || hasLeadingSelectionMark(tt, btn.Bounds, tok.Selection.Mark) {
			t.Fatalf("unselected peak button should be unchecked and unmarked: checked=%t", btn.Checked)
		}

		// Click peak button: acquires camera focus (Checked=true) AND selected reading (leading mark + readout).
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W - 6, Y: btn.Bounds.Center().Y})
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		btn, _ = tt.AccessByRole(ui.RoleToggleButton, peakLabel)
		if !btn.Checked || s.Selected != peak.ID {
			t.Fatalf("clicking peak did not set camera focus and selection: checked=%t selected=%q", btn.Checked, s.Selected)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, peakLabel); !ok {
			t.Fatalf("missing stage readout %q after flying to peak", peakLabel)
		}
		if !hasLeadingSelectionMark(tt, btn.Bounds, tok.Selection.Mark) {
			t.Fatalf("focused/selected peak row missing leading selection mark near %+v", btn.Bounds)
		}

		// Switch to Top view: camera focus releases (Checked=false), while selected reading and leading mark persist.
		topRadio, ok := tt.AccessByRole(ui.RoleRadio, "Top view")
		if !ok {
			t.Fatal("missing Top view radio control")
		}
		tt.ClickAt(topRadio.Bounds.Center())
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		btn, _ = tt.AccessByRole(ui.RoleToggleButton, peakLabel)
		if btn.Checked {
			t.Fatal("switching to Top view should release camera focus toggle (Checked=false)")
		}
		if s.Selected != peak.ID {
			t.Fatalf("switching to Top view lost selected reading: selected=%q want=%q", s.Selected, peak.ID)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, peakLabel); !ok {
			t.Fatalf("switching to Top view hid stage readout %q", peakLabel)
		}
		if !hasLeadingSelectionMark(tt, btn.Bounds, tok.Selection.Mark) {
			t.Fatalf("peak row lost selected-reading indicator mark after switching to Top view")
		}

		// Pressing Escape clears the selected reading and its leading mark.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if s.Selected != "" {
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
		}
		if s.Selected != "" {
			t.Fatalf("Escape did not clear selected reading: %q", s.Selected)
		}
		btn, _ = tt.AccessByRole(ui.RoleToggleButton, peakLabel)
		if btn.Checked || hasLeadingSelectionMark(tt, btn.Bounds, tok.Selection.Mark) {
			t.Fatalf("cleared peak row still showed checked=%t or selection mark", btn.Checked)
		}
	})
}
