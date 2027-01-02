package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func testAppearances() []struct {
	name string
	mode theme.AppearanceMode
} {
	return []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
}

func multiSeriesBarData(withTargets bool) chart.BarChartSnapshot {
	snap := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "a", Label: "Mon"},
			{ID: "b", Label: "Tue"},
			{ID: "c", Label: "Wed"},
			{ID: "d", Label: "Thu"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s1", Label: "Alpha", Values: []float64{24, 38, 18, 42}},
			{ID: "s2", Label: "Beta", Values: []float64{16, 22, 28, 19}},
		},
	}
	if withTargets {
		snap.Targets = []chart.BarChartTarget{
			{CategoryID: "a", Label: "Goal", Value: 30},
			{CategoryID: "b", Label: "Goal", Value: 45},
		}
	}
	return snap
}

func multiSeriesLineData() chart.LineChartSnapshot {
	return chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "p1", Label: "10:00", X: 0},
			{ID: "p2", Label: "10:05", X: 5},
			{ID: "p3", Label: "10:10", X: 10},
			{ID: "p4", Label: "10:15", X: 15},
		},
		Series: []chart.LineChartSeries{
			{ID: "s1", Label: "Alpha", Values: []float64{20, 45, 32, 60}},
			{ID: "s2", Label: "Beta", Values: []float64{15, 25, 40, 35}},
		},
	}
}

func multiItemPieData() chart.PieChartSnapshot {
	return chart.PieChartSnapshot{
		Items: []chart.PieChartItem{
			{ID: "a", Label: "Alpha", Value: 40},
			{ID: "b", Label: "Beta", Value: 35},
			{ID: "c", Label: "Gamma", Value: 25},
		},
	}
}

func allHiddenCopy(locale string) string {
	if locale == "en" {
		return "All series are hidden. Use the legend to restore them."
	}
	return "所有序列已隐藏，可点图例恢复。"
}

func emptyDataCopy(locale string) string {
	if locale == "en" {
		return "No observations yet"
	}
	return "暂无观测数据"
}

func measureBelowAndLegend(t *testing.T, tt *ui.Tester, legendName string) (belowY, legendY float32) {
	t.Helper()
	below, ok := tt.Find("Following sibling")
	if !ok {
		t.Fatalf("missing sibling below chart: %v", tt.Texts())
	}
	if legendName != "" {
		lg, found := tt.AccessByRole(ui.RoleToggleButton, legendName)
		if !found {
			t.Fatalf("missing legend toggle %q: %v", legendName, tt.Texts())
		}
		legendY = lg.Bounds.Y
	}
	return below.Y, legendY
}

func assertStableY(t *testing.T, ctx string, baseBelow, curBelow, baseLegend, curLegend float32) {
	t.Helper()
	if math.Abs(float64(curBelow-baseBelow)) > 0.05 {
		t.Errorf("%s: sibling below shifted from %.2f to %.2f (delta=%+.2f)", ctx, baseBelow, curBelow, curBelow-baseBelow)
	}
	if math.Abs(float64(curLegend-baseLegend)) > 0.05 {
		t.Errorf("%s: legend shifted from %.2f to %.2f (delta=%+.2f)", ctx, baseLegend, curLegend, curLegend-baseLegend)
	}
}

func TestBarChartHiddenSeriesHeightStabilityAndClearance(t *testing.T) {
	widths := []float32{640, 360, 320, 280}
	locales := []string{"zh-Hans", "en"}

	for _, tc := range []struct {
		name       string
		hideHelp   bool
		targets    bool
		horizontal bool
	}{
		{"hideHelp_targets", true, true, false},
		{"hideHelp_targets_horiz", true, true, true},
		{"hideHelp_noTargets", true, false, false},
		{"hideHelp_noTargets_horiz", true, false, true},
		{"showHelp_noTargets", false, false, false},
		{"showHelp_targets", false, true, false},
		{"showHelp_noTargets_horiz", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, locale := range locales {
				for _, w := range widths {
					for _, appMode := range testAppearances() {
						if appMode.mode != theme.AppearanceLight && (w != 320 || locale != "zh-Hans") {
							continue
						}
						var s chart.BarChartState
						if err := s.Replace(multiSeriesBarData(tc.targets)); err != nil {
							t.Fatal(err)
						}
						tt := newReducedPlotTester(t, func() {
							theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appMode.mode, ReduceMotion: true}))
							// Center vertically to verify both the legend above and sibling below stay stationary.
							ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.Center), style.MinWidth(0)).Children(func() {
								chart.BarChart(&s, chart.BarChartOptions{
									Label:      prop.Str("Usage"),
									HideHelp:   tc.hideHelp,
									Horizontal: tc.horizontal,
									Height:     200,
								})
								ui.Text("Following sibling")
							})
						}, w, 700)
						tt.SetLocale(locale)
						tt.Frame()
						tt.Frame()

						ctx := fmt.Sprintf("%s/%s/w=%.0f/%s", tc.name, locale, w, appMode.name)
						yAll, lAll := measureBelowAndLegend(t, tt, "Alpha")

						s.SetSeriesVisible("s1", false)
						tt.Frame()
						yPart, lPart := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" partial-hide", yAll, yPart, lAll, lPart)

						s.SetSeriesVisible("s2", false)
						tt.Frame()
						yHidden, lHidden := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" all-hidden", yAll, yHidden, lAll, lHidden)

						notice, ok := tt.Find(allHiddenCopy(locale))
						if !ok || notice.W <= 0 || notice.H <= 0 {
							t.Fatalf("%s: missing all-hidden notice: %v", ctx, tt.Texts())
						}
						if tc.hideHelp {
							plot, found := tt.AccessByRole(ui.RoleGroup, "Usage")
							if !found {
								t.Fatalf("%s: missing plot group", ctx)
							}
							r := plot.Bounds
							if notice.X < r.X-0.5 || notice.X+notice.W > r.X+r.W+0.5 || notice.Y < r.Y-0.5 || notice.Y+notice.H > r.Y+r.H+0.5 {
								t.Errorf("%s: inside-plot notice %+v extends outside plot %+v", ctx, notice, r)
							}
							if tc.targets {
								for _, targetName := range []string{"Goal: 30", "Goal: 45"} {
									if tm, exists := tt.AccessNamed(targetName); exists && !notice.Intersect(tm.Bounds).Empty() {
										t.Errorf("%s: notice %+v overlaps target %q %+v", ctx, notice, targetName, tm.Bounds)
									}
								}
							}
						}

						s.SetSeriesVisible("s1", true)
						s.SetSeriesVisible("s2", true)
						tt.Frame()
						yRestored, lRestored := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" restored", yAll, yRestored, lAll, lRestored)

						// Normal empty data remains distinct from all-hidden.
						if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						if !tt.HasText(emptyDataCopy(locale)) || tt.HasText(allHiddenCopy(locale)) {
							t.Errorf("%s: empty data conflated with all-hidden: %v", ctx, tt.Texts())
						}
					}
				}
			}
		})
	}
}

