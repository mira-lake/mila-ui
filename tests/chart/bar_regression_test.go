package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativechart "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBarChartNormalizedExtremeReadingsAndMarks(t *testing.T) {
	const tiny = math.SmallestNonzeroFloat64
	for _, tc := range []struct {
		name       string
		values     [2]float64
		shares     [2]float32
		shareTexts [2]string
	}{
		{"large", [2]float64{1e307, 1e307}, [2]float32{.5, .5}, [2]string{"50.0%", "50.0%"}},
		{"subnormal halves", [2]float64{tiny, tiny}, [2]float32{.5, .5}, [2]string{"50.0%", "50.0%"}},
		{"subnormal thirds", [2]float64{tiny, 2 * tiny}, [2]float32{1.0 / 3, 2.0 / 3}, [2]string{"33.3%", "66.7%"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
				Series: []chart.BarChartSeries{
					{ID: "a", Label: "Input", Values: []float64{tc.values[0]}},
					{ID: "b", Label: "Output", Values: []float64{tc.values[1]}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			state.Inspect("a")
			format := func(v float64) string { return fmt.Sprintf("%.3g", v) }
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label: prop.Str("Shares"), Mode: chart.BarNormalized, FormatValue: format,
				})
			}, 640, 450)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Shares")
			if !ok || plot.Bounds.H <= 0 {
				t.Fatalf("missing plot: %+v", plot)
			}
			bottom := plot.Bounds.Y + plot.Bounds.H
			for k, label := range []string{"Input", "Output"} {
				original := format(tc.values[k])
				if want := original + " · " + tc.shareTexts[k]; !hasReadoutPair(tt, label, want) {
					t.Errorf("normalized reading missing %q %q: %v", label, want, tt.Texts())
				}
				mark, ok := tt.AccessNamed("First, " + label + ": " + original)
				wantHeight := tc.shares[k] * plot.Bounds.H
				if !ok || !(math.Abs(float64(mark.Bounds.H-wantHeight)) <= 1 &&
					math.Abs(float64(mark.Bounds.Y+mark.Bounds.H-bottom)) <= 1) {
					t.Errorf("%s mark bounds %+v, want height %g ending at %g", label, mark.Bounds, wantHeight, bottom)
				}
				bottom -= wantHeight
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
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Tiny"), FormatValue: format})
			}, 640, 450)
			mark, ok := tt.AccessNamed("First, Value: " + format(value))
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
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label: prop.Str("Signed"), Mode: chart.BarStacked, HideLegend: true,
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

