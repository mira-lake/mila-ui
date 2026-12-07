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

type barReadoutOrderKey struct {
	owner        *BarChartState
	revision     uint64
	visibility   uint64
	index        int
	sortByValue  bool
	reverseStack bool
}

type barReadoutOrderCache struct {
	valid   bool
	key     barReadoutOrderKey
	indices []int
}

func (cache *barReadoutOrderCache) clear() {
	if !cache.valid && cache.indices == nil && cache.key.owner == nil {
		return
	}
	cache.valid = false
	cache.key = barReadoutOrderKey{}
	cache.indices = nil
}

func (cache *barReadoutOrderCache) seriesIndices(
	state *BarChartState,
	g *areaChartGeometry,
	index int,
	sortByValue, reverseStack bool,
) []int {
	s := &state.trend
	key := barReadoutOrderKey{
		owner:        state,
		revision:     state.revision,
		visibility:   s.visibility,
		index:        index,
		sortByValue:  sortByValue,
		reverseStack: reverseStack,
	}
	if cache.valid && cache.key == key {
		return cache.indices
	}
	complete := g != nil && index >= 0 && index < len(g.complete) && g.complete[index]
	out := cache.indices[:0]
	if sortByValue {
		for k, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			v := series.Values[index]
			if complete && !math.IsNaN(v) && v == 0 {
				continue
			}
			out = append(out, k)
		}
		slices.SortStableFunc(out, func(a, b int) int {
			va, vb := s.data.Series[a].Values[index], s.data.Series[b].Values[index]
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
		out = appendOrderedSeriesIndices(out, s, index, reverseStack)
	}
	cache.valid = true
	cache.key = key
	cache.indices = out
	return out
}

type barReadoutLayoutState struct {
	active bool
	usedW  float32
	usedH  float32
}

func (l *barReadoutLayoutState) observe(r ui.Rect) bool {
	if !l.active || r.W <= 0 || r.H <= 0 {
		return false
	}
	return math.Abs(float64(r.W-l.usedW)) > 0.5 || math.Abs(float64(r.H-l.usedH)) > 0.5
}

// buildBarReadoutModel constructs the unmeasured row model (shared between
// assistive readings and visual rendering) without performing text layout.
func buildBarReadoutModel(
	c *ui.Context,
	state *BarChartState,
	orderCache *barReadoutOrderCache,
	g *areaChartGeometry,
	index int,
	format func(float64) string,
	o BarChartOptions,
	target *readoutRow,
	reverseStack bool,
) chartReadout {
	s := &state.trend
	t := theme.TokensOf(c)
	title := s.data.Points[index].Label
	sharesEligible := barReadoutSharesEligible(s, g, index, o)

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

	orderedIdx := orderCache.seriesIndices(state, g, index, o.SortReadoutByValue, reverseStack)
	rows := make([]readoutRow, 0, len(orderedIdx)+2)
	for _, k := range orderedIdx {
		series := s.data.Series[k]
		val := series.Values[index]
		display, accessible := formatSeries(val)
		rows = append(rows, readoutRow{
			seriesID:        series.ID,
			label:           series.Label,
			value:           display,
			accessibleValue: accessible,
			color:           barSeriesColor(s, t, series, val, o.NegativeColor),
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

func barSeriesColor(s *LineChartState, t theme.Tokens, series LineChartSeries, value float64, negativeColor ui.Color) ui.Color {
	color := s.lineColor(t, series)
	if value < 0 && negativeColor != (ui.Color{}) {
		return negativeColor
	}
	return color
}

func barFloatingReadout(c *ui.Context, area ui.Element, layoutState *barReadoutLayoutState, band chart.Span, horizontal bool, readout chartReadout, barTops []barFootprint) bool {
	const minWidth = float32(120)
	plot := area.LayoutBounds()
	winW, _ := c.Size()
	layoutState.active = true
	layoutState.usedW = plot.W
	layoutState.usedH = plot.H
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
		panelH := readout.heightForWidth(width, theme.TokensOf(c).Typography)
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
		width = min(width, max(leftSpace, rightSpace)*plotW)
		if width < minWidth {
			return false
		}
		var panelH float32
		if plotH > 0 {
			const vMargin = float32(.04)
			panelH = readout.heightForWidth(width, theme.TokensOf(c).Typography)
			if panelH > plotH*(1-vMargin) {
				return false
			}
		}
		chooseRight := rightSpace >= leftSpace
		if plotW > 0 && plotH > 0 && leftSpace*plotW >= width && rightSpace*plotW >= width && len(barTops) > 0 {
			wFrac := width / plotW
			hFrac := panelH / plotH
			panelLoY := max(float32(0), .96-hFrac)
			scoreSide := func(loX, hiX float32) float32 {
				var pen float32
				for _, b := range barTops {
					if b.xHi > loX && b.xLo < hiX && b.yHi > panelLoY {
						pen += min(b.xHi, hiX) - max(b.xLo, loX)
					}
				}
				return pen
			}
			leftPen := scoreSide(left-wFrac, left)
			rightPen := scoreSide(right, right+wFrac)
			if rightPen < leftPen {
				chooseRight = true
			} else if leftPen < rightPen {
				chooseRight = false
			}
		}
		x = left
		if chooseRight {
			x, hAlign = right, ui.Start
		}
	}
	c.Key("shared-readout")
	chart.Anchor(c, x, y, hAlign, vAlign, func() {
		readout.render(c, ui.Column(c).Width(width))
	}).IgnoreInput(true).ZIndex(10)
	return true
}

type barFootprint struct {
	xLo, xHi, yHi float32
}
