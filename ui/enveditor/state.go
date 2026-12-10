package enveditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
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
	store                  envcore.Store
	rows                   map[string]*rowState
	add, paste, pasteInput ui.Handle
}

type rowState struct {
	draft                  *envcore.RowDraft
	keyHandle, valueHandle ui.Handle
}

func toCoreVariable(v Variable) envcore.Variable {
	return envcore.Variable(v)
}

func fromCoreVariable(v envcore.Variable) Variable {
	return Variable(v)
}

func fromCoreVariables(values []envcore.Variable) []Variable {
	if values == nil {
		return nil
	}
	out := make([]Variable, len(values))
	for i, v := range values {
		out[i] = Variable(v)
	}
	return out
}

// sync restores the host's rows after a proposal. Rejected edits restore the
// bindings while keeping the revision of the unchanged host data.
func (s *State) sync(c *ui.Context, values []Variable) *envcore.Revision {
	if s.rows == nil {
		s.pool = handlepool.For(c)
		s.add, s.paste, s.pasteInput = s.pool.Take(), s.pool.Take(), s.pool.Take()
		s.rows = map[string]*rowState{}
	}
	var pool *handlepool.Pool
	return envcore.SyncFunc(
		&s.store,
		values,
		toCoreVariable,
		func(id string) {
			if r := s.rows[id]; r != nil {
				s.pool.Put(r.keyHandle)
				s.pool.Put(r.valueHandle)
				delete(s.rows, id)
			}
		},
		func() {
			// Sweep the handles returned above before allocating replacement rows.
			pool = handlepool.For(c)
		},
		func(id string, draft *envcore.RowDraft) {
			s.rows[id] = &rowState{
				draft:       draft,
				keyHandle:   pool.Take(),
				valueHandle: pool.Take(),
			}
		},
	)
}

func (s *State) retire() {
	for _, row := range s.rows {
		s.pool.Put(row.keyHandle)
		s.pool.Put(row.valueHandle)
	}
	s.pool.Put(s.add)
	s.pool.Put(s.paste)
	s.pool.Put(s.pasteInput)
	s.store.Retire()
	s.pool = nil
	s.rows = nil
	s.add, s.paste, s.pasteInput = ui.Handle{}, ui.Handle{}, ui.Handle{}
}
