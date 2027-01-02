package mount

import "github.com/egoist/mygo/ui"

type activeTrigger struct {
	context *ui.Context
	element ui.Element
}

// MyGo dispatches UI event handlers on a single window execution flow, so a
// value-typed synchronous stack top avoids heap allocation and locking.
var currentTrigger activeTrigger

// WithActiveTrigger scopes el as the active activation trigger for the
// synchronous execution of fn within the current window, restoring any
// previous trigger on return.
func WithActiveTrigger(el ui.Element, fn func()) {
	if fn == nil {
		return
	}
	var next activeTrigger
	if el.Valid() {
		if c := CurrentOrNil(); c != nil {
			next = activeTrigger{context: c, element: el}
		}
	}
	prev := currentTrigger
	currentTrigger = next
	defer func() { currentTrigger = prev }()
	fn()
}

// ActiveTrigger returns the live trigger element for the active synchronous
// activation in the current window, or the zero ui.Element outside one.
func ActiveTrigger() ui.Element {
	if currentTrigger.context != nil && currentTrigger.context == CurrentOrNil() && currentTrigger.element.Valid() {
		return currentTrigger.element
	}
	return ui.Element{}
}
