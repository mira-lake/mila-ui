package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
)

// desired distinguishes session writes from native transitions. Each
// context target gets a fresh signal and its own dismissal guard.
type actionAnchor struct {
	open           *ui.Signal[bool]
	desired        bool
	closedByAction bool
	unavailable    ui.Reader[bool]
	available      func() bool
	retire         func()
}

func (a *actionAnchor) set(open bool) {
	a.desired = open
	// A session write can settle an item close before watchNative runs.
	// Its dismissal suppression belongs only to that transition.
	a.closedByAction = false
	if a.open.Peek() != open {
		a.open.Set(open)
	}
}

// Keep the host scope while open, but retire the old popup and its input
// even if a close and synchronous reopen leave Show seeing the same true.
func (a *actionAnchor) showPopup(mount func()) {
	ui.Show(a.open, func() {
		ui.WatchFunc(a.open.Get, func(open, _ bool) {
			if open {
				mount()
			}
		}, nil)
	})
}

func (a *actionAnchor) watchNative(
	s *actionSession,
	current func() bool,
	signal func(*ActionMenuState) *ui.Signal[bool],
	onDismiss func(),
) {
	ui.Watch(a.open.Get, func(open, prev bool) {
		if !current() || open == a.desired || open == prev {
			return
		}
		st := s.peekState()
		if open && (st == nil || !a.available()) {
			a.set(false)
			return
		}
		wasAction := a.closedByAction
		a.set(open)
		if st != nil {
			if op := signal(st); op.Peek() != open {
				op.Set(open)
			}
		}
		s.syncIntent()
		if open {
			return
		}
		if !wasAction && onDismiss != nil && a.available() {
			onDismiss()
		}
		// The callback can rebind the owner and reopen synchronously.
		if st := s.peekState(); st != nil && signal(st).Peek() && a.available() {
			s.syncIntent()
		}
	})
}

func (a *actionAnchor) watchTarget(target ui.Element) {
	overlay.WatchAnchorWith(target, overlay.WatchAnchorOptions{
		Open:     a.open,
		Disabled: a.unavailable,
		Discard:  a.retire,
	})
}

type actionButton struct {
	actionAnchor
	show  ui.Reader[bool]
	focus func()
}

func (b *actionButton) shown() bool {
	return b != nil && ui.Untrack(b.show.Get)
}

func (s *actionSession) mountButton(popup *actionPopup, show ui.Reader[bool], dynamic bool) ui.Element {
	s.button = &actionButton{show: show}
	a := &s.button.actionAnchor
	a.open = ui.NewSignal(false).OwnedWrite()
	m := ui.MenuBase(a.open)
	trigger := m.Trigger
	if dynamic {
		trigger.Hidden(func() bool {
			return s.readState() == nil || !s.button.show.Get()
		})
	}
	s.button.focus = func() {
		if trigger.Valid() {
			trigger.Focus()
		}
	}
	probe := attachHostProbe(trigger, true, nil)
	dir := mount.WatchDirection(ui.Current(), trigger)
	a.unavailable = ui.NewMemo(func() bool {
		return s.unavailable() || probe.Disabled().Get()
	})
	a.available = func() bool {
		return s.alive && trigger.Valid() && s.button.shown() && !probe.SyncDisabled() && !ui.Untrack(a.unavailable.Get)
	}
	a.retire = func() {
		if !s.alive {
			return
		}
		if st := s.peekState(); st != nil && st.Open.Peek() {
			st.Open.Set(false)
		}
		a.set(false)
		s.syncIntent()
	}

	button.StyleButton(trigger, button.Style{
		Size:             button.Small,
		Variant:          button.Quiet,
		DisabledFunc:     s.disabled,
		ReduceMotionFunc: popup.reduced.Get,
	})
	bindLabelOpt(trigger, popup.label, popup.dynamicLabel)
	styleBlackMenuTrigger(trigger, probe.Tokens(), func() button.Variant { return button.Quiet }, a.open, a.unavailable)
	trigger.Children(func() { ui.Text("⋯") })

	a.showPopup(func() {
		watchActionPlacement(trigger, ui.Current().Size(), dir, popup.maxHeight, popup.estimate(), func(pl ui.Placement, placement *actionPlacement) {
			popup.mount(m, a, dir, pl, placement)
		})
		a.watchTarget(trigger)
	})
	return trigger
}

// A dynamic replacement mounts the new target before disposing the old one.
// Keep all native input, direction and cleanup tied to this target alone.
func (s *actionSession) mountContext(target ui.Element, popup *actionPopup, reconcile, onDismiss func()) {
	if !target.Valid() {
		s.context = nil
		return
	}
	gen := &actionAnchor{open: ui.NewSignal(false).OwnedWrite()}
	alive := true
	current := func() bool { return s.alive && alive && s.context == gen }
	probe := attachHostProbe(target, true, nil)
	dir := mount.WatchDirection(ui.Current(), target)
	gen.unavailable = ui.NewMemo(func() bool {
		return !s.alive || !alive || !target.Valid() || s.unavailable() || probe.Disabled().Get()
	})
	gen.available = func() bool {
		return current() && target.Valid() && !probe.SyncDisabled() && !ui.Untrack(gen.unavailable.Get)
	}
	s.context = gen
	ui.OnCleanup(func() {
		alive = false
		gen.set(false)
		if s.context == gen {
			s.context = nil
		}
	})
	gen.retire = func() {
		if !s.alive || !alive {
			return
		}
		gen.set(false)
		if s.context == gen {
			if st := s.peekState(); st != nil && st.ContextOpen.Peek() {
				st.ContextOpen.Set(false)
			}
			s.syncIntent()
		}
	}

	// Publish ContextOpen before the popup reads lazily supplied actions.
	gen.watchNative(s, current, func(st *ActionMenuState) *ui.Signal[bool] { return st.ContextOpen }, onDismiss)
	if catcher, ok := tryMountDisposableCatcher(target, gen.unavailable); ok {
		m := ui.ContextMenuBase(catcher, gen.open)
		gen.showPopup(func() {
			popup.mountContext(m, gen, dir)
		})
		canKeyOpen := ui.NewMemo(func() bool {
			return alive && target.Valid() && target.FocusWithin() && !gen.unavailable.Get()
		})
		ui.Show(canKeyOpen, func() {
			openByKey := func() {
				if gen.available() && !gen.open.Peek() {
					gen.open.Set(true)
				}
			}
			ui.Shortcut(0, ui.KeyContextMenu, openByKey)
			ui.Shortcut(ui.Shift, ui.KeyF10, openByKey)
		})
	}
	ui.Show(gen.open, func() { gen.watchTarget(target) })
	ui.Watch(gen.unavailable.Get, func(_, _ bool) {
		if current() {
			reconcile()
		}
	})
}
