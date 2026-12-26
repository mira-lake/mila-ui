package reorderlist

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const gridGapDIP = theme.SpaceInline

type gridOverlayKey uint64

type gridMeasuredCell struct {
	idx int
	r   ui.Rect
}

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
	winHidden ui.Reader[bool]
	inView    ui.Reader[bool]
	rtl       ui.Reader[bool]
	opts      GridOptions
	readItems func() []GridItem
	positions func() map[string]int

	alive        bool
	seenInView   bool
	inAutoScroll bool
	orderGen     uint64
	mounted      map[string]*gridCellRec
	measuredBuf  []gridMeasuredCell

	draggingSig   *ui.Signal[bool]
	activeIDSig   *ui.Signal[string]
	disallowedSig *ui.Signal[bool]
	floatPosSig   *ui.Signal[ui.Rect]
	floatItemSig  *ui.Signal[GridItem]

	pressing        bool
	pressID         string
	pressOrderGen   uint64
	pressWin        ui.Point
	grabOffLocal    ui.Point
	lastWinPt       ui.Point
	lastLocalPt     ui.Point
	hasLocalPt      bool
	lifted          bool
	canceled        bool
	validDrop       bool
	fromIdx         int
	targetIdx       int
	suppressClickID string

	lastAutoScroll   time.Time
	autoScrollCancel func()

	cols    int
	cellW   float32
	cellH   float32
	gapX    float32
	gapY    float32
	strideX float32
	strideY float32
	col0X   float32
	row0Y   float32

	poseSynced  bool
	poseFrom    int
	poseTarget  int
	poseCols    int
	poseStrideX float32
	poseStrideY float32
	poseRTL     bool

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
	d.winHidden = d.c.WindowHidden()
	d.inView = grid.Element.InView(ui.InViewOptions{})
	d.rtl = rtl

	grid.Element.Draw(func(p *ui.Painter, r ui.Rect) {
		if !d.landingWell.Visible {
			return
		}
		tok := paintutil.PaintTokens(d.tokens.Peek(), p.Theme())
		paintGridLandingWell(p, r, d.landingWell, tok)
	})

	readers.WatchBool(disabled.Get, func(off, _ bool) {
		if off {
			d.cancel(true)
		}
	})

	readers.WatchBool(d.winActive.Get, func(active, _ bool) {
		if !active && (d.pressing || d.lifted) {
			d.cancel(true)
		}
	})

	readers.WatchBool(d.winHidden.Get, func(hidden, _ bool) {
		if hidden && (d.pressing || d.lifted) {
			d.cancel(true)
		}
	})

	readers.WatchBool(d.inView.Get, func(in, _ bool) {
		if in {
			d.seenInView = true
			return
		}
		if d.seenInView && (d.pressing || d.lifted) {
			d.cancel(true)
		}
	})

	ui.Watch(scroll.Y, func(_, _ float32) {
		if d.alive && d.lifted && !d.canceled && !d.inAutoScroll {
			d.refreshDragTarget(d.lastWinPt, false)
		}
	})

	ui.OnCleanup(func() {
		d.alive = false
		d.stopAutoScroll()
		d.cancel(false)
	})
}

func (d *gridDragState) checkAvailableSync() bool {
	if !d.alive || d.grid == nil || !d.grid.Valid() {
		return false
	}
	if d.disabled != nil && d.disabled.Peek() {
		return false
	}
	if d.winHidden != nil && d.winHidden.Peek() {
		return false
	}
	if d.winActive != nil && !d.winActive.Peek() {
		return false
	}
	if d.seenInView && d.inView != nil && !d.inView.Peek() {
		return false
	}
	shown := d.grid.Element.Shown()
	return shown.W > 0 && shown.H > 0
}

