package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func segmentedTokenSnapshot() chart.BarChartSnapshot {
	return chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "mon", Label: "Mon"},
			{ID: "tue", Label: "Tue"},
			{ID: "wed", Label: "Wed"},
			{ID: "thu", Label: "Thu"},
			{ID: "fri", Label: "Fri"},
		},
		// Deliberately unsorted with ties (Mon: 100, 300, 100, 200) to prove SortReadoutByValue
		// actively sorts descending while preserving original order on ties.
		Series: []chart.BarChartSeries{
			{ID: "alpha", Label: "Alpha", Values: []float64{100, 0, 500, 100, 300}},
			{ID: "beta", Label: "Beta", Values: []float64{300, 0, 2, 100, 0}},
			{ID: "gamma", Label: "Gamma", Values: []float64{100, 0, 0.2, 50, math.NaN()}},
			{ID: "delta", Label: "Delta", Values: []float64{200, 0, 0, 0, 50}},
		},
	}
}

func TestBarChartSegmentedStackGeometryGapsAndMinBlockFloor(t *testing.T) {
	for _, horiz := range []bool{false, true} {
		t.Run(fmt.Sprintf("horizontal=%t", horiz), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(segmentedTokenSnapshot()); err != nil {
				t.Fatal(err)
			}
			tt := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:         "Daily",
					Height:        220,
					Mode:          chart.BarStacked,
					Horizontal:    horiz,
					Segmented:     true,
					HideValueAxis: true,
					HideLegend:    true,
					HideHelp:      true,
					ReduceMotion:  true,
				})
			}, 480, 360)
			tt.Frame()
			tt.Frame()

			// Wed has Alpha=500, Beta=2, Gamma=0.2: tiny nonzero blocks must keep visible thickness (>= 2.5 DIP) with clean gaps.
			aMark, aOK := tt.AccessNamed("Wed, Alpha: 500")
			bMark, bOK := tt.AccessNamed("Wed, Beta: 2")
			gMark, gOK := tt.AccessNamed("Wed, Gamma: 0.2")
			if !aOK || !bOK || !gOK {
				t.Fatalf("missing segmented marks: alpha=%v beta=%v gamma=%v", aOK, bOK, gOK)
			}
			if horiz {
				if bMark.Bounds.W < 2.5 || gMark.Bounds.W < 2.5 {
					t.Fatalf("horizontal tiny blocks collapsed: beta=%+v gamma=%+v", bMark.Bounds, gMark.Bounds)
				}
				if bMark.Bounds.X < aMark.Bounds.X+aMark.Bounds.W+1 {
					t.Fatalf("horizontal gap missing between alpha and beta: alpha=%+v beta=%+v", aMark.Bounds, bMark.Bounds)
				}
				if gMark.Bounds.X < bMark.Bounds.X+bMark.Bounds.W+1 {
					t.Fatalf("horizontal gap missing between beta and gamma: beta=%+v gamma=%+v", bMark.Bounds, gMark.Bounds)
				}
			} else {
				if bMark.Bounds.H < 2.5 || gMark.Bounds.H < 2.5 {
					t.Fatalf("vertical tiny blocks collapsed: beta=%+v gamma=%+v", bMark.Bounds, gMark.Bounds)
				}
				if aMark.Bounds.Y < bMark.Bounds.Y+bMark.Bounds.H+1 {
					t.Fatalf("vertical gap missing between alpha and beta: alpha=%+v beta=%+v", aMark.Bounds, bMark.Bounds)
				}
				if bMark.Bounds.Y < gMark.Bounds.Y+gMark.Bounds.H+1 {
					t.Fatalf("vertical gap missing between beta and gamma: beta=%+v gamma=%+v", bMark.Bounds, gMark.Bounds)
				}
			}

			// Tue is a complete all-zero day: emits one neutral baseline slot and no individual series marks.
			if zMark, ok := tt.AccessNamed("Tue: 0"); !ok || zMark.Bounds.W <= 0 || zMark.Bounds.H <= 0 {
				t.Fatalf("complete zero day missing baseline slot: ok=%v bounds=%+v", ok, zMark.Bounds)
			}
			if _, ok := tt.AccessNamed("Tue, Alpha: 0"); ok {
				t.Fatal("complete zero day should not emit per-series marks in segmented mode")
			}

			// Fri has NaN in Gamma: missing breaks the stack and must not fabricate a zero slot.
			if _, ok := tt.AccessNamed("Fri: 0"); ok {
				t.Fatal("incomplete stack with NaN must not emit a zero-day slot")
			}

			// HideValueAxis removes numeric axis ticks while preserving category labels.
			if _, ok := tt.Find("Mon"); !ok {
				t.Fatal("category label Mon missing when HideValueAxis is true")
			}
			if _, ok := tt.Find("500"); ok {
				t.Fatal("numeric value tick should be hidden when HideValueAxis is true")
			}
			// HideHelp suppresses visible footer caption while retaining assistive instructions.
			if tt.HasText("Hover to inspect") || tt.HasText("悬停读数") {
				t.Fatal("visible inspect help should be omitted when HideHelp is true")
			}
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Daily")
			if !ok || plot.Description == "" {
				t.Fatalf("plot should retain assistive keyboard description when HideHelp is true: %+v", plot)
			}
		})
	}
}

