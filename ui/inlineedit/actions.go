package inlineedit

import "github.com/egoist/mygo/ui"

type interaction struct {
	owner  *State
	serial uint64
	phase  Phase
}

func (s *State) interaction() interaction { return interaction{s, s.serial, s.phase} }

type barCommand uint8

const (
	requestRewrite barCommand = iota + 1
	stopRewrite
	acceptProposal
	editInstruction
	dismiss
	dismissOutside
)

type barAction struct {
	target      interaction
	command     barCommand
	instruction string
	fromField   bool
}

// Commands run on the next build with the host's latest Text and callbacks.
// A press belongs to the selection, attempt and phase that displayed it.
type barActions struct {
	target   interaction
	pending  *barAction
	repeated bool
}

func (a barActions) queue(command barCommand, instruction string) bool {
	if !a.repeated && a.target == a.target.owner.interaction() && a.pending.command == 0 {
		*a.pending = barAction{target: a.target, command: command, instruction: instruction}
		return true
	}
	return false
}

func (a barActions) click(command barCommand) func() {
	return func() { a.queue(command, "") }
}

func (a barActions) submit(instruction string) { a.queue(requestRewrite, instruction) }

func (a barActions) escape() {
	if a.target.phase == Generating {
		a.queue(stopRewrite, "")
	} else {
		a.queue(dismiss, "")
	}
}

func (action barAction) apply(c *ui.Context, s *State, o Options) {
	moveFocus := !action.fromField || s.bar.FocusWithin(c)
	switch action.command {
	case requestRewrite:
		if o.OnRequest == nil {
			return
		}
		s.Instruction = action.instruction
		if r, err := s.Begin(); err == nil {
			s.focusBar = moveFocus
			s.cancelJob = o.OnCancel
			if s.cancelJob == nil {
				s.cancelJob = ignoreCancellation
			}
			o.OnRequest(r)
		}
	case stopRewrite:
		s.cancellation(o.OnCancel)(s.Stop())
	case acceptProposal:
		if o.OnAccept != nil {
			if change, err := s.Accept(o.Text); err == nil {
				if moveFocus {
					s.body.Focus(c)
				}
				o.OnAccept(change)
			}
		}
	case editInstruction:
		s.EditInstruction()
	case dismiss, dismissOutside:
		notify := s.cancellation(o.OnCancel)
		pressSource, capture := s.pressSource, s.capture
		r, pending := s.Discard()
		if action.command == dismissOutside {
			// A press in the prose can dismiss the old popup and start a
			// new native selection in the same gesture.
			s.pressSource, s.capture = pressSource, capture
		} else if moveFocus {
			s.body.Focus(c)
		}
		notify(r, pending)
	}
}
