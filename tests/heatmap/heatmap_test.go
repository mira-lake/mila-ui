package heatmap_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"math"
	"strings"
	"testing"
	"time"
)

func TestActivityHeatmapLargeCellsRetainSelectionAndScroll(t *testing.T) {
	for _, width := range []int{390, 1660} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var s heatmap.ActivityHeatmapState
			if err := s.Replace("2025-01-01", "2025-12-31", nil); err != nil {
				t.Fatal(err)
			}
			o := heatmap.ActivityHeatmapOptions{ReduceMotion: true, ShowLegend: true}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(24).Children(func() { heatmap.ActivityHeatmap(c, &s, o) })
			}, width, 450)
			if err := tt.Click("2025-01-01 · 0"); err != nil {
				t.Fatal(err)
			}
			weekday, _ := tt.Find("一")
			for _, size := range []float32{24, 16, 9, 32} {
				o.CellSize = size
				tt.Frame()
				first, _ := tt.Find("2025-01-01 · 0")
				if math.Abs(float64(first.W-size)) > .01 || math.Abs(float64(first.H-size)) > .01 || s.Selected != "2025-01-01" {
					t.Fatalf("size %g lost geometry or selection: %+v, %s", size, first, s.Selected)
				}
				monday, _ := tt.Find("一")
				day, _ := tt.Find("2025-01-06 · 0")
				if math.Abs(float64(monday.Y+monday.H/2-day.Y-day.H/2)) > 1 {
					t.Fatalf("weekday no longer centered: %v, %v", monday, day)
				}
			}
			o.CellSize = 24
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			last, _ := tt.Find("2025-12-31 · 0")
			readout, ok := tt.AccessByRole(ui.RoleTooltip, "2025-12-31 · 0")
			month, _ := tt.Find("12月")
			after, _ := tt.Find("一")
			if last.X < 24 || last.X+last.W > float32(width)-24+1 || after.X != weekday.X {
				t.Fatalf("final day or fixed weekday escaped viewport: %v, %v", last, after)
			}
			if !ok || readout.Bounds.Y+readout.Bounds.H > month.Y || readout.Bounds.X < 24 || readout.Bounds.X+readout.Bounds.W > float32(width)-24+1 {
				t.Fatalf("large-cell readout left its reserved area: %+v, %v", readout, month)
			}
			tt.Key(0, ui.KeyEnter)
			if s.Selected != "2025-12-31" {
				t.Fatal("large-cell keyboard selection failed")
			}
		})
	}
}

func TestActivityHeatmapRetainedSnapshotStatusKeepsControlsStill(t *testing.T) {
	for _, width := range []int{300, 850} {
		var s heatmap.ActivityHeatmapState
		s.Replace("2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 23456}})
		o := heatmap.ActivityHeatmapOptions{Unit: "tokens · 2025", ShowLegend: true, ReduceMotion: true}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Children(func() {
				heatmap.ActivityHeatmap(c, &s, o)
				ui.Button(c, "Retry")
			})
		}, width, 300)
		day, _ := tt.Find("2025-01-01 · 23456")
		retry, _ := tt.Find("Retry")
		for _, status := range []string{"loading", "failed", "loaded"} {
			o.Loading, o.Error = status == "loading", ""
			if status == "failed" {
				o.Error = strings.Repeat("Could not refresh this snapshot. ", 4)
			}
			tt.Frame()
			currentDay, _ := tt.Find("2025-01-01 · 23456")
			currentRetry, _ := tt.Find("Retry")
			if day.Y != currentDay.Y || retry != currentRetry {
				t.Fatalf("width %d, %s moved grid or controls: day %v -> %v, retry %v -> %v", width, status, day, currentDay, retry, currentRetry)
			}
		}
	}
}

