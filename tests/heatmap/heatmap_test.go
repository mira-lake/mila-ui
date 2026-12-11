package heatmap_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityHeatmapCalendarLabelsFollowLocale(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-31", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{ReduceMotion: true})
	}, testkit.WithSize(450, 250))
	if !h.HasText("1月") || !h.HasText("一") {
		t.Fatalf("missing Chinese calendar labels: %v", h.Texts())
	}
	h.SetLocale("en-GB")
	h.Frame()
	if !h.HasText("Jan") || !h.HasText("Mon") || h.HasText("1月") || h.HasText("一") {
		t.Fatalf("missing en-GB calendar labels: %v", h.Texts())
	}
}

func TestActivityHeatmapLargeCellsRetainSelectionAndScroll(t *testing.T) {
	for _, width := range []int{390, 1660} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			if err := st.Replace("2025-01-01", "2025-12-31", nil); err != nil {
				t.Fatal(err)
			}
			cellSizeSig := ui.NewSignal(float32(0))
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
						CellSizeFunc: cellSizeSig.Get,
						ReduceMotion: true,
						ShowLegend:   true,
					})
				})
			}, testkit.WithSize(float32(width), 450))
			if err := h.Click("2025-01-01 · 0"); err != nil {
				t.Fatal(err)
			}
			weekday, _ := h.Find("一")
			for _, size := range []float32{24, 16, 9, 32} {
				cellSizeSig.Set(size)
				h.Frame()
				firstInfo, _ := h.AccessByRole(ui.RoleButton, "2025-01-01 · 0")
				first := firstInfo.Bounds
				if math.Abs(float64(first.W-size)) > .01 || math.Abs(float64(first.H-size)) > .01 || st.Selected != "2025-01-01" {
					t.Fatalf("size %g lost geometry or selection: %+v, %s", size, first, st.Selected)
				}
				monday, _ := h.Find("一")
				dayInfo, _ := h.AccessByRole(ui.RoleButton, "2025-01-06 · 0")
				day := dayInfo.Bounds
				if math.Abs(float64(monday.Y+monday.H/2-day.Y-day.H/2)) > 1 {
					t.Fatalf("weekday no longer centered: %v, %v", monday, day)
				}
			}
			cellSizeSig.Set(24)
			h.Frame()
			h.Key(0, ui.KeyEnd)
			lastInfo, _ := h.AccessByRole(ui.RoleButton, "2025-12-31 · 0")
			last := lastInfo.Bounds
			readout, ok := h.AccessByRole(ui.RoleTooltip, "2025-12-31 · 0")
			month, _ := h.Find("12月")
			after, _ := h.Find("一")
			if last.X < 24 || last.X+last.W > float32(width)-24+1 || after.X != weekday.X {
				t.Fatalf("final day or fixed weekday escaped viewport: %v, %v", last, after)
			}
			if !ok || readout.Bounds.Y+readout.Bounds.H > month.Y || readout.Bounds.X < 24 || readout.Bounds.X+readout.Bounds.W > float32(width)-24+1 {
				t.Fatalf("large-cell readout left its reserved area: %+v, %v", readout, month)
			}
			h.Key(0, ui.KeyEnter)
			if st.Selected != "2025-12-31" {
				t.Fatal("large-cell keyboard selection failed")
			}
		})
	}
}

func TestActivityHeatmapRetainedSnapshotStatusKeepsControlsStill(t *testing.T) {
	for _, width := range []int{300, 850} {
		var st heatmap.ActivityHeatmapState
		mustReplace(t, &st, "2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 23456}})
		loadingSig := ui.NewSignal(false)
		errSig := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					Unit:         "tokens · 2025",
					ShowLegend:   true,
					ReduceMotion: true,
					LoadingFunc:  loadingSig.Get,
					ErrorFunc:    errSig.Get,
				})
				ui.Button("Retry")
			})
		}, testkit.WithSize(float32(width), 300))
		day, _ := h.Find("2025-01-01 · 23456")
		retry, _ := h.Find("Retry")
		for _, status := range []string{"loading", "failed", "loaded"} {
			loadingSig.Set(status == "loading")
			if status == "failed" {
				errSig.Set(strings.Repeat("Could not refresh this snapshot. ", 4))
			} else {
				errSig.Set("")
			}
			h.Frame()
			currentDay, _ := h.Find("2025-01-01 · 23456")
			currentRetry, _ := h.Find("Retry")
			if day.Y != currentDay.Y || retry != currentRetry {
				t.Fatalf("width %d, %s moved grid or controls: day %v -> %v, retry %v -> %v", width, status, day, currentDay, retry, currentRetry)
			}
		}
	}
}

