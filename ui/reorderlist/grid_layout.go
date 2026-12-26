package reorderlist

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (d *gridDragState) measureGrid(pos map[string]int) bool {
	if d.grid == nil || !d.grid.Valid() {
		return false
	}
	gridLB := d.grid.Element.LayoutBounds()
	if gridLB.W <= 0 || gridLB.H <= 0 {
		return false
	}

	cells := d.measuredBuf[:0]
	for id, rec := range d.mounted {
		if !rec.el.Valid() {
			continue
		}
		idx, ok := pos[id]
		if !ok {
			continue
		}
		lb := rec.el.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			continue
		}
		cells = append(cells, gridMeasuredCell{
			idx: idx,
			r: ui.Rect{
				X: lb.X - gridLB.X,
				Y: lb.Y - gridLB.Y,
				W: lb.W,
				H: lb.H,
			},
		})
	}
	d.measuredBuf = cells
	if len(cells) == 0 {
		return false
	}

	// Deterministic ascending order by index via plain insertion sort
	// (avoids map-order nondeterminism and generic sort monomorphization).
	for i := 1; i < len(cells); i++ {
		cur := cells[i]
		j := i - 1
		for j >= 0 && cells[j].idx > cur.idx {
			cells[j+1] = cells[j]
			j--
		}
		cells[j+1] = cur
	}

	cellW := cells[0].r.W
	cellH := cells[0].r.H
	halfH := cellH * 0.5
	rtl := d.rtl != nil && d.rtl.Peek()

	var (
		strideX     float32
		wrapStart1  = -1
		wrapStart2  = -1
		maxInOneRow = 1
		curRun      = 1
	)
	for i := 1; i < len(cells); i++ {
		prev, cur := cells[i-1], cells[i]
		if cur.idx == prev.idx+1 {
			dy := cur.r.Y - prev.r.Y
			if dy < 0 {
				dy = -dy
			}
			if dy < halfH {
				if strideX <= 0 {
					dx := cur.r.X - prev.r.X
					if dx < 0 {
						dx = -dx
					}
					if dx > 0 {
						strideX = dx
					}
				}
				curRun++
				if curRun > maxInOneRow {
					maxInOneRow = curRun
				}
			} else if cur.r.Y > prev.r.Y {
				if wrapStart1 < 0 {
					wrapStart1 = cur.idx
				} else if wrapStart2 < 0 {
					wrapStart2 = cur.idx
				}
				curRun = 1
			}
		} else {
			curRun = 1
		}
	}

	cols := 0
	switch {
	case wrapStart1 > 0 && wrapStart2 > wrapStart1:
		cols = wrapStart2 - wrapStart1
	case wrapStart1 > 0 && cells[0].idx == 0:
		cols = wrapStart1
	case wrapStart1 > 0:
		// Estimate from observed row geometry and snap to a divisor of wrapStart1.
		est := maxInOneRow
		if strideX > 0 {
			est = max(est, int(math.Round(float64((gridLB.W+(strideX-cellW))/strideX))))
		}
		bestDiff := math.MaxInt
		for c := maxInOneRow; c <= wrapStart1; c++ {
			if wrapStart1%c != 0 {
				continue
			}
			diff := c - est
			if diff < 0 {
				diff = -diff
			}
			if diff < bestDiff {
				bestDiff = diff
				cols = c
			}
		}
	}
	if cols <= 0 {
		// All mounted cells lie on a single row (or only one cell is mounted).
		sx := strideX
		if sx <= 0 {
			sx = cellW + gridGapDIP
		}
		gap := max(float32(0), sx-cellW)
		pad := float32(0)
		if cells[0].idx == 0 {
			if rtl {
				pad = max(float32(0), gridLB.W-(cells[0].r.X+cellW))
			} else {
				pad = max(float32(0), cells[0].r.X)
			}
		}
		innerW := max(cellW, gridLB.W-2*pad)
		cols = max(maxInOneRow, int(math.Floor(float64((innerW+gap+0.5)/sx))))
	}

	// Measure actual vertical stride from cells on different rows.
	var strideY float32
	for i := range cells {
		rowI := cells[i].idx / cols
		for j := i + 1; j < len(cells); j++ {
			if cells[j].idx-cells[i].idx == cols && cells[j].r.Y > cells[i].r.Y {
				strideY = cells[j].r.Y - cells[i].r.Y
				break
			}
		}
		if strideY > 0 {
			break
		}
		for j := i + 1; j < len(cells); j++ {
			rowJ := cells[j].idx / cols
			if rowJ > rowI && cells[j].r.Y > cells[i].r.Y {
				strideY = (cells[j].r.Y - cells[i].r.Y) / float32(rowJ-rowI)
				break
			}
		}
		if strideY > 0 {
			break
		}
	}
	if strideY <= 0 {
		if strideX > cellW {
			strideY = cellH + (strideX - cellW)
		} else {
			strideY = cellH + gridGapDIP
		}
	}
	if strideX <= 0 {
		if strideY > cellH {
			strideX = cellW + (strideY - cellH)
		} else {
			strideX = cellW + gridGapDIP
		}
	}

	anchor := cells[0]
	aRow, aCol := anchor.idx/cols, anchor.idx%cols
	var col0X float32
	if rtl {
		col0X = anchor.r.X + float32(aCol)*strideX
	} else {
		col0X = anchor.r.X - float32(aCol)*strideX
	}
	row0Y := anchor.r.Y - float32(aRow)*strideY

	d.cols = cols
	d.cellW = cellW
	d.cellH = cellH
	d.gapX = max(float32(0), strideX-cellW)
	d.gapY = max(float32(0), strideY-cellH)
	d.strideX = strideX
	d.strideY = strideY
	d.col0X = col0X
	d.row0Y = row0Y
	return true
}

