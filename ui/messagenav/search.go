package messagenav

import (
	"slices"
	"strconv"
	"strings"
)

// A host can overwrite any entry between builds, including in the same slice.
// Keep a value snapshot and invalidate a row's search text only when one of its
// three searchable fields changes.
type directorySource struct {
	entries []Entry
	folded  []string
}

func (s *directorySource) update(entries []Entry) bool {
	changed := len(s.entries) != len(entries)
	if changed {
		s.entries = resizeSource(s.entries, len(entries))
		if s.folded != nil {
			s.folded = resizeSource(s.folded, len(entries))
		}
	}
	for i := range entries {
		old, next := &s.entries[i], &entries[i]
		if *old == *next {
			continue
		}
		if s.folded != nil && (old.Label != next.Label || old.Detail != next.Detail || old.Meta != next.Meta) {
			s.folded[i] = ""
		}
		*old = *next
		changed = true
	}
	return changed
}

func resizeSource[T any](rows []T, n int) []T {
	switch {
	case n > len(rows):
		return slices.Grow(rows, n-len(rows))[:n]
	case cap(rows)/2 > n:
		return slices.Clone(rows[:n])
	default:
		clear(rows[n:])
		return rows[:n]
	}
}

func (s *directorySource) contains(i int, query string) bool {
	if s.folded == nil {
		s.folded = make([]string, len(s.entries))
	}
	if s.folded[i] == "" {
		e := &s.entries[i]
		s.folded[i] = strings.ToLower(e.Label + "\n" + e.Detail + "\n" + e.Meta)
	}
	return strings.Contains(s.folded[i], query)
}

type directoryProjection struct {
	source             directorySource
	matches            []Entry
	query              string
	numbered, chapters bool
	maxRound           int
}

func (p *directoryProjection) apply(entries []Entry, query string, numbered, chapters bool) ([]Entry, int) {
	if len(entries) == 0 {
		*p = directoryProjection{}
		return nil, 0
	}
	if query == "" && !chapters {
		*p = directoryProjection{}
		maxRound := 0
		if numbered {
			for _, e := range entries {
				maxRound = max(maxRound, e.Round)
			}
		}
		return entries, maxRound
	}
	if query == "" {
		p.source.folded = nil
	}
	if !p.source.update(entries) && p.query == query && p.numbered == numbered && p.chapters == chapters {
		return p.matches, p.maxRound
	}
	p.query, p.numbered, p.chapters = query, numbered, chapters
	if cap(p.matches)/2 > len(entries) {
		p.matches = nil
	}
	matches := p.matches[:0]
	p.maxRound = 0
	round, numeric := queryRound(query)
	for i, e := range p.source.entries {
		switch {
		case chapters && e.Kind != Chapter:
			continue
		case numbered && numeric:
			if e.Round != round {
				continue
			}
		case query != "" && !p.source.contains(i, query):
			continue
		}
		matches = append(matches, e)
		p.maxRound = max(p.maxRound, e.Round)
	}
	if len(matches) < len(p.matches) {
		clear(p.matches[len(matches):])
	}
	p.matches = matches
	return matches, p.maxRound
}

func queryRound(query string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimPrefix(query, "#"))
	return n, err == nil && n > 0
}
