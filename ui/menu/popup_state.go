package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type menuTreeFocus struct {
	rootPanel ui.Element
	layers    []ui.Element
}

func (t *menuTreeFocus) track(el ui.Element) {
	if t == nil || !el.Valid() {
		return
	}
	t.layers = append(t.layers, el)
	ui.OnCleanup(func() {
		for i, cur := range t.layers {
			if cur == el {
				t.layers = append(t.layers[:i], t.layers[i+1:]...)
				return
			}
		}
	})
}

func (t *menuTreeFocus) prepareRootClose() {
	if t == nil || !t.rootPanel.Valid() || ui.Untrack(t.rootPanel.FocusWithin) {
		return
	}
	for _, layer := range t.layers {
		if layer.Valid() && ui.Untrack(layer.FocusWithin) {
			t.rootPanel.Focus(ui.FocusOptions{PreventScroll: true})
			return
		}
	}
}

// popupState distinguishes external open requests from native dismissals.
// Dropdowns may own a hover session and context menus track keyboard entry.
type popupState struct {
	open, popup                    *ui.Signal[bool]
	hover                          *menuHoverState
	beforeClose                    func()
	alive, desired, closedByAction bool
}

func newPopupState(open *ui.Signal[bool], hover *menuHoverState) *popupState {
	return &popupState{open: open, popup: ui.NewSignal(false).OwnedWrite(), hover: hover, alive: true}
}

func (s *popupState) setBeforeClose(fn func()) {
	if s != nil {
		s.beforeClose = fn
	}
}

func (s *popupState) prepareClose() {
	if s.beforeClose != nil {
		s.beforeClose()
	}
}

// Publish the native close before calling into the host. A synchronous
// open request can then be distinguished from the previous open state.
func (s *popupState) actionClose() {
	s.closedByAction = true
	s.open.Set(false)
}

func (s *popupState) set(v bool) {
	s.closedByAction = false
	s.desired = v
	if s.popup.Peek() != v {
		if !v {
			s.prepareClose()
		}
		s.popup.Set(v)
	}
}

// The anchor watcher closes the native popup itself on discard.
func (s *popupState) discard() {
	if !s.alive {
		return
	}
	if s.popup.Peek() {
		s.prepareClose()
	}
	s.desired = false
	s.closedByAction = false
	s.hover.reset()
	if s.open.Peek() {
		s.open.Set(false)
	}
}

func (s *popupState) retire() {
	if s.alive {
		s.discard()
		s.set(false)
	}
}

func (s *popupState) close() {
	s.alive = false
	if s.open.Peek() {
		s.open.Set(false)
	}
	if s.popup.Peek() {
		s.prepareClose()
		s.popup.Set(false)
	}
}

func (s *popupState) watch(unavailMemo ui.Reader[bool], byKey *ui.Signal[bool], anchorAvail func() bool, onDismiss func()) {
	// An unavailable anchor cancels even a pending external request.
	readers.WatchInt(func() int {
		bits := 0
		if s.open.Get() {
			bits |= 1
		}
		if unavailMemo.Get() {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		if !s.alive {
			return
		}
		if next&2 != 0 {
			s.hover.reset()
			if s.open.Peek() {
				s.open.Set(false)
			}
			s.set(false)
			return
		}
		s.set(next&1 != 0)
	})

	// Only native transitions can produce a dismissal callback.
	ui.Watch(s.popup.Get, func(cur, prev bool) {
		// A synchronous reopen must preserve keyboard placement.
		wasKey := byKey != nil && byKey.Peek()
		if byKey != nil && !cur {
			byKey.Set(false)
		}
		if !s.alive || cur == s.desired {
			return
		}
		if cur && !prev {
			if !anchorAvail() {
				s.set(false)
				return
			}
			s.desired = true
			if !s.open.Peek() {
				s.open.Set(true)
			}
			return
		}
		if prev && !cur {
			s.desired = false
			wasAction := s.closedByAction
			s.closedByAction = false
			s.hover.clearSession()
			if !wasAction && s.open.Peek() {
				s.open.Set(false)
			}
			if !wasAction && onDismiss != nil && anchorAvail() {
				onDismiss()
			}
			// Reconcile if OnDismiss or OnAction synchronously reopened the menu.
			if s.open.Peek() && anchorAvail() {
				if byKey != nil {
					byKey.Set(wasKey)
				}
				s.set(true)
			}
		}
	})
}
