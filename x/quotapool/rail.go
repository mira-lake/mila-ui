package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

const hoverRefreshDelay = 140 * time.Millisecond

type rail struct {
	footer                        ui.Element
	focusNext                     bool
	c                             *ui.Context
	o                             RailOptions
	root                          ui.Element
	host                          *host
	state                         *RailState
	data                          ui.Reader[*railSnapshot]
	hasCard                       ui.Reader[bool]
	selected                      *ui.Selector[string]
	shown                         *ui.Signal[metercore.RailSource]
	still                         ui.Reader[bool]
	overRail, overCard, focusCard *ui.Signal[bool]
	hovered, focused, pressing    *railItem
	dwell                         *overlay.HoverDwell
	leave                         *overlay.LeaveGrace
	cancelRefresh                 func()
	pendingItem                   *railItem
	pendingAccount                string
	alive, queued, exiting        bool
}

type railItem struct {
	id          string
	rail        *rail
	key         metercore.RailSource
	pool        ui.Reader[Pool]
	face, panel ui.Element
	keyboard    *selection
	visible     ui.Reader[bool]
	pressed     *ui.Signal[bool]
	auxiliary   bool
}

// Rail builds a scrollable strip of quota indicators with an anchored detail
// card. Give vertical rails a bounded height, horizontal rails a bounded width.
// A nil state uses a private viewport and selection for the mount lifetime.
func Rail[V ui.ListValue[Pool]](state *RailState, pools V, o RailOptions) ui.Element {
	return mountRail(state, readers.SplitList[Pool](pools), o)
}

func mountRail(state *RailState, pools readers.List[Pool], o RailOptions) ui.Element {
	c := ui.Current()
	data := railSource(pools)
	st := state
	if st == nil {
		st = &RailState{}
	}

	w := metercore.PositiveOr(o.Width, DefaultRailWidth)
	sizeAttr := s.Of(s.Width(w), s.Height(s.Fill))
	if o.Horizontal {
		sizeAttr = s.Of(s.Width(s.Fill), s.Height(w))
	}
	label := i18n.Live(c, "quotaPoolRailLabel")
	if o.Label != nil {
		label = func() string {
			if l := o.Label(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "quotaPoolRailLabel", nil)
		}
	}

	root := ui.Box().Style(s.NoShrink(true), s.MinWidth(0), s.MinHeight(0), sizeAttr).Role(ui.RoleGroup).Label(label)
	h := observeHost(root)

	root.Children(func() {
		body := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
		r := &rail{
			c: c, root: body, host: h, state: st, data: data, o: o, alive: true,
			overRail: ui.NewSignal(false), overCard: ui.NewSignal(false).OwnedWrite(), focusCard: ui.NewSignal(false).OwnedWrite(),
			dwell: overlay.NewHoverDwell(), leave: overlay.NewLeaveGrace(),
			shown: ui.NewSignal(metercore.RailSource{}).OwnedWrite(),
		}
		// Closing the previous host must not freeze a new mount.
		mountedAt := st.peek().resetAt
		r.still = ui.NewMemo(func() bool {
			sel := st.current()
			a := h.gate.Get()
			return sel.resetAt != 0 && sel.resetAt != mountedAt || h.reduced.Get() || a.Inactive || a.Hidden || a.Disabled
		})
		r.hasCard = ui.NewMemo(func() bool { return r.cardPresent() })
		r.selected = ui.NewSelector(ui.NewMemo(func() string { return railRowKey(st.current().key).String() }))
		body.OnHover(r.overRail.Set)
		mount.ObserveInput(body, func(ev ui.InputEvent) { r.observePress(ev) })
		body.OnPressOutside(func() { r.cancelPress() })
		body.Children(func() { r.strip() })
		r.watch()
		mount.Bind(st, func(s *RailState) { s.Reset() })
		ui.OnCleanup(func() {
			r.alive = false
			r.resetTimers()
			r.root = ui.Element{}
			r.hovered = nil
			r.focused = nil
			r.pressing = nil
		})
	})
	return root
}

func (r *rail) cardPresent() bool {
	return r.shown.Get().Present || r.state.OpenID() != ""
}

func (r *rail) action() cardAction {
	return cardAction{generation: r.state.peek().generation}
}

func (r *rail) available() bool {
	return r.alive && !r.host.disabledNow() && !r.host.gate.Peek().Hidden
}

