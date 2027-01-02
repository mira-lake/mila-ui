package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// desired distinguishes session writes from native transitions.
type actionAnchor struct {
	escape         mount.EscapePress
	drag           *overlay.MenuDrag
	open           *ui.Signal[bool]
	byKey          *ui.Signal[bool]
	desired        bool
	mounted        bool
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
	if !open && a.byKey != nil && a.byKey.Peek() {
		a.byKey.Set(false)
	}
	if a.open.Peek() != open {
		a.open.Set(open)
	}
}

// Keep the host scope while open, but retire the old popup and its input
// even if a close and synchronous reopen leave Show seeing the same true.
func (a *actionAnchor) showPopup(st *ActionMenuState, intent func() *ui.Signal[bool], onClosed func(), mount func()) {
	ui.Show(a.open, func() {
		a.mounted = true
		ui.OnCleanup(func() {
			a.mounted = false
			if onClosed != nil {
				onClosed()
			}
		})
		// The host can close and reopen in one batch without changing a.open.
		readers.WatchFunc(func() bool { return a.open.Get() && intent().Get() }, func(open, prev bool) {
			// A second true in this scope is a new session that ReconcileOpen
			// could not distinguish from the previous one.
			if open && prev {
				st.core.Close(nil, nil)
				st.bump()
			}
			if open {
				ui.OnCleanup(func() { a.drag.Cancel() })
				mount()
			}
		}, nil)
	})
}

