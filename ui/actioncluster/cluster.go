package actioncluster

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Cluster renders a circular trigger button that expands a floating cluster of
// secondary icon actions with liquid metaball adhesion.
//
// When open is nil, Cluster renders nothing and returns a zero Element.
// Expansion floats above surrounding content without shifting layout and closes
// on Escape, outside clicks, anchor loss, or item selection (unless KeepOpen is
// set). When a shortcut activates an item while focus is outside the cluster,
// focus moves into the cluster before callbacks run; if a focus handler closes,
// reopens, disables, or replaces the cluster's items, that shortcut dispatch is
// cancelled. When an enabled item is activated with KeepOpen false, open is set
// to false before Options.OnSelect and then Item.OnAction run; if a callback
// synchronously reopens open, pending focus return to the trigger is cancelled.
// The returned Element is the trigger button; its Draw, DrawOver, OnHover,
// OnPointer, OnPress, ObserveInput, and Disabled slots remain available to the
// caller.
func Cluster[V ui.ListValue[Item]](open *ui.Signal[bool], items V, o Options) ui.Element {
	return mountCluster(open, readers.SplitList[Item](items).Getter(), o)
}

func mountCluster(open *ui.Signal[bool], items func() []Item, o Options) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	ctrl := &clusterControl{
		alive:         true,
		open:          open,
		anchor:        newClusterAnchor(c.WindowHidden()),
		hoverOpen:     o.HoverOpen,
		openedByHover: ui.NewSignal(false),
		onSelect:      o.OnSelect,
		items:         newClusterItems(items),
		buttons:       make(map[string]ui.Element),
	}
	transition := &clusterTransition{
		active:      ui.NewSignal(false),
		animating:   ui.NewSignal(false),
		reduced:     motion.Reduced(),
		interactive: motion.PaceOf(motion.CadenceInteractive),
		ambient:     motion.PaceOf(motion.CadenceAmbient),
	}

	look := ctrl.mountTrigger(c, o, transition.active)
	layout := newClusterLayout(ctrl, o)
	ctrl.watchLifecycle(transition, layout)
	ui.Show(transition.active, func() {
		mountClusterOverlay(ctrl, transition, look, layout)
	})
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.st.resetHover()
		if open.Peek() {
			open.Set(false)
		}
	})
	return ctrl.anchor.trigger
}

type preparedItems struct {
	items []resolvedItem
	ids   []string
	index map[string]int
}

func (p *preparedItems) lookup(key string) (int, resolvedItem, bool) {
	if i, ok := p.index[key]; ok && i >= 0 && i < len(p.items) {
		return i, p.items[i], true
	}
	return -1, resolvedItem{key: key}, false
}

// Snapshot identity also covers callbacks that change under a stable key.
func newClusterItems(source func() []Item) *ui.Memo[*preparedItems] {
	return ui.NewMemoFunc(func() *preparedItems {
		items, ids, index := prepareItems(source())
		return &preparedItems{items: items, ids: ids, index: index}
	}, nil)
}

func eachClusterItem(list *ui.Memo[*preparedItems], row func(string)) {
	ui.For[string, string](func() []string { return list.Get().ids }, func(key string) string { return key }, row)
}

type clusterLifecycleSnap struct {
	open       bool
	items      *preparedItems
	placed     int
	reduced    bool
	winHidden  bool
	winActive  bool
	disabled   bool
	inView     bool
	bounds     ui.Rect
	hoverInput bool
}

// Controls exist only while open. The liquid surface lives through retraction.
type clusterTransition struct {
	active, animating    *ui.Signal[bool]
	reduced              ui.Reader[bool]
	interactive, ambient ui.Reader[motion.FramePace]
	canvas               ui.Element
}

