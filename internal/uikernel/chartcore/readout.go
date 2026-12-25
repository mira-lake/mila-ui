package chartcore

import (
	"cmp"
	"fmt"
	"math"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ReadoutStyleMetrics captures the spacing and typography metrics used to size
// and wrap floating or docked chart readout panels.
type ReadoutStyleMetrics struct {
	PadY, PadX, Gap     float32
	RowGap, DotSize     float32
	TitleSize, FontSize float32
	EmphPadX, EmphPadY  float32
}

// ReadoutRowMetrics holds the text and measured dimensions of one readout row.
type ReadoutRowMetrics struct {
	SeriesID        string
	Label, Value    string
	AccessibleValue string
	Total           bool
	Emphasized      bool
	LabelWidth      float32
	LabelHeight     float32
	ValueWidth      float32
	ValueHeight     float32
}

// ReadoutAccessibleText formats the title and all readout rows into one spoken summary.
func ReadoutAccessibleText(title string, rows []ReadoutRowMetrics) string {
	var b strings.Builder
	b.WriteString(title)
	for _, row := range rows {
		val := row.AccessibleValue
		if val == "" {
			val = row.Value
		}
		fmt.Fprintf(&b, ", %s: %s", row.Label, val)
	}
	return b.String()
}

func (row *ReadoutRowMetrics) width(st ReadoutStyleMetrics, hasEmphasis bool) float32 {
	w := row.LabelWidth + st.RowGap + row.ValueWidth
	if !row.Total {
		w += st.DotSize + st.RowGap
	}
	if hasEmphasis {
		w += 2 * st.EmphPadX
	}
	return w
}

// ReadoutPreferredWidth calculates the desired panel width from measured title
// and row widths while respecting minWidth and emphasis padding.
func ReadoutPreferredWidth(titleWidth float32, rows []ReadoutRowMetrics, st ReadoutStyleMetrics, hasEmphasis bool, minWidth float32) float32 {
	width := titleWidth
	for i := range rows {
		width = max(width, rows[i].width(st, hasEmphasis))
	}
	return max(minWidth, width+2*st.PadX+4)
}

// ReadoutHeightForWidth calculates the panel height at width, accounting for
// rows whose label and value wrap onto two lines.
func ReadoutHeightForWidth(titleHeight float32, rows []ReadoutRowMetrics, width float32, st ReadoutStyleMetrics, hasEmphasis bool) float32 {
	h, _ := readoutSize(titleHeight, rows, width, st, hasEmphasis)
	return h
}

func readoutSize(titleHeight float32, rows []ReadoutRowMetrics, width float32, st ReadoutStyleMetrics, hasEmphasis bool) (height, widestRow float32) {
	innerW := max(0, width-2*st.PadX-2)
	extraRowH := float32(0)
	if hasEmphasis {
		extraRowH = 2 * st.EmphPadY
	}
	height = readoutHeaderHeight(titleHeight, st)
	for i := range rows {
		row := &rows[i]
		if row.Total && i > 0 {
			height += st.Gap + 1
		}
		rowW := row.width(st, hasEmphasis)
		widestRow = max(widestRow, rowW)
		lblH := max(row.LabelHeight, st.FontSize)
		valH := max(row.ValueHeight, st.FontSize)
		rowH := max(lblH, valH, st.DotSize)
		if innerW > 0 && rowW > innerW {
			rowH = max(lblH, st.DotSize) + valH
		}
		height += st.Gap + rowH + extraRowH
	}
	return height, widestRow
}

func readoutHeaderHeight(titleHeight float32, st ReadoutStyleMetrics) float32 {
	return 2*st.PadY + 2 + max(titleHeight, st.TitleSize) + st.Gap + 1
}

// PlaceTrendReadout positions a floating readout strictly inside avail while
// minimizing overlap with hovered anchor markers, the vertical crosshair, and
// visible curve samples. Uses stack-only storage for zero heap allocations.
func PlaceTrendReadout(
	avail Rect,
	panelW, panelH float32,
	anchorX float32,
	anchors []float32,
	curvePoints []Point2D,
) Rect {
	w := min(panelW, max(0, avail.W))
	h := min(panelH, max(0, avail.H))
	if !kernelbase.PosFinite32(w) || !kernelbase.PosFinite32(h) || !kernelbase.IsFinite64(float64(avail.X)) || !kernelbase.IsFinite64(float64(avail.Y)) ||
		!kernelbase.IsFinite64(float64(avail.W)) || !kernelbase.IsFinite64(float64(avail.H)) || !kernelbase.IsFinite64(float64(anchorX)) {
		return Rect{X: avail.X, Y: avail.Y, W: max(0, w), H: max(0, h)}
	}
	clamp := func(x, y float32) Rect {
		return Rect{
			X: max(avail.X, min(avail.X+avail.W-w, x)),
			Y: max(avail.Y, min(avail.Y+avail.H-h, y)),
			W: w,
			H: h,
		}
	}

	gapX := max(float32(12), avail.W*0.028)
	rightX := anchorX + gapX
	leftX := anchorX - gapX - w
	centerX := anchorX - w/2
	topY := avail.Y
	bottomY := avail.Y + avail.H - h

	preferLeft := anchorX >= avail.X+avail.W/2
	side1, side2 := rightX, leftX
	if preferLeft {
		side1, side2 = leftX, rightX
	}

	type candidateSpec struct {
		x, y     float32
		sideRank int
	}
	var candidates [14]candidateSpec
	nCand := 0
	addCand := func(x, y float32, sideRank int) {
		if nCand < len(candidates) {
			candidates[nCand] = candidateSpec{x: x, y: y, sideRank: sideRank}
			nCand++
		}
	}
	addCand(side1, topY, 0)
	addCand(side1, bottomY, 0)
	addCand(side2, topY, 2)
	addCand(side2, bottomY, 2)

	if len(anchors) > 0 {
		minAY, maxAY := anchors[0], anchors[0]
		for _, ay := range anchors[1:] {
			minAY = min(minAY, ay)
			maxAY = max(maxAY, ay)
		}
		const gapY = float32(14)
		aboveY := minAY - gapY - h
		belowY := maxAY + gapY
		addCand(side1, aboveY, 1)
		addCand(side1, belowY, 1)
		addCand(centerX, aboveY, 1)
		addCand(centerX, belowY, 1)
		addCand(side2, aboveY, 2)
		addCand(side2, belowY, 2)
	}
	addCand(avail.X, topY, 2)
	addCand(avail.X, bottomY, 2)
	addCand(avail.X+avail.W-w, topY, 2)
	addCand(avail.X+avail.W-w, bottomY, 2)

	best := clamp(side1, topY)
	bestAnchor := float32(math.Inf(1))
	bestCross := float32(math.Inf(1))
	var bestGap, bestLocal, bestCurve, bestSide int

	for i := range nCand {
		spec := candidates[i]
		cand := clamp(spec.x, spec.y)
		var anchorPen float32
		for _, ay := range anchors {
			marker := Rect{X: anchorX - 10, Y: ay - 10, W: 20, H: 20}
			anchorPen += RectOverlapArea(cand, marker)
		}
		var crossPen float32
		if cand.X < anchorX+4 && cand.X+cand.W > anchorX-4 {
			crossPen = 1
		}
		// A break has no Y coordinate. Keep gaps within reach of either
		// adjacent panel clear, then favor the samples around the crosshair.
		var gapPen, localPen, curvePen int
		for _, pt := range curvePoints {
			if pt.X < cand.X-4 || pt.X > cand.X+cand.W+4 {
				continue
			}
			if math.IsNaN(float64(pt.Y)) {
				if pt.X >= leftX && pt.X <= rightX+w {
					gapPen++
				}
				continue
			}
			if pt.Y >= cand.Y-4 && pt.Y <= cand.Y+cand.H+4 {
				curvePen++
				if pt.X >= centerX && pt.X <= centerX+w {
					localPen++
				}
			}
		}
		if cmp.Or(
			cmp.Compare(anchorPen, bestAnchor),
			cmp.Compare(crossPen, bestCross),
			cmp.Compare(gapPen, bestGap),
			cmp.Compare(localPen, bestLocal),
			cmp.Compare(curvePen, bestCurve),
			cmp.Compare(spec.sideRank, bestSide),
		) < 0 {
			best, bestAnchor, bestCross = cand, anchorPen, crossPen
			bestGap, bestLocal, bestCurve, bestSide = gapPen, localPen, curvePen, spec.sideRank
			if bestAnchor == 0 && bestCross == 0 && bestGap == 0 && bestCurve == 0 && bestSide == 0 {
				return best
			}
		}
	}
	return best
}

// BarFloatingPlacement describes whether a bar readout fits floating inside the
// plot and, when Fits is true, its normalized anchor coordinates and width.
type BarFloatingPlacement struct {
	Fits           bool
	X, Y           float32
	Width          float32
	HAlign, VAlign Align
	TwoColumns     bool
}

const horizontalReadoutMargin = float32(.04)

// PlaceBarReadoutGrid tries two equal columns when a single column would
// displace content below a horizontal chart near the middle of the plot.
func PlaceBarReadoutGrid(plot Rect, band Span, preferredWidth, titleHeight, columnGap float32,
	rows []ReadoutRowMetrics, st ReadoutStyleMetrics, hasEmphasis bool,
) BarFloatingPlacement {
	if len(rows) < 2 || preferredWidth > plot.W || plot.H <= 0 {
		return BarFloatingPlacement{}
	}
	// Use a centered band so moving to an outer row keeps the same layout.
	room := ((1-(band.Hi-band.Lo))/2 - horizontalReadoutMargin) * plot.H
	singleHeight, widest := readoutSize(titleHeight, rows, preferredWidth, st, hasEmphasis)
	// The title spans the panel. Each cell needs only the widest row
	// and the same rounding allowance as a single-column readout.
	frame := 2*st.PadX + 2
	width := max(preferredWidth, frame+columnGap+2*(widest+2))
	if singleHeight <= room || width > plot.W {
		return BarFloatingPlacement{}
	}
	h := readoutHeaderHeight(titleHeight, st)
	for i := 0; i < len(rows); i += 2 {
		rowH := max(st.FontSize, st.DotSize, rows[i].LabelHeight, rows[i].ValueHeight)
		if i+1 < len(rows) {
			rowH = max(rowH, rows[i+1].LabelHeight, rows[i+1].ValueHeight)
		}
		if hasEmphasis {
			rowH += 2 * st.EmphPadY
		}
		h += st.Gap + rowH
	}
	at := PlaceBarFloatingReadout(plot, plot.W, band, true, width, func(float32) float32 { return h }, nil)
	if !at.Fits || at.Width < width {
		return BarFloatingPlacement{}
	}
	at.TwoColumns = true
	return at
}

// PlaceBarFloatingReadout decides whether a bar readout floats inside plot or
// docks below it, selecting the side with lower bar overlap when both fit.
func PlaceBarFloatingReadout(
	plot Rect,
	winW float32,
	band Span,
	horizontal bool,
	preferredWidth float32,
	heightForWidth func(float32) float32,
	barTops []BarFootprint,
) BarFloatingPlacement {
	const minWidth = float32(120)
	plotW := plot.W
	plotH := plot.H
	if plot == (Rect{}) {
		plotW = winW
	}
	width := min(preferredWidth, plotW*0.97)
	x, y, hAlign, vAlign := float32(0.98), float32(0.96), AlignEnd, AlignStart
	if horizontal {
		width = min(width, plotW*0.96)
		if width < minWidth {
			return BarFloatingPlacement{}
		}
		panelH := heightForWidth(width)
		if plotH > 0 {
			space := max(band.Lo, 1-band.Hi)
			if (space-horizontalReadoutMargin)*plotH < panelH {
				return BarFloatingPlacement{}
			}
			// Share the remaining space so a tight fit still clears the bar.
			margin := min(horizontalReadoutMargin, (space-panelH/plotH)/2)
			y = 1 - margin
		}
		if band.Mid() < 0.5 {
			y, vAlign = 1-y, AlignEnd
		}
	} else {
		const gap, margin = float32(0.02), float32(0.015)
		left, right := band.Lo-gap, band.Hi+gap
		leftSpace, rightSpace := left-margin, 1-margin-right
		width = min(width, max(leftSpace, rightSpace)*plotW)
		if width < minWidth {
			return BarFloatingPlacement{}
		}
		var panelH float32
		if plotH > 0 {
			const vMargin = float32(0.04)
			panelH = heightForWidth(width)
			if panelH > plotH*(1-vMargin) {
				return BarFloatingPlacement{}
			}
		}
		x = left
		if rightSpace >= leftSpace {
			x, hAlign = right, AlignStart
		}
		if plotH > 0 && len(barTops) > 0 {
			wFrac := width / plotW
			panelLoY := max(0, y-panelH/plotH)
			best := float32(math.Inf(1))
			try := func(at float32, align Align) {
				if best == 0 {
					return
				}
				loX, hiX := at, at+wFrac
				if align == AlignEnd {
					loX, hiX = at-wFrac, at
				}
				var pen float32
				for _, b := range barTops {
					if b.XHi > loX && b.XLo < hiX && b.YHi > panelLoY {
						pen += min(b.XHi, hiX) - max(b.XLo, loX)
					}
				}
				if pen < best {
					best, x, hAlign = pen, at, align
				}
			}
			// Stay next to the selected band on ties. An outer corner can
			// clear a tall neighbor even when only one side has room.
			try(x, hAlign)
			if leftSpace*plotW >= width && rightSpace*plotW >= width {
				if rightSpace >= leftSpace {
					try(left, AlignEnd)
				} else {
					try(right, AlignStart)
				}
			}
			if leftSpace*plotW >= width {
				try(margin, AlignStart)
			}
			if rightSpace*plotW >= width {
				try(1-margin, AlignEnd)
			}
		}
	}
	return BarFloatingPlacement{
		Fits:   true,
		X:      x,
		Y:      y,
		Width:  width,
		HAlign: hAlign,
		VAlign: vAlign,
	}
}
