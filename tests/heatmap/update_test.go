package heatmap_test

import (
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestReadoutPreview(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	label := "A" + strings.Repeat("e\u0301", 512)
	mustReplace(t, &st, yearStart, yearStart, []heatmap.HeatmapDay{{Date: yearStart, Label: label}})
	var got string
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{OnSelect: func(day heatmap.HeatmapDay) { got = day.Label }})
	}, testkit.WithReduceMotion(true))
	cell := h.MustAccessByRole(ui.RoleButton, label)
	h.MoveTo(cell.Bounds.Center())
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, label)
	found := false
	for _, v := range h.Texts() {
		if strings.HasPrefix(v, "Ae") && strings.HasSuffix(v, "…") && utf8.RuneCountInString(v) <= 161 && strings.HasSuffix(v, "\u0301…") {
			found = true
		}
	}
	if !found {
		t.Error("missing bounded preview ending at a grapheme boundary")
	}
	h.ClickAt(cell.Bounds.Center())
	if got != label {
		t.Error("selection lost the full label")
	}
}

func TestContinuousUpdatesFinishLastColumn(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, yearStart, yearEnd, nil)
	h := testkit.New(t, func() { heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{}) }, testkit.WithSize(850, 300))
	h.Advance(time.Second)
	pt := h.MustFind(yearEnd + " · 0").Center()
	sample := func() [4]uint32 {
		r, g, b, a := h.Image().At(int(pt.X), int(pt.Y)).RGBA()
		return [4]uint32{r, g, b, a}
	}
	before := sample()
	days := []heatmap.HeatmapDay{{Date: yearStart}, {Date: yearEnd, Value: 100}}
	for i := range 8 {
		days[0].Value = float64(i % 2)
		mustReplace(t, &st, yearStart, yearEnd, days)
		h.Frame()
		h.Advance(120 * time.Millisecond)
	}
	during := sample()
	h.Advance(time.Second)
	if after := sample(); during != after || after == before {
		t.Fatalf("last day before %v, during %v, settled %v", before, during, after)
	}
}

func TestFocusAfterViewportResize(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, yearStart, yearEnd, nil)
	h := testkit.New(t, func() { heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{}) }, testkit.WithSize(850, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	h.Resize(250, 300)
	h.Frame()
	label := yearEnd + " · 0"
	r := h.MustAccessByRole(ui.RoleButton, label).Bounds
	if !h.Focused(label) || r.W <= 0 || r.X+r.W > 250 {
		t.Fatalf("focus outside viewport %v", r)
	}
}

func TestReadoutTracksLayout(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, yearStart, yearEnd, nil)
	height := ui.NewSignal(float32(10))
	unit := ui.NewSignal("days")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(height.Get))
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Unit: unit.Get})
		})
	}, testkit.WithSize(350, 600), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	label := yearStart + " · 0"
	positions := func() (float32, float32) {
		h.Advance(time.Second)
		return h.MustAccessByRole(ui.RoleButton, label).Bounds.Y, h.MustAccessByRole(ui.RoleTooltip, label).Bounds.Y
	}
	cell, tip := positions()
	height.Set(120)
	moved, newTip := positions()
	if moved <= cell || newTip-tip != moved-cell {
		t.Errorf("parent shift: cell %g → %g, tooltip %g → %g", cell, moved, tip, newTip)
	}
	unit.Set(strings.Repeat("daily counts ", 12))
	wrapped, wrappedTip := positions()
	if wrapped <= moved || wrappedTip == newTip {
		t.Errorf("unit wrap: cell %g → %g, tooltip %g → %g", moved, wrapped, newTip, wrappedTip)
	}
}

func TestMonthClippingRTL(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, yearStart, yearEnd, nil)
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Size(s.Fill)).Children(func() { heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{}) })
	}, testkit.WithSize(144, 300), testkit.WithReduceMotion(true))
	h.SetLocale("zh-CN")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	if r, ok := h.Find("11月"); ok && r.W > 0 && r.X < 0 && r.X+r.W > 0 {
		t.Errorf("partially visible November %v", r)
	}
	h.MustFind("12月")
	h.Key(0, ui.KeyHome)
	h.MustFind("1月")
}

