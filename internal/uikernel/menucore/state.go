package menucore

import "slices"

// NavKey abstracts keyboard keys relevant to menu hover-session handoff and
// submenu search focus release.
type NavKey uint8

const (
	// KeyOther is any key not classified as menu navigation or typeahead.
	KeyOther NavKey = iota
	// KeyUp is the Up arrow key.
	KeyUp
	// KeyDown is the Down arrow key.
	KeyDown
	// KeyLeft is the Left arrow key.
	KeyLeft
	// KeyRight is the Right arrow key.
	KeyRight
	// KeyHome moves to the first item (Home or Page Up).
	KeyHome
	// KeyEnd moves to the last item (End or Page Down).
	KeyEnd
	// KeyEnter is the Enter/Return key.
	KeyEnter
	// KeySpace is the Space key.
	KeySpace
	// KeyTab is the Tab key.
	KeyTab
	// KeyEscape is the Escape key.
	KeyEscape
	// KeyAlnum is an ASCII letter or digit used for menu typeahead.
	KeyAlnum
)

// HoverBeforeAction instructs the shell how to drive hover dwell before
// building the menu trigger and popup.
type HoverBeforeAction uint8

const (
	// HoverIdle leaves the dwell timer untouched without attempting an open.
	HoverIdle HoverBeforeAction = iota
	// HoverResetDwell cancels any active dwell countdown.
	HoverResetDwell
	// HoverCheckDwell advances the dwell timer and opens when ready.
	HoverCheckDwell
)

// HoverAfterAction instructs the shell how to drive leave-grace dismissal
// after building the trigger and popup.
type HoverAfterAction uint8

const (
	// HoverAfterReset cancels any active leave-grace timer.
	HoverAfterReset HoverAfterAction = iota
	// HoverAfterHold runs or advances the leave-grace timer and closes on expiry.
	HoverAfterHold
)

// HoverSession owns the pure pointer-hover open/suppression/keyboard-handoff
// state for DropdownMenu. Timing primitives (dwell and leave-grace clocks)
// stay in the shell while HoverSession decides every state transition.
type HoverSession struct {
	over         bool
	session      bool
	suppressed   bool
	outsideFocus bool
}

// ApplySuppression filters rawOver when a previous disable or outside-focus
// interruption suppressed hover openings until the pointer leaves the anchor.
func (s *HoverSession) ApplySuppression(hoverEnabled, rawOver, pointerOnAnchor bool) bool {
	if hoverEnabled && s.suppressed {
		s.suppressed = pointerOnAnchor
		return rawOver && !s.suppressed
	}
	return rawOver
}

// Before evaluates hover state at the start of a build pass before constructing
// the trigger and popup.
func (s *HoverSession) Before(enabled, over, isOpen, outsideFocused, interrupted, dwellActive bool) HoverBeforeAction {
	if !enabled {
		*s = HoverSession{suppressed: s.suppressed || s.over}
		return HoverResetDwell
	}
	entered := over && !s.over
	s.over = over
	if !over || isOpen {
		s.outsideFocus = outsideFocused
		return HoverResetDwell
	}
	if dwellActive && (outsideFocused != s.outsideFocus || interrupted) {
		s.suppressed = true
		s.outsideFocus = outsideFocused
		return HoverResetDwell
	}
	if entered {
		s.outsideFocus = outsideFocused
	}
	if !entered && !dwellActive {
		return HoverIdle
	}
	return HoverCheckDwell
}

// MarkOpened records that hover dwell opened the popup so pointer leave can
// later dismiss it unless keyboard navigation takes ownership.
func (s *HoverSession) MarkOpened() {
	s.session = true
}

// SessionActive reports whether the currently open popup is still owned by a
// hover session rather than click or keyboard interaction.
func (s *HoverSession) SessionActive() bool {
	return s != nil && s.session
}

// ObserveKeyDown transfers ownership away from the hover dismissal deadline
// when the user navigates or uses typeahead inside an open hover menu.
// Navigation and typeahead execution itself remain with the native menu.
func (s *HoverSession) ObserveKeyDown(key NavKey, hasNonShiftMods bool) bool {
	if s == nil || !s.session || hasNonShiftMods {
		return false
	}
	switch key {
	case KeyUp, KeyDown, KeyLeft, KeyRight, KeyHome, KeyEnd, KeyEnter, KeySpace, KeyTab, KeyEscape, KeyAlnum:
		s.session = false
		return true
	default:
		return false
	}
}

// After evaluates hover dismissal after building the trigger and popup.
func (s *HoverSession) After(enabled, isOpen, inside bool) HoverAfterAction {
	if !enabled || !isOpen {
		s.session = false
		return HoverAfterReset
	}
	if inside || !s.session {
		return HoverAfterReset
	}
	return HoverAfterHold
}

