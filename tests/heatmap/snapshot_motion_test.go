package heatmap_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestEquivalentSnapshotPreservesWaveDeadline(t *testing.T) {
	const start, end = "2025-01-01", "2025-01-21"
	first := heatmap.HeatmapDay{Date: start, Value: 2}
	last := heatmap.HeatmapDay{Date: end, Value: 7, Label: "Peak"}
	var s heatmap.ActivityHeatmapState
	mustReplace(t, &s, start, end, []heatmap.HeatmapDay{first, last})
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{})
	}, 420, 250)
	first.Label = first.Date + " · 2"
	zero := heatmap.HeatmapDay{Date: "2025-01-08", Label: "2025-01-08 · 0"}
	poll := []heatmap.HeatmapDay{last, zero, first}
	tt.Advance(300 * time.Millisecond)
	mustReplace(t, &s, start, end, poll)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("an equal poll stopped the running wave")
	}
	tt.Advance(310 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("an equal poll extended the running wave")
	}
	for range 3 {
		mustReplace(t, &s, start, end, poll)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("an equal poll started a wave on the settled chart")
		}
	}
	// Keep the total and thresholds fixed so only the calendar can request a frame.
	poll[0].Label = "New peak label"
	mustReplace(t, &s, start, end, poll)
	tt.Frame()
	if !tt.FramePending() || s.Summary().Peak.Label != poll[0].Label {
		t.Fatal("the changed label did not start a new transition")
	}
	tt.Advance(time.Second)
	poll[1].Value, poll[2].Value = poll[2].Value, 0
	mustReplace(t, &s, start, end, poll)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("redistributing the same total did not start a new wave")
	}
}

func TestWaveOwnerAndEmptyState(t *testing.T) {
	const start, end = "2025-01-01", "2025-01-18"
	var a heatmap.ActivityHeatmapState
	mustReplace(t, &a, start, end, []heatmap.HeatmapDay{{Date: end, Value: 4}})
	b := a
	active := &a
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, active, heatmap.ActivityHeatmapOptions{ShowLegend: true, Thresholds: [3]float64{1, 2, 3}})
	}, 520, 280)
	tt.SetLocale("en")
	legend := "Highlight level 4: > 3"
	if err := tt.Click(legend); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if toggle, ok := tt.Access(legend); !ok || !toggle.Checked || tt.FramePending() {
		t.Fatal("initial chart did not settle with its legend emphasized")
	}
	// Both owners start with the same immutable data.
	active = &b
	tt.Frame()
	if toggle, ok := tt.Access(legend); !ok || toggle.Checked || !tt.FramePending() {
		t.Fatal("switching owners did not reset the legend and start a fresh wave")
	}
	if err := tt.Click(legend); err != nil {
		t.Fatal(err)
	}
	*active = heatmap.ActivityHeatmapState{}
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, end+" · 4"); ok || tt.FramePending() {
		t.Fatal("clearing the state left a day or scheduled animation")
	}
	*active = a
	tt.Frame()
	if toggle, ok := tt.Access(legend); !ok || toggle.Checked || !tt.FramePending() {
		t.Fatal("restoring data to an empty chart did not start a fresh wave")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("restored wave did not settle")
	}
}

func TestPendingDayPressEndsWithItsOwner(t *testing.T) {
	const date = "2025-01-01"
	var a heatmap.ActivityHeatmapState
	mustReplace(t, &a, date, date, nil)
	b := a
	active := &a
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, active, heatmap.ActivityHeatmapOptions{ReduceMotion: true})
	}, 420, 250)
	label := date + " · 0"
	cell, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing day")
	}
	x, y := cell.X+cell.W/2, cell.Y+cell.H/2
	tt.Press(x, y)
	active = &b
	tt.Frame()
	tt.Release(x, y)
	if a.Selected != "" || b.Selected != "" || tt.Focused(label) {
		t.Fatalf("old press crossed owners: selection %q / %q, focused %v", a.Selected, b.Selected, tt.Focused(label))
	}
	if err := tt.Click(label); err != nil || b.Selected != date {
		t.Fatalf("new owner selection %q, error %v", b.Selected, err)
	}
}

func TestRangeEndChangeRevealsFocusedDay(t *testing.T) {
	const start, end = "2025-01-01", "2025-09-30"
	const width = 320
	var s heatmap.ActivityHeatmapState
	mustReplace(t, &s, start, end, nil)
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{CellSize: 24, ReduceMotion: true})
	}, width, 330)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	label := end + " · 0"
	cell, ok := tt.Find(label)
	if !ok || !tt.Focused(label) || cell.W == 0 {
		t.Fatal("end date did not take focus")
	}
	tt.Scroll(cell.X+cell.W/2, cell.Y+cell.H/2, -1800, 0)
	away, _ := tt.Find(label)
	if away.X < width || !tt.Focused(label) {
		t.Fatal("manual scroll did not leave the focused day offscreen")
	}
	mustReplace(t, &s, start, end, nil)
	tt.Frame()
	if repeat, _ := tt.Find(label); repeat != away {
		t.Fatalf("an equal poll changed the scroll position: %v -> %v", away, repeat)
	}
	mustReplace(t, &s, start, "2025-10-31", nil)
	tt.Frame()
	cell, ok = tt.Find(label)
	if !ok || !tt.Focused(label) || cell.W == 0 || cell.X < 0 || cell.X+cell.W > width {
		t.Fatalf("extending the range did not reveal the focused day: %v", cell)
	}
}