func TestActivityHeatmapNarrowScrollKeepsWeekdaysAndReadoutAboveMonths(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-12-31", nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Unit: "activities", ReduceMotion: true})
		})
	}, testkit.WithSize(300, 260))
	weekday, ok := h.Find("一")
	if !ok || weekday.W == 0 {
		t.Fatal("weekday missing before scrolling")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	after, _ := h.Find("一")
	end, _ := h.AccessByRole(ui.RoleButton, "2025-12-31 · 0")
	readout, ok := h.AccessByRole(ui.RoleTooltip, "2025-12-31 · 0")
	month, _ := h.Find("12月")
	if after != weekday || !h.Focused("2025-12-31 · 0") || end.Bounds.W < 8 {
		t.Fatalf("native End lost the weekday reference or final cell: weekday %v -> %v, end %+v", weekday, after, end)
	}
	if !ok || month.H == 0 || readout.Bounds.Y+readout.Bounds.H > month.Y || readout.Bounds.X < 24 || readout.Bounds.X+readout.Bounds.W > 276 {
		t.Fatalf("readout covers months/grid or leaves viewport: readout %+v, month %v", readout, month)
	}
}

func TestActivityHeatmapCivilSnapshotAndAtomicRejection(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	days := []heatmap.HeatmapDay{{Date: "2024-02-28", Value: 4}, {Date: "2024-02-29", Value: 8}, {Date: "2024-03-02", Value: 2}}
	if err := st.Replace("2024-02-28", "2024-03-02", days); err != nil {
		t.Fatal(err)
	}
	summary := st.Summary()
	if summary.Total != 14 || summary.ActiveDays != 3 || summary.LongestStreak != 2 || summary.Peak.Date != "2024-02-29" {
		t.Fatalf("wrong leap-day summary: %+v", summary)
	}
	st.Selected = "2024-02-29"
	days[0].Value = 100
	if st.Summary() != summary {
		t.Fatal("input slice aliased")
	}
	for name, bad := range map[string][]heatmap.HeatmapDay{
		"negative": {{Date: "2024-02-29", Value: -1}}, "nan": {{Date: "2024-02-29", Value: math.NaN()}}, "infinity": {{Date: "2024-02-29", Value: math.Inf(1)}}, "invalid date": {{Date: "2024-02-30", Value: 1}}, "outside": {{Date: "2025-01-01", Value: 1}}, "duplicate": {{Date: "2024-02-29"}, {Date: "2024-02-29"}},
	} {
		if err := st.Replace("2024-02-28", "2024-03-02", bad); err == nil {
			t.Fatal("accepted " + name)
		}
		if st.Summary() != summary || st.Selected != "2024-02-29" {
			t.Fatal("rejection changed original data")
		}
	}
	for _, bounds := range [][2]string{{"2023-01-01", "2024-01-02"}, {"2024-03-02", "2024-02-28"}, {"bad", "2024-01-01"}} {
		if err := st.Replace(bounds[0], bounds[1], nil); err == nil {
			t.Fatal("accepted bad range")
		}
	}
	if err := st.Replace("2025-01-01", "2025-12-31", nil); err != nil {
		t.Fatal(err)
	}
	if st.Selected != "" || st.Summary().Total != 0 {
		t.Fatal("range changed original selection")
	}
}

