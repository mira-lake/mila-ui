package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	nativechart "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestBarChartNormalizedExtremeReadingsAndMarks(t *testing.T) {
	for _, value := range []float64{1e307, math.SmallestNonzeroFloat64} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
				Series: []chart.BarChartSeries{
					{ID: "a", Label: "Input", Values: []float64{value}},
					{ID: "b", Label: "Output", Values: []float64{value}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			state.Inspect("a")
			format := func(v float64) string { return fmt.Sprintf("%.3g", v) }
			tt := ui.NewTester(func(c *ui.Context) {
				chart.BarChart(c, &state, chart.BarChartOptions{
					Label: "Shares", Mode: chart.BarNormalized, ReduceMotion: true, FormatValue: format,
				})
			}, 640, 450)
			for _, label := range []string{"Input", "Output"} {
				if want := label + "  " + format(value) + " · 50.0%"; !tt.HasText(want) {
					t.Errorf("normalized reading missing %q: %v", want, tt.Texts())
				}
				mark, ok := tt.Access("First, " + label + ": " + format(value))
				if !ok || !(mark.Bounds.H > 10 && mark.Bounds.H <= 250) {
					t.Errorf("normalized mark is not a finite half-stack: %+v, present=%t", mark.Bounds, ok)
				}
			}
		})
	}
}

func TestBarChartSubnormalAutomaticDomain(t *testing.T) {
	for _, value := range []float64{1e-310, -1e-310, math.SmallestNonzeroFloat64} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
				Series:     []chart.BarChartSeries{{ID: "a", Label: "Value", Values: []float64{value}}},
			}); err != nil {
				t.Fatal(err)
			}
			format := func(v float64) string { return fmt.Sprintf("%.3g", v) }
			tt := ui.NewTester(func(c *ui.Context) {
				chart.BarChart(c, &state, chart.BarChartOptions{Label: "Tiny", ReduceMotion: true, FormatValue: format})
			}, 640, 450)
			mark, ok := tt.Access("First, Value: " + format(value))
			if !ok || !(mark.Bounds.H > 10 && mark.Bounds.H <= 250) {
				t.Fatalf("supported nonzero value lost its bar: %+v, present=%t", mark.Bounds, ok)
			}
			if !tt.HasText(format(value + value*.1)) {
				t.Fatalf("automatic axis lost its finite endpoint: %v", tt.Texts())
			}
		})
	}
}

func TestBarChartRejectsUnsupportedSignedStackBounds(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}}}
	// The signed total stays zero, but each side exceeds numeric headroom.
	for i := range 20 {
		value := math.MaxFloat64 / 8
		if i%2 != 0 {
			value = -value
		}
		data.Series = append(data.Series, chart.BarChartSeries{
			ID: fmt.Sprint(i), Label: fmt.Sprint(i), Values: []float64{value},
		})
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{
			Label: "Signed", Mode: chart.BarStacked, HideLegend: true, ReduceMotion: true,
			FormatValue: func(v float64) string { return fmt.Sprintf("%.3g", v) },
		})
	}, 640, 450)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Signed"); ok {
		t.Fatal("unsupported signed stack rendered as a partial valid composition")
	}
	if !tt.HasText("当前组成无法绘制") {
		t.Fatal("unsupported composition was not distinguished from empty data", tt.Texts())
	}
}