func TestBarChartNarrowDockedReadoutAllHiddenClearsTargetsAndAxis(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, w := range []float32{280, 320, 360} {
			var s chart.BarChartState
			snap := multiSeriesBarData(true)
			snap.Series[0].Label = "Long primary throughput series"
			snap.Series[1].Label = "Long secondary throughput series"
			if err := s.Replace(snap); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					chart.BarChart(&s, chart.BarChartOptions{
						Label:    prop.Str("Usage"),
						HideHelp: true,
						Height:   180,
					})
					ui.Text("Following sibling")
				})
			}, w, 700)
			tt.SetLocale(locale)
			tt.Frame()
			tt.Frame()

			yRest, _ := measureBelowAndLegend(t, tt, snap.Series[0].Label)
			s.SetSeriesVisible("s1", false)
			s.SetSeriesVisible("s2", false)
			tt.Frame()
			yHidden, _ := measureBelowAndLegend(t, tt, snap.Series[0].Label)
			if math.Abs(float64(yHidden-yRest)) > 0.05 {
				t.Errorf("%s w=%.0f: all-hidden shifted sibling from %.2f to %.2f", locale, w, yRest, yHidden)
			}
			// Inspecting a category with a target still displays the target readout without swallowing it.
			s.Inspect("a")
			tt.Frame()
			if !hasReadoutPair(tt, "Goal", "30") {
				t.Errorf("%s w=%.0f: inspecting target category lost target readout: %v", locale, w, tt.Texts())
			}
			plot, _ := tt.AccessByRole(ui.RoleGroup, "Usage")
			notice, ok := tt.Find(allHiddenCopy(locale))
			if !ok {
				t.Fatalf("%s w=%.0f: missing hidden notice", locale, w)
			}
			if notice.Y+notice.H > plot.Bounds.Y+plot.Bounds.H-4 {
				t.Errorf("%s w=%.0f: notice %+v sits too close to bottom axis of plot %+v", locale, w, notice, plot.Bounds)
			}
			for _, targetName := range []string{"Goal: 30", "Goal: 45"} {
				if tm, exists := tt.AccessNamed(targetName); exists && !notice.Intersect(tm.Bounds).Empty() {
					t.Errorf("%s w=%.0f: notice %+v overlaps target %q %+v", locale, w, notice, targetName, tm.Bounds)
				}
			}
		}
	}
}

