package shortcutcore

// ChangeReason distinguishes how a shortcut binding was modified.
type ChangeReason uint8

const (
	// ChangeRecorded indicates a direct, non-conflicting key combination was recorded.
	ChangeRecorded ChangeReason = iota
	// ChangeUseAnyway indicates the user confirmed a candidate chord after a conflict prompt.
	ChangeUseAnyway
	// ChangeCleared indicates the binding was explicitly cleared to the zero Chord.
	ChangeCleared
	// ChangeReset indicates the binding was restored to ResetValue.
	ChangeReset
)

// Notice identifies inline guidance or platform-availability feedback on a Recorder.
type Notice uint8

const (
	// NoticeNone indicates no active validation or availability notice.
	NoticeNone Notice = iota
	// NoticeModifierRequired indicates a bare non-function key was pressed when modifiers are required.
	NoticeModifierRequired
	// NoticeReservedSystem indicates the shortcut is commonly intercepted by the operating system.
	NoticeReservedSystem
	// NoticeReservedBrowser indicates the shortcut is commonly intercepted by web browsers.
	NoticeReservedBrowser
)

// CaptureAction classifies how an accepted capture chord should be handled.
type CaptureAction uint8

const (
	// CaptureCanceledEscape indicates bare Escape canceled active recording.
	CaptureCanceledEscape CaptureAction = iota
	// CaptureClear indicates Backspace or Delete requested clearing a clearable binding.
	CaptureClear
	// CaptureModifierRequired indicates a bare non-function key was rejected when modifiers are required.
	CaptureModifierRequired
	// CaptureCandidate indicates a valid candidate chord ready for conflict checking and commit.
	CaptureCandidate
)

// PendingResolution reports the outcome of reconciling or confirming a pending conflict.
type PendingResolution uint8

const (
	// PendingNoChange indicates the pending conflict is unchanged or the generation is stale.
	PendingNoChange PendingResolution = iota
	// PendingCanceled indicates the pending conflict was discarded because the
	// bound value changed or the conflict disappeared during refresh.
	PendingCanceled
	// PendingReplaced indicates a different overlapping binding replaced the
	// displayed conflict and requires fresh confirmation under the new generation.
	PendingReplaced
	// PendingConfirmRecorded indicates the conflict disappeared before confirmation
	// so the candidate can commit directly as ChangeRecorded.
	PendingConfirmRecorded
	// PendingConfirmUseAnyway indicates the displayed conflict still applies and
	// the candidate can commit as ChangeUseAnyway.
	PendingConfirmUseAnyway
)

// PendingConflict holds an unconfirmed candidate chord and its overlapping binding.
type PendingConflict struct {
	Gen       uint64
	BindingID string
	Scope     string
	Previous  Chord
	Candidate Chord
	Conflict  Conflict
}

// CommitResult reports normalized transition details for a committed shortcut change.
type CommitResult struct {
	Previous Chord
	Current  Chord
	Notify   bool
}

// MyGo delivers at most one named shortcut per element per frame. Preserve
// its preedit state at key-down, and the position of any intervening raw keys.
type recorderPress struct {
	chord       Chord
	composing   bool
	raw         bool
	waitedFrame bool
}

// maxRetainedPressCap caps the reusable press scratch buffer after draining or
// canceling so bursty input cannot retain oversized backing arrays indefinitely.
const maxRetainedPressCap = 32

// heldModifierCodes tracks physical left/right modifier keys observed while
// recording so live modifier keycaps stay accurate even when a platform or
// browser delivers a modifier keydown before setting its own modifier bit.
type heldModifierCodes uint8

const (
	heldCtrlLeft heldModifierCodes = 1 << iota
	heldCtrlRight
	heldAltLeft
	heldAltRight
	heldShiftLeft
	heldShiftRight
	heldSuperLeft
	heldSuperRight
)

func modifierCodeBit(code KeyCode) heldModifierCodes {
	switch code {
	case codeControlLeft:
		return heldCtrlLeft
	case codeControlRight:
		return heldCtrlRight
	case codeAltLeft:
		return heldAltLeft
	case codeAltRight:
		return heldAltRight
	case codeShiftLeft:
		return heldShiftLeft
	case codeShiftRight:
		return heldShiftRight
	case codeSuperLeft:
		return heldSuperLeft
	case codeSuperRight:
		return heldSuperRight
	default:
		return 0
	}
}

