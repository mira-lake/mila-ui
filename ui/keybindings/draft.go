package keybindings

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

// Memo.Set keeps all rows and conflict lookups on the same draft until
// the host publishes again, including a rejection with unchanged fields.
func (env *panelEnv) writeBinding(it Item, transferred []shortcut.Conflict) {
	next := *env.data.Peek()
	next.Items = slices.Clone(next.Items)
	for i := range next.Items {
		row := &next.Items[i]
		if row.ID == it.ID {
			row.Scope, row.Chord = it.Scope, it.Chord
		} else if len(transferred) > 0 && row.ID == transferred[0].ID {
			row.Chord = shortcut.Chord{}
			transferred = transferred[1:]
		}
	}
	env.data.Set(&next)
}

func (env *panelEnv) changeScope(it Item, scope string) {
	it.Scope = scope
	env.writeBinding(it, nil)
	env.o.OnScopeChange(it.ID, scope)
}

func (env *panelEnv) changeChord(it Item, detail shortcut.ChangeDetail) bool {
	var transferred []shortcut.Conflict
	if detail.Reason == shortcut.ChangeUseAnyway || detail.Reason == shortcut.ChangeReset {
		conflicts := env.meta.Peek().bindingIndex.Conflicts(detail.Current, it.ID, it.Scope)
		current := conflictBanner(conflicts)
		switch {
		case current == nil && detail.Reason == shortcut.ChangeReset:
			// A scope publication can remove the conflict or introduce one
			// even when the chord was already at its default.
			if it.Chord.Equal(detail.Current) {
				return true
			}
			detail.Conflict = nil
		case current == nil || detail.Conflict == nil || *current != *detail.Conflict:
			return false
		default:
			detail.Reason = shortcut.ChangeUseAnyway
			// The aggregate identifies the prompt, but the host expects a binding ID.
			detail.Conflict = &conflicts[0]
			if env.o.ReplaceOnConflict {
				transferred = conflicts
			}
		}
	}
	it.Chord = detail.Current
	env.writeBinding(it, transferred)
	env.o.OnChordChange(it.ID, detail)
	return true
}

func (env *panelEnv) requestRowReset(policy *shortcutcore.Panel[ui.Element], entry *ui.Memo[*rowEntry], it Item) {
	if policy.RequestReset == nil {
		return
	}
	target := it.DefaultScope
	if env.o.OnScopeChange == nil {
		target = it.Scope
	}
	matches := func(row *rowEntry) bool {
		return !row.invalid && sameReset(it, *row.item)
	}
	policy.RequestReset(shortcutcore.RowReset{
		Scope: target,
		Valid: func() bool { return matches(entry.Get()) },
		Confirm: func(confirmed shortcutcore.Conflict, hasConflict bool) {
			if env.disabledNow() || !matches(entry.Peek()) {
				return
			}
			original := it.Scope
			if original != target {
				env.changeScope(it, target)
				it.Scope = target
				// The scope callback can synchronously reject or rewrite the row.
				if !env.root.Valid() || !matches(entry.Peek()) {
					return
				}
			}
			detail := shortcut.ChangeDetail{ID: it.ID, Scope: target, Previous: it.Chord, Current: it.Default, Reason: shortcut.ChangeReset}
			if hasConflict {
				detail.Conflict = &shortcut.Conflict{ID: confirmed.ID, Label: confirmed.Label, Scope: confirmed.Scope}
			}
			if !env.changeChord(it, detail) {
				// A revised prompt can be dismissed. Never leave the old
				// chord in a scope where it needs a separate confirmation.
				if original != target && env.meta.Peek().bindingIndex.FirstConflict(it.Chord, it.ID, target) != nil {
					env.changeScope(it, original)
					it.Scope = original
				}
				// Let the recorder bind the published scope before asking again.
				env.c.Post(func() {
					if env.disabledNow() || !policy.Trigger.Valid() || !policy.Trigger.Focused() || !matches(entry.Peek()) {
						return
					}
					if env.meta.Peek().bindingIndex.FirstConflict(it.Default, it.ID, target) != nil {
						env.requestRowReset(policy, entry, it)
					}
				})
			}
		},
	})
}
