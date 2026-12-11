package chart_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBarChartRefitsAxisWhenFontSizeChanges(t *testing.T) {
	data := chart.BarChartSnapshot{
		Series: []chart.BarChartSeries{{ID: "usage", Values: []float64{1, 2, 3, 4, 5, 6}}},
	}
	for i := range 6 {
		label := fmt.Sprintf("Category %d", i+1)
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: label, Label: label})
	}
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	newChart := func(app *ui.Signal[*theme.Appearance]) *ui.Tester {
		t.Helper()
		var state chart.BarChartState
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		return newPlotTester(t, func() {
			theme.AdoptAppearance(app)
			chart.BarChart(&state, chart.BarChartOptions{HideLegend: true, ReduceMotion: true})
		}, 350, 240)
	}
	visible := func(tester *ui.Tester) []string {
		var labels []string
		for _, category := range data.Categories {
			if _, ok := tester.Find(category.Label); ok {
				labels = append(labels, category.Label)
			}
		}
		return labels
	}
	app := ui.NewSignal(small)
	warm := newChart(app)
	cold := newChart(ui.NewSignal(large))
	// Find a narrow axis where the two sizes land on opposite sides of a fit
	// threshold. The exact threshold can vary with the platform font.
	for _, width := range []int{350, 370, 390, 410, 430, 450} {
		for _, tester := range []*ui.Tester{warm, cold} {
			tester.Resize(float32(width), float32(240))
			tester.Frame()
		}
		before, want := visible(warm), visible(cold)
		if reflect.DeepEqual(before, want) {
			continue
		}
		app.Set(large)
		warm.Frame()
		warm.Frame()
		if after := visible(warm); !reflect.DeepEqual(after, want) {
			t.Fatalf("visible labels after resizing text = %v, want %v (previous %v)", after, want, before)
		}
		return
	}
	t.Fatal("test axis did not cross a label fit threshold when changing the font size")
}
