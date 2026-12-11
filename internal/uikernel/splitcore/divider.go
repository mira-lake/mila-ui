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

// DividerKeyAction identifies a keyboard resize command on a focused splitter.
type DividerKeyAction uint8

const (
	// DividerKeyLeft moves the divider one step to the physical left.
	DividerKeyLeft DividerKeyAction = iota
	// DividerKeyRight moves the divider one step to the physical right.
	DividerKeyRight
	// DividerKeyHome jumps the controlled pane to its minimum width.
	DividerKeyHome
	// DividerKeyEnd jumps the controlled pane to its maximum width.
	DividerKeyEnd
	// DividerKeyEnter resets the controlled pane to its configured default.
	DividerKeyEnter
)

// DividerPointerInput captures the pointer drag signals for a single frame.
type DividerPointerInput struct {
	Held     bool
	Ended    bool
	Canceled bool
	DX       float32
	Current  float32
	Geometry DividerGeometry
	MinPane  float32
}

// DividerPointerResult reports the width mutation, commit, and focus effects
// produced by processing a pointer drag frame.
type DividerPointerResult struct {
	NextWidth   float32
	WriteWidth  bool
	Commit      bool
	CommitWidth float32
	Focus       bool
}

// DividerState owns the UI-independent drag, overshoot deadband, rollback, and
// identity-retirement state machine for a native splitter divider.
type DividerState struct {
	hadTarget    bool
	inView       bool
	disabled     bool
	generation   uint64
	dragging     bool
	dragChanged  bool
	dragCanceled bool
	dragStart    float32
	overshoot    float32
}

// Generation returns the monotonic identity generation bumped whenever an
// active target retires, ensuring native drag capture and focus clear cleanly.
func (st *DividerState) Generation() uint64 {
	return st.generation
}

// Disabled reports whether the divider's host was observed disabled on paint.
func (st *DividerState) Disabled() bool {
	return st.disabled
}

// SetDisabled records the host's committed disabled state observed during paint.
func (st *DividerState) SetDisabled(disabled bool) {
	st.disabled = disabled
}

// Dragging reports whether a pointer drag is currently active.
func (st *DividerState) Dragging() bool {
	return st.dragging
}

func (st *DividerState) resetDrag() (rollbackVal float32, shouldRollback bool) {
	if st.dragging {
		rollbackVal = st.dragStart
		shouldRollback = true
	}
	st.dragging = false
	st.dragChanged = false
	st.overshoot = 0
	return rollbackVal, shouldRollback
}

// Sync reconciles target liveness, visibility, and binding identity for the
// current build pass. When a previously active target becomes inactive, loses
// view membership, or swaps bindings, Sync retires its identity generation and
// reports any uncommitted drag-start width that must be restored on the old target.
func (st *DividerState) Sync(inView, active, bindingChanged bool) (rollbackVal float32, shouldRollback bool) {
	lostView := st.inView && !inView
	if st.hadTarget && (!active || bindingChanged || lostView) {
		// Restore any uncommitted drag on the retiring target before omitting
		// the old identity to end native capture and clear keyboard focus.
		rollbackVal, shouldRollback = st.resetDrag()
		st.generation++
		st.dragCanceled = false
	}
	st.inView = inView
	st.hadTarget = active
	return rollbackVal, shouldRollback
}

// CancelDrag aborts any in-progress drag (for example on unmount/Close) and
// returns the drag-start width to restore when a drag was active.
func (st *DividerState) CancelDrag() (rollbackVal float32, shouldRollback bool) {
	return st.resetDrag()
}

// CancelByEscape rolls back an active drag when Escape is pressed and suppresses
// subsequent held-drag events until the pointer releases.
func (st *DividerState) CancelByEscape() (rollbackVal float32, shouldRollback bool) {
	if !st.dragging {
		return 0, false
	}
	rollbackVal, shouldRollback = st.resetDrag()
	st.dragCanceled = true
	return rollbackVal, shouldRollback
}

// DoubleClickReset clears any active drag and computes the reset width and
// whether the caller's target should be written and committed.
func (st *DividerState) DoubleClickReset(current, minPane, reset float32) (writeVal float32, shouldWrite, shouldCommit bool) {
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

// StepKey computes the next width for a keyboard splitter action and reports
// whether it differs from the current saved width.
func (st *DividerState) StepKey(action DividerKeyAction, current, minPane, keyStep float32, geom DividerGeometry) (next float32, changed bool) {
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
	case DividerKeyLeft:
		target = clampFloat32(shown-sign*step, minPane, maxShown)
	case DividerKeyRight:
		target = clampFloat32(shown+sign*step, minPane, maxShown)
	case DividerKeyHome:
		target = minPane
	case DividerKeyEnd:
		target = maxShown
	case DividerKeyEnter:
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

// StepPointer advances the pointer drag state machine for a single frame,
// maintaining overshoot deadband beyond clamp boundaries and rolling back
// cleanly on cancel or unexpected release.
func (st *DividerState) StepPointer(in DividerPointerInput) DividerPointerResult {
	if st.dragCanceled {
		if !in.Held {
			st.dragCanceled = false
		}
		return DividerPointerResult{}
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
		res := DividerPointerResult{Focus: true}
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
			return DividerPointerResult{
				Commit:      true,
				CommitWidth: in.Current,
			}
		}
		return DividerPointerResult{}

	case in.Canceled:
		if val, ok := st.resetDrag(); ok {
			return DividerPointerResult{NextWidth: val, WriteWidth: true}
		}
		return DividerPointerResult{}

	default:
		if val, ok := st.resetDrag(); ok {
			return DividerPointerResult{NextWidth: val, WriteWidth: true}
		}
		return DividerPointerResult{}
	}
}
