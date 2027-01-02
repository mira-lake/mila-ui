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
// set). When a shortcut activates an item while focus is outside the cluster,
// focus moves into the cluster before callbacks run; if a focus handler closes,
// reopens, disables, or replaces the cluster's items, that shortcut dispatch is
// cancelled. When an enabled item is activated with KeepOpen false, open is set
// to false before Options.OnSelect and then Item.OnAction run; if a callback
// synchronously reopens the cluster or moves focus to another control, the
// pending focus return to the trigger is cancelled.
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
	capLimit := viewportItemCap(c.Size(), o.Size)
	transition := &clusterTransition{
		active:      ui.NewSignal(false),
		animating:   ui.NewSignal(false),
		reduced:     motion.Reduced(),
		interactive: motion.PaceOf(motion.CadenceInteractive),
		ambient:     motion.PaceOf(motion.CadenceAmbient),
	}
	ctrl := &clusterControl{
		alive:            true,
		open:             open,
		anchor:           newClusterAnchor(),
		hoverOpen:        o.HoverOpen,
		openedByHover:    ui.NewSignal(false),
		suppressCloseTip: ui.NewSignal(false),
		onSelect:         o.OnSelect,
		items:            newClusterItems(open, transition.active, items, capLimit),
		buttons:          make(map[string]ui.Element),
	}

	look := ctrl.mountTrigger(c, o, transition.active)
	layout := newClusterLayout(ctrl, o)
	ctrl.layout = layout
	ctrl.watchLifecycle(transition, layout)
	ui.Show(transition.active, func() {
		mountClusterOverlay(ctrl, transition, look, layout)
	})
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.resetHover()
		if open.Peek() {
			open.Set(false)
		}
	})
	return ctrl.anchor.trigger
}

type preparedItems struct {
	items        []resolvedItem
	ids          []string
	index        map[string]int
	sourceRev    uint64
	hasShortcuts bool
}

func (p *preparedItems) lookup(key string) (int, resolvedItem, bool) {
	if i, ok := p.index[key]; ok && i >= 0 && i < len(p.items) {
		return i, p.items[i], true
	}
	return -1, resolvedItem{key: key}, false
}

type rawItemsSnap struct {
	items []Item
	rev   uint64
}

// Snapshot identity also covers callbacks that change under a stable key.
// Separates source revisions from viewport capacity changes and detaches from
// source while the cluster is closed.
func newClusterItems(open, active *ui.Signal[bool], source func() []Item, capLimit *ui.Memo[int]) *ui.Memo[*preparedItems] {
	var nextRev uint64
	// A first async read can suspend. Publish only completed samples so
	// the overlay and its dismissal handlers still mount with no items.
	rawSig := ui.NewSignalFunc(rawItemsSnap{}, func(a, b rawItemsSnap) bool { return a.rev == b.rev }).OwnedWrite()
	readers.WatchFunc(func() rawItemsSnap {
		if !open.Get() {
			return rawItemsSnap{}
		}
		nextRev++
		return rawItemsSnap{items: source(), rev: nextRev}
	}, func(next, _ rawItemsSnap) { rawSig.Set(next) }, nil)

	var lastPrepared *preparedItems
	var lastRev uint64
	var lastUsedLen int
	return ui.NewMemoFunc(func() *preparedItems {
		if !open.Get() {
			// Retraction may paint the previous list. A new opening must wait
			// for its own sample, even if the source suspends.
			if active.Get() && lastPrepared != nil {
				return lastPrepared
			}
			lastPrepared, lastRev, lastUsedLen = nil, 0, 0
			return &emptyPreparedItems
		}
		snap := rawSig.Get()
		raw := snap.items
		if limit := capLimit.Get(); limit > 0 && len(raw) > limit {
			raw = raw[:limit]
		}
		if lastPrepared != nil && lastRev == snap.rev && lastUsedLen == len(raw) {
			return lastPrepared
		}
		p := prepareItems(raw)
		if p == &emptyPreparedItems {
			p = &preparedItems{sourceRev: snap.rev}
		} else {
			p.sourceRev = snap.rev
		}
		lastPrepared, lastRev, lastUsedLen = p, snap.rev, len(raw)
		return p
	}, func(a, b *preparedItems) bool { return a == b })
}

func forKeys(list *ui.Memo[[]string], row func(string)) {
	ui.For[string, string](list.Get, func(key string) string { return key }, row)
}

