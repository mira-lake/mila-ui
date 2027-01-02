package overlay

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

type focusIntentScope struct {
	el   ui.Element
	prev *focusIntentScope
	next *focusIntentScope
}

var (
	focusIntentMu   sync.Mutex
	focusIntentHead *focusIntentScope
)

// WithPreservePriorFocus runs fn inside a synchronous activation scope marking
// el as intentionally preserving prior keyboard focus (such as a KeepFocus
// trigger control). Nested and concurrent scopes are isolated and always
// released on return or panic.
func WithPreservePriorFocus(el ui.Element, fn func()) {
	if fn == nil {
		return
	}
	if !el.Valid() {
		fn()
		return
	}
	scope := &focusIntentScope{el: el}
	focusIntentMu.Lock()
	scope.next = focusIntentHead
	if focusIntentHead != nil {
		focusIntentHead.prev = scope
	}
	focusIntentHead = scope
	focusIntentMu.Unlock()

	defer func() {
		focusIntentMu.Lock()
		if scope.prev != nil {
			scope.prev.next = scope.next
		} else if focusIntentHead == scope {
			focusIntentHead = scope.next
		}
		if scope.next != nil {
			scope.next.prev = scope.prev
		}
		scope.prev = nil
		scope.next = nil
		scope.el = ui.Element{}
		focusIntentMu.Unlock()
	}()
	fn()
}

// PreservesPriorFocus reports whether el is currently within an active
// WithPreservePriorFocus scope.
func PreservesPriorFocus(el ui.Element) bool {
	if !el.Valid() {
		return false
	}
	focusIntentMu.Lock()
	defer focusIntentMu.Unlock()
	for s := focusIntentHead; s != nil; s = s.next {
		if s.el == el {
			return true
		}
	}
	return false
}