func TestTrendChartsHiddenSeriesAndFocusHeightStability(t *testing.T) {
	widths := []float32{640, 360, 320, 280}
	locales := []string{"zh-Hans", "en"}

	for _, tc := range []struct {
		name       string
		area       bool
		mode       chart.AreaChartMode
		thresholds []chart.LineChartThreshold
		focusPlot  bool
	}{
		{"line_default", false, 0, nil, false},
		{"line_focused", false, 0, nil, true},
		{"line_thresholds", false, 0, []chart.LineChartThreshold{{Label: "Target", Value: 50}}, false},
		{"line_wide_thresholds", false, 0, []chart.LineChartThreshold{{Label: "Service Level Target Upper Limit", Value: 50}, {Label: "Secondary Budget Warning Threshold", Value: 30}}, false},
		{"area_overlay", true, chart.AreaOverlay, nil, false},
		{"area_stacked", true, chart.AreaStacked, nil, false},
		{"area_normalized", true, chart.AreaNormalized, nil, false},
		{"area_normalized_focused", true, chart.AreaNormalized, nil, true},
		{"area_stacked_thresholds", true, chart.AreaStacked, []chart.LineChartThreshold{{Label: "Cap", Value: 70}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, locale := range locales {
				for _, w := range widths {
					for _, appMode := range testAppearances() {
						if appMode.mode != theme.AppearanceLight && (w != 320 || locale != "zh-Hans") {
							continue
						}
						var s chart.LineChartState
						if err := s.Replace(multiSeriesLineData()); err != nil {
							t.Fatal(err)
						}
						var thFn func() []chart.LineChartThreshold
						if len(tc.thresholds) > 0 {
							thFn = staticThresholds(tc.thresholds...)
						}
						opts := chart.LineChartOptions{
							Label:      prop.Str("Trend"),
							Height:     200,
							Thresholds: thFn,
						}
						tt := newReducedPlotTester(t, func() {
							theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appMode.mode, ReduceMotion: true}))
							ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.Center), style.MinWidth(0)).Children(func() {
								if tc.area {
									chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: opts, Mode: tc.mode})
								} else {
									chart.LineChart(&s, opts)
								}
								ui.Text("Following sibling")
							})
						}, w, 700)
						tt.SetLocale(locale)
						tt.Frame()
						tt.Frame()

						ctx := fmt.Sprintf("%s/%s/w=%.0f/%s", tc.name, locale, w, appMode.name)
						yBase, lBase := measureBelowAndLegend(t, tt, "Alpha")

						if tc.focusPlot {
							tt.Key(0, ui.KeyTab)
							tt.Key(0, ui.KeyTab)
							tt.Key(0, ui.KeyTab)
							tt.Frame()
							yFocused, lFocused := measureBelowAndLegend(t, tt, "Alpha")
							assertStableY(t, ctx+" focus", yBase, yFocused, lBase, lFocused)
						}

						s.SetSeriesVisible("s1", false)
						tt.Frame()
						yPart, lPart := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" partial-hide", yBase, yPart, lBase, lPart)

						s.SetSeriesVisible("s2", false)
						tt.Frame()
						yHidden, lHidden := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" all-hidden", yBase, yHidden, lBase, lHidden)

						plot, found := tt.AccessByRole(ui.RoleGroup, "Trend")
						if !found {
							t.Fatalf("%s: missing plot group", ctx)
						}
						r := plot.Bounds
						notice, ok := tt.Find(allHiddenCopy(locale))
						if !tc.focusPlot {
							if !ok || notice.W <= 0 || notice.H <= 0 {
								t.Fatalf("%s: missing all-hidden notice: %v", ctx, tt.Texts())
							}
							if notice.X < r.X-0.5 || notice.X+notice.W > r.X+r.W+0.5 || notice.Y < r.Y-0.5 || notice.Y+notice.H > r.Y+r.H+0.5 {
								t.Errorf("%s: notice %+v extends outside plot %+v", ctx, notice, r)
							}
							// Check inline threshold badge clearance when threshold is inside the plot.
							if len(tc.thresholds) == 1 {
								badgeText := fmt.Sprintf("%s · %g", tc.thresholds[0].Label, tc.thresholds[0].Value)
								if badge, hasBadge := tt.Find(badgeText); hasBadge && badge.Y < r.Y+r.H && !notice.Intersect(badge).Empty() {
									t.Errorf("%s: notice %+v overlaps inline threshold badge %+v", ctx, notice, badge)
								}
							}
						} else if !tt.HasText(allHiddenCopy(locale)) {
							t.Fatalf("%s: focused all-hidden missing notice text: %v", ctx, tt.Texts())
						}

						s.SetSeriesVisible("s1", true)
						s.SetSeriesVisible("s2", true)
						tt.Frame()
						yRestored, lRestored := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" restored", yBase, yRestored, lBase, lRestored)

						// Normal empty data remains distinct from all-hidden.
						if err := s.Replace(chart.LineChartSnapshot{}); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						if !tt.HasText(emptyDataCopy(locale)) || tt.HasText(allHiddenCopy(locale)) {
							t.Errorf("%s: empty data conflated with all-hidden: %v", ctx, tt.Texts())
						}
					}
				}
			}
		})
	}
}

