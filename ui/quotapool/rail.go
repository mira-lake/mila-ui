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
	"github.com/mira-lake/mila-ui/ui/motion"
)

const hoverRefreshDelay = 140 * time.Millisecond

type railOwner struct {
	state    *RailState
	revision uint64
}

type rail struct {
	c                                *ui.Context
	o                                RailOptions
	root                             ui.Element
	host                             *host
	state                            *RailState
	owner                            ui.Reader[*railOwner]
	data                             ui.Reader[*railSnapshot]
	selected                         *ui.Selector[string]
	shown                            *ui.Signal[metercore.RailSource]
	still                            ui.Reader[bool]
	disabled, horizontal, preview    func() bool
	onChange                         func() func(string, bool)
	onRefresh                        func() func(Pool)
	overRail, overCard, focusCard    *ui.Signal[bool]
	hovered, focused, pressing       *railItem
	dwell                            *overlay.HoverDwell
	leave                            *overlay.LeaveGrace
	cancelRefresh                    func()
	alive, queued, keyboard, exiting bool
}

type railItem struct {
	id        string
	rail      *rail
	key       metercore.RailSource
	pool      ui.Reader[Pool]
	face      ui.Element
	visible   ui.Reader[bool]
	pressed   *ui.Signal[bool]
	auxiliary bool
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
	readState := readers.Live(state, o.StateFunc)
	fallback := &RailState{}
	// A direct source can change away and back before the event flushes.
	// Invalidate its outstanding presses without rebuilding a retained owner.
	var revision uint64
	owner := ui.NewMemoFunc(func() *railOwner {
		st := readState()
		if st == nil {
			st = fallback
		}
		revision++
		return &railOwner{st, revision}
	}, nil)
	horizontal := readers.Live(o.Horizontal, o.HorizontalFunc)
	width := readers.Live(o.Width, o.WidthFunc)
	label := readers.Live(o.Label, o.LabelFunc)
	root := ui.Box().Style(s.NoShrink(true), s.MinWidth(0), s.MinHeight(0), s.Dynamic(func() s.Attr {
		w := metercore.PositiveOr(width(), DefaultRailWidth)
		if horizontal() {
			return s.Of(s.Width(s.Fill), s.Height(w))
		}
		return s.Of(s.Width(w), s.Height(s.Fill))
	})).Role(ui.RoleGroup).Label(func() string {
		if l := label(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "quotaPoolRailLabel", nil)
	})
	h := observeHost(root)
	disabled := readers.Live(o.Disabled, o.DisabledFunc)
	root.AccessDisabled(disabled)
	red := motion.Reduced(readers.Live(o.ReduceMotion, o.ReduceMotionFunc))
	root.Children(func() {
		ui.DynamicOn(func() *RailState { return owner.Get().state }, func(st *RailState) {
			inner := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Disabled(disabled)
			r := &rail{
				c: c, root: inner, host: h, state: st, owner: owner, data: data, o: o, alive: true,
				disabled: disabled, horizontal: horizontal, preview: readers.Live(o.OpenOnHover, o.OpenOnHoverFunc),
				onChange: readers.Live(o.OnOpenChange, o.OnOpenChangeFunc), onRefresh: readers.Live(o.OnRefresh, o.OnRefreshFunc),
				overRail: ui.NewSignal(false), overCard: ui.NewSignal(false).OwnedWrite(), focusCard: ui.NewSignal(false).OwnedWrite(),
				dwell: overlay.NewHoverDwell(), leave: overlay.NewLeaveGrace(),
				shown: ui.NewSignal(metercore.RailSource{}).OwnedWrite(),
			}
			// Closing the previous host must not freeze a new mount.
			mountedAt := st.value().Peek().generation
			r.still = ui.NewMemo(func() bool {
				sel := st.value().Get()
				return sel.closed && sel.generation != mountedAt || red.Get() || !r.c.WindowActive().Get() || r.c.WindowHidden().Get() || h.Get() || disabled()
			})
			r.selected = ui.NewSelector(ui.NewMemo(func() string { return railRowKey(st.value().Get().key).String() }))
			inner.OnHover(r.overRail.Set).ObserveInput(r.observePress).OnPressOutside(r.cancelPress)
			inner.Children(r.strip)
			r.watch()
			ui.OnCleanup(func() {
				r.alive = false
				r.resetTimers()
				st.Close()
			})
		})
	})
	return root
}

