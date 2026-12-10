package keybindingscore

import (
	"encoding/json"
	"slices"
	"strings"
)

// JSONEntry represents a single override or unbind record in exported keybindings JSON.
type JSONEntry struct {
	Command string `json:"command"`
	Key     string `json:"key"`
	When    string `json:"when,omitempty"`
}

// IsModified reports whether a binding is custom or differs from its default
// chord or default scope.
func IsModified(custom bool, chord, def Chord, scope, defaultScope string) bool {
	return custom || !chord.Equal(def) || scope != defaultScope
}

// IsModified reports whether it is custom or differs from its default chord or scope.
func (it Item) IsModified() bool {
	return IsModified(it.Custom, it.Chord, it.Default, it.Scope, it.DefaultScope)
}

// ModifiedCount returns the number of custom or modified bindings in items.
func ModifiedCount(items []Item) int {
	return ModifiedCountFunc(len(items), func(i int) bool { return items[i].IsModified() })
}

// ModifiedCountFunc counts modified entries in an indexed collection.
func ModifiedCountFunc(n int, modified func(int) bool) int {
	count := 0
	for i := range n {
		if modified(i) {
			count++
		}
	}
	return count
}

// OverrideEntries computes the ordered unbind ("-default") and bind override
// entries for all modified and custom items.
func OverrideEntries(items []Item) []JSONEntry {
	return OverrideEntriesFunc(len(items), func(i int) (string, bool, Chord, Chord, string, string) {
		it := items[i]
		return it.ID, it.Custom, it.Default, it.Chord, it.DefaultScope, it.Scope
	})
}

// OverrideEntriesFunc computes override entries from caller-owned rows without
// copying into []Item.
func OverrideEntriesFunc(n int, read func(int) (id string, custom bool, defChord, chord Chord, defScope, scope string)) []JSONEntry {
	entries := make([]JSONEntry, 0, 8)
	for i := range n {
		id, custom, defChord, chord, defScope, scope := read(i)
		if !IsModified(custom, chord, defChord, scope, defScope) {
			continue
		}
		if !custom && !defChord.IsZero() {
			entries = append(entries, JSONEntry{
				Command: id,
				Key:     "-" + strings.ToLower(defChord.String()),
				When:    NormalizeWhenJSON(defScope),
			})
		}
		if !chord.IsZero() {
			entries = append(entries, JSONEntry{
				Command: id,
				Key:     strings.ToLower(chord.String()),
				When:    NormalizeWhenJSON(scope),
			})
		}
	}
	return entries
}

// FormatOverridesJSON formats modified and custom items as an indented JSON
// array of JSONEntry unbind and bind records.
func FormatOverridesJSON(items []Item) string {
	return marshalEntries(OverrideEntries(items))
}

// FormatOverridesJSONFunc formats caller-owned override rows as indented JSON.
func FormatOverridesJSONFunc(n int, read func(int) (id string, custom bool, defChord, chord Chord, defScope, scope string)) string {
	return marshalEntries(OverrideEntriesFunc(n, read))
}

func marshalEntries(entries []JSONEntry) string {
	buf, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(buf)
}

// ResetItem restores a built-in item's Chord to its Default within its current
// Scope. When replaceOnConflict is false and an overlapping binding exists, it
// rejects the reset and returns the first conflict with ok == false. When
// replaceOnConflict is true, overlapping items have their Chord cleared.
// Custom items or out-of-range indices return (nil, nil, false).
func ResetItem(items []Item, index int, replaceOnConflict bool, scopesOverlap func(a, b string) bool) ([]Item, *Item, bool) {
	if index < 0 || index >= len(items) || items[index].Custom {
		return nil, nil, false
	}
	target := items[index]
	conflicts := FindConflicts(items, target.ID, target.Scope, target.Default, scopesOverlap)
	if len(conflicts) > 0 && !replaceOnConflict {
		first := conflicts[0]
		return nil, &first, false
	}
	if scopesOverlap == nil {
		scopesOverlap = ScopesCollide
	}
	next := slices.Clone(items)
	if replaceOnConflict && !target.Default.IsZero() {
		for i := range next {
			if i != index && !next[i].Chord.IsZero() && next[i].Chord.Equal(target.Default) && scopesOverlap(target.Scope, next[i].Scope) {
				next[i].Chord = Chord{}
			}
		}
	}
	next[index].Chord = target.Default
	return next, nil, true
}

// ResetAll returns a detached list with all custom items removed and every
// built-in item restored to its Default chord and DefaultScope.
func ResetAll(items []Item) []Item {
	if len(items) == 0 {
		return nil
	}
	out := make([]Item, 0, len(items))
	for _, it := range items {
		if it.Custom {
			continue
		}
		it.Chord = it.Default
		it.Scope = it.DefaultScope
		out = append(out, it)
	}
	return out
}