func TestPieChartHiddenSeriesAndReadoutHeightStability(t *testing.T) {
	widths := []float32{640, 360, 320, 300, 280}
	locales := []string{"zh-Hans", "en"}

	for _, tc := range []struct {
		name        string
		donut       bool
		showTotal   bool
		hideReadout bool
	}{
		{"pie_default", false, false, false},
		{"donut_default", true, true, false},
		{"pie_hideReadout", false, false, true},
		{"donut_hideReadout", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, locale := range locales {
				for _, w := range widths {
					for _, appMode := range testAppearances() {
						if appMode.mode != theme.AppearanceLight && (w != 300 || locale != "zh-Hans") {
							continue
						}
						var s chart.PieChartState
						if err := s.Replace(multiItemPieData()); err != nil {
							t.Fatal(err)
						}
						tt := newReducedPlotTester(t, func() {
							theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appMode.mode, ReduceMotion: true}))
							ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.Center), style.MinWidth(0)).Children(func() {
								chart.PieChart(&s, chart.PieChartOptions{
									Label:       prop.Str("Share"),
									Donut:       tc.donut,
									ShowTotal:   tc.showTotal,
									HideReadout: tc.hideReadout,
									Height:      200,
								})
								ui.Text("Following sibling")
							})
						}, w, 700)
						tt.SetLocale(locale)
						tt.Frame()
						tt.Frame()

						ctx := fmt.Sprintf("%s/%s/w=%.0f/%s", tc.name, locale, w, appMode.name)
						yAll, lAll := measureBelowAndLegend(t, tt, "Alpha")

						s.SetItemVisible("a", false)
						tt.Frame()
						yPart, lPart := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" partial-hide", yAll, yPart, lAll, lPart)

						// Inspecting while partially hidden must also keep height stable.
						s.Inspect("b")
						tt.Frame()
						yInspect, lInspect := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" partial-inspect", yAll, yInspect, lAll, lInspect)
						s.Inspect("")

						s.SetItemVisible("b", false)
						s.SetItemVisible("c", false)
						tt.Frame()
						yHidden, lHidden := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" all-hidden", yAll, yHidden, lAll, lHidden)

						notice, ok := tt.Find(allHiddenCopy(locale))
						if !ok || notice.W <= 0 || notice.H <= 0 {
							t.Fatalf("%s: missing all-hidden notice: %v", ctx, tt.Texts())
						}
						if tc.hideReadout {
							plot, found := tt.AccessByRole(ui.RoleGroup, "Share")
							if !found {
								t.Fatalf("%s: missing plot group", ctx)
							}
							r := plot.Bounds
							if notice.X < r.X-0.5 || notice.X+notice.W > r.X+r.W+0.5 || notice.Y < r.Y-0.5 || notice.Y+notice.H > r.Y+r.H+0.5 {
								t.Errorf("%s: notice %+v extends outside pie plot %+v", ctx, notice, r)
							}
							if tc.donut && tc.showTotal {
								missingLabel := "缺测"
								if locale == "en" {
									missingLabel = "Missing"
								}
								if centerVal, hasCenter := tt.Find(missingLabel); hasCenter && !notice.Intersect(centerVal).Empty() {
									t.Errorf("%s: notice %+v overlaps donut center %+v", ctx, notice, centerVal)
								}
							}
						}

						s.SetItemVisible("a", true)
						s.SetItemVisible("b", true)
						s.SetItemVisible("c", true)
						tt.Frame()
						yRestored, lRestored := measureBelowAndLegend(t, tt, "Alpha")
						assertStableY(t, ctx+" restored", yAll, yRestored, lAll, lRestored)

						// Normal empty data remains distinct from all-hidden.
						if err := s.Replace(chart.PieChartSnapshot{}); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						if !tt.HasText(emptyDataCopy(locale)) || tt.HasText(allHiddenCopy(locale)) {
							t.Errorf("%s: empty data conflated with all-hidden: %v", ctx, tt.Texts())
						}
					}
				}
			}
		})
	}
}

func assertUnclippedNoticeInPlot(t *testing.T, ctx string, tt *ui.Tester, text string, plot ui.Rect) (ui.Rect, bool) {
	t.Helper()
	var found ui.AccessInfo
	ok := false
	for _, node := range tt.AccessAll() {
		if node.Name == text && !node.Bounds.Empty() {
			found = node
			ok = true
			break
		}
	}
	if !ok {
		return ui.Rect{}, false
	}
	if math.Abs(float64(found.Bounds.H-found.UnclippedBounds.H)) > 0.5 || math.Abs(float64(found.Bounds.W-found.UnclippedBounds.W)) > 0.5 {
		t.Errorf("%s: notice %q clipped: visible=%+v unclipped=%+v", ctx, text, found.Bounds, found.UnclippedBounds)
	}
	if found.Bounds.X < plot.X-0.5 || found.Bounds.X+found.Bounds.W > plot.X+plot.W+0.5 ||
		found.Bounds.Y < plot.Y-0.5 || found.Bounds.Y+found.Bounds.H > plot.Y+plot.H+0.5 {
		t.Errorf("%s: notice %q %+v extends outside plot %+v", ctx, text, found.Bounds, plot)
	}
	return found.Bounds, true
}

func expandPillRect(r ui.Rect, pill bool) ui.Rect {
	if !pill {
		return r
	}
	// Match plotNoticePillPadX+Border (9) and plotNoticePillPadY+Border (4).
	return ui.Rect{X: r.X - 9, Y: r.Y - 4, W: r.W + 18, H: r.H + 8}
}

