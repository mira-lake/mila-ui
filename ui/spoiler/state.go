package spoiler

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// State holds one original value's visibility in one window. Its zero value is
// concealed and safe to use directly or via NewState. Keep it with the original
// record and key the control when sibling order can change. Changing the
// supplied text conceals it again; changing records with identical text
// requires Reset or a separate State. State is used only on the UI thread.
type State struct {
	revealed *ui.Signal[bool]
	value    string
	seen     bool
	resetGen uint64
}

// NewState returns a concealed State ready for reactive observation.
func NewState() *State {
	return &State{revealed: ui.NewSignal(false)}
}

func (s *State) signal() *ui.Signal[bool] {
	if s.revealed == nil {
		s.revealed = ui.NewSignal(false)
	}
	return s.revealed
}

// Revealed reports whether the original value is currently disclosed and
// subscribes the caller when read inside a reactive binding, memo, or effect.
// A nil State always returns false.
func (s *State) Revealed() bool {
	if s == nil {
		return false
	}
	return s.signal().Get()
}

// PeekRevealed reports whether the original value is currently disclosed
// without creating a reactive subscription. A nil State always returns false.
func (s *State) PeekRevealed() bool {
	if s == nil || s.revealed == nil {
		return false
	}
	return s.revealed.Peek()
}

// SetRevealed updates the disclosure state. A nil State is a safe no-op.
func (s *State) SetRevealed(v bool) {
	if s == nil {
		return
	}
	s.signal().Set(v)
}

// Reset conceals the value immediately and releases the last observed text
// while keeping existing reactive subscribers attached. Call it when the host
// switches accounts or leaves a detail view.
func (s *State) Reset() {
	if s == nil {
		return
	}
	s.value = ""
	s.seen = false
	s.resetGen++
	if s.revealed != nil {
		s.revealed.Set(false)
	}
}

type activation struct {
	point          ui.Point
	pointer, stale bool
}

// presentation belongs to one mounted Text instance. The caller retains State
// visibility across remounts while each mount owns fresh input and motion.
type presentation struct {
	epoch          time.Time
	origin         activation
	release        activation
	pointer        ui.Point
	pointerOver    bool
	eyeHovered     bool
	pressHeld      bool
	stalePress     bool
	pressResetGen  uint64
	lastResetGen   uint64
	clickTriggered bool
	shown          bool
	paintDisabled  bool
	rtl            bool
}

func (p *presentation) hovered() bool {
	return p.pointerOver || p.eyeHovered
}
