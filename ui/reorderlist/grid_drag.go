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

type gridPendingCommit struct {
	id       string
	from     int
	to       int
	orderGen uint64
}

type gridDragState struct {
	c         *ui.Context
	grid      *ui.GridElement[GridItem, string]
	scroll    *ui.ScrollState
	tokens    ui.Reader[*theme.Tokens]
	disabled  ui.Reader[bool]
	disProbe  ui.Element
	winActive ui.Reader[bool]
	winHidden ui.Reader[bool]
	inView    ui.Reader[bool]
	dir       ui.Reader[ui.Direction]
	dirSig    *ui.Signal[ui.Direction]
	opts      GridOptions
	readItems func() []GridItem
	positions func() map[string]int

	deliveryProbes     [2]ui.Element
	deliveryInView     [2]ui.Reader[bool]
	pendingCommit      *gridPendingCommit
	pendingCommitIdx   int
	deliverRetryQueued bool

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
	pressEl         ui.Element
	pressDetached   bool
	pressOrderGen   uint64
	pressWin        ui.Point
	grabOffLocal    ui.Point
	lastWinPt       ui.Point
	lastLocalPt     ui.Point
	hasLocalPt      bool
	lifted          bool
	validDrop       bool
	fromIdx         int
	targetIdx       int
	suppressClickID string

	lastGridLB       ui.Rect
	lastGridShown    ui.Rect
	lastWinSize      ui.Size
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
		c:                c,
		opts:             o,
		readItems:        readItems,
		positions:        positions,
		alive:            true,
		pendingCommitIdx: -1,
		mounted:          make(map[string]*gridCellRec),
		dirSig:           ui.NewSignal(ui.LeftToRight).OwnedWrite(),
		draggingSig:      ui.NewSignal(false).OwnedWrite(),
		activeIDSig:      ui.NewSignal("").OwnedWrite(),
		disallowedSig:    ui.NewSignal(false).OwnedWrite(),
		floatPosSig:      ui.NewSignal(ui.Rect{}).OwnedWrite(),
		floatItemSig:     ui.NewSignalFunc(GridItem{}, nil).OwnedWrite(),
	}
}

func (d *gridDragState) syncDirection() {
	if !d.alive || d.c == nil || d.grid == nil || !d.grid.Valid() || d.dirSig == nil {
		return
	}
	next := mount.Direction(d.c, d.grid.Element)
	if d.dirSig.Peek() != next {
		d.dirSig.Set(next)
	}
}

func (d *gridDragState) isRTL() bool {
	return d.dirSig != nil && d.dirSig.Peek() == ui.RightToLeft
}

func (d *gridDragState) bindGrid(
	grid *ui.GridElement[GridItem, string],
	scroll *ui.ScrollState,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	disProbe ui.Element,
	dir ui.Reader[ui.Direction],
) {
	d.grid = grid
	d.scroll = scroll
	d.tokens = tokens
	d.disabled = disabled
	d.disProbe = disProbe
	d.winActive = d.c.WindowActive()
	d.winHidden = d.c.WindowHidden()
	d.inView = grid.Element.InView(ui.InViewOptions{})
	d.dir = dir
	if dir != nil {
		d.dirSig.Set(dir.Peek())
		readers.WatchInt(func() int { return int(dir.Get()) }, func(next, _ int) {
			if !d.alive {
				return
			}
			d.dirSig.Set(ui.Direction(next))
			if d.lifted {
				d.refreshDragTarget(d.lastWinPt, false)
			}
		})
	}

	// Ping-pong passive visibility probes confirm visibility after layout before
	// delivering pending drop commits.
	for idx := range d.deliveryProbes {
		dp, _ := paintutil.PassiveCanvas(grid.Element, paintutil.ProbeStyle)
		dp.Hidden(true)
		d.deliveryProbes[idx] = dp
		d.deliveryInView[idx] = dp.InView(ui.InViewOptions{})
		readers.WatchBool(d.deliveryInView[idx].Get, func(in, prev bool) {
			if in && !prev {
				if dp.Valid() {
					dp.Hidden(true)
				}
				d.onDeliveryProbeVisible(idx)
			}
		})
	}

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
		if !active && (d.pressing || d.lifted || d.pendingCommit != nil) {
			d.cancel(true)
		}
	})

	readers.WatchBool(d.winHidden.Get, func(hidden, _ bool) {
		if hidden && (d.pressing || d.lifted || d.pendingCommit != nil) {
			d.cancel(true)
		}
	})

	readers.WatchBool(d.inView.Get, func(in, _ bool) {
		if in {
			d.seenInView = true
			return
		}
		if d.seenInView && (d.pressing || d.lifted || d.pendingCommit != nil) {
			d.cancel(true)
		}
	})

	ui.Watch(scroll.Y, func(_, _ float32) {
		if d.alive && d.lifted && !d.inAutoScroll {
			d.refreshDragTarget(d.lastWinPt, false)
		}
	})

	ui.OnCleanup(func() {
		d.alive = false
		d.stopAutoScroll()
		d.cancel(false)
		d.disProbe = ui.Element{}
		d.deliveryProbes = [2]ui.Element{}
	})
}

