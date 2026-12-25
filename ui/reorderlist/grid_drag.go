package reorderlist

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const gridGapDIP = theme.SpaceInline

type gridOverlayKey uint64

type gridCellRec struct {
	id     string
	el     ui.Element
	target *ui.Signal[ui.Point]
	poseX  *ui.Animated
	poseY  *ui.Animated
}

type gridDragState struct {
	c         *ui.Context
	grid      *ui.GridElement[GridItem, string]
	scroll    *ui.ScrollState
	tokens    ui.Reader[*theme.Tokens]
	disabled  ui.Reader[bool]
	winActive ui.Reader[bool]
	rtl       ui.Reader[bool]
	opts      GridOptions
	readItems func() []GridItem
	positions func() map[string]int

	alive    bool
	orderGen uint64
	mounted  map[string]*gridCellRec

	draggingSig   *ui.Signal[bool]
	activeIDSig   *ui.Signal[string]
	disallowedSig *ui.Signal[bool]
	floatPosSig   *ui.Signal[ui.Rect]
	floatItemSig  *ui.Signal[GridItem]

	pressing        bool
	pressID         string
	pressOrderGen   uint64
	pressWin        ui.Point
	grabOff         ui.Point
	lastWinPt       ui.Point
	lifted          bool
	canceled        bool
	validDrop       bool
	fromIdx         int
	targetIdx       int
	disallowed      bool
	suppressClickID string

	lastAutoScroll   time.Time
	autoScrollCancel func()

	cols    int
	cellW   float32
	cellH   float32
	strideX float32
	strideY float32
	col0X   float32
	row0Y   float32

	landingWell reordercore.LandingWell
}

func newGridDragState(
	c *ui.Context,
	o GridOptions,
	readItems func() []GridItem,
	positions func() map[string]int,
) *gridDragState {
	return &gridDragState{
		c:             c,
		opts:          o,
		readItems:     readItems,
		positions:     positions,
		alive:         true,
		mounted:       make(map[string]*gridCellRec),
		draggingSig:   ui.NewSignal(false).OwnedWrite(),
		activeIDSig:   ui.NewSignal("").OwnedWrite(),
		disallowedSig: ui.NewSignal(false).OwnedWrite(),
		floatPosSig:   ui.NewSignal(ui.Rect{}).OwnedWrite(),
		floatItemSig:  ui.NewSignalFunc(GridItem{}, nil).OwnedWrite(),
	}
}

func (d *gridDragState) bindGrid(
	grid *ui.GridElement[GridItem, string],
	scroll *ui.ScrollState,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	rtl ui.Reader[bool],
) {
	d.grid = grid
	d.scroll = scroll
	d.tokens = tokens
	d.disabled = disabled
	d.winActive = d.c.WindowActive()
	d.rtl = rtl

	grid.Element.Draw(func(p *ui.Painter, r ui.Rect) {
		if !d.landingWell.Visible {
			return
		}
		tok := paintutil.PaintTokens(d.tokens.Peek(), p.Theme())
		paintGridLandingWell(p, r, d.landingWell, tok)
	})

	ui.Watch(disabled.Get, func(off, _ bool) {
		if off {
			d.cancel(true)
		}
	})

	ui.Watch(d.winActive.Get, func(active, _ bool) {
		if !active && (d.pressing || d.lifted) {
			d.cancel(true)
		}
	})

	ui.Watch(scroll.Y, func(_, _ float32) {
		if d.alive && d.lifted && !d.canceled {
			d.refreshDragTarget(d.lastWinPt)
		}
	})

	ui.OnCleanup(func() {
		d.alive = false
		d.stopAutoScroll()
		d.cancel(false)
	})
}

