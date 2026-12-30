package filter

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Kind describes stored values. Editor offers finite Choice facets; other kinds
// are validated and preserved for host-owned editing.
type Kind uint8

const (
	// Text stores a nonblank string.
	Text Kind = iota
	// Choice stores one stable option ID and supports toolbar editing.
	Choice
	// Multiple stores one or more stable option IDs.
	Multiple
	// Date stores an ISO civil date, without timezone conversion.
	Date
)

// Option is a stable value with a caller-provided label; labels may repeat.
// ID must be unique within a field; different fields may reuse the same ID.
type Option struct {
	// ID is the stable option value persisted in Condition.Values.
	// Must be unique within its Field.Options slice.
	ID string
	// Label is the display text shown for this option.
	Label string
	// Hint is optional secondary text displayed alongside Label.
	Hint string
	// Icon is an optional read-only glyph shown beside Label.
	Icon *ui.SVG
	// Disabled prevents selecting this option in the editor menu.
	Disabled bool
}

// Operator is a host-defined predicate identifier. Unary operators take no value.
type Operator struct {
	// ID is the host-defined predicate operator identifier.
	ID string
	// Label is the display name of the operator.
	Label string
	// Unary reports that this operator requires no operand value.
	Unary bool
}

// Field supplies the available vocabulary. IDs must be unique and nonempty.
type Field struct {
	// ID uniquely identifies this filter field; must be nonempty.
	ID string
	// Label is the display name shown in the field picker and condition chips.
	Label string
	// Kind determines how values for this field are validated and edited.
	Kind Kind
	// Operators lists the predicates supported for this field.
	Operators []Operator
	// DefaultOperator identifies the fixed facet predicate; empty uses the first.
	DefaultOperator string
	// Icon is an optional read-only field glyph.
	Icon *ui.SVG
	// Options lists finite choices for Choice and Multiple fields.
	Options []Option
}

// Condition is a committed predicate. ID is unique within one instance.
// Text stores text/date values; Values stores choice IDs. Unused storage is empty.
type Condition struct {
	// ID uniquely identifies this committed predicate within a filter instance.
	ID string
	// Field references the matching Field.ID.
	Field string
	// Operator references the matching Operator.ID on Field.
	Operator string
	// Text stores the value for Text and Date conditions.
	Text string
	// Values stores selected Option.ID values for Choice and Multiple conditions.
	Values []string
}

// State owns one transient editor. Use one State per mounted instance; never share
// it concurrently. Call Dismiss when switching datasets or explicitly resetting
// filters to close any open menu and retire held interactions cleanly.
type State struct {
	core       filtercore.State
	dismissGen uint64
	env        *filterEnv
	open       *ui.Signal[bool]
}

// Dismiss closes any open filter menu, returns focus to the opening trigger when
// appropriate, and invalidates in-flight pointer or keyboard presses against
// prior dataset snapshots. Safe to call on a nil or unmounted State.
func (s *State) Dismiss() {
	if s == nil {
		return
	}
	s.dismissGen++
	if s.env != nil && s.env.alive {
		s.env.handleDismiss()
	}
}

// Open reports whether the filter menu owned by this State is currently open.
// Reactive readers follow transitions across editor mounts.
func (s *State) Open() bool {
	if s == nil {
		return false
	}
	open := s.openSignal().Get()
	// A handler may read before the menu watcher publishes this batch.
	if s.env != nil {
		return ui.Untrack(s.env.menuOpen)
	}
	return open
}

func (s *State) openSignal() *ui.Signal[bool] {
	if s.open == nil {
		s.open = ui.NewSignal(false).OwnedWrite()
	}
	return s.open
}

type fieldCatalog []Field

// FieldCount returns the number of filter fields.
func (fc *fieldCatalog) FieldCount() int { return len(*fc) }

// FieldAt returns the pure metadata for field i.
func (fc *fieldCatalog) FieldAt(i int) filtercore.FieldMeta {
	f := &(*fc)[i]
	return filtercore.FieldMeta{
		ID:              f.ID,
		Label:           f.Label,
		Kind:            filtercore.Kind(f.Kind),
		DefaultOperator: f.DefaultOperator,
	}
}

// OperatorCount returns the number of operators on field fieldIndex.
func (fc *fieldCatalog) OperatorCount(fieldIndex int) int { return len((*fc)[fieldIndex].Operators) }

// OperatorAt returns operator opIndex on field fieldIndex.
func (fc *fieldCatalog) OperatorAt(fieldIndex, opIndex int) filtercore.Operator {
	op := (*fc)[fieldIndex].Operators[opIndex]
	return filtercore.Operator{ID: op.ID, Label: op.Label, Unary: op.Unary}
}

// OptionCount returns the number of choice options on field fieldIndex.
func (fc *fieldCatalog) OptionCount(fieldIndex int) int { return len((*fc)[fieldIndex].Options) }

