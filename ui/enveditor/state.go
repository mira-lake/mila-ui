package enveditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
)

// Variable is a host-owned editable row. ID is nonempty, unique within the
// editor and stable across renames, reordering and updates. Never derive ID
// from Key. Blank keys and values are allowed while drafting.
type Variable struct {
	// ID uniquely identifies the row across renames, reordering, and updates.
	ID string
	// Key is the editable variable name; may be blank while drafting.
	Key string
	// Value is the editable variable value; may be blank while drafting.
	Value string
}

// State owns the temporary import draft and row identities for one mounted
// editor. Its zero value is ready. Keep it on the UI thread and do not copy it.
type State struct {
	store  envcore.Store
	active *editor
}

type rowState struct {
	id                     string
	draft                  *envcore.RowDraft
	key, value, issue      *ui.Signal[string]
	index                  *ui.Signal[int]
	field                  ui.Element
	syncedKey, syncedValue string
}

func coreVariablesAt(values []Variable) (int, func(int) envcore.Variable) {
	return len(values), func(i int) envcore.Variable {
		return envcore.Variable(values[i])
	}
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
