package chartcore

import (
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
		writeReading(&b, row.Label, val)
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

// TrendReadout remembers the physical side until inspection ends.
type TrendReadout struct {
	Left bool
}

// Place stays beside the selected sample even when nearby curves or gaps
// pass under the panel. Keep the current side as long as it fits.
func (p *TrendReadout) Place(avail Rect, panelW, panelH, anchorX float32, anchors []float32) Rect {
	w, h := min(panelW, avail.W), min(panelH, avail.H)
	if !kernelbase.PosFinite32(w) || !kernelbase.PosFinite32(h) || !kernelbase.IsFiniteRect(avail) || !kernelbase.IsFinite32(anchorX) || !kernelbase.IsFinite32(panelW) || !kernelbase.IsFinite32(panelH) {
		return Rect{}
	}
	gap := max(float32(12), avail.W*0.028)
	left, right := anchorX-avail.X, avail.X+avail.W-anchorX
	need := w + gap
	if left < need || right < need {
		p.Left = left > right
	}
	box := Rect{X: anchorX + gap, Y: avail.Y, W: w, H: h}
	if p.Left {
		box.X = anchorX - gap - w
	}
	box.X = max(avail.X, min(avail.X+avail.W-w, box.X))
	if max(left, right) < w+10 {
		// A narrow plot may force the panel across the cursor. Move down
		// only if that exposes more of the selected markers.
		bottom := box
		bottom.Y = avail.Y + avail.H - h
		var topCover, bottomCover float32
		for _, y := range anchors {
			marker := Rect{X: anchorX - 10, Y: y - 10, W: 20, H: 20}
			topCover += RectOverlapArea(box, marker)
			bottomCover += RectOverlapArea(bottom, marker)
		}
		if bottomCover < topCover {
			return bottom
		}
	}
	return box
}

// BarFloatingPlacement describes whether a bar readout fits floating inside the
// plot and, when Fits is true, its normalized anchor coordinates and size.
type BarFloatingPlacement struct {
	Fits           bool
	X, Y           float32
	Width, Height  float32
	HAlign, VAlign Align
	TwoColumns     bool
}

// Reserve up to four DIPs on each side of a tight horizontal card.
// Larger plots need no extra clearance to keep the active bar visible.
func horizontalReadoutMargin(height float32) float32 {
	return min(.04, 8/height)
}

// PlaceBarReadoutGrid tries two equal columns when a single column would
// displace content below a horizontal chart near the middle of the plot.
func PlaceBarReadoutGrid(plot Rect, band Span, preferredWidth, titleHeight, columnGap float32,
	rows []ReadoutRowMetrics, st ReadoutStyleMetrics, hasEmphasis bool,
) BarFloatingPlacement {
	if len(rows) < 2 || preferredWidth > plot.W || plot.H <= 0 {
		return BarFloatingPlacement{}
	}
	// Use a centered band so moving to an outer row keeps the same layout.
	room := ((1-(band.Hi-band.Lo))/2 - horizontalReadoutMargin(plot.H)) * plot.H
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
	if !kernelbase.IsFiniteRect(plot) || !kernelbase.IsFinite32(band.Lo) || !kernelbase.IsFinite32(band.Hi) || !kernelbase.PosFinite32(preferredWidth) || plot == (Rect{}) && !kernelbase.PosFinite32(winW) {
		return BarFloatingPlacement{}
	}
	const minWidth = float32(120)
	plotW := plot.W
	plotH := plot.H
	if plot == (Rect{}) {
		plotW = winW
	}
	width := min(preferredWidth, plotW*0.97)
	x, y, hAlign, vAlign := float32(0.98), float32(0.96), AlignEnd, AlignStart
	var panelH float32
	if horizontal {
		width = min(width, plotW*0.96)
		if width < minWidth {
			return BarFloatingPlacement{}
		}
		panelH = heightForWidth(width)
		if !kernelbase.IsFinite32(panelH) {
			return BarFloatingPlacement{}
		}
		if plotH > 0 {
			space := max(band.Lo, 1-band.Hi)
			margin := horizontalReadoutMargin(plotH)
			if (space-margin)*plotH < panelH {
				return BarFloatingPlacement{}
			}
			// Share the remaining space so a tight fit still clears the bar.
			margin = min(.04, (space-panelH/plotH)/2)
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
		if plotH > 0 {
			const vMargin = float32(0.04)
			panelH = heightForWidth(width)
			if !kernelbase.IsFinite32(panelH) || panelH > plotH*(1-vMargin) {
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
		Height: panelH,
		HAlign: hAlign,
		VAlign: vAlign,
	}
}