// OptionAt returns choice option optIndex on field fieldIndex.
func (fc *fieldCatalog) OptionAt(fieldIndex, optIndex int) filtercore.Option {
	o := &(*fc)[fieldIndex].Options[optIndex]
	return filtercore.Option{ID: o.ID, Label: o.Label, Hint: o.Hint, Disabled: o.Disabled}
}

type conditionCatalog []Condition

// ConditionCount returns the number of active conditions.
func (cc *conditionCatalog) ConditionCount() int { return len(*cc) }

// ConditionAt returns the pure snapshot of condition i.
func (cc *conditionCatalog) ConditionAt(i int) filtercore.Condition {
	v := (*cc)[i]
	return filtercore.Condition{
		ID:       v.ID,
		Field:    v.Field,
		Operator: v.Operator,
		Text:     v.Text,
		Values:   v.Values,
	}
}

// IsNil reports whether the caller supplied a nil condition slice.
func (cc *conditionCatalog) IsNil() bool { return *cc == nil }

func fromCoreConditions(src []filtercore.Condition) []Condition {
	if src == nil {
		return nil
	}
	out := make([]Condition, len(src))
	for i, v := range src {
		out[i] = Condition{
			ID:       v.ID,
			Field:    v.Field,
			Operator: v.Operator,
			Text:     v.Text,
			Values:   v.Values,
		}
	}
	return out
}

func cloneConditions(src []Condition) []Condition {
	if src == nil {
		return nil
	}
	out := make([]Condition, len(src))
	for i, v := range src {
		v.Values = slices.Clone(v.Values)
		out[i] = v
	}
	return out
}

func cloneFields(src []Field) []Field {
	if src == nil {
		return nil
	}
	out := make([]Field, len(src))
	for i, f := range src {
		f.Operators = slices.Clone(f.Operators)
		f.Options = slices.Clone(f.Options)
		out[i] = f
	}
	return out
}

func conditionEqual(a, b Condition) bool {
	return a.ID == b.ID &&
		a.Field == b.Field &&
		a.Operator == b.Operator &&
		a.Text == b.Text &&
		(a.Values == nil) == (b.Values == nil) &&
		slices.Equal(a.Values, b.Values)
}

func conditionsEqual(a, b []Condition) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if !conditionEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func fieldEqual(a, b *Field) bool {
	return a.ID == b.ID &&
		a.Label == b.Label &&
		a.Kind == b.Kind &&
		a.DefaultOperator == b.DefaultOperator &&
		a.Icon == b.Icon &&
		(a.Operators == nil) == (b.Operators == nil) &&
		slices.Equal(a.Operators, b.Operators) &&
		(a.Options == nil) == (b.Options == nil) &&
		slices.Equal(a.Options, b.Options)
}

func fieldsEqual(a, b []Field) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if !fieldEqual(&a[i], &b[i]) {
			return false
		}
	}
	return true
}

func (env *filterEnv) rememberFocus(key filtercore.ConditionKey) {
	env.restoreFocus = true
	env.restoreChip = key
	env.restoreStamp = [2]uint64{env.s.dismissGen, env.menuSessionGen}
}

func (env *filterEnv) watchRestoreFocus() {
	ui.Effect(func() {
		add := env.addSlot.Get()
		inRoot := env.c.Root().FocusWithin()
		onAdd := add.Valid() && add.Focused()
		onChip := env.focusedChip.Occurrence > 0 && env.focusedChip == env.restoreChip
		if env.restoreFocus && inRoot && !onAdd && !onChip {
			env.restoreFocus = false
		}
	})
	ui.AfterFrame(func() {
		if env.restoreFocus && env.c.FocusInOverlay() {
			env.restoreFocus = false
		}
	})
}

func (env *filterEnv) maybeRestoreFocus() {
	if !env.alive || !env.restoreFocus || env.fieldsPending.Peek() || env.condsPending.Peek() {
		return
	}
	env.restoreFocus = false
	stamp, key := env.restoreStamp, env.restoreChip
	env.c.Post(func() {
		if !env.alive || stamp != [2]uint64{env.s.dismissGen, env.menuSessionGen} || ui.Untrack(env.menuOpen) ||
			ui.Untrack(env.c.Root().FocusWithin) || env.c.FocusInOverlay() {
			return
		}
		env.focusTrigger(key)
	})
}

// A first load suspends the watcher before apply. A refresh returns
// the last snapshot while reporting a pending update.
func watchSource[T any](env *filterEnv, read func() []T, loading *ui.Signal[bool], apply func([]T)) {
	var next []T
	readers.Watch(func() bool {
		pending := true
		defer func() {
			if pending && !loading.Peek() {
				if key := env.focusedChip; key.Occurrence > 0 {
					env.rememberFocus(key)
				} else if addEl := env.addSlot.Peek(); addEl.Valid() && ui.Untrack(addEl.Focused) {
					env.rememberFocus(filtercore.ConditionKey{})
				}
			}
			loading.Set(pending)
		}()
		pending = ui.IsPending(func() { next = read() })
		return false
	}, func() {
		if !loading.Peek() {
			apply(next)
			env.maybeRestoreFocus()
		}
	})
}
