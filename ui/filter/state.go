package filter

import (
	"fmt"
	"slices"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

var filterStateSeq atomic.Uint64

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
	id                            uint64
	fieldIndex, valueIndex        int
	focusList, lastItem, keyboard bool
	pointerX, pointerY            float32
	pointerKnown                  bool

	scope         string
	revision      uint64
	snapshot      []Condition
	initialized   bool
	sourceEpoch   uint64
	open          bool
	keepLayer     bool
	menuStyle     MenuStyle
	field         string
	stage         uint64
	scrollStage   uint64
	scrollIndex   int
	serial        uint64
	addHandle     ui.Handle
	focusRemove   conditionKey
	focusAdd      bool
	focusAddEpoch uint64
	announcement  string
}

func (s *State) keyID() string {
	if s.id == 0 {
		s.id = filterStateSeq.Add(1)
	}
	return strconv.FormatUint(s.id, 10)
}

// sync reports a condition edit within the same host and whether the host
// switched scope or revision.
func (s *State) sync(scope string, revision uint64, values []Condition) (conditionsEdited, sourceChanged bool) {
	sameHost := s.initialized && s.scope == scope && s.revision == revision
	if sameHost && sameConditions(s.snapshot, values) {
		return false, false
	}
	sourceChanged = s.initialized && !sameHost
	s.open = false
	s.field = ""
	s.scope = scope
	s.revision = revision
	s.snapshot = copyConditions(values)
	s.initialized = true
	s.sourceEpoch++
	if sourceChanged {
		s.focusAdd = false
		s.focusRemove = conditionKey{}
	}
	return sameHost, sourceChanged
}

func sameConditions(a, b []Condition) bool {
	return (a == nil) == (b == nil) && slices.EqualFunc(a, b, func(x, y Condition) bool {
		return x.ID == y.ID && x.Field == y.Field && x.Operator == y.Operator && x.Text == y.Text &&
			(x.Values == nil) == (y.Values == nil) && slices.Equal(x.Values, y.Values)
	})
}

// discardMenu removes the motion owner too, so an unavailable anchor
// cannot leave a panel painted for the duration of its exit transition.
func (s *State) discardMenu() {
	s.open = false
	s.keepLayer = false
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
	if predicateIssue([]Field{f}, next) != nil {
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
