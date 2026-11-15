package filter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"reflect"
	"slices"
	"strings"
	"time"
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
type Option struct {
	ID, Label string
	// Hint and Icon are optional host-owned presentation; Icon is read-only.
	Hint     string
	Icon     *ui.SVG
	Disabled bool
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
	// DefaultOperator identifies the fixed facet predicate; empty uses the first.
	DefaultOperator string
	// Icon is an optional read-only field glyph.
	Icon    *ui.SVG
	Options []Option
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
	seenFields := map[string]bool{}
	for i, v := range conditions {
		message := issue(fields, v)
		if v.ID == "" || seen[v.ID] {
			message = "Condition ID is missing or duplicated"
		}
		seen[v.ID] = true
		if seenFields[v.Field] {
			message = "Multiple conditions for one field"
		}
		seenFields[v.Field] = true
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
// it concurrently. External scope/revision/value changes dismiss the menu.
type State struct {
	fieldsList, valuesList        ui.ListState
	fieldIndex, valueIndex        int
	focusList, lastItem, keyboard bool
	pointerX, pointerY            float32
	pointerKnown                  bool

	scope         string
	revision      uint64
	snapshot      []Condition
	initialized   bool
	open          bool
	menuStyle     MenuStyle
	viewportWidth float32
	field         string
	stage         uint64
	scrollStage   uint64
	scrollIndex   int
	serial        uint64
	add           ui.Handle
	removers      map[conditionKey]*ui.Handle
	focusRemove   conditionKey
	focusAdd      bool
	announcement  string
}

func (s *State) sync(scope string, revision uint64, values []Condition) {
	if !s.initialized || s.scope != scope || s.revision != revision || !reflect.DeepEqual(s.snapshot, values) {
		s.open = false
		s.field = ""
		s.scope = scope
		s.revision = revision
		s.snapshot = copyConditions(values)
		s.initialized = true
	}
}
func (s *State) begin(last bool) {
	s.open = true
	s.field = ""
	s.fieldIndex = 0
	s.lastItem = last
	s.focusList = true
	s.stage++
}
func (s *State) enter(id string) {
	s.field = id
	s.valueIndex = 0
	s.valuesList = ui.ListState{}
	s.focusList = true
	s.stage++
}
func (s *State) back() { s.field = ""; s.focusList = true; s.stage++ }
func primaryOperator(f Field) (Operator, bool) {
	if f.DefaultOperator != "" {
		return findOperator(f, f.DefaultOperator)
	}
	if len(f.Operators) > 0 {
		return f.Operators[0], true
	}
	return Operator{}, false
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

// selectValue constructs only an explicit valid leaf choice and preserves all
// other caller predicates, including invalid conditions requiring host review.
func (s *State) selectValue(conditions []Condition, f Field, id string) ([]Condition, bool) {
	op, ok := primaryOperator(f)
	if !ok {
		return nil, false
	}
	next := Condition{Field: f.ID, Operator: op.ID, Values: []string{id}}
	if issue([]Field{f}, next) != "" {
		return nil, false
	}
	out := copyConditions(conditions)
	for i, v := range out {
		if v.Field == f.ID {
			next.ID = v.ID
			out[i] = next
			return out, true
		}
	}
	next.ID = f.ID
	for _, v := range out {
		if v.ID == next.ID {
			next.ID = s.nextID(out)
			break
		}
	}
	return append(out, next), true
}
