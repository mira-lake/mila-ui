package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const workspaceVirtualFallbackViewport float32 = 600

type workspaceModel struct {
	src     *workspaceSource
	plan    sidebarcore.VirtualPlan
	virtual bool
}

type windowSnap struct {
	keys  []string
	byKey map[string]int
	slots []workspaceSlot
}

type workspaceSlot struct {
	id            sidebarcore.NodeID
	ref           sidebarcore.VirtualRowRef
	before, after float32
	model         *workspaceModel
}

func (v *workspaceView) bindModel() {
	c := ui.Current()
	var seq uint64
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
		if !ok || row == nil || v.blocked() || v.reduced.Peek() || !c.WindowActive().Peek() {
			v.sweep.Clear()
			return false
		}
		return true
	})
	v.sweepLoop.Stop()
	ui.Watch(v.source.Get, func(src, _ *workspaceSource) {
		if src.o.SourceID != v.sourceID {
			return
		}
		o, tree := src.o, src.projects
		focus := v.focused.Peek()
		if focus.Valid() && v.tree.FocusWithin() {
			next, ok := sidebarcore.ResolveFocusKey(tree, o.Disabled, o.ShowWorktrees, focus, v.lastIndex)
			if ok && next != focus {
				v.pendingFocus = next
				v.focused.Set(next)
			}
		}
		reveal := ""
		canSweep := false
		if o.RevealID != "" && o.RevealSeq != 0 && seq != o.RevealSeq {
			seq = o.RevealSeq
			if found, allowed := sidebarcore.RevealTarget(tree, o.ShowWorktrees, o.RevealID); found {
				reveal = o.RevealID
				canSweep = allowed
			}
		}
		plan := sidebarcore.InspectVirtualTree(tree, o.Disabled, o.ShowWorktrees, workspaceLayoutMetrics, nil, reveal, sidebarcore.NodeID{}, sidebarcore.NodeID{})
		model := &workspaceModel{src: src, plan: plan, virtual: plan.TotalRows > workspaceVirtualThreshold}
		v.model.Set(model)
		if v.pendingFocus.Valid() {
			v.focusMounted()
		}
		if plan.RevealFound {
			v.scrollNearest(model, plan.RevealY, plan.RevealBottom)
			if v.viewport.Peek().Height == 0 {
				ui.Watch(func() bool { return v.viewport.Get().Height > 0 }, func(ready, previous bool) {
					if ready && !previous && v.alive && v.model.Peek() == model {
						v.scrollNearest(model, plan.RevealY, plan.RevealBottom)
					}
				})
			}
		}
		if !o.RevealHighlight || o.RevealSeq == 0 || o.RevealID != v.sweepID.ItemID || reveal != "" || o.Disabled {
			v.stopSweep()
		}
		if canSweep && plan.RevealFound && o.RevealHighlight && !v.reduced.Peek() && !o.Disabled && !c.WindowHidden().Peek() {
			refs := sidebarcore.CollectVirtualRows(nil, tree, o.Disabled, o.ShowWorktrees, o.HideWorktreeNodes, o.HideWorktreeGuides, workspaceLayoutMetrics, &plan, []sidebarcore.RowRange{{Start: plan.RevealRowIdx, End: plan.RevealRowIdx + 1}})
			if len(refs) > 0 {
				v.sweepID = workspaceID(tree, refs[0])
				v.sweep.Trigger(reveal, c.Now())
				v.sweepStart = true
				v.sweepLoop.Start()
			}
		}
		v.checkDrag()
	})
	ui.Watch(func() bool { return c.WindowHidden().Get() || !c.WindowActive().Get() || v.reduced.Get() }, func(stop, _ bool) {
		if stop {
			v.stopSweep()
		}
	})
}

func (v *workspaceView) stopSweep() {
	v.sweepLoop.Stop()
	v.sweep.Clear()
	if row := v.rows[v.sweepID]; row != nil {
		row.el.Repaint()
	}
	v.sweepID = sidebarcore.NodeID{}
}

func (v *workspaceView) scrollNearest(model *workspaceModel, y, bottom float32) {
	h := v.viewport.Peek().Height
	if h <= 0 {
		h = workspaceVirtualFallbackViewport
	}
	pad := workspacePadding(model.src.o)
	next := sidebarcore.PredictScrollNearest(v.scroll.Y(), pad[0]+y, pad[0]+bottom, h, max(0, pad[0]+model.plan.TotalH+pad[2]-h))
	if next != v.scroll.Y() {
		if model.virtual {
			v.predicted.Set(&next)
		}
		v.scroll.ScrollTo(0, next)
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
	tree, o, plan := model.src.projects, model.src.o, &model.plan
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
			top = *y - pad[0]
		}
		bottom := top + h
		start, end := sidebarcore.VirtualWindowRange(tree, o.ShowWorktrees, plan.TotalRows, workspaceLayoutMetrics, top, bottom)
		ranges[0] = sidebarcore.RowRange{Start: start, End: end}
		if key := v.focused.Get(); key.Valid() {
			loc := v.focusLocation.Get()
			if loc.FocusFound {
				ranges = sidebarcore.AddRowRange(ranges, loc.FocusRowIdx, loc.FocusRowIdx+1, plan.TotalRows)
			}
		}
		ranges = v.dragRanges(ranges, model, top, bottom)
	}
	var scratch [64]sidebarcore.VirtualRowRef
	refs := sidebarcore.CollectVirtualRows(scratch[:0], tree, o.Disabled, o.ShowWorktrees, o.HideWorktreeNodes, o.HideWorktreeGuides, workspaceLayoutMetrics, plan, ranges)
	snap := &windowSnap{keys: make([]string, len(refs)), byKey: make(map[string]int, len(refs)), slots: make([]workspaceSlot, len(refs))}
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
	return snap
}
