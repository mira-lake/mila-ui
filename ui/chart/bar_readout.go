package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// buildBarReadoutModel constructs the unmeasured row model (shared between
// assistive readings and visual rendering) without performing text layout.
func buildBarReadoutModel(
	state *BarChartState, t theme.Tokens, loc chartcore.TrendLocale,
	orderCache *chartcore.BarReadoutOrderCache,
	g *chartcore.AreaGeometry,
	index int,
	format func(float64) string,
	o BarChartOptions,
	target chartcore.ReadoutRowMetrics,
	targetColor style.Color,
	hasTarget bool,
	reverseStack bool,
) chartReadout {
	s := &state.core.Trend

	title := s.Points()[index].Label
	sharesEligible := chartcore.BarReadoutSharesEligible(s, g, index, chartcore.BarMode(o.Mode), o.ShowShares)
	seriesList := s.Series()

	orderedIdx := orderCache.SeriesIndices(state, &state.core, g, index, o.SortReadoutByValue, reverseStack)
	capRows := len(orderedIdx) + 2
	metrics := make([]chartcore.ReadoutRowMetrics, 0, capRows)
	colors := make([]style.Color, 0, capRows)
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
		colors = append(colors, style.Color{})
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

func barSeriesColor(s *chartcore.TrendState, explicit []style.Color, t theme.Tokens, seriesIdx int, value float64, negativeColor style.Color) style.Color {
	color := seriesColorAt(s, explicit, t, seriesIdx)
	if value < 0 && negativeColor != (style.Color{}) {
		return negativeColor
	}
	return color
}

type barReading struct {
	panel chartReadout
	at    chartcore.BarFloatingPlacement
}

func (state *BarChartState) bindBarReadout(area ui.Element, model *ui.Memo[*barMarks], data *ui.Memo[*barModel], pointer *ui.Signal[barPointerState], settled *ui.Signal[bool], o BarChartOptions, format func(float64) string) *ui.Memo[*barReading] {
	c := ui.Current()
	tokens := theme.TokensOf()
	loc := trendLocale()
	targetLabel := i18n.Text("barTarget", nil)
	var cache chartcore.BarReadoutOrderCache
	reading := ui.NewMemo(func() *barReading {
		state.updates.cursor.Get()
		d := data.Get()
		s := &state.core.Trend
		i := s.SelectedIndex()
		if i < 0 || d.status != "" {
			cache.Clear()
			return nil
		}
		t := tokens.Get()
		state.targetLabels.Get()
		var targetRow chartcore.ReadoutRowMetrics
		target, has := state.core.Target(s.Points()[i].ID)
		if has {
			targetRow = chartcore.ReadoutRowMetrics{Label: barTargetLabel(target, targetLabel), Value: format(target.Value)}
		}
		panel := buildBarReadoutModel(state, *t, loc, &cache, d.geometry, i, format, o, targetRow, t.Chart.Threshold, has, !d.horizontal && d.geometry.Mode != chartcore.AreaOverlay)
		marks := model.Get()
		size := area.Size().Get()
		if ptr := pointer.Get(); ptr.owned && settled.Get() && size.Width > 0 && size.Height > 0 {
			cat, val := chartcore.BarPointerCoords(ptr.x, ptr.y, size.Width, size.Height, d.horizontal)
			for _, key := range marks.keys {
				v := marks.byKey[key]
				if v.index == i && !v.zero && !v.target && chartcore.HitTestBarMark(cat, val, v.category, v.numeric, v.hairline) {
					panel.applyEmphasis(s.Series()[v.series].ID)
				}
			}
		}
		minW := float32(readoutMinWidth)
		if panel.compact {
			minW = readoutCompactMinWidth
		}
		panel.measure(minW, *t)
		at := chartcore.PlaceBarFloatingReadout(chartcore.Rect{W: size.Width, H: size.Height}, c.Size().Get().Width, state.core.Categories.Band.Band(i), d.horizontal, panel.preferredWidth, func(w float32) float32 { return panel.heightForWidth(w, t.Typography) }, marks.tops)
		return &barReading{panel: panel, at: at}
	})
	ui.Dynamic(func() {
		r := reading.Get()
		if r == nil || !r.at.Fits {
			return
		}
		a := r.at
		chart.Anchor(a.X, a.Y, uiAlign(a.HAlign), uiAlign(a.VAlign), func() {
			r.panel.render(ui.Column().Style(style.Width(a.Width)))
		}).IgnoreInput(true).Style(style.ZIndex(10))
	})
	return reading
}
