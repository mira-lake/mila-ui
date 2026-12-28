package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartReadoutDivider() {
	divider.Divider(divider.Options{Hairline: true, Decorative: true})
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

func renderReadoutRow(row chartcore.ReadoutRowMetrics, color style.Color, t *theme.Tokens, st chartcore.ReadoutStyleMetrics, padRow, wrapText bool) {
	container := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.GapX(st.RowGap), style.Align(style.Center))
	if padRow {
		container.Style(style.Padding(st.EmphPadY, st.EmphPadX), style.Radius(t.Radius.Small))
	}
	if row.Emphasized {
		container.Style(style.Background(themerecipe.ChartEmphasisSurface(t)))
	}
	container.Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Gap(st.RowGap), style.Align(style.Center)).Children(func() {
			if !row.Total {
				ui.Box().Style(style.Width(st.DotSize), style.Height(st.DotSize), style.NoShrink(true), style.Radius(st.DotSize/2.0), style.Background(color))
			}
			lbl := ui.Text(row.Label).Style(style.FontSize(st.FontSize), style.SingleLine(!wrapText), style.MinWidth(0))
			if row.Total || row.Emphasized {
				lbl.Style(style.FontWeight(600), style.TextColor(t.Text.Primary))
			} else {
				lbl.Style(style.TextColor(t.Text.Secondary))
			}
		})
		ui.Text(row.Value).Style(style.FontSize(st.FontSize), style.FontWeight(600), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"), style.SingleLine(!wrapText), style.MinWidth(0), style.MaxWidth(style.Percent(100)))
	})
}

type readoutLabelCacheKey struct {
	text string
	bold bool
}

type readoutLabelSize struct {
	w, h float32
}

type readoutFontSpec struct {
	family  string
	size    float32
	compact bool
}

// readoutMeasureCache reuses static series/total label measurements across hover steps.
type readoutMeasureCache struct {
	revision uint64
	spec     readoutFontSpec
	labels   map[readoutLabelCacheKey]readoutLabelSize
}

func (c *readoutMeasureCache) sync(revision uint64) {
	if c.revision != revision {
		clear(c.labels)
		c.revision = revision
	}
}

func (c *readoutMeasureCache) measureLabel(spec readoutFontSpec, text string, bold bool, st style.Attr) (float32, float32) {
	if c == nil {
		l := ui.ShapeText(text, st, 0)
		return l.Width, l.Height
	}
	if c.spec != spec {
		if len(c.labels) > 0 {
			clear(c.labels)
		}
		c.spec = spec
	}
	key := readoutLabelCacheKey{text: text, bold: bold}
	if sz, ok := c.labels[key]; ok {
		return sz.w, sz.h
	}
	l := ui.ShapeText(text, st, 0)
	if c.labels == nil {
		c.labels = make(map[readoutLabelCacheKey]readoutLabelSize, 16)
	} else if len(c.labels) >= 256 {
		return l.Width, l.Height
	}
	c.labels[key] = readoutLabelSize{w: l.Width, h: l.Height}
	return l.Width, l.Height
}

type chartReadout struct {
	title                   string
	titleHeight, titleWidth float32
	metrics                 []chartcore.ReadoutRowMetrics
	colors                  []style.Color
	preferredWidth          float32
	hasEmphasis             bool
	compact                 bool
	wrapText                bool
}

func (r chartReadout) accessibleText() string {
	return chartcore.ReadoutAccessibleText(r.title, r.metrics)
}