func TestActivityHeatmapNarrowScrollKeepsWeekdaysAndReadoutAboveMonths(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	s.Replace("2025-01-01", "2025-12-31", nil)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Unit: "activities", ReduceMotion: true})
		})
	}, 300, 260)
	weekday, ok := tt.Find("一")
	if !ok || weekday.W == 0 {
		t.Fatal("weekday missing before scrolling")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	after, _ := tt.Find("一")
	end, _ := tt.AccessByRole(ui.RoleButton, "2025-12-31 · 0")
	readout, ok := tt.AccessByRole(ui.RoleTooltip, "2025-12-31 · 0")
	month, _ := tt.Find("12月")
	if after != weekday || !tt.Focused("2025-12-31 · 0") || end.Bounds.W < 8 {
		t.Fatalf("native End lost the weekday reference or final cell: weekday %v -> %v, end %+v", weekday, after, end)
	}
	if !ok || month.H == 0 || readout.Bounds.Y+readout.Bounds.H > month.Y || readout.Bounds.X < 24 || readout.Bounds.X+readout.Bounds.W > 276 {
		t.Fatalf("readout covers months/grid or leaves viewport: readout %+v, month %v", readout, month)
	}
}

func TestActivityHeatmapCivilSnapshotAndAtomicRejection(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	days := []heatmap.HeatmapDay{{Date: "2024-02-28", Value: 4}, {Date: "2024-02-29", Value: 8}, {Date: "2024-03-02", Value: 2}}
	if err := s.Replace("2024-02-28", "2024-03-02", days); err != nil {
		t.Fatal(err)
	}
	summary := s.Summary()
	if summary.Total != 14 || summary.ActiveDays != 3 || summary.LongestStreak != 2 || summary.Peak.Date != "2024-02-29" {
		t.Fatalf("wrong leap-day summary: %+v", summary)
	}
	s.Selected = "2024-02-29"
	days[0].Value = 100
	if s.Summary() != summary {
		t.Fatal("input slice aliased")
	}
	for name, bad := range map[string][]heatmap.HeatmapDay{
		"negative": {{Date: "2024-02-29", Value: -1}}, "nan": {{Date: "2024-02-29", Value: math.NaN()}}, "infinity": {{Date: "2024-02-29", Value: math.Inf(1)}}, "invalid date": {{Date: "2024-02-30", Value: 1}}, "outside": {{Date: "2025-01-01", Value: 1}}, "duplicate": {{Date: "2024-02-29"}, {Date: "2024-02-29"}},
	} {
		if err := s.Replace("2024-02-28", "2024-03-02", bad); err == nil {
			t.Fatal("accepted " + name)
		}
		if s.Summary() != summary || s.Selected != "2024-02-29" {
			t.Fatal("rejection changed original data")
		}
	}
	for _, bounds := range [][2]string{{"2023-01-01", "2024-01-02"}, {"2024-03-02", "2024-02-28"}, {"bad", "2024-01-01"}} {
		if err := s.Replace(bounds[0], bounds[1], nil); err == nil {
			t.Fatal("accepted bad range")
		}
	}
	if err := s.Replace("2025-01-01", "2025-12-31", nil); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "" || s.Summary().Total != 0 {
		t.Fatal("range changed original selection")
	}
}

func TestActivityHeatmapNativeDayWeekSelectionAndStatus(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2024-02-25", "2024-03-12", nil); err != nil {
		t.Fatal(err)
	}
	var selected string
	options := heatmap.ActivityHeatmapOptions{Label: "Activity", ShowLegend: true, OnSelect: func(day heatmap.HeatmapDay) { selected = day.Date }}
	tt := ui.NewTester(func(c *ui.Context) { heatmap.ActivityHeatmap(c, &s, options) }, 390, 300)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("2024-02-25 · 0") {
		t.Fatal("native group entry")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("2024-02-26 · 0") || s.Selected != "" {
		t.Fatal("day focus changed selection")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("2024-03-04 · 0") {
		t.Fatal("week movement")
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "2024-03-04" || s.Selected != selected {
		t.Fatal("keyboard original date")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("2024-03-12 · 0") {
		t.Fatal("native End")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2024-03-12 · 0"); !ok {
		t.Fatal("focused readout missing")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2024-03-12 · 0"); ok {
		t.Fatal("Escape did not dismiss readout")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if selected != "2024-02-25" {
		t.Fatal("native Home / Space")
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("2024-02-26 · 0") {
		t.Fatal("days were separate tab stops")
	}
	for _, status := range []string{"loading", "failed", "disabled"} {
		options.Loading, options.Disabled, options.Error = status == "loading", status == "disabled", ""
		if status == "failed" {
			options.Error = "Could not update"
		}
		tt.Frame()
		selected = ""
		if err := tt.Click("2024-02-26 · 0"); err != nil {
			t.Fatal(err)
		}
		if selected != "" || s.Selected != "2024-02-25" {
			t.Fatal("unavailable chart activated a day")
		}
	}
}

func TestActivityHeatmapPaintMotionSettlesWithoutRebuilding(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	s.Replace("2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 8}})
	builds := 0
	reduced, hidden := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Hidden(hidden).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ReduceMotion: reduced})
		})
	}, 850, 300)
	_ = tt.Image()
	before := builds
	tt.Advance(150 * time.Millisecond)
	_ = tt.Image()
	if builds != before {
		t.Fatal("painting rebuilt the view")
	}
	s.Replace("2024-01-01", "2024-12-31", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: 12}})
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("finite wave kept rebuilding")
	}
	reduced = true
	tt.Frame()
	_ = tt.Image()
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("reduced motion kept rebuilding")
	}
	hidden = true
	tt.Frame()
	_ = tt.Image()
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden chart kept rebuilding")
	}
}