func (a *actionAnchor) watchNative(
	sess *actionSession,
	current func() bool,
	intent func() *ui.Signal[bool],
	onDismiss func(),
) {
	ui.Watch(a.open.Get, func(open, prev bool) {
		if !current() || open == a.desired || open == prev {
			return
		}
		if open && !a.available() {
			a.set(false)
			return
		}
		wasAction := a.closedByAction
		wasKey := a.byKey != nil && a.byKey.Peek()
		a.set(open)
		// An action already published its close before invoking the host.
		if wasAction {
			if wasKey && intent().Peek() && a.available() {
				a.byKey.Set(true)
			}
			sess.syncIntent()
			return
		}
		if intent().Peek() != open {
			intent().Set(open)
		}
		sess.syncIntent()
		if open {
			return
		}
		if onDismiss != nil && a.available() {
			onDismiss()
			sess.afterCallback()
		}
		// The callback can reopen synchronously.
		if current() && intent().Peek() && a.available() {
			if wasKey && a.byKey != nil {
				a.byKey.Set(true)
			}
			sess.syncIntent()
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

func (sess *actionSession) mountButton(popup *actionPopup, onDismiss func()) ui.Element {
	a := &actionAnchor{open: ui.NewSignal(false).OwnedWrite()}
	sess.button = a
	m := ui.MenuBase(a.open)
	trigger := m.Trigger.OnKey(func(k ui.KeyEvent) bool { return a.escape.Handle(k) || mount.RepeatActivation(k) })
	a.drag = overlay.BindMenuDrag(trigger, true)
	sess.buttonFocus = func() {
		if trigger.Valid() {
			trigger.Focus()
		}
	}
	host := observeMenuTarget(trigger, true)
	dir := mount.WatchDirection(ui.Current(), trigger)
	a.unavailable = ui.NewMemo(func() bool {
		return sess.unavailable() || host.disabled()
	})
	a.available = func() bool {
		return sess.current() && trigger.Valid() && !sess.disabledNow() && !sess.hidden.Peek() && !host.disabledSync()
	}
	a.retire = func() {
		if !sess.current() {
			return
		}
		if sess.st.Open.Peek() {
			sess.st.Open.Set(false)
		}
		a.set(false)
		sess.syncIntent()
	}

	ui.OnCleanup(func() {
		trigger = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})

	buttonface.StyleButton(trigger, buttonface.Style{Size: buttonface.Small, Variant: buttonface.Quiet}, buttonface.StyleOpts{
		Tokens:       host.tokens,
		ApplySize:    true,
		TabStop:      prop.True,
		ForcePressed: a.open,
	})
	if sess.disabled != nil {
		trigger.Style(s.Dynamic(func() s.Attr {
			if !prop.ReadBool(sess.disabled) {
				return s.Attr{}
			}
			tok := host.tokens.Get()
			return s.Of(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault), s.Hover(), s.Pressed())
		}))
	}
	bindPropLabel(trigger, popup.label)
	trigger.Tooltip(func() string { return popup.label() })
	trigger.Children(func() { ui.Text("⋯") })
	if sess.disabled != nil {
		mount.BindLockout(trigger, sess.disabled, nil, prop.True, ui.KeyDown, ui.KeyUp)
	}

	// Publish Open before the popup reads the list for keyboard focus.
	intent := func() *ui.Signal[bool] { return sess.boundOpen }
	a.watchNative(sess, func() bool { return sess.current() }, intent, onDismiss)
	a.showPopup(sess.st, intent, sess.finishPendingContext, func() {
		watchActionPlacement(trigger, ui.Current().Size(), dir, popup.maxHeight, popup.estimate(host.tokens), func(pl ui.Placement, placement *actionPlacement) {
			popup.mount(m, a, dir, pl, placement, false)
		})
		a.watchTarget(trigger)
	})
	return trigger
}

func (sess *actionSession) mountContext(target ui.Element, popup *actionPopup, reconcile, onDismiss func()) {
	gen := &actionAnchor{
		open:  ui.NewSignal(false).OwnedWrite(),
		byKey: ui.NewSignal(false).OwnedWrite(),
	}
	alive := true
	current := func() bool { return sess.current() && alive }
	host := observeMenuTarget(target, true)
	dir := mount.WatchDirection(ui.Current(), target)
	gen.unavailable = ui.NewMemo(func() bool {
		return !alive || !target.Valid() || sess.unavailable() || host.disabled() ||
			(sess.button != nil && sess.button.unavailable.Get())
	})
	gen.available = func() bool {
		return current() && target.Valid() && !sess.disabledNow() && !sess.hidden.Peek() && !host.disabledSync() &&
			(sess.button == nil || sess.button.available())
	}
	ui.OnCleanup(func() {
		alive = false
		gen.set(false)
		sess.context = nil
		target = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})
	gen.retire = func() {
		if !current() {
			return
		}
		gen.set(false)
		if sess.st.ContextOpen.Peek() {
			sess.st.ContextOpen.Set(false)
		}
		sess.syncIntent()
	}

	// Publish ContextOpen before the popup reads lazily supplied actions.
	intent := func() *ui.Signal[bool] { return sess.boundContext }
	gen.watchNative(sess, current, intent, onDismiss)
	catcher, ok := tryMountDisposableCatcher(target, gen.unavailable)
	if !ok {
		return
	}
	sess.context = gen
	pointer := ui.ContextMenuBase(catcher, gen.open)
	gen.drag = overlay.BindMenuDrag(catcher, false)
	// A right click can follow a synchronous reopen from OnDismiss. The
	// menu is then already open, but its source has changed.
	catcher.OnMenuPress(func(ui.Point) { gen.byKey.Set(false) })
	gen.showPopup(sess.st, intent, sess.finishPendingButton, func() {
		ui.Watch(gen.byKey.Get, func(keyboard, _ bool) {
			parts := pointer
			if keyboard {
				parts = keyboardContextMenu(target, catcher, gen.open, dir, gen.retire)
				if parts == nil {
					return
				}
			}
			popup.mountContext(parts, catcher, gen, dir, host.tokens, keyboard)
		})
	})
	bindContextKeys(target, gen.available, gen.open, gen.byKey, &gen.escape)
	ui.Show(gen.open, func() { gen.watchTarget(target) })
	ui.Watch(gen.unavailable.Get, func(_, _ bool) {
		if current() {
			reconcile()
		}
	})
}
