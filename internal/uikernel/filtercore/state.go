package filtercore

import "strconv"

// State owns the UI-independent transient state of one filter editor instance:
// host source synchronization, click/cascading menu stage, pointer cursor
// arbitration, focus recovery epochs, and reusable per-frame scratch.
type State struct {
	Open         bool
	MenuStyle    MenuStyle
	Field        string
	ReturnField  string
	FieldIndex   int
	ValueIndex   int
	FocusList    bool
	LastItem     bool
	PointerX     float32
	PointerY     float32
	PointerKnown bool
	Stage        uint64
	ScrollStage  uint64
	ScrollIndex  int
	SourceEpoch  uint64
	FocusRemove  ConditionKey
	Announcement string
	Scratch      Scratch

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
	s.ReturnField = ""
	s.ReleaseMenuRows()
	s.scope = scope
	s.revision = revision
	s.snapshot = copyConditions(values)
	s.snapshotNil = values == nil || values.IsNil()
	s.initialized = true
	s.SourceEpoch++
	if sourceChanged {
		s.FocusRemove = ConditionKey{}
	}
	return sameHost, sourceChanged
}

// SyncMenuStyle reconciles the effective menu style for viewportWidth. When the
// effective style changes, it closes any open menu.
func (s *State) SyncMenuStyle(requested MenuStyle, viewportWidth float32) MenuStyle {
	style := resolveMenuStyle(requested, viewportWidth)
	if s.MenuStyle != style {
		s.Open, s.Field, s.ReturnField, s.MenuStyle = false, "", "", style
		s.ReleaseMenuRows()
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

// DiscardMenu closes the open menu and releases retained row scratch.
func (s *State) DiscardMenu() {
	s.Open = false
	s.Field = ""
	s.ReturnField = ""
	s.ReleaseMenuRows()
}

// Begin opens the click menu on the field list, optionally seeding focus on
// the last enabled field when triggered with Up arrow.
func (s *State) Begin(last bool) {
	s.Open = true
	s.Field = ""
	s.ReturnField = ""
	s.FieldIndex = 0
	s.LastItem = last
	s.FocusList = true
	s.Stage++
}

// Enter transitions the click menu into the choice list for fieldID.
func (s *State) Enter(fieldID string) {
	s.Field = fieldID
	s.ReturnField = ""
	s.ValueIndex = 0
	s.FocusList = true
	s.Stage++
}

// Back returns the click menu from a field's choice list to the field list,
// remembering the field ID so returning survives host field reorders.
func (s *State) Back() {
	if s.Field != "" {
		s.ReturnField = s.Field
	}
	s.Field = ""
	s.FocusList = true
	s.Stage++
}

// DismissToAdd closes the click menu and clears active stage state.
func (s *State) DismissToAdd() {
	s.Open = false
	s.Field = ""
	s.ReturnField = ""
	s.ReleaseMenuRows()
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

// ApplyPendingReturnField resolves a pending return from a value stage back to
// the same field ID in rows, falling back to the nearest enabled field when
// the original field is absent or disabled.
func (s *State) ApplyPendingReturnField(rows []Row) {
	if s.Field != "" || s.ReturnField == "" {
		return
	}
	id := s.ReturnField
	s.ReturnField = ""
	if idx := IndexByEnabledID(rows, id); idx >= 0 {
		s.FieldIndex = idx
		return
	}
	s.FieldIndex = NearestEnabled(rows, s.FieldIndex)
}

// TrackPointer records the window pointer position and reports whether the
// pointer moved inside the window.
func (s *State) TrackPointer(x, y float32, inside bool) bool {
	moved := inside && (!s.PointerKnown || x != s.PointerX || y != s.PointerY)
	s.PointerX, s.PointerY, s.PointerKnown = x, y, inside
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
func (s *State) CommitEmit(announcement string, focusRemove ConditionKey, addFocusable bool) (focusAddNow bool) {
	s.Open = false
	s.Field = ""
	s.ReturnField = ""
	s.ReleaseMenuRows()
	s.FocusRemove = focusRemove
	s.Announcement = announcement
	return addFocusable && focusRemove == (ConditionKey{})
}

// TakeAnnouncement returns and clears any pending accessibility announcement.
func (s *State) TakeAnnouncement() string {
	msg := s.Announcement
	s.Announcement = ""
	return msg
}

func (s *State) nextID(values []Condition) string {
	if len(values) <= linearScanThreshold {
		for {
			s.serial++
			id := "condition-" + strconv.FormatUint(s.serial, 10)
			used := false
			for i := range values {
				if values[i].ID == id {
					used = true
					break
				}
			}
			if !used {
				return id
			}
		}
	}
	used := s.Scratch.takeBoolMap(&s.Scratch.seenIDs, len(values))
	defer s.Scratch.releaseBoolMap(&s.Scratch.seenIDs, used)
	for i := range values {
		used[values[i].ID] = true
	}
	for {
		s.serial++
		id := "condition-" + strconv.FormatUint(s.serial, 10)
		if !used[id] {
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
	return s.SelectTargetValue(ConditionKey{}, conditions, fields, fieldID, optionID)
}

// SelectTargetValue resolves the target against live data before replacing its value.
// A zero key retains field-level Add behavior.
func (s *State) SelectTargetValue(key ConditionKey, conditions ConditionCatalog, fields FieldCatalog, fieldID, optionID string) (next []Condition, fieldLabel, optionLabel string, ok bool) {
	fieldIndex := FindFieldIndex(fields, fieldID)
	if fieldIndex < 0 {
		return nil, "", "", false
	}
	f := fields.FieldAt(fieldIndex)
	target := -1
	var operator string
	if key.Occurrence > 0 {
		target = key.indexIn(conditions)
		if target < 0 {
			return nil, "", "", false
		}
		v := conditions.ConditionAt(target)
		if !choiceOperand(fields, fieldIndex, f, v) {
			return nil, "", "", false
		}
		operator = v.Operator
	} else {
		_, op, _, _, _, editable := checkFieldEditable(fields, fieldIndex, conditions)
		if !editable {
			return nil, "", "", false
		}
		operator = op.ID
	}
	candidate := Condition{Field: f.ID, Operator: operator, Values: []string{optionID}}
	if predicateIssueForField(fields, fieldIndex, candidate, &s.Scratch) != nil {
		return nil, "", "", false
	}
	optionLabel = optionID
	if o, found := findUniqueOption(fields, fieldIndex, optionID); found && !o.Disabled {
		optionLabel = o.Label
	}
	out := copyConditions(conditions)
	for i, v := range out {
		if i == target || (target < 0 && v.Field == f.ID) {
			candidate.ID = v.ID
			out[i] = candidate
			return out, f.Label, optionLabel, true
		}
	}
	if f.ID == "" {
		candidate.ID = s.nextID(out)
	} else {
		candidate.ID = f.ID
		for _, v := range out {
			if v.ID == candidate.ID {
				candidate.ID = s.nextID(out)
				break
			}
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
	out := copyConditions(conditions)
	copy(out[index:], out[index+1:])
	out[len(out)-1] = Condition{}
	out = out[:len(out)-1]
	if len(out) > 0 {
		neighbor = keyAt(out, min(index, len(out)-1))
	}
	return out, neighbor, true
}
