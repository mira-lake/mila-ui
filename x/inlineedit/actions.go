package inlineedit

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type interaction struct {
	owner  *State
	serial uint64
	phase  Phase
}

func (s *State) interaction() interaction { return interaction{s, s.serial, s.phase} }

func (s *State) interactionKey() uint64 {
	return (s.serial << 4) | uint64(s.phase&0xf)
}

type controls struct {
	*documentView
	target           interaction
	repeated, orphan bool
	field            *ui.TextInputElement
}

func (a *controls) live() bool {
	return a.target == a.state.interaction() && a.interactive(true) && !a.repeated && !a.orphan
}

func (a *controls) click(b ui.Element, fn func()) {
	mount.BindGuardedClick(b, func() bool { return a.live() }, fn)
}

func ignoreCancellation(Request) {}

func (a *controls) submit(instruction string) {
	fn := a.OnRequest
	if !a.live() || fn == nil || strings.TrimSpace(instruction) == "" {
		return
	}
	s := a.state
	s.SetInstruction(instruction)
	if !a.live() {
		return
	}
	if r, err := s.Begin(); err == nil {
		s.focusBar = a.panel.Valid() && a.panel.FocusWithin()
		s.cancelJob = a.OnCancel
		if s.cancelJob == nil {
			s.cancelJob = ignoreCancellation
		}
		fn(r)
		a.checkFocus(r.ID)
	}
}

// A host callback may move focus or start another interaction synchronously.
func (a *controls) checkFocus(serial uint64) {
	if a.state.serial == serial && a.panel.Valid() && !a.panel.FocusWithin() {
		a.state.focusBar = false
	}
}

func (a *controls) stop() {
	if a.live() {
		s := a.state
		notify := s.cancellation(a.OnCancel)
		r, pending := s.Stop()
		serial := s.serial
		notify(r, pending)
		a.checkFocus(serial)
	}
}

func (a *controls) adopt() {
	fn := a.OnAccept
	if fn == nil || !a.live() {
		return
	}
	if change, err := a.state.Accept(a.text()); err == nil {
		if a.panel.Valid() && a.panel.FocusWithin() && a.body.Valid() {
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
	notify := s.cancellation(a.OnCancel)
	r, pending := s.Discard()
	if outside {
		// The same pointer press may already be selecting a fresh passage.
		if a.drag == a.target {
			a.drag = s.interaction()
		}
	} else if a.panel.Valid() && a.panel.FocusWithin() && a.body.Valid() {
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
