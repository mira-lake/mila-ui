package shortcutcore

import (
	"strings"
	"unicode"
)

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
	scopes  map[Chord]*scopeIndex
	overlap func(scopeA, scopeB string) bool
}

// IndexBindingsFunc builds a read-only BindingIndex over n bindings supplied by
// at using scopesOverlap. When scopesOverlap is nil, ScopesCollide is used.
func IndexBindingsFunc(n int, at func(i int) Binding, scopesOverlap func(scopeA, scopeB string) bool) *BindingIndex {
	standard := scopesOverlap == nil
	if scopesOverlap == nil {
		scopesOverlap = ScopesCollide
	}
	idx := &BindingIndex{overlap: scopesOverlap}
	if n <= 0 || at == nil {
		return idx
	}
	idx.byChord = make(map[Chord][]Binding, min(n, int(keyCount)*16))
	for i := 0; i < n; i++ {
		b := at(i)
		norm := b.Chord.Normalized()
		if norm.IsZero() {
			continue
		}
		b.Chord = norm
		idx.byChord[norm] = append(idx.byChord[norm], b)
	}
	if standard {
		for ch, rows := range idx.byChord {
			if len(rows) < 16 {
				continue
			}
			if idx.scopes == nil {
				idx.scopes = make(map[Chord]*scopeIndex)
			}
			si := &scopeIndex{local: make(map[uint64][]int)}
			for i, b := range rows {
				if IsGlobalScope(b.Scope) {
					si.global = append(si.global, i)
					continue
				}
				k := scopeHash(b.Scope)
				si.local[k] = append(si.local[k], i)
			}
			idx.scopes[ch] = si
		}
	}
	return idx
}

type scopeIndex struct {
	global []int
	local  map[uint64][]int
}

// Hash a representative from each EqualFold cycle without allocating a
// folded string. A hash hit is always verified with the overlap predicate.
func scopeHash(scope string) uint64 {
	var h uint64
	for _, r := range strings.TrimSpace(scope) {
		if r < '\x80' {
			if 'a' <= r && r <= 'z' {
				r -= 'a' - 'A'
			}
		} else {
			start := r
			for next := unicode.SimpleFold(start); next != start; next = unicode.SimpleFold(next) {
				r = min(r, next)
			}
		}
		h = h*1099511628211 ^ uint64(r)
	}
	return h
}

// Merge local and global positions to preserve the caller's binding order.
// Small buckets, global queries and custom predicates use the original scan.
func (idx *BindingIndex) conflicts(dst []Conflict, ch Chord, id, scope string, first bool) []Conflict {
	if idx == nil {
		return dst
	}
	ch = ch.Normalized()
	rows := idx.byChord[ch]
	si := idx.scopes[ch]
	var local, global []int
	indexed := si != nil && !IsGlobalScope(scope)
	count := len(rows)
	if indexed {
		local, global = si.local[scopeHash(scope)], si.global
		count = len(local) + len(global)
	}
	for i := range count {
		j := i
		if indexed {
			if len(global) == 0 || len(local) > 0 && local[0] < global[0] {
				j, local = local[0], local[1:]
			} else {
				j, global = global[0], global[1:]
			}
		}
		b := rows[j]
		if id != "" && id == b.ID || !idx.overlap(scope, b.Scope) {
			continue
		}
		dst = append(dst, Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope})
		if first {
			break
		}
	}
	return dst
}

// FirstConflict returns the first overlapping binding in idx for chord, or false.
func (idx *BindingIndex) FirstConflict(chord Chord, selfID, selfScope string) (Conflict, bool) {
	var buf [1]Conflict
	got := idx.conflicts(buf[:0], chord, selfID, selfScope, true)
	return buf[0], len(got) > 0
}

// AppendConflicts appends all overlapping bindings in idx for chord in snapshot
// order into dst without allocating when dst has enough capacity.
func (idx *BindingIndex) AppendConflicts(dst []Conflict, chord Chord, selfID, selfScope string) []Conflict {
	return idx.conflicts(dst, chord, selfID, selfScope, false)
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
