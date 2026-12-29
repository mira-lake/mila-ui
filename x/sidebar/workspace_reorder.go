package sidebar

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	workspaceDragThreshold     float32 = 6
	workspaceDragPreLiftTravel float32 = 2
	workspaceDragPreLiftHold           = theme.DurationFast
	workspaceDragDropGlowHold          = dragmotion.DropGlowHold

	workspaceDragMaxVelocity     float32 = 1800
	workspaceDragEdgeScrollZone  float32 = 36
	workspaceDragAutoScrollMin   float32 = 90
	workspaceDragAutoScrollMax   float32 = 360
	workspaceDragAutoScrollStep          = 15 * time.Millisecond
	workspaceDragAutoScrollMinDT         = workspaceDragAutoScrollStep / 4
	workspaceDragAutoScrollMaxDT         = dragmotion.AutoScrollMaxDelta
)

var (
	workspaceNeighborSpring = dragmotion.NeighborSpring()
	workspaceSettleSpring   = dragmotion.SettleSpring()
	workspaceDeclineSpring  = dragmotion.DeclineSpring()
)

func workspaceDragCallbackActive(o WorkspaceTreeOptions, kind sidebarcore.NodeKind) bool {
	switch kind {
	case sidebarcore.NodeProject:
		return o.OnReorderProject != nil
	case sidebarcore.NodeWorktree:
		return o.OnReorderWorktree != nil
	case sidebarcore.NodeSession:
		return o.OnReorderSession != nil
	default:
		return false
	}
}

type workspaceDrag struct {
	id, glow                        sidebarcore.NodeID
	scope                           sidebarcore.DragScope
	slots                           sidebarcore.SlotModel
	scratch, comparison             []sidebarcore.DragSlot
	snapshot                        []string
	src                             *workspaceSource
	from, to, index                 int
	pointer                         ui.Point
	start, grab, y, velocity, lastY float32
	lastTime                        time.Time
	lifted, pre, pending, posted    bool
	moving, dropping                *ui.Signal[bool]
	revision                        *ui.Signal[uint64]
	preTimer, glowTimer             func()
	scrollLoop                      *ui.FrameLoop
	ticket                          uint64
}

func (d *workspaceDrag) active() bool { return d.id.Valid() }
func (d *workspaceDrag) stopHold() {
	if d.preTimer != nil {
		d.preTimer()
		d.preTimer = nil
	}
}

func (d *workspaceDrag) stopGlow() {
	if d.glowTimer != nil {
		d.glowTimer()
		d.glowTimer = nil
	}
	d.glow = sidebarcore.NodeID{}
}

func (v *workspaceView) stopGlow() {
	prev := v.drag.glow
	v.drag.stopGlow()
	if v.alive && prev.Valid() {
		if r := v.rows[prev]; r != nil && r.el.Valid() {
			r.el.Repaint()
		}
	}
}

func (v *workspaceView) bindDrag() {
	c := ui.Current()
	d := &v.drag
	d.moving = ui.NewSignal(false).OwnedWrite()
	d.dropping = ui.NewSignal(false).OwnedWrite()
	d.revision = ui.NewSignal[uint64](0).OwnedWrite()
	d.scrollLoop = ui.OnFrame(func(f ui.Frame) bool {
		if !d.lifted || d.pending || !v.dragAvailable() {
			v.cancelDrag(false)
			return false
		}
		speed := v.scrollSpeed()
		if speed == 0 {
			return false
		}
		y := v.scroll.Y()
		dt := min(workspaceDragAutoScrollMaxDT, max(workspaceDragAutoScrollMinDT, f.Delta))
		next := max(0, min(v.scroll.MaxY(), y+speed*float32(dt.Seconds())))
		if next == y {
			return false
		}
		v.scroll.ScrollTo(0, next)
		_, local, ok := v.tree.WindowToLocal(d.pointer.X, d.pointer.Y)
		if !ok {
			v.cancelDrag(false)
			return false
		}
		v.updateLanding(local + next - y)
		return true
	})
	d.scrollLoop.Stop()
	ui.OnCleanup(func() { d.stopHold(); d.stopGlow(); d.scrollLoop.Stop(); d.ticket++ })
	ui.Watch(func() bool {
		a := v.availability.Get()
		return a.Hidden || a.Inactive || !a.InView || a.Disabled || prop.ReadBool(v.o.DisableReorder)
	}, func(stop, _ bool) {
		if stop {
			v.cancelDrag(false)
			v.stopGlow()
		}
	})
	readers.WatchBool(v.reduced.Get, func(reduced, _ bool) {
		if !reduced || !v.alive {
			return
		}
		v.stopGlow()
		for _, row := range v.rows {
			if row.el.Valid() {
				paintutil.Snap(row.offset, row.offset.Target())
			}
		}
	})
	// OnPressInside runs after the row receives PointerPress, within
	// the same event. A decoration can own the hit while the row captures.
	v.scroller.OnPressInside(func() { v.awaitingRelease = true })
	mount.ObserveInput(v.scroller, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
			v.awaitingRelease = ev.Canceled
		}
		if ev.Kind == ui.InputPointerDown && ev.Button != 0 {
			v.cancelDrag(false)
		}
	})
	v.tree.Draw(func(p *ui.Painter, r ui.Rect) {
		if d.lifted && !p.Disabled() {
			v.paintWell(p, r)
		}
	})
	v.tree.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if d.dropping.Peek() {
			c.Post(func() {
				if v.alive {
					d.dropping.Set(false)
				}
			})
		}
		if !d.active() {
			return
		}
		if d.lifted && !p.Disabled() {
			v.paintGroup(p, r)
		}
		if d.posted || !d.pending && !p.Disabled() {
			return
		}
		// Delivery runs after the release layout, so a hidden or disabled host
		// and any changes made before the next event can retire the request.
		d.posted = true
		ticket := d.ticket
		c.Post(func() {
			if !v.alive || ticket != d.ticket {
				return
			}
			d.posted = false
			// Let the model reconcile a refreshed source or queued Reveal first.
			if v.state.revealSeq > v.state.consumedSeq || v.source.Peek() != v.model.Peek().src {
				v.tree.Repaint()
				return
			}
			if !v.validDrag() || d.pending && !d.sameLayout(d.src.projects, v.o.ShowWorktrees) {
				v.cancelDrag(false)
				return
			}
			if d.pending {
				v.commitDrag()
			}
		})
	})
}