func (r *chartReadout) applyEmphasis(seriesID string, t *theme.Tokens, cache *readoutMeasureCache) {
	r.hasEmphasis = false
	for i := range r.metrics {
		emph := seriesID != "" && !r.metrics[i].Total && r.metrics[i].SeriesID == seriesID
		r.metrics[i].Emphasized = emph
		if emph {
			r.hasEmphasis = true
			row := &r.metrics[i]
			st := r.style(t.Typography)
			spec := readoutFontSpec{family: t.Typography.UIFont, size: st.FontSize, compact: r.compact}
			row.LabelWidth, row.LabelHeight = cache.measureLabel(spec, row.Label, true, style.Of(style.Font(spec.family), style.FontSize(spec.size), style.FontWeight(600)))
			r.preferredWidth = chartcore.ReadoutPreferredWidth(r.titleWidth, r.metrics, st, true, r.preferredWidth)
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
func (r *chartReadout) measure(minWidth float32, tok *theme.Tokens, cache *readoutMeasureCache) {
	st := r.style(tok.Typography)
	family := tok.Typography.UIFont
	font := style.Font(family)
	titleFont := style.Of(font, style.FontSize(st.TitleSize), style.FontWeight(600))
	labelFont := style.Of(font, style.FontSize(st.FontSize))
	boldLabelFont := style.Of(labelFont, style.FontWeight(600))
	valueFont := style.Of(boldLabelFont, style.FontFeatures("tnum"))
	spec := readoutFontSpec{family: family, size: st.FontSize, compact: r.compact}
	measure := func(text string, st style.Attr) (float32, float32) {
		l := ui.ShapeText(text, st, 0)
		return l.Width, l.Height
	}
	r.titleWidth, r.titleHeight = measure(r.title, titleFont)
	for i := range r.metrics {
		row := &r.metrics[i]
		bold := row.Total || row.Emphasized
		lf := labelFont
		if bold {
			lf = boldLabelFont
		}
		row.LabelWidth, row.LabelHeight = cache.measureLabel(spec, row.Label, bold, lf)
		row.ValueWidth, row.ValueHeight = measure(row.Value, valueFont)
	}
	r.preferredWidth = chartcore.ReadoutPreferredWidth(r.titleWidth, r.metrics, st, r.hasEmphasis, minWidth)
}

// heightForWidth computes the panel height at width from measured text line
// heights, accounting for rows whose label and value wrap onto two lines.
func (r chartReadout) heightForWidth(width float32, typography theme.TypographyTokens) float32 {
	st := r.style(typography)
	return chartcore.ReadoutHeightForWidth(r.titleHeight, r.metrics, width, st, r.hasEmphasis)
}

func newChartReadout(c *ui.Context, tokens ui.Reader[*theme.Tokens], s *LineChartState, geometry *chartcore.AreaGeometry, index int, format func(float64) string, reverseStack bool, cache *readoutMeasureCache) chartReadout {
	t := tokens.Get()
	loc := trendLocale(c)
	points := s.core.Points()
	seriesList := s.core.Series()
	title := points[index].Label
	orderedIdx := s.core.AppendOrderedSeriesIndices(make([]int, 0, len(seriesList)), index, reverseStack)
	capRows := len(orderedIdx) + 1
	metrics := make([]chartcore.ReadoutRowMetrics, 0, capRows)
	colors := make([]style.Color, 0, capRows)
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
		colors = append(colors, style.Color{})
	}
	r := chartReadout{title: title, metrics: metrics, colors: colors}
	r.measure(readoutMinWidth, t, cache)
	return r
}

func (r chartReadout) render(panel ui.Element) {
	r.renderLayout(panel, false)
}

func (r chartReadout) renderLayout(panel ui.Element, twoColumns bool) {
	t := theme.TokensOf().Get()
	st := r.style(t.Typography)
	panel.Style(t.FloatingStyle(), style.Overflow(style.Clip), style.Padding(st.PadY, st.PadX), style.Gap(st.Gap)).Children(func() {
		r.renderBody(t, twoColumns)
	})
}

func (r chartReadout) renderBody(t *theme.Tokens, twoColumns bool) {
	st := r.style(t.Typography)
	ui.Text(r.title).Style(style.FontSize(st.TitleSize), style.FontWeight(600), style.TextColor(t.Text.Primary), style.SingleLine(!r.wrapText))
	chartReadoutDivider()
	rows := func() {
		for i, row := range r.metrics {
			if !twoColumns && row.Total && i > 0 {
				chartReadoutDivider()
			}
			var color style.Color
			if i < len(r.colors) {
				color = r.colors[i]
			}
			renderReadoutRow(row, color, t, st, r.hasEmphasis, r.wrapText)
		}
	}
	if twoColumns {
		ui.Box().Style(style.Width(style.Fill), style.Columns(style.Repeat(2, style.Fr(1))),
			style.GapX(theme.SpaceGroup), style.GapY(st.Gap)).Children(rows)
	} else {
		rows()
	}
}

// fitsRows allows a value to move below its label, provided that neither
// field nor the title needs to wrap internally.
func (r chartReadout) fitsRows(width float32, typography theme.TypographyTokens) bool {
	st := r.style(typography)
	inner := width - 2*st.PadX - 2
	if r.titleWidth > inner {
		return false
	}
	if r.hasEmphasis {
		inner -= 2 * st.EmphPadX
	}
	for _, row := range r.metrics {
		w := row.LabelWidth
		if !row.Total {
			w += st.DotSize + st.RowGap
		}
		if max(w, row.ValueWidth) > inner {
			return false
		}
	}
	return true
}
