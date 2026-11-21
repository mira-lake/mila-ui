package enveditor

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// Variable is a host-owned editable row. ID is nonempty, unique within the
// editor and stable across renames, reordering and updates. Never derive ID
// from Key. Blank keys and values are allowed while drafting.
type Variable struct{ ID, Key, Value string }

// State retains native row bindings, handles and the paste draft for one editor
// in one window. Keep it at a stable address; its zero value is ready to use.
// Do not copy it after use. All access belongs to the UI thread.
type State struct {
	rows                   map[string]*rowState
	source                 []Variable
	next                   uint64
	resync                 bool
	focus                  rowFocus
	add, paste, pasteInput ui.Handle
	importing              bool
	pasteText, importError string
	pendingImport          []Variable
}
type rowState struct {
	key, value             string
	keyHandle, valueHandle ui.Handle
}

type rowFocus struct {
	targetID, removedID string
}

func (s *State) sync(c *ui.Context, values []Variable) {
	if s.rows == nil {
		s.rows = map[string]*rowState{}
	}
	if !s.resync && slices.Equal(s.source, values) {
		return
	}
	s.resync = false
	pool := handlepool.For(c)
	keep := make(map[string]bool, len(values))
	for _, v := range values {
		keep[v.ID] = true
	}
	for id, r := range s.rows {
		if !keep[id] {
			pool.Put(r.keyHandle)
			pool.Put(r.valueHandle)
			delete(s.rows, id)
		}
	}
	pool = handlepool.For(c)
	for _, v := range values {
		r := s.rows[v.ID]
		if r == nil {
			r = &rowState{keyHandle: pool.Take(), valueHandle: pool.Take()}
			s.rows[v.ID] = r
		}
		r.key, r.value = v.Key, v.Value
	}
	s.source = slices.Clone(values)
}
func (s *State) id(values []Variable) string {
	for {
		s.next++
		id := fmt.Sprintf("variable-%d", s.next)
		if !slices.ContainsFunc(values, func(v Variable) bool { return v.ID == id }) {
			return id
		}
	}
}
func (s *State) snapshot(values []Variable) []Variable {
	out := slices.Clone(values)
	for i := range out {
		r := s.rows[out[i].ID]
		out[i].Key, out[i].Value = r.key, r.value
	}
	return out
}
func pairs(values []Variable) []Pair {
	out := make([]Pair, len(values))
	for i, v := range values {
		out[i] = Pair{v.Key, v.Value}
	}
	return out
}
func validIDs(values []Variable) bool {
	seen := map[string]bool{}
	for _, v := range values {
		if v.ID == "" || seen[v.ID] {
			return false
		}
		seen[v.ID] = true
	}
	return true
}
