package sidebar

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const workspaceVirtualFallbackViewport float32 = 600

type workspaceModel struct {
	src             *workspaceSource
	focus           sidebarcore.NodeID
	plan            sidebarcore.VirtualPlan
	collapsed       map[int]sidebarcore.ProjectStatus
	baseRangeTop    float32
	baseRangeBottom float32
	baseRangeStart  int
	baseRangeEnd    int
	virtual         bool
	baseRangeValid  bool
}

// Row indices are stable within one model. Only inspect a collapsed subtree
// when its row mounts, and discard the result with the source snapshot.
func (m *workspaceModel) collapsedStatus(row sidebarcore.VirtualRowRef) sidebarcore.ProjectStatus {
	if status, ok := m.collapsed[row.RowIdx]; ok {
		return status
	}
	var status sidebarcore.ProjectStatus
	projects := m.src.projects
	if row.Kind == sidebarcore.NodeProject {
		status = sidebarcore.ProjectSummary(projects, row.PI)
	} else {
		status.Unread = sidebarcore.WorktreeHasUnread(projects, row.PI, row.WI)
	}
	if m.collapsed == nil {
		m.collapsed = make(map[int]sidebarcore.ProjectStatus)
	}
	m.collapsed[row.RowIdx] = status
	return status
}

type windowSnap struct {
	model  *workspaceModel
	keys   []string
	byKey  map[string]int
	slots  []workspaceSlot
	ranges []sidebarcore.RowRange
}

type workspaceSlot struct {
	id            sidebarcore.NodeID
	ref           sidebarcore.VirtualRowRef
	before, after float32
	model         *workspaceModel
}

// NavPos counts only navigable rows. Pinned ranges can make adjacent
// slots nonadjacent in the tree, so require consecutive positions.
func (v *workspaceView) applyNavMove(m *workspaceModel, id sidebarcore.NodeID, move sidebarcore.NavMove) (sidebarcore.NodeID, bool, bool) {
	if move == sidebarcore.NavNext || move == sidebarcore.NavPrev {
		if i := v.currentSlotIndex(m, id); i >= 0 {
			step := 1
			if move == sidebarcore.NavPrev {
				step = -1
			}
			slots := v.lastWindow.slots
			want := slots[i].ref.NavPos + step
			if want < 1 || want > m.plan.TotalNavigable {
				return id, false, false
			}
			for j := i + step; j >= 0 && j < len(slots); j += step {
				if slots[j].ref.NavPos == want {
					return slots[j].id, true, false
				}
				if slots[j].ref.NavPos != 0 {
					break
				}
			}
		}
	}
	return sidebarcore.ApplyVirtualNavMove(m.src.projects, false, v.o.ShowWorktrees, id, move)
}