func TestBarChartSegmentedExtremeNormalizedPrecisionAndRangeClipping(t *testing.T) {
	// Normalized subnormals (1e-310) and huge magnitudes (1e307) must fill the full plot axis.
	for _, mag := range []float64{1e-310, 1e307} {
		t.Run(fmt.Sprintf("normalized_%g", mag), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
				Series: []chart.BarChartSeries{
					{ID: "s1", Label: "One", Values: []float64{mag}},
					{ID: "s2", Label: "Two", Values: []float64{mag}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			tt := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:        "Norm",
					Height:       200,
					Mode:         chart.BarNormalized,
					Segmented:    true,
					HideLegend:   true,
					ReduceMotion: true,
				})
			}, 400, 320)
			tt.Frame()
			tt.Frame()
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Norm")
			if !ok {
				t.Fatal("missing plot")
			}
			m1, ok1 := tt.AccessNamed(fmt.Sprintf("Day A, One: %g", mag))
			m2, ok2 := tt.AccessNamed(fmt.Sprintf("Day A, Two: %g", mag))
			if !ok1 || !ok2 {
				t.Fatalf("missing normalized segmented marks for %g: ok1=%v ok2=%v", mag, ok1, ok2)
			}
			if totalH := m1.Bounds.H + m2.Bounds.H; totalH < plot.Bounds.H*0.85 {
				t.Fatalf("normalized segmented stack for %g did not fill plot: totalH=%g plotH=%g", mag, totalH, plot.Bounds.H)
			}
		})
	}

	// [1e307, 1] and [1, 1e307] must both preserve the tiny nonzero series in Stacked and Normalized modes.
	for _, mode := range []chart.BarChartMode{chart.BarStacked, chart.BarNormalized} {
		for _, order := range [][2]float64{{1e307, 1}, {1, 1e307}} {
			t.Run(fmt.Sprintf("mode=%d/order=%g_%g", mode, order[0], order[1]), func(t *testing.T) {
				var state chart.BarChartState
				if err := state.Replace(chart.BarChartSnapshot{
					Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
					Series: []chart.BarChartSeries{
						{ID: "first", Label: "First", Values: []float64{order[0]}},
						{ID: "second", Label: "Second", Values: []float64{order[1]}},
					},
				}); err != nil {
					t.Fatal(err)
				}
				tt := newPlotTester(t, func() {
					chart.BarChart(&state, chart.BarChartOptions{
						Label:        "HugeTiny",
						Height:       200,
						Mode:         mode,
						Segmented:    true,
						HideLegend:   true,
						ReduceMotion: true,
					})
				}, 400, 320)
				tt.Frame()
				tt.Frame()
				m1, ok1 := tt.AccessNamed(fmt.Sprintf("Day A, First: %g", order[0]))
				m2, ok2 := tt.AccessNamed(fmt.Sprintf("Day A, Second: %g", order[1]))
				if !ok1 || !ok2 || m1.Bounds.H < 2.5 || m2.Bounds.H < 2.5 {
					t.Fatalf("tiny nonzero segment lost on float64 precision collapse: ok1=%v m1=%+v ok2=%v m2=%+v", ok1, m1.Bounds, ok2, m2.Bounds)
				}
			})
		}
	}

	// Explicit Range [0, 10] with segments [10, 90]: second segment lies completely outside Range and must be excluded.
	t.Run("range_clips_outer_segment", func(t *testing.T) {
		var state chart.BarChartState
		if err := state.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
			Series: []chart.BarChartSeries{
				{ID: "s1", Label: "Visible", Values: []float64{10}},
				{ID: "s2", Label: "Clipped", Values: []float64{90}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		rng := chart.LineChartRange{Min: 0, Max: 10}
		tt := newPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:        "Clipped",
				Height:       200,
				Mode:         chart.BarStacked,
				Segmented:    true,
				Range:        &rng,
				HideLegend:   true,
				ReduceMotion: true,
			})
		}, 400, 320)
		tt.Frame()
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Clipped")
		m1, ok1 := tt.AccessNamed("Day A, Visible: 10")
		_, ok2 := tt.AccessNamed("Day A, Clipped: 90")
		if !ok || !ok1 || ok2 {
			t.Fatalf("outer clipped segment should be excluded: plot=%v ok1=%v ok2=%v", ok, ok1, ok2)
		}
		if m1.Bounds.H < plot.Bounds.H*0.9 {
			t.Fatalf("visible segment should fill [0,10] without losing height to clipped segment: h=%g plotH=%g", m1.Bounds.H, plot.Bounds.H)
		}
	})

	// Nonzero observations clipped completely out of Range must never fabricate a zero-day slot.
	for _, tc := range []struct {
		name string
		val  float64
		rng  chart.LineChartRange
	}{
		{"negative_clipped_by_positive_range", -5, chart.LineChartRange{Min: 0, Max: 10}},
		{"positive_clipped_by_negative_range", 5, chart.LineChartRange{Min: -10, Max: 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
				Series:     []chart.BarChartSeries{{ID: "s1", Label: "Only", Values: []float64{tc.val}}},
			}); err != nil {
				t.Fatal(err)
			}
			rng := tc.rng
			tt := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:        "OutOfRange",
					Height:       200,
					Mode:         chart.BarStacked,
					Segmented:    true,
					Range:        &rng,
					HideLegend:   true,
					ReduceMotion: true,
				})
			}, 400, 320)
			tt.Frame()
			tt.Frame()
			if _, ok := tt.AccessNamed("Day A: 0"); ok {
				t.Fatalf("%s falsely emitted a zero-day slot", tc.name)
			}
		})
	}

	// Signed cancelling stack (+10, -10) draws marks on both sides and emits no zero-day slot.
	t.Run("signed_cancelling_no_zero_slot", func(t *testing.T) {
		var state chart.BarChartState
		if err := state.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
			Series: []chart.BarChartSeries{
				{ID: "pos", Label: "In", Values: []float64{10}},
				{ID: "neg", Label: "Out", Values: []float64{-10}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:        "Signed",
				Height:       200,
				Mode:         chart.BarStacked,
				Segmented:    true,
				HideLegend:   true,
				ReduceMotion: true,
			})
		}, 400, 320)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessNamed("Day A, In: 10"); !ok {
			t.Fatal("missing positive segmented mark")
		}
		if _, ok := tt.AccessNamed("Day A, Out: -10"); !ok {
			t.Fatal("missing negative segmented mark")
		}
		if _, ok := tt.AccessNamed("Day A: 0"); ok {
			t.Fatal("cancelling signed stack must not emit a zero-day slot")
		}
	})

	// BarGrouped must remain unaffected when Segmented is set.
	t.Run("grouped_ignores_segmented_geometry", func(t *testing.T) {
		var state chart.BarChartState
		if err := state.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "a", Label: "Day A"}},
			Series: []chart.BarChartSeries{
				{ID: "s1", Label: "One", Values: []float64{20}},
				{ID: "s2", Label: "Two", Values: []float64{40}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:        "Grouped",
				Height:       200,
				Mode:         chart.BarGrouped,
				Segmented:    true,
				HideLegend:   true,
				ReduceMotion: true,
			})
		}, 400, 320)
		tt.Frame()
		tt.Frame()
		m1, ok1 := tt.AccessNamed("Day A, One: 20")
		m2, ok2 := tt.AccessNamed("Day A, Two: 40")
		if !ok1 || !ok2 || m2.Bounds.X <= m1.Bounds.X {
			t.Fatalf("grouped mode should keep side-by-side bars: ok1=%v m1=%+v ok2=%v m2=%+v", ok1, m1.Bounds, ok2, m2.Bounds)
		}
	})
}

