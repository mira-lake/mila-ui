package reorderlist

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// measureGrid linearly derives grid column count and row/column strides from
// full mounted rows. When mounted cells do not expose a complete row (or all
// items on a single row), it stops without guessing and returns false.
func (d *gridDragState) measureGrid(pos map[string]int, items []GridItem) bool {
	totalItems := len(items)
	if d.grid == nil || !d.grid.Valid() || totalItems <= 0 {
		return false
	}
	gridLB := d.grid.Element.LayoutBounds()
	if gridLB.W <= 0 || gridLB.H <= 0 {
		return false
	}

	cells := d.measuredBuf[:0]
	minIdx := math.MaxInt
	var minCell gridMeasuredCell
	for id, rec := range d.mounted {
		if !rec.el.Valid() {
			continue
		}
		idx, ok := pos[id]
		if !ok || idx < 0 || idx >= totalItems {
			continue
		}
		lb := rec.el.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			continue
		}
		localY := lb.Y - gridLB.Y
		// Ignore off-screen rows pinned by virtual focus/press retention so
		// contiguous visible rows determine column count and vertical stride.
		if localY+lb.H <= 0 || localY >= gridLB.H {
			continue
		}
		c := gridMeasuredCell{
			idx: idx,
			r: ui.Rect{
				X: lb.X - gridLB.X,
				Y: localY,
				W: lb.W,
				H: lb.H,
			},
		}
		cells = append(cells, c)
		if idx < minIdx {
			minIdx = idx
			minCell = c
		}
	}
	d.measuredBuf = cells
	if len(cells) == 0 {
		return false
	}

	cellW := minCell.r.W
	cellH := minCell.r.H
	halfH := cellH * 0.5
	rtl := d.isRTL()

	var (
		row0Count    int
		row0MaxIdx   = minCell.idx
		strideX      float32
		hasNextRow   bool
		nextRowFirst gridMeasuredCell
	)
	for _, c := range cells {
		dy := c.r.Y - minCell.r.Y
		if dy < 0 {
			dy = -dy
		}
		if dy < halfH {
			row0Count++
			if c.idx > row0MaxIdx {
				row0MaxIdx = c.idx
			}
			if c.idx == minCell.idx+1 {
				dx := c.r.X - minCell.r.X
				if dx < 0 {
					dx = -dx
				}
				if dx > 0 {
					strideX = dx
				}
			}
		} else if c.r.Y > minCell.r.Y {
			if !hasNextRow || c.idx < nextRowFirst.idx {
				hasNextRow = true
				nextRowFirst = c
			}
		}
	}

	var cols int
	var strideY float32
	if hasNextRow {
		// Require a contiguous, complete leading mounted row immediately followed by the next row's first cell.
		if row0Count <= 0 || row0MaxIdx-minCell.idx+1 != row0Count || nextRowFirst.idx != row0MaxIdx+1 {
			return false
		}
		cols = row0Count
		strideY = nextRowFirst.r.Y - minCell.r.Y
		if strideY <= 0 {
			return false
		}
		if cols == 1 {
			strideX = cellW + max(float32(0), strideY-cellH)
		} else if strideX <= 0 {
			return false
		}
	} else if minCell.idx == 0 && row0Count == totalItems && row0MaxIdx == totalItems-1 {
		// Every item in the grid lies on a single visual row.
		cols = totalItems
		if totalItems == 1 {
			strideX = cellW
			strideY = cellH
		} else {
			if strideX <= 0 {
				return false
			}
			strideY = cellH + max(float32(0), strideX-cellW)
		}
	} else {
		// Single visible row inside a multi-row grid: resolve column count and
		// vertical stride from an immediately adjacent mounted overscan row.
		if row0Count <= 0 || row0MaxIdx-minCell.idx+1 != row0Count {
			return false
		}
		var ok bool
		cols, strideX, strideY, ok = d.measureAdjacentOverscanRow(pos, gridLB, minCell, row0Count, row0MaxIdx, totalItems, cellW, cellH, halfH, strideX)
		if !ok {
			return false
		}
	}

	aRow, aCol := minCell.idx/cols, minCell.idx%cols
	var col0X float32
	if rtl {
		col0X = minCell.r.X + float32(aCol)*strideX
	} else {
		col0X = minCell.r.X - float32(aCol)*strideX
	}
	row0Y := minCell.r.Y - float32(aRow)*strideY

	// A cell in the second visible row also tracks row spacing changes
	// without rescanning the mounted cells on every frame.
	sample := minCell
	if hasNextRow {
		sample = nextRowFirst
	}
	d.layoutCell = d.mounted[items[sample.idx].ID].el
	d.lastCellLB = d.layoutCell.LayoutBounds()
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

func (d *gridDragState) mountedLocalRect(pos map[string]int, gridLB ui.Rect, wantIdx int) (ui.Rect, bool) {
	for id, rec := range d.mounted {
		if !rec.el.Valid() {
			continue
		}
		if idx, ok := pos[id]; ok && idx == wantIdx {
			lb := rec.el.LayoutBounds()
			if lb.W <= 0 || lb.H <= 0 {
				return ui.Rect{}, false
			}
			return ui.Rect{X: lb.X - gridLB.X, Y: lb.Y - gridLB.Y, W: lb.W, H: lb.H}, true
		}
	}
	return ui.Rect{}, false
}

