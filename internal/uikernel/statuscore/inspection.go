package statuscore

// Inspection tracks the pin and transient owners of a shared status spotlight.
type Inspection[ID ~string] struct {
	pinned                                       ID
	legendHover, legendFocus, barHover, barFocus ownedStatus[ID]
	suppressFocus                                bool
}

type ownedStatus[ID ~string] struct {
	owner uint64
	id    ID
}

func (s *ownedStatus[ID]) set(owner uint64, id ID) bool {
	if id == "" {
		if s.owner != owner {
			return false
		}
		changed := s.id != ""
		*s = ownedStatus[ID]{}
		return changed
	}
	next := ownedStatus[ID]{owner: owner, id: id}
	changed := next != *s
	*s = next
	return changed
}

// Active gives legend hover precedence over focus, then the pin.
func (s *Inspection[ID]) Active() ID {
	if s.legendHover.id != "" {
		return s.legendHover.id
	}
	if !s.suppressFocus && s.legendFocus.id != "" {
		return s.legendFocus.id
	}
	return s.pinned
}

// Pinned returns the persistent spotlight.
func (s *Inspection[ID]) Pinned() ID { return s.pinned }

// SetPinned sets or clears the persistent spotlight.
func (s *Inspection[ID]) SetPinned(id ID) {
	s.pinned = id
	if id != "" {
		s.suppressFocus = false
	}
}

// TogglePin toggles an identified legend item and restores focus highlighting.
func (s *Inspection[ID]) TogglePin(id ID) {
	if id == "" {
		return
	}
	s.suppressFocus = false
	if s.pinned == id {
		s.pinned = ""
	} else {
		s.pinned = id
	}
}

// Dismissible reports whether Escape can dismiss a pin or focused spotlight.
func (s *Inspection[ID]) Dismissible() bool {
	return s.pinned != "" || (s.legendFocus.id != "" && !s.suppressFocus)
}

// Dismiss clears the pin and suppresses highlighting of the current focus.
func (s *Inspection[ID]) Dismiss() bool {
	changed := s.Dismissible()
	s.pinned = ""
	if s.legendFocus.id != "" {
		s.suppressFocus = true
	}
	return changed
}

// Reconcile clears a pin removed from the owning legend's dictionary.
func (s *Inspection[ID]) Reconcile(valid map[ID]int) {
	if _, ok := valid[s.pinned]; !ok {
		s.pinned = ""
	}
}

// Highlight returns the legend spotlight, or the active segment and false.
func (s *Inspection[ID]) Highlight() (ID, bool) {
	if id := s.Active(); id != "" {
		return id, true
	}
	if s.barHover.id != "" {
		return s.barHover.id, false
	}
	return s.barFocus.id, false
}

// SetBarHover records segment hover and reports whether a redraw is needed.
func (s *Inspection[ID]) SetBarHover(owner uint64, id ID) bool { return s.barHover.set(owner, id) }

// SetBarFocus records segment focus and reports whether a redraw is needed.
func (s *Inspection[ID]) SetBarFocus(owner uint64, id ID) bool { return s.barFocus.set(owner, id) }

// SetLegendHover records legend hover and reports whether a redraw is needed.
func (s *Inspection[ID]) SetLegendHover(owner uint64, id ID) bool {
	return s.legendHover.set(owner, id)
}

// SetLegendFocus resumes the spotlight when focus leaves or changes category.
func (s *Inspection[ID]) SetLegendFocus(owner uint64, id ID) bool {
	if id != "" && s.legendFocus.id != id || id == "" && s.legendFocus.owner == owner {
		s.suppressFocus = false
	}
	return s.legendFocus.set(owner, id)
}

// ReleaseOwner discards all transient signals from one unmounted control.
func (s *Inspection[ID]) ReleaseOwner(owner uint64) bool {
	if owner == 0 {
		return false
	}
	barHover := s.SetBarHover(owner, "")
	barFocus := s.SetBarFocus(owner, "")
	legendHover := s.SetLegendHover(owner, "")
	legendFocus := s.SetLegendFocus(owner, "")
	return barHover || barFocus || legendHover || legendFocus
}