func TestBarChartUnifiedReadoutSortingSharesAndAccessibleSync(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(segmentedTokenSnapshot()); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label:              "Spend",
			Unit:               "tok",
			Height:             240,
			Mode:               chart.BarStacked,
			Segmented:          true,
			ShowShares:         true,
			SortReadoutByValue: true,
			HideLegend:         true,
			ReduceMotion:       true,
		})
	}, 600, 460)
	tt.SetLocale("en")
	tt.Frame()

	// Inspect Wed (Alpha=500, Beta=2, Gamma=0.2, Delta=0 -> Delta omitted; Gamma share = 0.0398% -> <0.1%).
	state.Inspect("wed")
	tt.Frame()
	if !hasReadoutPair(tt, "Alpha", "500 · 99.6%") {
		t.Fatalf("missing Alpha share readout: %v", tt.Texts())
	}
	if !hasReadoutPair(tt, "Beta", "2 · 0.4%") {
		t.Fatalf("missing Beta share readout: %v", tt.Texts())
	}
	if !hasReadoutPair(tt, "Gamma", "0.2 · <0.1%") {
		t.Fatalf("tiny positive share should format as <0.1%%: %v", tt.Texts())
	}
	if _, ok := tt.Find("Delta"); ok {
		t.Fatalf("zero-value Delta should be omitted on complete Wed: %v", tt.Texts())
	}
	if !hasReadoutPair(tt, "Total", "502.2") {
		t.Fatalf("missing Total readout: %v", tt.Texts())
	}
	// Unit must attach to the numeric quantity, never after the percentage.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Spend")
	if !ok || !strings.Contains(plot.Value, "Alpha: 500 tok · 99.6%") || !strings.Contains(plot.Value, "Gamma: 0.2 tok · <0.1%") || !strings.Contains(plot.Value, "Total: 502.2 tok") {
		t.Fatalf("accessible plot.Value unit placement wrong: %q", plot.Value)
	}

	// Inspect Mon via keyboard Home: unsorted input [Alpha=100, Beta=300, Gamma=100, Delta=200]
	// must sort descending with tie stability: Beta(300) > Delta(200) > Alpha(100) > Gamma(100).
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	bRow, okB := tt.Find("Beta")
	dRow, okD := tt.Find("Delta")
	aRow, okA := tt.Find("Alpha")
	gRow, okG := tt.Find("Gamma")
	if !okB || !okD || !okA || !okG || !(bRow.Y < dRow.Y && dRow.Y < aRow.Y && aRow.Y < gRow.Y) {
		t.Fatalf("descending sort with tie stability broken: beta=%+v delta=%+v alpha=%+v gamma=%+v", bRow, dRow, aRow, gRow)
	}
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Spend")
	idxBeta := strings.Index(plot.Value, "Beta:")
	idxDelta := strings.Index(plot.Value, "Delta:")
	idxAlpha := strings.Index(plot.Value, "Alpha:")
	idxGamma := strings.Index(plot.Value, "Gamma:")
	if !(idxBeta >= 0 && idxBeta < idxDelta && idxDelta < idxAlpha && idxAlpha < idxGamma) {
		t.Fatalf("accessible order diverged from descending tie-stable sort: %q", plot.Value)
	}

	// Inspect Tue (all zero complete day): omits all zero series rows, keeps Total: 0.
	state.Inspect("tue")
	tt.Frame()
	for _, label := range []string{"Alpha", "Beta", "Gamma", "Delta"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("complete zero day should omit zero series row %q: %v", label, tt.Texts())
		}
	}
	if !hasReadoutPair(tt, "Total", "0") {
		t.Fatalf("complete zero day must still report Total 0: %v", tt.Texts())
	}

	// Inspect Fri (NaN in Gamma): keeps missing series and missing total without attaching unit to Missing.
	state.Inspect("fri")
	tt.Frame()
	if !hasReadoutPair(tt, "Gamma", "Missing") || !hasReadoutPair(tt, "Total", "Missing") {
		t.Fatalf("incomplete NaN day must keep Missing series and total: %v", tt.Texts())
	}
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Spend")
	if strings.Contains(plot.Value, "Missing tok") {
		t.Fatalf("unit must not attach to Missing: %q", plot.Value)
	}

	// All series hidden must never fabricate Total: 0.
	for _, id := range []string{"alpha", "beta", "gamma", "delta"} {
		state.SetSeriesVisible(id, false)
	}
	state.Inspect("tue")
	tt.Frame()
	if hasReadoutPair(tt, "Total", "0") {
		t.Fatalf("all-hidden chart fabricated Total: 0: %v", tt.Texts())
	}
}

