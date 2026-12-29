package mount

import "github.com/egoist/mygo/ui"

// HandoffOnRemoval returns focus only when the source owned it at removal.
// Bind the destination in its own scope and Watch each disappearing control
// in the scope that removes it.
type HandoffOnRemoval struct {
	// Target is the current default destination.
	Target ui.Element
	// Candidates resolves dynamic destinations after replacements mount.
	// Return nil when the owner is no longer available.
	Candidates func() []ui.Element
}

// Bind sets the default destination. Bind each activatable candidate once,
// so a press inherited from another control cannot activate it on repeat.
func (h *HandoffOnRemoval) Bind(target ui.Element) {
	h.Target = target
	ui.OnCleanup(func() {
		if h.Target == target {
			h.Target = ui.Element{}
		}
	})
	var enter, space bool
	target.OnFocus(func(on bool) {
		enter, space = on, on
	})
	target.OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyEnter:
			enter = enter && k.Repeat
			return enter
		case ui.KeySpace:
			space = space && k.Repeat
			return space
		}
		return false
	})
}

// Watch tracks the focus while the source still exists. Its element can
// already be invalid when the branch cleanup runs.
func (h *HandoffOnRemoval) Watch(source ui.Element) {
	focused := ui.Untrack(source.Focused)
	source.OnFocus(func(on bool) { focused = on })
	h.onRemoval(&focused)
}

// WatchWithin tracks a branch whose focusable children are private.
func (h *HandoffOnRemoval) WatchWithin(branch ui.Element) {
	var focused bool
	ui.Watch(branch.FocusWithin, func(on, _ bool) { focused = on })
	h.onRemoval(&focused)
}

func (h *HandoffOnRemoval) onRemoval(focused *bool) {
	c := ui.Current()
	active, hidden := c.WindowActive(), c.WindowHidden()
	occupied := func() bool {
		return !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)
	}
	ui.OnCleanup(func() {
		if !*focused || !active.Peek() || hidden.Peek() {
			return
		}
		c.Post(func() {
			if occupied() {
				return
			}
			if h.Candidates == nil {
				h.Target.Focus()
				return
			}
			for _, target := range h.Candidates() {
				// Resolving candidates and focusing one can both redirect focus.
				if occupied() {
					return
				}
				target.Focus()
			}
		})
	})
}
