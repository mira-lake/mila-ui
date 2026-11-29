package chart

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func formatCompactShare(value, total float64) string {
	pct := 100 * stackFraction(value, total)
	if value > 0 && pct < 0.05 {
		return "<0.1%"
	}
	return trimDecimalZero(fmt.Sprintf("%.1f", pct)) + "%"
}

func barReadoutSharesEligible(s *LineChartState, g *areaChartGeometry, index int, o BarChartOptions) bool {
	if !o.ShowShares || o.Mode != BarStacked || g == nil || !g.complete[index] || g.total[index] <= 0 {
		return false
	}
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		v := series.Values[index]
		if math.IsNaN(v) || v < 0 {
			return false
		}
	}
	return true
}

func withUnit(text, unit string) string {
	if unit == "" {
		return text
	}
	return text + " " + unit
}

// buildBarReadoutModel constructs the unmeasured row model (shared between
// assistive readings and visual rendering) without performing text layout.
func buildBarReadoutModel(
	c *ui.Context,
	s *LineChartState,
	g *areaChartGeometry,
	index int,
	format func(float64) string,
	o BarChartOptions,
	target *readoutRow,
	reverseStack bool,
) chartReadout {
	t := theme.TokensFor(c.Theme())
	title := s.data.Points[index].Label
	sharesEligible := barReadoutSharesEligible(s, g, index, o)
	complete := g != nil && index >= 0 && index < len(g.complete) && g.complete[index]

	formatSeries := func(v float64) (display, accessible string) {
		if o.Mode == BarNormalized {
			if math.IsNaN(v) {
				missing := i18n.Text(c, "lineMissing", nil)
				return missing, missing
			}
			base := format(v)
			baseAcc := withUnit(base, o.Unit)
			if g == nil || !g.complete[index] {
				unk := i18n.Text(c, "areaShareUnknown", nil)
				return base + " · " + unk, baseAcc + " · " + unk
			}
			if g.total[index] == 0 {
				return base + " · —", baseAcc + " · —"
			}
			share := fmt.Sprintf("%.1f%%", 100*stackFraction(v, g.total[index]))
			return base + " · " + share, baseAcc + " · " + share
		}
		if math.IsNaN(v) {
			missing := i18n.Text(c, "lineMissing", nil)
			return missing, missing
		}
		base := format(v)
		baseAcc := withUnit(base, o.Unit)
		if sharesEligible {
			share := formatCompactShare(v, g.total[index])
			return base + " · " + share, baseAcc + " · " + share
		}
		return base, baseAcc
	}

	var ordered []LineChartSeries
	if o.SortReadoutByValue {
		ordered = make([]LineChartSeries, 0, len(s.data.Series))
		for _, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			v := series.Values[index]
			if complete && !math.IsNaN(v) && v == 0 {
				continue
			}
			ordered = append(ordered, series)
		}
		slices.SortStableFunc(ordered, func(a, b LineChartSeries) int {
			va, vb := a.Values[index], b.Values[index]
			aNaN, bNaN := math.IsNaN(va), math.IsNaN(vb)
			if aNaN != bNaN {
				if aNaN {
					return 1
				}
				return -1
			}
			if aNaN {
				return 0
			}
			if va > vb {
				return -1
			}
			if va < vb {
				return 1
			}
			return 0
		})
	} else {
		ordered = appendOrderedSeries(make([]LineChartSeries, 0, len(s.data.Series)), s, index, reverseStack)
	}

	rows := make([]readoutRow, 0, len(ordered)+2)
	for _, series := range ordered {
		display, accessible := formatSeries(series.Values[index])
		rows = append(rows, readoutRow{
			seriesID:        series.ID,
			label:           series.Label,
			value:           display,
			accessibleValue: accessible,
			color:           s.lineColor(t, series),
		})
	}
	if g != nil && g.mode != AreaOverlay {
		totDisplay := stackTotal(c, g, index, format)
		totAcc := totDisplay
		if g.complete[index] {
			totAcc = withUnit(totDisplay, o.Unit)
		}
		rows = append(rows, readoutRow{
			label:           i18n.Text(c, "areaTotal", nil),
			value:           totDisplay,
			accessibleValue: totAcc,
			total:           true,
		})
	}
	if target != nil {
		tr := *target
		if tr.accessibleValue == "" {
			tr.accessibleValue = withUnit(tr.value, o.Unit)
		}
		rows = append(rows, tr)
	}
	return chartReadout{
		title:   title,
		rows:    rows,
		compact: o.Segmented || o.ShowShares || o.SortReadoutByValue,
	}
}

func barFloatingReadout(c *ui.Context, area ui.Element, band chart.Span, horizontal bool, readout chartReadout) bool {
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
	plotH := plot.H
	if plot == (ui.Rect{}) {
		plotW = winW
	}
	width := min(readout.preferredWidth, plotW*.97)
	x, y, hAlign, vAlign := float32(.98), float32(.96), ui.End, ui.Start
	if horizontal {
		width = min(width, plotW*.96)
		if width < minWidth {
			return false
		}
		panelH := readout.heightForWidth(width)
		if plotH > 0 {
			const vMargin = float32(.04)
			spaceAbove := max(0, band.Lo-vMargin) * plotH
			spaceBelow := max(0, (1-vMargin)-band.Hi) * plotH
			if max(spaceAbove, spaceBelow) < panelH {
				return false
			}
			if spaceBelow > spaceAbove {
				y, vAlign = vMargin, ui.End
			}
		} else if band.Mid() < .5 {
			y, vAlign = .04, ui.End
		}
	} else {
		const gap, margin = float32(.02), float32(.015)
		left, right := band.Lo-gap, band.Hi+gap
		leftSpace, rightSpace := left-margin, 1-margin-right
		x = left
		if rightSpace >= leftSpace {
			x, hAlign = right, ui.Start
		}
		width = min(width, max(leftSpace, rightSpace)*plotW)
		if width < minWidth {
			return false
		}
		// Keep vertical floating readouts bounded within the plot height so
		// tall multi-row panels on short plots dock instead of spilling onto
		// adjacent controls or getting clipped by an outer scroll container.
		if plotH > 0 {
			const vMargin = float32(.04)
			panelH := readout.heightForWidth(width)
			if panelH > plotH*(1-vMargin) {
				return false
			}
		}
	}
	c.Key("shared-readout")
	chart.Anchor(c, x, y, hAlign, vAlign, func() {
		readout.render(c, ui.Column(c).Width(width))
	}).IgnoreInput(true).ZIndex(10)
	return true
}