func (d *gridDragState) hideDeliveryProbes() {
	for i := range 2 {
		if d.deliveryProbes[i].Valid() {
			d.deliveryProbes[i].Hidden(true)
		}
	}
}

func (d *gridDragState) clearPendingDelivery() {
	d.pendingCommit = nil
	d.pendingCommitIdx = -1
	d.hideDeliveryProbes()
}

func (d *gridDragState) scheduleCommitDelivery(commit *gridPendingCommit) {
	if !d.alive || d.c == nil || d.grid == nil || !d.grid.Valid() || commit == nil {
		d.clearPendingDelivery()
		return
	}
	d.hideDeliveryProbes()
	idx := -1
	validProbes := 0
	for i := range 2 {
		if !d.deliveryProbes[i].Valid() {
			continue
		}
		validProbes++
		if idx < 0 && !d.deliveryInView[i].Peek() {
			idx = i
		}
	}
	if validProbes == 0 {
		d.clearPendingDelivery()
		return
	}
	if idx < 0 {
		d.pendingCommit = commit
		d.pendingCommitIdx = -1
		if d.deliverRetryQueued {
			return
		}
		d.deliverRetryQueued = true
		d.c.Post(func() {
			d.deliverRetryQueued = false
			if !d.alive || d.pendingCommit != commit {
				return
			}
			d.scheduleCommitDelivery(commit)
		})
		return
	}
	d.pendingCommit = commit
	d.pendingCommitIdx = idx
	d.deliveryProbes[idx].Hidden(false)
}

func (d *gridDragState) onDeliveryProbeVisible(idx int) {
	if !d.alive || d.pendingCommit == nil || d.pendingCommitIdx != idx {
		return
	}
	commit := d.pendingCommit
	d.pendingCommit = nil
	d.pendingCommitIdx = -1
	if !d.checkAvailableSync() || d.orderGen != commit.orderGen {
		return
	}
	items := d.readItems()
	if d.orderGen != commit.orderGen || commit.from < 0 || commit.from >= len(items) || items[commit.from].ID != commit.id {
		return
	}
	commitGridMove(items, commit.from, commit.to, d.opts)
}

