// Package searchmatch provides case-insensitive substring and multi-token
// match segmentation and restrained inline highlight rendering for filterable
// lists, palettes, pickers, selects, and trees.
package searchmatch

import (
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// MatchMode controls how a query string is parsed and matched against text.
type MatchMode uint8

const (
	// ModeTokens splits the query on Unicode whitespace and matches each
	// distinct token independently (for multi-word command search).
	ModeTokens MatchMode = iota
	// ModeSubstring trims surrounding whitespace and matches the remaining
	// query as a single contiguous case-insensitive substring (for file-path
	// and picker search).
	ModeSubstring
)

// Span describes one contiguous byte range [Start, End) within the original
// text. Start and End always align to valid UTF-8 rune boundaries.
type Span = kernelbase.HighlightSpan

// Query holds a pre-parsed, canonically case-folded search query reusable
// across both candidate filtering and highlight span generation with identical
// matching semantics. Its zero value represents an empty query.
type Query struct {
	tokens []kernelbase.FoldQuery
	multi  *multiMatcher
}

// Compile parses and canonically case-folds query using mode. Callers filtering
// and rendering a list should compile once per query change and reuse the
// resulting Query across MatchAll and Spans.
func Compile(query string, mode MatchMode) Query {
	var fields []string
	if mode == ModeSubstring {
		fields = []string{query}
	} else {
		fields = strings.Fields(query)
	}
	// For small queries, independent scans avoid constructing a trie.
	if len(fields) > 8 {
		return Query{multi: compileMulti(fields)}
	}
	q := Query{tokens: make([]kernelbase.FoldQuery, 0, len(fields))}
next:
	for _, field := range fields {
		token := kernelbase.CompileFoldQuery(field)
		if token.Empty() {
			continue
		}
		for _, prev := range q.tokens {
			if prev.Equal(token) {
				continue next
			}
		}
		q.tokens = append(q.tokens, token)
	}
	return q
}

// Empty reports whether q contains no searchable tokens.
func (q Query) Empty() bool {
	return q.multi == nil && len(q.tokens) == 0
}

// MatchAll reports whether every token in q matches text. An empty query always
// returns true. In ModeSubstring, MatchAll tests contiguous substring inclusion.
func (q Query) MatchAll(text string) bool {
	return q.MatchAllFields(text)
}

// MatchAllFields reports whether every token in q matches at least one string
// in fields without concatenating them. Intended for ModeTokens queries where
// whitespace separates tokens.
func (q Query) MatchAllFields(fields ...string) bool {
	if q.multi != nil {
		return q.multi.matchAll(fields)
	}
	for _, token := range q.tokens {
		matched := false
		for _, field := range fields {
			if field == "" {
				continue
			}
			if _, ok := token.FeedString(0, field); ok {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// Spans partitions text into contiguous, non-overlapping spans marking all
// case-insensitive occurrences of q's tokens. Adjacent spans with the same
// Matched state are coalesced. An empty text returns nil; a query with
// no matching tokens returns one unmatched span covering all of text.
func (q Query) Spans(text string) []Span {
	if text == "" {
		return nil
	}
	bounds := q.matchBounds(text)
	if len(bounds) == 0 {
		return []Span{{End: len(text)}}
	}
	matched := bounds[0] == 0
	if matched {
		bounds = bounds[1:]
	}
	if bounds[len(bounds)-1] < len(text) {
		bounds = append(bounds, len(text))
	}
	spans := make([]Span, len(bounds))
	start := 0
	for j, end := range bounds {
		spans[j] = Span{Start: start, End: end, Matched: matched}
		start, matched = end, !matched
	}
	return spans
}

// Ranges returns only the coalesced matches in text, in byte order.
func (q Query) Ranges(text string) []SpanRange {
	bounds := q.matchBounds(text)
	if len(bounds) == 0 {
		return nil
	}
	ranges := make([]SpanRange, len(bounds)/2)
	for i := range ranges {
		ranges[i] = SpanRange{Start: bounds[2*i], End: bounds[2*i+1]}
	}
	return ranges
}

// matchBounds returns byte offsets in start/end pairs, or nil for no matches.
func (q Query) matchBounds(text string) []int {
	// Count open matches at each rune boundary. Overlaps and adjacent
	// matches coalesce without sorting or retaining individual intervals.
	var delta []int
	mark := func(end, length int) {
		if delta == nil {
			delta = make([]int, utf8.RuneCountInString(text)+1)
		}
		delta[end-length]++
		delta[end]--
	}
	if q.multi != nil {
		n := &q.multi.root
		i := 0
		for _, r := range text {
			i++
			n = n.step(kernelbase.CanonicalFoldRune(r))
			// All other matches ending here lie inside the longest.
			if n.output != nil {
				mark(i, n.output.length)
			}
		}
	}
	for _, token := range q.tokens {
		state, i := 0, 0
		for _, r := range text {
			i++
			var hit bool
			state, hit = token.FeedRune(state, r)
			if hit {
				mark(i, token.RuneCount())
			}
		}
	}
	if delta == nil {
		return nil
	}
	// Reuse consumed deltas for byte boundaries so the result needs
	// only one allocation even for alternating matches and gaps.
	bounds := delta[:0]
	depth, i := 0, 0
	for offset := range text {
		wasMatched := depth > 0
		depth += delta[i]
		i++
		if wasMatched != (depth > 0) {
			bounds = append(bounds, offset)
		}
	}
	if depth > 0 {
		bounds = append(bounds, len(text))
	}
	return bounds
}