func TestActivityHeatmapNativeDayWeekSelectionAndStatus(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2024-02-25", "2024-03-12", nil); err != nil {
		t.Fatal(err)
	}
	var selected string
	loadingSig := ui.NewSignal(false)
	disabledSig := ui.NewSignal(false)
	errSig := ui.NewSignal("")
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
			Label:        "Activity",
			ShowLegend:   true,
			LoadingFunc:  loadingSig.Get,
			DisabledFunc: disabledSig.Get,
			ErrorFunc:    errSig.Get,
			OnSelect:     func(day heatmap.HeatmapDay) { selected = day.Date },
		})
	}, testkit.WithSize(390, 300))
	h.Key(0, ui.KeyTab)
	if !h.Focused("2024-02-25 · 0") {
		t.Fatal("native group entry")
	}
	h.Key(0, ui.KeyDown)
	if !h.Focused("2024-02-26 · 0") || st.Selected != "" {
		t.Fatal("day focus changed selection")
	}
	h.Key(0, ui.KeyRight)
	if !h.Focused("2024-03-04 · 0") {
		t.Fatal("week movement")
	}
	h.Key(0, ui.KeyEnter)
	if selected != "2024-03-04" || st.Selected != selected {
		t.Fatal("keyboard original date")
	}
	h.Key(0, ui.KeyEnd)
	if !h.Focused("2024-03-12 · 0") {
		t.Fatal("native End")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2024-03-12 · 0"); !ok {
		t.Fatal("focused readout missing")
	}
	h.Key(0, ui.KeyEscape)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2024-03-12 · 0"); ok {
		t.Fatal("Escape did not dismiss readout")
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeySpace)
	if selected != "2024-02-25" {
		t.Fatal("native Home / Space")
	}
	h.Key(0, ui.KeyTab)
	if h.Focused("2024-02-26 · 0") {
		t.Fatal("days were separate tab stops")
	}
	for _, status := range []string{"loading", "failed", "disabled"} {
		loadingSig.Set(status == "loading")
		disabledSig.Set(status == "disabled")
		if status == "failed" {
			errSig.Set("Could not update")
		} else {
			errSig.Set("")
		}
		h.Frame()
		selected = ""
		if cell, ok := h.Find("2024-02-26 · 0"); ok {
			h.ClickAt(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
		} else {
			t.Fatal("missing cell while unavailable")
		}
		if selected != "" || st.Selected != "2024-02-25" {
			t.Fatalf("unavailable chart (%s) activated a day", status)
		}
	}
}

func TestActivityHeatmapPaintMotionSettlesWithoutRebuilding(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 8}})
	reducedSig := ui.NewSignal(false)
	hiddenSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Hidden(hiddenSig).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label:            "Activity",
				ReduceMotionFunc: reducedSig.Get,
			})
		})
	}, testkit.WithSize(850, 300))
	_ = h.Image()
	h.AssertBudget("wave-paint-only", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(150 * time.Millisecond)
		_ = h.Image()
	})
	mustReplace(t, &st, "2024-01-01", "2024-12-31", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: 12}})
	h.Frame()
	h.Advance(time.Second)
	h.AssertBudget("settled-idle", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(2 * time.Second)
	})
	if framePending(h) {
		t.Fatal("finite wave kept requesting frames")
	}
	reducedSig.Set(true)
	h.Frame()
	_ = h.Image()
	h.AssertBudget("reduced-motion-idle", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(time.Second)
	})
	if framePending(h) {
		t.Fatal("reduced motion kept requesting frames")
	}
	hiddenSig.Set(true)
	h.Frame()
	_ = h.Image()
	h.AssertBudget("hidden-idle", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(time.Second)
	})
	if framePending(h) {
		t.Fatal("hidden chart kept requesting frames")
	}
}

func TestActivityHeatmapLegendToggleMetadataAndSnapshotIsolation(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 12}})
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: "Activity", ShowLegend: true, Thresholds: [3]float64{3, 6, 10}})
	}, testkit.WithSize(850, 300))
	label := "突出色阶 4: > 10"
	if err := h.Click(label); err != nil {
		t.Fatal(err)
	}
	node, found := h.AccessNamed(label)
	if !found || !node.Checked {
		t.Fatal("legend is not a native pressed toggle")
	}
	if st.Summary().Total != 12 || st.Selected != "" {
		t.Fatal("legend changed authoritative data")
	}
	if err := h.Click(label); err != nil {
		t.Fatal(err)
	}
	node, found = h.AccessNamed(label)
	if !found || node.Checked {
		t.Fatal("legend did not toggle off")
	}
}