func TestBarChartIncompleteStackKeepsCompleteCategories(t *testing.T) {
	var state chart.BarChartState
	const large = math.MaxFloat64 / 8
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "gap", Label: "Missing"}, {ID: "complete", Label: "Complete"}},
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "Input", Values: []float64{large, 1}},
			{ID: "b", Label: "Output", Values: []float64{large, 2}},
			{ID: "c", Label: "Other", Values: []float64{math.NaN(), 3}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Mode: chart.BarStacked, FormatValue: func(v float64) string { return fmt.Sprintf("%.3g", v) },
		})
	}, 640, 450)
	for _, name := range []string{"Complete, Input: 1", "Complete, Output: 2", "Complete, Other: 3"} {
		if mark, ok := tt.AccessNamed(name); !ok || mark.Bounds.H <= 0 {
			t.Errorf("complete category lost its mark %q: %+v", name, mark.Bounds)
		}
	}
	if _, ok := tt.AccessNamed(fmt.Sprintf("Missing, Input: %.3g", large)); ok {
		t.Fatal("incomplete category rendered a partial stack")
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
				tt := newReducedPlotTester(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(top, 0, 0, left)).Children(func() {

						chart.BarChart(&state, chart.BarChartOptions{
							Label: prop.Str("Ownership"), Horizontal: horizontal, HideLegend: true,
							OnActivate: func(id string) { activations = append(activations, id) },
						})
					})
				}, 640, 500)
				plot, ok := tt.AccessByRole(ui.RoleGroup, "Ownership")
				if !ok {
					t.Fatal("plot missing")
				}
				x, y := plot.Bounds.X+plot.Bounds.W*.2, plot.Bounds.Y+plot.Bounds.H*.2
				tt.ClickAt(ui.Point{X: x, Y: y})
				tt.Key(0, ui.KeyEnd)
				if state.InspectedID() != "c" {
					t.Fatal("End did not take ownership", state.InspectedID())
				}
				switch action {
				case "layout":
					left, top = 40, 30
					tt.Frame()
					if state.InspectedID() != "c" {
						t.Fatal("stationary pointer stole keyboard selection after layout", state.InspectedID())
					}
				case "click":
					activations = nil
					tt.ClickAt(ui.Point{X: x, Y: y})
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
					if state.InspectedID() != "" {
						t.Fatal("stationary pointer undid Escape", state.InspectedID())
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
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Hidden"), Mode: mode})
			}, 640, 450)
			if hasReadoutPair(tt, "合计", "0") {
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
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Refresh")})
			}, 640, 450)
			data.Categories[0].Label = "Replacement"
			data.Series[0].Values[0] = 99
			data.Targets[0].Value = 999
			test.mutate(&data)
			if err := state.Replace(data); err == nil {
				t.Fatal("invalid refresh was accepted")
			}
			tt.Frame()
			if state.InspectedID() != "a" || state.SeriesVisible("hidden") || !hasReadoutPair(tt, "Usage", "10") || !hasReadoutPair(tt, "Goal", "12") || tt.HasText("Replacement") {
				t.Fatal("invalid refresh changed accepted presentation", state.InspectedID(), tt.Texts())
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
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Slots")})
	}, 640, 450)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Slots")
	band := nativechart.NewBand("First", "Second").Padding(.3, .18).Band(0)
	for _, hide := range []bool{false, true, false} {
		state.SetSeriesVisible("a", !hide)
		tt.Frame()
		mark, ok := tt.AccessNamed("First, Output: 20")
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
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label: prop.Str("Normalized"), Mode: chart.BarNormalized,
			Range: staticRange(&chart.LineChartRange{Min: 100, Max: 200}),
		})
	}, 640, 450)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Normalized"); ok {
		t.Fatal("negative visible values were normalized")
	}
	state.SetSeriesVisible("negative", false)
	tt.Frame()
	if !hasReadoutPair(tt, "Positive", "4 · 100.0%") || !tt.HasText("100%") || !hasReadoutPair(tt, "合计", "4") {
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
	if !hasReadoutPair(tt, "Positive", "0 · —") || !hasReadoutPair(tt, "合计", "0") {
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
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label: prop.Str("Lifetime"), Horizontal: horizontal, HideLegend: true,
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
			if len(inspected) != 1 || inspected[0] != "a" || state.InspectedID() != "" {
				t.Fatal("inspection callback retained stale category data or repeated", inspected, state.InspectedID())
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
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label: prop.Str("Identity"), HideLegend: true,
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
	if state.InspectedID() != "a" || state.SeriesVisible("hidden") || !hasReadoutPair(tt, "Usage", "10") || !hasReadoutPair(tt, "First goal", "12") || len(activated) != 1 || activated[0] != "a" {
		t.Fatal("reorder changed original associations", state.InspectedID(), activated, tt.Texts())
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
	if state.InspectedID() != "" || state.Inspect("a") || tt.HasText("First goal") {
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
	domain := ui.NewSignal[*chart.LineChartRange](nil)
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label: prop.Str("Signed"), Mode: chart.BarStacked, Range: domain.Get,
		})
	}, 640, 450)
	p, pok := tt.AccessNamed("First, Positive: 10")
	p2, p2ok := tt.AccessNamed("First, Positive two: 8")
	n, nok := tt.AccessNamed("First, Negative: -3")
	n2, n2ok := tt.AccessNamed("First, Negative two: -2")
	goal, gok := tt.AccessNamed("Goal: 40")
	if !pok || !p2ok || !nok || !n2ok || !gok || !hasReadoutPair(tt, "合计", "13") {
		t.Fatal("signed components or known target missing", tt.Texts())
	}
	if math.Abs(float64(p2.Bounds.Y+p2.Bounds.H-p.Bounds.Y)) > 1 || math.Abs(float64(n.Bounds.Y+n.Bounds.H-n2.Bounds.Y)) > 1 || goal.Bounds.Y >= p2.Bounds.Y {
		t.Fatal("positive/negative stacks or target domain disagree", p.Bounds, p2.Bounds, n.Bounds, n2.Bounds, goal.Bounds)
	}
	state.SetSeriesVisible("p2", false)
	tt.Frame()
	if !hasReadoutPair(tt, "合计", "5") {
		t.Fatal("hidden component stayed in signed total", tt.Texts())
	}
	domain.Set(&chart.LineChartRange{Min: -10, Max: 20})
	tt.Frame()
	if _, ok := tt.AccessNamed("Goal: 40"); ok {
		t.Fatal("out-of-range target was drawn inside explicit domain")
	}
	if !hasReadoutPair(tt, "Goal", "40") {
		t.Fatal("explicit domain changed the target observation", tt.Texts())
	}
}

