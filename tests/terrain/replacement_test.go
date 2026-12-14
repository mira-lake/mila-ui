package terrain_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainReorderedWeekAtOverflowBoundary(t *testing.T) {
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	small := math.Ldexp(1, 969)
	hours := []terrain.TerrainHour{
		{ID: "peak", Value: math.MaxFloat64},
		{ID: "first", Hour: 1, Value: small},
		{ID: "second", Hour: 2, Value: small, Label: "Second hour"},
	}
	var s terrain.ActivityTerrainState
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	summary, slots, selected := s.Summary(), s.Hours, hours[2]
	if summary.Total != math.MaxFloat64 || s.Revision != 1 {
		t.Fatalf("initial total %g, revision %d", summary.Total, s.Revision)
	}
	var calls []terrain.TerrainHour
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{ShowSummary: true,
			OnSelect: func(h terrain.TerrainHour) { calls = append(calls, h) }})
	}, 1000, 700)
	if err := tt.Click(selected.Label); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(hours)
	// The two small values together overflow when added to the peak.
	var fresh terrain.ActivityTerrainState
	if err := fresh.Replace(days, hours); err == nil || fresh.Revision != 0 {
		t.Fatal("accepted overflowing first snapshot")
	}
	if err := s.Replace(days, hours); err != nil {
		t.Fatalf("identical adopted hours in reverse order: %v", err)
	}
	if s.Summary() != summary || s.Revision != 2 || s.Selected != selected.ID {
		t.Fatal("reordered week changed the adopted summary or selection, or missed its revision")
	}
	hours[0] = terrain.TerrainHour{ID: "new", Hour: 2, Value: math.MaxFloat64}
	if err := s.Replace(days, hours); err == nil {
		t.Fatal("accepted changed week with overflowing total")
	}
	tt.Frame()
	got, known := s.Hour(selected.Day, selected.Hour)
	if !known || got != selected || s.Hours != slots || s.Summary() != summary || s.Revision != 2 || s.Selected != selected.ID {
		t.Fatal("rejection changed the adopted hours, summary, revision or current selection")
	}
	row, ok := tt.AccessByRole(ui.RoleToggleButton, selected.Label)
	if !ok || !row.Checked || len(calls) != 1 || calls[0] != selected {
		t.Fatalf("selected peak checked=%t, callbacks %+v", row.Checked, calls)
	}
}

func TestActivityTerrainReplacementUsesCurrentHourAndCallbackAfterHide(t *testing.T) {
	s := terrainFixture(t)
	oldCalls := 0
	var selected []terrain.TerrainHour
	o := terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), OnSelect: func(terrain.TerrainHour) { oldCalls++ }}
	hidden := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			opts := o
			opts.OnSelect = func(h terrain.TerrainHour) {
				if o.OnSelect != nil {
					o.OnSelect(h)
				}
			}
			terrain.ActivityTerrain(s, opts).Label("Activity")
		})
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
	hidden.Set(true)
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
	hidden.Set(false)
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

func TestActivityTerrainRejectedEditKeepsAdoptedHour(t *testing.T) {
	s := terrainFixture(t)
	before, _ := s.Hour(0, 16)
	summary, revision := s.Summary(), s.Revision
	var delivered terrain.TerrainHour
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), ShowSummary: true,
			OnSelect: func(h terrain.TerrainHour) { delivered = h }})
	}, 1000, 700)
	tt.Frame()
	image := bytes.Clone(tt.Image().Pix)
	s.Days[0], s.Hours[16].Label, s.Hours[167].Value = "New day", "Updated peak", math.Inf(1)
	if err := s.Replace(s.Days, s.Hours[:]); err == nil {
		t.Fatal("accepted non-finite hour")
	}
	tt.Frame()
	if got, ok := s.Hour(0, 16); !ok || got != before || s.Summary() != summary || s.Revision != revision || !bytes.Equal(image, tt.Image().Pix) {
		t.Fatal("a rejected edit changed the adopted hour, totals, revision or scene")
	}
	if err := tt.Click("Mon 16:00 · 16 sessions"); err != nil || delivered != before {
		t.Fatalf("peak after rejection: %v, got %+v, want %+v", err, delivered, before)
	}
}

