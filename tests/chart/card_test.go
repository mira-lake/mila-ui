package chart_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestChartCardSameFrameHighlightAndToggle(t *testing.T) {
	var bar chart.BarChartState
	if err := bar.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "mon", Label: "Mon"},
			{ID: "tue", Label: "Tue"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s1", Label: "Alpha", Values: []float64{60, 40}},
			{ID: "s2", Label: "Beta", Values: []float64{30, 50}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var seenHighlight string
	var toggleCalls []string
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		series := []chart.ChartCardSeries{
			{ID: "s1", Label: "Alpha", Value: "100", Color: bar.SeriesColor(c.Theme(), "s1"), Inactive: !bar.SeriesVisible("s1")},
			{ID: "s2", Label: "Beta", Value: "80", Color: bar.SeriesColor(c.Theme(), "s2"), Inactive: !bar.SeriesVisible("s2")},
		}
		chart.ChartCard(c, chart.ChartCardOptions{
			Title:        "Daily spend",
			Subtitle:     "7 days",
			Metric:       "180",
			MetricValue:  180,
			MetricUnit:   "units",
			Width:        400,
			Disabled:     disabled,
			ReduceMotion: true,
			Series:       series,
			OnSeriesToggle: func(id string, vis bool) {
				bar.SetSeriesVisible(id, vis)
				if vis {
					toggleCalls = append(toggleCalls, id+":on")
				} else {
					toggleCalls = append(toggleCalls, id+":off")
				}
			},
		}, func(scope chart.ChartCardScope) {
			seenHighlight = scope.HighlightedSeriesID
			chart.BarChart(c, &bar, chart.BarChartOptions{
				Label:              "Spend bars",
				Height:             150,
				Mode:               chart.BarStacked,
				Segmented:          true,
				HideLegend:         true,
				HideValueAxis:      true,
				HideHelp:           true,
				ShowShares:         true,
				SortReadoutByValue: true,
				HighlightSeriesID:  scope.HighlightedSeriesID,
				ReduceMotion:       true,
			})
		})
	}, 520, 520)

	// Hover Beta row -> body receives HighlightedSeriesID="s2" on the very same frame without extra invalidation.
	betaRow, ok := tt.Access("Beta")
	if !ok {
		t.Fatal("missing Beta series row")
	}
	tt.Move(betaRow.Bounds.X+betaRow.Bounds.W/2, betaRow.Bounds.Y+betaRow.Bounds.H/2)
	if seenHighlight != "s2" {
		t.Fatalf("same-frame HighlightedSeriesID = %q, want s2", seenHighlight)
	}

	// Click Beta row -> toggles Beta inactive and clears highlight for inactive series.
	tt.ClickAt(betaRow.Bounds.X+betaRow.Bounds.W/2, betaRow.Bounds.Y+betaRow.Bounds.H/2)
	if bar.SeriesVisible("s2") {
		t.Fatal("clicking Beta row did not toggle series inactive")
	}
	if len(toggleCalls) != 1 || toggleCalls[0] != "s2:off" {
		t.Fatalf("toggleCalls = %v, want [s2:off]", toggleCalls)
	}
	if seenHighlight != "" {
		t.Fatalf("inactive series must not highlight chart: got %q", seenHighlight)
	}

	// Hover Alpha row, then disable card -> highlight clears immediately.
	alphaRow, ok := tt.Access("Alpha")
	if !ok {
		t.Fatal("missing Alpha series row")
	}
	tt.Move(alphaRow.Bounds.X+alphaRow.Bounds.W/2, alphaRow.Bounds.Y+alphaRow.Bounds.H/2)
	if seenHighlight != "s1" {
		t.Fatalf("hovering Alpha gave %q, want s1", seenHighlight)
	}
	disabled = true
	tt.Frame()
	if seenHighlight != "" {
		t.Fatalf("disabled ChartCard retained highlight %q", seenHighlight)
	}
}

