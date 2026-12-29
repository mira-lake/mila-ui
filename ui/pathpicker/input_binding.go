package pathpicker

import "github.com/egoist/mygo/ui"

func (s *State) forgetJump() {
	if h := s.mounted; h != nil {
		h.undoText, h.undoBase, h.undoJump = "", "", ""
	}
}

func (s *State) resetSelection() {
	s.activeRowPath, s.activeRowKey, s.lastHoverPath = "", "", ""
	s.activeListing = nil
	s.activeRowManual, s.scrollToActive = false, false
	s.pendingReturnPath, s.pendingReturnDir = "", ""
}

// Mark the host's value as already processed, so an external separator
// is displayed literally and never interpreted as a drill-down gesture.
func (s *State) readInput(value string) {
	if s.hasSyncedValue && value == s.externalValue {
		return
	}
	s.forgetJump()
	s.resetSelection()
	s.hasSyncedValue = true
	s.externalValue = value
	s.inputText = value
	s.lastInputText = value
	s.pendingSelSet = false
}

// A directory loader may replace value while resolving an edit.
func (s *State) publishEdit(value *ui.Signal[string], changed func(string)) {
	if value.Peek() == s.externalValue && s.inputText != value.Peek() {
		s.publishInput(value, changed)
	}
}

func (s *State) publishInput(value *ui.Signal[string], changed func(string)) {
	value.Set(s.inputText)
	s.externalValue = s.inputText
	if changed != nil {
		changed(s.inputText)
	}
}