func BenchmarkActivityHeatmapYear(b *testing.B) {
	var st heatmap.ActivityHeatmapState
	mustReplace(b, &st, "2024-01-01", "2024-12-31", nil)
	h := testkit.New(b, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: "Activity", ShowLegend: true, ReduceMotion: true})
	}, testkit.WithSize(850, 300))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		h.Frame()
	}
}

func TestActivityHeatmapRangeAdoptionRetainsDateFocusAndLatestCallback(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2024-02-25", "2024-03-12", nil); err != nil {
		t.Fatal(err)
	}
	var selected heatmap.HeatmapDay
	visibleSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visibleSig, func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				ReduceMotion: true,
				OnSelect:     func(day heatmap.HeatmapDay) { selected = day },
			})
		})
	}, testkit.WithSize(850, 300))
	if err := h.Click("2024-02-29 · 0"); err != nil {
		t.Fatal(err)
	}
	// The focused civil date changes index when the range gains a prefix.
	if err := st.Replace("2024-02-20", "2024-03-12", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: 9, Label: "Leap day"}}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.Focused("Leap day") || st.Selected != "2024-02-29" {
		t.Fatal("range adoption lost retained date focus or selection")
	}
	h.Key(0, ui.KeyEnter)
	if selected.Date != "2024-02-29" || selected.Value != 9 || selected.Label != "Leap day" {
		t.Fatalf("activation used an obsolete snapshot: %+v", selected)
	}
	h.Key(0, ui.KeyRight)
	if !h.Focused("2024-03-07 · 0") {
		t.Fatal("week shortcut used an obsolete date index")
	}
	visibleSig.Set(false)
	h.Frame()
	visibleSig.Set(true)
	h.Frame()
	if st.Selected != "2024-02-29" {
		t.Fatal("remount lost host-owned selection")
	}
}

func TestActivityHeatmapNumericAndRangeBoundaries(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2024-01-01", "2024-12-31", []heatmap.HeatmapDay{
		{Date: "2024-01-01", Value: math.MaxFloat64},
	}); err != nil {
		t.Fatal(err)
	}
	st.Selected = "2024-01-01"
	before := st.Summary()
	if err := st.Replace("2024-01-01", "2024-12-31", []heatmap.HeatmapDay{
		{Date: "2024-01-01", Value: math.MaxFloat64},
		{Date: "2024-12-31", Value: math.MaxFloat64},
	}); err == nil || st.Summary() != before || st.Selected != "2024-01-01" {
		t.Fatal("overflowing total was not atomically rejected")
	}
	for _, bounds := range [][2]string{{"0000-01-01", "9999-12-31"}, {"9999-12-31", "0000-01-01"}, {"2024-01-01", "2025-01-01"}} {
		if err := st.Replace(bounds[0], bounds[1], nil); err == nil || st.Summary() != before {
			t.Fatalf("invalid range %v changed the snapshot", bounds)
		}
	}
	if err := st.Replace("2024-02-29", "2024-02-29", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: math.SmallestNonzeroFloat64}}); err != nil {
		t.Fatal(err)
	}
	if got := st.Summary(); got.Total != math.SmallestNonzeroFloat64 || got.ActiveDays != 1 || got.LongestStreak != 1 || st.Selected != "" {
		t.Fatalf("single-day boundary: %+v, selected %q", got, st.Selected)
	}
}

func TestActivityHeatmapUnavailableIsDifferentFromKnownZero(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: "Activity"})
	}, testkit.WithSize(390, 300))
	if !h.HasText("尚无活动数据") || h.HasText("0") {
		t.Fatal("unavailable data was presented as a zero total")
	}
	if err := st.Replace("2025-01-01", "2025-01-01", nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if h.HasText("尚无活动数据") {
		t.Fatal("known zero date was presented as unavailable")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "2025-01-01 · 0"); !ok {
		t.Fatal("known zero day is not readable")
	}
}

