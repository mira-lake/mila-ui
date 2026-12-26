package messagenavcore

import (
	"math"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	maxTextScratchRunes = 4096
	maxFoldedBytes      = 4 << 20
	maxTextScratchBytes = 8192
)

func normalizeQuery(raw string) string {
	return kernelbase.NormalizeQuery(raw)
}

// QueryRound extracts an exact turn number from a normalized search query.
func QueryRound(query string) (int, bool) {
	s := strings.TrimPrefix(query, "#")
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '+' {
		s = s[1:]
		if len(s) == 0 {
			return 0, false
		}
	}
	n := 0
	for i := range len(s) {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int(c - '0')
		if n > (math.MaxInt-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, n > 0
}

// MatchesEntry checks the filters using a normalized query from SyncQuery.
func MatchesEntry(e Entry, query string, numbered, chapters, excludeReverted bool) bool {
	return matchesEntry(e, query, numbered, chapters, excludeReverted, false)
}

func matchesEntry(e Entry, query string, numbered, chapters, excludeReverted, projected bool) bool {
	if excludeReverted && e.Reverted {
		return false
	}
	if chapters && e.Kind != KindChapter {
		return false
	}
	if numbered {
		if round, numeric := QueryRound(query); numeric {
			return e.Round == round
		}
	}
	if projected || query == "" {
		return true
	}
	var buf [32]patternRune
	return compilePattern(buf[:0], query).matches(e)
}

// A host can overwrite any entry between builds, including in the same slice.
// Keep a value snapshot and invalidate a row's search text only when one of its
// three searchable fields changes.
type directorySource struct {
	entries []Entry
	folded  []string
}

func (s *directorySource) update(entries EntryCatalog) bool {
	n := 0
	if entries != nil {
		n = entries.EntryCount()
	}
	changed := len(s.entries) != n
	if changed {
		s.entries = resize(s.entries, n)
		if s.folded != nil {
			s.folded = resize(s.folded, n)
		}
	}
	for i := range n {
		old := &s.entries[i]
		next := entries.EntryAt(i)
		if *old == next {
			continue
		}
		if s.folded != nil && (old.Label != next.Label || old.Detail != next.Detail || old.Meta != next.Meta) {
			s.folded[i] = ""
		}
		*old = next
		changed = true
	}
	return changed
}

func resize[T any](rows []T, n int) []T {
	switch {
	case n > cap(rows):
		next := make([]T, n, max(n, cap(rows)*2))
		copy(next, rows)
		return next
	case n > len(rows):
		return rows[:n]
	case cap(rows)/2 > n:
		next := make([]T, n)
		copy(next, rows[:n])
		return next
	default:
		clear(rows[n:])
		return rows[:n]
	}
}

// Keep short rows hot across keystrokes. The budget is charged in display
// order on every rebuild, so edits and removals need no separate accounting.
func (s *directorySource) contains(i int, query string, remaining *int, needle *pattern) bool {
	e := s.entries[i]
	size := len(e.Label) + len(e.Detail) + len(e.Meta) + 2
	if size <= maxTextScratchBytes && size <= *remaining {
		if s.folded == nil {
			s.folded = make([]string, len(s.entries))
		}
		if s.folded[i] == "" {
			s.folded[i] = strings.ToLower(e.Label + "\n" + e.Detail + "\n" + e.Meta)
		}
		if n := len(s.folded[i]); n <= *remaining && n <= maxTextScratchBytes {
			*remaining -= n
			return strings.Contains(s.folded[i], query)
		}
	}
	if s.folded != nil {
		s.folded[i] = ""
	}
	if len(*needle) == 0 {
		*needle = compilePattern(nil, query)
	}
	return needle.matches(e)
}

// DirectoryProjection caches a value snapshot and matching source indices for
// literal case-insensitive, round-number, and chapter-only directory filtering.
// When filtering is active, DirectoryProjection implements EntryCatalog over
// its build-time snapshot so displayed identities stay consistent even if the
// host mutates its slice between build and event dispatch.
type DirectoryProjection struct {
	source             directorySource
	matchIndices       []int
	query              string
	numbered, chapters bool
	maxRound           int
}

// EntryCount returns the number of projected matching entries in the build
// snapshot.
func (p *DirectoryProjection) EntryCount() int {
	if p == nil {
		return 0
	}
	return len(p.matchIndices)
}

// EntryAt returns the snapshot entry at projected position i.
func (p *DirectoryProjection) EntryAt(i int) Entry {
	return p.source.entries[p.matchIndices[i]]
}

// Reset drops all cached snapshots, folded strings, and match indices.
func (p *DirectoryProjection) Reset() {
	if p == nil {
		return
	}
	*p = DirectoryProjection{}
}

// Apply projects entries under a normalized query from SyncQuery, numbered
// round matching, and chapter-only filtering. Read the projected snapshot
// via EntryCount and EntryAt when filtered is true. Otherwise use entries directly.
func (p *DirectoryProjection) Apply(entries EntryCatalog, query string, numbered, chapters bool) (filtered bool, maxRound int) {
	if entries == nil || entries.EntryCount() == 0 {
		*p = DirectoryProjection{}
		return false, 0
	}
	n := entries.EntryCount()
	if query == "" && !chapters {
		*p = DirectoryProjection{}
		if numbered {
			for i := range n {
				maxRound = max(maxRound, entries.EntryAt(i).Round)
			}
		}
		return false, maxRound
	}
	round, numeric := QueryRound(query)
	if query == "" || (numbered && numeric) {
		p.source.folded = nil
	}
	if !p.source.update(entries) && p.query == query && p.numbered == numbered && p.chapters == chapters {
		return true, p.maxRound
	}
	p.query, p.numbered, p.chapters = query, numbered, chapters
	if cap(p.matchIndices)/2 > n {
		p.matchIndices = nil
	}
	matches := p.matchIndices[:0]
	p.maxRound = 0
	remaining := maxFoldedBytes
	var needle pattern
	for i := range p.source.entries {
		e := &p.source.entries[i]
		switch {
		case chapters && e.Kind != KindChapter:
			if p.source.folded != nil {
				p.source.folded[i] = ""
			}
			continue
		case numbered && numeric:
			if e.Round != round {
				continue
			}
		case query != "" && !p.source.contains(i, query, &remaining, &needle):
			continue
		}
		matches = append(matches, i)
		p.maxRound = max(p.maxRound, e.Round)
	}
	p.matchIndices = matches
	return true, p.maxRound
}

func containsLowerFast(text, lowerQuery string) bool {
	if strings.Contains(text, lowerQuery) {
		return true
	}
	var buf [32]patternRune
	p := compilePattern(buf[:0], lowerQuery)
	end, _ := p.scan(text, 0)
	return end >= 0
}

// SourceText chooses Detail over Label when a non-empty normalized query matches
// only the detail text.
func SourceText(label, detail, query string) string {
	if query != "" && !containsLowerFast(label, query) && containsLowerFast(detail, query) {
		return detail
	}
	return label
}