func TestAreaChartThresholdRowStableAcrossVisibility(t *testing.T) {
	for _, w := range []float32{320, 315, 310} {
		t.Run(fmt.Sprintf("w=%.0f", w), func(t *testing.T) {
			var s chart.LineChartState
			data := multiSeriesLineData()
			data.Series[0].Values[0] = 1000
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					chart.AreaChart(&s, chart.AreaChartOptions{
						Mode: chart.AreaStacked,
						LineChartOptions: chart.LineChartOptions{
							Label:      prop.Str("Trend"),
							Height:     200,
							Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Target", Value: 50}),
						},
					})
					ui.Text("Following sibling")
				})
			}, w, 700)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			yBase, lBase := measureBelowAndLegend(t, tt, "Alpha")
			checkSteps := func(stage string) {
				t.Helper()
				tt.Frame()
				yMid, lMid := measureBelowAndLegend(t, tt, "Alpha")
				assertStableY(t, fmt.Sprintf("w=%.0f %s intermediate", w, stage), yBase, yMid, lBase, lMid)
				tt.Frame()
				ySet, lSet := measureBelowAndLegend(t, tt, "Alpha")
				assertStableY(t, fmt.Sprintf("w=%.0f %s settled", w, stage), yBase, ySet, lBase, lSet)
			}

			s.SetSeriesVisible("s1", false)
			checkSteps("hide-s1")
			s.SetSeriesVisible("s2", false)
			checkSteps("hide-s2")
			s.SetSeriesVisible("s1", true)
			checkSteps("restore-s1")
			s.SetSeriesVisible("s2", true)
			checkSteps("restore-s2")

			// Container resize must still move the threshold badge inline when wide enough.
			tt.Resize(520, 700)
			tt.Frame()
			tt.Frame()
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			badge, found := tt.Find("Target · 50")
			if !ok || !found || badge.Y+badge.H > plot.Bounds.Y+plot.Bounds.H+0.5 {
				t.Fatalf("w=%.0f resize to 520 did not move threshold inline: badge=%+v plot=%+v", w, badge, plot.Bounds)
			}
		})
	}
}

func TestTrendFocusedNoticeNeverClipped(t *testing.T) {
	const (
		helpEN = "Hover to inspect; Tab then arrows, Home/End; Esc clears"
		normEN = "Shares use visible series; missing components break the stack; zero totals have no share."
		hideEN = "All series are hidden. Use the legend to restore them."
	)
	for _, tc := range []struct {
		name       string
		w, h       float32
		area       bool
		mode       chart.AreaChartMode
		thresholds []chart.LineChartThreshold
		hideAll    bool
	}{
		{"area_norm_240x100", 240, 100, true, chart.AreaNormalized, nil, false},
		{"area_norm_280x120", 280, 120, true, chart.AreaNormalized, nil, false},
		{"line_hidden_240x100", 240, 100, false, 0, []chart.LineChartThreshold{{Label: "Low", Value: 15}, {Label: "High", Value: 55}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.LineChartState
			if err := s.Replace(multiSeriesLineData()); err != nil {
				t.Fatal(err)
			}
			opts := chart.LineChartOptions{
				Label:      prop.Str("Trend"),
				Height:     tc.h,
				ShowPoints: !tc.area,
			}
			if len(tc.thresholds) > 0 {
				opts.Range = staticRange(&chart.LineChartRange{Min: 0, Max: 100})
				opts.Thresholds = staticThresholds(tc.thresholds...)
			}
			tt := newReducedPlotTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					if tc.area {
						chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: opts, Mode: tc.mode})
					} else {
						chart.LineChart(&s, opts)
					}
					ui.Text("Following sibling")
				})
			}, tc.w, 700)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if tc.hideAll {
				s.SetSeriesVisible("s1", false)
				s.SetSeriesVisible("s2", false)
				tt.Frame()
				tt.Frame()
			}
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			if !ok || !plot.Focused {
				t.Fatalf("%s: plot not focused: %+v", tc.name, plot)
			}
			if !strings.Contains(plot.Description, "Home") {
				t.Errorf("%s: missing accessible keyboard instructions on plot description: %q", tc.name, plot.Description)
			}
			for _, candidate := range []string{
				normEN + " " + helpEN,
				hideEN + " " + helpEN,
				helpEN,
				hideEN,
			} {
				assertUnclippedNoticeInPlot(t, tc.name, tt, candidate, plot.Bounds)
			}
		})
	}
}

func TestLineChartFocusedNoticeClearsDataPointsAndThresholds(t *testing.T) {
	const helpEN = "Hover to inspect; Tab then arrows, Home/End; Esc clears"
	var s chart.LineChartState
	data := multiSeriesLineData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			chart.LineChart(&s, chart.LineChartOptions{
				Label:      prop.Str("Trend"),
				Height:     120,
				ShowPoints: true,
				Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
				Thresholds: staticThresholds(
					chart.LineChartThreshold{Label: "Low", Value: 15},
					chart.LineChartThreshold{Label: "High", Value: 55},
				),
			})
			ui.Text("Following sibling")
		})
	}, 280, 700)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || !plot.Focused {
		t.Fatalf("plot not focused: %+v", plot)
	}
	r := plot.Bounds
	if notice, shown := assertUnclippedNoticeInPlot(t, "line_280x120_focused", tt, helpEN, r); shown {
		pill := expandPillRect(notice, true)
		for _, thVal := range []float32{15, 55} {
			ruleY := r.Y + r.H*(1-thVal/100)
			ruleRect := ui.Rect{X: r.X, Y: ruleY - 1, W: r.W, H: 2}
			if !pill.Intersect(ruleRect).Empty() {
				t.Errorf("focused pill %+v overlaps threshold %.0f rule %+v", pill, thVal, ruleRect)
			}
		}
		nPts := len(data.Points)
		for i := range nPts {
			frac := float32(0.025) + 0.95*float32(i)/float32(nPts-1)
			px := r.X + frac*r.W
			for _, ser := range data.Series {
				py := r.Y + r.H*(1-float32(ser.Values[i])/100)
				ptRect := ui.Rect{X: px - 4, Y: py - 4, W: 8, H: 8}
				if !pill.Intersect(ptRect).Empty() {
					t.Errorf("focused pill %+v overlaps point (%s,%d) at %+v", pill, ser.ID, i, ptRect)
				}
			}
		}
	}
}

