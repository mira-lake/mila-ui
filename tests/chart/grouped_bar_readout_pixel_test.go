package chart_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestGroupedBarReadoutPixel(t *testing.T) {
	const n = 225
	d := chart.BarChartSnapshot{
		Categories: make([]chart.BarChartCategory, n),
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "First", Color: style.RGB(255, 0, 255), Values: make([]float64, n)},
			{ID: "b", Label: "Second", Color: style.RGB(0, 255, 0), Values: make([]float64, n)},
		},
	}
	for i := range n {
		id := strconv.Itoa(i)
		d.Categories[i] = chart.BarChartCategory{ID: id, Label: id}
		d.Series[0].Values[i], d.Series[1].Values[i] = 10, 8
	}
	var s chart.BarChartState
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	highlight := ui.NewSignal("")
	h := testkit.New(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Mode:              chart.BarGrouped,
			HighlightSeriesID: highlight.Get,
			Height:            260,
			HideLegend:        true,
			HideValueAxis:     true,
		})
	}, testkit.WithSize(508, 400),
		testkit.WithoutTheme(),
		testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	p := ui.Point{X: 109, Y: 125}
	h.MoveTo(p)
	h.SettleFrames(2)
	if s.InspectedID() != "47" ||
		!h.MustAccessNamed("47, First: 10").Bounds.Contains(p) {
		t.Fatal("expected First in category 47")
	}
	check := func(scale float32) {
		t.Helper()
		h.SettleFrames(2)
		img := h.Image()
		row := func(label string) uint8 {
			r := h.MustFind(label)
			return img.RGBAAt(int((r.X-2)*scale), int(r.Center().Y*scale)).R
		}

		a, b := row("First"), row("Second")
		pixel := img.RGBAAt(int(p.X*scale), int(p.Y*scale))
		first := pixel.R > 240 &&
			pixel.G < 20 && pixel.B > 240
		second := pixel.G > 240 &&
			pixel.R < 20 && pixel.B < 20
		if !(a < b && first || b < a && second) {
			t.Errorf("highlight=%q scale=%v row backgrounds R=%d,%d pixel=%v", highlight.Peek(), scale, a, b, pixel)
		}
	}
	for _, id := range []string{"", "a", "b", ""} {
		highlight.Set(id)
		check(1)
	}
	h.SetScale(2)
	check(2)
	h.SetScale(1)
	check(1)
	h.SetZoom(1.25)
	check(1)
	h.SetZoom(1)
	h.Resize(510, 400)
	check(1)
}