func TestSingleDayUpdateAllocations(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	days := []heatmap.HeatmapDay{{Date: yearStart}}
	mustReplace(t, &st, yearStart, yearEnd, days)
	n := testing.AllocsPerRun(10, func() { days[0].Value++; mustReplace(t, &st, yearStart, yearEnd, days) })
	if n > 20 {
		t.Fatalf("changing one day allocated %g objects", n)
	}
}

func TestSelectionStatusReads(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, yearStart, yearEnd, nil)
	reads := 0
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Loading: func() bool { reads++; return false }, Error: func() string { reads++; return "" }})
	}, testkit.WithSize(850, 300), testkit.WithReduceMotion(true))
	reads = 0
	st.Select(yearEnd)
	h.Frame()
	if reads > 10 {
		t.Fatalf("selection read host status %d times", reads)
	}
}

func TestRoundedTotalAndOverflow(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	days := []heatmap.HeatmapDay{{Date: yearStart, Value: 1 << 53}, {Date: "2025-01-02", Value: 1}, {Date: "2025-01-03", Value: 1}, {Date: "2025-01-04", Value: 1}, {Date: "2025-01-05", Value: 1}}
	mustReplace(t, &st, yearStart, yearEnd, days)
	st.Select(yearStart)
	before := st.Summary()
	if before.Total != 1<<53+4 {
		t.Errorf("total %g", before.Total)
	}
	days[0].Value = math.MaxFloat64
	for _, small := range []float64{0x1p969, math.SmallestNonzeroFloat64} {
		for i := 1; i < len(days); i++ {
			days[i].Value = small
		}
		if err := st.Replace(yearStart, yearEnd, days); err == nil || st.Summary() != before || st.Selected != yearStart {
			t.Errorf("overflow with %g not rejected atomically", small)
		}
	}
}

func BenchmarkYearUpdate(b *testing.B) {
	for _, op := range []string{"replace", "value", "label", "select"} {
		b.Run(op, func(b *testing.B) {
			var st heatmap.ActivityHeatmapState
			days := make([]heatmap.HeatmapDay, 366)
			first := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
			for i := range days {
				days[i].Date = first.AddDate(0, 0, i).Format(time.DateOnly)
			}
			start, end := days[0].Date, days[365].Date
			mustReplace(b, &st, start, end, days)
			h := testkit.New(b, func() { heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{}) }, testkit.WithSize(850, 300), testkit.WithReduceMotion(true))
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch op {
				case "select":
					st.Select(days[i%2].Date)
				default:
					if op == "label" {
						days[0].Label = [2]string{"a", "b"}[i%2]
					} else {
						days[0].Value = float64(1 + i%2)
					}
					if err := st.Replace(start, end, days); err != nil {
						b.Fatal(err)
					}
				}
				if op != "replace" {
					h.Frame()
				}
			}
		})
	}
}

func BenchmarkReadoutLongLabel(b *testing.B) {
	var st heatmap.ActivityHeatmapState
	label := strings.Repeat("x", 8192)
	mustReplace(b, &st, yearStart, yearStart, []heatmap.HeatmapDay{{Date: yearStart, Label: label}})
	h := testkit.New(b, func() { heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{}) }, testkit.WithReduceMotion(true))
	pt := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		h.MoveTo(pt)
		h.Frame()
		h.MoveTo(ui.Point{})
		h.Advance(time.Second)
	}
}

func TestReadoutPreviewMalformedLabel(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	const prefix = "记录\uFFFD"
	label := prefix + "\xe4\xb8" + strings.Repeat("x", 128)
	mustReplace(t, &st, yearStart, yearStart, []heatmap.HeatmapDay{{Date: yearStart, Label: label}})
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithReduceMotion(true))
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, label).Bounds.Center())
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, label)
	if !h.HasText(prefix + "…") {
		t.Errorf("missing valid prefix in %q", h.Texts())
	}
}