func TestBarChartShortPlotReadoutDocksWithoutSpill(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a", Label: "Mon"}, {ID: "b", Label: "Tue"}},
		Series: []chart.BarChartSeries{
			{ID: "s1", Label: "Series One", Values: []float64{10, 20}},
			{ID: "s2", Label: "Series Two", Values: []float64{15, 25}},
			{ID: "s3", Label: "Series Three", Values: []float64{20, 15}},
			{ID: "s4", Label: "Series Four", Values: []float64{12, 18}},
			{ID: "s5", Label: "Series Five", Values: []float64{8, 12}},
			{ID: "s6", Label: "Series Six", Values: []float64{5, 10}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	state.Inspect("a")
	tt := newPlotTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:              "ShortPlot",
				Height:             80,
				Mode:               chart.BarStacked,
				Segmented:          true,
				ShowShares:         true,
				SortReadoutByValue: true,
				HideLegend:         true,
				HideHelp:           true,
				ReduceMotion:       true,
			})
			ui.Text("Below sibling")
		})
	}, 460, 420)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	plot, okP := tt.AccessByRole(ui.RoleGroup, "ShortPlot")
	tot, okT := tt.Find("Total")
	sib, okS := tt.Find("Below sibling")
	if !okP || !okT || !okS {
		t.Fatalf("missing elements: plot=%v total=%v sibling=%v", okP, okT, okS)
	}
	// Multi-row readout taller than the 80 DIP plot must dock below the plot and stay above the sibling below.
	if tot.Y < plot.Bounds.Y+plot.Bounds.H {
		t.Fatalf("short plot readout should dock below plot instead of overflowing: total=%+v plot=%+v", tot, plot.Bounds)
	}
	if tot.Y+tot.H > sib.Y {
		t.Fatalf("docked readout overlapped following sibling: total=%+v sibling=%+v", tot, sib)
	}
}

