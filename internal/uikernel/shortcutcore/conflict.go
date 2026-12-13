package shortcutcore

import "strings"

// Binding describes a caller-owned shortcut entry for scope-aware conflict checks.
type Binding struct {
	ID    string
	Label string
	Scope string
	Chord Chord
}

// Conflict identifies an existing binding that overlaps a candidate or active chord.
type Conflict struct {
	ID    string
	Label string
	Scope string
}

// ScopesCollide reports the default scope-overlap rule when no custom overlap
// predicate is supplied. Global scopes ("", "Always", "always", "global", "*")
// overlap all scopes, and identical scope strings overlap case-insensitively.
func ScopesCollide(scopeA, scopeB string) bool {
	a := strings.TrimSpace(scopeA)
	b := strings.TrimSpace(scopeB)
	if IsGlobalScope(a) || IsGlobalScope(b) {
		return true
	}
	return strings.EqualFold(a, b)
}

// IsGlobalScope reports whether scope applies globally ("", "*", "Always",
// "global"), ignoring surrounding whitespace and letter case.
func IsGlobalScope(scope string) bool {
	s := strings.TrimSpace(scope)
	return s == "" || s == "*" || strings.EqualFold(s, "always") || strings.EqualFold(s, "global")
}

// BindingIndex pre-indexes a binding snapshot by normalized chord so lists of
// recorders can check pending and persistent conflicts without scanning every
// binding on each row.
type BindingIndex struct {
	byChord map[Chord][]Binding
	overlap func(scopeA, scopeB string) bool
}

// IndexBindingsFunc builds a read-only BindingIndex over n bindings supplied by
// at using scopesOverlap. When scopesOverlap is nil, ScopesCollide is used.
func IndexBindingsFunc(n int, at func(i int) Binding, scopesOverlap func(scopeA, scopeB string) bool) *BindingIndex {
	if scopesOverlap == nil {
		scopesOverlap = ScopesCollide
	}
	idx := &BindingIndex{overlap: scopesOverlap}
	if n <= 0 || at == nil {
		return idx
	}
	idx.byChord = make(map[Chord][]Binding, n)
	for i := 0; i < n; i++ {
		b := at(i)
		norm := b.Chord.Normalized()
		if norm.IsZero() {
			continue
		}
		b.Chord = norm
		idx.byChord[norm] = append(idx.byChord[norm], b)
	}
	return idx
}

// FirstConflict returns the first overlapping binding in idx for chord, or false.
func (idx *BindingIndex) FirstConflict(chord Chord, selfID, selfScope string) (Conflict, bool) {
	if idx == nil || len(idx.byChord) == 0 {
		return Conflict{}, false
	}
	n := chord.Normalized()
	if n.IsZero() {
		return Conflict{}, false
	}
	for _, b := range idx.byChord[n] {
		if selfID != "" && b.ID == selfID {
			continue
		}
		if idx.overlap(selfScope, b.Scope) {
			return Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope}, true
		}
	}
	return Conflict{}, false
}

// AppendConflicts appends all overlapping bindings in idx for chord in snapshot
// order into dst without allocating when dst has enough capacity.
func (idx *BindingIndex) AppendConflicts(dst []Conflict, chord Chord, selfID, selfScope string) []Conflict {
	if idx == nil || len(idx.byChord) == 0 {
		return dst
	}
	n := chord.Normalized()
	if n.IsZero() {
		return dst
	}
	for _, b := range idx.byChord[n] {
		if selfID != "" && b.ID == selfID {
			continue
		}
		if idx.overlap(selfScope, b.Scope) {
			dst = append(dst, Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope})
		}
	}
	return dst
}

// MatchBindingConflict reports whether binding overlaps candidate for
// (selfID, selfScope) under overlap (defaulting to ScopesCollide when nil).
func MatchBindingConflict(candidate Chord, selfID, selfScope string, binding Binding, overlap func(scopeA, scopeB string) bool) (Conflict, bool) {
	cand := candidate.Normalized()
	if cand.IsZero() {
		return Conflict{}, false
	}
	if selfID != "" && binding.ID == selfID {
		return Conflict{}, false
	}
	bChord := binding.Chord.Normalized()
	if bChord.IsZero() || bChord != cand {
		return Conflict{}, false
	}
	if overlap == nil {
		overlap = ScopesCollide
	}
	if !overlap(selfScope, binding.Scope) {
		return Conflict{}, false
	}
	return Conflict{ID: binding.ID, Label: binding.Label, Scope: binding.Scope}, true
}

// ConflictLabel extracts the display action name (falling back to ID) and
// non-global scope label for a single conflict. Global scopes return "".
func ConflictLabel(conf Conflict) (action, scope string) {
	action = strings.TrimSpace(conf.Label)
	if action == "" {
		action = conf.ID
	}
	scope = strings.TrimSpace(conf.Scope)
	if IsGlobalScope(scope) {
		scope = ""
	}
	return action, scope
}

// JoinConflictLabels formats two or more active conflicts into a comma-separated
// summary such as "Find (editorFocus), Global Search".
func JoinConflictLabels(conflicts []Conflict) string {
	var b strings.Builder
	for i, conf := range conflicts {
		if i > 0 {
			b.WriteString(", ")
		}
		action, scope := ConflictLabel(conf)
		b.WriteString(action)
		if scope != "" {
			b.WriteString(" (")
			b.WriteString(scope)
			b.WriteByte(')')
		}
	}
	return b.String()
}