func (d *gridDragState) syncFloatItem(items []GridItem, pos map[string]int) {
	if !d.alive || !d.lifted || d.pressID == "" {
		return
	}
	idx, ok := pos[d.pressID]
	if !ok || idx < 0 || idx >= len(items) {
		return
	}
	d.floatItemSig.Set(items[idx])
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
				wx, wy := catcher.LocalToWindow(x, y)
				d.updateDrag(ui.Point{X: wx, Y: wy})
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
					if !d.checkAvailableSync() {
						d.cancel(true)
						return
					}
					wx, wy := layer.LocalToWindow(ev.X, ev.Y)
					d.refreshDragTarget(ui.Point{X: wx, Y: wy}, true)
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
		if d.pressing && !d.lifted && d.pressID == item.ID {
			d.cancel(false)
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
			d.syncSingleCellPose(rec, d.positions(), true)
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
		if !d.checkAvailableSync() {
			return
		}
		items := d.readItems()
		pos := d.positions()
		idx, ok := pos[item.ID]
		if !ok || idx < 0 || idx >= len(items) {
			return
		}
		lx, ly, ok := d.grid.Element.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !ok {
			return
		}
		gridLB := d.grid.Element.LayoutBounds()
		cellLB := el.LayoutBounds()
		d.pressing = true
		d.pressID = item.ID
		d.pressOrderGen = d.orderGen
		d.pressWin = ev.Window
		d.grabOffLocal = ui.Point{
			X: lx - (cellLB.X - gridLB.X),
			Y: ly - (cellLB.Y - gridLB.Y),
		}
		d.lastWinPt = ev.Window
		d.lastLocalPt = ui.Point{X: lx, Y: ly}
		d.hasLocalPt = true
		d.lifted = false
		d.canceled = false
		d.fromIdx = idx
		d.targetIdx = idx
		d.poseSynced = false
		d.suppressClickID = ""

	case ui.PointerMove:
		if !d.pressing || d.pressID != item.ID || d.canceled {
			return
		}
		if !d.checkAvailableSync() {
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
			d.poseSynced = false
			if !d.refreshDragTarget(ev.Window, false) {
				d.lifted = false
				return
			}
			d.suppressClickID = item.ID
			d.floatItemSig.Set(items[idx])
			d.activeIDSig.Set(item.ID)
			d.draggingSig.Set(true)
			d.stepAutoScroll()
			return
		}
		d.updateDrag(ev.Window)

	case ui.PointerRelease:
		if ev.Button != 0 || !d.pressing || d.pressID != item.ID {
			return
		}
		if d.lifted {
			if !d.checkAvailableSync() {
				d.cancel(true)
			} else {
				d.refreshDragTarget(ev.Window, true)
			}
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
	availableNow := d.checkAvailableSync()
	pressID := d.pressID

	d.pressing = false
	d.pressID = ""
	if wasLifted {
		d.suppressClickID = pressID
		d.finishVisuals(true)
		if !wasCanceled && availableNow && sameOrder && validDrop && to != from {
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
	hadPress := d.pressing
	pressID := d.pressID
	if d.lifted {
		if keepSuppress {
			d.suppressClickID = pressID
		}
		d.finishVisuals(true)
	}
	if hadPress {
		if keepSuppress {
			d.suppressClickID = pressID
		}
		d.pressing = false
		d.pressID = ""
		d.canceled = false
	}
}

func (d *gridDragState) finishVisuals(snap bool) {
	d.stopAutoScroll()
	d.lifted = false
	d.validDrop = false
	d.hasLocalPt = false
	d.poseSynced = false
	if d.activeIDSig.Peek() != "" {
		d.activeIDSig.Set("")
	}
	if d.draggingSig.Peek() {
		d.draggingSig.Set(false)
	}
	if d.disallowedSig.Peek() {
		d.disallowedSig.Set(false)
	}
	d.floatItemSig.Set(GridItem{})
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

func (d *gridDragState) invalidateCandidate() {
	d.validDrop = false
	d.targetIdx = d.fromIdx
	if d.disallowedSig.Peek() {
		d.disallowedSig.Set(false)
	}
	if d.landingWell.Visible {
		d.landingWell = reordercore.LandingWell{}
		if d.grid != nil && d.grid.Valid() {
			d.grid.Element.Repaint()
		}
	}
	if d.poseSynced {
		d.poseSynced = false
		for _, rec := range d.mounted {
			if rec.target.Peek() != (ui.Point{}) {
				rec.target.Set(ui.Point{})
			}
		}
	}
}

func (d *gridDragState) updateDrag(winPt ui.Point) {
	if d.refreshDragTarget(winPt, false) {
		d.stepAutoScroll()
	}
}

func (d *gridDragState) refreshDragTarget(winPt ui.Point, forRelease bool) bool {
	d.lastWinPt = winPt
	if !d.checkAvailableSync() {
		d.invalidateCandidate()
		return false
	}
	items := d.readItems()
	if len(items) == 0 {
		d.cancel(true)
		return false
	}
	pos := d.positions()
	if !d.measureGrid(pos, len(items)) {
		d.invalidateCandidate()
		return false
	}
	lx, ly, ok := d.grid.Element.WindowToLocal(winPt.X, winPt.Y)
	if !ok {
		d.hasLocalPt = false
		d.invalidateCandidate()
		return false
	}
	localPt := ui.Point{X: lx, Y: ly}
	d.lastLocalPt = localPt
	d.hasLocalPt = true

	// Project the floating card rect from grid-local coordinates to window
	// coordinates so transformed (scaled/translated) ancestors match visually.
	fx := lx - d.grabOffLocal.X
	fy := ly - d.grabOffLocal.Y
	wx0, wy0 := d.grid.Element.LocalToWindow(fx, fy)
	wx1, wy1 := d.grid.Element.LocalToWindow(fx+d.cellW, fy+d.cellH)
	floatW := wx1 - wx0
	if floatW < 0 {
		wx0, floatW = wx1, -floatW
	}
	floatH := wy1 - wy0
	if floatH < 0 {
		wy0, floatH = wy1, -floatH
	}
	d.floatPosSig.Set(ui.Rect{
		X: wx0,
		Y: wy0,
		W: floatW,
		H: floatH,
	})

	shown := d.grid.Element.Shown()
	insideGrid := shown.W > 0 && shown.H > 0 &&
		lx >= shown.X && lx <= shown.X+shown.W &&
		ly >= shown.Y && ly <= shown.Y+shown.H

	var nextTarget int
	var disallowed bool
	var nextWell reordercore.LandingWell
	if !insideGrid {
		d.validDrop = false
		nextTarget = d.fromIdx
	} else {
		cand := d.slotAtLocalPoint(localPt, len(items))
		nextTarget = cand
		// On release, defer the single authoritative CanMove check to commitGridMove.
		if !forRelease && cand != d.fromIdx && d.opts.CanMove != nil {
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
		slotR := d.slotLocalRect(wellSlot)
		nextWell = reordercore.LandingWell{
			Visible:    true,
			Disallowed: disallowed,
			Rect: reordercore.Rect{
				X: slotR.X,
				Y: slotR.Y,
				W: slotR.W,
				H: slotR.H,
			},
		}
	}

	d.targetIdx = nextTarget
	if d.disallowedSig.Peek() != disallowed {
		d.disallowedSig.Set(disallowed)
	}

	if nextWell != d.landingWell {
		d.landingWell = nextWell
		d.grid.Element.Repaint()
	}

	rtl := d.rtl != nil && d.rtl.Peek()
	if !d.poseSynced || d.poseFrom != d.fromIdx || d.poseTarget != d.targetIdx ||
		d.poseCols != d.cols || d.poseStrideX != d.strideX || d.poseStrideY != d.strideY || d.poseRTL != rtl {
		d.poseSynced = true
		d.poseFrom = d.fromIdx
		d.poseTarget = d.targetIdx
		d.poseCols = d.cols
		d.poseStrideX = d.strideX
		d.poseStrideY = d.strideY
		d.poseRTL = rtl
		for _, rec := range d.mounted {
			d.syncSingleCellPose(rec, pos, false)
		}
	}
	return true
}

func (d *gridDragState) stepAutoScroll() {
	if !d.alive || !d.lifted || d.canceled || d.scroll == nil || !d.hasLocalPt {
		d.stopAutoScroll()
		return
	}
	if !d.checkAvailableSync() {
		d.cancel(true)
		return
	}
	shown := d.grid.Element.Shown()
	sy := ui.Untrack(d.scroll.Y)
	maxY := ui.Untrack(d.scroll.MaxY)
	if maxY <= 0 {
		d.stopAutoScroll()
		return
	}
	res := reordercore.StepAutoScroll(&d.lastAutoScroll, reordercore.AutoScrollInput{
		Viewport:      reordercore.Rect{X: shown.X, Y: shown.Y, W: shown.W, H: shown.H},
		ListBounds:    reordercore.Rect{X: 0, Y: -sy, W: shown.X + shown.W, H: shown.H + maxY},
		ScrollY:       sy,
		MaxScrollY:    maxY,
		PointerLocalX: d.lastLocalPt.X,
		PointerLocalY: d.lastLocalPt.Y + sy,
		Now:           d.c.Now(),
	}, autoScrollConfig)
	if res.Scrolled {
		d.inAutoScroll = true
		d.scroll.ScrollTo(ui.Untrack(d.scroll.X), res.NextScrollY)
		d.inAutoScroll = false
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
			d.refreshDragTarget(d.lastWinPt, false)
		})
	}
}

func (d *gridDragState) syncSingleCellPose(rec *gridCellRec, pos map[string]int, snap bool) {
	if rec == nil || rec.id == d.pressID {
		return
	}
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
	var next ui.Point
	if preview != idx {
		curR := d.slotLocalRect(idx)
		nextR := d.slotLocalRect(preview)
		next = ui.Point{X: nextR.X - curR.X, Y: nextR.Y - curR.Y}
	}
	if rec.target.Peek() != next {
		rec.target.Set(next)
	}
	if snap {
		paintutil.Snap(rec.poseX, next.X)
		paintutil.Snap(rec.poseY, next.Y)
	}
}
