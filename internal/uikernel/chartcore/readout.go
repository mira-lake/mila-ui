package chartcore

import (
	"cmp"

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
	return placeTrendReadout(avail, panelW, panelH, anchorX, anchors, func(cand Rect, leftX, rightX, centerX, w float32) (gapPen, localPen, curvePen int) {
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
		return gapPen, localPen, curvePen
	})
}

func placeTrendReadout(
	avail Rect,
	panelW, panelH float32,
	anchorX float32,
	anchors []float32,
	scoreCurve func(cand Rect, leftX, rightX, centerX, w float32) (gapPen, localPen, curvePen int),
) Rect {
	w := min(panelW, max(0, avail.W))
	h := min(panelH, max(0, avail.H))
	if !kernelbase.PosFinite32(w) || !kernelbase.PosFinite32(h) || !kernelbase.IsFiniteRect(avail) || !kernelbase.IsFinite32(anchorX) || !kernelbase.IsFinite32(panelW) || !kernelbase.IsFinite32(panelH) {
		return Rect{}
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
		gapPen, localPen, curvePen := scoreCurve(cand, leftX, rightX, centerX, w)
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

type trendReadoutCacheKey struct {
	owner      any
	revision   uint64
	visibility uint64
	clamp      bool
	geometry   *AreaGeometry
	firstX     *float32
	count      int
	geomMode   AreaMode
	yLo, yHi   float64
	plotW      float32
	plotH      float32
}

const (
	trendReadoutDirectLimit = 64
	trendReadoutSortedLimit = 512
	trendReadoutGridMaxCols = 256
	trendReadoutGridMaxRows = 128
	trendReadoutCellSize    = float32(4)
)

// TrendReadoutIndex caches projected curve occupancy across hover steps so
// moving the inspection cursor avoids rescanning all series points. Small plots
// stay on direct point scanning, medium plots binary-search X-sorted points,
// and large plots query an O(1) 2D summed-area occupancy table.
type TrendReadoutIndex struct {
	valid       bool
	key         trendReadoutCacheKey
	mode        uint8 // 0: direct, 1: sorted, 2: grid SAT
	points      []Point2D
	gapXs       []float32
	cols        int
	rows        int
	cellW       float32
	cellH       float32
	sat         []int32
	anchors     []float32
	visibleVals [][]float64
}

// DiscardStale releases an idle index after its projection has been replaced.
func (idx *TrendReadoutIndex) DiscardStale(s *TrendState, g *AreaGeometry) {
	if idx.valid && (idx.key.revision != s.GeometryRev() || idx.key.visibility != s.Visibility() || idx.key.geometry != g) {
		*idx = TrendReadoutIndex{}
	}
}

// Place caches curve occupancy for (owner, s, g, xs, y, plotW, plotH) and
// returns the optimal floating readout rectangle for selected. When customAnchors
// is non-nil (for example during an active transition), those Y anchors are used
// directly instead of target snapshot anchors. The owner must be comparable.
// Supply immutable geometry and X positions for each projection.
func (idx *TrendReadoutIndex) Place(
	owner any,
	s *TrendState,
	g *AreaGeometry,
	xs []float32,
	y Linear,
	selected int,
	plotW, plotH float32,
	avail Rect,
	panelW, panelH, anchorX float32,
	customAnchors []float32,
) Rect {
	if !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) {
		return PlaceTrendReadout(avail, panelW, panelH, anchorX, nil, nil)
	}
	key := trendReadoutCacheKey{
		owner:      owner,
		revision:   s.GeometryRev(),
		visibility: s.Visibility(),
		geometry:   g,
		clamp:      y.Clamp,
		count:      len(xs),
		yLo:        y.Lo,
		yHi:        y.Hi,
		plotW:      plotW,
		plotH:      plotH,
	}
	if len(xs) > 0 {
		key.firstX = &xs[0]
	}
	if g != nil {
		key.geomMode = g.Mode
	}
	if !idx.valid || idx.key != key {
		idx.rebuild(key, s, g, xs, y, plotW, plotH)
	}
	anchors := customAnchors
	if anchors == nil {
		idx.anchors = collectTrendAnchors(idx.anchors, s, g, y, selected, plotH)
		anchors = idx.anchors
	}
	switch idx.mode {
	case 0:
		return PlaceTrendReadout(avail, panelW, panelH, anchorX, anchors, idx.points)
	case 1:
		return placeTrendReadout(avail, panelW, panelH, anchorX, anchors, idx.scoreSorted)
	default:
		return placeTrendReadout(avail, panelW, panelH, anchorX, anchors, idx.scoreGrid)
	}
}

func collectTrendAnchors(dst []float32, s *TrendState, g *AreaGeometry, y Linear, selected int, plotH float32) []float32 {
	dst = dst[:0]
	if selected < 0 || plotH <= 0 {
		return dst
	}
	for k, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		values := series.Values
		if g != nil && k < len(g.High) && len(g.High[k]) == len(values) {
			values = g.High[k]
		}
		if selected >= len(values) {
			continue
		}
		val := values[selected]
		if math.IsNaN(val) {
			continue
		}
		yf := y.At(val)
		if yf >= 0 && yf <= 1 {
			dst = append(dst, (1-yf)*plotH)
		}
	}
	return dst
}