// ClearSession drops hover ownership after a leave-grace timer dismisses the menu.
func (s *HoverSession) ClearSession() {
	s.session = false
}

// ActionFramePlan carries the per-frame entry-point decisions for ActionMenu.
type ActionFramePlan struct {
	ShowTrigger    bool
	ContextEnabled bool // The caller closes unavailable entry points before reconciliation.
	ButtonWasOpen  bool
	ContextWasOpen bool
}

// ActionState owns the UI-independent confirmation and dispatch-guard tracking
// for ActionMenuState. The caller retains the Open and ContextOpen bools as the
// single source of truth for native parts.
type ActionState struct {
	armed      string
	armedPath  ActionPath
	dispatched string
	earlier    map[string]struct{}
}

// ArmedID returns the action awaiting two-step confirmation, or "".
func (s *ActionState) ArmedID() string {
	if s == nil {
		return ""
	}
	return s.armed
}

// ArmedPath returns the immutable ActionPath of the currently armed two-step
// confirmation, or the zero ActionPath when no action is armed.
func (s *ActionState) ArmedPath() ActionPath {
	if s == nil || s.armed == "" {
		return ActionPath{}
	}
	return s.armedPath
}

// DispatchedID returns the most recent guarded action in the
// current opening, or "".
func (s *ActionState) DispatchedID() string {
	if s == nil {
		return ""
	}
	return s.dispatched
}

// Dispatched reports whether id has already been confirmed in this opening.
func (s *ActionState) Dispatched(id string) bool {
	if s == nil || id == "" {
		return false
	}
	_, ok := s.earlier[id]
	return ok || s.dispatched == id
}

func (s *ActionState) recordDispatch(id string) {
	if s.dispatched != "" {
		if s.earlier == nil {
			s.earlier = make(map[string]struct{})
		}
		s.earlier[s.dispatched] = struct{}{}
	}
	s.dispatched = id
}

func (s *ActionState) clearIntent() {
	s.armed = ""
	s.armedPath = ActionPath{}
	s.dispatched = ""
	s.earlier = nil
}

// Close closes both button and context openings and clears confirmation and
// dispatch guards so the next opening starts a fresh user intent.
func (s *ActionState) Close(open, contextOpen *bool) {
	if open != nil {
		*open = false
	}
	if contextOpen != nil {
		*contextOpen = false
	}
	s.clearIntent()
}

// ReconcileOpen ensures only one entry point (trigger or context) stays open
// for this original object, resets confirmation intent on entry switches or
// dismissal, and drops obsolete armed IDs. It returns true when the surviving
// trigger should receive focus across an entry-point switch.
func (s *ActionState) ReconcileOpen(open, contextOpen *bool, plan ActionFramePlan, hasArmedAction bool) (focusTrigger bool) {
	// Both entry points describe one menu for this original object. A new
	// opening replaces the other entry and starts a fresh confirmation intent.
	// Give the new overlay a surviving opener, rather than the removed panel.
	if plan.ShowTrigger && *open && !plan.ButtonWasOpen {
		if plan.ContextWasOpen {
			focusTrigger = true
		}
		*contextOpen = false
		s.clearIntent()
	} else if *contextOpen {
		*open = false
		if !plan.ContextWasOpen {
			if plan.ButtonWasOpen {
				focusTrigger = true
			}
			s.clearIntent()
		}
	}
	if !*open && !*contextOpen {
		s.clearIntent()
	} else if s.armed != "" && !hasArmedAction {
		s.armed = ""
		s.armedPath = ActionPath{}
	}
	return focusTrigger
}

// CancelArmed clears the currently armed two-step confirmation without closing
// the menu.
func (s *ActionState) CancelArmed() {
	s.armed = ""
	s.armedPath = ActionPath{}
}

// CompleteHold records a completed hold-to-confirm action, clears any armed
// confirmation, guards against repeat dispatch, and closes the menu.
func (s *ActionState) CompleteHold(open, contextOpen *bool, id string) {
	s.armed = ""
	s.armedPath = ActionPath{}
	s.recordDispatch(id)
	if open != nil {
		*open = false
	}
	if contextOpen != nil {
		*contextOpen = false
	}
}

