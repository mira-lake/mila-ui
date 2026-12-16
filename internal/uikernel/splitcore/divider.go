package splitcore

// DividerGeometry describes the resolved coordinates, clamp limits, and sign
// direction of a native splitter divider inside its rail.
type DividerGeometry struct {
	Shown      float32
	MaxShown   float32
	Sign       float32
	LineX      float32
	HandleLeft float32
	Grip       float32
	Reset      float32
}

// ComputeDividerGeometry computes divider coordinates, RTL sign inversion, and
// sanitized clamp/reset metrics in rail-local coordinates.
func ComputeDividerGeometry(saved float32, hasSaved bool, reset, minPane, room, grip float32, rtl bool) DividerGeometry {
	minPane = sanitizePositive(minPane)
	room = sanitizePositive(room)
	grip = sanitizePositive(grip)
	if !isFinite(reset) {
		reset = minPane
	}
	maxShown := max(minPane, room-1-minPane)
	shown := fittedWidth(saved, hasSaved, minPane, room)
	sign := float32(1)
	lineX := shown
	if rtl {
		sign = -1
		lineX = room - shown - 1
	}
	handleLeft64 := float64(lineX) - (float64(grip)-1)/2
	handleLeft := clampFloat64To32(handleLeft64)
	return DividerGeometry{
		Shown:      shown,
		MaxShown:   maxShown,
		Sign:       sign,
		LineX:      lineX,
		HandleLeft: handleLeft,
		Grip:       grip,
		Reset:      reset,
	}
}

// dividerKeyAction identifies a keyboard resize command on a focused splitter.
type dividerKeyAction uint8

const (
	// dividerKeyLeft moves the divider one step to the physical left.
	dividerKeyLeft dividerKeyAction = iota
	// dividerKeyRight moves the divider one step to the physical right.
	dividerKeyRight
	// dividerKeyHome jumps the controlled pane to its minimum width.
	dividerKeyHome
	// dividerKeyEnd jumps the controlled pane to its maximum width.
	dividerKeyEnd
	// dividerKeyEnter resets the controlled pane to its configured default.
	dividerKeyEnter
)

// dividerPointerInput captures the pointer drag signals for a single frame.
type dividerPointerInput struct {
	Held     bool
	Ended    bool
	Canceled bool
	DX       float32
	Current  float32
	Geometry DividerGeometry
	MinPane  float32
}

// dividerPointerResult reports the width mutation, commit, and focus effects
// produced by processing a pointer drag frame.
type dividerPointerResult struct {
	NextWidth   float32
	WriteWidth  bool
	Commit      bool
	CommitWidth float32
	Focus       bool
}

// dividerState owns the UI-independent drag, overshoot deadband, and rollback
// state machine for a native splitter divider.
type dividerState struct {
	disabled     bool
	dragging     bool
	dragChanged  bool
	dragCanceled bool
	dragStart    float32
	overshoot    float32
}

// isDisabled reports whether the divider's host was observed disabled on paint.
func (st *dividerState) isDisabled() bool {
	return st.disabled
}

// setDisabled records the host's committed disabled state observed during paint.
func (st *dividerState) setDisabled(disabled bool) {
	st.disabled = disabled
}

// isDragging reports whether a pointer drag is currently active.
func (st *dividerState) isDragging() bool {
	return st.dragging
}

func (st *dividerState) resetDrag() (rollbackVal float32, shouldRollback bool) {
	if st.dragging {
		rollbackVal = st.dragStart
		shouldRollback = true
	}
	st.dragging = false
	st.dragChanged = false
	st.overshoot = 0
	return rollbackVal, shouldRollback
}

// cancelDrag aborts any in-progress drag (for example on unmount/Close) and
// returns the drag-start width to restore when a drag was active.
func (st *dividerState) cancelDrag() (rollbackVal float32, shouldRollback bool) {
	return st.resetDrag()
}

// cancelByEscape rolls back an active drag when Escape is pressed and suppresses
// subsequent held-drag events until the pointer releases.
func (st *dividerState) cancelByEscape() (rollbackVal float32, shouldRollback bool) {
	if !st.dragging {
		return 0, false
	}
	rollbackVal, shouldRollback = st.resetDrag()
	st.dragCanceled = true
	return rollbackVal, shouldRollback
}