func (v *workspaceView) bindModel() {
	c := ui.Current()
	cmdSig := v.state.ensureSig()
	var pendingModel *workspaceModel
	var pendingRevealID sidebarcore.NodeID
	var pendingRevealY, pendingRevealBottom float32

	v.sweepLoop = ui.OnFrame(func(f ui.Frame) bool {
		row := v.rows[v.sweepID]
		if v.sweepStart {
			v.sweepStart = false
			v.sweep.Trigger(v.sweepID.ItemID, c.Now())
		}
		if row != nil {
			row.el.Repaint()
		}
		_, ok := v.sweep.ActiveFor(v.sweepID.ItemID, c.Now(), paintutil.RevealSweepDuration)
		if !ok || row == nil || !row.current() || v.reduced.Peek() || v.availability.Peek().Inactive || !readers.PeekBool(v.o.RevealHighlight) {
			v.sweep.Clear()
			v.sweepID = sidebarcore.NodeID{}
			return false
		}
		return true
	})
	v.sweepLoop.Stop()
	ui.OnCleanup(func() {
		v.sweepLoop.Stop()
		pendingModel = nil
		pendingRevealID = sidebarcore.NodeID{}
	})

	// Single mount-scope watcher for deferred reveal once initial viewport height commits.
	ui.Watch(func() bool { return v.viewport.Get().Height > 0 }, func(ready, previous bool) {
		if ready && !previous && v.alive && pendingModel != nil && v.model.Peek() == pendingModel {
			m := pendingModel
			pendingModel = nil
			pendingRevealID = sidebarcore.NodeID{}
			v.scrollNearest(m, pendingRevealY, pendingRevealBottom)
		}
	})

	var tick uint64
	readers.WatchUint64(func() uint64 {
		_ = v.source.Get()
		_ = cmdSig.Get()
		tick++
		return tick
	}, func(_, _ uint64) {
		if !v.alive {
			return
		}
		src := v.source.Peek()
		o, tree := v.o, src.projects
		var reveal sidebarcore.NodeID
		canSweep := false
		hadRevealCmd := v.state.revealSeq > v.state.consumedSeq
		if hadRevealCmd {
			v.state.consumedSeq = v.state.revealSeq
			target := v.state.reveal
			reveal, canSweep = sidebarcore.RevealTarget(tree, o.ShowWorktrees, target.ProjectID, target.WorktreeID, target.SessionID)
			pendingRevealID = sidebarcore.NodeID{}
		} else if pendingRevealID.Valid() {
			reveal = pendingRevealID
		}
		// A reveal can reopen the focused row's ancestors in this update.
		// Resolve fallback focus against the tree that will be displayed.
		focus := v.focused.Peek()
		if focus.Valid() && v.tree.Valid() && ui.Untrack(v.tree.FocusWithin) {
			next, ok := sidebarcore.ResolveFocusKey(tree, false, o.ShowWorktrees, focus, v.lastIndex)
			if ok && next != focus {
				v.pendingFocus = next
				v.pendingFocusVisible = false
				v.focused.Set(next)
			}
		}
		plan := sidebarcore.InspectVirtualTree(tree, false, o.ShowWorktrees, workspaceLayoutMetrics, nil, reveal, v.focused.Peek(), sidebarcore.NodeID{})
		if old := v.model.Peek(); hadRevealCmd && plan.RevealFound && old != nil && old.plan.TotalRows != plan.TotalRows {
			v.cancelDrag(false)
		}
		model := &workspaceModel{src: src, focus: v.focused.Peek(), plan: plan, virtual: plan.TotalRows > workspaceVirtualThreshold}
		v.model.Set(model)
		if v.pendingFocus.Valid() {
			v.focusMounted()
		}
		if plan.FocusFound {
			v.lastIndex = plan.FocusRowIdx
		}
		if plan.RevealFound {
			if hadRevealCmd || v.viewport.Peek().Height > 0 {
				v.scrollNearest(model, plan.RevealY, plan.RevealBottom)
			}
			if v.viewport.Peek().Height == 0 {
				pendingModel = model
				pendingRevealID = reveal
				pendingRevealY = plan.RevealY
				pendingRevealBottom = plan.RevealBottom
			} else {
				pendingModel = nil
				pendingRevealID = sidebarcore.NodeID{}
			}
		} else {
			pendingModel = nil
			pendingRevealID = sidebarcore.NodeID{}
		}
		highlight := readers.PeekBool(o.RevealHighlight)
		a := v.availability.Peek()
		if !highlight || hadRevealCmd || a.Disabled {
			v.stopSweep()
		}
		if canSweep && plan.RevealFound && highlight && !v.reduced.Peek() && !v.disabledSync() && !a.Hidden && !a.Inactive && !a.Disabled {
			v.sweepID = reveal
			v.sweep.Trigger(reveal.ItemID, c.Now())
			v.sweepStart = true
			v.sweepLoop.Start()
		}
		v.checkDrag()
	})

	ui.Watch(func() bool {
		a := v.availability.Get()
		return a.Hidden || a.Inactive || !a.InView || v.reduced.Get() || a.Disabled || !prop.ReadBool(v.o.RevealHighlight)
	}, func(stop, _ bool) {
		if stop {
			v.stopSweep()
		}
	})
}

func (v *workspaceView) stopSweep() {
	v.sweepLoop.Stop()
	v.sweep.Clear()
	if v.sweepID.Valid() {
		if row := v.rows[v.sweepID]; row != nil && row.el.Valid() {
			row.el.Repaint()
		}
		v.sweepID = sidebarcore.NodeID{}
	}
}

func (v *workspaceView) scrollNearest(model *workspaceModel, y, bottom float32) {
	h := v.viewport.Peek().Height
	if h <= 0 {
		h = workspaceVirtualFallbackViewport
	}
	pad := workspacePadding(v.o)
	maxScroll := max(0, pad[0]+model.plan.TotalH+pad[2]-h)
	curY := v.scroll.Y()
	var tx, ty float32
	var hasTarget bool
	readers.Untrack(func() { tx, ty, hasTarget = v.scroll.Target() })
	cur := curY
	if hasTarget {
		cur = max(0, min(ty, maxScroll))
	}
	next := sidebarcore.PredictScrollNearest(cur, pad[0]+y, pad[0]+bottom, h, maxScroll)
	if next != curY || (hasTarget && (tx != 0 || ty != next)) {
		v.cancelDrag(false)
		v.scroll.ScrollTo(0, next)
		if model.virtual && next != curY {
			v.predicted.Set(&next)
		} else {
			v.predicted.Set(nil)
		}
	}
}