type clusterLifecycleSnap struct {
	open          bool
	items         *preparedItems
	placed        int
	reduced       bool
	avail         overlay.Availability
	triggerInView bool
	bounds        ui.Rect
	hoverInput    bool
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
				av := a.avail.Get()
				return av.Hidden || a.disabledFrom(av)
			},
			Sample: func() bool {
				av := a.avail.Peek()
				return av.Hidden || a.disabledFrom(av)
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
				ctrl.st.motion.SnapIDs(false, layout.placedIDsPeek())
				tr.animating.Set(false)
				tr.active.Set(false)
			},
		})
		ui.OnCleanup(func() { a.guard = nil })
	})

	readers.WatchAny(func() any {
		isOpen := ctrl.open.Get()
		active := tr.active.Get()
		var items *preparedItems
		placed := 0
		if isOpen || active {
			items = ctrl.items.Get()
			placed = layout.snap.Get().placedCount()
		}
		return clusterLifecycleSnap{
			open:          isOpen,
			items:         items,
			placed:        placed,
			reduced:       tr.reduced.Get(),
			avail:         a.avail.Get(),
			triggerInView: a.triggerInView.Get(),
			bounds:        normRect(a.readBounds()),
			hoverInput:    c.Preferences().Hover(),
		}
	}, func(nextRaw, _ any) {
		if ctrl.alive {
			ctrl.syncLifecycle(c, nextRaw.(clusterLifecycleSnap), tr)
		}
	})
}

func normFloat32(v float32) float32 {
	if !isFinite32(v) || v == 0 {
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
	a := &ctrl.anchor
	avail := next.avail
	disabledNow := a.disabledFrom(avail)
	if avail.Disabled && !disabledNow && a.host.Valid() {
		a.host.Repaint()
	}
	anchorLost := (!avail.InView || !next.triggerInView) && !avail.BeforeLayout
	unavailable := disabledNow || avail.Hidden || avail.IgnoreInput || anchorLost
	isOpen := next.open
	if unavailable {
		a.pressed.Set(false)
		st.focusFirst = false
		if isOpen {
			ctrl.open.Set(false)
			isOpen = false
		}
	}
	if anchorLost {
		st.lastAnchor = ui.Rect{}
	} else if validRect(next.bounds) {
		st.lastAnchor = next.bounds
	}
	if !ctrl.hoverOpen || !next.hoverInput || unavailable {
		ctrl.resetHover()
		st.hoverSuppress = false
	} else if !isOpen && ctrl.openedByHover.Peek() {
		// The host can close a hover opening without going through dismiss.
		ctrl.resetHover()
	} else if isOpen && ctrl.openedByHover.Peek() && !avail.Inactive && !st.pointerInsideCluster() {
		ctrl.syncHoverLeave()
	}
	if !isOpen {
		st.focusFirst = false
		st.keepFocus = false
		ctrl.setTriggerInert(false)
	}

	canAnimate := avail.CanAnimate() || (avail.Disabled && !disabledNow && (avail.InView || avail.BeforeLayout) && !avail.IgnoreInput && !avail.Hidden && !avail.Inactive)
	instant := next.reduced || !canAnimate
	var visibleIDs []string
	if next.items != nil {
		visibleIDs = next.items.ids[:min(next.placed, len(next.items.ids))]
	}
	opened := st.syncMotion(isOpen, visibleIDs, instant, c.Now())
	if !isOpen {
		ctrl.suppressCloseTip.Set(false)
	} else if opened {
		triggerFocused := ctrl.anchor.trigger.Valid() && ui.Untrack(ctrl.anchor.trigger.Focused)
		ctrl.suppressCloseTip.Set(st.hostHovered || (!st.focusFirst && triggerFocused))
	}
	st.stepTo(c.Now())
	active := st.motion.Active() && validRect(st.lastAnchor)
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
				// Keep the keyboard request only while the initial list
				// is pending and focus remains on the trigger or close button.
				if !ui.Untrack(a.trigger.Focused) && !(ctrl.closeBtn.Valid() && ui.Untrack(ctrl.closeBtn.Focused)) {
					st.focusFirst = false
					return
				}
				if items := ctrl.items.Peek(); items.sourceRev != 0 {
					st.focusFirst = false
					if idx := ctrl.firstSelectableIndex(items.items); idx >= 0 {
						ctrl.focusItemAt(idx, ui.FocusOptions{FocusVisible: true})
						return
					}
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