func TestPlotNoticeAvoidsReadoutsTargetsBadgesAndDonutCenter(t *testing.T) {
	const (
		hideEN = "All series are hidden. Use the legend to restore them."
		helpEN = "Hover to inspect; Tab then arrows, Home/End; Esc clears"
	)

	t.Run("BarHideHelpTargetsInspect", func(t *testing.T) {
		for _, dim := range []struct{ w, h float32 }{{280, 120}, {240, 100}} {
			t.Run(fmt.Sprintf("%.0fx%.0f", dim.w, dim.h), func(t *testing.T) {
				var s chart.BarChartState
				if err := s.Replace(multiSeriesBarData(true)); err != nil {
					t.Fatal(err)
				}
				tt := newReducedPlotTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						chart.BarChart(&s, chart.BarChartOptions{
							Label:    prop.Str("Usage"),
							HideHelp: true,
							Height:   dim.h,
						})
						ui.Text("Following sibling")
					})
				}, dim.w, 700)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				s.SetSeriesVisible("s1", false)
				s.SetSeriesVisible("s2", false)
				s.Inspect("b")
				tt.Frame()
				tt.Frame()

				plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
				if !ok {
					t.Fatal("missing bar plot")
				}
				var goalLbl, goalVal ui.Rect
				hasGoal, hasVal := false, false
				for _, node := range tt.AccessAll() {
					if node.Bounds.Empty() || node.Bounds.Y < plot.Bounds.Y-0.5 {
						continue
					}
					if node.Name == "Goal" && !hasGoal {
						goalLbl, hasGoal = node.Bounds, true
					}
					if node.Name == "45" && !hasVal {
						goalVal, hasVal = node.Bounds, true
					}
				}
				if !hasGoal || !hasVal {
					t.Fatalf("missing target readout: %v", tt.Texts())
				}
				if notice, shown := assertUnclippedNoticeInPlot(t, "bar", tt, hideEN, plot.Bounds); shown {
					for _, targetName := range []string{"Goal: 30", "Goal: 45"} {
						tm, exists := tt.AccessNamed(targetName)
						if !exists {
							t.Fatalf("missing target mark %q", targetName)
						}
						if !notice.Intersect(tm.Bounds).Empty() {
							t.Errorf("notice %+v overlaps target %q %+v", notice, targetName, tm.Bounds)
						}
					}
					if goalLbl.Y < plot.Bounds.Y+plot.Bounds.H {
						// Floating readout inside plot: must not intersect notice.
						if !notice.Intersect(goalLbl).Empty() || !notice.Intersect(goalVal).Empty() {
							t.Errorf("notice %+v overlaps floating readout (%+v, %+v)", notice, goalLbl, goalVal)
						}
					}
				}
			})
		}
	})

	t.Run("LineFocusedInspectThresholds", func(t *testing.T) {
		for _, dim := range []struct{ w, h float32 }{{360, 200}, {240, 100}} {
			t.Run(fmt.Sprintf("%.0fx%.0f", dim.w, dim.h), func(t *testing.T) {
				var s chart.LineChartState
				if err := s.Replace(multiSeriesLineData()); err != nil {
					t.Fatal(err)
				}
				tt := newReducedPlotTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						chart.LineChart(&s, chart.LineChartOptions{
							Label:      prop.Str("Trend"),
							Height:     dim.h,
							ShowPoints: true,
							Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
							Thresholds: staticThresholds(
								chart.LineChartThreshold{Label: "Low", Value: 15},
								chart.LineChartThreshold{Label: "High", Value: 55},
							),
						})
						ui.Text("Following sibling")
					})
				}, dim.w, 700)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				s.Inspect("p2")
				tt.Frame()
				tt.Frame()

				plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
				if !ok || !plot.Focused {
					t.Fatalf("line plot not focused: %+v", plot)
				}
				readTitle, hasTitle := tt.Find("10:05")
				if !hasTitle {
					t.Fatalf("missing readout title: %v", tt.Texts())
				}
				if notice, shown := assertUnclippedNoticeInPlot(t, "line", tt, helpEN, plot.Bounds); shown {
					pill := expandPillRect(notice, true)
					if !pill.Intersect(readTitle).Empty() {
						t.Errorf("focus pill %+v overlaps readout title %+v", pill, readTitle)
					}
					for _, badgeName := range []string{"Low · 15", "High · 55"} {
						if b, found := tt.Find(badgeName); found && b.Y < plot.Bounds.Y+plot.Bounds.H {
							if !pill.Intersect(b).Empty() {
								t.Errorf("focus pill %+v overlaps inline threshold badge %q %+v", pill, badgeName, b)
							}
						}
					}
				}
			})
		}
	})

	t.Run("DonutHideReadoutCenterClearance", func(t *testing.T) {
		for _, dim := range []struct {
			w, h      float32
			wantShown bool
		}{
			{240, 80, false},
			{280, 200, true},
		} {
			t.Run(fmt.Sprintf("%.0fx%.0f", dim.w, dim.h), func(t *testing.T) {
				var s chart.PieChartState
				if err := s.Replace(multiItemPieData()); err != nil {
					t.Fatal(err)
				}
				tt := newReducedPlotTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						chart.PieChart(&s, chart.PieChartOptions{
							Label:       prop.Str("Share"),
							Donut:       true,
							ShowTotal:   true,
							HideReadout: true,
							Height:      dim.h,
						})
						ui.Text("Following sibling")
					})
				}, dim.w, 700)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				yBase, lBase := measureBelowAndLegend(t, tt, "Alpha")
				s.SetItemVisible("a", false)
				s.SetItemVisible("b", false)
				s.SetItemVisible("c", false)
				tt.Frame()
				tt.Frame()
				yHidden, lHidden := measureBelowAndLegend(t, tt, "Alpha")
				assertStableY(t, "donut", yBase, yHidden, lBase, lHidden)

				plot, ok := tt.AccessByRole(ui.RoleGroup, "Share")
				if !ok {
					t.Fatal("missing pie plot")
				}
				centerVal, hasCenter := tt.Find("Missing")
				if !hasCenter {
					t.Fatalf("missing donut center value: %v", tt.Texts())
				}
				notice, shown := assertUnclippedNoticeInPlot(t, "donut", tt, hideEN, plot.Bounds)
				if dim.wantShown && !shown {
					t.Fatalf("expected all-hidden notice in %0.fx%0.f donut, got texts %v", dim.w, dim.h, tt.Texts())
				}
				if shown {
					pill := expandPillRect(notice, true)
					if !pill.Intersect(centerVal).Empty() {
						t.Errorf("donut pill %+v overlaps center %+v", pill, centerVal)
					}
				}
			})
		}
	})
}