func TestActivityHeatmapLegendToggleMetadataAndSnapshotIsolation(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	s.Replace("2025-01-01", "2025-12-31", []heatmap.HeatmapDay{{Date: "2025-01-01", Value: 12}})
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ShowLegend: true, Thresholds: [3]float64{3, 6, 10}})
	}, 850, 300)
	label := "突出色阶 4: > 10"
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	node, found := tt.Access(label)
	if !found || !node.Checked {
		t.Fatal("legend is not a native pressed toggle")
	}
	if s.Summary().Total != 12 || s.Selected != "" {
		t.Fatal("legend changed authoritative data")
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	node, found = tt.Access(label)
	if !found || node.Checked {
		t.Fatal("legend did not toggle off")
	}
}

func BenchmarkActivityHeatmapYear(b *testing.B) {
	var s heatmap.ActivityHeatmapState
	s.Replace("2024-01-01", "2024-12-31", nil)
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ShowLegend: true, ReduceMotion: true})
	}, 850, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestActivityHeatmapRangeAdoptionRetainsDateFocusAndLatestCallback(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2024-02-25", "2024-03-12", nil); err != nil {
		t.Fatal(err)
	}
	var selected heatmap.HeatmapDay
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		if visible {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
				ReduceMotion: true,
				OnSelect:     func(day heatmap.HeatmapDay) { selected = day },
			})
		}
	}, 850, 300)
	if err := tt.Click("2024-02-29 · 0"); err != nil {
		t.Fatal(err)
	}
	// The focused civil date changes index when the range gains a prefix.
	if err := s.Replace("2024-02-20", "2024-03-12", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: 9, Label: "Leap day"}}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Leap day") || s.Selected != "2024-02-29" {
		t.Fatal("range adoption lost retained date focus or selection")
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Date != "2024-02-29" || selected.Value != 9 || selected.Label != "Leap day" {
		t.Fatalf("activation used an obsolete snapshot: %+v", selected)
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("2024-03-07 · 0") {
		t.Fatal("week shortcut used an obsolete date index")
	}
	visible = false
	tt.Frame()
	visible = true
	tt.Frame()
	if s.Selected != "2024-02-29" {
		t.Fatal("remount lost host-owned selection")
	}
}

func TestActivityHeatmapNumericAndRangeBoundaries(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2024-01-01", "2024-12-31", []heatmap.HeatmapDay{
		{Date: "2024-01-01", Value: math.MaxFloat64},
	}); err != nil {
		t.Fatal(err)
	}
	s.Selected = "2024-01-01"
	before := s.Summary()
	if err := s.Replace("2024-01-01", "2024-12-31", []heatmap.HeatmapDay{
		{Date: "2024-01-01", Value: math.MaxFloat64},
		{Date: "2024-12-31", Value: math.MaxFloat64},
	}); err == nil || s.Summary() != before || s.Selected != "2024-01-01" {
		t.Fatal("overflowing total was not atomically rejected")
	}
	for _, bounds := range [][2]string{{"0000-01-01", "9999-12-31"}, {"9999-12-31", "0000-01-01"}, {"2024-01-01", "2025-01-01"}} {
		if err := s.Replace(bounds[0], bounds[1], nil); err == nil || s.Summary() != before {
			t.Fatalf("invalid range %v changed the snapshot", bounds)
		}
	}
	if err := s.Replace("2024-02-29", "2024-02-29", []heatmap.HeatmapDay{{Date: "2024-02-29", Value: math.SmallestNonzeroFloat64}}); err != nil {
		t.Fatal(err)
	}
	if got := s.Summary(); got.Total != math.SmallestNonzeroFloat64 || got.ActiveDays != 1 || got.LongestStreak != 1 || s.Selected != "" {
		t.Fatalf("single-day boundary: %+v, selected %q", got, s.Selected)
	}
}