func (ctrl *clusterControl) watchLifecycle(tr *clusterTransition, layout *clusterLayout) {
	c := ui.Current()
	a := &ctrl.anchor
	winHidden, winActive := c.WindowHidden(), c.WindowActive()
	hostInView := a.host.InView(ui.InViewOptions{})
	triggerSize := a.trigger.Size()
	winSize := c.Size()

	type clusterSizeSnap struct {
		trig ui.Size
		win  ui.Size
	}
	readers.WatchChange(func() any {
		return clusterSizeSnap{
			trig: normSize(triggerSize.Get()),
			win:  normSize(winSize.Get()),
		}
	}, func() {
		if ctrl.alive && a.trigger.Valid() {
			if b, changed := a.changedBounds(); changed {
				a.setBounds(b)
			}
		}
	})

	// A fresh guard per opening avoids carrying a disabled paint probe
	// across a re-enable and reopen before the next frame.
	ui.Show(ctrl.open, func() {
		liveUnavailable := readers.Pair[bool]{
			Read: func() bool {
				_ = a.disabled.Get()
				return a.hidden.Get() || paintutil.DisabledNow(a.trigger, a.disProbe)
			},
			Sample: func() bool {
				return a.hidden.Peek() || paintutil.DisabledNow(a.trigger, a.disProbe)
			},
		}
		a.guard = overlay.WatchAnchorWith(a.trigger, overlay.WatchAnchorOptions{
			Open:     ctrl.open,
			Disabled: liveUnavailable,
			Discard: func() {
				if !ctrl.alive {
					return
				}
				ctrl.resetHover()
				ctrl.st.returnFocus = false
				ctrl.st.motion.SnapIDs(false, layout.placedIDsPeek())
				tr.animating.Set(false)
				tr.active.Set(false)
			},
		})
		ui.OnCleanup(func() { a.guard = nil })
	})

	readers.WatchAny(func() any {
		_ = a.disabled.Get()
		isOpen := ctrl.open.Get()
		active := tr.active.Get()
		items := ctrl.items.Get()
		placed := 0
		if isOpen || active {
			placed = layout.snap.Get().placedCount()
		}
		return clusterLifecycleSnap{
			open:       isOpen,
			items:      items,
			placed:     placed,
			reduced:    tr.reduced.Get(),
			winHidden:  winHidden.Get(),
			winActive:  winActive.Get(),
			disabled:   paintutil.DisabledNow(a.trigger, a.disProbe),
			inView:     hostInView.Get(),
			bounds:     normRect(a.readBounds()),
			hoverInput: c.Preferences().Hover(),
		}
	}, func(nextRaw, _ any) {
		if ctrl.alive {
			ctrl.syncLifecycle(c, nextRaw.(clusterLifecycleSnap), tr)
		}
	})
}

func normFloat32(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return 0
	}
	return v
}

func normSize(sz ui.Size) ui.Size {
	return ui.Size{Width: normFloat32(sz.Width), Height: normFloat32(sz.Height)}
}

func normRect(r ui.Rect) ui.Rect {
	return ui.Rect{X: normFloat32(r.X), Y: normFloat32(r.Y), W: normFloat32(r.W), H: normFloat32(r.H)}
}

func (ctrl *clusterControl) syncLifecycle(c *ui.Context, next clusterLifecycleSnap, tr *clusterTransition) {
	st := &ctrl.st
	st.wasVisible = st.wasVisible || next.inView
	anchorLost := st.wasVisible && !next.inView
	unavailable := next.disabled || next.winHidden || anchorLost
	isOpen := next.open
	if unavailable {
		ctrl.anchor.pressed.Set(false)
		st.focusFirst = false
		st.returnFocus = false
		if isOpen {
			ctrl.open.Set(false)
			isOpen = false
		}
	}
	if anchorLost {
		st.lastAnchor = ui.Rect{}
	} else if next.bounds.W > 0 && next.bounds.H > 0 {
		st.lastAnchor = next.bounds
	}
	if !ctrl.hoverOpen || !next.hoverInput || unavailable {
		ctrl.resetHover()
		st.hoverSuppress = false
	} else if !isOpen && st.openedByHover {
		// The host can close a hover opening without going through dismiss.
		ctrl.resetHover()
	}
	if ctrl.anchor.trigger.Valid() {
		ctrl.anchor.trigger.TabStop(!isOpen)
	}
	if st.returnFocus && !isOpen {
		st.returnFocus = false
		if ctrl.anchor.trigger.Valid() {
			ctrl.anchor.trigger.Focus()
		}
	}

	instant := next.reduced || !next.winActive || unavailable
	visibleIDs := next.items.ids[:min(next.placed, len(next.items.ids))]
	st.syncMotion(isOpen, visibleIDs, instant, c.Now())
	st.stepTo(c.Now())
	active := st.motion.Active() && st.lastAnchor.W > 0 && st.lastAnchor.H > 0
	animating := active && st.motion.Animating()
	tr.active.Set(active)
	tr.animating.Set(animating)
	if active && tr.canvas.Valid() {
		tr.canvas.Repaint()
	}
	if isOpen && (st.focusFirst || (ctrl.anchor.trigger.Valid() && ui.Untrack(ctrl.anchor.trigger.Focused))) {
		c.Post(func() {
			if !ctrl.checkOpenTrigger() {
				return
			}
			if st.focusFirst {
				st.focusFirst = false
				if idx := ctrl.firstSelectableIndex(ctrl.items.Peek().items); idx >= 0 {
					ctrl.focusItemAt(idx)
					return
				}
			}
			// Keep keyboard focus off the AccessHidden underlying trigger once the
			// overlay mounts its visible close button and action items.
			if ctrl.anchor.trigger.Valid() && ui.Untrack(ctrl.anchor.trigger.Focused) {
				if ctrl.closeBtn.Valid() {
					ctrl.closeBtn.Focus(ui.FocusOptions{PreventScroll: true})
					return
				}
				if idx := ctrl.firstSelectableIndex(ctrl.items.Peek().items); idx >= 0 {
					ctrl.focusItemAt(idx)
				}
			}
		})
	}
}