func TestBarChartActivationUsesEnterNotSpace(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			HideLegend: true,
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

func TestBarChartScaledPlotUsesLocalCategoryAxis(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(fmt.Sprintf("horizontal=%t", horizontal), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(barData()); err != nil {
				t.Fatal(err)
			}
			var activated string
			scale := float32(.5)
			tt := newReducedPlotTester(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Style(s.Scale(scale)).Children(func() {
					chart.BarChart(&state, chart.BarChartOptions{
						Label: prop.Str("Scaled usage"), Horizontal: horizontal, HideLegend: true,
						OnActivate: func(id string) { activated = id },
					})
				})
			}, 640, 500)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Scaled usage")
			if !ok {
				t.Fatal("plot missing")
			}
			r := plot.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W*.28, Y: r.Y + r.H*.28})
			if state.InspectedID() != "a" || activated != "a" {
				t.Errorf("first band selected %q and activated %q", state.InspectedID(), activated)
			}
			tt.Key(0, ui.KeyEnd)
			for _, next := range []float32{.6, .57, .55} {
				scale = next
				tt.Frame()
				tt.Frame()
				if state.InspectedID() != "c" {
					t.Fatalf("changing host scale to %g replaced keyboard inspection with %q", scale, state.InspectedID())
				}
			}
		})
	}
}

func TestBarChartHeldPointerYieldsToKeyboard(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	var activated string
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label: prop.Str("Usage"), HideLegend: true,
			OnActivate: func(id string) { activated = id },
		})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	x, y := plot.Bounds.X+10, plot.Bounds.Y+30
	tt.Press(ui.Point{X: x, Y: y}, 0)
	if state.InspectedID() != "a" {
		t.Fatal("first press did not inspect the first category", state.InspectedID())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if state.InspectedID() != "c" {
		t.Errorf("held press replaced keyboard inspection with %q", state.InspectedID())
	}
	tt.Release(ui.Point{X: x, Y: y})
	if activated != "a" {
		t.Errorf("pointer release activated %q instead of its category", activated)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	if state.InspectedID() != "a" {
		t.Errorf("fresh press did not retake inspection: %q", state.InspectedID())
	}
	tt.Release(ui.Point{X: x, Y: y})
}

func TestBarChartEscapeYieldsAfterClearingInspection(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	escapes := 0
	tt := newReducedPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		chart.BarChart(&state, chart.BarChartOptions{HideLegend: true})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if state.InspectedID() != "a" {
		t.Fatal("Home did not inspect the first category")
	}
	tt.Key(0, ui.KeyEscape)
	if state.InspectedID() != "" || escapes != 0 {
		t.Fatalf("Escape failed to clear local inspection: selected %q, host calls %d", state.InspectedID(), escapes)
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatalf("chart intercepted Escape with nothing selected: host calls %d", escapes)
	}
}

func TestBarChartRebindKeepsIncomingStateUnderSameKey(t *testing.T) {
	var first, second chart.BarChartState
	data := barData()
	if err := first.Replace(data); err != nil {
		t.Fatal(err)
	}
	data.Series[0].Values[1] = 5
	data.Targets = []chart.BarChartTarget{{CategoryID: "b", Label: "New goal", Value: 12}}
	if err := second.Replace(data); err != nil {
		t.Fatal(err)
	}
	second.Inspect("b")
	state := ui.NewSignal(&first)
	var top float32
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(state.Get, func(state *chart.BarChartState) {
			ui.Column().Style(s.Width(s.Fill), s.Padding(top, 0, 0, 0)).Children(func() {

				chart.BarChart(state, chart.BarChartOptions{
					Label: prop.Str("Usage"), HideLegend: true,
					Range: staticRange(&chart.LineChartRange{Min: 0, Max: 15}),
				})
			})
		})
	}, 640, 500)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	tt.ClickAt(ui.Point{X: plot.Bounds.X + 10, Y: plot.Bounds.Y + 10})
	if first.InspectedID() != "a" {
		t.Fatal("first chart did not track the pointer")
	}
	top = 70
	state.Set(&second)
	tt.Frame()
	tt.Frame()
	mark, ok := tt.AccessNamed("Second, Usage: 5")
	if second.InspectedID() != "b" || !ok || mark.Bounds.H < 10 || !hasReadoutPair(tt, "New goal", "12") {
		t.Errorf("same key reused prior inspection or geometry: selected %q, mark %+v, labels %v", second.InspectedID(), mark.Bounds, tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	if first.InspectedID() != "a" || second.InspectedID() != "c" {
		t.Errorf("retained focus did not control the incoming state only: %q, %q", first.InspectedID(), second.InspectedID())
	}
}

func TestBarChartNormalizedIgnoresOriginalUnitRange(t *testing.T) {
	var state chart.BarChartState
	data := barData()
	data.Targets = nil
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("a")
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Mode:  chart.BarNormalized,
			Range: staticRange(&chart.LineChartRange{Min: 40, Max: 30}),
		})
	}, 640, 450)
	if !tt.HasText("100%") || !hasReadoutPair(tt, "Usage", "10 · 100.0%") {
		t.Fatal("unused original-unit range displaced the percentage domain", tt.Texts())
	}
}