func TestBarChartHorizontalAndVerticalPointerSegmentHitTestAndSettleRecovery(t *testing.T) {
	for _, horiz := range []bool{false, true} {
		t.Run(fmt.Sprintf("horizontal=%t", horiz), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{
					{ID: "first", Label: "First"},
					{ID: "second", Label: "Second"},
				},
				Series: []chart.BarChartSeries{
					{ID: "low", Label: "Low", Values: []float64{50, 10}},
					{ID: "high", Label: "High", Values: []float64{50, 90}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			tt := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:              "Hit",
					Height:             240,
					Mode:               chart.BarStacked,
					Horizontal:         horiz,
					Segmented:          true,
					ShowShares:         true,
					SortReadoutByValue: true,
					HideLegend:         true,
				})
			}, 560, 440)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			highMark, ok := tt.AccessNamed("First, High: 50")
			if !ok {
				t.Fatal("missing First, High mark")
			}
			lowMark, ok := tt.AccessNamed("First, Low: 50")
			if !ok {
				t.Fatal("missing First, Low mark")
			}
			hx, hy := highMark.Bounds.X+highMark.Bounds.W/2, highMark.Bounds.Y+highMark.Bounds.H/2
			tt.MoveTo(ui.Point{X: hx, Y: hy})
			tt.Frame()
			if state.SelectedID() != "first" {
				t.Fatalf("pointer over First/High selected %q, want first (horizontal=%t)", state.SelectedID(), horiz)
			}
			if !hasReadoutPair(tt, "High", "50 · 50%") || !hasReadoutPair(tt, "Low", "50 · 50%") {
				t.Fatalf("missing breakdown readout while hovering First/High: %v", tt.Texts())
			}
			highLbl, okH := tt.Find("High")
			lowLbl, okL := tt.Find("Low")
			if !okH || !okL {
				t.Fatal("missing readout row labels")
			}
			imgHigh := tt.Image()
			highBgAtHigh := imgHigh.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2))
			lowBgAtHigh := imgHigh.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2))
			if highBgAtHigh == lowBgAtHigh {
				t.Fatalf("hovering High segment did not emphasize High readout row (horizontal=%t): highBg=%v lowBg=%v", horiz, highBgAtHigh, lowBgAtHigh)
			}

			// Trigger a live data update while the pointer remains stationary over First/High.
			// After the transition settles without moving the pointer, emphasis must recover.
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{
					{ID: "first", Label: "First"},
					{ID: "second", Label: "Second"},
				},
				Series: []chart.BarChartSeries{
					{ID: "low", Label: "Low", Values: []float64{48, 10}},
					{ID: "high", Label: "High", Values: []float64{52, 90}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			imgRecovered := tt.Image()
			highLbl, _ = tt.Find("High")
			lowLbl, _ = tt.Find("Low")
			if imgRecovered.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2)) == imgRecovered.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2)) {
				t.Fatalf("stationary pointer did not recover segment emphasis after transition settled (horizontal=%t)", horiz)
			}

			// Move pointer within the SAME category onto "Low" segment; emphasis must follow to Low.
			tt.MoveTo(ui.Point{X: lowMark.Bounds.X + lowMark.Bounds.W/2, Y: lowMark.Bounds.Y + lowMark.Bounds.H/2})
			tt.Frame()
			imgLow := tt.Image()
			highLbl, _ = tt.Find("High")
			lowLbl, _ = tt.Find("Low")
			highBgAtLow := imgLow.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2))
			lowBgAtLow := imgLow.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2))
			if lowBgAtLow == highBgAtLow || lowBgAtLow != highBgAtHigh {
				t.Fatalf("moving pointer to Low segment did not move row emphasis (horizontal=%t): highBg=%v lowBg=%v", horiz, highBgAtLow, lowBgAtLow)
			}

			// Verify moving pointer out clears pointer-owned selection.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			if state.SelectedID() != "" {
				t.Fatalf("leaving plot did not clear selection: %q", state.SelectedID())
			}
		})
	}
}