func (idx *TrendReadoutIndex) rebuild(key trendReadoutCacheKey, s *TrendState, g *AreaGeometry, xs []float32, y Linear, plotW, plotH float32) {
	idx.valid = true
	idx.key = key
	visibleSeries := s.VisibleCount()
	nPts := len(xs)
	total := visibleSeries * nPts
	if cap(idx.gapXs) > 1024 && total < cap(idx.gapXs)/4 {
		idx.gapXs = nil
	}

	if visibleSeries == 0 || nPts == 0 {
		idx.mode = 0
		idx.points = idx.points[:0]
		idx.gapXs = idx.gapXs[:0]
		idx.sat = nil
		return
	}

	if total <= trendReadoutDirectLimit {
		idx.mode = 0
		idx.gapXs = idx.gapXs[:0]
		idx.sat = nil
		idx.anchors, idx.points = CollectTrendReadoutPoints(idx.anchors, idx.points, s, g, xs, y, -1, plotW, plotH)
		return
	}

	// Pre-collect visible series slices once so the inner point loop never queries s.hidden.
	idx.visibleVals = idx.visibleVals[:0]
	for k, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		values := series.Values
		if g != nil && k < len(g.High) && len(g.High[k]) == len(values) {
			values = g.High[k]
		}
		if len(values) > 0 {
			idx.visibleVals = append(idx.visibleVals, values)
		}
	}
	defer func() {
		clear(idx.visibleVals)
		idx.visibleVals = idx.visibleVals[:0]
	}()

	if total <= trendReadoutSortedLimit {
		idx.mode = 1
		idx.points = idx.points[:0]
		idx.gapXs = idx.gapXs[:0]
		idx.sat = nil
		for i := range nPts {
			px := xs[i] * plotW
			for _, values := range idx.visibleVals {
				if i >= len(values) {
					continue
				}
				val := values[i]
				if math.IsNaN(val) {
					if trendPointVisibleAt(values, y, i-1) || trendPointVisibleAt(values, y, i+1) {
						idx.gapXs = append(idx.gapXs, px)
					}
					continue
				}
				yf := y.At(val)
				if yf < 0 || yf > 1 {
					continue
				}
				idx.points = append(idx.points, Point2D{X: px, Y: (1 - yf) * plotH})
			}
		}
		return
	}

	// Large dataset: build 2D summed-area table for O(1) candidate overlap queries.
	idx.mode = 2
	idx.points = nil
	idx.gapXs = idx.gapXs[:0]
	cols := max(1, min(trendReadoutGridMaxCols, int(math.Ceil(float64(plotW/trendReadoutCellSize)))))
	rows := max(1, min(trendReadoutGridMaxRows, int(math.Ceil(float64(plotH/trendReadoutCellSize)))))
	idx.cols, idx.rows = cols, rows
	idx.cellW, idx.cellH = plotW/float32(cols), plotH/float32(rows)
	stride := cols + 1
	need := (rows + 1) * stride
	if cap(idx.sat) < need {
		idx.sat = make([]int32, need)
	} else {
		idx.sat = idx.sat[:need]
		clear(idx.sat)
	}
	invW, invH := float32(cols)/plotW, float32(rows)/plotH
	for i := range nPts {
		px := xs[i] * plotW
		col := max(0, min(cols-1, int(px*invW)))
		for _, values := range idx.visibleVals {
			if i >= len(values) {
				continue
			}
			val := values[i]
			if math.IsNaN(val) {
				if trendPointVisibleAt(values, y, i-1) || trendPointVisibleAt(values, y, i+1) {
					idx.gapXs = append(idx.gapXs, px)
				}
				continue
			}
			yf := y.At(val)
			if yf < 0 || yf > 1 {
				continue
			}
			py := (1 - yf) * plotH
			row := max(0, min(rows-1, int(py*invH)))
			idx.sat[(row+1)*stride+(col+1)]++
		}
	}
	// Build 2D prefix sums in place.
	for r := 1; r <= rows; r++ {
		rowOff := r * stride
		prevOff := (r - 1) * stride
		var rowSum int32
		for c := 1; c <= cols; c++ {
			rowSum += idx.sat[rowOff+c]
			idx.sat[rowOff+c] = idx.sat[prevOff+c] + rowSum
		}
	}
}

