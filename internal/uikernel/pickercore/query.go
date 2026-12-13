package pickercore

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HighlightSpan describes one contiguous UTF-8 byte range [Start, End) within
// a matched text string.
type HighlightSpan struct {
	Start   int
	End     int
	Matched bool
}

// Query holds a pre-parsed, canonically case-folded substring search query
// reusable across option filtering and highlight span generation. Its zero
// value represents an empty query.
type Query struct {
	runes []rune
	lps   []int
}

// QueryCache retains one compiled Query keyed by its raw search text so
// repeated frames with unchanged input reuse a single compiled matcher for both
// filtering and highlight spans. Call Clear when search closes or empties.
type QueryCache struct {
	raw      string
	compiled Query
	valid    bool
}

// Compile returns the compiled Query for raw, reusing the cached query when raw
// is unchanged. Empty or whitespace-only queries clear the cache and return the
// zero Query without heap allocations.
func (c *QueryCache) Compile(raw string) Query {
	if raw == "" {
		if c != nil && c.valid {
			c.Clear()
		}
		return Query{}
	}
	if c != nil && c.valid && c.raw == raw {
		return c.compiled
	}
	q := CompileQuery(raw)
	if c == nil {
		return q
	}
	if q.Empty() {
		c.Clear()
		return Query{}
	}
	c.raw = raw
	c.compiled = q
	c.valid = true
	return q
}

// Clear drops any cached raw text and compiled query tables.
func (c *QueryCache) Clear() {
	if c == nil {
		return
	}
	c.raw = ""
	c.compiled = Query{}
	c.valid = false
}

// CompileQuery trims surrounding whitespace and canonically case-folds raw
// into a reusable KMP substring query. Blank queries return the zero Query
// with zero allocations.
func CompileQuery(raw string) Query {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Query{}
	}
	runes := make([]rune, 0, len(trimmed))
	for _, r := range trimmed {
		runes = append(runes, canonicalFoldRune(r))
	}
	if len(runes) == 0 {
		return Query{}
	}
	if len(runes) == 1 {
		return Query{runes: runes}
	}
	lps := make([]int, len(runes))
	for i, length := 1, 0; i < len(runes); {
		if runes[i] == runes[length] {
			length++
			lps[i] = length
			i++
		} else if length > 0 {
			length = lps[length-1]
		} else {
			lps[i] = 0
			i++
		}
	}
	return Query{runes: runes, lps: lps}
}

// Empty reports whether q contains no searchable runes.
func (q Query) Empty() bool {
	return len(q.runes) == 0
}

// Equal reports whether both queries match and highlight the same text.
func (q Query) Equal(other Query) bool {
	return slices.Equal(q.runes, other.runes)
}

func (q Query) matchText(text string) bool {
	if len(q.runes) == 0 {
		return true
	}
	if text == "" {
		return false
	}
	_, matched := q.feedString(0, text)
	return matched
}

// MatchOption reports whether q matches opt across its ID, label, group,
// description, and optional meta fields using case-insensitive substring
// matching identical to space-joined field concatenation without allocating.
func (q Query) MatchOption(opt Option) bool {
	if len(q.runes) == 0 {
		return true
	}
	j := 0
	var matched bool
	if j, matched = q.feedString(j, opt.ID); matched {
		return true
	}
	if j, matched = q.feedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.feedString(j, opt.Label); matched {
		return true
	}
	if j, matched = q.feedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.feedString(j, opt.Group); matched {
		return true
	}
	if j, matched = q.feedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.feedString(j, opt.Description); matched {
		return true
	}
	if opt.Meta != "" {
		if j, matched = q.feedRune(j, ' '); matched {
			return true
		}
		if _, matched = q.feedString(j, opt.Meta); matched {
			return true
		}
	}
	return false
}