func (r *rail) canHover() bool {
	return r.available() && !r.host.gate.Peek().Inactive && ui.Untrack(func() bool { return r.c.Preferences().AnyHover() })
}

func (r *rail) watch() {
	preview := r.o.OpenOnHover
	hasRefresh := r.o.OnRefresh != nil

	type railWatchSnap struct {
		snap  *railSnapshot
		sel   *selection
		flags uint8
	}
	var (
		prevInit  bool
		prevGen   uint64
		prevFlags uint8
	)

	readers.WatchAny(func() any {
		var flags uint8
		a := r.host.gate.Get()
		if a.Disabled || a.Hidden {
			flags |= 1 << 0
		}
		if !a.Inactive {
			flags |= 1 << 1
		}
		if r.c.Preferences().AnyHover() {
			flags |= 1 << 2
		}
		if r.still.Get() {
			flags |= 1 << 3
		}
		return railWatchSnap{
			snap:  r.data.Get(),
			sel:   r.state.current(),
			flags: flags,
		}
	}, func(nextRaw, _ any) {
		if !r.alive {
			return
		}
		next := nextRaw.(railWatchSnap)
		snap, inSel, flags := next.snap, next.sel, next.flags
		disabled := flags&(1<<0) != 0
		active := flags&(1<<1) != 0
		hover := flags&(1<<2) != 0
		still := flags&(1<<3) != 0

		prevActive := prevFlags&(1<<1) != 0
		prevHover := prevFlags&(1<<2) != 0
		genChanged := inSel.generation != prevGen

		cur := *inSel
		core := &r.state.core
		res := core.ReconcileOpen(&cur.id, &cur.pinned, snap.rows, preview, disabled)
		cur.key = core.OpenKey
		if res.ResetTimers || !hover || genChanged {
			r.resetTimers()
			if genChanged && r.hovered != nil {
				core.SuppressHover = r.hovered.key
			}
		}
		if !hasRefresh {
			r.stopRefresh()
		} else if !active {
			r.dwell.Reset()
			r.pauseRefresh()
			core.PendingRefresh.WaitingForLayout = false
		}
		if disabled || still || res.Retired || cur.key.Present || genChanged {
			r.exiting = false
		}
		if !r.exiting {
			r.show(cur.key)
		}
		if cur != *inSel {
			updated := cur
			r.state.selection.Set(&updated)
		}
		if res.OpenChanged {
			r.notify(cur)
		}
		if !prevInit || active != prevActive || hover != prevHover {
			r.queueHover()
		}
		prevInit = true
		prevGen = inSel.generation
		prevFlags = flags
		if active && !prevActive && r.pendingItem != nil {
			// Let the queued hover handoff and any alias update settle before refreshing.
			pending := r.pendingItem
			r.c.Post(func() {
				if !r.alive || r.pendingItem != pending || !r.canHover() {
					return
				}
				if r.hovered != nil && r.hovered != pending {
					r.stopRefresh()
					return
				}

				pending.stepRefresh()
			})
		}
	})

	// A new selection gets a full grace period even when both previews
	// are eligible for automatic dismissal.
	readers.WatchSnapshot(func() *selection {
		cur := r.state.current()
		if !cur.key.Present || r.host.gate.Get().Inactive || !r.c.Preferences().AnyHover() ||
			!r.state.core.ShouldAutoClose(cur.id, cur.pinned, r.data.Get().row(cur.key),
				r.overRail.Get(), r.overCard.Get(), r.focusCard.Get(), r.anchorFocused()) {
			return nil
		}
		return cur
	}, func(cur, _ *selection) {
		r.leave.Reset()
		if cur == nil {
			return
		}
		r.leave.Start(overlay.HoverPanelCloseDelay, func() {
			if r.state.peek() == cur && r.canHover() && r.state.core.ShouldAutoClose(cur.id, cur.pinned, r.data.Peek().row(cur.key),
				r.overRail.Peek(), r.overCard.Peek(), r.focusCard.Peek(), ui.Untrack(func() bool { return r.anchorFocused() })) {
				r.dismiss(true)
			}
		})
	})
}

// Capture footer focus before changing the selection unmounts the old panel.
func (r *rail) show(key metercore.RailSource) {
	if key == r.shown.Peek() {
		return
	}
	r.focusNext = key.Present && r.footer.Valid() && ui.Untrack(r.footer.FocusWithin)
	r.footer = ui.Element{}
	r.shown.Set(key)
}

