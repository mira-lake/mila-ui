package filtercore

const maxReusableEntries = 256

// Scratch holds reusable per-frame working storage owned by one filter State
// across builds. Maps and slices stay bounded at maxReusableEntries and are
// cleared or detached when inactive so host strings and oversized buffers are
// never pinned across frames or bursts.
type Scratch struct {
	seenIDs         map[string]bool
	seenFields      map[string]bool
	seenValues      map[string]bool
	seenOccurrences map[string]int
	fieldIndex      map[string]int
	optionIndex     map[string]int
	fieldConds      map[string]int
	issues          []*Issue
	chips           []Chip
	rows            []Row
	parts           []string
}

func (sc *Scratch) takeBoolMap(slot *map[string]bool, hint int) map[string]bool {
	m := *slot
	if m == nil {
		m = make(map[string]bool, min(hint, maxReusableEntries))
	} else {
		clear(m)
	}
	*slot = nil
	return m
}

func (sc *Scratch) releaseBoolMap(slot *map[string]bool, m map[string]bool) {
	if len(m) > maxReusableEntries {
		*slot = nil
		return
	}
	clear(m)
	*slot = m
}

func (sc *Scratch) takeIntMap(slot *map[string]int, hint int) map[string]int {
	m := *slot
	if m == nil {
		m = make(map[string]int, min(hint, maxReusableEntries))
	} else {
		clear(m)
	}
	*slot = nil
	return m
}

func (sc *Scratch) releaseIntMap(slot *map[string]int, m map[string]int) {
	if len(m) > maxReusableEntries {
		*slot = nil
		return
	}
	clear(m)
	*slot = m
}

func buildFieldIndex(fields FieldCatalog, scratch *Scratch) map[string]int {
	if fields == nil || fields.FieldCount() <= linearScanThreshold {
		return nil
	}
	n := fields.FieldCount()
	var m map[string]int
	if scratch != nil {
		m = scratch.takeIntMap(&scratch.fieldIndex, n)
	} else {
		m = make(map[string]int, n)
	}
	for i := range n {
		id := fields.FieldAt(i).ID
		if _, exists := m[id]; !exists {
			m[id] = i
		}
	}
	return m
}

func lookupFieldIndex(fields FieldCatalog, id string, fieldMap map[string]int) int {
	if fieldMap != nil {
		if idx, ok := fieldMap[id]; ok {
			return idx
		}
		return -1
	}
	return FindFieldIndex(fields, id)
}

// buildFieldCondIndex maps each field ID present in conditions to its single
// condition index (>= 0), or to -1 when more than one condition targets it.
func buildFieldCondIndex(conditions ConditionCatalog, scratch *Scratch) map[string]int {
	n := conditions.ConditionCount()
	var m map[string]int
	if scratch != nil {
		m = scratch.takeIntMap(&scratch.fieldConds, n)
	} else {
		m = make(map[string]int, n)
	}
	for i := range n {
		fid := conditions.ConditionAt(i).Field
		if _, exists := m[fid]; exists {
			m[fid] = -1
		} else {
			m[fid] = i
		}
	}
	return m
}

// FieldHint describes a field row's trailing hint and disabled state.
type FieldHint struct {
	LocaleKey string
	Summary   string
	Disabled  bool
}

// checkFieldEditableWith evaluates toolbar editability using pre-resolved
// condition state so batch field projection and single-field checks share one
// source of truth.
func checkFieldEditableWith(fields FieldCatalog, fieldIndex int, existing Condition, count int) (f FieldMeta, op Operator, localeKey string, editable bool) {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return FieldMeta{}, Operator{}, "filterFiniteChoices", false
	}
	f = fields.FieldAt(fieldIndex)
	if count > 1 {
		return f, Operator{}, "filterDuplicateField", false
	}
	var ok bool
	op, ok = primaryOperator(fields, fieldIndex)
	if f.Kind != KindChoice || !ok || op.Unary {
		return f, op, "filterFiniteChoices", false
	}
	if count == 1 && existing.Operator != op.ID {
		return f, op, "filterDifferentOperator", false
	}
	return f, op, "", true
}

// checkFieldEditable is the single source of truth shared by menu presentation
// and live leaf dispatch: toolbar editing requires a Choice field with a
// non-unary primary operator and at most one existing condition using that
// operator.
func checkFieldEditable(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog) (f FieldMeta, op Operator, existing Condition, count int, localeKey string, editable bool) {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return FieldMeta{}, Operator{}, Condition{}, 0, "filterFiniteChoices", false
	}
	f = fields.FieldAt(fieldIndex)
	existing, count = FieldCondition(conditions, f.ID)
	f, op, localeKey, editable = checkFieldEditableWith(fields, fieldIndex, existing, count)
	return f, op, existing, count, localeKey, editable
}

