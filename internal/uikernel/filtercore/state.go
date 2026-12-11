package filtercore

import (
	"fmt"
	"slices"
)

// State owns the UI-independent transient state of one filter editor instance:
// host source synchronization, click/cascading menu stage, pointer/keyboard
// cursor arbitration, focus recovery epochs, and reusable per-frame scratch.
type State struct {
	Open          bool
	KeepLayer     bool
	MenuStyle     MenuStyle
	Field         string
	FieldIndex    int
	ValueIndex    int
	FocusList     bool
	LastItem      bool
	Keyboard      bool
	PointerX      float32
	PointerY      float32
	PointerKnown  bool
	Stage         uint64
	ScrollStage   uint64
	ScrollIndex   int
	SourceEpoch   uint64
	FocusRemove   ConditionKey
	FocusAdd      bool
	FocusAddEpoch uint64
	Announcement  string
	Scratch       Scratch

	scope       string
	revision    uint64
	snapshot    []Condition
	snapshotNil bool
	initialized bool
	serial      uint64
}

// Sync reports a condition edit within the same host and whether the host
// switched scope or revision. External scope, revision, or value changes
// dismiss any open menu and advance SourceEpoch.
func (s *State) Sync(scope string, revision uint64, values ConditionCatalog) (conditionsEdited, sourceChanged bool) {
	sameHost := s.initialized && s.scope == scope && s.revision == revision
	if sameHost && sameConditions(s.snapshot, s.snapshotNil, values) {
		return false, false
	}
	sourceChanged = s.initialized && !sameHost
	s.Open = false
	s.Field = ""
	s.ReleaseMenuRows()
	s.scope = scope
	s.revision = revision
	s.snapshot = copyConditions(values)
	s.snapshotNil = values == nil || values.IsNil()
	s.initialized = true
	s.SourceEpoch++
	if sourceChanged {
		s.FocusAdd = false
		s.FocusRemove = ConditionKey{}
	}
	return sameHost, sourceChanged
}

// SyncMenuStyle reconciles the effective menu style for viewportWidth. When the
// effective style changes, it closes any open menu and requests Add-trigger
// focus recovery if the menu was open at build start.
func (s *State) SyncMenuStyle(requested MenuStyle, viewportWidth float32, wasOpen bool) MenuStyle {
	style := resolveMenuStyle(requested, viewportWidth)
	if s.MenuStyle != style {
		s.Open, s.Field, s.MenuStyle = false, "", style
		s.ReleaseMenuRows()
		if wasOpen {
			s.FocusAdd = true
			s.FocusAddEpoch = s.SourceEpoch
		}
	}
	return style
}

// ResetOnUnmount clears transient editor state and scratch buffers while
// advancing SourceEpoch so stale deferred callbacks from the unmounted tree
// cannot emit against a remounted instance.
func (s *State) ResetOnUnmount() {
	nextEpoch := s.SourceEpoch + 1
	*s = State{SourceEpoch: nextEpoch}
}

// ReleaseMenuRows detaches retained menu row scratch from State without
// mutating any slice still referenced by an exiting frame.
func (s *State) ReleaseMenuRows() {
	s.Scratch.rows = nil
}

// DiscardMenu removes the motion owner too, so an unavailable anchor
// cannot leave a panel painted for the duration of its exit transition.
func (s *State) DiscardMenu() {
	s.Open = false
	s.KeepLayer = false
	s.ReleaseMenuRows()
}

// Begin opens the click menu on the field list, optionally seeding focus on
// the last enabled field when triggered with Up arrow.
func (s *State) Begin(last bool) {
	s.Open = true
	s.Field = ""
	s.FieldIndex = 0
	s.LastItem = last
	s.FocusList = true
	s.Stage++
}

// Enter transitions the click menu into the choice list for fieldID.
func (s *State) Enter(fieldID string) {
	s.Field = fieldID
	s.ValueIndex = 0
	s.FocusList = true
	s.Stage++
}

// Back returns the click menu from a field's choice list to the field list.
func (s *State) Back() {
	s.Field = ""
	s.FocusList = true
	s.Stage++
}

// DismissToAdd closes the click menu and schedules focus recovery back to the
// Add trigger for the current SourceEpoch.
func (s *State) DismissToAdd() {
	s.Open = false
	s.ReleaseMenuRows()
	s.FocusAdd = true
	s.FocusAddEpoch = s.SourceEpoch
}

// ActiveIndexPtr returns a pointer to the currently active menu list cursor
// (FieldIndex on the field stage, ValueIndex on a field's choice stage).
func (s *State) ActiveIndexPtr() *int {
	if s.Field == "" {
		return &s.FieldIndex
	}
	return &s.ValueIndex
}

// ApplyPendingLastItem resolves a deferred Up-arrow open onto the last enabled
// row in rows.
func (s *State) ApplyPendingLastItem(rows []Row) {
	if s.LastItem {
		*s.ActiveIndexPtr() = lastEnabled(rows)
		s.LastItem = false
	}
}

// TrackPointer records the window pointer position and clears Keyboard mode
// whenever the pointer moves inside the window.
func (s *State) TrackPointer(x, y float32, inside bool) bool {
	moved := inside && (!s.PointerKnown || x != s.PointerX || y != s.PointerY)
	s.PointerX, s.PointerY, s.PointerKnown = x, y, inside
	if moved {
		s.Keyboard = false
	}
	return moved
}