func (r *rail) anchorFocused() bool {
	return r.root.Valid() && r.root.FocusWithin() && r.focused != nil && r.focused.face.Valid() && r.focused.face.FocusVisible()
}

func (r *rail) notify(cur selection) {
	if r.o.OnOpenChange != nil {
		r.o.OnOpenChange(cur.id, cur.pinned)
	}
}

func (r *rail) resetTimers() {
	r.dwell.Reset()
	r.stopRefresh()
}

func (r *rail) pauseRefresh() {
	if r.cancelRefresh != nil {
		r.cancelRefresh()
		r.cancelRefresh = nil
	}
}

func (r *rail) stopRefresh() {
	r.pauseRefresh()
	r.pendingItem = nil
	r.pendingAccount = ""
	r.state.core.PendingRefresh = metercore.RailRefresh{}
}

func (r *rail) dismiss(fade bool) {
	cur := *r.state.peek()
	if !cur.key.Present {
		return
	}
	r.resetTimers()
	r.exiting = fade && !r.still.Peek() && r.available()
	// Let the selection watcher hand off footer focus after the host
	// has had a chance to reopen this pool or select another one.
	r.state.core.CommitOpen(&cur.id, &cur.pinned, nil, false, false)
	cur.key = metercore.RailSource{}
	r.state.selection.Set(&cur)
	r.notify(cur)
}

func (item *railItem) available() bool {
	r := item.rail
	if !r.available() || !item.face.Valid() || !item.visible.Peek() {
		return false
	}
	row := r.data.Peek().row(item.key)
	return row != nil && !row.Disabled
}

func (item *railItem) owns() bool {
	return item.available() && item.rail.state.peek().key == item.key
}

func (item *railItem) selectPool(pinned, browsing, delay bool) {
	if !item.available() {
		return
	}
	r := item.rail
	sn := r.data.Peek()
	row := sn.row(item.key)
	st := r.state
	cur := *st.peek()
	pending := st.core.PendingRefresh.Key == item.key
	r.resetTimers()
	result := st.core.CommitOpen(&cur.id, &cur.pinned, row, pinned, browsing)
	cur.key = row.Key
	cur.resetAt = 0
	r.exiting = false
	next := cur
	st.selection.Set(&next)
	if result.OpenChanged {
		r.notify(cur)
	}
	if (!result.Switched && !pending) || r.o.OnRefresh == nil {
		return
	}
	p := sn.pools[row.Index]
	if result.OpenChanged && r.o.OnOpenChange != nil {
		// Allow the host's visibility and disabled bindings to settle first.
		r.c.Post(func() { item.refreshSelection(&next, p, delay) })
		return
	}
	item.refreshSelection(&next, p, delay)
}

func (item *railItem) refreshSelection(next *selection, p Pool, delay bool) {
	r := item.rail
	st := r.state
	if st.peek() != next || !item.owns() {
		return
	}
	// Preserve the clicked readings, but never refresh a different account.
	current := item.pool.Peek()
	if p.Refreshing || current.Refreshing || current.Account != p.Account {
		return
	}
	if delay {
		r.pendingItem = item
		r.pendingAccount = p.Account
		st.core.PendingRefresh = metercore.RailRefresh{Key: item.key, At: r.c.Now().Add(hoverRefreshDelay)}
		item.stepRefresh()
	} else {
		r.o.OnRefresh(clonePool(p))
	}
}

func (item *railItem) refresh() {
	if !item.owns() {
		return
	}
	r := item.rail
	r.stopRefresh()
	if p := item.pool.Peek(); r.o.OnRefresh != nil && !p.Refreshing {
		r.o.OnRefresh(clonePool(p))
	}
}

func (item *railItem) stepRefresh() {
	r := item.rail
	if !item.owns() || item.pool.Peek().Account != r.pendingAccount {
		r.stopRefresh()
		return
	}
	if !r.canHover() {
		return
	}
	st := r.state
	action, wait := st.core.StepPendingRefresh(st.peek().id, r.c.Now(), r.o.OnRefresh != nil)
	switch action {
	case metercore.RefreshActionWait:
		r.pauseRefresh()
		r.cancelRefresh = r.c.After(wait, func() {
			r.cancelRefresh = nil
			if r.alive && st.core.PendingRefresh.Key == item.key {
				item.stepRefresh()
			}
		})
	case metercore.RefreshActionFire:
		item.refresh()
	}
}