func (d *gridDragState) mountOverlay() {
	ui.Show(d.draggingSig, func() {
		overlay.Owner(gridOverlayKey(d.grid.Element.ID()), func(layer ui.Element) {
			layer.OverlayShortcut(0, ui.KeyEscape, func() {
				d.cancel(true)
			})
			// Keep pointer tracking alive across multi-screen virtualized
			// scrolls where GridView retires the originating off-screen cell.
			catcher := ui.Box().
				Style(paintutil.CanvasStyle).
				AccessHidden(true)
			catcher.OnPointerMove(func(x, y float32) {
				if !d.alive || !d.lifted || d.canceled {
					return
				}
				lb := catcher.LayoutBounds()
				d.updateDrag(ui.Point{X: lb.X + x, Y: lb.Y + y})
			})
			mount.ObserveInput(layer, func(ev ui.InputEvent) {
				if !d.alive || !d.lifted {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button != 0 {
						d.cancel(true)
					}
				case ui.InputPointerUp:
					if ev.Button != 0 {
						return
					}
					if ev.Canceled {
						d.cancel(true)
						return
					}
					lb := layer.LayoutBounds()
					d.refreshDragTarget(ui.Point{X: lb.X + ev.X, Y: lb.Y + ev.Y})
					d.finishDragRelease()
				}
			})
			winSize := ui.Current().Size()
			card := ui.Box().
				Style(
					s.Position(s.Absolute),
					s.InsetStart(func() float32 {
						pos := d.floatPosSig.Get()
						if d.rtl != nil && d.rtl.Get() {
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
					ui.DynamicOn(func() GridItem { return d.floatItemSig.Get() }, func(item GridItem) {
						d.opts.Content(item)
					})
					return
				}
				renderLiftedGridTile(d.floatItemSig, d.tokens)
			})
		})
	})
}

func (d *gridDragState) onOrderChanged() {
	d.orderGen++
	if d.pressing || d.lifted {
		d.cancel(true)
	}
}

func (d *gridDragState) registerCell(item GridItem, el ui.Element) {
	target := ui.NewSignal(ui.Point{}).OwnedWrite()
	rec := &gridCellRec{
		id:     item.ID,
		el:     el,
		target: target,
		poseX:  motion.TrackedAnimated(0, neighborSpring, func() float32 { return target.Get().X }),
		poseY:  motion.TrackedAnimated(0, neighborSpring, func() float32 { return target.Get().Y }),
	}
	d.mounted[item.ID] = rec
	ui.OnCleanup(func() {
		if d.mounted[item.ID] == rec {
			delete(d.mounted, item.ID)
		}
	})

	el.Style(
		ui.LivePose(ui.AnimatedPose{X: rec.poseX, Y: rec.poseY}),
		s.Opacity(func() float32 {
			if d.activeIDSig.Get() == item.ID {
				return 0
			}
			return 1
		}),
	)

	if d.lifted {
		if item.ID == d.pressID {
			d.floatItemSig.Set(item)
		} else {
			d.syncSingleCellPose(rec, true)
		}
	}

	el.OnPointer(func(ev ui.PointerEvent) {
		d.handlePointer(item, el, ev)
	})
}

func (d *gridDragState) consumeSuppressedClick(id string) bool {
	if d.suppressClickID == "" {
		return false
	}
	matched := d.suppressClickID == id
	d.suppressClickID = ""
	return matched
}

func (d *gridDragState) handlePointer(item GridItem, el ui.Element, ev ui.PointerEvent) {
	if !d.alive {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			if d.pressing || d.lifted {
				d.cancel(true)
			}
			return
		}
		if d.disabled != nil && d.disabled.Peek() {
			return
		}
		items := d.readItems()
		pos := d.positions()
		idx, ok := pos[item.ID]
		if !ok || idx < 0 || idx >= len(items) {
			return
		}
		lb := el.LayoutBounds()
		d.pressing = true
		d.pressID = item.ID
		d.pressOrderGen = d.orderGen
		d.pressWin = ev.Window
		d.grabOff = ui.Point{X: ev.Window.X - lb.X, Y: ev.Window.Y - lb.Y}
		d.lifted = false
		d.canceled = false
		d.fromIdx = idx
		d.targetIdx = idx
		d.disallowed = false
		d.suppressClickID = ""

	case ui.PointerMove:
		if !d.pressing || d.pressID != item.ID || d.canceled {
			return
		}
		if d.disabled != nil && d.disabled.Peek() {
			d.cancel(true)
			return
		}
		if d.orderGen != d.pressOrderGen {
			d.cancel(true)
			return
		}
		if !d.lifted {
			dx := ev.Window.X - d.pressWin.X
			dy := ev.Window.Y - d.pressWin.Y
			if dx*dx+dy*dy < reordercore.DragThreshold*reordercore.DragThreshold {
				return
			}
			if !d.measureGrid() {
				return
			}
			items := d.readItems()
			pos := d.positions()
			idx, ok := pos[item.ID]
			if !ok || idx < 0 || idx >= len(items) {
				d.cancel(true)
				return
			}
			d.fromIdx = idx
			d.targetIdx = idx
			d.lifted = true
			d.suppressClickID = item.ID
			d.floatItemSig.Set(items[idx])
			d.activeIDSig.Set(item.ID)
			d.draggingSig.Set(true)
		}
		d.updateDrag(ev.Window)

	case ui.PointerRelease:
		if ev.Button != 0 || !d.pressing || d.pressID != item.ID {
			return
		}
		if d.lifted {
			d.refreshDragTarget(ev.Window)
			d.finishDragRelease()
			return
		}
		wasCanceled := d.canceled
		d.pressing = false
		d.pressID = ""
		if wasCanceled {
			d.suppressClickID = item.ID
		}
		d.canceled = false

	case ui.PointerCancel:
		if !d.pressing || d.pressID != item.ID {
			return
		}
		d.cancel(true)
	}
}

