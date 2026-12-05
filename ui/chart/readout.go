package chart

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

type readoutStyle struct {
	padY, padX, gap     float32
	rowGap, dotSize     float32
	titleSize, fontSize float32
	emphPadX, emphPadY  float32
}

type readoutRow struct {
	seriesID        string
	label, value    string
	accessibleValue string
	color           ui.Color
	total           bool
	emphasized      bool
	labelWidth      float32
	labelHeight     float32
	valueWidth      float32
	valueHeight     float32
}

func (row readoutRow) render(c *ui.Context, t theme.Tokens, st readoutStyle, padRow bool) {
	container := ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(st.rowGap).AlignItems(ui.Center)
	if padRow {
		container.Padding(st.emphPadY, st.emphPadX).Radius(t.Radius.Small)
	}
	if row.emphasized {
		bg := t.Surface.Hover
		if t.Mode == theme.AppearanceBlack {
			bg = t.Selection.Surface
		}
		container.Background(bg)
	}
	container.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(st.rowGap).AlignItems(ui.Center).Children(func() {
			if !row.total {
				ui.Box(c).Size(st.dotSize, st.dotSize).Shrink(0).Radius(st.dotSize / 2.0).Background(row.color)
			}
			lbl := ui.Text(c, row.label).FontSize(st.fontSize).SingleLine().MinWidth(0)
			if row.total || row.emphasized {
				lbl.FontWeight(600).TextColor(t.Text.Primary)
			} else {
				lbl.TextColor(t.Text.Secondary)
			}
		})
		ui.Text(c, row.value).FontSize(st.fontSize).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().MinWidth(0).MaxWidthPercent(100)
	})
}

type chartReadout struct {
	title          string
	titleHeight    float32
	rows           []readoutRow
	preferredWidth float32
	hasEmphasis    bool
	compact        bool
}

func (r chartReadout) accessibleText() string {
	var b strings.Builder
	b.WriteString(r.title)
	for _, row := range r.rows {
		val := row.accessibleValue
		if val == "" {
			val = row.value
		}
		fmt.Fprintf(&b, ", %s: %s", row.label, val)
	}
	return b.String()
}

func (r *chartReadout) applyEmphasis(seriesID string) {
	r.hasEmphasis = false
	for i := range r.rows {
		emph := seriesID != "" && !r.rows[i].total && r.rows[i].seriesID == seriesID
		r.rows[i].emphasized = emph
		if emph {
			r.hasEmphasis = true
		}
	}
}

func (r chartReadout) style(typography theme.TypographyTokens) readoutStyle {
	if r.compact {
		return readoutStyle{
			padY:      6,
			padX:      readoutCompactPaddingX,
			gap:       3,
			rowGap:    readoutCompactRowGap,
			dotSize:   readoutCompactDotSize,
			titleSize: typography.Micro,
			fontSize:  typography.Micro,
			emphPadX:  readoutCompactEmphPadX,
			emphPadY:  1,
		}
	}
	return readoutStyle{
		padY:      10,
		padX:      readoutPaddingX,
		gap:       6,
		rowGap:    readoutRowGap,
		dotSize:   readoutDotSize,
		titleSize: readoutTitleSize,
		fontSize:  typography.Caption,
		emphPadX:  readoutEmphasisPadX,
		emphPadY:  theme.SpaceHairline,
	}
}

// measure populates per-row text widths and line heights using the active
// readout typography so visual layout and dock-height checks share one source.
func (r *chartReadout) measure(c *ui.Context, minWidth float32) {
	st := r.style(theme.TokensOf(c).Typography)
	family := c.Theme().Font
	lang := c.Locale()
	titleFont := ui.Font{Family: family, Size: st.titleSize, Weight: 600, Lang: lang}
	labelFont := ui.Font{Family: family, Size: st.fontSize, Lang: lang}
	boldLabelFont := ui.Font{Family: family, Size: st.fontSize, Weight: 600, Lang: lang}
	valueFont := ui.Font{Family: family, Size: st.fontSize, Weight: 600, Features: "tnum", Lang: lang}

	var width float32
	width, r.titleHeight = ui.ShapeText(r.title, titleFont, 0).Size()
	extraRowW := float32(0)
	if r.hasEmphasis {
		extraRowW = 2 * st.emphPadX
	}
	for i := range r.rows {
		row := &r.rows[i]
		lf := labelFont
		dotWidth := st.dotSize + st.rowGap
		if row.total {
			lf = boldLabelFont
			dotWidth = 0
		} else if row.emphasized {
			lf = boldLabelFont
		}
		row.labelWidth, row.labelHeight = ui.ShapeText(row.label, lf, 0).Size()
		row.valueWidth, row.valueHeight = ui.ShapeText(row.value, valueFont, 0).Size()
		width = max(width, dotWidth+row.labelWidth+st.rowGap+row.valueWidth+extraRowW)
	}
	// Keep compact readings steady and allow for the border and pixel rounding.
	r.preferredWidth = max(minWidth, width+2*st.padX+4)
}