func TestBarChartExtremeDefaultTicksKeepPlotUsable(t *testing.T) {
	for _, value := range []float64{1e307, 1e-120} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			var state chart.BarChartState
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}},
				Series:     []chart.BarChartSeries{{ID: "s", Label: "Usage", Values: []float64{value}}},
			}); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Usage"), HideLegend: true})
			}, 640, 450)
			plot, plotOK := tt.AccessByRole(ui.RoleGroup, "Usage")
			mark, markOK := tt.AccessNamed(fmt.Sprintf("First, Usage: %g", value))
			if !plotOK || plot.Bounds.W < 100 || !markOK || mark.Bounds.H < 10 {
				t.Fatalf("supported value squeezed the plot or erased the bar: %+v, %+v", plot.Bounds, mark.Bounds)
			}
		})
	}
}

func TestBarChartOLEDSeriesColor(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "day", Label: "Day"}},
		Series:     []chart.BarChartSeries{{ID: "auto", Label: "Default", Values: []float64{20}}, {ID: "host", Label: "Custom", Color: s.Hex("#bb6633"), Values: []float64{18}}},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(a.Theme)
		chart.BarChart(&state, chart.BarChartOptions{FormatValue: func(v float64) string { return fmt.Sprint(v) }})
	}, 640, 420)
	for _, label := range []string{"Day, Default: 20", "Day, Custom: 18"} {
		mark, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("missing observation %s", label)
		}
		r := mark.Bounds
		px := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
		if label == "Day, Default: 20" && !(px.B > px.G && px.G > px.R) {
			t.Errorf("default series lost its blue on black: %v", px)
		}
		if label == "Day, Custom: 18" && !(px.R == 0xbb && px.G == 0x66 && px.B == 0x33) {
			t.Errorf("host color changed: %v", px)
		}
	}
}