func (d *gridDragState) finishDragRelease() {
	wasLifted := d.lifted
	wasCanceled := d.canceled
	validDrop := d.validDrop
	from, to := d.fromIdx, d.targetIdx
	sameOrder := d.orderGen == d.pressOrderGen
	disabledNow := d.disabled != nil && d.disabled.Peek()
	pressID := d.pressID

	d.pressing = false
	d.pressID = ""
	if wasLifted {
		d.suppressClickID = pressID
		d.finishVisuals(true)
		if !wasCanceled && !disabledNow && sameOrder && validDrop && to != from {
			commitGridMove(d.readItems(), from, to, d.opts)
		}
	} else if wasCanceled {
		d.suppressClickID = pressID
	}
	d.canceled = false
}

func (d *gridDragState) stopAutoScroll() {
	if d.autoScrollCancel != nil {
		d.autoScrollCancel()
		d.autoScrollCancel = nil
	}
	d.lastAutoScroll = time.Time{}
}

func (d *gridDragState) cancel(keepSuppress bool) {
	d.stopAutoScroll()
	if d.lifted {
		if keepSuppress {
			d.suppressClickID = d.pressID
		}
		d.finishVisuals(true)
	}
	if d.pressing {
		d.canceled = true
		if keepSuppress {
			d.suppressClickID = d.pressID
		}
	}
}

func (d *gridDragState) finishVisuals(snap bool) {
	d.stopAutoScroll()
	d.lifted = false
	d.disallowed = false
	d.validDrop = false
	if d.activeIDSig.Peek() != "" {
		d.activeIDSig.Set("")
	}
	if d.draggingSig.Peek() {
		d.draggingSig.Set(false)
	}
	if d.disallowedSig.Peek() {
		d.disallowedSig.Set(false)
	}
	if d.landingWell.Visible {
		d.landingWell = reordercore.LandingWell{}
		if d.grid != nil && d.grid.Valid() {
			d.grid.Element.Repaint()
		}
	}
	for _, rec := range d.mounted {
		if rec.target.Peek() != (ui.Point{}) {
			rec.target.Set(ui.Point{})
		}
		if snap {
			paintutil.Snap(rec.poseX, 0)
			paintutil.Snap(rec.poseY, 0)
		}
	}
}

