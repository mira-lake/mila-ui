package inlineedit

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type interaction struct {
	owner  *State
	serial uint64
	phase  Phase
}

func (s *State) interaction() interaction { return interaction{s, s.serial, s.phase} }

type controls struct {
	*documentView
	target           interaction
	repeated, orphan bool
	field            *ui.TextInputElement
}

func (a *controls) live() bool {
	return a.target == a.state.interaction() && a.interactive() && a.visible.Peek() && !a.repeated && !a.orphan
}

func (a *controls) click(b ui.Element, fn func()) {
	var primary bool
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			primary = ev.Button == 0 && a.live()
		case ui.InputPointerUp:
			a.orphan = a.orphan || !primary
			primary = false
		}
	}).OnClick(func() {
		if a.live() {
			fn()
		}
	})
}

func ignoreCancellation(Request) {}

func (a *controls) submit(instruction string) {
	fn := a.request()
	if !a.live() || fn == nil || strings.TrimSpace(instruction) == "" {
		return
	}
	s := a.state
	s.SetInstruction(instruction)
	if !a.live() {
		return
	}
	if r, err := s.Begin(); err == nil {
		s.focusBar = a.panel.FocusWithin()
		s.cancelJob = a.cancel()
		if s.cancelJob == nil {
			s.cancelJob = ignoreCancellation
		}
		fn(r)
		if s.pending == r && !a.panel.FocusWithin() {
			s.focusBar = false
		}
	}
}

func (a *controls) stop() {
	if a.live() {
		s := a.state
		s.cancellation(a.cancel())(s.Stop())
	}
}

func (a *controls) adopt() {
	fn := a.accept()
	if fn == nil || !a.live() {
		return
	}
	if change, err := a.state.Accept(a.text()); err == nil {
		if a.panel.FocusWithin() {
			a.body.Focus()
		}
		fn(change)
	}
}

func (a *controls) dismiss(outside bool) {
	if !a.live() {
		return
	}
	s := a.state
	notify := s.cancellation(a.cancel())
	r, pending := s.Discard()
	if outside {
		// The same pointer press may already be selecting a fresh passage.
		if a.drag == a.target {
			a.drag = s.interaction()
		}
	} else if a.panel.FocusWithin() {
		a.body.Focus()
	}
	notify(r, pending)
}

func (a *controls) escape() {
	if a.target.phase == Generating {
		a.stop()
	} else {
		a.dismiss(false)
	}
}
