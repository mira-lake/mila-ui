package chart

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func barValueFormat(c *ui.Context, g *areaChartGeometry, index int, format func(float64) string) func(float64) string {
	if g.mode != AreaNormalized {
		return format
	}
	unknown := i18n.Text(c, "areaShareUnknown", nil)
	return func(value float64) string {
		text := format(value)
		if !g.complete[index] {
			return text + " · " + unknown
		}
		if g.total[index] == 0 {
			return text + " · —"
		}
		// The ratio is bounded; multiplying an original supported value by
		// 100 first can overflow even when its share is ordinary.
		return text + fmt.Sprintf(" · %.1f%%", (value/g.total[index])*100)
	}
}

func barTotal(c *ui.Context, g *areaChartGeometry, index int, format func(float64) string) string {
	if g.complete[index] {
		return format(g.total[index])
	}
	return i18n.Text(c, "lineMissing", nil)
}

func barReading(c *ui.Context, s *LineChartState, g *areaChartGeometry, index int, format func(float64) string, unit string) string {
	valueFormat := barValueFormat(c, g, index, format)
	var b strings.Builder
	b.WriteString(s.data.Points[index].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		value := i18n.Text(c, "lineMissing", nil)
		if v := series.Values[index]; !math.IsNaN(v) {
			value = valueFormat(v)
		}
		fmt.Fprintf(&b, ", %s: %s %s", series.Label, value, unit)
	}
	if g.mode != AreaOverlay {
		fmt.Fprintf(&b, ", %s: %s %s", i18n.Text(c, "areaTotal", nil), barTotal(c, g, index, format), unit)
	}
	return b.String()
}

func barFloatingReadout(c *ui.Context, area ui.Element, band chart.Span, horizontal bool, state *BarChartState, g *areaChartGeometry, format func(float64) string) bool {
	const minWidth = float32(120)
	plot := area.LayoutBounds()
	winW, winH := c.Size()
	windowSize := [2]float32{winW, winH}
	lastWindowSize := ui.Local(area, "bar.readout-size", func() [2]float32 { return [2]float32{} })
	if *lastWindowSize != windowSize {
		// Plot bounds describe the previous layout. Read them again after
		// the first layout or a window resize has committed.
		*lastWindowSize = windowSize
		c.Invalidate()
	}
	plotW := plot.W
	if plot == (ui.Rect{}) {
		plotW = winW
	}
	width := chartReadoutWidth(plotW)
	x, y, hAlign, vAlign := float32(.98), float32(.96), ui.End, ui.Start
	if horizontal {
		width = min(width, plotW*.96)
		if band.Mid() < .5 {
			y, vAlign = .04, ui.End
		}
	} else {
		const gap, margin = float32(.028), float32(.015)
		left, right := band.Lo-gap, band.Hi+gap
		leftSpace, rightSpace := left-margin, 1-margin-right
		x = left
		if rightSpace >= leftSpace {
			x, hAlign = right, ui.Start
		}
		width = min(width, max(leftSpace, rightSpace)*plotW)
	}
	// Leave room for the reading's label and value, including their padding.
	if width < minWidth {
		return false
	}
	c.Key("shared-readout")
	chart.Anchor(c, x, y, hAlign, vAlign, func() {
		barReadout(c, state, g, state.trend.selected, format, width)
	}).IgnoreInput(true).ZIndex(2)
	return true
}

func barReadout(c *ui.Context, state *BarChartState, g *areaChartGeometry, index int, format func(float64) string, width float32) {
	s := &state.trend
	chartReadout(c, s, nil, index, barValueFormat(c, g, index, format), width, func() {
		if g.mode != AreaOverlay {
			chartReadoutDivider(c)
			chartReadoutRow(c, ui.Color{}, i18n.Text(c, "areaTotal", nil), barTotal(c, g, index, format), false, true)
		}
		if target, ok := state.targets[s.data.Points[index].ID]; ok {
			chartReadoutRow(c, c.Theme().Warning, barTargetLabel(c, target), format(target.Value), true, false)
		}
	})
}
