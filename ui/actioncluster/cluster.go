package actioncluster

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Cluster renders a circular trigger button that expands a floating cluster of
// secondary icon actions with liquid metaball adhesion.
//
// When open is nil, Cluster renders nothing and returns a zero Element.
// Expansion floats above surrounding content without shifting layout and closes
// on Escape, outside clicks, anchor loss, or item selection (unless KeepOpen is
// set). When an enabled item is activated with KeepOpen false, open is set to
// false before Options.OnSelect and then Item.OnAction run; if a callback
// synchronously reopens open, pending focus return to the trigger is cancelled.
// The returned Element is the trigger button; its Draw, DrawOver, OnHover,
// OnPointer, and ObserveInput slots remain available to the caller.
func Cluster[V ui.ListValue[Item]](open *ui.Signal[bool], items V, o Options) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	return mountCluster(open, normalizeItems(items), o)
}

func mountCluster(open *ui.Signal[bool], items func() []Item, o Options) ui.Element {
	c := ui.Current()
	look := newClusterAppearance(c, o)
	disabled := ui.NewMemo(o.disabled)
	ctrl := &clusterControl{
		alive:         true,
		open:          open,
		anchor:        newClusterAnchor(disabled, c.WindowHidden()),
		hoverOpen:     o.hoverOpen,
		openedByHover: ui.NewSignal(false),
		onSelect:      o.OnSelect,
		items:         newClusterItems(items),
		buttons:       make(map[string]ui.Element),
	}
	transition := &clusterTransition{
		active:      ui.NewSignal(false),
		animating:   ui.NewSignal(false),
		reduced:     motion.Reduced(o.reduceMotion),
		interactive: motion.PaceOf(motion.CadenceInteractive),
		ambient:     motion.PaceOf(motion.CadenceAmbient),
	}

	ctrl.mountTrigger(look, transition.active)
	ctrl.watchLifecycle(disabled, transition)
	layout := newClusterLayout(ctrl, look.size, o)
	ui.Show(transition.active.Get, func() {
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

// A revision identifies the whole source snapshot, including callbacks that
// can change without changing an item's key. Paint uses the prepared snapshot
// directly. Bindings subscribe and dispatch refreshes it without subscribing.
type clusterItems struct {
	rev     *ui.Memo[uint64]
	current preparedItems
}

func newClusterItems(source func() []Item) *clusterItems {
	list := &clusterItems{}
	var rev uint64
	list.rev = ui.NewMemo(func() uint64 {
		items, ids, index := prepareItems(source())
		list.current = preparedItems{items: items, ids: ids, index: index}
		rev++
		return rev
	})
	return list
}

func (list *clusterItems) each(row func(string)) {
	ui.For(func() []string {
		_ = list.rev.Get()
		return list.current.ids
	}, func(key string) string { return key }, row)
}

type clusterLifecycleSnap struct {
	open       bool
	rev        uint64
	reduced    bool
	winHidden  bool
	winActive  bool
	disabled   bool
	inView     bool
	bounds     ui.Rect
	hoverOpen  bool
	hoverInput bool
}

// Controls exist only while open. The liquid surface lives through retraction.
type clusterTransition struct {
	active, animating    *ui.Signal[bool]
	reduced              ui.Reader[bool]
	interactive, ambient ui.Reader[motion.FramePace]
	canvas               ui.Element
}

func (ctrl *clusterControl) watchLifecycle(disabled *ui.Memo[bool], tr *clusterTransition) {
	c := ui.Current()
	a := &ctrl.anchor
	winHidden, winActive := c.WindowHidden(), c.WindowActive()
	hostInView := a.host.InView(ui.InViewOptions{})
	triggerSize, disabledSize := a.trigger.Size(), a.disabledProbe.Size()
	winSize := c.Size()
	ui.Watch(func() [2]ui.Size {
		return [2]ui.Size{triggerSize.Get(), winSize.Get()}
	}, func(_, _ [2]ui.Size) {
		if ctrl.alive && a.trigger.Valid() {
			if b, changed := a.changedBounds(); changed {
				a.bounds.Set(b)
			}
		}
	})

	// A fresh guard per opening avoids carrying a disabled paint probe
	// across a re-enable and reopen before the next frame.
	ui.Show(ctrl.open.Get, func() {
		a.guard = overlay.WatchAnchorWith(a.trigger, overlay.WatchAnchorOptions{
			Open:     ctrl.open,
			Disabled: a.ownUnavailable,
			Discard: func() {
				if !ctrl.alive {
					return
				}
				ctrl.resetHover()
				ctrl.st.returnFocus = false
				ctrl.st.motion.SnapIDs(false, ctrl.items.current.ids)
				tr.animating.Set(false)
				tr.active.Set(false)
			},
		})
		ui.OnCleanup(func() { a.guard = nil })
	})

	readers.WatchSnapshot(func() clusterLifecycleSnap {
		// Size wakes us after layout. The transform reflects disabled state
		// immediately, including a re-enable before layout.
		_ = disabledSize.Get()
		return clusterLifecycleSnap{
			open:       ctrl.open.Get(),
			rev:        ctrl.items.rev.Get(),
			reduced:    tr.reduced.Get(),
			winHidden:  winHidden.Get(),
			winActive:  winActive.Get(),
			disabled:   disabled.Get() || ctrl.triggerDisabled(),
			inView:     hostInView.Get(),
			bounds:     a.bounds.Get(),
			hoverOpen:  ctrl.hoverOpen(),
			hoverInput: c.Preferences().Hover(),
		}
	}, func(next, _ clusterLifecycleSnap) {
		if ctrl.alive {
			ctrl.syncLifecycle(c, next, tr)
		}
	})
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
	if !next.hoverOpen || !next.hoverInput || unavailable {
		ctrl.resetHover()
		st.hoverSuppress = false
	} else if !isOpen && st.openedByHover {
		// The host can close a hover opening without going through dismiss.
		ctrl.resetHover()
	}
	if st.returnFocus && !isOpen {
		st.returnFocus = false
		if ctrl.anchor.trigger.Valid() {
			ctrl.anchor.trigger.Focus()
		}
	}

	instant := next.reduced || !next.winActive || unavailable
	st.syncMotion(isOpen, ctrl.items.current.ids, instant, c.Now())
	st.stepTo(c.Now())
	active := st.motion.Active() && st.lastAnchor.W > 0 && st.lastAnchor.H > 0
	animating := active && st.motion.Animating()
	tr.active.Set(active)
	tr.animating.Set(animating)
	if active && tr.canvas.Valid() {
		tr.canvas.Repaint()
	}
	if isOpen && st.focusFirst {
		c.Post(func() {
			if st.focusFirst && ctrl.checkOpenTrigger() {
				st.focusFirst = false
				ctrl.focusItemAt(firstEnabledIndex(ctrl.items.current.items))
			}
		})
	}
}
