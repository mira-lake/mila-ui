package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// FocusAnchor keeps a position for Tab after a control disappears without
// giving the surrounding container its own ring, pointer target or Tab stop.
func FocusAnchor(slot ui.Element) ui.Element {
	return slot.TabStop(false).FocusRing(false).HitTest(paintutil.NoHit)
}

// HandoffOnRemoval returns focus only when the source owned it at removal.
// Bind the destination in its own scope and Watch each disappearing control
// in the scope that removes it.
type HandoffOnRemoval struct {
	// Target takes focus during cleanup and must stay mounted throughout
	// the update that removes the source.
	Target        ui.Element
	PreventScroll bool
	// Candidates resolves dynamic destinations after replacements mount.
	// Return nil when the owner is no longer available.
	Candidates func() []ui.Element
}

// Bind sets the default destination for its mounted lifetime.
func (h *HandoffOnRemoval) Bind(target ui.Element) {
	h.Target = target
	ui.OnCleanup(func() {
		if h.Target == target {
			h.Target = ui.Element{}
		}
	})
	IgnoreInheritedRepeat(target)
}

// IgnoreInheritedRepeat blocks activation repeats until this target has
// received a fresh press of the same key.
func IgnoreInheritedRepeat(target ui.Element) {
	var enter, space bool
	target.OnFocus(func(on bool) { enter, space = on, on })
	target.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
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

type focusWithinReader struct {
	el      ui.Element
	focused *bool
}

func (r focusWithinReader) Get() bool {
	v := r.el.FocusWithin()
	*r.focused = v
	return v
}

func (r focusWithinReader) Peek() bool {
	return ui.Untrack(r.el.FocusWithin)
}

// WatchWithin requires a private wrapper with an unused OnFocusLeave slot.
func (h *HandoffOnRemoval) WatchWithin(branch ui.Element) {
	if !branch.Valid() {
		return
	}
	focused := ui.Untrack(branch.FocusWithin)
	// A selector pre-effect runs ahead of Show/Dynamic teardown in the same
	// flush, capturing same-batch Focus() before the branch elements retire.
	ui.NewSelector(focusWithinReader{el: branch, focused: &focused})
	// A parent can remove the branch before its effect sees a host blur.
	branch.OnFocusLeave(func() { focused = false })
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
		// A mounted destination can take focus now, before a host blur or
		// a request to focus an entering element that is still held back.
		if h.Candidates == nil {
			if !occupied() {
				h.Target.Focus(ui.FocusOptions{PreventScroll: h.PreventScroll})
			}
			return
		}
		c.Post(func() {
			if occupied() {
				return
			}
			for _, target := range h.Candidates() {
				// Resolving candidates and focusing one can both redirect focus.
				if occupied() {
					return
				}
				target.Focus(ui.FocusOptions{PreventScroll: h.PreventScroll})
			}
		})
	})
}

// RepeatEnter leaves Space available for typing or scrolling.
func RepeatEnter(k ui.KeyEvent) bool {
	return k.Repeat && k.Mods == 0 && k.Key == ui.KeyEnter
}

// RepeatActivation consumes held keys on one-shot buttons whose action
// can change without a focus change. Leave repeating navigation alone.
func RepeatActivation(k ui.KeyEvent) bool {
	return k.Repeat && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace)
}