func TestBarChartSeriesColorAndVisibilityCallback(t *testing.T) {
	var state chart.BarChartState
	custom := s.RGB(200, 80, 40)
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "d1", Label: "Mon"}},
		Series: []chart.BarChartSeries{
			{ID: "auto", Label: "Auto", Values: []float64{10}},
			{ID: "custom", Label: "Custom", Values: []float64{20}, Color: custom},
		},
	}); err != nil {
		t.Fatal(err)
	}
	var events []string
	tt := newPlotTester(t, func() {
		c := ui.Current()
		if got := state.SeriesColor(ui.Untrack(c.Theme), "custom"); got != custom {
			t.Errorf("SeriesColor(custom) = %v, want %v", got, custom)
		}
		if got := state.SeriesColor(ui.Untrack(c.Theme), "auto"); got == (s.Color{}) {
			t.Error("SeriesColor(auto) returned zero color")
		}
		if got := state.SeriesColor(ui.Untrack(c.Theme), "unknown"); got != (s.Color{}) {
			t.Errorf("SeriesColor(unknown) = %v, want zero", got)
		}
		chart.BarChart(&state, chart.BarChartOptions{
			Label:              "Vis",
			Height:             180,
			Mode:               chart.BarStacked,
			ReduceMotion:       true,
			OnVisibilityChange: func(id string, vis bool) { events = append(events, fmt.Sprintf("%s=%t", id, vis)) },
		})
	}, 520, 340)
	tt.Advance(50 * time.Millisecond)

	toggle, ok := tt.AccessNamed("Auto")
	if !ok {
		t.Fatal("missing built-in legend toggle for Auto")
	}
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	tt.Frame()
	if state.SeriesVisible("auto") {
		t.Fatal("clicking legend toggle did not hide series")
	}
	if len(events) != 1 || events[0] != "auto=false" {
		t.Fatalf("OnVisibilityChange events = %v, want [auto=false]", events)
	}
}

func TestBarChartHideLabelAndCardSizedCenterColumnFloats(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "d1", Label: "Mon"}, {ID: "d2", Label: "Tue"}, {ID: "d3", Label: "Wed"},
			{ID: "d4", Label: "Thu"}, {ID: "d5", Label: "Fri"}, {ID: "d6", Label: "Sat"}, {ID: "d7", Label: "Sun"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s1", Label: "Engineering", Values: []float64{92, 108, 116, 148, 124, 78, 68}},
			{ID: "s2", Label: "Sales", Values: []float64{72, 84, 94, 118, 92, 56, 48}},
			{ID: "s3", Label: "Operations", Values: []float64{46, 58, 64, 76, 62, 38, 28}},
			{ID: "s4", Label: "Labs", Values: []float64{28, 34, 30, 42, 36, 22, 16}},
			{ID: "s5", Label: "Other", Values: []float64{6, 10, 12, 4, 8, 6, 4}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	tt := newPlotTester(t, func() {
		ui.Column().Style(s.Width(468), s.Padding(20), s.Gap(12)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:              "Hidden Plot Title",
				Unit:               "tok",
				Height:             224,
				Mode:               chart.BarStacked,
				Segmented:          true,
				HideLabel:          true,
				HideValueAxis:      true,
				HideLegend:         true,
				HideHelp:           true,
				ShowShares:         true,
				SortReadoutByValue: true,
				ReduceMotion:       true,
			})
			ui.Text("BelowPlotAnchor")
		})
	}, 520, 480)
	tt.Frame()
	tt.Frame()

	// HideLabel omits the visible heading row (so the plot starts right at the top
	// container padding with no header height above it) while keeping the plot's
	// accessible label and unit intact.
	plot, ok := tt.AccessNamed("Hidden Plot Title")
	if !ok {
		t.Fatal("HideLabel=true dropped plot accessible label")
	}
	if plot.Role != ui.RoleGroup {
		t.Fatalf("HideLabel=true matched role %v, want RoleGroup", plot.Role)
	}
	if plot.Bounds.Y > 26 {
		t.Fatalf("HideLabel=true left unexpected header height above plot: plot.Bounds.Y=%.1f", plot.Bounds.Y)
	}
	anchorBefore, ok := tt.Find("BelowPlotAnchor")
	if !ok {
		t.Fatal("missing BelowPlotAnchor")
	}

	// Hover the center column (Thu): the compact readout must float inside the plot
	// without docking and shifting controls below the chart.
	thuSales, ok := tt.AccessNamed("Thu, Sales: 118")
	if !ok {
		t.Fatal("missing Thu Sales mark")
	}
	tt.MoveTo(ui.Point{X: thuSales.Bounds.X + thuSales.Bounds.W/2, Y: thuSales.Bounds.Y + thuSales.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	anchorAfter, ok := tt.Find("BelowPlotAnchor")
	if !ok {
		t.Fatal("missing BelowPlotAnchor after hover")
	}
	if math.Abs(float64(anchorAfter.Y-anchorBefore.Y)) > 0.5 {
		t.Fatalf("center-column hover shifted below-plot content from y=%.1f to y=%.1f (readout docked unexpectedly)", anchorBefore.Y, anchorAfter.Y)
	}
	plotAfter, ok := tt.AccessNamed("Hidden Plot Title")
	if !ok || !strings.Contains(plotAfter.Value, "tok") {
		t.Fatalf("HideLabel=true lost Unit in accessible readout: %q", plotAfter.Value)
	}
	if plot.Bounds.H <= 0 {
		t.Fatalf("invalid plot bounds: %+v", plot.Bounds)
	}
}

func TestBarChartSegmentedTinyMultiSegmentFloorBothOrientations(t *testing.T) {
	for _, horiz := range []bool{false, true} {
		name := "vertical"
		if horiz {
			name = "horizontal"
		}
		t.Run(name, func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "d1", Label: "Mon"}},
				Series: []chart.BarChartSeries{
					{ID: "a", Label: "Alpha", Values: []float64{1}},
					{ID: "b", Label: "Beta", Values: []float64{1}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			rng := chart.LineChartRange{Min: 0, Max: 1000}
			tt := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:         "TinyStack",
					Height:        220,
					Mode:          chart.BarStacked,
					Horizontal:    horiz,
					Segmented:     true,
					HideValueAxis: true,
					HideLegend:    true,
					HideHelp:      true,
					Range:         &rng,
					ReduceMotion:  true,
				})
			}, 360, 280)
			tt.Frame()
			tt.Frame()
			for _, label := range []string{"Mon, Alpha: 1", "Mon, Beta: 1"} {
				m, ok := tt.AccessNamed(label)
				if !ok {
					t.Fatalf("missing tiny segment %q", label)
				}
				extent := m.Bounds.H
				if horiz {
					extent = m.Bounds.W
				}
				if extent < 2.9 {
					t.Fatalf("tiny segment %q extent = %.2f DIP, want >= 3 DIP floor (horizontal=%t, bounds=%+v)", label, extent, horiz, m.Bounds)
				}
			}
		})
	}
}

