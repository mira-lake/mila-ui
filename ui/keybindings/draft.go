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
		conflicts := env.meta.Peek().bindingIndex.Conflicts(detail.Current, it.ID, detail.Scope)
		current := conflictBanner(conflicts)
		if (current == nil) != (detail.Conflict == nil) || current != nil && *current != *detail.Conflict {
			return false
		}
		if current != nil {
			detail.Reason = shortcut.ChangeUseAnyway
			detail.Conflict = &conflicts[0]
			if env.o.ReplaceOnConflict {
				transferred = conflicts
			}
		}
	}
	// Publish the confirmed pair once. A snapshot from either callback
	// supersedes the draft and must never supply new transfer targets.
	scopeChanged := it.Scope != detail.Scope
	it.Scope, it.Chord = detail.Scope, detail.Current
	env.writeBinding(it, transferred)
	if scopeChanged {
		env.o.OnScopeChange(it.ID, it.Scope)
		if !env.root.Valid() {
			return false
		}
		live := env.meta.Peek().rows[rowKeyFor(it, 0, false)]
		if live == nil || live.invalid || !sameResetTarget(it, *live.item) {
			return false
		}
	}
	if detail.Reason != shortcut.ChangeReset || !detail.Previous.Equal(detail.Current) {
		env.o.OnChordChange(it.ID, detail)
	}
	return true
}

func (env *panelEnv) requestRowReset(policy *shortcutcore.Panel[ui.Element], entry *ui.Memo[*rowEntry], it Item, origin ui.Element) {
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
	var focusKept func() bool
	if origin.Valid() && ui.Untrack(origin.Focused) {
		focusKept = func() bool {
			return origin.Valid() && ui.Untrack(origin.Focused)
		}
	}
	policy.RequestReset(shortcutcore.RowReset{
		Scope:     target,
		Valid:     func() bool { return matches(entry.Get()) },
		FocusKept: focusKept,
		Confirm: func(confirmed shortcutcore.Conflict, hasConflict bool) {
			if env.disabledNow() || !matches(entry.Peek()) {
				return
			}
			detail := shortcut.ChangeDetail{ID: it.ID, Scope: target, Previous: it.Chord, Current: it.Default, Reason: shortcut.ChangeReset}
			if hasConflict {
				detail.Conflict = &shortcut.Conflict{ID: confirmed.ID, Label: confirmed.Label, Scope: confirmed.Scope}
			}
			env.changeChord(it, detail)
		},
	})
}
