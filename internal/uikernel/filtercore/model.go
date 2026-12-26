package filtercore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Kind describes stored condition values. Choice supports toolbar editing;
// other kinds are validated and preserved for host-owned editing.
type Kind uint8

const (
	// KindText stores a nonblank string.
	KindText Kind = iota
	// KindChoice stores one stable option ID and supports toolbar editing.
	KindChoice
	// KindMultiple stores one or more stable option IDs.
	KindMultiple
	// KindDate stores an ISO civil date, without timezone conversion.
	KindDate
)

// MenuStyle selects field-to-value navigation without changing condition data.
type MenuStyle uint8

const (
	// ClickMenu enters a field's values in place after a click or keyboard action.
	ClickMenu MenuStyle = iota
	// CascadingMenu keeps fields visible and opens an adjacent native submenu.
	// Windows narrower than 800 DIP use ClickMenu so both levels remain usable.
	CascadingMenu
)

// Option is a UI-independent stable choice value with a caller-provided label.
// ID must be unique within a field; different fields may reuse the same ID.
type Option struct {
	ID       string
	Label    string
	Hint     string
	Disabled bool
}

// Operator is a host-defined predicate identifier. Unary operators take no value.
type Operator struct {
	ID    string
	Label string
	Unary bool
}

// FieldMeta carries the UI-independent metadata for one filter field.
type FieldMeta struct {
	ID              string
	Label           string
	Kind            Kind
	DefaultOperator string
}

// FieldCatalog provides zero-copy indexed access to host filter fields,
// operators, and options without allocating mirror slices per frame.
type FieldCatalog interface {
	FieldCount() int
	FieldAt(fieldIndex int) FieldMeta
	OperatorCount(fieldIndex int) int
	OperatorAt(fieldIndex, opIndex int) Operator
	OptionCount(fieldIndex int) int
	OptionAt(fieldIndex, optIndex int) Option
}

// Condition is a UI-independent committed predicate snapshot.
type Condition struct {
	ID       string
	Field    string
	Operator string
	Text     string
	Values   []string
}

// ConditionCatalog provides zero-copy indexed access to caller-owned
// conditions while preserving the distinction between nil and empty slices.
type ConditionCatalog interface {
	ConditionCount() int
	ConditionAt(i int) Condition
	IsNil() bool
}

// ConditionKey uniquely identifies a rendered chip by condition ID and
// 1-based duplicate occurrence so removal resolves safely across in-place
// host edits.
type ConditionKey struct {
	ID         string
	Occurrence int
}

// indexIn resolves the chip's ID and occurrence after any in-place host edits.
func (k ConditionKey) indexIn(conditions ConditionCatalog) int {
	if conditions == nil || k.Occurrence <= 0 {
		return -1
	}
	occurrence := 0
	for i := range conditions.ConditionCount() {
		if conditions.ConditionAt(i).ID == k.ID {
			occurrence++
			if occurrence == k.Occurrence {
				return i
			}
		}
	}
	return -1
}

func keyAt(conditions []Condition, index int) ConditionKey {
	if index < 0 || index >= len(conditions) {
		return ConditionKey{}
	}
	key := ConditionKey{ID: conditions[index].ID}
	for _, v := range conditions[:index+1] {
		if v.ID == key.ID {
			key.Occurrence++
		}
	}
	return key
}

// FindFieldIndex returns the first index in fields matching id, or -1 if absent.
func FindFieldIndex(fields FieldCatalog, id string) int {
	if fields == nil {
		return -1
	}
	for i := range fields.FieldCount() {
		if fields.FieldAt(i).ID == id {
			return i
		}
	}
	return -1
}

func findOperator(fields FieldCatalog, fieldIndex int, id string) (Operator, bool) {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return Operator{}, false
	}
	for i := range fields.OperatorCount(fieldIndex) {
		op := fields.OperatorAt(fieldIndex, i)
		if op.ID == id {
			return op, true
		}
	}
	return Operator{}, false
}

func primaryOperator(fields FieldCatalog, fieldIndex int) (Operator, bool) {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return Operator{}, false
	}
	f := fields.FieldAt(fieldIndex)
	if f.DefaultOperator != "" {
		return findOperator(fields, fieldIndex, f.DefaultOperator)
	}
	if fields.OperatorCount(fieldIndex) > 0 {
		return fields.OperatorAt(fieldIndex, 0), true
	}
	return Operator{}, false
}