// Activate advances two-step click confirmation or dispatches immediately.
// When arming, it records path so subsequent frames can re-validate the armed
// confirmation directly across arbitrary acyclic tree depths. Callers must
// check ConfirmRepeat before invoking Activate so OS double-clicks and keyboard
// auto-repeats are suppressed before reaching state transitions.
func (s *ActionState) Activate(id string, path ActionPath, needsConfirm bool) ActionActivation {
	if id == "" || s.Dispatched(id) {
		return ActionIgnored
	}
	if needsConfirm && (s.armed != id || s.armedPath.Root != path.Root || !slices.Equal(s.armedPath.Deep, path.Deep)) {
		path.Deep = slices.Clone(path.Deep)
		s.armed = id
		s.armedPath = path
		return ActionArm
	}
	s.armed = ""
	s.armedPath = ActionPath{}
	if needsConfirm {
		s.recordDispatch(id)
	}
	return ActionInvoke
}

// ConfirmRepeat suppresses accidental confirmation from OS pointer multi-clicks
// (Clicks > 1) and keyboard auto-repeat (Enter held down).
type ConfirmRepeat struct {
	pointerRepeat bool
	keyRepeat     bool
}

// BeginBuild snapshots and resets the previous frame's pointer-repeat flag.
// A release can miss the item; only the build immediately following it may
// apply its click count to a native click.
func (r *ConfirmRepeat) BeginBuild() (releasedRepeat bool) {
	released := r.pointerRepeat
	r.pointerRepeat = false
	return released
}

// OnPointerUp records whether a primary pointer release was a multi-click while
// the action was already armed for confirmation.
func (r *ConfirmRepeat) OnPointerUp(primaryButton, canceled, armed bool, clicks int) {
	if primaryButton {
		r.pointerRepeat = armed && !canceled && clicks > 1
		r.keyRepeat = false
	}
}

// OnPanelKeyDown starts a keyboard activation, discarding any pointer release
// that missed the row. Enter clicks on keydown, Space only once on release.
func (r *ConfirmRepeat) OnPanelKeyDown(modsZero bool, key NavKey, repeat bool) {
	if modsZero && (key == KeyEnter || key == KeySpace) {
		r.pointerRepeat = false
		r.keyRepeat = key == KeyEnter && repeat
	}
}

// ConsumeRepeat reports whether the current activation should be suppressed due
// to either a pointer multi-click or keyboard auto-repeat, clearing keyRepeat.
func (r *ConfirmRepeat) ConsumeRepeat(releasedRepeat bool) bool {
	if releasedRepeat || r.keyRepeat {
		r.keyRepeat = false
		return true
	}
	return false
}

// SubmenuSearchState owns per-anchor focus-handoff state
// inside a searchable submenu panel.
type SubmenuSearchState struct {
	AnchorID       uint64
	Query          string // Optional caller snapshot. The input owns live text.
	autoFocused    bool
	releaseToPanel bool
}

// SyncAnchor resets the query and focus state whenever the submenu switches to
// a different opener item so sibling submenus never leak search queries.
func (s *SubmenuSearchState) SyncAnchor(anchorID uint64) {
	if s.AnchorID != anchorID {
		*s = SubmenuSearchState{AnchorID: anchorID}
	}
}

// OnClear keeps search focus ownership when the user clears the query via the
// clear button.
func (s *SubmenuSearchState) OnClear() {
	s.releaseToPanel = false
}

// OnFocusShortcut claims search focus ownership on '/' or Ctrl+F.
func (s *SubmenuSearchState) OnFocusShortcut() {
	s.releaseToPanel = false
}

// OnPanelNavKey releases focus to the submenu panel when the user navigates
// away from the search input with unmodified Down, Up, or Tab.
func (s *SubmenuSearchState) OnPanelNavKey(key NavKey, modsZero bool) {
	if !modsZero {
		return
	}
	switch key {
	case KeyDown, KeyUp, KeyTab:
		s.releaseToPanel = true
	}
}

// OnEscapeEmpty marks focus released back to the submenu panel after Escape is
// pressed on an already empty search query.
func (s *SubmenuSearchState) OnEscapeEmpty() {
	s.releaseToPanel = true
}

// OnInputPressed reclaims search focus ownership when the user clicks the input.
func (s *SubmenuSearchState) OnInputPressed() {
	s.releaseToPanel = false
}

// ShouldFocusInput reports whether the search input should receive focus at the
// end of this build pass (on initial submenu open, or to guard against pointer
// jiggle over the parent opener stealing focus back to the parent menu).
func (s *SubmenuSearchState) ShouldFocusInput(inputValid, inputFocused, anchorValid, anchorHovered, panelHovered bool) bool {
	if !s.autoFocused {
		s.autoFocused = true
		s.releaseToPanel = false
		return inputValid
	}
	return inputValid && inputFocused && anchorValid && anchorHovered && !panelHovered && !s.releaseToPanel
}
