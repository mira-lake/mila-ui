package terrain_test

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{ShowSummary: true, ReduceMotion: true,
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
	o := terrain.ActivityTerrainOptions{Label: "Activity", Unit: "sessions", ReduceMotion: true, OnSelect: func(terrain.TerrainHour) { oldCalls++ }}
	hidden := ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			opts := o
			opts.OnSelect = func(h terrain.TerrainHour) {
				if o.OnSelect != nil {
					o.OnSelect(h)
				}
			}
			terrain.ActivityTerrain(s, opts)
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
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: "sessions", ShowSummary: true, ReduceMotion: true,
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
	o := terrain.ActivityTerrainOptions{Label: "Activity", ReduceMotion: true}
	version := ui.NewSignal("")
	o.HeightFunc = func() float32 { version.Get(); return o.Height }
	o.ColorFunc = func() style.Color { version.Get(); return o.Color }
	tt := newPlotTester(t, func() { terrain.ActivityTerrain(s, o) }, 800, 600)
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
		{"stage-height", 390, 650, func() { o.Height = 320 }},
		{"paint-options", 390, 650, func() { o.Color = style.RGB(30, 100, 170) }},
		{"perspective-camera", 390, 650, func() { s.SetTopView(false) }},
	} {
		t.Run(change.name, func(t *testing.T) {
			change.apply()
			version.Set(change.name)
			tt.Resize(float32(change.width), float32(change.height))
			tt.Frame()
			got := tt.Image()
			fresh := newPlotTester(t, func() { terrain.ActivityTerrain(s, o) }, float32(change.width), float32(change.height))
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
			terrain.ActivityTerrain(owner, terrain.ActivityTerrainOptions{ReduceMotion: true})
		})
	}
	tt := newPlotTester(t, view, 760, 580)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	bound.Set(&second)
	tt.Frame()
	tt.Frame()
	fresh := newPlotTester(t, view, 760, 580)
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
			tt := newPlotTester(t, func() {
				ui.DynamicOn(owner.Get, func(s *terrain.ActivityTerrainState) {
					terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: "sessions", ShowSummary: true, ReduceMotion: true})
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
