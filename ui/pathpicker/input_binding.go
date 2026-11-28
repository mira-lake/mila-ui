package pathpicker

// Mark the host's value as already processed, so an external separator
// is displayed literally and never interpreted as a drill-down gesture.
func (s *State) readInput(value string) {
	if s.hasSyncedValue && value == s.externalValue {
		return
	}
	s.hasSyncedValue = true
	s.externalValue = value
	s.inputText = value
	s.lastInputText = value
	s.pendingSelSet = false
}

// A directory loader may replace value while resolving an edit.
func (s *State) publishEdit(value *string, changed func(string)) {
	if *value == s.externalValue && s.inputText != *value {
		s.publishInput(value, changed)
	}
}

func (s *State) publishInput(value *string, changed func(string)) {
	*value = s.inputText
	s.externalValue = s.inputText
	if changed != nil {
		changed(s.inputText)
	}
}