func (m heldModifierCodes) runtimeModifiers(env HostEnv) Modifiers {
	if m == 0 {
		return 0
	}
	var logical Modifiers
	if m&(heldCtrlLeft|heldCtrlRight) != 0 {
		logical |= ModCtrl
	}
	if m&(heldAltLeft|heldAltRight) != 0 {
		logical |= ModAlt
	}
	if m&(heldShiftLeft|heldShiftRight) != 0 {
		logical |= ModShift
	}
	if m&(heldSuperLeft|heldSuperRight) != 0 {
		logical |= ModSuper
	}
	return runtimeModifiers(logical, env)
}

func (m heldModifierCodes) clearGroups(logical Modifiers) heldModifierCodes {
	if logical&ModCtrl != 0 {
		m &^= heldCtrlLeft | heldCtrlRight
	}
	if logical&ModAlt != 0 {
		m &^= heldAltLeft | heldAltRight
	}
	if logical&ModShift != 0 {
		m &^= heldShiftLeft | heldShiftRight
	}
	if logical&ModSuper != 0 {
		m &^= heldSuperLeft | heldSuperRight
	}
	return m
}

func (m heldModifierCodes) reconcile(runtimeMods Modifiers, keep heldModifierCodes, env HostEnv) heldModifierCodes {
	missing := knownModifiers &^ logicalModifiers(runtimeMods, env)
	if keep&(heldCtrlLeft|heldCtrlRight) != 0 {
		missing &^= ModCtrl
	}
	if keep&(heldAltLeft|heldAltRight) != 0 {
		missing &^= ModAlt
	}
	if keep&(heldShiftLeft|heldShiftRight) != 0 {
		missing &^= ModShift
	}
	if keep&(heldSuperLeft|heldSuperRight) != 0 {
		missing &^= ModSuper
	}
	return m.clearGroups(missing)
}

// On macOS, native Edit-menu commands map to Command (ModSuper) shortcuts.
var darwinEditShortcuts = map[string]Chord{
	"copy":      {Modifiers: ModSuper, Key: KeyC},
	"cut":       {Modifiers: ModSuper, Key: KeyX},
	"paste":     {Modifiers: ModSuper, Key: KeyV},
	"selectAll": {Modifiers: ModSuper, Key: KeyA},
	"undo":      {Modifiers: ModSuper, Key: KeyZ},
	"redo":      {Modifiers: ModSuper | ModShift, Key: KeyZ},
}

// Recorder holds the pure capture, held-modifier, press-queue, pending-conflict,
// and feedback state machine for one shortcut recorder. The zero value is ready to use.
type Recorder struct {
	recording       bool
	justStarted     bool
	focusTrigger    bool
	escapeHeld      bool
	composing       bool
	heldModCodes    heldModifierCodes
	lastRuntimeMods Modifiers
	presses         []recorderPress
	pressHead       int
	hasPending      bool
	pending         PendingConflict
	pendingGen      uint64
	notice          Notice
}

// Recording reports whether the recorder is actively listening for a shortcut chord.
func (r *Recorder) Recording() bool {
	return r != nil && r.recording
}

// CanCompleteCapture reports whether an active capture session can complete a
// candidate chord (recording is armed and past its initial start frame).
func (r *Recorder) CanCompleteCapture() bool {
	return r != nil && r.recording && !r.justStarted
}

// Start arms capture mode for the next build and requests focus on the trigger.
func (r *Recorder) Start() {
	if r == nil {
		return
	}
	r.Cancel()
	r.recording = true
	r.justStarted = true
	r.focusTrigger = true
}

// StartImmediate arms capture mode in the current frame when activated directly
// from the trigger control.
func (r *Recorder) StartImmediate() {
	if r == nil {
		return
	}
	r.Cancel()
	r.recording = true
}

