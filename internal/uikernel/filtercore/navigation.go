package filtercore

// NavAction identifies a keyboard navigation command inside the click menu.
type NavAction uint8

const (
	// NavNone reconciles the active row without moving it.
	NavNone NavAction = iota
	// NavDown advances the active cursor to the next enabled row (wrapping).
	NavDown
	// NavUp retreats the active cursor to the previous enabled row (wrapping).
	NavUp
	// NavHome moves the active cursor to the first enabled row.
	NavHome
	// NavEnd moves the active cursor to the last enabled row.
	NavEnd
	// NavForward enters the active field when on the field stage.
	NavForward
	// NavBackward returns to the field list when on a value stage.
	NavBackward
	// NavDismiss closes the menu and restores focus to the Add trigger.
	NavDismiss
)

// NavOutcome describes the caller follow-up after HandleMenuNav.
type NavOutcome uint8

const (
	// NavContinue indicates the click menu remains open on the current stage.
	NavContinue NavOutcome = iota
	// NavChooseField asks the caller to activate the current field index after
	// verifying anchor availability.
	NavChooseField
	// NavReturnEarly indicates the menu transitioned stages or dismissed and
	// should return before painting rows for the superseded stage.
	NavReturnEarly
)

func firstEnabled(rows []Row) int {
	for i, r := range rows {
		if !r.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabled(rows []Row) int {
	for i := len(rows) - 1; i >= 0; i-- {
		if !rows[i].Disabled {
			return i
		}
	}
	return -1
}

// IndexByEnabledID returns the index of the first enabled row matching id, or
// -1 if absent or disabled.
func IndexByEnabledID(rows []Row, id string) int {
	for i, r := range rows {
		if r.ID == id && !r.Disabled {
			return i
		}
	}
	return -1
}

// ReconcileActive snaps *active to the first enabled row whenever *active is
// out of bounds or points to a disabled row.
func ReconcileActive(rows []Row, active *int) {
	if active == nil {
		return
	}
	if *active < 0 || *active >= len(rows) || rows[*active].Disabled {
		*active = firstEnabled(rows)
	}
}

func moveActive(rows []Row, active *int, direction int) {
	if active == nil {
		return
	}
	if len(rows) == 0 {
		*active = -1
		return
	}
	if *active < 0 || *active >= len(rows) {
		if direction < 0 {
			*active = lastEnabled(rows)
		} else {
			*active = firstEnabled(rows)
		}
		return
	}
	step := 1
	if direction < 0 {
		step = -1
	}
	for range len(rows) {
		*active = (*active + step + len(rows)) % len(rows)
		if !rows[*active].Disabled {
			return
		}
	}
	*active = -1
}

// HandleMenuNav runs the click-menu keyboard state machine for action against
// rows, preserving out-of-range arrow seeding after rows shrink.
func (s *State) HandleMenuNav(rows []Row, action NavAction) NavOutcome {
	active := s.ActiveIndexPtr()
	// Defer reconciliation on Up/Down when the cursor fell past the end of a
	// shrunken row list so Down seeds at the first enabled row and Up at the last.
	if (action != NavDown && action != NavUp) || (*active >= 0 && *active < len(rows)) {
		ReconcileActive(rows, active)
	}
	switch action {
	case NavDown:
		moveActive(rows, active, 1)
		s.Keyboard = true
		return NavContinue
	case NavUp:
		moveActive(rows, active, -1)
		s.Keyboard = true
		return NavContinue
	case NavHome:
		*active = firstEnabled(rows)
		s.Keyboard = true
		return NavContinue
	case NavEnd:
		*active = lastEnabled(rows)
		s.Keyboard = true
		return NavContinue
	case NavForward:
		if s.Field == "" {
			return NavChooseField
		}
		return NavReturnEarly
	case NavBackward:
		if s.Field != "" {
			s.Back()
		}
		return NavReturnEarly
	case NavDismiss:
		s.DismissToAdd()
		return NavReturnEarly
	default:
		return NavContinue
	}
}