func TestBarChartReadoutClearsSelectedBand(t *testing.T) {
	for _, viewport := range []struct {
		width      int
		horizontal bool
	}{{480, false}, {165, false}, {165, true}} {
		t.Run(fmt.Sprintf("width=%d/horizontal=%t", viewport.width, viewport.horizontal), func(t *testing.T) {
			var state chart.BarChartState
			data := barData()
			data.Targets = nil
			data.Series[0].Values = []float64{100, 100, 100}
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label: prop.Str("Plot"), Horizontal: viewport.horizontal, HideLegend: true,
					Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
				})
			}, float32(viewport.width), 500)
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			key := ui.KeyRight
			if viewport.horizontal {
				key = ui.KeyDown
			}
			tt.Key(0, key)
			check := func(width int, docked bool) {
				t.Helper()
				plot, plotOK := tt.AccessByRole(ui.RoleGroup, "Plot")
				mark, markOK := tt.AccessNamed("Second, Usage: 100")
				row, rowOK := tt.Find("Usage")
				if state.InspectedID() != "b" || !plotOK || !markOK || !rowOK || row.W <= 0 {
					t.Fatalf("missing selected mark or readout: selection=%q, plot=%+v, mark=%+v, row=%+v", state.InspectedID(), plot.Bounds, mark.Bounds, row)
				}
				bar := mark.Bounds
				if row.X < bar.X+bar.W && row.X+row.W > bar.X && row.Y < bar.Y+bar.H && row.Y+row.H > bar.Y {
					t.Errorf("readout row %+v overlaps selected bar %+v", row, bar)
				}
				if (row.Y >= plot.Bounds.Y+plot.Bounds.H) != docked || row.X < 0 || row.X+row.W > float32(width) {
					t.Errorf("readout row %+v should be within viewport width %d (docked=%t, plot=%+v)", row, width, docked, plot.Bounds)
				}
			}
			check(viewport.width, viewport.width == 165)
			if viewport.width == 480 {
				tt.Resize(float32(165), float32(500))
				tt.Frame()
				tt.Frame()
				check(165, true)
				tt.Resize(float32(480), float32(500))
				tt.Frame()
				tt.Frame()
				check(480, false)
			}
		})
	}
}

func TestBarChartStackCapsFollowVisibleSeriesOrder(t *testing.T) {
	for _, mode := range []chart.BarChartMode{chart.BarStacked, chart.BarNormalized} {
		for _, horizontal := range []bool{false, true} {
			t.Run(fmt.Sprintf("mode=%d/horizontal=%t", mode, horizontal), func(t *testing.T) {
				var state chart.BarChartState
				data := chart.BarChartSnapshot{
					Categories: []chart.BarChartCategory{{ID: "full", Label: "Full"}, {ID: "gap", Label: "Gap"}},
					Series: []chart.BarChartSeries{
						{ID: "first", Label: "First", Values: []float64{12, math.NaN()}},
						{ID: "last", Label: "Last", Values: []float64{18, 18}},
						{ID: "zero", Label: "Zero", Values: []float64{0, 0}},
					},
				}
				if mode == chart.BarStacked {
					data.Series = append(data.Series,
						chart.BarChartSeries{ID: "inner-negative", Label: "Inner negative", Values: []float64{-8, -8}},
						chart.BarChartSeries{ID: "outer-negative", Label: "Outer negative", Values: []float64{-13, -13}},
					)
				}
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				tt := newReducedPlotTester(t, func() {
					chart.BarChart(&state, chart.BarChartOptions{Mode: mode, Horizontal: horizontal})
				}, 640, 450)
				check := func(label string, rounded [4]bool) {
					t.Helper()
					mark, ok := tt.AccessNamed(label)
					r := mark.Bounds
					if !ok || r.W < 8 || r.H < 8 {
						t.Fatalf("missing bar %q: %+v", label, r)
					}
					img := tt.Image()
					center := img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
					left, right := int(math.Ceil(float64(r.X))), int(math.Floor(float64(r.X+r.W-1)))
					top, bottom := int(math.Ceil(float64(r.Y))), int(math.Floor(float64(r.Y+r.H-1)))
					for i, pt := range [4][2]int{{left, top}, {right, top}, {right, bottom}, {left, bottom}} {
						if got := img.RGBAAt(pt[0], pt[1]) != center; got != rounded[i] {
							t.Errorf("%q corner %d rounded=%t, want %t (mark %+v)", label, i, got, rounded[i], r)
						}
					}
				}
				square := [4]bool{}
				positive, negative := [4]bool{true, true, false, false}, [4]bool{false, false, true, true}
				if horizontal {
					positive, negative = [4]bool{false, true, true, false}, [4]bool{true, false, false, true}
				}
				check("Full, First: 12", square)
				check("Full, Last: 18", positive)
				if mode == chart.BarStacked {
					check("Full, Inner negative: -8", square)
					check("Full, Outer negative: -13", negative)
				}
				if _, ok := tt.AccessNamed("Gap, Last: 18"); ok {
					t.Error("stack gap acquired a mark")
				}
				state.SetSeriesVisible("last", false)
				if mode == chart.BarStacked {
					state.SetSeriesVisible("outer-negative", false)
				}
				tt.Frame()
				check("Full, First: 12", positive)
				if mode == chart.BarStacked {
					check("Full, Inner negative: -8", negative)
				}
				state.SetSeriesVisible("last", true)
				data.Series[0], data.Series[1] = data.Series[1], data.Series[0]
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				check("Full, First: 12", positive)
				check("Full, Last: 18", square)
			})
		}
	}
}