func TestBarChartPointerAndKeyboardOwnership(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		for _, action := range []string{"layout", "click", "escape"} {
			t.Run(fmt.Sprintf("horizontal=%t/%s", horizontal, action), func(t *testing.T) {
				var state chart.BarChartState
				data := barData()
				data.Targets = nil
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				var left, top float32
				var activations []string
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).FillWidth().Padding(top, 0, 0, left).Children(func() {
						c.Key("chart")
						chart.BarChart(c, &state, chart.BarChartOptions{
							Label: "Ownership", Horizontal: horizontal, HideLegend: true, ReduceMotion: true,
							OnActivate: func(id string) { activations = append(activations, id) },
						})
					})
				}, 640, 500)
				plot, ok := tt.AccessByRole(ui.RoleGroup, "Ownership")
				if !ok {
					t.Fatal("plot missing")
				}
				x, y := plot.Bounds.X+plot.Bounds.W*.2, plot.Bounds.Y+plot.Bounds.H*.2
				tt.ClickAt(x, y)
				tt.Key(0, ui.KeyEnd)
				if state.SelectedID() != "c" {
					t.Fatal("End did not take ownership", state.SelectedID())
				}
				switch action {
				case "layout":
					left, top = 40, 30
					tt.Frame()
					if state.SelectedID() != "c" {
						t.Fatal("stationary pointer stole keyboard selection after layout", state.SelectedID())
					}
				case "click":
					activations = nil
					tt.ClickAt(x, y)
					if len(activations) != 1 || activations[0] != "a" {
						t.Fatalf("click did not activate the pointer's original category once: %v", activations)
					}
					tt.Key(0, ui.KeyEnd)
					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					if len(activations) != 2 || activations[1] != "c" {
						t.Fatalf("Enter did not activate the keyboard's category once: %v", activations)
					}
				case "escape":
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if state.SelectedID() != "" {
						t.Fatal("stationary pointer undid Escape", state.SelectedID())
					}
				}
			})
		}
	}
}

func TestBarChartAllHiddenDoesNotInventStackTotal(t *testing.T) {
	for _, mode := range []chart.BarChartMode{chart.BarStacked, chart.BarNormalized} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var state chart.BarChartState
			data := barData()
			data.Targets = nil
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			state.Inspect("a")
			state.SetSeriesVisible("s", false)
			tt := ui.NewTester(func(c *ui.Context) {
				chart.BarChart(c, &state, chart.BarChartOptions{Label: "Hidden", Mode: mode, ReduceMotion: true})
			}, 640, 450)
			if tt.HasText("合计  0") {
				t.Fatal("no visible observations were reported as a measured zero total")
			}
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Hidden")
			if !ok || strings.Contains(plot.Value, ": 0") {
				t.Fatal("all-hidden plot lost its distinct reading", plot)
			}
		})
	}
}

func TestBarChartInvalidRefreshRetainsObservationsTargetsAndVisibility(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*chart.BarChartSnapshot)
	}{
		{"empty category ID", func(d *chart.BarChartSnapshot) { d.Categories[0].ID = "" }},
		{"duplicate category ID", func(d *chart.BarChartSnapshot) { d.Categories[1].ID = "a" }},
		{"empty series ID", func(d *chart.BarChartSnapshot) { d.Series[0].ID = "" }},
		{"duplicate series ID", func(d *chart.BarChartSnapshot) { d.Series[1].ID = "s" }},
		{"short values", func(d *chart.BarChartSnapshot) { d.Series[0].Values = []float64{1} }},
		{"long values", func(d *chart.BarChartSnapshot) { d.Series[0].Values = []float64{1, 2, 3, 4} }},
		{"positive infinity", func(d *chart.BarChartSnapshot) { d.Series[0].Values[1] = math.Inf(1) }},
		{"negative infinity", func(d *chart.BarChartSnapshot) { d.Series[0].Values[1] = math.Inf(-1) }},
		{"unsupported magnitude", func(d *chart.BarChartSnapshot) { d.Series[0].Values[1] = math.MaxFloat64 }},
		{"absent target category", func(d *chart.BarChartSnapshot) { d.Targets[0].CategoryID = "absent" }},
		{"duplicate target", func(d *chart.BarChartSnapshot) { d.Targets = append(d.Targets, d.Targets[0]) }},
		{"missing target value", func(d *chart.BarChartSnapshot) { d.Targets[0].Value = math.NaN() }},
		{"infinite target value", func(d *chart.BarChartSnapshot) { d.Targets[0].Value = math.Inf(1) }},
		{"unsupported target", func(d *chart.BarChartSnapshot) { d.Targets[0].Value = math.MaxFloat64 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var state chart.BarChartState
			data := barData()
			data.Series = append(data.Series, chart.BarChartSeries{ID: "hidden", Label: "Hidden", Values: []float64{1, 2, 3}})
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			state.Inspect("a")
			state.SetSeriesVisible("hidden", false)
			tt := ui.NewTester(func(c *ui.Context) {
				chart.BarChart(c, &state, chart.BarChartOptions{Label: "Refresh", ReduceMotion: true})
			}, 640, 450)
			data.Categories[0].Label = "Replacement"
			data.Series[0].Values[0] = 99
			data.Targets[0].Value = 999
			test.mutate(&data)
			if err := state.Replace(data); err == nil {
				t.Fatal("invalid refresh was accepted")
			}
			tt.Frame()
			if state.SelectedID() != "a" || state.SeriesVisible("hidden") || !tt.HasText("Usage  10") || !tt.HasText("Goal  12") || tt.HasText("Replacement") {
				t.Fatal("invalid refresh changed accepted presentation", state.SelectedID(), tt.Texts())
			}
		})
	}
}

