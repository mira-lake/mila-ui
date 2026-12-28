package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Only the identity is frozen. Labels of named items and callbacks stay live.
type itemTarget struct {
	id, label string
	checked   *ui.Signal[bool]
	valid     bool
}

func targetOf(it Item) itemTarget {
	t := itemTarget{id: it.ID, valid: true}
	if it.ID == "" {
		t.label = it.Label
	}
	t.checked, _ = it.Checked.(*ui.Signal[bool])
	return t
}

// commitItem is the sole write and callback path for validated leaves.
// Only inline controls need a separate native change notification.
func commitItem(id string, sig *ui.Signal[bool], inline ui.Element, onClick func(), onAction func(string)) {
	if sig != nil {
		sig.Set(!sig.Peek())
		if inline.Valid() {
			inline.SetChanged()
		}
	}
	if onClick != nil {
		onClick()
	}
	if onAction != nil {
		onAction(id)
	}
}

type rowPress struct {
	menu     *overflowMenu
	disabled ui.Reader[bool]
	suppress *ui.Signal[bool]
	branch   bool
}

// Independent holds feed one synchronous native click. The zero target
// marks a canceled hold and cannot be redirected to a new binding.
type activation struct {
	pointer, space, enter itemTarget
	pending               *itemTarget
}

// The SDK calls OnClick synchronously after a release or Enter. A
// canceled release must also occupy this slot, even without a down.
func (s *activation) prepare(c *ui.Context, t itemTarget) {
	s.pending = &t
	c.Post(func() {
		if s.pending == &t {
			s.pending = nil
		}
	})
}

func (s *activation) key(c *ui.Context, ev ui.InputEvent, snapshot func() itemTarget) {
	switch ev.Kind {
	case ui.InputKeyDown:
		if ev.Mods != 0 {
			return
		}
		switch ev.Key {
		case ui.KeySpace:
			if !ev.Repeat {
				s.space = snapshot()
			}
		case ui.KeyEnter:
			if !ev.Repeat {
				s.enter = snapshot()
			}
			s.prepare(c, s.enter)
		}
	case ui.InputKeyUp:
		switch ev.Key {
		case ui.KeySpace:
			s.prepare(c, s.space)
			s.space = itemTarget{}
		case ui.KeyEnter:
			s.enter = itemTarget{}
		}
	}
}

func bindItemClick(c *ui.Context, elem ui.Element, readItem func() Item, onAction func(string), available func() bool, pressed *ui.Signal[bool], toggle bool, row *rowPress) {
	var state activation
	var captured, awaitingRelease bool
	snapshot := func() itemTarget { return targetOf(readers.UntrackValue(readItem)) }
	stopPointer := func() {
		state.pointer = itemTarget{}
		if row != nil && row.menu.activePress == pressed {
			row.menu.activePress = nil
		}
		pressed.Set(false)
	}
	cancel := func() {
		stopPointer()
		state.space, state.enter = itemTarget{}, itemTarget{}
		if state.pending != nil {
			*state.pending = itemTarget{}
		}
	}
	ui.OnCleanup(func() {
		if row != nil && row.menu.activePress == pressed {
			row.menu.activePress = nil
		}
		state = activation{}
	})
	if toggle {
		readers.WatchChange(func() any {
			sig, _ := readItem().Checked.(*ui.Signal[bool])
			return sig
		}, cancel)
	}
	// Start tracking before the first event. A parent OnKey can redirect
	// Enter even after the original element has handled its capture.
	ui.Untrack(c.KeysDown)
	elem.OnFocus(func(in bool) {
		if !in {
			cancel()
		}
	})
	mount.ObserveInput(elem, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				state.pending = nil
				captured, awaitingRelease = true, true
				state.pointer = snapshot()
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				awaitingRelease = false
			}
		case ui.InputKeyDown, ui.InputKeyUp:
			state.key(c, ev, snapshot)
		}
	})
	if row != nil {
		ui.Watch(row.disabled.Get, func(dis, _ bool) {
			if dis {
				cancel()
			}
		})
	} else {
		mount.ObservePress(elem, func(down bool) {
			if !down && awaitingRelease {
				stopPointer()
			}
		})
	}
	elem.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if row != nil && row.menu.activePress != nil {
				row.menu.activePress.Set(false)
				row.menu.activePress = nil
			}
			// Focus callbacks may already have invalidated the captured down.
			if !captured {
				state.pointer = snapshot()
			}
			captured = false
			if ev.Button != 0 || !state.pointer.valid || !available() || state.pointer != snapshot() {
				stopPointer()
				return
			}
			if row != nil {
				row.menu.activePress = pressed
				elem.Focus(ui.FocusOptions{PreventScroll: true})
			}
			pressed.Set(state.pointer.valid)
		case ui.PointerCancel:
			captured, awaitingRelease = false, false
			stopPointer()
		case ui.PointerRelease:
			if ev.Button == 0 {
				lost := row != nil && row.menu.activePress != pressed
				if awaitingRelease || lost || !state.pointer.valid || !available() || state.pointer != snapshot() {
					state.pointer = itemTarget{}
					if row != nil {
						row.suppress.Set(true)
						c.Post(func() {
							if elem.Valid() {
								row.suppress.Set(false)
							}
						})
					}
				}
				state.prepare(c, state.pointer)
			}
			captured, awaitingRelease = false, false
			stopPointer()
		}
	})
	if row != nil && row.branch {
		return
	}
	elem.OnClick(func() {
		t := state.pending
		state.pending = nil
		if t == nil {
			// A redirected Enter may skip both the input observer and OnKey.
			// Read held keys here, after the window finished notifying observers.
			if c.KeyDown(ui.KeyEnter) {
				return
			}
			// Assistive activation and drag selection have no held target.
			now := snapshot()
			t = &now
		}
		if !t.valid || !elem.Valid() || !available() {
			return
		}
		it := readers.UntrackValue(readItem)
		if *t != targetOf(it) || toggle != (t.checked != nil) {
			return
		}
		_, ok := toolbarcore.CanDispatchOverflowItem(false, itemMeta(it).Unavailable(), len(it.Children) > 0, toggle)
		if !ok {
			return
		}
		var inline ui.Element
		if row == nil {
			inline = elem
		}
		commitItem(it.ID, t.checked, inline, it.OnClick, onAction)
	})
}
