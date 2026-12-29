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
	branch   *ui.MenuParts
	target   *menuTarget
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
	leaf := row == nil || row.branch == nil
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
	var spaceHeld bool
	elem.OnFocus(func(in bool) {
		if !in {
			spaceHeld = false
			cancel()
		}
	})
	// Native selection runs before OnClick. A later input can reopen the
	// branch before the posted cleanup of the rejected release runs.
	var click func()
	var suspended bool
	var generation uint64
	restore := func() {
		if suspended && elem.Valid() {
			suspended = false
			elem.OnClick(click)
		}
	}
	suspend := func() {
		suspended = true
		generation++
		gen := generation
		closeBranch := !leaf && len(row.target.panels) == 0
		elem.OnClick(nil)
		c.Post(func() {
			if !suspended || generation != gen || !elem.Valid() {
				return
			}
			// Hover can open a branch after the release handler returns.
			if closeBranch {
				row.branch.Close()
			}
			restore()
		})
	}
	elem.OnKey(func(k ui.KeyEvent) bool {
		restore()
		if row != nil && k.Mods == 0 && k.Key == ui.KeySpace && !k.Repeat {
			spaceHeld = true
		}
		if !k.Repeat || k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyEnter:
			return !leaf || !state.enter.valid || state.enter != snapshot()
		case ui.KeySpace:
			return !leaf || !state.space.valid || state.space != snapshot()
		}
		return false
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
				if leaf && row != nil && row.menu.activePress == nil && row.menu.drag.Reject() {
					suspend()
				}
				awaitingRelease = false
			}
		case ui.InputKeyDown, ui.InputKeyUp:
			if !leaf {
				return
			}
			if row != nil && ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace {
				// Only a hold that survived focus changes can click on release.
				held := spaceHeld
				spaceHeld = false
				if !held || !state.space.valid || state.space != snapshot() {
					state.space = itemTarget{}
					if held {
						suspend()
					}
					return
				}
			}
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
			restore()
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
						suspend()
					}
				}
				if leaf {
					state.prepare(c, state.pointer)
				}
			}
			captured, awaitingRelease = false, false
			stopPointer()
		}
	})
	if !leaf {
		click = func() {}
		return
	}
	click = func() {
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
	}
	elem.OnClick(click)
}