// FieldCondition returns the last condition targeting fieldID together with
// the total number of conditions targeting fieldID.
func FieldCondition(conditions ConditionCatalog, fieldID string) (Condition, int) {
	if conditions == nil {
		return Condition{}, 0
	}
	var result Condition
	n := 0
	for i := range conditions.ConditionCount() {
		v := conditions.ConditionAt(i)
		if v.Field == fieldID {
			result = v
			n++
		}
	}
	return result, n
}

func cloneCondition(v Condition) Condition {
	v.Values = kernelbase.StringsClone(v.Values)
	return v
}

func copyConditions(conditions ConditionCatalog) []Condition {
	if conditions == nil || conditions.IsNil() {
		return nil
	}
	n := conditions.ConditionCount()
	out := make([]Condition, n)
	for i := range n {
		out[i] = cloneCondition(conditions.ConditionAt(i))
	}
	return out
}

func sameConditions(a []Condition, aNil bool, b ConditionCatalog) bool {
	bNil := b == nil || b.IsNil()
	if aNil != bNil {
		return false
	}
	if b == nil {
		return len(a) == 0
	}
	if len(a) != b.ConditionCount() {
		return false
	}
	for i := range a {
		x, y := a[i], b.ConditionAt(i)
		if x.ID != y.ID || x.Field != y.Field || x.Operator != y.Operator || x.Text != y.Text ||
			(x.Values == nil) != (y.Values == nil) || !kernelbase.StringsEqual(x.Values, y.Values) {
			return false
		}
	}
	return true
}

// valueSummary keeps raw IDs for diagnostics when unavailable is empty.
func valueSummary(fields FieldCatalog, fieldIndex int, v Condition, unavailable string, scratch *Scratch) string {
	raw, display := valueSummaries(fields, fieldIndex, v, unavailable, scratch)
	if unavailable == "" {
		return raw
	}
	return display
}

func findUniqueOption(fields FieldCatalog, fieldIndex int, id string) (Option, bool) {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return Option{}, false
	}
	var found Option
	count := 0
	for i := range fields.OptionCount(fieldIndex) {
		o := fields.OptionAt(fieldIndex, i)
		if o.ID == id {
			count++
			if count > 1 {
				return Option{}, false
			}
			found = o
		}
	}
	return found, count == 1
}

// buildOptionIndex maps each option ID on fieldIndex to its 0-based option
// index when unique, or to -(firstIndex + 1) when the ID appears more than
// once within the same field.
func buildOptionIndex(fields FieldCatalog, fieldIndex int, scratch *Scratch) map[string]int {
	optCount := fields.OptionCount(fieldIndex)
	var m map[string]int
	if scratch != nil {
		m = scratch.takeIntMap(&scratch.optionIndex, optCount)
	} else {
		m = make(map[string]int, optCount)
	}
	for i := range optCount {
		id := fields.OptionAt(fieldIndex, i).ID
		if prev, exists := m[id]; exists {
			if prev >= 0 {
				m[id] = -(prev + 1)
			}
		} else {
			m[id] = i
		}
	}
	return m
}