// Pointer moves and scroll ticks only need to check the live drag owner.
// Recheck the full sibling order on source changes and before committing.
func (v *workspaceView) dragAvailable() bool {
	d := &v.drag
	return d.active() && !v.blocked() && !v.availability.Peek().Inactive && v.model.Peek().src == d.src &&
		!readers.PeekBool(v.o.DisableReorder) && workspaceDragCallbackActive(v.o, d.id.Kind)
}

func (v *workspaceView) validDrag() bool {
	d := &v.drag
	if !v.dragAvailable() {
		return false
	}
	i, ok := sidebarcore.VerifySiblings(d.src.projects, false, v.o.ShowWorktrees, d.scope, d.id.ItemID, d.snapshot)
	return ok && i == d.from
}

// Labels and other presentation changes preserve a gesture. A shifted or
// resized group would give the same pointer a different landing.
func (d *workspaceDrag) sameLayout(tree workspaceTreeAdapter, showWorktrees bool) bool {
	old := &d.slots
	width := old.SlotAt(d.from).W
	if !old.Uniform && d.comparison == nil {
		d.comparison = make([]sidebarcore.DragSlot, 0, old.Count)
	}
	next := sidebarcore.ComputeAnalyticalSlots(&d.comparison, tree, showWorktrees, d.scope, workspaceLayoutMetrics, width)
	return next.Count == old.Count && next.SlotAt(d.from) == old.SlotAt(d.from) && slices.Equal(next.Slots, old.Slots)
}

func (v *workspaceView) checkDrag() {
	d := &v.drag
	if d.active() {
		src := v.model.Peek().src
		if d.src != src && d.sameLayout(src.projects, v.o.ShowWorktrees) {
			d.src = src
		}
		if !v.validDrag() {
			v.cancelDrag(false)
		}
	}
	if v.availability.Peek().Disabled {
		v.stopGlow()
	}
}

func (v *workspaceView) startDrag(row *workspaceRow, ev ui.PointerEvent) {
	d := &v.drag
	v.cancelDrag(false)
	src := v.source.Peek()
	id := row.id
	if readers.PeekBool(v.o.DisableReorder) || !workspaceDragCallbackActive(v.o, id.Kind) || id.ItemID == "" || id.ProjectID == "" || id.HasWorktree && id.WorktreeID == "" {
		return
	}
	_, y, ok := v.tree.WindowToLocal(ev.Window.X, ev.Window.Y)
	if !ok {
		return
	}
	scope := sidebarcore.DragScope{Kind: id.Kind, ProjectID: id.ProjectID, WorktreeID: id.WorktreeID, HasWorktree: id.HasWorktree}
	snap, from, ok := sidebarcore.CaptureSiblingSnapshot(d.snapshot, src.projects, false, v.o.ShowWorktrees, scope, id.ItemID)
	if !ok || from < 0 || len(snap) < 2 {
		d.snapshot = nil
		return
	}
	slots := sidebarcore.ComputeAnalyticalSlots(&d.scratch, src.projects, v.o.ShowWorktrees, scope, workspaceLayoutMetrics, v.tree.LayoutBounds().W)
	if slots.Len() != len(snap) {
		clear(snap)
		d.clearGesture()
		return
	}
	v.stopGlow()
	d.id, d.src, d.scope, d.slots, d.snapshot = id, src, scope, slots, snap
	d.index = row.slot.Peek().ref.RowIdx
	d.from, d.to = from, from
	d.start = y
	d.y = slots.SlotAt(from).Y
	d.grab = max(4, min(y-d.y, slots.SlotAt(from).H-4))
	d.pointer = ev.Window
	d.lastTime = ui.Current().Now()
	d.velocity = 0
	d.lastY = y
	d.ticket++
	d.preTimer = ui.Current().After(workspaceDragPreLiftHold, func() {
		if !v.validDrag() {
			v.cancelDrag(false)
			return
		}
		d.pre = true
		v.updateRows()
	})
}