func computeFieldHintWith(fields FieldCatalog, fieldIndex int, existing Condition, count int, unavailableText string, scratch *Scratch) FieldHint {
	_, _, localeKey, editable := checkFieldEditableWith(fields, fieldIndex, existing, count)
	if !editable {
		return FieldHint{LocaleKey: localeKey, Disabled: true}
	}
	if count == 1 {
		return FieldHint{
			Summary: valueSummary(fields, fieldIndex, existing, unavailableText, scratch),
		}
	}
	return FieldHint{}
}

// ComputeFieldHint determines whether fields[fieldIndex] can be edited via the
// finite-choice menu and computes its trailing hint or localized disabled key.
func ComputeFieldHint(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog, unavailableText string, scratch *Scratch) FieldHint {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return FieldHint{LocaleKey: "filterFiniteChoices", Disabled: true}
	}
	existing, count := FieldCondition(conditions, fields.FieldAt(fieldIndex).ID)
	return computeFieldHintWith(fields, fieldIndex, existing, count, unavailableText, scratch)
}

// Row is a UI-independent menu row projection for either a field list or a
// field's choice option list. SourceIndex identifies the originating field or
// option index so callers can resolve optional visual glyphs without copying.
type Row struct {
	ID            string
	Label         string
	Hint          string
	HintLocaleKey string
	SourceIndex   int
	Disabled      bool
	Selected      bool
}

// BuildValueRow builds one choice option Row against current.
func BuildValueRow(opt Option, sourceIndex int, current Condition, parentDisabled bool) Row {
	return Row{
		ID:          opt.ID,
		Label:       opt.Label,
		Hint:        opt.Hint,
		SourceIndex: sourceIndex,
		Selected:    len(current.Values) == 1 && current.Values[0] == opt.ID,
		Disabled:    parentDisabled || opt.Disabled,
	}
}

func allocRows(scratch *Scratch, n int) (rows []Row, keepInScratch bool) {
	if n == 0 {
		if scratch != nil {
			// Detach without mutating any slice still read by an exiting frame.
			scratch.rows = nil
		}
		return nil, false
	}
	if scratch != nil && n <= maxReusableEntries {
		prev := scratch.rows
		if cap(prev) >= n && cap(prev) <= maxReusableEntries {
			return prev[:0], true
		}
		scratch.rows = nil
		return make([]Row, 0, n), true
	}
	if scratch != nil {
		scratch.rows = nil
	}
	return make([]Row, 0, n), false
}

func storeRows(scratch *Scratch, rows []Row, keep bool) {
	if scratch == nil {
		return
	}
	if !keep || cap(rows) > maxReusableEntries {
		scratch.rows = nil
		return
	}
	if len(rows) < len(scratch.rows) {
		clear(scratch.rows[len(rows):])
	}
	scratch.rows = rows
}

// ProjectFieldRows projects all filter fields into menu rows, reusing bounded
// scratch storage when provided.
//
// The returned slice borrows scratch storage until the next row projection on
// the same Scratch (or ReleaseMenuRows).
func ProjectFieldRows(fields FieldCatalog, conditions ConditionCatalog, effectiveDisabled bool, unavailableText string, scratch *Scratch) []Row {
	if fields == nil {
		if scratch != nil {
			scratch.rows = nil
		}
		return nil
	}
	n := fields.FieldCount()
	condCount := 0
	if conditions != nil {
		condCount = conditions.ConditionCount()
	}
	var condStats map[string]int
	if n > 1 && condCount > 0 && (n > linearScanThreshold || condCount > linearScanThreshold) {
		condStats = buildFieldCondIndex(conditions, scratch)
	}
	if condStats != nil && scratch != nil {
		defer scratch.releaseIntMap(&scratch.fieldConds, condStats)
	}
	rows, keep := allocRows(scratch, n)
	for i := range n {
		f := fields.FieldAt(i)
		var hint FieldHint
		if condStats == nil {
			hint = ComputeFieldHint(fields, i, conditions, unavailableText, scratch)
		} else {
			var existing Condition
			count := 0
			if idx, ok := condStats[f.ID]; ok {
				if idx < 0 {
					count = 2
				} else {
					count = 1
					existing = conditions.ConditionAt(idx)
				}
			}
			hint = computeFieldHintWith(fields, i, existing, count, unavailableText, scratch)
		}
		rows = append(rows, Row{
			ID:            f.ID,
			Label:         f.Label,
			Hint:          hint.Summary,
			HintLocaleKey: hint.LocaleKey,
			SourceIndex:   i,
			Disabled:      hint.Disabled || effectiveDisabled,
		})
	}
	storeRows(scratch, rows, keep)
	return rows
}

