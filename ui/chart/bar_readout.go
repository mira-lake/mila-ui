package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	chartReadout(c, s, g, index, format, width, func() {
		if target, ok := state.targets[s.data.Points[index].ID]; ok {
			chartReadoutRow(c, theme.TokensFor(c.Theme()).Chart.Threshold, barTargetLabel(c, target), format(target.Value), true, false)
		}
	})
}
