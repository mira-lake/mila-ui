package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartReadoutDivider(c *ui.Context) {
	divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
}

const (
	readoutMinWidth        = 184
	readoutCompactMinWidth = 124
	readoutPaddingX        = 12
	readoutCompactPaddingX = 7
	readoutEmphasisPadX    = 6
	readoutCompactEmphPadX = 3
	readoutRowGap          = 8
	readoutCompactRowGap   = 5
	readoutDotSize         = 7
	readoutCompactDotSize  = 6
	readoutTitleSize       = 11.5
)

func renderReadoutRow(c *ui.Context, row chartcore.ReadoutRowMetrics, color ui.Color, t theme.Tokens, st chartcore.ReadoutStyleMetrics, padRow bool) {
	container := ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(st.RowGap).AlignItems(ui.Center)
	if padRow {
		container.Padding(st.EmphPadY, st.EmphPadX).Radius(t.Radius.Small)
	}
	if row.Emphasized {
		bg := t.Surface.Hover
		if t.Traits.FlatRestingSurfaces {
			bg = t.Selection.Surface
		}
		container.Background(bg)
	}
	container.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(st.RowGap).AlignItems(ui.Center).Children(func() {
			if !row.Total {
				ui.Box(c).Size(st.DotSize, st.DotSize).Shrink(0).Radius(st.DotSize / 2.0).Background(color)
			}
			lbl := ui.Text(c, row.Label).FontSize(st.FontSize).SingleLine().MinWidth(0)
			if row.Total || row.Emphasized {
				lbl.FontWeight(600).TextColor(t.Text.Primary)
			} else {
				lbl.TextColor(t.Text.Secondary)
			}
		})
		ui.Text(c, row.Value).FontSize(st.FontSize).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().MinWidth(0).MaxWidthPercent(100)
	})
}

type chartReadout struct {
	title          string
	titleHeight    float32
	metrics        []chartcore.ReadoutRowMetrics
	colors         []ui.Color
	preferredWidth float32
	hasEmphasis    bool
	compact        bool
}

func (r chartReadout) accessibleText() string {
	return chartcore.ReadoutAccessibleText(r.title, r.metrics)
}

func (r *chartReadout) applyEmphasis(seriesID string) {
	r.hasEmphasis = false
	for i := range r.metrics {
		emph := seriesID != "" && !r.metrics[i].Total && r.metrics[i].SeriesID == seriesID
		r.metrics[i].Emphasized = emph
		if emph {
			r.hasEmphasis = true
		}
	}
}

func (r chartReadout) style(typography theme.TypographyTokens) chartcore.ReadoutStyleMetrics {
	if r.compact {
		return chartcore.ReadoutStyleMetrics{
			PadY:      6,
			PadX:      readoutCompactPaddingX,
			Gap:       3,
			RowGap:    readoutCompactRowGap,
			DotSize:   readoutCompactDotSize,
			TitleSize: typography.Micro,
			FontSize:  typography.Micro,
			EmphPadX:  readoutCompactEmphPadX,
			EmphPadY:  1,
		}
	}
	return chartcore.ReadoutStyleMetrics{
		PadY:      10,
		PadX:      readoutPaddingX,
		Gap:       6,
		RowGap:    readoutRowGap,
		DotSize:   readoutDotSize,
		TitleSize: readoutTitleSize,
		FontSize:  typography.Caption,
		EmphPadX:  readoutEmphasisPadX,
		EmphPadY:  theme.SpaceHairline,
	}
}

// measure populates per-row text widths and line heights using the active
// readout typography so visual layout and dock-height checks share one source.
func (r *chartReadout) measure(c *ui.Context, minWidth float32) {
	tok := theme.TokensOf(c)
	st := r.style(tok.Typography)
	family := tok.Typography.UIFont
	lang := c.Locale()
	titleFont := ui.Font{Family: family, Size: st.TitleSize, Weight: 600, Lang: lang}
	labelFont := ui.Font{Family: family, Size: st.FontSize, Lang: lang}
	boldLabelFont := ui.Font{Family: family, Size: st.FontSize, Weight: 600, Lang: lang}
	valueFont := ui.Font{Family: family, Size: st.FontSize, Weight: 600, Features: "tnum", Lang: lang}

	var titleW float32
	titleW, r.titleHeight = ui.ShapeText(r.title, titleFont, 0).Size()
	for i := range r.metrics {
		row := &r.metrics[i]
		lf := labelFont
		if row.Total || row.Emphasized {
			lf = boldLabelFont
		}
		row.LabelWidth, row.LabelHeight = ui.ShapeText(row.Label, lf, 0).Size()
		row.ValueWidth, row.ValueHeight = ui.ShapeText(row.Value, valueFont, 0).Size()
	}
	r.preferredWidth = chartcore.ReadoutPreferredWidth(titleW, r.metrics, st, r.hasEmphasis, minWidth)
}

// heightForWidth computes the panel height at width from measured text line
// heights, accounting for rows whose label and value wrap onto two lines.
func (r chartReadout) heightForWidth(width float32, typography theme.TypographyTokens) float32 {
	st := r.style(typography)
	return chartcore.ReadoutHeightForWidth(r.titleHeight, r.metrics, width, st, r.hasEmphasis)
}

func newChartReadout(c *ui.Context, s *LineChartState, geometry *chartcore.AreaGeometry, index int, format func(float64) string, reverseStack bool) chartReadout {
	t := theme.TokensOf(c)
	loc := trendLocale(c)
	points := s.core.Points()
	seriesList := s.core.Series()
	title := points[index].Label
	orderedIdx := s.core.AppendOrderedSeriesIndices(make([]int, 0, len(seriesList)), index, reverseStack)
	capRows := len(orderedIdx) + 1
	metrics := make([]chartcore.ReadoutRowMetrics, 0, capRows)
	colors := make([]ui.Color, 0, capRows)
	for _, k := range orderedIdx {
		series := seriesList[k]
		value := chartcore.FormatSeriesValue(series.Values[index], geometry, index, format, loc)
		metrics = append(metrics, chartcore.ReadoutRowMetrics{SeriesID: series.ID, Label: series.Label, Value: value})
		colors = append(colors, s.lineColor(t, k))
	}
	if geometry != nil && geometry.Mode != chartcore.AreaOverlay {
		metrics = append(metrics, chartcore.ReadoutRowMetrics{
			Label: loc.Total,
			Value: chartcore.FormatStackTotal(geometry, index, format, loc),
			Total: true,
		})
		colors = append(colors, ui.Color{})
	}
	r := chartReadout{title: title, metrics: metrics, colors: colors}
	r.measure(c, readoutMinWidth)
	return r
}

func (r chartReadout) render(c *ui.Context, panel ui.Element) {
	t := theme.TokensOf(c)
	t.ApplyFloating(panel)
	if !t.Traits.SuppressShadows {
		// Keep the chart's existing shadow around the clipped readout.
		t.Shadow.Floating.Apply(panel)
	}
	st := r.style(t.Typography)
	panel.Clip().
		Padding(st.PadY, st.PadX).
		Gap(st.Gap).
		Children(func() {
			ui.Text(c, r.title).FontSize(st.TitleSize).FontWeight(600).TextColor(t.Text.Primary).SingleLine()
			chartReadoutDivider(c)
			for i, row := range r.metrics {
				if row.Total && i > 0 {
					chartReadoutDivider(c)
				}
				var color ui.Color
				if i < len(r.colors) {
					color = r.colors[i]
				}
				renderReadoutRow(c, row, color, t, st, r.hasEmphasis)
			}
		})
}
