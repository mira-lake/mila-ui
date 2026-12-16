package keybindingscore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

// item describes a caller-owned keyboard shortcut binding row.
type item struct {
	ID           string
	Group        string
	Title        string
	DefaultScope string
	Scope        string
	Default      shortcutcore.Chord
	Chord        shortcutcore.Chord
	Custom       bool
	SearchTerms  []string
}

// ConflictIdentity uniquely identifies one conflicting binding in a given scope.
type ConflictIdentity struct {
	ID    string
	Scope string
}

// isGlobalScope reports whether scope applies globally ("", "*", "Always", "global").
func isGlobalScope(scope string) bool {
	return shortcutcore.IsGlobalScope(scope)
}

// scopesCollide reports whether two "When" scope expressions can be active at
// the same time. Global scopes collide with all scopes; non-global scopes
// collide when equal case-insensitively after trimming.
func scopesCollide(scopeA, scopeB string) bool {
	return shortcutcore.ScopesCollide(scopeA, scopeB)
}

// NormalizeWhenJSON normalizes a scope expression for JSON export, returning an
// empty string for global scopes so the "when" property is omitted.
func NormalizeWhenJSON(scope string) string {
	s := strings.TrimSpace(scope)
	if shortcutcore.IsGlobalScope(s) {
		return ""
	}
	return s
}

// findConflicts returns every item in items whose ID differs from excludeID
// (or every item when excludeID is empty), whose non-zero Chord equals chord,
// and whose Scope overlaps scope under scopesOverlap (defaulting to
// scopesCollide when nil).
func findConflicts(items []item, excludeID, scope string, chord shortcutcore.Chord, scopesOverlap func(a, b string) bool) []item {
	indices := FindConflictIndices(len(items), excludeID, scope, chord, scopesOverlap, func(i int) (string, string, shortcutcore.Chord) {
		it := items[i]
		return it.ID, it.Scope, it.Chord
	})
	if len(indices) == 0 {
		return nil
	}
	out := make([]item, len(indices))
	for i, idx := range indices {
		out[i] = items[idx]
	}
	return out
}

// FindConflictIndices returns indices of overlapping bindings from an indexed
// collection without requiring callers to copy items into []Item.
func FindConflictIndices(n int, excludeID, scope string, chord shortcutcore.Chord, scopesOverlap func(a, b string) bool, itemAt func(i int) (id, itemScope string, itemChord shortcutcore.Chord)) []int {
	target := chord.Normalized()
	if target.IsZero() {
		return nil
	}
	if scopesOverlap == nil {
		scopesOverlap = shortcutcore.ScopesCollide
	}
	var out []int
	for i := range n {
		id, itemScope, itemChord := itemAt(i)
		if (excludeID == "" || id != excludeID) && !itemChord.IsZero() && itemChord.Equal(target) && scopesOverlap(scope, itemScope) {
			out = append(out, i)
		}
	}
	return out
}

// FindNewScopeConflict returns the index of the first item (other than selfID)
// whose chord matches chord and whose scope overlaps nextScope without already
// overlapping oldScope, or -1 if no new overlap is introduced.
func FindNewScopeConflict(n int, selfID, oldScope, nextScope string, chord shortcutcore.Chord, scopesOverlap func(a, b string) bool, itemAt func(i int) (id, itemScope string, itemChord shortcutcore.Chord)) int {
	target := chord.Normalized()
	if target.IsZero() {
		return -1
	}
	if scopesOverlap == nil {
		scopesOverlap = shortcutcore.ScopesCollide
	}
	for i := range n {
		id, itemScope, itemChord := itemAt(i)
		if id != selfID && !itemChord.IsZero() && itemChord.Equal(target) &&
			scopesOverlap(nextScope, itemScope) && !scopesOverlap(oldScope, itemScope) {
			return i
		}
	}
	return -1
}

// AddConfirmation tracks an explicit user "Use anyway" confirmation in an Add
// binding flow so submission can verify every current conflict was covered.
type AddConfirmation struct {
	chord     shortcutcore.Chord
	scope     string
	conflicts map[ConflictIdentity]struct{}
}

// Clear resets any recorded conflict confirmation.
func (c *AddConfirmation) Clear() {
	if c == nil {
		return
	}
	c.chord = shortcutcore.Chord{}
	c.scope = ""
	clear(c.conflicts)
	c.conflicts = nil
}

// Record stores an explicit confirmation for (scope, chord) covering conflicts.
func (c *AddConfirmation) Record(scope string, chord shortcutcore.Chord, conflicts []ConflictIdentity) {
	if c == nil {
		return
	}
	c.Clear()
	c.chord = chord.Normalized()
	c.scope = scope
	if len(conflicts) > 0 {
		c.conflicts = make(map[ConflictIdentity]struct{}, len(conflicts))
		for _, cf := range conflicts {
			c.conflicts[cf] = struct{}{}
		}
	}
}

// Covers reports whether c covers every conflict in current for (scope, chord).
// When false, uncoveredIdx is the index in current of the first uncovered
// conflict (or -1 if current is empty).
func (c *AddConfirmation) Covers(scope string, chord shortcutcore.Chord, current []ConflictIdentity) (allCovered bool, uncoveredIdx int) {
	if len(current) == 0 {
		return true, -1
	}
	if c == nil || c.scope != scope || c.chord.IsZero() || !c.chord.Equal(chord) || len(c.conflicts) == 0 {
		return false, 0
	}
	for i, cf := range current {
		if _, ok := c.conflicts[cf]; !ok {
			return false, i
		}
	}
	return true, -1
}