func TestBarChartMissingGroupedSlotAndVisibility(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}},
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "Input", Values: []float64{math.NaN(), 10}},
			{ID: "b", Label: "Output", Values: []float64{20, 20}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{Label: "Slots", ReduceMotion: true})
	}, 640, 450)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Slots")
	band := nativechart.NewBand("First", "Second").Padding(.3, .18).Band(0)
	for _, hide := range []bool{false, true, false} {
		state.SetSeriesVisible("a", !hide)
		tt.Frame()
		mark, ok := tt.Access("First, Output: 20")
		fraction := (band.Lo + band.Hi) / 2
		if !hide {
			fraction = band.Lo + (band.Hi-band.Lo)*.75
		}
		want := plot.Bounds.X + fraction*plot.Bounds.W
		if !ok || math.Abs(float64(mark.Bounds.X+mark.Bounds.W/2-want)) > 1 {
			t.Fatalf("missing value shifted another grouped slot, hidden=%t: %+v, want center=%g", hide, mark.Bounds, want)
		}
	}
}

func TestBarChartNormalizedVisibilityRangeAndTargetExclusion(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
		Series: []chart.BarChartSeries{
			{ID: "negative", Label: "Negative", Values: []float64{-1}},
			{ID: "positive", Label: "Positive", Values: []float64{4}},
		},
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("a")
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{
			Label: "Normalized", Mode: chart.BarNormalized, ReduceMotion: true,
			Range: &chart.LineChartRange{Min: 100, Max: 200},
		})
	}, 640, 450)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Normalized"); ok {
		t.Fatal("negative visible values were normalized")
	}
	state.SetSeriesVisible("negative", false)
	tt.Frame()
	if !tt.HasText("Positive  4 · 100.0%") || !tt.HasText("100%") || !tt.HasText("合计  4") {
		t.Fatal("visibility did not recover the percentage domain", tt.Texts())
	}
	data.Targets = []chart.BarChartTarget{{CategoryID: "a", Label: "Goal", Value: 6}}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Normalized"); ok {
		t.Fatal("original-unit target entered the normalized domain")
	}
	data.Targets = nil
	data.Series[1].Values[0] = 0
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Positive  0 · —") || !tt.HasText("合计  0") {
		t.Fatal("known zero lost its distinction from an undefined share", tt.Texts())
	}
}

func TestBarChartInspectCallbackCanRemoveSnapshot(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(fmt.Sprint(horizontal), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(barData()); err != nil {
				t.Fatal(err)
			}
			var inspected []string
			tt := ui.NewTester(func(c *ui.Context) {
				chart.BarChart(c, &state, chart.BarChartOptions{
					Label: "Lifetime", Horizontal: horizontal, HideLegend: true, ReduceMotion: true,
					OnInspect: func(id string) {
						inspected = append(inspected, id)
						if err := state.Replace(chart.BarChartSnapshot{}); err != nil {
							t.Fatal(err)
						}
					},
				})
			}, 640, 450)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			if len(inspected) != 1 || inspected[0] != "a" || state.SelectedID() != "" {
				t.Fatal("inspection callback retained stale category data or repeated", inspected, state.SelectedID())
			}
		})
	}
}

