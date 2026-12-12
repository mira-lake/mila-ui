package taginput

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

type tagKey struct {
	value string
	occ   int
}

// String returns the compact key shown in the automation tree.
func (k tagKey) String() string {
	return keyutil.HashKey("tag-input-", k.value) + "-" + strconv.Itoa(k.occ)
}

func (key tagKey) index(values []string) int {
	for i, value := range values {
		if value == key.value {
			if key.occ == 0 {
				return i
			}
			key.occ--
		}
	}
	return -1
}

func tagAt(values []string, i int) tagKey {
	key := tagKey{value: values[i]}
	for _, v := range values[:i] {
		if v == key.value {
			key.occ++
		}
	}
	return key
}

// Build all row keys in one pass when the host values change.
func tagKeys(values *ui.Signal[[]string]) *ui.Memo[[]tagKey] {
	return ui.NewMemoFunc(func() []tagKey {
		vals := values.Get()
		if len(vals) == 0 {
			return nil
		}
		counts := make(map[string]int, len(vals))
		keys := make([]tagKey, len(vals))
		for i, v := range vals {
			keys[i] = tagKey{value: v, occ: counts[v]}
			counts[v]++
		}
		return keys
	}, slices.Equal)
}

// tagEdits applies user actions to the host signals. Assignments by the host
// bypass these methods and never trigger OnChange.
type tagEdits struct {
	values           *ui.Signal[[]string]
	draft, duplicate *ui.Signal[string]

	canEdit    func() bool
	completion *ui.Memo[bool]
	comma      func() bool
	onChange   func([]string)
}

func (e *tagEdits) publish(next []string, clearDraft bool) {
	e.values.Set(next)
	if clearDraft {
		e.draft.Set("")
	}
	e.duplicate.Set("")
	if e.onChange != nil {
		e.onChange(slices.Clone(next))
	}
}

// Resolve the occurrence against the host at action time. A retained chip
// can have a new position, or disappear, while a press is in progress.
func (e *tagEdits) locate(key tagKey) ([]string, int) {
	cur := e.values.Peek()
	return cur, key.index(cur)
}

func (e *tagEdits) remove(key tagKey) {
	cur, idx := e.locate(key)
	if idx < 0 {
		return
	}
	next := slices.Delete(slices.Clone(cur), idx, idx+1)
	e.publish(next, false)
}

func (e *tagEdits) commit(draft string, allowNew bool) {
	if !e.canEdit() {
		return
	}
	value := strings.TrimSpace(draft)
	if value == "" {
		if allowNew {
			e.draft.Set("")
			e.duplicate.Set("")
		}
		return
	}
	cur := e.values.Peek()
	for _, existing := range cur {
		if strings.EqualFold(strings.TrimSpace(existing), value) {
			e.draft.Set(draft)
			e.duplicate.Set(existing)
			return
		}
	}
	if allowNew {
		next := make([]string, len(cur)+1)
		copy(next, cur)
		next[len(cur)] = value
		e.publish(next, true)
	}
}

// Text from a chip has not entered the draft yet. Keep the prefix separate
// so a normal insertion needs only the native editor's undoable edit.
func (e *tagEdits) commitComma(prefix, text string, suppress bool) bool {
	if e.completion.Peek() || !e.comma() || suppress {
		return false
	}
	value, ok := strings.CutSuffix(text, ",")
	if ok {
		e.commit(prefix+value, true)
	}
	return ok
}

func (e *tagEdits) watchDuplicate(root ui.Element, editable ui.Reader[bool]) {
	ui.Watch(func() bool {
		dup := e.duplicate.Get()
		return dup != "" && (!editable.Get() || !root.FocusWithin() ||
			!slices.Contains(e.values.Get(), dup) ||
			!strings.EqualFold(strings.TrimSpace(e.draft.Get()), strings.TrimSpace(dup)))
	}, func(stale, _ bool) {
		if stale {
			e.duplicate.Set("")
		}
	})
}
