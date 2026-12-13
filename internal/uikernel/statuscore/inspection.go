package statuscore

// Inspection tracks the pin and transient owners of a shared status spotlight.
type Inspection struct {
	pinned                                       string
	legendHover, legendFocus, barHover, barFocus ownedStatus
	suppressFocus                                bool
}

type ownedStatus struct {
	owner uint64
	id    string
}

func (s *ownedStatus) set(owner uint64, id string) bool {
	if id == "" {
		if s.owner != owner {
			return false
		}
		changed := s.id != ""
		*s = ownedStatus{}
		return changed
	}
	next := ownedStatus{owner: owner, id: id}
	changed := next != *s
	*s = next
	return changed
}

// Active gives legend hover precedence over focus, then the pin.
func (s *Inspection) Active() string {
	if s.legendHover.id != "" {
		return s.legendHover.id
	}
	if !s.suppressFocus && s.legendFocus.id != "" {
		return s.legendFocus.id
	}
	return s.pinned
}

// Pinned returns the persistent spotlight.
func (s *Inspection) Pinned() string { return s.pinned }

// SetPinned sets or clears the persistent spotlight.
func (s *Inspection) SetPinned(id string) {
	s.pinned = id
	if id != "" {
		s.suppressFocus = false
	}
}

// TogglePin toggles an identified legend item and restores focus highlighting.
func (s *Inspection) TogglePin(id string) {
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
func (s *Inspection) Dismissible() bool {
	return s.pinned != "" || (s.legendFocus.id != "" && !s.suppressFocus)
}

// Dismiss clears the pin and suppresses highlighting of the current focus.
func (s *Inspection) Dismiss() bool {
	changed := s.Dismissible()
	s.pinned = ""
	if s.legendFocus.id != "" {
		s.suppressFocus = true
	}
	return changed
}

// Reconcile clears a pin removed from the owning legend's dictionary.
func (s *Inspection) Reconcile(has func(string) bool) {
	if s.pinned != "" && (has == nil || !has(s.pinned)) {
		s.pinned = ""
	}
}

// Highlight returns the legend spotlight, or the active segment and false.
func (s *Inspection) Highlight() (string, bool) {
	if id := s.Active(); id != "" {
		return id, true
	}
	if s.barHover.id != "" {
		return s.barHover.id, false
	}
	return s.barFocus.id, false
}

// SetBarHover records segment hover and reports whether a redraw is needed.
func (s *Inspection) SetBarHover(owner uint64, id string) bool { return s.barHover.set(owner, id) }

// SetBarFocus records segment focus and reports whether a redraw is needed.
func (s *Inspection) SetBarFocus(owner uint64, id string) bool { return s.barFocus.set(owner, id) }

// SetLegendHover records legend hover and reports whether a redraw is needed.
func (s *Inspection) SetLegendHover(owner uint64, id string) bool {
	return s.legendHover.set(owner, id)
}

// SetLegendFocus resumes the spotlight when focus leaves or changes category.
func (s *Inspection) SetLegendFocus(owner uint64, id string) bool {
	if id != "" && s.legendFocus.id != id || id == "" && s.legendFocus.owner == owner {
		s.suppressFocus = false
	}
	return s.legendFocus.set(owner, id)
}

// ReleaseOwner discards all transient signals from one unmounted control.
func (s *Inspection) ReleaseOwner(owner uint64) bool {
	if owner == 0 {
		return false
	}
	barHover := s.SetBarHover(owner, "")
	barFocus := s.SetBarFocus(owner, "")
	legendHover := s.SetLegendHover(owner, "")
	legendFocus := s.SetLegendFocus(owner, "")
	return barHover || barFocus || legendHover || legendFocus
}