// Cancel ends active capture, clears any pending focus request, releases
// transient capture buffers, and discards any unconfirmed conflict candidate.
func (r *Recorder) Cancel() {
	if r == nil {
		return
	}
	r.recording = false
	r.justStarted = false
	r.focusTrigger = false
	r.escapeHeld = false
	r.composing = false
	r.heldModCodes = 0
	r.lastRuntimeMods = 0
	r.resetPresses()
	r.clearPending()
	if r.notice == NoticeModifierRequired {
		r.notice = NoticeNone
	}
}

// CancelRestoreFocus cancels capture or pending conflict and requests focus on
// the recorder trigger on the next build.
func (r *Recorder) CancelRestoreFocus() {
	if r == nil {
		return
	}
	r.Cancel()
	r.focusTrigger = true
}

// CancelWithEscape cancels capture or pending conflict from an Escape key press,
// arming Escape repeat suppression until the key is released.
func (r *Recorder) CancelWithEscape(restoreFocus bool) {
	if r == nil {
		return
	}
	r.Cancel()
	r.escapeHeld = true
	r.focusTrigger = restoreFocus
}

func (r *Recorder) resetPresses() {
	if r.pressHead < len(r.presses) {
		clear(r.presses[r.pressHead:])
	}
	r.pressHead = 0
	if cap(r.presses) > maxRetainedPressCap {
		r.presses = nil
	} else if r.presses != nil {
		r.presses = r.presses[:0]
	}
}

func (r *Recorder) appendPress(p recorderPress) {
	if r.pressHead > 0 {
		rem := len(r.presses) - r.pressHead
		if rem == 0 {
			r.resetPresses()
		} else if len(r.presses) == cap(r.presses) || r.pressHead >= maxRetainedPressCap {
			copy(r.presses, r.presses[r.pressHead:])
			clear(r.presses[rem:])
			r.presses = r.presses[:rem]
			r.pressHead = 0
		}
	}
	r.presses = append(r.presses, p)
}

func (r *Recorder) hasPresses() bool {
	return r != nil && r.pressHead < len(r.presses)
}

func (r *Recorder) popPress() recorderPress {
	p := r.presses[r.pressHead]
	r.presses[r.pressHead] = recorderPress{}
	r.pressHead++
	if r.pressHead >= len(r.presses) {
		r.resetPresses()
	}
	return p
}

func (r *Recorder) clearPending() {
	r.hasPending = false
	// Zero every string field so discarded conflict metadata is never retained.
	r.pending = PendingConflict{}
}

// TakeFocusTrigger consumes any pending trigger focus request when not disabled.
func (r *Recorder) TakeFocusTrigger(disabled bool) bool {
	if r == nil || !r.focusTrigger || disabled {
		return false
	}
	r.focusTrigger = false
	return true
}

// SyncRecordingFocus reconciles active recording with the trigger's focus state.
// It returns whether recording was already active before this frame (and remains
// active) and whether the trigger needs focus.
func (r *Recorder) SyncRecordingFocus(focused, focusLeft, disabled bool) (wasRecording, requestFocus bool) {
	if r == nil || !r.recording {
		return false, false
	}
	wasRecording = true
	if r.justStarted {
		r.justStarted = false
		if !focused && !disabled {
			requestFocus = true
		}
		return wasRecording, requestFocus
	}
	if !focused || focusLeft {
		r.Cancel()
		return false, false
	}
	return wasRecording, false
}

// EscapeHeld reports whether Escape repeat suppression is currently armed.
func (r *Recorder) EscapeHeld() bool {
	return r != nil && r.escapeHeld
}

// UpdateEscapeHeld updates Escape repeat suppression from the live Escape key
// state and reports whether Escape is still held.
func (r *Recorder) UpdateEscapeHeld(keyDown bool) bool {
	if r == nil || !r.escapeHeld {
		return false
	}
	r.escapeHeld = keyDown
	return r.escapeHeld
}

// HasConflict reports whether a recorded candidate is awaiting conflict confirmation.
func (r *Recorder) HasConflict() bool {
	return r != nil && r.hasPending
}

// Pending returns the active pending conflict snapshot and true when present.
func (r *Recorder) Pending() (PendingConflict, bool) {
	if !r.HasConflict() {
		return PendingConflict{}, false
	}
	return r.pending, true
}