func TestBarChartShowsKeyboardHelp(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		var state chart.BarChartState
		data := barData()
		data.Targets = nil
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{Mode: chart.BarNormalized, Horizontal: horizontal})
		}, 390, 450)
		tt.SetLocale("en")
		help := "Hover to inspect; Tab then arrows, Home/End; Esc clears"
		if horizontal {
			help = "Hover to inspect; Tab then Up/Down, Home/End; Esc clears"
		}
		if bounds, ok := tt.Find(help); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Errorf("horizontal=%t: missing visible keyboard help %q", horizontal, help)
		}
	}
}

func TestBarChartCategoryIndexHitTestAndReadoutCache(t *testing.T) {
	for _, horiz := range []bool{false, true} {
		t.Run(fmt.Sprintf("horizontal=%t", horiz), func(t *testing.T) {
			var state chart.BarChartState
			// Deliberately duplicate category labels ("Shared") with distinct IDs and swapped
			// values to prove hit-testing indexes strictly by category index rather than label/value.
			if err := state.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{
					{ID: "first", Label: "Shared"},
					{ID: "second", Label: "Shared"},
				},
				Series: []chart.BarChartSeries{
					{ID: "low", Label: "Low", Values: []float64{30, 70}},
					{ID: "high", Label: "High", Values: []float64{70, 30}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			formatCalls := 0
			format := func(v float64) string {
				formatCalls++
				return fmt.Sprintf("%.0f", v)
			}
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{
					Label:              prop.Str("IndexHit"),
					Height:             240,
					Mode:               chart.BarStacked,
					Horizontal:         horiz,
					Segmented:          true,
					ShowShares:         true,
					SortReadoutByValue: true,
					HideLegend:         true,
					HideValueAxis:      true,
					FormatValue:        format,
				})
			}, 560, 420)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			firstLow, okFL := tt.AccessNamed("Shared, Low: 30")
			firstHigh, okFH := tt.AccessNamed("Shared, High: 70")
			secondLow, okSL := tt.AccessNamed("Shared, Low: 70")
			secondHigh, okSH := tt.AccessNamed("Shared, High: 30")
			if !okFL || !okFH || !okSL || !okSH {
				t.Fatalf("missing marks: fl=%v fh=%v sl=%v sh=%v", okFL, okFH, okSL, okSH)
			}

			rowBg := func(label string) (colorRGBA [4]uint8) {
				t.Helper()
				lbl, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing readout row %q", label)
				}
				px := tt.Image().RGBAAt(int(lbl.X)-2, int(lbl.Y+lbl.H/2))
				return [4]uint8{px.R, px.G, px.B, px.A}
			}

			// Hover first category's High segment (index 0).
			tt.MoveTo(ui.Point{X: firstHigh.Bounds.X + firstHigh.Bounds.W/2, Y: firstHigh.Bounds.Y + firstHigh.Bounds.H/2})
			tt.Frame()
			if state.InspectedID() != "first" {
				t.Fatalf("hovering first/High selected %q, want first", state.InspectedID())
			}
			highEmph := rowBg("High")
			lowNorm := rowBg("Low")
			if highEmph == lowNorm {
				t.Fatalf("first/High hover did not emphasize High row: high=%v low=%v", highEmph, lowNorm)
			}

			// Intra-bar hover jitter inside first/High must perform 0 readout reformats.
			callsAfterEnter := formatCalls
			for _, f := range []float32{0.35, 0.45, 0.55, 0.65} {
				tt.MoveTo(ui.Point{
					X: firstHigh.Bounds.X + firstHigh.Bounds.W*f,
					Y: firstHigh.Bounds.Y + firstHigh.Bounds.H*f,
				})
				tt.Frame()
			}
			if formatCalls != callsAfterEnter {
				t.Fatalf("intra-bar pointer movement reformatted readout %d times, want 0", formatCalls-callsAfterEnter)
			}

			// Moving onto first category's Low segment updates emphasis without reformatting readout rows.
			tt.MoveTo(ui.Point{X: firstLow.Bounds.X + firstLow.Bounds.W/2, Y: firstLow.Bounds.Y + firstLow.Bounds.H/2})
			tt.Frame()
			if state.InspectedID() != "first" {
				t.Fatalf("hovering first/Low changed category to %q", state.InspectedID())
			}
			if formatCalls != callsAfterEnter {
				t.Fatalf("intra-category segment switch reformatted readout %d times, want 0", formatCalls-callsAfterEnter)
			}
			if rowBg("Low") != highEmph || rowBg("High") != lowNorm {
				t.Fatalf("intra-category switch to first/Low did not move emphasis: high=%v low=%v", rowBg("High"), rowBg("Low"))
			}

			// Hover second category's High segment (index 1, same label "Shared").
			tt.MoveTo(ui.Point{X: secondHigh.Bounds.X + secondHigh.Bounds.W/2, Y: secondHigh.Bounds.Y + secondHigh.Bounds.H/2})
			tt.Frame()
			if state.InspectedID() != "second" {
				t.Fatalf("hovering second/High selected %q, want second", state.InspectedID())
			}
			if !hasReadoutPair(tt, "High", "30 · 30%") || !hasReadoutPair(tt, "Low", "70 · 70%") {
				t.Fatalf("second category readout wrong: %v", tt.Texts())
			}
			if rowBg("High") != highEmph || rowBg("Low") != lowNorm {
				t.Fatalf("second/High hover did not emphasize High row: high=%v low=%v", rowBg("High"), rowBg("Low"))
			}

			// Hover second category's Low segment (index 1).
			tt.MoveTo(ui.Point{X: secondLow.Bounds.X + secondLow.Bounds.W/2, Y: secondLow.Bounds.Y + secondLow.Bounds.H/2})
			tt.Frame()
			if state.InspectedID() != "second" || rowBg("Low") != highEmph || rowBg("High") != lowNorm {
				t.Fatalf("second/Low hover did not emphasize Low row: selected=%q high=%v low=%v", state.InspectedID(), rowBg("High"), rowBg("Low"))
			}

			// Moving pointer outside clears hit emphasis cleanly.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			if state.InspectedID() != "" {
				t.Fatalf("leaving plot did not clear selection: %q", state.InspectedID())
			}
		})
	}
}