func (d *gridDragState) checkAvailableSync() bool {
	if !d.alive || d.grid == nil || !d.grid.Valid() {
		return false
	}
	if d.disabled != nil && isHostDisabledSync(d.grid.Element, d.disProbe, d.disabled) {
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
		ui.AfterFrame(func() {
			if !d.alive || !d.lifted || d.grid == nil || !d.grid.Valid() {
				return
			}
			gridLB := d.grid.Element.LayoutBounds()
			shown := d.grid.Element.Shown()
			winSz := d.c.Size().Peek()
			if gridLB != d.lastGridLB || shown != d.lastGridShown || winSz != d.lastWinSize {
				d.refreshDragTarget(d.lastWinPt, false)
			}
		})
		overlay.Owner(gridOverlayKey(d.grid.Element.ID()), func(layer ui.Element) {
			layer.OverlayShortcut(0, ui.KeyEscape, func() {
				d.cancel(true)
			})
			// Keep pointer tracking alive across multi-screen virtualized
			// scrolls where GridView retires the originating off-screen cell.
			catcher := ui.Box().
				Style(paintutil.CanvasStyle).
				AccessHidden(true)
			catcher.OnHover(func(in bool) {
				if !in && d.alive && d.lifted && d.pressDetached {
					d.cancel(true)
				}
			})
			catcher.OnPointerMove(func(x, y float32) {
				if !d.alive || !d.lifted {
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
					// While lifted, primary button 0 is already held; any fresh press
					// indicates a lost outside release or cancel, so abort cleanly.
					d.cancel(true)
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
		})
	})
}

func (d *gridDragState) onOrderChanged() {
	d.orderGen++
	if d.pressing || d.lifted || d.pendingCommit != nil {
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
		if d.pressing && d.pressEl == el {
			if !d.lifted {
				d.cancel(false)
			} else {
				d.pressDetached = true
				winSz := d.c.Size().Peek()
				if d.lastWinPt.X < 0 || d.lastWinPt.Y < 0 || d.lastWinPt.X > winSz.Width || d.lastWinPt.Y > winSz.Height {
					d.cancel(true)
				}
			}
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
		if !d.checkAvailableSync() || d.pendingCommit != nil {
			return
		}
		d.syncDirection()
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
		d.pressEl = el
		d.pressDetached = false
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
		d.fromIdx = idx
		d.targetIdx = idx
		d.poseSynced = false
		d.suppressClickID = ""

	case ui.PointerMove:
		if !d.pressing || d.pressID != item.ID {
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
		d.pressing = false
		d.pressID = ""
		d.pressEl = ui.Element{}
		d.pressDetached = false

	case ui.PointerCancel:
		if !d.pressing || d.pressID != item.ID {
			return
		}
		d.cancel(true)
	}
}

func (d *gridDragState) finishDragRelease() {
	wasLifted := d.lifted
	validDrop := d.validDrop
	from, to := d.fromIdx, d.targetIdx
	pressOrderGen := d.pressOrderGen
	availableNow := d.checkAvailableSync()
	pressID := d.pressID

	d.pressing = false
	d.pressID = ""
	d.pressEl = ui.Element{}
	d.pressDetached = false
	if wasLifted {
		d.suppressClickID = pressID
		d.finishVisuals(true)
		if availableNow && validDrop && to != from {
			items := d.readItems()
			if d.orderGen == pressOrderGen && from >= 0 && from < len(items) && items[from].ID == pressID {
				d.scheduleCommitDelivery(&gridPendingCommit{
					id:       pressID,
					from:     from,
					to:       to,
					orderGen: pressOrderGen,
				})
			}
		}
	}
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
	d.clearPendingDelivery()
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
		d.pressEl = ui.Element{}
		d.pressDetached = false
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
	d.syncDirection()
	items := d.readItems()
	if !d.lifted || d.orderGen != d.pressOrderGen || d.fromIdx < 0 || d.fromIdx >= len(items) || items[d.fromIdx].ID != d.pressID {
		if d.pressing || d.lifted {
			d.cancel(true)
		}
		return false
	}
	pos := d.positions()
	if !d.measureGrid(pos, len(items)) {
		d.invalidateCandidate()
		return false
	}
	d.lastGridLB = d.grid.Element.LayoutBounds()
	d.lastGridShown = d.grid.Element.Shown()
	d.lastWinSize = d.c.Size().Peek()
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

	rtl := d.isRTL()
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
	if !d.alive || !d.lifted || d.scroll == nil || !d.hasLocalPt {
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
			if !d.alive || !d.lifted {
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