func (r *rail) action() cardAction {
	return cardAction{owner: *r.owner.Peek(), generation: r.state.value().Peek().generation}
}

func (r *rail) available() bool {
	return r.alive && r.owner.Peek().state == r.state && !r.host.IsDisabledSync() && !ui.Untrack(r.disabled) && !r.c.WindowHidden().Peek()
}

func (r *rail) canHover() bool {
	return r.available() && r.c.WindowActive().Peek() && ui.Untrack(func() bool { return r.c.Preferences().AnyHover() })
}

func (r *rail) watch() {
	type input struct {
		snap                                             *railSnapshot
		sel                                              selection
		disabled, preview, active, hover, refresh, still bool
	}
	readers.WatchSnapshot(func() input {
		return input{r.data.Get(), r.state.value().Get(),
			r.disabled() || r.host.Get() || r.c.WindowHidden().Get(),
			r.preview(), r.c.WindowActive().Get(), r.c.Preferences().AnyHover(), r.onRefresh() != nil, r.still.Get()}
	}, func(in, prev input) {
		if !r.alive {
			return
		}
		cur := in.sel
		core := &r.state.core
		res := core.ReconcileOpen(&cur.id, &cur.pinned, in.snap.rows, in.preview, in.disabled)
		cur.key = core.OpenKey
		if res.ResetTimers || !in.active || !in.hover || in.sel.generation != prev.sel.generation {
			r.resetTimers()
			if in.sel.generation != prev.sel.generation && r.hovered != nil {
				core.SuppressHover = r.hovered.key
			}
		}
		if !in.refresh {
			r.stopRefresh()
		}
		if in.disabled || in.still || res.Retired || cur.key.Present || in.sel.generation != prev.sel.generation {
			r.exiting = false
		}
		if !r.exiting {
			r.shown.Set(cur.key)
		}
		if cur != in.sel {
			r.state.selection.Set(cur)
		}
		if res.OpenChanged {
			r.notify(cur)
		}
		if in.preview != prev.preview || in.active != prev.active || in.hover != prev.hover {
			r.queueHover()
		}
	})
	ui.Watch(func() bool {
		cur := r.state.value().Get()
		if !cur.key.Present || !r.c.WindowActive().Get() || !r.c.Preferences().AnyHover() {
			return false
		}
		return r.state.core.ShouldAutoClose(cur.id, cur.pinned, r.data.Get().row(cur.key), r.overRail.Get(), r.overCard.Get(), r.focusCard.Get(), r.root.FocusWithin() && r.focused != nil && r.focused.face.FocusVisible())
	}, func(closeSoon, _ bool) {
		if !closeSoon {
			r.leave.Reset()
			return
		}
		r.leave.Start(overlay.HoverPanelCloseDelay, func() {
			if r.canHover() && !r.overRail.Peek() && !r.overCard.Peek() && !r.focusCard.Peek() {
				r.dismiss(true)
			}
		})
	})
}

func (r *rail) refreshAction() (fn func(Pool)) {
	readers.Untrack(func() { fn = r.onRefresh() })
	return fn
}

func (r *rail) notify(cur selection) {
	var fn func(string, bool)
	readers.Untrack(func() { fn = r.onChange() })
	if fn != nil {
		fn(cur.id, cur.pinned)
	}
}

func (r *rail) resetTimers() {
	r.dwell.Reset()
	r.leave.Reset()
	r.stopRefresh()
}