func (d *gridDragState) measureGrid() bool {
	if d.grid == nil || !d.grid.Valid() {
		return false
	}
	gridLB := d.grid.Element.LayoutBounds()
	if gridLB.W <= 0 || gridLB.H <= 0 {
		return false
	}
	pos := d.positions()
	var anchorLB ui.Rect
	anchorIdx := -1
	for id, rec := range d.mounted {
		if !rec.el.Valid() {
			continue
		}
		idx, ok := pos[id]
		if !ok {
			continue
		}
		lb := rec.el.LayoutBounds()
		if lb.W > 0 && lb.H > 0 {
			anchorLB = lb
			anchorIdx = idx
			break
		}
	}
	if anchorIdx < 0 {
		return false
	}
	const gridPad = float32(8)
	innerW := max(anchorLB.W, gridLB.W-2*gridPad)
	cols := max(1, int(math.Round(float64((innerW+gridGapDIP)/(anchorLB.W+gridGapDIP)))))
	strideX := anchorLB.W + gridGapDIP
	strideY := anchorLB.H + gridGapDIP
	row, col := anchorIdx/cols, anchorIdx%cols
	rtl := d.rtl != nil && d.rtl.Peek()

	var col0X float32
	if rtl {
		col0X = anchorLB.X + float32(col)*strideX
	} else {
		col0X = anchorLB.X - float32(col)*strideX
	}
	row0Y := anchorLB.Y - float32(row)*strideY

	d.cols = cols
	d.cellW = anchorLB.W
	d.cellH = anchorLB.H
	d.strideX = strideX
	d.strideY = strideY
	d.col0X = col0X
	d.row0Y = row0Y
	return true
}

