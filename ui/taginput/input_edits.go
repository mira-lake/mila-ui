package taginput

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

type tagKey keyutil.Indexed

// String returns the compact key shown in the automation tree.
func (k tagKey) String() string {
	return keyutil.Indexed(k).Label("tag-input-")
}

func (key tagKey) index(values []string) int {
	for i, value := range values {
		if value == key.ID {
			if key.Index == 0 {
				return i
			}
			key.Index--
		}
	}
	return -1
}

func tagAt(values []string, i int) tagKey {
	key := tagKey{ID: values[i]}
	for _, v := range values[:i] {
		if v == key.ID {
			key.Index++
		}
	}
	return key
}

type chipSnapshot struct {
	keys  []string
	byKey map[string]tagKey
}

func tagKeys(values *ui.Signal[[]string]) *ui.Memo[*chipSnapshot] {
	return ui.NewMemoFunc(func() *chipSnapshot {
		vals := values.Get()
		counts := make(keyutil.Occurrences, len(vals))
		snap := &chipSnapshot{make([]string, len(vals)), make(map[string]tagKey, len(vals))}
		for i, v := range vals {
			key := tagKey(counts.Next(v))
			snap.keys[i] = key.String()
			snap.byKey[snap.keys[i]] = key
		}
		return snap
	}, func(a, b *chipSnapshot) bool { return slices.Equal(a.keys, b.keys) })
}

// tagEdits applies user actions to the host signals. Assignments by the host
// bypass these methods and never trigger OnChange.
type tagEdits struct {
	values           *ui.Signal[[]string]
	draft, duplicate *ui.Signal[string]

	canEdit    func() bool
	completion *ui.Memo[bool]
	comma      bool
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

func (e *tagEdits) remove(key tagKey) bool {
	cur, idx := e.locate(key)
	if idx < 0 {
		return false
	}
	next := slices.Delete(slices.Clone(cur), idx, idx+1)
	e.publish(next, false)
	return true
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
		// Avoid retaining a large pasted buffer for a small tag.
		if len(draft) >= 4096 && len(value) < len(draft)/4 {
			value = strings.Clone(value)
		}
		next := make([]string, len(cur)+1)
		copy(next, cur)
		next[len(cur)] = value
		e.publish(next, true)
	}
}

// Text from a chip has not entered the draft yet. Keep the prefix separate
// so a normal insertion needs only the native editor's undoable edit.
func (e *tagEdits) commitComma(prefix, text string, suppress bool) bool {
	if e.completion.Peek() || !e.comma || suppress {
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
