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
	pool                   *handlepool.Pool
	rows                   map[string]*rowState
	source                 []Variable
	revision               *rowRevision
	next                   uint64
	resync                 bool
	focus                  rowFocus
	addedBlankID           string
	add, paste, pasteInput ui.Handle
	importing              bool
	pasteText, importError string
	pendingImport          []Variable
}
type rowState struct {
	key, value             string
	keyHandle, valueHandle ui.Handle
	deferred, sawKeyFocus  bool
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
		s.pool = handlepool.For(c)
		s.add, s.paste, s.pasteInput = s.pool.Take(), s.pool.Take(), s.pool.Take()
		s.rows = map[string]*rowState{}
	}
	changed := s.revision == nil || !slices.Equal(s.source, values)
	if !s.resync && !changed {
		return s.revision
	}
	s.resync = false
	positions, valid := rowPositions(values)
	for id, r := range s.rows {
		if _, keep := positions[id]; !keep {
			s.pool.Put(r.keyHandle)
			s.pool.Put(r.valueHandle)
			delete(s.rows, id)
		}
	}
	// Sweep the handles returned above before allocating replacement rows.
	pool := handlepool.For(c)
	for _, v := range values {
		r := s.rows[v.ID]
		if r == nil {
			r = &rowState{
				keyHandle:   pool.Take(),
				valueHandle: pool.Take(),
				deferred:    v.ID != "" && v.ID == s.addedBlankID && v.Key == "" && v.Value == "",
			}
			s.rows[v.ID] = r
		} else if v.Key != "" || v.Value != "" {
			r.deferred = false
		}
		r.key, r.value = v.Key, v.Value
	}
	s.addedBlankID = ""
	if changed {
		s.source = slices.Clone(values)
		s.revision = &rowRevision{validIDs: valid}
	}
	return s.revision
}

func (s *State) revealDeferred() {
	for _, r := range s.rows {
		r.deferred = false
	}
}

func (s *State) retire() {
	for _, row := range s.rows {
		s.pool.Put(row.keyHandle)
		s.pool.Put(row.valueHandle)
	}
	s.pool.Put(s.add)
	s.pool.Put(s.paste)
	s.pool.Put(s.pasteInput)
	*s = State{next: s.next}
}

func (s *State) appendPairs(rows []Variable, pairs []Pair) []Variable {
	used := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		used[row.ID] = struct{}{}
	}
	rows = slices.Grow(rows, len(pairs))
	for _, pair := range pairs {
		for {
			s.next++
			id := fmt.Sprintf("variable-%d", s.next)
			if _, exists := used[id]; exists {
				continue
			}
			rows = append(rows, Variable{ID: id, Key: pair.Key, Value: pair.Value})
			break
		}
	}
	return rows
}

func rowPositions(values []Variable) (map[string]int, bool) {
	positions := make(map[string]int, len(values))
	for i, v := range values {
		positions[v.ID] = i
	}
	_, empty := positions[""]
	return positions, len(positions) == len(values) && !empty
}

// proposal overlays native edits on the host's current rows. The host may
// mutate the supplied slice between construction and action delivery.
// An empty target is a list action; a row action requires a surviving ID.
func (s *State) proposal(values []Variable, target string) ([]Variable, int, bool) {
	positions, valid := rowPositions(values)
	at, found := positions[target]
	if !valid || target != "" && !found {
		return nil, -1, false
	}
	next := slices.Clone(values)
	for _, base := range s.source {
		i, present := positions[base.ID]
		if !present {
			continue
		}
		r := s.rows[base.ID]
		if r.key != base.Key {
			next[i].Key = r.key
		}
		if r.value != base.Value {
			next[i].Value = r.value
		}
	}
	return next, at, true
}