// HasPendingGen reports whether gen is the active pending conflict generation.
func (r *Recorder) HasPendingGen(gen uint64) bool {
	return r.HasConflict() && gen != 0 && r.pending.Gen == gen
}

// PendingMatches reports whether the active pending conflict still belongs to
// (bindingID, scope) with an unchanged bound value.
func (r *Recorder) PendingMatches(bindingID, scope string, liveCurrent Chord) bool {
	if !r.HasConflict() {
		return false
	}
	return r.pending.BindingID == bindingID &&
		r.pending.Scope == scope &&
		r.pending.Previous == liveCurrent.Normalized()
}

// EnterPendingConflict ends active capture and records candidate as awaiting
// conflict confirmation, returning the new monotonic conflict generation.
func (r *Recorder) EnterPendingConflict(bindingID, scope string, previous, candidate Chord, conflict Conflict) uint64 {
	if r == nil {
		return 0
	}
	r.Cancel()
	// Each displayed conflict receives a distinct generation, including when a
	// new recording produces the same candidate on the same binding.
	r.pendingGen++
	r.hasPending = true
	r.pending = PendingConflict{
		Gen:       r.pendingGen,
		BindingID: bindingID,
		Scope:     scope,
		Previous:  previous.Normalized(),
		Candidate: candidate.Normalized(),
		Conflict:  conflict,
	}
	r.notice = NoticeNone
	return r.pendingGen
}

// DiscardPending cancels the pending conflict only if gen still matches the
// active conflict generation.
func (r *Recorder) DiscardPending(gen uint64) bool {
	if !r.HasPendingGen(gen) {
		return false
	}
	r.Cancel()
	return true
}

// RefreshPending reconciles an active pending conflict against a fresh lookup.
// If the host value changed or the conflict disappeared, the pending conflict
// is canceled; if a different conflict replaced it, the generation advances so
// confirmation controls require explicit re-confirmation.
func (r *Recorder) RefreshPending(gen uint64, liveCurrent Chord, current Conflict, hasCurrent bool) (PendingResolution, PendingConflict) {
	if !r.HasPendingGen(gen) {
		return PendingNoChange, PendingConflict{}
	}
	if r.pending.Previous != liveCurrent.Normalized() {
		r.Cancel()
		return PendingCanceled, PendingConflict{}
	}
	if !hasCurrent {
		r.Cancel()
		return PendingCanceled, PendingConflict{}
	}
	if current != r.pending.Conflict {
		r.pendingGen++
		r.pending.Gen = r.pendingGen
		r.pending.Conflict = current
		return PendingReplaced, r.pending
	}
	return PendingNoChange, r.pending
}

// ConfirmPending validates an active pending conflict immediately before
// committing confirmation. If the host changed the bound value or substituted
// a different conflict after the frame was built, confirmation is rejected.
func (r *Recorder) ConfirmPending(gen uint64, liveCurrent Chord, current Conflict, hasCurrent bool) (PendingResolution, PendingConflict) {
	if !r.HasPendingGen(gen) {
		return PendingNoChange, PendingConflict{}
	}
	if r.pending.Previous != liveCurrent.Normalized() {
		r.Cancel()
		return PendingCanceled, PendingConflict{}
	}
	if !hasCurrent {
		return PendingConfirmRecorded, r.pending
	}
	if current != r.pending.Conflict {
		r.pendingGen++
		r.pending.Gen = r.pendingGen
		r.pending.Conflict = current
		return PendingReplaced, r.pending
	}
	return PendingConfirmUseAnyway, r.pending
}

// Commit completes a shortcut mutation, resetting transient capture/conflict
// state, updating focus restoration and reserved-shortcut notices, and reporting
// whether the host's change callback should be notified.
func (r *Recorder) Commit(prev, next Chord, reason ChangeReason, platform Platform, env HostEnv, suppressReserved, focusTrigger bool) CommitResult {
	prev = prev.Normalized()
	next = next.Normalized()
	if r != nil {
		r.Cancel()
		r.focusTrigger = focusTrigger
		r.applyReservedNotice(next, platform, env, suppressReserved)
	}
	return CommitResult{
		Previous: prev,
		Current:  next,
		Notify:   prev != next || reason == ChangeUseAnyway || reason == ChangeReset,
	}
}