func TestBarChartReadoutReflowsOnParentWidthChangeWithFixedWindow(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s1", Label: "Primary Source", Values: []float64{120, 90, 140}},
			{ID: "s2", Label: "Secondary Source", Values: []float64{80, 70, 60}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	state.Inspect("b")

	parentW := ui.NewSignal(float32(600))
	tt := newPlotTester(t, func() {
		ui.Column().Style(s.Width(parentW)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:              "ReflowPlot",
				Height:             220,
				Mode:               chart.BarStacked,
				Segmented:          true,
				HideLabel:          true,
				HideValueAxis:      true,
				HideLegend:         true,
				HideHelp:           true,
				ShowShares:         true,
				SortReadoutByValue: true,
				ReduceMotion:       true,
			})
			ui.Text("BelowReflow")
		})
	}, 1000, 600)
	tt.Frame()
	tt.Frame()
	wideAnchor, _ := tt.Find("BelowReflow")

	// Shrink parent container inside the exact same fixed window size; readout must dock cleanly inside parentW.
	parentW.Set(240)
	tt.Frame()
	tt.Frame()
	narrowAnchor, _ := tt.Find("BelowReflow")
	if narrowAnchor.Y <= wideAnchor.Y+20 {
		t.Fatalf("shrinking parent container from 600 to 240 did not dock readout: wideY=%.1f narrowY=%.1f", wideAnchor.Y, narrowAnchor.Y)
	}
	row, ok := tt.Find("Primary Source")
	if !ok || row.X+row.W > parentW.Peek()+1 {
		t.Fatalf("docked readout overflowed shrunk parent width %.0f: ok=%v row=%+v", parentW.Peek(), ok, row)
	}

	// Widen parent container back to 600 inside the same fixed window; readout must float again.
	parentW.Set(600)
	tt.Frame()
	tt.Frame()
	restoredAnchor, _ := tt.Find("BelowReflow")
	if math.Abs(float64(restoredAnchor.Y-wideAnchor.Y)) > 0.5 {
		t.Fatalf("widening parent container back to 600 left readout docked: wideY=%.1f restoredY=%.1f", wideAnchor.Y, restoredAnchor.Y)
	}
	if state.SelectedID() != "b" {
		t.Fatalf("inspection changed across parent width round-trip: %q", state.SelectedID())
	}
}