func trendPointVisibleAt(values []float64, y Linear, i int) bool {
	if i < 0 || i >= len(values) {
		return false
	}
	yf := y.At(values[i])
	return yf >= 0 && yf <= 1
}

func countRangeFloat32(sorted []float32, lo, hi float32) int {
	if len(sorted) == 0 || hi < lo {
		return 0
	}
	l, r := 0, len(sorted)
	for l < r {
		m := int(uint(l+r) >> 1)
		if sorted[m] < lo {
			l = m + 1
		} else {
			r = m
		}
	}
	start := l
	l, r = start, len(sorted)
	for l < r {
		m := int(uint(l+r) >> 1)
		if sorted[m] <= hi {
			l = m + 1
		} else {
			r = m
		}
	}
	return l - start
}

func (idx *TrendReadoutIndex) scoreSorted(cand Rect, leftX, rightX, centerX, w float32) (gapPen, localPen, curvePen int) {
	xLo, xHi := cand.X-4, cand.X+cand.W+4
	yLo, yHi := cand.Y-4, cand.Y+cand.H+4
	gapPen = countRangeFloat32(idx.gapXs, max(xLo, leftX), min(xHi, rightX+w))
	pts := idx.points
	// Binary search start index where pt.X >= xLo.
	l, r := 0, len(pts)
	for l < r {
		m := int(uint(l+r) >> 1)
		if pts[m].X < xLo {
			l = m + 1
		} else {
			r = m
		}
	}
	for i := l; i < len(pts); i++ {
		pt := pts[i]
		if pt.X > xHi {
			break
		}
		if pt.Y >= yLo && pt.Y <= yHi {
			curvePen++
			if pt.X >= centerX && pt.X <= centerX+w {
				localPen++
			}
		}
	}
	return gapPen, localPen, curvePen
}

func (idx *TrendReadoutIndex) satRectSum(xLo, xHi, yLo, yHi float32) int {
	if xHi < xLo || yHi < yLo || idx.cols == 0 || idx.rows == 0 {
		return 0
	}
	c0 := max(0, min(idx.cols, int(math.Floor(float64(xLo/idx.cellW)))))
	c1 := max(0, min(idx.cols, int(math.Floor(float64(xHi/idx.cellW)))+1))
	r0 := max(0, min(idx.rows, int(math.Floor(float64(yLo/idx.cellH)))))
	r1 := max(0, min(idx.rows, int(math.Floor(float64(yHi/idx.cellH)))+1))
	if c1 <= c0 || r1 <= r0 {
		return 0
	}
	stride := idx.cols + 1
	return int(idx.sat[r1*stride+c1] - idx.sat[r0*stride+c1] - idx.sat[r1*stride+c0] + idx.sat[r0*stride+c0])
}

func (idx *TrendReadoutIndex) scoreGrid(cand Rect, leftX, rightX, centerX, w float32) (gapPen, localPen, curvePen int) {
	xLo, xHi := cand.X-4, cand.X+cand.W+4
	yLo, yHi := cand.Y-4, cand.Y+cand.H+4
	gapPen = countRangeFloat32(idx.gapXs, max(xLo, leftX), min(xHi, rightX+w))
	curvePen = idx.satRectSum(xLo, xHi, yLo, yHi)
	if curvePen > 0 {
		localPen = idx.satRectSum(max(xLo, centerX), min(xHi, centerX+w), yLo, yHi)
	}
	return gapPen, localPen, curvePen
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
	if horizontal {
		width = min(width, plotW*0.96)
		if width < minWidth {
			return BarFloatingPlacement{}
		}
		panelH := heightForWidth(width)
		if !kernelbase.IsFinite32(panelH) {
			return BarFloatingPlacement{}
		}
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
		HAlign: hAlign,
		VAlign: vAlign,
	}
}