// Notice returns the current inline guidance or platform-reservation notice.
func (r *Recorder) Notice() Notice {
	if r == nil {
		return NoticeNone
	}
	return r.notice
}

// DismissNotice clears any transient guidance or reserved-shortcut notice.
func (r *Recorder) DismissNotice() {
	if r == nil {
		return
	}
	r.notice = NoticeNone
}

func (r *Recorder) applyReservedNotice(chord Chord, platform Platform, env HostEnv, suppress bool) {
	if r == nil {
		return
	}
	if suppress || chord.IsZero() {
		r.notice = NoticeNone
		return
	}
	switch chord.Reserved(platform, env) {
	case ReservedSystem:
		r.notice = NoticeReservedSystem
	case ReservedBrowser:
		r.notice = NoticeReservedBrowser
	default:
		r.notice = NoticeNone
	}
}

// SyncReservedNotice refreshes an active reserved-shortcut notice when options
// (such as Platform or SuppressReservedWarning) or the current chord change.
func (r *Recorder) SyncReservedNotice(chord Chord, platform Platform, env HostEnv, suppress bool) {
	if r == nil {
		return
	}
	if r.notice == NoticeReservedSystem || r.notice == NoticeReservedBrowser {
		r.applyReservedNotice(chord, platform, env, suppress)
	}
}

// ObserveInput records IME preedit transitions, physical left/right modifier
// press/release state, macOS Edit-menu commands, and named key-down arrival
// order during active capture.
func (r *Recorder) ObserveInput(ev InputEvent, env HostEnv) {
	if r == nil || !r.recording || r.justStarted {
		return
	}
	switch ev.Kind {
	case InputCompose:
		r.composing = ev.Text != ""
		r.heldModCodes = 0
	case InputText:
		r.composing = false
		r.heldModCodes = 0
	case InputCommand:
		// On macOS the Edit menu can deliver the command in place of a key-down.
		// Only the shortcut the SDK subsequently delivers may complete it.
		if env.DarwinEditCommands {
			if ch, ok := darwinEditShortcuts[ev.Text]; ok {
				ch.Modifiers = runtimeModifiers(ch.Modifiers, env)
				r.appendPress(recorderPress{chord: ch, composing: r.composing})
			}
		}
	case InputKeyDown:
		if bit := modifierCodeBit(ev.Code); bit != 0 {
			if ev.Mods&knownModifiers != 0 {
				r.heldModCodes = r.heldModCodes.reconcile(ev.Mods, bit, env)
			}
			r.heldModCodes |= bit
			return
		}
		if ResolveEventKey(ev) != KeyUnknown {
			if ev.Mods&knownModifiers == 0 {
				r.heldModCodes = 0
			} else {
				r.heldModCodes = r.heldModCodes.reconcile(ev.Mods, 0, env)
			}
		}
		// Even an ignored repeat must claim its native delivery before a later raw key can end capture.
		if !ev.UnknownMods {
			if ch := NewChord(ev.Mods, ev.Key); ch.Key != KeyUnknown && ch.Modifiers == ev.Mods {
				r.appendPress(recorderPress{chord: ch, composing: r.composing})
			}
		}
	case InputKeyUp:
		if bit := modifierCodeBit(ev.Code); bit != 0 {
			r.heldModCodes &^= bit
			if ev.Mods&knownModifiers != 0 {
				r.heldModCodes = r.heldModCodes.reconcile(ev.Mods, 0, env)
			}
		}
	}
}

// HandleRawKey claims an unnamed physical/HID key press when layout translation
// leaves Key unknown, suppressing non-Escape raw keys during IME composition.
func (r *Recorder) HandleRawKey(ev InputEvent) bool {
	if r == nil || !r.recording || r.justStarted || ev.Key != KeyUnknown {
		return false
	}
	ch, ok := EventChord(ev)
	if !ok || !captureAllowed(ch, r.composing) {
		return false
	}
	r.appendPress(recorderPress{chord: ch, raw: true})
	return true
}

func captureAllowed(ch Chord, composing bool) bool {
	return !composing || ch == (Chord{Key: KeyEscape})
}