// HighlightSpans partitions text into contiguous, non-overlapping UTF-8 byte
// spans marking all case-insensitive occurrences of q. Adjacent or overlapping
// matched ranges are coalesced. An empty text returns nil; an empty or
// non-matching query returns one unmatched span covering all of text. Results
// append into dst[:0] so callers can reuse backing storage.
func (q Query) HighlightSpans(text string, dst []HighlightSpan) []HighlightSpan {
	dst = dst[:0]
	if text == "" {
		return nil
	}
	if len(q.runes) == 0 {
		return append(dst, HighlightSpan{Start: 0, End: len(text), Matched: false})
	}
	m := len(q.runes)
	// Use stack scratch for short labels so steady-state highlight spans avoid
	// heap allocations when callers reuse dst.
	var startsBuf [65]int
	var foldedBuf [64]rune
	starts := startsBuf[:0]
	folded := foldedBuf[:0]
	if len(text) > len(foldedBuf) {
		starts = make([]int, 0, len(text)+1)
		folded = make([]rune, 0, len(text))
	}
	for i, r := range text {
		folded = append(folded, canonicalFoldRune(r))
		starts = append(starts, i)
	}
	starts = append(starts, len(text))
	if m > len(folded) {
		return append(dst, HighlightSpan{Start: 0, End: len(text), Matched: false})
	}

	type interval struct{ start, end int }
	var intervalBuf [16]interval
	intervals := intervalBuf[:0]
	appendInterval := func(start, end int) {
		if len(intervals) > 0 && start <= intervals[len(intervals)-1].end {
			if end > intervals[len(intervals)-1].end {
				intervals[len(intervals)-1].end = end
			}
			return
		}
		intervals = append(intervals, interval{start: start, end: end})
	}

	if m == 1 {
		target := q.runes[0]
		for i, r := range folded {
			if r == target {
				appendInterval(i, i+1)
			}
		}
	} else {
		j := 0
		for i, r := range folded {
			for j > 0 && r != q.runes[j] {
				j = q.lps[j-1]
			}
			if r == q.runes[j] {
				j++
				if j == m {
					appendInterval(i-m+1, i+1)
					j = q.lps[j-1]
				}
			}
		}
	}

	if len(intervals) == 0 {
		return append(dst, HighlightSpan{Start: 0, End: len(text), Matched: false})
	}

	cursor := 0
	for _, iv := range intervals {
		byteStart := starts[iv.start]
		byteEnd := starts[iv.end]
		if byteStart > cursor {
			dst = append(dst, HighlightSpan{Start: cursor, End: byteStart, Matched: false})
		}
		dst = append(dst, HighlightSpan{Start: byteStart, End: byteEnd, Matched: true})
		cursor = byteEnd
	}
	if cursor < len(text) {
		dst = append(dst, HighlightSpan{Start: cursor, End: len(text), Matched: false})
	}
	return dst
}

// FilterOptions returns the subset of unique catalog indices matching q in
// original catalog order. When q is empty, it returns unique directly without
// allocating.
func FilterOptions(catalog OptionCatalog, unique []int, q Query, scratch *IndexScratch) []int {
	if catalog == nil || len(unique) == 0 {
		return nil
	}
	if q.Empty() {
		return unique
	}
	var out []int
	if scratch != nil {
		out = scratch.filtered[:0]
	}
	for _, idx := range unique {
		if q.MatchOption(catalog.OptionAt(idx)) {
			out = append(out, idx)
		}
	}
	if scratch != nil {
		scratch.filtered = out
	}
	return out
}

func (q Query) feedRune(j int, r rune) (int, bool) {
	m := len(q.runes)
	fr := canonicalFoldRune(r)
	if m == 1 {
		return 0, fr == q.runes[0]
	}
	for j > 0 && fr != q.runes[j] {
		j = q.lps[j-1]
	}
	if fr == q.runes[j] {
		j++
		if j == m {
			return j, true
		}
	}
	return j, false
}

func (q Query) feedString(j int, s string) (int, bool) {
	m := len(q.runes)
	if m == 1 {
		target := q.runes[0]
		for _, r := range s {
			if canonicalFoldRune(r) == target {
				return 0, true
			}
		}
		return 0, false
	}
	for _, r := range s {
		fr := canonicalFoldRune(r)
		for j > 0 && fr != q.runes[j] {
			j = q.lps[j-1]
		}
		if fr == q.runes[j] {
			j++
			if j == m {
				return j, true
			}
		}
	}
	return j, false
}

// canonicalFoldRune maps r to a canonical representative of its Unicode
// simple-folding equivalence class (via unicode.SimpleFold), folding U+0130
// ('İ') to 'I' so dotted I matches ASCII I/i while remaining 1:1 in rune count
// for exact UTF-8 byte-offset mapping.
func canonicalFoldRune(r rune) rune {
	if r < utf8.RuneSelf {
		if r >= 'a' && r <= 'z' {
			return r - ('a' - 'A')
		}
		return r
	}
	if r == '\u0130' {
		return 'I'
	}
	minR := r
	for cur := unicode.SimpleFold(r); cur != r; cur = unicode.SimpleFold(cur) {
		if cur < minR {
			minR = cur
		}
	}
	return minR
}
