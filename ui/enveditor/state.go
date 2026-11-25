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
	revision               *rowRevision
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

// A retained view can identify its source revision without holding past rows.
type rowRevision struct{ validIDs bool }

type rowFocus struct {
	targetID, removedID string
}

// sync restores the host's rows after a proposal. Rejected edits restore the
// bindings while keeping the revision of the unchanged host data.
func (s *State) sync(c *ui.Context, values []Variable) *rowRevision {
	if s.rows == nil {
		s.rows = map[string]*rowState{}
	}
	changed := s.revision == nil || !slices.Equal(s.source, values)
	if !s.resync && !changed {
		return s.revision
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
	if changed {
		s.source = slices.Clone(values)
		s.revision = &rowRevision{validIDs: len(keep) == len(values) && !keep[""]}
	}
	return s.revision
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
