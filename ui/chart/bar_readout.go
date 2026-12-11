package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// buildBarReadoutModel constructs the unmeasured row model (shared between
// assistive readings and visual rendering) without performing text layout.
func buildBarReadoutModel(
	c *ui.Context,
	state *BarChartState,
	orderCache *chartcore.BarReadoutOrderCache,
	g *chartcore.AreaGeometry,
	index int,
	format func(float64) string,
	o BarChartOptions,
	target chartcore.ReadoutRowMetrics,
	targetColor ui.Color,
	hasTarget bool,
	reverseStack bool,
) chartReadout {
	s := &state.core.Trend
	t := theme.TokensOf(c)
	loc := trendLocale(c)
	title := s.Points()[index].Label
	sharesEligible := chartcore.BarReadoutSharesEligible(s, g, index, chartcore.BarMode(o.Mode), o.ShowShares)
	seriesList := s.Series()

	orderedIdx := orderCache.SeriesIndices(state, &state.core, g, index, o.SortReadoutByValue, reverseStack)
	capRows := len(orderedIdx) + 2
	metrics := make([]chartcore.ReadoutRowMetrics, 0, capRows)
	colors := make([]ui.Color, 0, capRows)
	for _, k := range orderedIdx {
		series := seriesList[k]
		val := series.Values[index]
		display, accessible := chartcore.FormatBarSeriesValue(val, chartcore.BarMode(o.Mode), g, index, sharesEligible, o.Unit, format, loc)
		metrics = append(metrics, chartcore.ReadoutRowMetrics{
			SeriesID:        series.ID,
			Label:           series.Label,
			Value:           display,
			AccessibleValue: accessible,
		})
		colors = append(colors, barSeriesColor(s, state.seriesColors, t, k, val, o.NegativeColor))
	}
	if g != nil && g.Mode != chartcore.AreaOverlay {
		totDisplay := chartcore.FormatStackTotal(g, index, format, loc)
		totAcc := totDisplay
		if g.Complete[index] {
			totAcc = chartcore.WithUnit(totDisplay, o.Unit)
		}
		metrics = append(metrics, chartcore.ReadoutRowMetrics{
			Label:           loc.Total,
			Value:           totDisplay,
			AccessibleValue: totAcc,
			Total:           true,
		})
		colors = append(colors, ui.Color{})
	}
	if hasTarget {
		if target.AccessibleValue == "" {
			target.AccessibleValue = chartcore.WithUnit(target.Value, o.Unit)
		}
		metrics = append(metrics, target)
		colors = append(colors, targetColor)
	}
	return chartReadout{
		title:   title,
		metrics: metrics,
		colors:  colors,
		compact: o.Segmented || o.ShowShares || o.SortReadoutByValue,
	}
}

func barSeriesColor(s *chartcore.TrendState, explicit []ui.Color, t theme.Tokens, seriesIdx int, value float64, negativeColor ui.Color) ui.Color {
	color := seriesColorAt(s, explicit, t, seriesIdx)
	if value < 0 && negativeColor != (ui.Color{}) {
		return negativeColor
	}
	return color
}

func barFloatingReadout(c *ui.Context, area ui.Element, layoutState *chartcore.BarReadoutLayoutState, band chartcore.Span, horizontal bool, readout chartReadout, barTops []chartcore.BarFootprint) bool {
	plot := area.LayoutBounds()
	winW, _ := c.Size()
	layoutState.Active = true
	layoutState.UsedW = plot.W
	layoutState.UsedH = plot.H
	typography := theme.TokensOf(c).Typography
	placement := chartcore.PlaceBarFloatingReadout(
		coreRect(plot),
		winW,
		band,
		horizontal,
		readout.preferredWidth,
		func(w float32) float32 { return readout.heightForWidth(w, typography) },
		barTops,
	)
	if !placement.Fits {
		return false
	}
	c.Key("shared-readout")
	chart.Anchor(c, placement.X, placement.Y, uiAlign(placement.HAlign), uiAlign(placement.VAlign), func() {
		readout.render(c, ui.Column(c).Width(placement.Width))
	}).IgnoreInput(true).ZIndex(10)
	return true
}