// heightForWidth computes the panel height at width from measured text line
// heights, accounting for rows whose label and value wrap onto two lines.
func (r chartReadout) heightForWidth(width float32, typography theme.TypographyTokens) float32 {
	st := r.style(typography)
	innerW := max(0, width-2*st.padX-2)
	extraRowW := float32(0)
	extraRowH := float32(0)
	if r.hasEmphasis {
		extraRowW = 2 * st.emphPadX
		extraRowH = 2 * st.emphPadY
	}
	titleH := max(r.titleHeight, st.titleSize)
	// Top/bottom padding + border (2) + title + gap + divider.
	h := 2*st.padY + 2 + titleH + st.gap + 1
	for i, row := range r.rows {
		if row.total && i > 0 {
			h += st.gap + 1
		}
		dotW := st.dotSize + st.rowGap
		if row.total {
			dotW = 0
		}
		lblH := max(row.labelHeight, st.fontSize)
		valH := max(row.valueHeight, st.fontSize)
		rowH := max(lblH, valH, st.dotSize)
		if innerW > 0 && dotW+row.labelWidth+st.rowGap+row.valueWidth+extraRowW > innerW {
			rowH = max(lblH, st.dotSize) + valH
		}
		h += st.gap + rowH + extraRowH
	}
	return h
}

func appendOrderedSeriesIndices(dst []int, s *LineChartState, index int, reverseStack bool) []int {
	if reverseStack {
		// Vertical stacks place positive bands upward from 0 (highest index on top)
		// and negative bands downward from 0 (lowest index closest to 0).
		for k := len(s.data.Series) - 1; k >= 0; k-- {
			series := s.data.Series[k]
			if !s.hidden[series.ID] {
				if v := series.Values[index]; !math.IsNaN(v) && v > 0 {
					dst = append(dst, k)
				}
			}
		}
		for k, series := range s.data.Series {
			if !s.hidden[series.ID] {
				if v := series.Values[index]; math.IsNaN(v) || v <= 0 {
					dst = append(dst, k)
				}
			}
		}
		return dst
	}
	for k, series := range s.data.Series {
		if !s.hidden[series.ID] {
			dst = append(dst, k)
		}
	}
	return dst
}

func newChartReadout(c *ui.Context, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, reverseStack bool) chartReadout {
	t := theme.TokensOf(c)
	title := s.data.Points[index].Label
	orderedIdx := appendOrderedSeriesIndices(make([]int, 0, len(s.data.Series)), s, index, reverseStack)
	rows := make([]readoutRow, 0, len(orderedIdx)+1)
	for _, k := range orderedIdx {
		series := s.data.Series[k]
		value := chartSeriesValue(c, series.Values[index], geometry, index, format)
		rows = append(rows, readoutRow{seriesID: series.ID, label: series.Label, value: value, color: s.lineColor(t, series)})
	}
	if geometry != nil && geometry.mode != AreaOverlay {
		rows = append(rows, readoutRow{label: i18n.Text(c, "areaTotal", nil), value: stackTotal(c, geometry, index, format), total: true})
	}
	r := chartReadout{title: title, rows: rows}
	r.measure(c, readoutMinWidth)
	return r
}

func (r chartReadout) render(c *ui.Context, panel ui.Element) {
	t := theme.TokensOf(c)
	t.ApplyFloating(panel)
	if t.Mode != theme.AppearanceBlack {
		// Keep the chart's existing shadow around the clipped readout.
		t.Shadow.Floating.Apply(panel)
	}
	st := r.style(t.Typography)
	panel.Clip().
		Padding(st.padY, st.padX).
		Gap(st.gap).
		Children(func() {
			ui.Text(c, r.title).FontSize(st.titleSize).FontWeight(600).TextColor(t.Text.Primary).SingleLine()
			chartReadoutDivider(c)
			for i, row := range r.rows {
				if row.total && i > 0 {
					chartReadoutDivider(c)
				}
				row.render(c, t, st, r.hasEmphasis)
			}
		})
}
