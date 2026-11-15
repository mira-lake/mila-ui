package filter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Kind selects a built-in value editor.
type Kind uint8

const (
	// Text edits a nonblank string.
	Text Kind = iota
	// Choice edits one stable option ID.
	Choice
	// Multiple edits one or more stable option IDs.
	Multiple
	// Date edits an ISO civil date, without timezone conversion.
	Date
)

// Option is a stable value with a caller-provided label; labels may repeat.
type Option struct {
	ID, Label string
	Disabled  bool
}

// Operator is a host-defined predicate identifier. Unary operators take no value.
type Operator struct {
	ID, Label string
	Unary     bool
}

// Field supplies the available vocabulary. IDs must be unique and nonempty.
type Field struct {
	ID, Label string
	Kind      Kind
	Operators []Operator
	Options   []Option
}

// Condition is a committed predicate. ID is unique within one instance.
// Text stores text/date values; Values stores choice IDs. Unused storage is empty.
type Condition struct {
	ID, Field, Operator, Text string
	Values                    []string
}

// Problem describes an incomplete or unavailable predicate, never a valid query.
type Problem struct {
	Index   int
	Message string
}

// Validate reports every invalid condition. An empty result is a valid AND set;
// callers must reject the whole set if problems exist, rather than skip rows.
func Validate(fields []Field, conditions []Condition) []Problem {
	var out []Problem
	seen := map[string]bool{}
	for i, v := range conditions {
		message := issue(fields, v)
		if v.ID == "" || seen[v.ID] {
			message = "Condition ID is missing or duplicated"
		}
		seen[v.ID] = true
		if message != "" {
			out = append(out, Problem{i, message})
		}
	}
	return out
}
func issue(fields []Field, v Condition) string {
	f, ok := findField(fields, v.Field)
	if !ok {
		return "Field unavailable"
	}
	op, ok := findOperator(f, v.Operator)
	if !ok {
		return "Choose an available operator"
	}
	if op.Unary {
		if v.Text != "" || len(v.Values) > 0 {
			return "This operator takes no value"
		}
		return ""
	}
	switch f.Kind {
	case Text:
		if strings.TrimSpace(v.Text) == "" || len(v.Values) > 0 {
			return "Enter a value"
		}
	case Date:
		if _, err := time.Parse("2006-01-02", v.Text); err != nil || len(v.Values) > 0 {
			return "Use YYYY-MM-DD"
		}
	case Choice, Multiple:
		if v.Text != "" || len(v.Values) == 0 || (f.Kind == Choice && len(v.Values) != 1) {
			return "Choose a value"
		}
		seen := map[string]bool{}
		for _, id := range v.Values {
			found := false
			for _, o := range f.Options {
				if o.ID == id && !o.Disabled {
					found = true
				}
			}
			if !found || seen[id] {
				return "Value unavailable"
			}
			seen[id] = true
		}
	default:
		return "Value editor unavailable"
	}
	return ""
}
func findField(fields []Field, id string) (Field, bool) {
	for _, f := range fields {
		if f.ID == id {
			return f, true
		}
	}
	return Field{}, false
}
func findOperator(f Field, id string) (Operator, bool) {
	for _, o := range f.Operators {
		if o.ID == id {
			return o, true
		}
	}
	return Operator{}, false
}
func clone(v Condition) Condition { v.Values = slices.Clone(v.Values); return v }
func copyConditions(v []Condition) []Condition {
	out := slices.Clone(v)
	for i := range out {
		out[i] = clone(out[i])
	}
	return out
}

// State owns one transient editor. Use one State per mounted instance; never share
// it concurrently. External scope/revision/value changes discard the draft.
type State struct {
	anchor       ui.Handle
	fieldStage   bool
	query        string
	focus        ui.Handle
	focusPending bool
	epoch        uint64
	scope        string
	revision     uint64
	snapshot     []Condition
	initialized  bool
	editing      bool
	target       string
	draft        Condition
	single       string
	serial       uint64
}

func (s *State) sync(scope string, revision uint64, values []Condition) {
	if !s.initialized || s.scope != scope || s.revision != revision || !reflect.DeepEqual(s.snapshot, values) {
		s.epoch++
		s.editing = false
		s.draft = Condition{}
		s.single = ""
		s.scope = scope
		s.revision = revision
		s.snapshot = copyConditions(values)
		s.initialized = true
	}
}
func (s *State) start(v Condition) {
	s.epoch++
	s.fieldStage = v.ID == ""
	s.query = ""
	s.focusPending = true
	s.draft = clone(v)
	s.target = v.ID
	s.single = ""
	if len(v.Values) > 0 {
		s.single = v.Values[0]
	}
	s.editing = true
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

func (s *State) chooseField(f Field) {
	if s.draft.Field != f.ID {
		s.draft = Condition{ID: s.target, Field: f.ID}
		s.single = ""
		if len(f.Operators) == 1 {
			s.draft.Operator = f.Operators[0].ID
		}
	}
	s.fieldStage = false
	s.focusPending = true
}