func TestActivityHeatmapReadoutFollowsLatestPointerOrKeyboard(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-31", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Outside")
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: "Activity"})
		})
	}, testkit.WithSize(640, 300))
	hover := func(date string) {
		t.Helper()
		cell, ok := h.AccessByRole(ui.RoleButton, date+" · 0")
		if !ok {
			t.Fatal("date not present")
		}
		h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
	}
	readout := func(date string) {
		t.Helper()
		tip, ok := h.AccessByRole(ui.RoleTooltip, date+" · 0")
		if !ok || tip.Bounds.W <= 0 {
			t.Fatalf("readout did not follow %s", date)
		}
	}
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	hover("2025-01-02")
	readout("2025-01-02")
	// Tab goes down outside the chart and comes up inside the date group.
	h.Key(0, ui.KeyTab)
	readout("2025-01-01")
	hover("2025-01-01")
	readout("2025-01-01")
	if err := h.Click("2025-01-01 · 0"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnd)
	readout("2025-01-31")
	hover("2025-01-02")
	readout("2025-01-02")
	h.Key(0, ui.KeyHome)
	readout("2025-01-01")
	hover("2025-01-03")
	readout("2025-01-03")
	// Home still belongs to keyboard input when focus is already at the endpoint.
	h.Key(0, ui.KeyHome)
	readout("2025-01-01")
	h.Key(0, ui.KeyEscape)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("Escape did not dismiss the keyboard readout")
	}
	if st.Selected != "2025-01-01" {
		t.Fatal("reading moved the original date selection")
	}
}

func TestActivityHeatmapWeekShortcutShowsOneFocusRingAfterPointerSelection(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-01-31", nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{ReduceMotion: true, ShowLegend: true})
		})
	}, testkit.WithSize(390, 300), testkit.WithMode(themeui.AppearanceDark))
	focusCol := h.Tokens().Get().Native.Focus
	if err := h.Click("2025-01-01 · 0"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 5, Y: 5})
	h.Key(0, ui.KeyRight)
	targetInfo, ok := h.AccessByRole(ui.RoleButton, "2025-01-08 · 0")
	target := targetInfo.Bounds
	if !ok || !h.Focused("2025-01-08 · 0") || st.Selected != "2025-01-01" {
		t.Fatal("week browsing changed selected date or lost focus")
	}
	fallback := h.Image()
	count := func(img image.Image) int {
		n := 0
		for y := int(target.Y) - 4; y < int(target.Y+target.H)+4; y++ {
			for x := int(target.X) - 4; x < int(target.X+target.W)+4; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r == uint32(focusCol.R)*257 && g == uint32(focusCol.G)*257 && b == uint32(focusCol.B)*257 {
					n++
				}
			}
		}
		return n
	}
	if count(fallback) == 0 {
		t.Fatal("week shortcut has no visible keyboard ring after a pointer click")
	}
	h.Key(0, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("2025-01-08 · 0") {
		t.Fatal("native Tab did not return to the original roving target")
	}
	native := h.Image()
	if count(native) != count(fallback) {
		t.Fatalf("native and shortcut ring differ, possibly doubled: %d vs %d", count(native), count(fallback))
	}
}

func TestActivityHeatmapKeepsFocusedDateVisibleAfterGeometryChanges(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-03-01", "2025-12-31", nil); err != nil {
		t.Fatal(err)
	}
	cellSizeSig := ui.NewSignal(float32(9))
	weekStartSig := ui.NewSignal(time.Sunday)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				CellSizeFunc:     cellSizeSig.Get,
				WeekStartsOnFunc: weekStartSig.Get,
				ReduceMotion:     true,
			})
		})
	}, testkit.WithSize(390, 450))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	for _, size := range []float32{32, 9} {
		cellSizeSig.Set(size)
		h.Frame()
		cellInfo, found := h.AccessByRole(ui.RoleButton, "2025-12-31 · 0")
		cell := cellInfo.Bounds
		if !found || !h.Focused("2025-12-31 · 0") || cell.X < 24+22 || cell.X+cell.W > 367 {
			t.Fatalf("at %g DIP focused date left the calendar viewport: %v", size, cell)
		}
		tip, found := h.AccessByRole(ui.RoleTooltip, "2025-12-31 · 0")
		if !found || tip.Bounds.X < 24+22 || tip.Bounds.X+tip.Bounds.W > 367 {
			t.Fatalf("at %g DIP focused readout left the viewport: %+v", size, tip)
		}
	}
	if err := st.Replace("2025-01-02", "2026-01-01", nil); err != nil {
		t.Fatal(err)
	}
	weekStartSig.Set(time.Monday)
	h.Frame()
	cellInfo, found := h.AccessByRole(ui.RoleButton, "2025-12-31 · 0")
	cell := cellInfo.Bounds
	if !found || !h.Focused("2025-12-31 · 0") || cell.X < 24+22 || cell.X+cell.W > 367 {
		t.Fatalf("range change moved focused date outside the viewport: %v", cell)
	}
}