func TestChartCardDetailsEscapeScopingAndReduceMotion(t *testing.T) {
	var bar chart.BarChartState
	if err := bar.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "d1", Label: "Mon"}, {ID: "d2", Label: "Tue"}},
		Series:     []chart.BarChartSeries{{ID: "a", Label: "Alpha", Values: []float64{20, 30}}},
	}); err != nil {
		t.Fatal(err)
	}
	expanded := false
	reduceMotion := true
	tt := ui.NewTester(func(c *ui.Context) {
		chart.ChartCard(c, chart.ChartCardOptions{
			Title:           "Summary card",
			Metric:          "50",
			MetricValue:     50,
			Width:           400,
			ReduceMotion:    reduceMotion,
			DetailsLabel:    "Details",
			DetailsExpanded: &expanded,
			Details: func() {
				ui.ButtonBase(c).Label("Inspect log").Children(func() {
					ui.Text(c, "Peak day: Tue")
				})
			},
		}, func(scope chart.ChartCardScope) {
			chart.BarChart(c, &bar, chart.BarChartOptions{
				Label:             "Card plot",
				Height:            140,
				Mode:              chart.BarStacked,
				Segmented:         true,
				HideLegend:        true,
				HideValueAxis:     true,
				HideHelp:          true,
				HighlightSeriesID: scope.HighlightedSeriesID,
				ReduceMotion:      reduceMotion,
			})
		})
	}, 520, 560)

	// Closed initially: Details content hidden, disclosure expanded=false.
	trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "Details")
	if !ok || trigger.Expanded {
		t.Fatalf("details disclosure missing or unexpectedly expanded: ok=%v %+v", ok, trigger)
	}
	if tt.HasText("Peak day: Tue") {
		t.Fatal("collapsed details content should be hidden")
	}

	// Click trigger with ReduceMotion=true -> snaps open immediately on same frame.
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	if !expanded || !tt.HasText("Peak day: Tue") {
		t.Fatalf("ReduceMotion open did not snap immediately: expanded=%t texts=%v", expanded, tt.Texts())
	}

	// Focus chart plot above and inspect a day; pressing Escape clears chart inspection WITHOUT folding Details.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Card plot")
	if !ok {
		t.Fatal("missing chart plot")
	}
	tt.ClickAt(plot.Bounds.X+plot.Bounds.W*0.25, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Key(0, ui.KeyHome)
	if bar.SelectedID() != "d1" {
		t.Fatalf("expected d1 selected, got %q", bar.SelectedID())
	}
	tt.Key(0, ui.KeyEscape)
	if bar.SelectedID() != "" {
		t.Fatalf("Escape did not clear chart inspection: %q", bar.SelectedID())
	}
	if !expanded {
		t.Fatal("Escape inside chart plot must not collapse ChartCard Details")
	}
	// A second Escape while focus is still on the chart plot must still NOT collapse Details.
	tt.Key(0, ui.KeyEscape)
	if !expanded {
		t.Fatal("second Escape outside Details must not collapse ChartCard Details")
	}

	// Move focus inside Details panel and press Escape -> collapses Details and restores focus to Details trigger.
	innerBtn, ok := tt.Access("Inspect log")
	if !ok {
		t.Fatal("missing inner focusable button inside Details")
	}
	tt.ClickAt(innerBtn.Bounds.X+innerBtn.Bounds.W/2, innerBtn.Bounds.Y+innerBtn.Bounds.H/2)
	tt.Key(0, ui.KeyEscape)
	if expanded {
		t.Fatal("Escape inside Details did not collapse Details")
	}
	trigger, ok = tt.AccessByRole(ui.RoleDisclosure, "Details")
	if !ok || !trigger.Focused {
		t.Fatalf("Escape collapse did not restore focus to Details trigger: ok=%v focused=%t", ok, trigger.Focused)
	}
}

func TestChartCardAppearancesStaticSeriesAndNilDetailsBinding(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				chart.ChartCard(c, chart.ChartCardOptions{
					Title:       "Static card",
					Subtitle:    "Unknown metric",
					Metric:      "—",
					MetricValue: math.NaN(),
					Series: []chart.ChartCardSeries{
						{ID: "a", Label: "First", Value: "120"},
						{ID: "b", Label: "Second", Value: "40", Inactive: true},
					},
					Details: func() {
						ui.Text(c, "Always open detail")
					},
				}, func(_ chart.ChartCardScope) {
					ui.Box(c).FillWidth().Height(80)
				})
			}, 420, 420)
			tt.Advance(50 * time.Millisecond)
			if !tt.HasText("Static card") || !tt.HasText("Always open detail") || !tt.HasText("First") {
				t.Fatalf("missing expected texts in %s mode: %v", mode, tt.Texts())
			}
			// Static Details (nil DetailsExpanded) must not render a disclosure button.
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Details"); ok {
				t.Fatal("nil DetailsExpanded must not create a disclosure trigger")
			}
		})
	}
}

func TestChartCardSeriesKeyIsolationAndReorder(t *testing.T) {
	rows := []chart.ChartCardSeries{
		{ID: "", Label: "Anon0", Value: "10"},
		{ID: "series-0", Label: "NamedSeries0", Value: "20"},
		{ID: "a", Label: "FirstA", Value: "30"},
		{ID: "a", Label: "SecondA", Value: "40"},
		{ID: "a#1", Label: "LiteralAHash1", Value: "50"},
	}
	var toggled []string
	tt := ui.NewTester(func(c *ui.Context) {
		chart.ChartCard(c, chart.ChartCardOptions{
			Title:        "Key isolation",
			Width:        400,
			ReduceMotion: true,
			Series:       rows,
			OnSeriesToggle: func(id string, vis bool) {
				toggled = append(toggled, id)
			},
		}, func(_ chart.ChartCardScope) {
			ui.Box(c).FillWidth().Height(60)
		})
	}, 480, 480)
	tt.Frame()

	for _, want := range []string{"Anon0", "NamedSeries0", "FirstA", "SecondA", "LiteralAHash1"} {
		if _, ok := tt.Access(want); !ok {
			t.Fatalf("missing series row %q (key collision?)", want)
		}
	}
	literalRow, _ := tt.Access("LiteralAHash1")
	tt.ClickAt(literalRow.Bounds.X+literalRow.Bounds.W/2, literalRow.Bounds.Y+literalRow.Bounds.H/2)
	if len(toggled) != 1 || toggled[0] != "a#1" {
		t.Fatalf("clicking a#1 toggled %v, want [a#1]", toggled)
	}

	// Reorder and drop rows without panic or stale identity.
	rows = []chart.ChartCardSeries{
		{ID: "a#1", Label: "LiteralAHash1", Value: "50"},
		{ID: "series-0", Label: "NamedSeries0", Value: "20"},
	}
	tt.Frame()
	namedRow, ok := tt.Access("NamedSeries0")
	if !ok {
		t.Fatal("missing NamedSeries0 after reorder")
	}
	tt.ClickAt(namedRow.Bounds.X+namedRow.Bounds.W/2, namedRow.Bounds.Y+namedRow.Bounds.H/2)
	if len(toggled) != 2 || toggled[1] != "series-0" {
		t.Fatalf("after reorder toggled = %v, want [a#1 series-0]", toggled)
	}
}