// SyncHeldModifiers reconciles the current runtime modifier snapshot with
// tracked physical left/right modifier codes, returning the combined held
// runtime modifiers for live recording preview.
func (r *Recorder) SyncHeldModifiers(runtimeMods Modifiers, env HostEnv) Modifiers {
	if r == nil || !r.recording {
		return 0
	}
	curMods := runtimeMods & knownModifiers
	if dropped := logicalModifiers(r.lastRuntimeMods, env) &^ logicalModifiers(curMods, env); dropped != 0 {
		r.heldModCodes = r.heldModCodes.clearGroups(dropped)
	}
	r.lastRuntimeMods = curMods
	return (curMods | r.heldModCodes.runtimeModifiers(env)) & knownModifiers
}

// DeliverPresses releases queued raw presses and, when named is non-zero, the
// matching named shortcut in arrival order.
//
// Raw keys have already been claimed by HandleRawKey. A granted named key also
// releases preceding raw keys in arrival order. An earlier named press skipped
// by the shortcut router was taken elsewhere.
func (r *Recorder) DeliverPresses(named Chord, repeat bool, accept func(Chord)) {
	if !r.hasPresses() {
		return
	}
	match := -1
	if named.Key != KeyUnknown {
		active := r.presses[r.pressHead:]
		for i, press := range active {
			if !press.raw && press.chord == named {
				match = i
				break
			}
		}
	}
	for i := 0; r.hasPresses(); i++ {
		press := r.presses[r.pressHead]
		if !press.raw && i > match {
			break
		}
		r.popPress()
		if (press.raw || i == match && !repeat) && captureAllowed(press.chord, press.composing) {
			if accept != nil {
				accept(press.chord)
			}
		}
	}
}

// BeginEscapeCheck consumes and returns whether a leading Escape press already
// waited one frame for native drag cancellation.
func (r *Recorder) BeginEscapeCheck() bool {
	if !r.hasPresses() || !r.presses[r.pressHead].waitedFrame {
		return false
	}
	r.presses[r.pressHead].waitedFrame = false
	return true
}

// RetireUndeliveredEscape drops a leading Escape press that went undelivered
// across a full frame (such as when a native drag consumed Escape) and flushes
// any raw keys queued behind it.
func (r *Recorder) RetireUndeliveredEscape(checkEscape bool, accept func(Chord)) {
	if !checkEscape || !r.hasPresses() || r.presses[r.pressHead].chord != (Chord{Key: KeyEscape}) {
		return
	}
	r.popPress()
	r.DeliverPresses(Chord{}, false, accept)
}

// HasPendingEscape reports whether an undelivered Escape sits at the head of
// the capture press queue.
func (r *Recorder) HasPendingEscape() bool {
	return r != nil && r.recording && r.hasPresses() && r.presses[r.pressHead].chord == (Chord{Key: KeyEscape})
}

// MarkPendingEscapeWaited marks an unwaited leading Escape as having waited its
// first paint frame and returns true when the caller should request a follow-up frame.
func (r *Recorder) MarkPendingEscapeWaited() bool {
	if !r.HasPendingEscape() || r.presses[r.pressHead].waitedFrame {
		return false
	}
	r.presses[r.pressHead].waitedFrame = true
	return true
}

// ClassifyCapture applies capture-time rules to an accepted chord: bare Escape
// cancels capture with Escape repeat suppression, bare Backspace/Delete clears
// when clearable, and bare non-function keys raise NoticeModifierRequired when
// modifiers are required.
func (r *Recorder) ClassifyCapture(ch Chord, clearable, allowSingleKey bool) CaptureAction {
	switch {
	case ch == (Chord{Key: KeyEscape}):
		r.CancelWithEscape(false)
		return CaptureCanceledEscape
	case ch.Modifiers == 0 && (ch.Key == KeyBackspace || ch.Key == KeyDelete) && clearable:
		return CaptureClear
	case !allowSingleKey && !ch.HasModifier() && !IsFunctionKey(ch.Key):
		if r != nil {
			r.notice = NoticeModifierRequired
		}
		return CaptureModifierRequired
	default:
		return CaptureCandidate
	}
}