func TestActivityHeatmapMonthLabelFitsAtYearBoundary(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2024-12-20", "2025-01-02", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{CellSize: 24, ReduceMotion: true})
	}, testkit.WithSize(390, 300))
	h.SetLocale("en")
	h.Frame()
	dec, hasDec := h.Find("Dec")
	jan, hasJan := h.Find("Jan")
	day, hasDay := h.Find("2025-01-01 · 0")
	if !hasDec || !hasJan || !hasDay || dec.X+dec.W > jan.X || math.Abs(float64(jan.X-day.X)) > 1 {
		t.Fatalf("unclear month labels at year boundary: Dec %v, Jan %v, Jan 1 %v", dec, jan, day)
	}
}

func TestActivityHeatmapDoesNotShowPartialMonthLabels(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-12-31", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{CellSize: 24, ReduceMotion: true})
		})
	}, testkit.WithSize(348, 450))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	if nov, ok := h.Find("11月"); ok && nov.W > 0 {
		t.Fatalf("clipped November label could be mistaken for another month: %v", nov)
	}
	if dec, ok := h.Find("12月"); !ok || dec.W == 0 {
		t.Fatal("December label missing")
	}
}

func TestActivityHeatmapRangeShiftStartsFromSameDatesColor(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	days := []heatmap.HeatmapDay{{Date: "2025-03-19", Value: 100}}
	if err := st.Replace("2025-03-12", "2025-03-31", days); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Color: s.Hex("#ff5533"), CellSize: 24})
	}, testkit.WithSize(390, 330))
	fill := func(label string) [4]uint32 {
		t.Helper()
		cell, ok := h.Find(label)
		if !ok || cell.W == 0 {
			t.Fatalf("missing visible cell %s", label)
		}
		r, g, b, a := h.Image().At(int(cell.X+cell.W/2), int(cell.Y+cell.H/2)).RGBA()
		return [4]uint32{r, g, b, a}
	}
	h.Advance(time.Second)
	active, quiet := fill("2025-03-19 · 100"), fill("2025-03-12 · 0")
	// The seven civil days between the starts cross the spring DST change.
	if err := st.Replace("2025-03-05", "2025-03-31", days); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := fill("2025-03-19 · 100"); got != active {
		t.Fatalf("retained date started from a different cell's color: got %v, want %v", got, active)
	}
	if got := fill("2025-03-12 · 0"); got != quiet {
		t.Fatalf("quiet date briefly acquired another date's activity: got %v, want %v", got, quiet)
	}
}

func TestActivityHeatmapInstancesAndHiddenActiveWave(t *testing.T) {
	var first, second heatmap.ActivityHeatmapState
	for _, st := range []*heatmap.ActivityHeatmapState{&first, &second} {
		if err := st.Replace("2025-01-01", "2025-01-15", nil); err != nil {
			t.Fatal(err)
		}
	}
	hiddenSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Hidden(hiddenSig).Children(func() {
			heatmap.ActivityHeatmap(&first, heatmap.ActivityHeatmapOptions{ShowLegend: true})
		})
		heatmap.ActivityHeatmap(&second, heatmap.ActivityHeatmapOptions{ShowLegend: true, ReduceMotion: true})
	}, testkit.WithSize(390, 540))
	if !framePending(h) {
		t.Fatal("visible chart did not schedule its initial wave")
	}
	hiddenSig.Set(true)
	h.Frame()
	_ = h.Image()
	if framePending(h) {
		t.Fatal("hidden chart scheduled another frame during its initial wave")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	if first.Selected != "" || second.Selected != "2025-01-01" {
		t.Fatalf("date activation crossed instances: %q, %q", first.Selected, second.Selected)
	}
	hiddenSig.Set(false)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := first.Replace("2025-01-01", "2025-01-15", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 8}}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.AssertBudget("reduced-remount-idle", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(100 * time.Millisecond)
	})
	if framePending(h) {
		t.Fatal("system reduced motion scheduled frames on remount")
	}
	if first.Selected != "" || second.Selected != "2025-01-01" {
		t.Fatal("remount changed host selection")
	}
}