func TestBarChartRangeAndOrientationChangeWaitForSettleBeforeSegmentEmphasis(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "first", Label: "First"},
			{ID: "second", Label: "Second"},
		},
		Series: []chart.BarChartSeries{
			{ID: "low", Label: "Low", Values: []float64{40, 20}},
			{ID: "high", Label: "High", Values: []float64{60, 80}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rng := ui.NewSignal(&chart.LineChartRange{Min: 0, Max: 100})
	horiz := ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label:              "RangeMotion",
			Height:             240,
			Mode:               chart.BarStacked,
			HorizontalFunc:     horiz.Get,
			Segmented:          true,
			HideValueAxis:      true,
			HideLegend:         true,
			HideHelp:           true,
			RangeFunc:          rng.Get,
			ShowShares:         true,
			SortReadoutByValue: true,
		})
	}, 520, 340)
	tt.Advance(400 * time.Millisecond)

	// Place pointer inside the Low segment ([0, 40] on [0, 100], around y fraction 0.35 from bottom).
	lowMark, ok := tt.AccessNamed("First, Low: 40")
	if !ok {
		t.Fatal("missing First Low mark")
	}
	px := lowMark.Bounds.X + lowMark.Bounds.W/2
	py := lowMark.Bounds.Y + lowMark.Bounds.H*0.2
	tt.MoveTo(ui.Point{X: px, Y: py})
	tt.Frame()
	tt.Frame()

	lowLbl, _ := tt.Find("Low")
	highLbl, _ := tt.Find("High")
	imgBefore := tt.Image()
	if imgBefore.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2)) == imgBefore.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2)) {
		t.Fatal("expected Low row to be emphasized before range change")
	}

	// Change Range on the SAME snapshot ([0, 100] -> [0, 200]): at the stationary pointer
	// (0.35 of plot height), the destination geometry puts High there, NOT Low.
	// Immediately mid-transition, emphasis must suppress instead of prematurely jumping to High.
	rng.Set(&chart.LineChartRange{Min: 0, Max: 200})
	tt.Frame()
	lowLbl, _ = tt.Find("Low")
	highLbl, _ = tt.Find("High")
	imgMid := tt.Image()
	if imgMid.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2)) != imgMid.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2)) {
		t.Fatal("emphasis jumped immediately during Range transition instead of waiting for settle")
	}

	// After transition settles, stationary pointer must recover emphasis on High (now drawn at py).
	tt.Advance(400 * time.Millisecond)
	lowLbl, _ = tt.Find("Low")
	highLbl, _ = tt.Find("High")
	imgSettled := tt.Image()
	if imgSettled.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2)) == imgSettled.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2)) {
		t.Fatal("stationary pointer did not recover High row emphasis after Range transition settled")
	}

	// Flip orientation on the same snapshot: emphasis must suppress mid-transition as well.
	horiz.Set(true)
	tt.Frame()
	if state.SelectedID() != "" {
		lowLbl, okL := tt.Find("Low")
		highLbl, okH := tt.Find("High")
		if okL && okH {
			imgFlip := tt.Image()
			if imgFlip.RGBAAt(int(highLbl.X)-2, int(highLbl.Y+highLbl.H/2)) != imgFlip.RGBAAt(int(lowLbl.X)-2, int(lowLbl.Y+lowLbl.H/2)) {
				t.Fatal("emphasis did not suppress during orientation transition")
			}
		}
	}
}

func TestBarChartPressCaptureCanceledOnCategoryOrOrientationChange(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "mon", Label: "Mon"},
			{ID: "tue", Label: "Tue"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{40, 60}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	var activated []string
	horiz := ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label:          "PressCancel",
			Height:         200,
			Mode:           chart.BarStacked,
			HorizontalFunc: horiz.Get,
			Segmented:      true,
			ReduceMotion:   true,
			OnActivate:     func(id string) { activated = append(activated, id) },
		})
	}, 480, 300)
	tt.Frame()

	monMark, ok := tt.AccessNamed("Mon, S: 40")
	if !ok {
		t.Fatal("missing Mon mark")
	}
	px, py := monMark.Bounds.X+monMark.Bounds.W/2, monMark.Bounds.Y+monMark.Bounds.H/2

	// Press down on Mon, then swap categories before release: release must NOT activate the new category at px.
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "w1", Label: "W1"},
			{ID: "w2", Label: "W2"},
			{ID: "w3", Label: "W3"},
			{ID: "w4", Label: "W4"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{30, 50, 40, 20}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 0 {
		t.Fatalf("release after category set change unexpectedly activated %v", activated)
	}

	// Same-layout value refresh while held must still allow click activation.
	w1Mark, ok := tt.AccessNamed("W1, S: 30")
	if !ok {
		t.Fatal("missing W1 mark")
	}
	px, py = w1Mark.Bounds.X+w1Mark.Bounds.W/2, w1Mark.Bounds.Y+w1Mark.Bounds.H/2
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "w1", Label: "W1"},
			{ID: "w2", Label: "W2"},
			{ID: "w3", Label: "W3"},
			{ID: "w4", Label: "W4"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{35, 50, 40, 20}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 1 || activated[0] != "w1" {
		t.Fatalf("same-layout value refresh broke click activation: got %v, want [w1]", activated)
	}

	// Orientation flip while held must also cancel activation.
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	horiz.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 1 {
		t.Fatalf("release after orientation flip unexpectedly activated %v", activated)
	}
}