// doubleClickReset clears any active drag and computes the reset width and
// whether the caller's target should be written and committed.
func (st *dividerState) doubleClickReset(current, minPane, reset float32) (writeVal float32, shouldWrite, shouldCommit bool) {
	minPane = sanitizePositive(minPane)
	if !isFinite(reset) {
		reset = minPane
	}
	rollbackVal, wasDragging := st.resetDrag()
	st.dragCanceled = false
	before := current
	if wasDragging {
		before = rollbackVal
	}
	target := max(reset, minPane)
	shouldCommit = before != target
	shouldWrite = wasDragging || current != target
	return target, shouldWrite, shouldCommit
}

// stepKey computes the next width for a keyboard splitter action and reports
// whether it differs from the current saved width.
func (st *dividerState) stepKey(action dividerKeyAction, current, minPane, keyStep float32, geom DividerGeometry) (next float32, changed bool) {
	minPane = sanitizePositive(minPane)
	maxShown := max(minPane, sanitizePositive(geom.MaxShown))
	shown := clampFloat32(geom.Shown, minPane, maxShown)
	step := sanitizeNonNegative(keyStep)
	sign := geom.Sign
	if !isFinite(sign) {
		sign = 1
	}

	var target float32
	switch action {
	case dividerKeyLeft:
		target = clampFloat32(shown-sign*step, minPane, maxShown)
	case dividerKeyRight:
		target = clampFloat32(shown+sign*step, minPane, maxShown)
	case dividerKeyHome:
		target = minPane
	case dividerKeyEnd:
		target = maxShown
	case dividerKeyEnter:
		reset := geom.Reset
		if !isFinite(reset) {
			reset = minPane
		}
		target = max(reset, minPane)
	default:
		return current, false
	}
	return target, current != target
}

// stepPointer advances the pointer drag state machine for a single frame,
// maintaining overshoot deadband beyond clamp boundaries and rolling back
// cleanly on cancel or unexpected release.
func (st *dividerState) stepPointer(in dividerPointerInput) dividerPointerResult {
	if st.dragCanceled {
		if !in.Held {
			st.dragCanceled = false
		}
		return dividerPointerResult{}
	}

	minPane := sanitizePositive(in.MinPane)
	maxShown := max(minPane, sanitizePositive(in.Geometry.MaxShown))
	shown := clampFloat32(in.Geometry.Shown, minPane, maxShown)
	sign := in.Geometry.Sign
	if !isFinite(sign) {
		sign = 1
	}

	switch {
	case in.Held:
		res := dividerPointerResult{Focus: true}
		if !st.dragging {
			st.dragging = true
			st.dragChanged = false
			st.dragStart = in.Current
			st.overshoot = 0
		}
		if isFinite(in.DX) && in.DX != 0 {
			want64 := float64(shown) + float64(sign)*float64(in.DX) + float64(st.overshoot)
			var clamped float32
			if want64 <= float64(minPane) {
				clamped = minPane
			} else if want64 >= float64(maxShown) {
				clamped = maxShown
			} else {
				clamped = clampFloat32(float32(want64), minPane, maxShown)
			}
			overshoot64 := want64 - float64(clamped)
			st.overshoot = clampFloat64To32(overshoot64)
			if in.Current != clamped {
				res.NextWidth = clamped
				res.WriteWidth = true
				st.dragChanged = true
			}
		}
		return res

	case in.Ended:
		wasDragging := st.dragging
		dragChanged := st.dragChanged
		start := st.dragStart
		st.dragging = false
		st.dragChanged = false
		st.overshoot = 0
		if wasDragging && dragChanged && isFinite(in.Current) && in.Current != start {
			return dividerPointerResult{
				Commit:      true,
				CommitWidth: in.Current,
			}
		}
		return dividerPointerResult{}

	case in.Canceled:
		if val, ok := st.resetDrag(); ok {
			return dividerPointerResult{NextWidth: val, WriteWidth: true}
		}
		return dividerPointerResult{}

	default:
		if val, ok := st.resetDrag(); ok {
			return dividerPointerResult{NextWidth: val, WriteWidth: true}
		}
		return dividerPointerResult{}
	}
}