func TestAllHiddenStatusRemainsAccessibleWhenOverlayYields(t *testing.T) {
	const (
		hideEN = "All series are hidden. Use the legend to restore them."
		caller = "Caller summary"
	)

	t.Run("LineChart", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			w, h       float32
			thresholds []chart.LineChartThreshold
			wantVisual bool
		}{
			{"clear_240x100", 240, 100, nil, true},
			{"tight_thresholds_240x100", 240, 100, []chart.LineChartThreshold{{Label: "Low", Value: 15}, {Label: "High", Value: 55}}, false},
			{"tight_thresholds_280x120", 280, 120, []chart.LineChartThreshold{{Label: "Low", Value: 15}, {Label: "High", Value: 55}}, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var s chart.LineChartState
				if err := s.Replace(multiSeriesLineData()); err != nil {
					t.Fatal(err)
				}
				opts := chart.LineChartOptions{
					Label:       prop.Str("Trend"),
					Description: prop.Str(caller),
					Height:      tc.h,
					Range:       staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
				}
				if len(tc.thresholds) > 0 {
					opts.Thresholds = staticThresholds(tc.thresholds...)
				}
				tt := newReducedPlotTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						chart.LineChart(&s, opts)
						ui.Text("Following sibling")
					})
				}, tc.w, 700)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				s.SetSeriesVisible("s1", false)
				s.SetSeriesVisible("s2", false)
				tt.Frame()
				tt.Frame()

				plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
				if !ok || !plot.Focused {
					t.Fatalf("%s: plot not focused: %+v", tc.name, plot)
				}
				if !strings.Contains(plot.Description, caller) {
					t.Errorf("%s: caller description lost: %q", tc.name, plot.Description)
				}
				_, shown := assertUnclippedNoticeInPlot(t, tc.name, tt, hideEN, plot.Bounds)
				if tc.wantVisual && !shown {
					t.Fatalf("%s: expected visible all-hidden notice when space is clear", tc.name)
				}
				if !shown && !strings.Contains(plot.Value, hideEN) {
					t.Fatalf("%s: visual notice yielded but all-hidden status disappeared from plot.Value (%q) and texts (%v)", tc.name, plot.Value, tt.Texts())
				}
			})
		}
	})

	t.Run("BarChartHideHelp", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			w, h       float32
			targets    []chart.BarChartTarget
			wantVisual bool
		}{
			{"clear_280x160", 280, 160, nil, true},
			{"tight_targets_240x100", 240, 100, []chart.BarChartTarget{
				{CategoryID: "a", Label: "Goal", Value: 15},
				{CategoryID: "b", Label: "Goal", Value: 30},
				{CategoryID: "c", Label: "Goal", Value: 45},
				{CategoryID: "d", Label: "Goal", Value: 60},
			}, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var s chart.BarChartState
				snap := multiSeriesBarData(false)
				snap.Targets = tc.targets
				if err := s.Replace(snap); err != nil {
					t.Fatal(err)
				}
				tt := newReducedPlotTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						chart.BarChart(&s, chart.BarChartOptions{
							Label:       prop.Str("Usage"),
							Description: prop.Str(caller),
							HideHelp:    true,
							Height:      tc.h,
						})
						ui.Text("Following sibling")
					})
				}, tc.w, 700)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				s.SetSeriesVisible("s1", false)
				s.SetSeriesVisible("s2", false)
				tt.Frame()
				tt.Frame()

				plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
				if !ok {
					t.Fatal("missing bar plot")
				}
				if !strings.Contains(plot.Description, caller) {
					t.Errorf("%s: caller description lost: %q", tc.name, plot.Description)
				}
				_, shown := assertUnclippedNoticeInPlot(t, tc.name, tt, hideEN, plot.Bounds)
				if tc.wantVisual && !shown {
					t.Fatalf("%s: expected visible all-hidden notice when space is clear", tc.name)
				}
				if !shown && !strings.Contains(plot.Value, hideEN) {
					t.Fatalf("%s: visual notice yielded but all-hidden status disappeared from plot.Value (%q) and texts (%v)", tc.name, plot.Value, tt.Texts())
				}
				if len(tc.targets) > 0 {
					// Inspecting a category with a target must preserve its valid reading.
					s.Inspect("b")
					tt.Frame()
					plot, _ = tt.AccessByRole(ui.RoleGroup, "Usage")
					if !strings.Contains(plot.Value, "Goal: 30") {
						t.Errorf("%s: target reading overwritten: %q", tc.name, plot.Value)
					}
				}
			})
		}
	})
}