// valueSummaries builds both the raw diagnostic summary (falling back to option
// IDs) and the display summary (falling back to unavailable) in a single pass
// over v.Values, sharing one string whenever every value resolves to a unique
// option.
func valueSummaries(fields FieldCatalog, fieldIndex int, v Condition, unavailable string, scratch *Scratch) (raw, display string) {
	var parts []string
	if scratch != nil {
		parts = scratch.parts[:0]
	}
	if v.Text != "" {
		parts = append(parts, v.Text)
	}
	hasField := fields != nil && fieldIndex >= 0 && fieldIndex < fields.FieldCount()
	optCount := 0
	if hasField {
		optCount = fields.OptionCount(fieldIndex)
	}
	var optIdx map[string]int
	if len(v.Values) > 1 && optCount > linearScanThreshold {
		optIdx = buildOptionIndex(fields, fieldIndex, scratch)
	}
	if optIdx != nil && scratch != nil {
		defer scratch.releaseIntMap(&scratch.optionIndex, optIdx)
	}
	hasMissing := false
	for _, id := range v.Values {
		label := id
		found := false
		if optIdx != nil {
			if idx, ok := optIdx[id]; ok && idx >= 0 {
				label = fields.OptionAt(fieldIndex, idx).Label
				found = true
			}
		} else if hasField {
			if o, ok := findUniqueOption(fields, fieldIndex, id); ok {
				label = o.Label
				found = true
			}
		}
		if !found {
			hasMissing = true
		}
		parts = append(parts, label)
	}
	joinParts := func(p []string) string {
		switch len(p) {
		case 0:
			return ""
		case 1:
			return p[0]
		default:
			return strings.Join(p, ", ")
		}
	}
	raw = joinParts(parts)
	sameSummary := unavailable == "" || !hasMissing
	if sameSummary {
		display = raw
	} else {
		offset := 0
		if v.Text != "" {
			offset = 1
		}
		for idx, id := range v.Values {
			found := false
			if optIdx != nil {
				if i, ok := optIdx[id]; ok && i >= 0 {
					found = true
				}
			} else if hasField {
				_, found = findUniqueOption(fields, fieldIndex, id)
			}
			if !found {
				parts[offset+idx] = unavailable
			}
		}
		display = joinParts(parts)
	}
	if scratch != nil {
		clear(parts)
		if cap(parts) <= maxReusableEntries {
			scratch.parts = parts[:0]
		} else {
			scratch.parts = nil
		}
	}
	op, opOK := findOperator(fields, fieldIndex, v.Operator)
	primary, _ := primaryOperator(fields, fieldIndex)
	if opOK && op.Unary && v.Text == "" && len(v.Values) == 0 && op.Label != "" {
		return op.Label, op.Label
	}
	if opOK && op.ID != primary.ID && op.Label != "" {
		if raw == "" {
			raw = op.Label
		} else {
			raw = op.Label + " " + raw
		}
		if sameSummary {
			display = raw
		} else if display == "" {
			display = op.Label
		} else {
			display = op.Label + " " + display
		}
	}
	return raw, display
}

// Windows narrower than 800 DIP use ClickMenu so both levels remain usable.
func resolveMenuStyle(requested MenuStyle, viewportWidth float32) MenuStyle {
	if requested != CascadingMenu || finiteOrZero(viewportWidth) < 800 {
		return ClickMenu
	}
	return CascadingMenu
}

// IsNarrow reports whether the filter toolbar should stack into a column.
func IsNarrow(stacked bool, layoutWidth float32) bool {
	w := finiteOrZero(layoutWidth)
	return stacked || (w > 0 && w < 520)
}

// ClickMenuWidth returns the clamped click-menu popover width for viewportWidth.
func ClickMenuWidth(viewportWidth float32) float32 {
	return min(float32(248), max(float32(0), finiteOrZero(viewportWidth)-24))
}

// ClickMenuFitsEnd reports whether an end-aligned click menu fits within the
// toolbar's leading-to-trailing room for the given reading direction.
func ClickMenuFitsEnd(anchorX, anchorW, barX, barW, menuWidth float32, rtl bool) bool {
	anchorX = finiteOrZero(anchorX)
	anchorW = finiteOrZero(anchorW)
	barX = finiteOrZero(barX)
	barW = finiteOrZero(barW)
	menuWidth = finiteOrZero(menuWidth)
	room := anchorX + anchorW - barX
	if rtl {
		room = barX + barW - anchorX
	}
	return room >= menuWidth
}

// MenuListHeight returns the bounded list height for rowCount menu rows.
func MenuListHeight(rowCount int, rowHeight, viewportHeight float32) float32 {
	if rowCount <= 0 {
		return 0
	}
	rowHeight = finiteOrZero(rowHeight)
	if rowHeight <= 0 {
		return 0
	}
	viewportHeight = finiteOrZero(viewportHeight)
	return min(float32(rowCount)*rowHeight, min(float32(320), max(float32(0), viewportHeight*.55)))
}

func finiteOrZero(v float32) float32 {
	return kernelbase.FiniteOrZero32(v)
}