// ValueContext resolves the current predicate and editability without
// formatting a field summary or scanning options.
func ValueContext(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog) (Condition, int, bool) {
	_, _, existing, count, _, editable := checkFieldEditable(fields, fieldIndex, conditions)
	return existing, count, editable
}

func editableChoice(fields FieldCatalog, index int, v Condition) bool {
	if fields == nil || index < 0 || index >= fields.FieldCount() {
		return false
	}
	return choiceOperand(fields, index, fields.FieldAt(index), v)
}

func choiceOperand(fields FieldCatalog, index int, f FieldMeta, v Condition) bool {
	if f.Kind != KindChoice || f.ID == "" || f.ID != v.Field {
		return false
	}
	op, ok := findOperator(fields, index, v.Operator)
	return ok && !op.Unary
}

// EditableField resolves one live chip and its value-taking operator together.
func (k ConditionKey) EditableField(fields FieldCatalog, conditions ConditionCatalog) (string, bool) {
	i := k.indexIn(conditions)
	if i < 0 {
		return "", false
	}
	v := conditions.ConditionAt(i)
	return v.Field, editableChoice(fields, FindFieldIndex(fields, v.Field), v)
}

// ValueContext limits an edit to one chip. A zero key uses the Add menu's field rules.
func (k ConditionKey) ValueContext(fields FieldCatalog, index int, conditions ConditionCatalog) (Condition, int, bool) {
	if k.Occurrence == 0 {
		return ValueContext(fields, index, conditions)
	}
	i := k.indexIn(conditions)
	if i < 0 {
		return Condition{}, 0, false
	}
	v := conditions.ConditionAt(i)
	return v, 1, editableChoice(fields, index, v)
}

// ProjectValueRows projects the options of fields[fieldIndex] into menu rows,
// deduplicating ambiguous repeated option IDs into a single disabled,
// unselected row at their first occurrence.
//
// The returned slice borrows scratch storage until the next row projection on
// the same Scratch (or ReleaseMenuRows).
func ProjectValueRows(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog, parentDisabled bool, scratch *Scratch) []Row {
	current, count, editable := ValueContext(fields, fieldIndex, conditions)
	if !editable || count != 1 {
		current = Condition{}
	}
	return ProjectOptions(fields, fieldIndex, current, parentDisabled, scratch)
}

// ProjectOptions builds choice rows for an already resolved condition.
func ProjectOptions(fields FieldCatalog, fieldIndex int, current Condition, parentDisabled bool, scratch *Scratch) []Row {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		if scratch != nil {
			scratch.rows = nil
		}
		return nil
	}
	if current.Text != "" {
		current = Condition{}
	}
	n := fields.OptionCount(fieldIndex)
	rows, keep := allocRows(scratch, n)
	if n <= linearScanThreshold {
		for i := range n {
			opt := fields.OptionAt(fieldIndex, i)
			seenBefore := false
			for j := range i {
				if fields.OptionAt(fieldIndex, j).ID == opt.ID {
					seenBefore = true
					break
				}
			}
			if seenBefore {
				continue
			}
			dupAfter := false
			for j := i + 1; j < n; j++ {
				if fields.OptionAt(fieldIndex, j).ID == opt.ID {
					dupAfter = true
					break
				}
			}
			if dupAfter {
				rows = append(rows, Row{
					ID:          opt.ID,
					Label:       opt.Label,
					Hint:        opt.Hint,
					SourceIndex: i,
					Disabled:    true,
					Selected:    false,
				})
				continue
			}
			rows = append(rows, BuildValueRow(opt, i, current, parentDisabled))
		}
	} else {
		optIdx := buildOptionIndex(fields, fieldIndex, scratch)
		if scratch != nil {
			defer scratch.releaseIntMap(&scratch.optionIndex, optIdx)
		}
		for i := range n {
			opt := fields.OptionAt(fieldIndex, i)
			v := optIdx[opt.ID]
			switch {
			case v == i:
				rows = append(rows, BuildValueRow(opt, i, current, parentDisabled))
			case v == -(i + 1):
				rows = append(rows, Row{
					ID:          opt.ID,
					Label:       opt.Label,
					Hint:        opt.Hint,
					SourceIndex: i,
					Disabled:    true,
					Selected:    false,
				})
			}
		}
	}
	storeRows(scratch, rows, keep)
	return rows
}

// Chip is a UI-independent active filter chip projection.
type Chip struct {
	Key            ConditionKey
	Editable       bool
	FieldIndex     int
	FieldLabel     string
	RawSummary     string
	DisplaySummary string
	Issue          *Issue
}