// Another button can steal capture without sending a cancel to the
// original trigger. End its pressed pose and suppress the incidental hover.
func (r *rail) cancelPress() {
	if r.pressing != nil {
		r.pressing.pressed.Set(false)
		r.pressing = nil
	}
}

func (r *rail) observePress(ev ui.InputEvent) {
	if ev.Kind != ui.InputPointerDown {
		return
	}
	r.dwell.Reset()
	r.cancelPress()
}

func (item *railItem) bind(face ui.Element, visible ui.Reader[bool], pressed *ui.Signal[bool]) {
	r := item.rail
	item.face, item.visible, item.pressed = face, visible, pressed
	face.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			item.auxiliary = ev.Button != 0
		} else if ev.Kind == ui.PointerCancel || ev.Kind == ui.PointerRelease && r.hovered != item {
			r.c.Post(func() {
				if r.hovered != item {
					item.auxiliary = false
				}
			})
		}
	})
	mount.ObservePress(face, func(down bool) {
		pressed.Set(down)
		if down {
			r.pressing = item
		} else if r.pressing == item {
			r.pressing = nil
		}
	})
	face.HasPopup(ui.PopupDialog).Expanded(func() bool { return r.selected.Is(item.id) })
	face.OnFocus(func(in bool) {
		if in {
			r.focused = item
		} else if r.focused == item {
			r.focused = nil
		}
	})
	bindAction(face, func() cardAction { return r.action() }, func() bool { return item.available() }, func(pointer bool) {
		cur := r.state.peek()
		if cur.key == item.key && cur.pinned {
			r.state.core.SuppressHover = item.key
			r.dismiss(true)
			return
		}
		keyboard := !pointer && face.Valid() && ui.Untrack(face.FocusVisible)
		item.selectPool(true, pointer, false)
		if keyboard && item.owns() && r.state.peek().generation == cur.generation {
			if item.panel.Valid() {
				item.panel.Focus(ui.FocusOptions{PreventScroll: true})
			} else {
				item.keyboard = r.state.peek()
			}
		}
	})
	ui.OnCleanup(func() {
		if r.pendingItem == item {
			r.stopRefresh()
		}
		if r.hovered == item {
			r.hovered = nil
			r.dwell.Reset()
		}
		if r.focused == item {
			r.focused = nil
		}
		if r.pressing == item {
			r.pressing = nil
		}
		item.face = ui.Element{}
	})
	ui.Show(func() bool { return r.shown.Get() == item.key }, func() { item.popover() })
}

func (item *railItem) hover(in bool) {
	r := item.rail
	if in {
		r.hovered = item
	} else if r.hovered == item {
		r.hovered = nil
		item.auxiliary = false
	}
	r.queueHover()
}

// Coalesce the move and press of one click before applying hover handoff.
func (r *rail) queueHover() {
	if r.queued || !r.alive {
		return
	}
	r.queued = true
	r.c.Post(func() {
		r.queued = false
		if !r.alive {
			return
		}
		item := r.hovered
		core := &r.state.core
		var row *metercore.ResolvedRailPool
		if item != nil {
			row = r.data.Peek().row(item.key)
		}
		core.ClearStaleHoverSuppression(row)
		if item == nil || item.auxiliary || !item.available() || !r.canHover() || r.pressing != nil || r.overCard.Peek() || r.focusCard.Peek() || item.key == core.SuppressHover || item.key == core.OpenKey {
			r.dwell.Reset()
			return
		}
		cur := r.state.peek()
		if cur.key.Present {
			item.selectPool(cur.pinned, true, true)
		} else if r.o.OpenOnHover {
			if core.HoverCandidate != item.key {
				r.dwell.Reset()
				core.HoverCandidate = item.key
			}
			r.dwell.StartOn(item.face, overlay.HoverDelay(overlay.HoverOpenDelay, overlay.HoverOpenFloor), func() {
				if r.hovered == item && r.canHover() && !item.pressed.Peek() && r.o.OpenOnHover && !r.state.peek().key.Present {
					item.selectPool(false, false, false)
				}
			})
		}
	})
}