func (r *rail) stopRefresh() {
	if r.cancelRefresh != nil {
		r.cancelRefresh()
		r.cancelRefresh = nil
	}
	r.state.core.PendingRefresh = metercore.RailRefresh{}
}

func (r *rail) dismiss(fade bool) {
	cur := r.state.selection.Peek()
	if !cur.key.Present {
		return
	}
	r.resetTimers()
	r.exiting = fade && !r.still.Peek() && r.available()
	if !r.exiting {
		r.shown.Set(metercore.RailSource{})
	}
	r.state.core.CommitOpen(&cur.id, &cur.pinned, nil, false, false)
	cur.key = metercore.RailSource{}
	r.state.selection.Set(cur)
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
	return item.available() && item.rail.state.selection.Peek().key == item.key
}

func (item *railItem) selectPool(pinned, browsing, delay bool) {
	if !item.available() {
		return
	}
	r := item.rail
	sn := r.data.Peek()
	row := sn.row(item.key)
	st := r.state
	cur := st.selection.Peek()
	pending := st.core.PendingRefresh.Key == item.key
	r.resetTimers()
	result := st.core.CommitOpen(&cur.id, &cur.pinned, row, pinned, browsing)
	cur.key = row.Key
	cur.closed = false
	r.exiting = false
	st.selection.Set(cur)
	if result.OpenChanged {
		r.notify(cur)
	}
	if (!result.Switched && !pending) || !r.alive || st.selection.Peek() != cur || !r.available() {
		return
	}
	if delay {
		if r.refreshAction() != nil {
			st.core.PendingRefresh = metercore.RailRefresh{Key: item.key, At: r.c.Now().Add(hoverRefreshDelay)}
			item.stepRefresh()
		}
	} else if fn := r.refreshAction(); fn != nil {
		fn(clonePool(sn.pools[row.Index]))
	}
}

func (item *railItem) refresh() {
	if !item.owns() {
		return
	}
	r := item.rail
	r.stopRefresh()
	if fn := r.refreshAction(); fn != nil {
		fn(clonePool(item.pool.Peek()))
	}
}

func (item *railItem) stepRefresh() {
	r := item.rail
	if !item.owns() || !r.canHover() {
		return
	}
	st := r.state
	action, wait := st.core.StepPendingRefresh(st.selection.Peek().id, r.c.Now(), r.refreshAction() != nil)
	switch action {
	case metercore.RefreshActionWait:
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

func (item *railItem) bind(face ui.Element, pressed *ui.Signal[bool]) {
	r := item.rail
	item.face, item.pressed = face, pressed
	item.visible = face.InView(ui.InViewOptions{})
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
	bindAction(face, r.host.HostProbe, r.action, item.available, func(pointer bool) {
		cur := r.state.selection.Peek()
		if cur.key == item.key && cur.pinned {
			r.state.core.SuppressHover = item.key
			r.dismiss(true)
			return
		}
		r.keyboard = !pointer && ui.Untrack(face.FocusVisible)
		item.selectPool(true, pointer, false)
	})
	ui.OnCleanup(func() {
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
	})
	ui.Show(func() bool { return r.shown.Get() == item.key }, item.popover)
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
		cur := r.state.selection.Peek()
		if cur.key.Present {
			item.selectPool(cur.pinned, true, true)
		} else if ui.Untrack(r.preview) {
			if core.HoverCandidate != item.key {
				r.dwell.Reset()
				core.HoverCandidate = item.key
			}
			r.dwell.StartOn(item.face, overlay.HoverDelay(overlay.HoverOpenDelay, overlay.HoverOpenFloor), func() {
				if r.hovered == item && r.canHover() && !item.pressed.Peek() && ui.Untrack(r.preview) && !r.state.selection.Peek().key.Present {
					item.selectPool(false, false, false)
				}
			})
		}
	})
}