// ProjectChips validates conditions and projects each condition into a Chip
// with stable duplicate-safe ConditionKey, resolved field label, diagnostic
// raw summary, and display summary, reusing bounded scratch storage when
// provided.
func ProjectChips(fields FieldCatalog, conditions ConditionCatalog, unavailableText string, scratch *Scratch) []Chip {
	return ProjectChipsWithLabels(fields, conditions, unavailableText, scratch, nil)
}

type optionKey struct {
	condition       ConditionKey
	field           FieldMeta
	operator, value string
}

// ChipLabels remembers displayed names only for options still in the selection.
type ChipLabels map[optionKey]string

// ProjectChipsWithLabels carries forward option names for missing selections
// within one dataset. A nil history disables name retention.
func ProjectChipsWithLabels(fields FieldCatalog, conditions ConditionCatalog, unavailableText string, scratch *Scratch, history *ChipLabels) []Chip {
	var previous, next ChipLabels
	if history != nil {
		previous = *history
		*history = nil
	}

	if conditions == nil {
		if scratch != nil {
			scratch.chips = nil
		}
		return nil
	}
	n := conditions.ConditionCount()
	if n == 0 {
		if scratch != nil {
			scratch.chips = nil
		}
		return nil
	}

	fieldMap := buildFieldIndex(fields, scratch)
	if fieldMap != nil && scratch != nil {
		defer scratch.releaseIntMap(&scratch.fieldIndex, fieldMap)
	}

	var issues []*Issue
	keepIssues := scratch != nil && n <= maxReusableEntries
	if keepIssues && cap(scratch.issues) >= n && cap(scratch.issues) <= maxReusableEntries {
		issues = scratch.issues[:n]
		clear(issues)
	}
	validateConditionsWithFields(fields, conditions, fieldMap, scratch, func(index int, issue *Issue) {
		if issues == nil {
			issues = make([]*Issue, n)
		}
		issues[index] = issue
	})

	var chips []Chip
	keepChips := scratch != nil && n <= maxReusableEntries
	if keepChips && cap(scratch.chips) >= n && cap(scratch.chips) <= maxReusableEntries {
		chips = scratch.chips[:0]
	} else {
		if scratch != nil {
			scratch.chips = nil
		}
		chips = make([]Chip, 0, n)
	}

	var seen map[string]int
	if n > linearScanThreshold {
		if scratch != nil {
			seen = scratch.takeIntMap(&scratch.seenOccurrences, n)
			defer scratch.releaseIntMap(&scratch.seenOccurrences, seen)
		} else {
			seen = make(map[string]int, n)
		}
	}

	for i := range n {
		v := conditions.ConditionAt(i)
		occ := 1
		if seen != nil {
			seen[v.ID]++
			occ = seen[v.ID]
		} else {
			for j := range i {
				if conditions.ConditionAt(j).ID == v.ID {
					occ++
				}
			}
		}
		fieldIdx := lookupFieldIndex(fields, v.Field, fieldMap)
		fieldLabel := v.Field
		var field FieldMeta
		if fieldIdx >= 0 {
			field = fields.FieldAt(fieldIdx)
			fieldLabel = field.Label
		}
		var issue *Issue
		if issues != nil {
			issue = issues[i]
		}
		key := ConditionKey{ID: v.ID, Occurrence: occ}
		var remember func(string, string) string
		if history != nil && fieldIdx >= 0 && (issue == nil || issue == IssueUnavailableValue) {
			remember = func(id, label string) string {
				k := optionKey{key, field, v.Operator, id}
				if label == "" {
					label = previous[k]
				}
				if label != "" {
					if next == nil {
						next = make(ChipLabels, n)
					}
					next[k] = label
				}
				return label
			}
		}
		rawSummary, displaySummary := valueSummaries(fields, fieldIdx, v, unavailableText, scratch, remember)
		chips = append(chips, Chip{
			Key:            key,
			Editable:       choiceOperand(fields, fieldIdx, field, v),
			FieldIndex:     fieldIdx,
			FieldLabel:     fieldLabel,
			RawSummary:     rawSummary,
			DisplaySummary: displaySummary,
			Issue:          issue,
		})
	}

	if history != nil {
		*history = next
	}
	if scratch != nil {
		if issues != nil {
			if keepIssues && cap(issues) <= maxReusableEntries {
				clear(issues)
				scratch.issues = issues[:0]
			} else {
				scratch.issues = nil
			}
		} else if cap(scratch.issues) > maxReusableEntries {
			scratch.issues = nil
		}
		if keepChips && cap(chips) <= maxReusableEntries {
			if len(chips) < len(scratch.chips) {
				clear(scratch.chips[len(chips):])
			}
			scratch.chips = chips
		} else {
			scratch.chips = nil
		}
	}
	return chips
}