func (v *workspaceView) moveDrag(row *workspaceRow, ev ui.PointerEvent) bool {
	d := &v.drag
	if row.id != d.id || d.pending {
		return false
	}
	c := v.ctx.Value()
	if !v.dragAvailable() || c == nil {
		v.cancelDrag(false)
		return true
	}
	_, y, ok := v.tree.WindowToLocal(ev.Window.X, ev.Window.Y)
	if !ok {
		v.cancelDrag(false)
		return true
	}
	d.pointer = ev.Window
	now := ui.Current().Now()
	if dt := now.Sub(d.lastTime); dt > 0 {
		d.velocity = kernelbase.ClampVelocity((y-d.lastY)/float32(dt.Seconds()), workspaceDragMaxVelocity)
	}
	d.lastTime = now
	d.lastY = y
	if !d.lifted {
		dy := uimath.Abs32(y - d.start)
		if dy < workspaceDragThreshold {
			if !d.pre && dy >= workspaceDragPreLiftTravel {
				d.pre = true
				d.stopHold()
				v.updateRows()
			}
			return false
		}
		d.stopHold()
		d.pre = false
		d.lifted = true
		d.moving.Set(true)
	}
	v.updateLanding(y)
	if v.scrollSpeed() != 0 {
		d.scrollLoop.Start()
	} else {
		d.scrollLoop.Stop()
	}
	return true
}

func (v *workspaceView) updateLanding(y float32) {
	d := &v.drag
	prevY, prevTo := d.y, d.to
	d.y, d.to = d.landing(y)
	v.updateRows()
	if d.scope.Kind != sidebarcore.NodeSession && (prevY != d.y || prevTo != d.to) {
		bumpRev(d.revision)
	}
}

func (v *workspaceView) updateRows() {
	v.tree.Repaint()
	for _, row := range v.rows {
		v.place(row)
	}
}

// Capture extends beyond the viewport. Only releases inside the scroller
// (including its empty space) should reach its input observer.
func (v *workspaceView) releaseInsideViewport(p ui.Point) bool {
	x, y, ok := v.scroller.WindowToLocal(p.X, p.Y)
	b := v.scroller.LayoutBounds()
	return ok && x >= 0 && x < b.W && y >= 0 && y < b.H
}

func (v *workspaceView) releaseDrag(row *workspaceRow, ev ui.PointerEvent) bool {
	d := &v.drag
	if d.id != row.id {
		return false
	}
	d.stopHold()
	d.scrollLoop.Stop()
	if !d.lifted {
		v.finishDrag(sidebarcore.PostCommitMismatch)
		return false
	}
	c := ui.Current()
	win := c.Size().Peek()
	_, y, ok := v.tree.WindowToLocal(ev.Window.X, ev.Window.Y)
	if !ok || ev.Window.X < 0 || ev.Window.Y < 0 || ev.Window.X >= win.Width || ev.Window.Y >= win.Height || !v.validDrag() {
		v.cancelDrag(true)
		return true
	}
	if c.Now().Sub(d.lastTime) > workspaceDragPreLiftHold {
		d.velocity = 0
	}
	v.updateLanding(y)
	if d.from == d.to {
		v.cancelDrag(true)
		return true
	}
	d.pending = true
	return true
}

func (v *workspaceView) cancelDrag(spring bool) {
	if !v.drag.active() {
		return
	}
	if r := v.rows[v.drag.id]; r != nil && r.primary {
		r.cancelled = true
	}
	outcome := sidebarcore.PostCommitMismatch
	if spring {
		outcome = sidebarcore.PostCommitDeclined
	}
	v.finishDrag(outcome)
}

func (v *workspaceView) commitDrag() {
	d := &v.drag
	id, from, to := d.id, d.from, d.to
	ticket := d.ticket
	d.pending = false
	switch id.Kind {
	case sidebarcore.NodeProject:
		v.o.OnReorderProject(id.ProjectID, to)
	case sidebarcore.NodeWorktree:
		v.o.OnReorderWorktree(id.ProjectID, id.WorktreeID, to)
	case sidebarcore.NodeSession:
		v.o.OnReorderSession(id.ProjectID, id.WorktreeID, id.ItemID, to)
	}
	if !v.alive || d.ticket != ticket {
		return
	}
	bumpRev(v.changed)
	current := v.source.Peek()
	if readers.PeekBool(v.o.DisableReorder) || v.disabledSync() {
		v.cancelDrag(false)
		return
	}
	outcome := sidebarcore.MatchPostCommitSiblings(current.projects, false, v.o.ShowWorktrees, d.scope, d.snapshot, from, to)
	v.finishDrag(outcome)
}