func (d *gridDragState) slotWinRect(slotIdx int) ui.Rect {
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

func (d *gridDragState) slotAtPoint(pt ui.Point, count int) int {
	if count <= 1 || d.cols <= 0 || d.strideX <= 0 || d.strideY <= 0 {
		return 0
	}
	rows := (count + d.cols - 1) / d.cols
	row := int(math.Floor(float64((pt.Y - d.row0Y + gridGapDIP/2) / d.strideY)))
	row = max(0, min(row, rows-1))
	rtl := d.rtl != nil && d.rtl.Peek()
	var col int
	if rtl {
		col = int(math.Floor(float64((d.col0X + d.cellW - pt.X + gridGapDIP/2) / d.strideX)))
	} else {
		col = int(math.Floor(float64((pt.X - d.col0X + gridGapDIP/2) / d.strideX)))
	}
	col = max(0, min(col, d.cols-1))
	idx := row*d.cols + col
	return max(0, min(idx, count-1))
}

func (d *gridDragState) updateDrag(winPt ui.Point) {
	d.refreshDragTarget(winPt)
	d.stepAutoScroll()
}

func (d *gridDragState) refreshDragTarget(winPt ui.Point) {
	d.lastWinPt = winPt
	if !d.measureGrid() {
		return
	}
	items := d.readItems()
	if len(items) == 0 {
		d.cancel(true)
		return
	}
	d.floatPosSig.Set(ui.Rect{
		X: winPt.X - d.grabOff.X,
		Y: winPt.Y - d.grabOff.Y,
		W: d.cellW,
		H: d.cellH,
	})

	gridLB := d.grid.Element.LayoutBounds()
	insideGrid := winPt.X >= gridLB.X && winPt.X <= gridLB.X+gridLB.W &&
		winPt.Y >= gridLB.Y && winPt.Y <= gridLB.Y+gridLB.H

	var nextTarget int
	var disallowed bool
	var nextWell reordercore.LandingWell
	if !insideGrid {
		d.validDrop = false
		nextTarget = d.fromIdx
	} else {
		cand := d.slotAtPoint(winPt, len(items))
		nextTarget = cand
		if cand != d.fromIdx && d.opts.CanMove != nil {
			if !d.opts.CanMove(Move{ID: d.pressID, From: d.fromIdx, To: cand}) {
				disallowed = true
				nextTarget = d.fromIdx
			}
		}
		d.validDrop = !disallowed
		wellSlot := nextTarget
		if disallowed {
			wellSlot = d.fromIdx
		}
		slotR := d.slotWinRect(wellSlot)
		nextWell = reordercore.LandingWell{
			Visible:    true,
			Disallowed: disallowed,
			Rect: reordercore.Rect{
				X: slotR.X - gridLB.X,
				Y: slotR.Y - gridLB.Y,
				W: slotR.W,
				H: slotR.H,
			},
		}
	}

	d.targetIdx = nextTarget
	d.disallowed = disallowed
	if d.disallowedSig.Peek() != disallowed {
		d.disallowedSig.Set(disallowed)
	}

	if nextWell != d.landingWell {
		d.landingWell = nextWell
		d.grid.Element.Repaint()
	}

	for _, rec := range d.mounted {
		d.syncSingleCellPose(rec, false)
	}
}

func (d *gridDragState) stepAutoScroll() {
	if !d.alive || !d.lifted || d.canceled || d.scroll == nil || d.grid == nil || !d.grid.Valid() {
		d.stopAutoScroll()
		return
	}
	if d.disabled != nil && d.disabled.Peek() {
		d.cancel(true)
		return
	}
	if d.winActive != nil && !d.winActive.Peek() {
		d.stopAutoScroll()
		return
	}
	gridLB := d.grid.Element.LayoutBounds()
	sy := ui.Untrack(d.scroll.Y)
	maxY := ui.Untrack(d.scroll.MaxY)
	res := reordercore.StepAutoScroll(&d.lastAutoScroll, reordercore.AutoScrollInput{
		Viewport:      reordercore.Rect{X: 0, Y: 0, W: gridLB.W, H: gridLB.H},
		ListBounds:    reordercore.Rect{X: 0, Y: -sy, W: gridLB.W, H: gridLB.H + maxY},
		ScrollY:       sy,
		MaxScrollY:    maxY,
		PointerLocalX: d.lastWinPt.X - gridLB.X,
		PointerLocalY: (d.lastWinPt.Y - gridLB.Y) + sy,
		Now:           d.c.Now(),
	}, autoScrollConfig)
	if res.Scrolled {
		d.scroll.ScrollTo(ui.Untrack(d.scroll.X), res.NextScrollY)
	}
	if d.autoScrollCancel != nil {
		d.autoScrollCancel()
		d.autoScrollCancel = nil
	}
	if res.Schedule {
		wait := res.Wait
		if wait <= 0 {
			wait = autoScrollInitDT
		}
		d.autoScrollCancel = d.c.After(wait, func() {
			d.autoScrollCancel = nil
			if !d.alive || !d.lifted || d.canceled {
				return
			}
			d.stepAutoScroll()
			d.refreshDragTarget(d.lastWinPt)
		})
	}
}

func (d *gridDragState) syncSingleCellPose(rec *gridCellRec, snap bool) {
	if rec == nil || rec.id == d.pressID {
		return
	}
	pos := d.positions()
	idx, ok := pos[rec.id]
	if !ok {
		return
	}
	preview := idx
	if d.targetIdx > d.fromIdx && idx > d.fromIdx && idx <= d.targetIdx {
		preview = idx - 1
	} else if d.targetIdx < d.fromIdx && idx >= d.targetIdx && idx < d.fromIdx {
		preview = idx + 1
	}
	curR := d.slotWinRect(idx)
	nextR := d.slotWinRect(preview)
	next := ui.Point{X: nextR.X - curR.X, Y: nextR.Y - curR.Y}
	if rec.target.Peek() != next {
		rec.target.Set(next)
	}
	if snap {
		paintutil.Snap(rec.poseX, next.X)
		paintutil.Snap(rec.poseY, next.Y)
	}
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
