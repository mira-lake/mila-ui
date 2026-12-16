package heatmap_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestEquivalentSnapshotPreservesWaveDeadline(t *testing.T) {
	const start, end = "2025-01-01", "2025-01-21"
	first := heatmap.HeatmapDay{Date: start, Value: 2}
	last := heatmap.HeatmapDay{Date: end, Value: 7, Label: "Peak"}
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, start, end, []heatmap.HeatmapDay{first, last})
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithSize(420, 250))
	first.Label = first.Date + " · 2"
	zero := heatmap.HeatmapDay{Date: "2025-01-08", Label: "2025-01-08 · 0"}
	poll := []heatmap.HeatmapDay{last, zero, first}
	h.Advance(300 * time.Millisecond)
	mustReplace(t, &st, start, end, poll)
	h.Frame()
	if !testkit.MotionPending(h) {
		t.Fatal("an equal poll stopped the running wave")
	}
	h.Advance(310 * time.Millisecond)
	h.Frame()
	if testkit.MotionPending(h) {
		t.Fatal("an equal poll extended the running wave")
	}
	for range 3 {
		mustReplace(t, &st, start, end, poll)
		h.Frame()
		if testkit.MotionPending(h) {
			t.Fatal("an equal poll started a wave on the settled chart")
		}
	}
	// Keep the total and thresholds fixed so only the calendar can request a frame.
	poll[0].Label = "New peak label"
	mustReplace(t, &st, start, end, poll)
	h.Frame()
	if !testkit.MotionPending(h) || st.Summary().Peak.Label != poll[0].Label {
		t.Fatal("the changed label did not start a new transition")
	}
	h.Advance(time.Second)
	poll[1].Value, poll[2].Value = poll[2].Value, 0
	mustReplace(t, &st, start, end, poll)
	h.Frame()
	if !testkit.MotionPending(h) {
		t.Fatal("redistributing the same total did not start a new wave")
	}
}

func TestWaveOwnerAndEmptyState(t *testing.T) {
	const start, end = "2025-01-01", "2025-01-18"
	var a heatmap.ActivityHeatmapState
	mustReplace(t, &a, start, end, []heatmap.HeatmapDay{{Date: end, Value: 4}})
	b := a
	activeSig := ui.NewSignal(&a)
	h := testkit.New(t, func() {
		ui.DynamicOn(activeSig.Get, func(st *heatmap.ActivityHeatmapState) {
			heatmap.ActivityHeatmap(st, heatmap.ActivityHeatmapOptions{
				ShowLegend: true,
				Thresholds: func() [3]float64 { return [3]float64{1, 2, 3} },
			})
		})
	}, testkit.WithSize(520, 280))
	h.SetLocale("en")
	h.Frame()
	legend := "Highlight level 4: > 3"
	if err := h.Click(legend); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Second)
	if toggle, ok := h.AccessNamed(legend); !ok || !toggle.Checked || testkit.MotionPending(h) {
		t.Fatal("initial chart did not settle with its legend emphasized")
	}
	// Both owners start with the same immutable data.
	activeSig.Set(&b)
	h.Frame()
	if toggle, ok := h.AccessNamed(legend); !ok || toggle.Checked || !testkit.MotionPending(h) {
		t.Fatal("switching owners did not reset the legend and start a fresh wave")
	}
	if err := h.Click(legend); err != nil {
		t.Fatal(err)
	}
	b.Clear()
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleButton, end+" · 4"); ok || testkit.MotionPending(h) {
		t.Fatal("clearing the state left a day or scheduled animation")
	}
	mustReplace(t, &b, start, end, []heatmap.HeatmapDay{{Date: end, Value: 4}})
	h.Frame()
	if toggle, ok := h.AccessNamed(legend); !ok || toggle.Checked || !testkit.MotionPending(h) {
		t.Fatal("restoring data to an empty chart did not start a fresh wave")
	}
	h.Advance(time.Second)
	h.Frame()
	if testkit.MotionPending(h) {
		t.Fatal("restored wave did not settle")
	}
}

func TestPendingDayPressEndsWithItsOwner(t *testing.T) {
	const date = "2025-01-01"
	var a heatmap.ActivityHeatmapState
	mustReplace(t, &a, date, date, nil)
	b := a
	activeSig := ui.NewSignal(&a)
	h := testkit.New(t, func() {
		ui.For(
			func() []*heatmap.ActivityHeatmapState { return []*heatmap.ActivityHeatmapState{activeSig.Get()} },
			func(st *heatmap.ActivityHeatmapState) *heatmap.ActivityHeatmapState { return st },
			func(st *heatmap.ActivityHeatmapState) {
				heatmap.ActivityHeatmap(st, heatmap.ActivityHeatmapOptions{})
			},
		)
	}, testkit.WithSize(420, 250), testkit.WithReduceMotion(true))
	label := date + " · 0"
	cell, ok := h.Find(label)
	if !ok {
		t.Fatal("missing day")
	}
	pt := ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2}
	h.Press(pt, 0)
	activeSig.Set(&b)
	h.Frame()
	h.Release(pt)
	if a.Selected != "" || b.Selected != "" || h.Focused(label) {
		t.Fatalf("old press crossed owners: selection %q / %q, focused %v", a.Selected, b.Selected, h.Focused(label))
	}
	if err := h.Click(label); err != nil || b.Selected != date {
		t.Fatalf("new owner selection %q, error %v", b.Selected, err)
	}
}

func TestRangeEndChangeRevealsFocusedDay(t *testing.T) {
	const start, end = "2025-01-01", "2025-09-30"
	const width = 320
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, start, end, nil)
	st.SetCellSize(24)
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithSize(width, 330), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	label := end + " · 0"
	cellInfo, ok := h.AccessByRole(ui.RoleButton, label)
	cell := cellInfo.Bounds
	if !ok || !h.Focused(label) || cell.W == 0 {
		t.Fatal("end date did not take focus")
	}
	h.Scroll(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2}, -1800, 0)
	awayInfo, _ := h.AccessByRole(ui.RoleButton, label)
	away := awayInfo.Bounds
	if away.X < width || !h.Focused(label) {
		t.Fatalf("manual scroll did not leave the focused day offscreen: %v", away)
	}
	mustReplace(t, &st, start, end, nil)
	h.Frame()
	if repeatInfo, _ := h.AccessByRole(ui.RoleButton, label); repeatInfo.Bounds != away {
		t.Fatalf("an equal poll changed the scroll position: %v -> %v", away, repeatInfo.Bounds)
	}
	mustReplace(t, &st, start, "2025-10-31", nil)
	h.Frame()
	cellInfo, ok = h.AccessByRole(ui.RoleButton, label)
	cell = cellInfo.Bounds
	if !ok || !h.Focused(label) || cell.W == 0 || cell.X < 0 || cell.X+cell.W > width {
		t.Fatalf("extending the range did not reveal the focused day: %v", cell)
	}
}