// ConsumeScrollTarget reports whether the click-menu list should scroll the
// active index into view for the current stage and cursor position.
func (s *State) ConsumeScrollTarget() (index int, shouldScroll bool) {
	active := *s.ActiveIndexPtr()
	if s.ScrollStage != s.Stage || s.ScrollIndex != active {
		s.ScrollStage, s.ScrollIndex = s.Stage, active
		return active, active >= 0
	}
	return active, false
}

// CanEmit reports whether a mutation started in sourceEpoch is still eligible
// to emit a condition snapshot.
func (s *State) CanEmit(sourceEpoch uint64, effectiveDisabled, windowHidden bool) bool {
	return s.SourceEpoch == sourceEpoch && !effectiveDisabled && !windowHidden
}

// CommitEmit finishes the editor's internal state update before handing a
// detached condition snapshot to the host callback. It returns true when the
// caller should immediately focus the Add trigger.
func (s *State) CommitEmit(sourceEpoch uint64, announcement string, focusRemove ConditionKey, addFocusable bool) (focusAddNow bool) {
	s.Open = false
	s.Field = ""
	s.ReleaseMenuRows()
	s.FocusRemove = focusRemove
	s.Announcement = announcement
	if addFocusable {
		s.FocusAdd = true
		s.FocusAddEpoch = sourceEpoch
		return focusRemove == (ConditionKey{})
	}
	return false
}

// KeepActionFocus reports whether keyboard focus on a chip remove or clear
// action should be preserved across a same-host condition update.
func (s *State) KeepActionFocus(conditionsEdited bool) bool {
	return conditionsEdited && !s.FocusAdd
}

// ConsumeFocusRecovery decides whether post-render focus should land on a
// resolved chip/clear action or fall back to the Add trigger, then clears the
// one-shot focus recovery requests.
func (s *State) ConsumeFocusRecovery(conditionsEdited, sourceChanged, addDisabled, hidden, hasFocusAction, keepActionFocus, rootFocusWithin, addFocused bool) (focusAction, focusAdd bool) {
	validFocusAdd := s.FocusAdd && !sourceChanged && !addDisabled && !hidden &&
		(s.FocusAddEpoch == s.SourceEpoch || (conditionsEdited && s.FocusAddEpoch+1 == s.SourceEpoch))
	if hasFocusAction {
		focusAction = true
	} else if (validFocusAdd || (keepActionFocus && rootFocusWithin && !addFocused)) && !addDisabled && !hidden {
		focusAdd = true
	}
	s.FocusAdd = false
	s.FocusRemove = ConditionKey{}
	return focusAction, focusAdd
}

// TakeAnnouncement returns and clears any pending accessibility announcement.
func (s *State) TakeAnnouncement() string {
	msg := s.Announcement
	s.Announcement = ""
	return msg
}

func (s *State) nextID(values []Condition) string {
	for {
		s.serial++
		id := fmt.Sprintf("condition-%d", s.serial)
		if !slices.ContainsFunc(values, func(v Condition) bool { return v.ID == id }) {
			return id
		}
	}
}

// SelectValueByID resolves fieldID and optionID against live fields and
// conditions, re-verifies toolbar field editability (Choice kind, non-unary
// primary operator, at most one same-field condition with compatible operator),
// constructs only an explicit valid leaf choice, and preserves all other caller
// predicates, including invalid conditions requiring host review.
func (s *State) SelectValueByID(conditions ConditionCatalog, fields FieldCatalog, fieldID, optionID string) (next []Condition, fieldLabel, optionLabel string, ok bool) {
	fieldIndex := FindFieldIndex(fields, fieldID)
	f, op, _, _, _, editable := checkFieldEditable(fields, fieldIndex, conditions)
	if !editable {
		return nil, "", "", false
	}
	candidate := Condition{Field: f.ID, Operator: op.ID, Values: []string{optionID}}
	if predicateIssueForField(fields, fieldIndex, candidate, &s.Scratch) != nil {
		return nil, "", "", false
	}
	optionLabel = optionID
	for i := range fields.OptionCount(fieldIndex) {
		o := fields.OptionAt(fieldIndex, i)
		if o.ID == optionID && !o.Disabled {
			optionLabel = o.Label
			break
		}
	}
	out := copyConditions(conditions)
	for i, v := range out {
		if v.Field == f.ID {
			candidate.ID = v.ID
			out[i] = candidate
			return out, f.Label, optionLabel, true
		}
	}
	candidate.ID = f.ID
	for _, v := range out {
		if v.ID == candidate.ID {
			candidate.ID = s.nextID(out)
			break
		}
	}
	return append(out, candidate), f.Label, optionLabel, true
}

// RemoveCondition resolves key against live conditions, returns a detached
// condition snapshot with that element removed, and computes the neighbor key
// that should receive keyboard focus after removal.
func RemoveCondition(conditions ConditionCatalog, key ConditionKey) (next []Condition, neighbor ConditionKey, ok bool) {
	index := key.indexIn(conditions)
	if index < 0 {
		return nil, ConditionKey{}, false
	}
	out := slices.Delete(copyConditions(conditions), index, index+1)
	if len(out) > 0 {
		neighbor = keyAt(out, min(index, len(out)-1))
	}
	return out, neighbor, true
}