func TestStepCurveFocusedNoticeClearsHorizontalSegment(t *testing.T) {
	const helpEN = "Hover to inspect; Tab then arrows, Home/End; Esc clears"
	var s chart.LineChartState
	data := chart.LineChartSnapshot{
		Points: multiSeriesLineData().Points[:2],
		Series: []chart.LineChartSeries{{ID: "s1", Label: "Alpha", Values: []float64{10, 95}}},
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			chart.LineChart(&s, chart.LineChartOptions{
				Label:      prop.Str("Trend"),
				Height:     200,
				ShowPoints: true,
				Curve:      chart.CurveStepAfter,
				Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			})
			ui.Text("Following sibling")
		})
	}, 900, 700)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	plotBefore, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok {
		t.Fatal("missing line plot")
	}
	r := plotBefore.Bounds
	stepY := r.Y + r.H*(1-10.0/100.0)
	sampleX, sampleY := 600, int(math.Round(float64(stepY)))
	beforeImg := tt.Image()
	beforePx := beforeImg.RGBAAt(sampleX, sampleY)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || !plot.Focused {
		t.Fatalf("line plot not focused: %+v", plot)
	}
	afterPx := tt.Image().RGBAAt(sampleX, sampleY)
	if afterPx != beforePx {
		t.Errorf("focused notice altered horizontal step segment pixel at (%d,%d): %v -> %v", sampleX, sampleY, beforePx, afterPx)
	}
	if notice, shown := assertUnclippedNoticeInPlot(t, "step_900x200", tt, helpEN, r); shown {
		pill := expandPillRect(notice, true)
		horizSeg := ui.Rect{X: r.X + 0.025*r.W, Y: stepY - 1, W: 0.95 * r.W, H: 2}
		if !pill.Intersect(horizSeg).Empty() {
			t.Errorf("focus pill %+v overlaps CurveStepAfter horizontal segment %+v", pill, horizSeg)
		}
	}
}

func TestLineChartInitialYieldedStatusAccessibleOnFirstSettledFrame(t *testing.T) {
	const (
		hideEN    = "All series are hidden. Use the legend to restore them."
		missingEN = "All observations in this range are missing."
		caller    = "Caller summary"
	)
	for _, tc := range []struct {
		name      string
		w, h      float32
		allNaN    bool
		wantState string
	}{
		{"pre_hidden_240x100", 240, 100, false, hideEN},
		{"pre_hidden_280x120", 280, 120, false, hideEN},
		{"pre_missing_240x100", 240, 100, true, missingEN},
		{"pre_missing_280x120", 280, 120, true, missingEN},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.LineChartState
			data := multiSeriesLineData()
			if tc.allNaN {
				for k := range data.Series {
					for i := range data.Series[k].Values {
						data.Series[k].Values[i] = math.NaN()
					}
				}
			}
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			if !tc.allNaN {
				s.SetSeriesVisible("s1", false)
				s.SetSeriesVisible("s2", false)
			}
			tt := newReducedPlotTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					chart.LineChart(&s, chart.LineChartOptions{
						Label:       prop.Str("Trend"),
						Description: prop.Str(caller),
						Height:      tc.h,
						Range:       staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
						Thresholds: staticThresholds(
							chart.LineChartThreshold{Label: "Low", Value: 15},
							chart.LineChartThreshold{Label: "High", Value: 55},
						),
					})
					ui.Text("Following sibling")
				})
			}, tc.w, 700)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			check := func(stage string) {
				t.Helper()
				plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
				if !ok {
					t.Fatalf("%s (%s): missing line plot", tc.name, stage)
				}
				if !strings.Contains(plot.Description, caller) {
					t.Errorf("%s (%s): caller description lost: %q", tc.name, stage, plot.Description)
				}
				_, shown := assertUnclippedNoticeInPlot(t, tc.name+" "+stage, tt, tc.wantState, plot.Bounds)
				if !shown && !strings.Contains(plot.Value, tc.wantState) {
					t.Fatalf("%s (%s): yielded status missing from plot.Value (%q) and texts (%v)", tc.name, stage, plot.Value, tt.Texts())
				}
			}
			check("first-settled")

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			check("after-focus")
		})
	}
}