func (d *gridDragState) slotLocalRect(slotIdx int) ui.Rect {
	row, col := slotIdx/d.cols, slotIdx%d.cols
	rtl := d.rtl != nil && d.rtl.Peek()
	var x float32
	if rtl {
		x = d.col0X - float32(col)*d.strideX
	} else {
		x = d.col0X + float32(col)*d.strideX
	}
	y := d.row0Y + float32(row)*d.strideY
	return ui.Rect{X: x, Y: y, W: d.cellW, H: d.cellH}
}

func (d *gridDragState) slotAtLocalPoint(pt ui.Point, count int) int {
	if count <= 1 || d.cols <= 0 || d.strideX <= 0 || d.strideY <= 0 {
		return 0
	}
	rows := (count + d.cols - 1) / d.cols
	row := int(math.Floor(float64((pt.Y - d.row0Y + d.gapY/2) / d.strideY)))
	row = max(0, min(row, rows-1))
	rtl := d.rtl != nil && d.rtl.Peek()
	var col int
	if rtl {
		col = int(math.Floor(float64((d.col0X + d.cellW - pt.X + d.gapX/2) / d.strideX)))
	} else {
		col = int(math.Floor(float64((pt.X - d.col0X + d.gapX/2) / d.strideX)))
	}
	col = max(0, min(col, d.cols-1))
	idx := row*d.cols + col
	return max(0, min(idx, count-1))
}

func paintGridLandingWell(p *ui.Painter, r ui.Rect, wellSpec reordercore.LandingWell, tok *theme.Tokens) {
	if !wellSpec.Visible {
		return
	}
	landW, landH := wellSpec.Rect.W, wellSpec.Rect.H
	if landW <= 12 || landH <= 12 {
		return
	}
	selection := reorderSelection(tok, s.Color{})
	fill := paintutil.Color(p.Theme(), tok.Surface.Inset)
	rim := paintutil.Color(p.Theme(), selection.Border)
	if wellSpec.Disallowed {
		rim = paintutil.Color(p.Theme(), tok.Status.Danger.Border)
	}
	const inset = float32(1)
	well := ui.Rect{
		X: r.X + wellSpec.Rect.X + inset,
		Y: r.Y + wellSpec.Rect.Y + inset,
		W: landW - inset*2,
		H: landH - inset*2,
	}
	p.Fill(well, fill, tok.Radius.Control)
	p.Border(well, rim, 1, tok.Radius.Control)
}

func renderLiftedGridTile(itemSig *ui.Signal[GridItem], tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Style(
		s.Size(s.Fill),
		s.Align(s.Center),
		s.Padding(theme.SpaceControl),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		ui.Show(func() bool { return itemSig.Get().Icon != nil }, func() {
			ui.Icon(func() *ui.SVG { return itemSig.Get().Icon }).
				Style(s.Size(theme.IconDefault), s.NoShrink(true), paintutil.PrimaryText(tokens)).
				AccessHidden(true)
		})
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(func() string { return itemSig.Get().Label }).
				Style(s.SingleLine(true), s.FontWeight(s.Medium), paintutil.BodySize(tokens), paintutil.PrimaryText(tokens))
			ui.Show(func() bool { return itemSig.Get().Detail != "" }, func() {
				ui.Text(func() string { return itemSig.Get().Detail }).
					Style(s.SingleLine(true), s.FontFeatures("tnum"), paintutil.CaptionSize(tokens), paintutil.SecondaryText(tokens))
			})
		})
	})
}