func TestBarChartHighlightRefreshesOnDataAndVisibilityUpdates(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "q1", Label: "Q1"}},
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "Alpha", Values: []float64{80}},
			{ID: "b", Label: "Beta", Values: []float64{80}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{
			Label:             prop.Str("HighlightRefresh"),
			Height:            240,
			Mode:              chart.BarGrouped,
			HighlightSeriesID: prop.Str("a"),
		})
	}, 520, 360)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	betaBar, ok := tt.AccessNamed("Q1, Beta: 80")
	if !ok {
		t.Fatalf("missing Beta bar mark")
	}
	sample := func(b ui.Rect) [4]uint8 {
		px := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
		return [4]uint8{px.R, px.G, px.B, px.A}
	}
	dimmedBeta := sample(betaBar.Bounds)

	// Hiding highlighted series "a" via SetSeriesVisible updates state.updates.data:
	// Beta must refresh immediately from dimmed to full series color.
	if !state.SetSeriesVisible("a", false) {
		t.Fatal("SetSeriesVisible(a, false) returned false")
	}
	tt.Frame()
	tt.Frame()
	betaAfterHide, ok := tt.AccessNamed("Q1, Beta: 80")
	if !ok {
		t.Fatal("missing Beta bar mark after hiding Alpha")
	}
	fullBeta := sample(betaAfterHide.Bounds)
	if fullBeta == dimmedBeta {
		t.Fatalf("hiding HighlightSeriesID did not refresh dimmed Beta bar color: %v", fullBeta)
	}

	// Re-showing series "a" re-applies highlight dimming on Beta.
	if !state.SetSeriesVisible("a", true) {
		t.Fatal("SetSeriesVisible(a, true) returned false")
	}
	tt.Frame()
	tt.Frame()
	betaAfterShow, ok := tt.AccessNamed("Q1, Beta: 80")
	if !ok {
		t.Fatal("missing Beta bar mark after showing Alpha")
	}
	if got := sample(betaAfterShow.Bounds); got != dimmedBeta {
		t.Fatalf("showing HighlightSeriesID did not re-dim Beta bar: got=%v want=%v", got, dimmedBeta)
	}
}