func TestActivityTerrainSceneInvalidationMatchesFreshGeometry(t *testing.T) {
	s := terrainFixture(t)
	o := terrain.ActivityTerrainOptions{}
	heightSig := ui.NewSignal(float32(0))
	colorSig := ui.NewSignal(style.Color{})
	o.Color = colorSig.Get
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(heightSig.Get, func(h float32) {
			opts := o
			opts.Height = h
			terrain.ActivityTerrain(s, opts).Label("Activity")
		})
	}, 800, 600)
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
		{"top-camera", 800, 600, func() { s.SetTopView(true) }},
		{"viewport", 390, 600, func() {}},
		{"stage-height", 390, 650, func() { o.Height = 320; heightSig.Set(320) }},
		{"paint-options", 390, 650, func() { colorSig.Set(style.RGB(30, 100, 170)) }},
		{"perspective-camera", 390, 650, func() { s.SetTopView(false) }},
	} {
		t.Run(change.name, func(t *testing.T) {
			change.apply()
			tt.Resize(float32(change.width), float32(change.height))
			tt.Frame()
			tt.Frame()
			got := tt.Image()
			fresh := newReducedPlotTester(t, func() { terrain.ActivityTerrain(s, o).Label("Activity") }, float32(change.width), float32(change.height))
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
	bound := ui.NewSignal(first)
	view := func() {
		ui.DynamicOn(bound.Get, func(owner *terrain.ActivityTerrainState) {
			terrain.ActivityTerrain(owner, terrain.ActivityTerrainOptions{})
		})
	}
	tt := newReducedPlotTester(t, view, 760, 580)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	bound.Set(&second)
	tt.Frame()
	tt.Frame()
	fresh := newReducedPlotTester(t, view, 760, 580)
	fresh.Frame()
	if bytes.Equal(before, tt.Image().Pix) || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("terrain reused scene heights from the previously bound snapshot")
	}
}

func TestActivityTerrainFlightBelongsToAdoptedWeekAndOwner(t *testing.T) {
	const peak = "Mon 16:00 · 16 sessions"
	for _, change := range []string{"day-label", "hour-label", "value", "owner"} {
		t.Run(change, func(t *testing.T) {
			s := terrainFixture(t)
			owner := ui.NewSignal(s)
			tt := newReducedPlotTester(t, func() {
				ui.DynamicOn(owner.Get, func(s *terrain.ActivityTerrainState) {
					terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), ShowSummary: true})
				})
			}, 1000, 700)
			if err := tt.Click(peak); err != nil {
				t.Fatal(err)
			}
			replaceWeek(t, s, s.Hours[:])
			tt.Frame()
			if row, ok := tt.AccessByRole(ui.RoleToggleButton, peak); !ok || !row.Checked {
				t.Fatal("resubmitting the adopted slots ended the flight")
			}
			dayTotal := s.Summary().DayTotals[0]
			switch change {
			case "day-label":
				s.Days[1] = "Tuesday"
			case "hour-label":
				s.Hours[3].Label = "Updated entry"
			case "value":
				s.Hours[3].Value++
			case "owner":
				next := *s
				s = &next
				owner.Set(s)
				tt.Frame()
			}
			if change != "owner" {
				replaceWeek(t, s, s.Hours[:])
			}
			tt.Frame()
			if row, ok := tt.AccessByRole(ui.RoleToggleButton, peak); !ok || row.Checked || s.Selected != "hour-16" {
				t.Fatal("new week or owner inherited the flight or lost the selected ID")
			}
			if change == "value" && s.Summary().DayTotals[0] != dayTotal+1 {
				t.Fatalf("updated total = %g", s.Summary().DayTotals[0])
			}
		})
	}
}

func TestTerrainRefreshKeepsFocusedSurfaceVisible(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			s := terrainFixture(t)
			hours := s.Hours
			for i := range hours {
				hours[i].Value = 1
			}
			replaceWeek(t, s, hours[:])
			s.SetTopView(true)
			tt := newPlotTester(t, func() {
				terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Height: 420})
			}, 1200, 540, testkit.WithReduceMotion(reduced))
			focusTerrainStage(t, tt)
			for range 13 {
				tt.Key(ui.Shift, ui.KeyDown)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnter)
			tt.Advance(2 * time.Second)
			if s.Selected != "hour-0" {
				t.Fatal("first hour did not receive focus")
			}
			stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
			if !ok || stage.Bounds.H != 420 {
				t.Fatal("missing full-height terrain")
			}
			// Look along the row to the right of the focused hour, clear of
			// controls and the caption. Each visible cell has two edges.
			hasRow := func() bool {
				mid := stage.Bounds.Center()
				img := tt.Image()
				for y := int(mid.Y) - 16; y <= int(mid.Y)+16; y++ {
					edges := 0
					for x := int(mid.X) + 105; x < int(mid.X)+515; x++ {
						if img.RGBAAt(x, y) != img.RGBAAt(x-1, y) {
							edges++
						}
					}
					if edges >= 8 {
						return true
					}
				}
				return false
			}
			for i := range hours {
				hours[i].Value = 0
			}
			replaceWeek(t, s, hours[:])
			tt.Advance(2 * time.Second)
			if !hasRow() || s.Selected != "hour-0" {
				t.Fatal("the grid left the stage when the readings fell to zero")
			}
		})
	}
}

func TestTerrainMovedHourAfterRefresh(t *testing.T) {
	render := func(t *testing.T, refresh bool) []byte {
		t.Helper()
		s := terrainFixture(t)
		s.SetTopView(true)
		tt := newReducedPlotTester(t, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Height: 420})
		}, 1200, 540)
		focusTerrainStage(t, tt)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyEnter)
		if s.Selected != "hour-0" {
			t.Fatal("no flight to the first hour")
		}
		hours := s.Hours
		hours[7].Value++
		if refresh {
			replaceWeek(t, s, hours[:])
			tt.Frame()
		}
		hours[0].ID, hours[23].ID = hours[23].ID, hours[0].ID
		replaceWeek(t, s, hours[:])
		tt.Frame()
		tt.Frame()
		if s.Selected != "hour-0" {
			t.Fatal("selection lost across a move")
		}
		return bytes.Clone(tt.Image().Pix)
	}
	var direct, refreshed []byte
	t.Run("direct", func(t *testing.T) { direct = render(t, false) })
	t.Run("refreshed", func(t *testing.T) { refreshed = render(t, true) })
	if len(direct) == 0 || !bytes.Equal(direct, refreshed) {
		t.Fatal("a value refresh before a move kept the camera over the previous slot")
	}
}