func TestActivityHeatmapUnavailableIsDifferentFromKnownZero(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	tt := ui.NewTester(func(c *ui.Context) { heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity"}) }, 390, 300)
	if !tt.HasText("尚无活动数据") || tt.HasText("0") {
		t.Fatal("unavailable data was presented as a zero total")
	}
	if err := s.Replace("2025-01-01", "2025-01-01", nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("尚无活动数据") {
		t.Fatal("known zero date was presented as unavailable")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "2025-01-01 · 0"); !ok {
		t.Fatal("known zero day is not readable")
	}
}

func TestActivityHeatmapReadoutFollowsLatestPointerOrKeyboard(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-01-31", nil); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			ui.Button(c, "Outside")
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity"})
		})
	}, 640, 300)
	hover := func(date string) {
		t.Helper()
		cell, ok := tt.AccessByRole(ui.RoleButton, date+" · 0")
		if !ok {
			t.Fatal("date not present")
		}
		tt.Move(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
	}
	readout := func(date string) {
		t.Helper()
		tip, ok := tt.AccessByRole(ui.RoleTooltip, date+" · 0")
		if !ok || tip.Bounds.W <= 0 {
			t.Fatalf("readout did not follow %s", date)
		}
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	hover("2025-01-02")
	readout("2025-01-02")
	// Tab goes down outside the chart and comes up inside the date group.
	tt.Key(0, ui.KeyTab)
	readout("2025-01-01")
	hover("2025-01-01")
	readout("2025-01-01")
	if err := tt.Click("2025-01-01 · 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	readout("2025-01-31")
	hover("2025-01-02")
	readout("2025-01-02")
	tt.Key(0, ui.KeyHome)
	readout("2025-01-01")
	hover("2025-01-03")
	readout("2025-01-03")
	// Home still belongs to keyboard input when focus is already at the endpoint.
	tt.Key(0, ui.KeyHome)
	readout("2025-01-01")
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("Escape did not dismiss the keyboard readout")
	}
	if s.Selected != "2025-01-01" {
		t.Fatal("reading moved the original date selection")
	}
}

func TestActivityHeatmapWeekShortcutShowsOneFocusRingAfterPointerSelection(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	s.Replace("2025-01-01", "2025-01-31", nil)
	theme := themeui.Theme(true)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme)
		ui.Column(c).Fill().Padding(24).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{ReduceMotion: true, ShowLegend: true})
		})
	}, 390, 300)
	if err := tt.Click("2025-01-01 · 0"); err != nil {
		t.Fatal(err)
	}
	tt.Move(5, 5)
	tt.Key(0, ui.KeyRight)
	target, ok := tt.Find("2025-01-08 · 0")
	if !ok || !tt.Focused("2025-01-08 · 0") || s.Selected != "2025-01-01" {
		t.Fatal("week browsing changed selected date or lost focus")
	}
	fallback := tt.Image()
	count := func(img image.Image) int {
		n := 0
		for y := int(target.Y) - 4; y < int(target.Y+target.H)+4; y++ {
			for x := int(target.X) - 4; x < int(target.X+target.W)+4; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r == uint32(theme.Focus.R)*257 && g == uint32(theme.Focus.G)*257 && b == uint32(theme.Focus.B)*257 {
					n++
				}
			}
		}
		return n
	}
	if count(fallback) == 0 {
		t.Fatal("week shortcut has no visible keyboard ring after a pointer click")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("2025-01-08 · 0") {
		t.Fatal("native Tab did not return to the original roving target")
	}
	native := tt.Image()
	if count(native) != count(fallback) {
		t.Fatalf("native and shortcut ring differ, possibly doubled: %d vs %d", count(native), count(fallback))
	}
}
