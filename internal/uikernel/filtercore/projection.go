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
	availOptions    map[string]bool
	seenOccurrences map[string]int
	fieldIndex      map[string]int
	optionLabels    map[string]string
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

func (sc *Scratch) takeStringMap(slot *map[string]string, hint int) map[string]string {
	m := *slot
	if m == nil {
		m = make(map[string]string, min(hint, maxReusableEntries))
	} else {
		clear(m)
	}
	*slot = nil
	return m
}

func (sc *Scratch) releaseStringMap(slot *map[string]string, m map[string]string) {
	if len(m) > maxReusableEntries {
		*slot = nil
		return
	}
	clear(m)
	*slot = m
}

func buildFieldIndex(fields FieldCatalog, scratch *Scratch) (map[string]int, func()) {
	if fields == nil || fields.FieldCount() <= linearScanThreshold {
		return nil, func() {}
	}
	n := fields.FieldCount()
	var m map[string]int
	var release func()
	if scratch != nil {
		m = scratch.takeIntMap(&scratch.fieldIndex, n)
		release = func() { scratch.releaseIntMap(&scratch.fieldIndex, m) }
	} else {
		m = make(map[string]int, n)
		release = func() {}
	}
	for i := range n {
		id := fields.FieldAt(i).ID
		if _, exists := m[id]; !exists {
			m[id] = i
		}
	}
	return m, release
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

// FieldHint describes a field row's trailing hint and disabled state.
type FieldHint struct {
	LocaleKey string
	Summary   string
	Disabled  bool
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
	if count > 1 {
		return f, Operator{}, existing, count, "filterDuplicateField", false
	}
	var ok bool
	op, ok = primaryOperator(fields, fieldIndex)
	if f.Kind != KindChoice || !ok || op.Unary {
		return f, op, existing, count, "filterFiniteChoices", false
	}
	if count == 1 && existing.Operator != op.ID {
		return f, op, existing, count, "filterDifferentOperator", false
	}
	return f, op, existing, count, "", true
}

// ComputeFieldHint determines whether fields[fieldIndex] can be edited via the
// finite-choice menu and computes its trailing hint or localized disabled key.
func ComputeFieldHint(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog, unavailableText string, scratch *Scratch) FieldHint {
	_, _, existing, count, localeKey, editable := checkFieldEditable(fields, fieldIndex, conditions)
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
		if cap(prev) <= maxReusableEntries {
			return prev[:0], true
		}
		scratch.rows = nil
	} else if scratch != nil {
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
func ProjectFieldRows(fields FieldCatalog, conditions ConditionCatalog, effectiveDisabled bool, unavailableText string, scratch *Scratch) []Row {
	if fields == nil {
		if scratch != nil {
			scratch.rows = nil
		}
		return nil
	}
	n := fields.FieldCount()
	rows, keep := allocRows(scratch, n)
	for i := range n {
		f := fields.FieldAt(i)
		hint := ComputeFieldHint(fields, i, conditions, unavailableText, scratch)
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

// ProjectValueRows projects the options of fields[fieldIndex] into menu rows,
// reusing bounded scratch storage when provided.
func ProjectValueRows(fields FieldCatalog, fieldIndex int, conditions ConditionCatalog, parentDisabled bool, scratch *Scratch) []Row {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		if scratch != nil {
			scratch.rows = nil
		}
		return nil
	}
	f := fields.FieldAt(fieldIndex)
	current, _ := FieldCondition(conditions, f.ID)
	n := fields.OptionCount(fieldIndex)
	rows, keep := allocRows(scratch, n)
	for i := range n {
		rows = append(rows, BuildValueRow(fields.OptionAt(fieldIndex, i), i, current, parentDisabled))
	}
	storeRows(scratch, rows, keep)
	return rows
}

// Chip is a UI-independent active filter chip projection.
type Chip struct {
	Key            ConditionKey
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

	fieldMap, releaseFields := buildFieldIndex(fields, scratch)
	defer releaseFields()

	var issues []*Issue
	keepIssues := scratch != nil && n <= maxReusableEntries
	if keepIssues && cap(scratch.issues) >= n && cap(scratch.issues) <= maxReusableEntries {
		issues = scratch.issues[:n]
		clear(issues)
	} else if scratch != nil {
		issues = make([]*Issue, n)
	}
	validateConditionsWithFields(fields, conditions, fieldMap, scratch, func(index int, issue *Issue) {
		if issues == nil {
			issues = make([]*Issue, n)
		}
		issues[index] = issue
	})

	var chips []Chip
	keepChips := scratch != nil && n <= maxReusableEntries
	if keepChips && cap(scratch.chips) <= maxReusableEntries {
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
		if fieldIdx >= 0 {
			fieldLabel = fields.FieldAt(fieldIdx).Label
		}
		var issue *Issue
		if issues != nil {
			issue = issues[i]
		}
		rawSummary, displaySummary := valueSummaries(fields, fieldIdx, v, unavailableText, scratch)
		chips = append(chips, Chip{
			Key:            ConditionKey{ID: v.ID, Occurrence: occ},
			FieldIndex:     fieldIdx,
			FieldLabel:     fieldLabel,
			RawSummary:     rawSummary,
			DisplaySummary: displaySummary,
			Issue:          issue,
		})
	}

	if scratch != nil {
		if keepIssues && cap(issues) <= maxReusableEntries {
			clear(issues)
			scratch.issues = issues[:0]
		} else {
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