func (d *gridDragState) measureAdjacentOverscanRow(
	pos map[string]int,
	gridLB ui.Rect,
	minCell gridMeasuredCell,
	row0Count, row0MaxIdx, totalItems int,
	cellW, cellH, halfH, strideX float32,
) (cols int, outStrideX, outStrideY float32, ok bool) {
	// Prefer the immediately following overscan row when the visible row is complete.
	if row0MaxIdx+1 < totalItems && minCell.idx%row0Count == 0 {
		if nextR, found := d.mountedLocalRect(pos, gridLB, row0MaxIdx+1); found && nextR.Y > minCell.r.Y+halfH {
			sy := nextR.Y - minCell.r.Y
			sx := strideX
			if row0Count == 1 {
				sx = cellW + max(float32(0), sy-cellH)
			}
			if sy > 0 && sx > 0 {
				return row0Count, sx, sy, true
			}
		}
	}
	// Otherwise inspect the immediately preceding mounted row (handles full or partial last row).
	if minCell.idx <= 0 {
		return 0, 0, 0, false
	}
	prevAnchor, found := d.mountedLocalRect(pos, gridLB, minCell.idx-1)
	if !found || prevAnchor.Y >= minCell.r.Y-halfH {
		return 0, 0, 0, false
	}
	prevCount := 0
	prevMinIdx := math.MaxInt
	prevMaxIdx := -1
	var prevMinX float32
	for id, rec := range d.mounted {
		if !rec.el.Valid() {
			continue
		}
		idx, inPos := pos[id]
		if !inPos || idx < 0 || idx >= minCell.idx {
			continue
		}
		lb := rec.el.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			continue
		}
		dy := (lb.Y - gridLB.Y) - prevAnchor.Y
		if dy < 0 {
			dy = -dy
		}
		if dy >= halfH {
			continue
		}
		prevCount++
		if idx < prevMinIdx {
			prevMinIdx = idx
			prevMinX = lb.X - gridLB.X
		}
		if idx > prevMaxIdx {
			prevMaxIdx = idx
		}
	}
	if prevCount <= 0 || prevMaxIdx != minCell.idx-1 || prevMaxIdx-prevMinIdx+1 != prevCount ||
		minCell.idx%prevCount != 0 || row0Count > prevCount {
		return 0, 0, 0, false
	}
	sy := minCell.r.Y - prevAnchor.Y
	sx := strideX
	if prevCount == 1 {
		sx = cellW + max(float32(0), sy-cellH)
	} else if sx <= 0 {
		if nextInPrev, hasNext := d.mountedLocalRect(pos, gridLB, prevMinIdx+1); hasNext {
			dx := nextInPrev.X - prevMinX
			if dx < 0 {
				dx = -dx
			}
			sx = dx
		}
	}
	if sy <= 0 || sx <= 0 {
		return 0, 0, 0, false
	}
	return prevCount, sx, sy, true
}

func (d *gridDragState) slotLocalRect(slotIdx int) ui.Rect {
	row, col := slotIdx/d.cols, slotIdx%d.cols
	rtl := d.isRTL()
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
	rtl := d.isRTL()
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

func (d *gridDragState) mountLiftedStage(winSize ui.Reader[ui.Size]) {
	stage := ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
	mount.MirrorDirection(stage, d.dirSig)
	stage.Children(func() {
		card := ui.Box().
			Style(
				s.Position(s.Absolute),
				s.InsetStart(func() float32 {
					pos := d.floatPosSig.Get()
					if d.dirSig != nil && d.dirSig.Get() == ui.RightToLeft {
						return winSize.Get().Width - pos.X - pos.W
					}
					return pos.X
				}),
				s.Top(func() float32 { return d.floatPosSig.Get().Y }),
				s.Width(func() float32 { return d.floatPosSig.Get().W }),
				s.Height(func() float32 { return d.floatPosSig.Get().H }),
				s.Padding(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					selection := reorderSelection(tok, s.Color{})
					fill := tok.Surface.Overlay
					if fill == tok.Surface.Canvas {
						fill = tok.Surface.Hover
					}
					border := selection.Mark
					if d.disallowedSig.Get() {
						border = tok.Status.Danger.Mark
					}
					attrs := []s.Attr{
						s.Radius(tok.Radius.Control),
						s.Background(fill),
						s.BorderWidth(1.5),
						s.BorderColor(border),
					}
					if tok.Shadow.Floating.Color.A != 0 {
						attrs = append(attrs, tok.Shadow.Floating.Attr())
					}
					return s.Of(attrs...)
				}),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true)

		card.Children(func() {
			if d.opts.Content != nil {
				var current GridItem
				version := readers.VersionMemo(func() bool {
					next := d.floatItemSig.Get()
					if next == current {
						return false
					}
					current = next
					return true
				})
				mount.KeyedUint64(version.Get, func(uint64) { d.opts.Content(current) })
				return
			}
			renderLiftedGridTile(d.floatItemSig, d.tokens)
		})
	})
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