func TestActivityHeatmapWindowHideDismissesKeyboardReadout(t *testing.T) {
	var state heatmap.ActivityHeatmapState
	if err := state.Replace("2024-02-29", "2024-03-10", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&state, heatmap.ActivityHeatmapOptions{ReduceMotion: true})
	}, testkit.WithSize(390, 250))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyEnter)
	const day = "2024-03-10 · 0"
	if _, ok := h.AccessByRole(ui.RoleTooltip, day); !ok || state.Selected != "2024-03-10" {
		t.Fatal("test did not open the keyboard readout")
	}
	h.SetWindowHidden(true)
	h.SetWindowHidden(false)
	if _, ok := h.AccessByRole(ui.RoleTooltip, day); ok {
		t.Fatal("window show reopened the previous tooltip")
	}
	if state.Selected != "2024-03-10" {
		t.Fatal("hiding the readout changed the host's selected date")
	}
	h.Key(0, ui.KeyUp)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2024-03-09 · 0"); !ok {
		t.Fatal("keyboard browsing did not regain the readout")
	}
}

func TestActivityHeatmapOLEDZeroLevelCellsAndLegendVisible(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", highContrast), func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			if err := st.Replace("2025-01-01", "2025-01-21", []heatmap.HeatmapDay{
				{Date: "2025-01-02", Value: 8},
				{Date: "2025-01-03", Value: 16},
			}); err != nil {
				t.Fatal(err)
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
						Unit:         "events",
						ShowLegend:   true,
						ReduceMotion: true,
					})
				})
			}, testkit.WithSize(480, 260), testkit.WithAppearanceOptions(themeui.AppearanceOptions{
				Mode:         themeui.AppearanceBlack,
				HighContrast: highContrast,
			}))
			tok := h.Tokens().Get()
			h.SetLocale("en")
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.Frame()

			zeroCell, ok := h.Find("2025-01-01 · 0")
			if !ok || zeroCell.W <= 0 || zeroCell.H <= 0 {
				t.Fatalf("missing zero-level cell: %+v", zeroCell)
			}
			zeroLegend, ok := h.AccessByRole(ui.RoleToggleButton, "Highlight level 0: 0")
			if !ok || zeroLegend.Bounds.W <= 0 {
				t.Fatalf("missing level-0 legend swatch: %+v", zeroLegend)
			}
			img := h.Image()
			hasVisibleOutline := func(b ui.Rect) bool {
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					for x := int(b.X); x < int(b.X+b.W); x++ {
						px := img.RGBAAt(x, y)
						if px.R >= tok.Border.Hairline.R-4 && px.G >= tok.Border.Hairline.G-4 && px.B >= tok.Border.Hairline.B-4 && (px.R > 0 || px.G > 0 || px.B > 0) {
							return true
						}
					}
				}
				return false
			}
			if !hasVisibleOutline(zeroCell) {
				t.Fatalf("OLED zero-level heatmap cell %+v is invisible without hover", zeroCell)
			}
			if !hasVisibleOutline(zeroLegend.Bounds) {
				t.Fatalf("OLED level-0 legend swatch %+v is invisible without hover", zeroLegend.Bounds)
			}
		})
	}
}

func TestActivityHeatmapLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-01-14", []heatmap.HeatmapDay{
		{Date: "2025-01-02", Value: 6},
		{Date: "2025-01-05", Value: 18},
	})
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label:        "Activity",
				Unit:         "events",
				ShowLegend:   true,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(480, 260), testkit.WithAppearanceOptions(themeui.AppearanceOptions{Mode: themeui.AppearanceLight}))

	lightPix := bytes.Clone(h.Image().Pix)
	h.SetAppearanceOptions(themeui.AppearanceOptions{Mode: themeui.AppearanceDark})
	h.Frame()
	darkPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(lightPix, darkPix) {
		t.Fatal("live Light -> Dark switch did not update heatmap pixels")
	}
	h.SetAppearanceOptions(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack})
	h.Frame()
	blackPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(darkPix, blackPix) {
		t.Fatal("live Dark -> Black OLED switch did not update heatmap pixels")
	}
	h.SetAppearanceOptions(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack, HighContrast: true})
	h.Frame()
	if framePending(h) {
		t.Fatal("settled reduced-motion heatmap requested frames after HighContrast switch")
	}

	// Dynamic ui.Themed(signal) subtree override.
	t.Run("dynamic-themed-subtree", func(t *testing.T) {
		darkNative := themeui.Theme(true)
		lightNative := themeui.Theme(false)
		thSig := ui.NewSignal(lightNative)
		sub := testkit.New(t, func() {
			ui.Themed(thSig).Style(s.Size(s.Fill)).Children(func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
						Label:        "Subtree",
						ShowLegend:   true,
						ReduceMotion: true,
					})
				})
			})
		}, testkit.WithSize(480, 260), testkit.WithMode(themeui.AppearanceLight))
		before := bytes.Clone(sub.Image().Pix)
		thSig.Set(darkNative)
		sub.Frame()
		sub.Frame()
		after := sub.Image().Pix
		if bytes.Equal(before, after) {
			t.Fatal("dynamic ui.Themed(signal) did not update heatmap appearance")
		}
	})
}

func TestActivityHeatmapConstantFuncClosuresZeroStaticEffectsAndOffscreenZeroIdle(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-01", "2025-01-21", []heatmap.HeatmapDay{
		{Date: "2025-01-02", Value: 10},
	})
	// Constant-returning *Func closures must never trip StaticEffects.
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
			LabelFunc:        func() string { return "Activity" },
			UnitFunc:         func() string { return "runs" },
			ColorFunc:        func() s.Color { return s.Palette.Accent },
			ThresholdsFunc:   func() [3]float64 { return [3]float64{2, 4, 8} },
			CellSizeFunc:     func() float32 { return 12 },
			WeekStartsOnFunc: func() time.Weekday { return time.Monday },
			ShowLegendFunc:   func() bool { return true },
			ReduceMotionFunc: func() bool { return true },
			DisabledFunc:     func() bool { return false },
			LoadingFunc:      func() bool { return false },
			ErrorFunc:        func() string { return "" },
			StateFunc:        func() *heatmap.ActivityHeatmapState { return &st },
		})
	}, testkit.WithSize(520, 260))
	h.Frame()
	if framePending(h) {
		t.Fatal("reduced-motion constant-closure heatmap requested frames")
	}
	if peakCell, ok := h.AccessByRole(ui.RoleButton, "2025-01-02 · 10"); ok {
		px := h.Image().RGBAAt(int(peakCell.Bounds.X+peakCell.Bounds.W/2), int(peakCell.Bounds.Y+peakCell.Bounds.H/2))
		want := h.Tokens().Get().Native.Resolve(s.Palette.Accent)
		if px.R != want.R || px.G != want.G || px.B != want.B {
			t.Fatalf("symbolic s.Palette.Accent painted %v, want %v", px, want)
		}
	} else {
		t.Fatal("missing peak cell for symbolic palette color check")
	}

	// Initially offscreen heatmap inside a tall ScrollView must produce zero idle frames.
	t.Run("initially-offscreen-zero-idle", func(t *testing.T) {
		var offSt heatmap.ActivityHeatmapState
		mustReplace(t, &offSt, "2025-01-01", "2025-01-21", []heatmap.HeatmapDay{{Date: "2025-01-03", Value: 9}})
		off := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(900))
					heatmap.ActivityHeatmap(&offSt, heatmap.ActivityHeatmapOptions{Label: "Offscreen"})
				})
			})
		}, testkit.WithSize(480, 260))
		off.Frame()
		if framePending(off) {
			t.Fatal("offscreen heatmap requested frames before scrolling into view")
		}
		off.AssertBudget("offscreen-idle", testkit.Budget{
			Made:     testkit.AtMost(0),
			Measured: testkit.AtMost(0),
		}, func() {
			off.Advance(500 * time.Millisecond)
		})
		if framePending(off) {
			t.Fatal("offscreen heatmap woke frames while idle")
		}
	})
}
