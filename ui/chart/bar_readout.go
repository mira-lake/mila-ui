package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// buildBarReadoutModel constructs the unmeasured row model (shared between
// assistive readings and visual rendering) without performing text layout.
func buildBarReadoutModel(
	state *BarChartState, t *theme.Tokens, loc chartcore.TrendLocale,
	orderCache *chartcore.BarReadoutOrderCache,
	g *chartcore.AreaGeometry,
	index int,
	unit string,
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
		display, accessible := chartcore.FormatBarSeriesValue(val, chartcore.BarMode(o.Mode), g, index, sharesEligible, unit, format, loc)
		metrics = append(metrics, chartcore.ReadoutRowMetrics{
			SeriesID:        series.ID,
			Label:           series.Label,
			Value:           display,
			AccessibleValue: accessible,
		})
		colors = append(colors, barSeriesColor(s, state.seriesColors, t, k, val, o.NegativeColor))
	}
	if g != nil && g.Mode != chartcore.AreaOverlay && s.VisibleCount() > 0 {
		totDisplay := chartcore.FormatStackTotal(g, index, format, loc)
		totAcc := totDisplay
		if g.Complete[index] {
			totAcc = chartcore.WithUnit(totDisplay, unit)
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
			target.AccessibleValue = chartcore.WithUnit(target.Value, unit)
		}
		metrics = append(metrics, target)
		colors = append(colors, targetColor)
	}
	return chartReadout{
		title:   title,
		metrics: metrics,
		colors:  colors,
		compact: o.Segmented && o.Mode != BarGrouped || o.ShowShares && o.Mode == BarStacked || o.SortReadoutByValue,
	}
}

func barSeriesColor(s *chartcore.TrendState, explicit []style.Color, t *theme.Tokens, seriesIdx int, value float64, negativeColor style.Color) style.Color {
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

type barReadoutBase struct {
	index int
	panel chartReadout
}

func (state *BarChartState) bindBarReadout(area ui.Element, dir ui.Reader[ui.Direction], model *ui.Memo[*barMarks], data *ui.Memo[*barModel], hitSeries *ui.Signal[string], o BarChartOptions, format func(float64) string) *ui.Memo[*barReading] {
	c := ui.Current()
	tokens := theme.TokensOf()
	var cache chartcore.BarReadoutOrderCache
	var measureCache readoutMeasureCache

	// Stage 1: format readout rows only when category, data, unit, targets, or theme change.
	baseMemo := ui.NewMemo(func() *barReadoutBase {
		state.updates.cursor.Get()
		d := data.Get()
		s := &state.core.Trend
		measureCache.sync(s.TextStructRev() + state.targetLabels.Get())
		i := s.SelectedIndex()
		if i < 0 || d.status != "" {
			cache.Clear()
			return nil
		}
		t := tokens.Get()
		loc := trendLocale(c)
		targetLabel := i18n.TextFor(c.Locale(), "barTarget", nil)
		unit := prop.ReadText(o.Unit)
		var targetRow chartcore.ReadoutRowMetrics
		target, has := state.core.Target(s.Points()[i].ID)
		if has {
			targetRow = chartcore.ReadoutRowMetrics{Label: barTargetLabel(target, targetLabel), Value: format(target.Value)}
		}
		panel := buildBarReadoutModel(state, t, loc, &cache, d.geometry, i, unit, format, o, targetRow, t.Chart.Threshold, has, !o.Horizontal && d.geometry.Mode != chartcore.AreaOverlay)
		if len(panel.metrics) == 0 {
			return nil
		}
		minW := float32(readoutMinWidth)
		if panel.compact {
			minW = readoutCompactMinWidth
		}
		panel.measure(minW, t, &measureCache)
		return &barReadoutBase{index: i, panel: panel}
	})

	// A series change within the same category only affects the bold label.
	measuredMemo := ui.NewMemo(func() *barReadoutBase {
		base := baseMemo.Get()
		if base == nil {
			return nil
		}
		hit := hitSeries.Get()
		if hit == "" {
			return base
		}
		panel := base.panel
		panel.metrics = append([]chartcore.ReadoutRowMetrics(nil), panel.metrics...)
		panel.applyEmphasis(hit, tokens.Get(), &measureCache)
		return &barReadoutBase{index: base.index, panel: panel}
	})

	// Stage 3: compute floating readout placement independently of row formatting/measurement.
	reading := ui.NewMemo(func() *barReading {
		measured := measuredMemo.Get()
		if measured == nil {
			return nil
		}
		marks := model.Get()
		if marks == nil {
			return nil
		}
		t := tokens.Get()
		size := area.Size().Get()
		plot := chartcore.Rect{W: size.Width, H: size.Height}
		band := state.core.Categories.Band.Band(measured.index)
		panel := measured.panel
		segmentedRows := o.Horizontal && o.Segmented && o.Mode != BarGrouped
		if segmentedRows {
			grid := chartcore.PlaceBarReadoutGrid(plot, band, panel.preferredWidth, panel.titleHeight, theme.SpaceGroup,
				panel.metrics, panel.style(t.Typography), panel.hasEmphasis)
			if grid.Fits {
				return &barReading{panel: panel, at: grid}
			}
		}
		var winW float32
		if plot == (chartcore.Rect{}) {
			winW = c.Size().Get().Width
		}
		at := chartcore.PlaceBarFloatingReadout(
			plot,
			winW,
			band,
			o.Horizontal,
			panel.preferredWidth,
			func(w float32) float32 { return panel.heightForWidth(w, t.Typography) },
			marks.tops,
		)
		// An outer band can have room for a single column vertically
		// even when the plot would crop the title or a row.
		if at.Width < panel.preferredWidth && (segmentedRows || !panel.fitsRows(at.Width, t.Typography)) {
			at.Fits = false
			panel.wrapText = true
		}
		return &barReading{panel: panel, at: at}
	})

	ui.Dynamic(func() {
		r := reading.Get()
		if r == nil || !r.at.Fits {
			return
		}
		a := r.at
		chart.Anchor(a.X, a.Y, uiAlign(a.HAlign), uiAlign(a.VAlign), func() {
			panel := ui.Column().Style(style.Width(a.Width))
			mount.MirrorDirection(panel, dir)
			r.panel.renderLayout(panel, a.TwoColumns)
		}).IgnoreInput(true).Style(style.ZIndex(10))
	})
	return reading
}