func TestBarChartOriginalIDsThroughReorderAndRemoval(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}},
		Series: []chart.BarChartSeries{
			{ID: "usage", Label: "Usage", Values: []float64{10, 20}},
			{ID: "hidden", Label: "Hidden", Values: []float64{1, 2}},
		},
		Targets: []chart.BarChartTarget{
			{CategoryID: "a", Label: "First goal", Value: 12},
			{CategoryID: "b", Label: "Second goal", Value: 24},
		},
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("a")
	state.SetSeriesVisible("hidden", false)
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{
			Label: "Identity", HideLegend: true, ReduceMotion: true,
			OnActivate: func(id string) { activated = append(activated, id) },
		})
	}, 640, 450)
	data.Categories[0], data.Categories[1] = data.Categories[1], data.Categories[0]
	for k := range data.Series {
		data.Series[k].Values[0], data.Series[k].Values[1] = data.Series[k].Values[1], data.Series[k].Values[0]
	}
	data.Series[0], data.Series[1] = data.Series[1], data.Series[0]
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if state.SelectedID() != "a" || state.SeriesVisible("hidden") || !tt.HasText("Usage  10") || !tt.HasText("First goal  12") || len(activated) != 1 || activated[0] != "a" {
		t.Fatal("reorder changed original associations", state.SelectedID(), activated, tt.Texts())
	}
	data.Categories = data.Categories[:1]
	for k := range data.Series {
		data.Series[k].Values = data.Series[k].Values[:1]
	}
	data.Targets = data.Targets[1:]
	data.Series = data.Series[1:]
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.SelectedID() != "" || state.Inspect("a") || tt.HasText("First goal") {
		t.Fatal("removed category retained inspection or target data", tt.Texts())
	}
	data.Series = append(data.Series, chart.BarChartSeries{ID: "hidden", Label: "Hidden", Values: []float64{2}})
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	if !state.SeriesVisible("hidden") {
		t.Fatal("removed series retained its former hidden state after reintroduction")
	}
}

func TestBarChartSignedStacksAndVisibleTargetDomain(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
		Series: []chart.BarChartSeries{
			{ID: "p", Label: "Positive", Values: []float64{10}},
			{ID: "n", Label: "Negative", Values: []float64{-3}},
			{ID: "p2", Label: "Positive two", Values: []float64{8}},
			{ID: "n2", Label: "Negative two", Values: []float64{-2}},
		},
		Targets: []chart.BarChartTarget{{CategoryID: "a", Label: "Goal", Value: 40}},
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("a")
	var domain *chart.LineChartRange
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{
			Label: "Signed", Mode: chart.BarStacked, ReduceMotion: true, Range: domain,
		})
	}, 640, 450)
	p, pok := tt.Access("First, Positive: 10")
	p2, p2ok := tt.Access("First, Positive two: 8")
	n, nok := tt.Access("First, Negative: -3")
	n2, n2ok := tt.Access("First, Negative two: -2")
	goal, gok := tt.Access("Goal: 40")
	if !pok || !p2ok || !nok || !n2ok || !gok || !tt.HasText("合计  13") {
		t.Fatal("signed components or known target missing", tt.Texts())
	}
	if math.Abs(float64(p2.Bounds.Y+p2.Bounds.H-p.Bounds.Y)) > 1 || math.Abs(float64(n.Bounds.Y+n.Bounds.H-n2.Bounds.Y)) > 1 || goal.Bounds.Y >= p2.Bounds.Y {
		t.Fatal("positive/negative stacks or target domain disagree", p.Bounds, p2.Bounds, n.Bounds, n2.Bounds, goal.Bounds)
	}
	state.SetSeriesVisible("p2", false)
	tt.Frame()
	if !tt.HasText("合计  5") {
		t.Fatal("hidden component stayed in signed total", tt.Texts())
	}
	domain = &chart.LineChartRange{Min: -10, Max: 20}
	tt.Frame()
	if _, ok := tt.Access("Goal: 40"); ok {
		t.Fatal("out-of-range target was drawn inside explicit domain")
	}
	if !tt.HasText("Goal  40") {
		t.Fatal("explicit domain changed the target observation", tt.Texts())
	}
}

func TestBarChartActivationUsesEnterNotSpace(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &state, chart.BarChartOptions{
			HideLegend: true, ReduceMotion: true,
			OnActivate: func(id string) { activated = append(activated, id) },
		})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if len(activated) != 0 {
		t.Fatal("Space invoked a chart activation", activated)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(activated) != 1 || activated[0] != "a" {
		t.Fatal("Enter did not invoke exactly one activation", activated)
	}
}