func workspaceID(projects workspaceTreeAdapter, r sidebarcore.VirtualRowRef) sidebarcore.NodeID {
	p := &projects[r.PI]
	if r.Kind == sidebarcore.NodeProject {
		return sidebarcore.ProjectNodeID(p.ID)
	}
	if r.WI >= 0 {
		w := &p.Worktrees[r.WI]
		if r.Kind == sidebarcore.NodeWorktree {
			return sidebarcore.WorktreeNodeID(p.ID, w.ID)
		}
		return sidebarcore.SessionNodeID(p.ID, w.ID, true, w.Sessions[r.SI].ID)
	}
	return sidebarcore.SessionNodeID(p.ID, "", false, p.Sessions[r.SI].ID)
}

// The analytical plan changes with the host data. Scrolling reads only
// viewport geometry and the pinned focus and drag ranges.
func (v *workspaceView) window() *windowSnap {
	model := v.model.Get()
	if model == nil {
		return &windowSnap{}
	}
	tree, o, plan := model.src.projects, v.o, &model.plan
	var buf [16]sidebarcore.RowRange
	ranges := buf[:1]
	ranges[0] = sidebarcore.RowRange{End: plan.TotalRows}
	if model.virtual {
		h := v.viewport.Get().Height
		if h <= 0 {
			h = workspaceVirtualFallbackViewport
		}
		pad := workspacePadding(o)
		top := v.scroll.Y() - pad[0]
		if y := v.predicted.Get(); y != nil {
			if tx, ty, ok := v.scroll.Target(); ok && tx == 0 && ty == *y {
				top = *y - pad[0]
			}
		}
		bottom := top + h
		var start, end int
		if model.baseRangeValid && model.baseRangeTop == top && model.baseRangeBottom == bottom {
			start, end = model.baseRangeStart, model.baseRangeEnd
		} else {
			start, end = sidebarcore.VirtualWindowRange(tree, o.ShowWorktrees, plan.TotalRows, workspaceLayoutMetrics, top, bottom)
			model.baseRangeValid = true
			model.baseRangeTop = top
			model.baseRangeBottom = bottom
			model.baseRangeStart = start
			model.baseRangeEnd = end
		}
		ranges[0] = sidebarcore.RowRange{Start: start, End: end}
		if key := v.focused.Get(); key.Valid() {
			loc := v.focusLocation.Get()
			if loc.FocusFound {
				ranges = sidebarcore.AddRowRange(ranges, loc.FocusRowIdx, loc.FocusRowIdx+1, plan.TotalRows)
			}
		}
		ranges = v.dragRanges(ranges, model, top, bottom)
	}
	// Within an immutable model, merged ranges determine slots and spacers.
	if prev := v.lastWindow; prev != nil && prev.model == model && slices.Equal(prev.ranges, ranges) {
		return prev
	}
	var scratch [64]sidebarcore.VirtualRowRef
	refs := sidebarcore.CollectVirtualRows(scratch[:0], tree, false, o.ShowWorktrees, o.HideWorktreeNodes, o.HideWorktreeGuides, workspaceLayoutMetrics, plan, ranges)

	snap := &windowSnap{
		model:  model,
		ranges: slices.Clone(ranges),
		keys:   make([]string, len(refs)),
		byKey:  make(map[string]int, len(refs)),
		slots:  make([]workspaceSlot, len(refs)),
	}
	slots := snap.slots
	var y float32
	for i, r := range refs {
		slots[i] = workspaceSlot{id: workspaceID(tree, r), ref: r, before: r.Y - y, model: model}
		var key string
		if row := v.rows[slots[i].id]; row != nil {
			key = row.key
		} else {
			key = slots[i].id.RowKey()
		}
		snap.keys[i], snap.byKey[key] = key, i
		y = r.Bottom
	}
	if len(slots) > 0 {
		slots[len(slots)-1].after = max(0, plan.TotalH-y)
	}
	if prev := v.lastWindow; prev != nil && slices.Equal(prev.keys, snap.keys) {
		snap.keys = prev.keys
	}
	v.lastWindow = snap
	return snap
}
