// Package searchmatch provides case-insensitive substring and multi-token
// match segmentation and restrained inline highlight rendering for filterable
// lists, palettes, pickers, selects, and trees.
package searchmatch

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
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
type Span struct {
	Start   int
	End     int
	Matched bool
}

type compiledToken struct {
	runes []rune
	lps   []int
}

// Query holds a pre-parsed, canonically case-folded search query reusable
// across both candidate filtering and highlight span generation with identical
// matching semantics. Its zero value represents an empty query.
type Query struct {
	mode   MatchMode
	tokens []compiledToken
}

// Compile parses and canonically case-folds query using mode. Callers filtering
// and rendering a list should compile once per query change and reuse the
// resulting Query across MatchAll/MatchAny and Spans/TextWithQuery.
func Compile(query string, mode MatchMode) Query {
	q := Query{mode: mode}
	switch mode {
	case ModeSubstring:
		trimmed := strings.TrimSpace(query)
		if trimmed == "" {
			return q
		}
		tok := foldStringToRunes(trimmed)
		if len(tok) > 0 {
			q.tokens = []compiledToken{compileToken(tok)}
		}
	default:
		fields := strings.Fields(query)
		if len(fields) == 0 {
			return q
		}
		tokens := make([]compiledToken, 0, len(fields))
		for _, field := range fields {
			tok := foldStringToRunes(field)
			if len(tok) == 0 || containsCompiledToken(tokens, tok) {
				continue
			}
			tokens = append(tokens, compileToken(tok))
		}
		q.tokens = tokens
	}
	return q
}

// Empty reports whether q contains no searchable tokens.
func (q Query) Empty() bool {
	return len(q.tokens) == 0
}

// Mode returns the MatchMode used when compiling q.
func (q Query) Mode() MatchMode {
	return q.mode
}

// MatchAny reports whether at least one token in q matches text. Returns false
// when q is empty or text is empty.
func (q Query) MatchAny(text string) bool {
	if len(q.tokens) == 0 || text == "" {
		return false
	}
	runes := foldStringToRunes(text)
	for i := range q.tokens {
		if kmpContains(runes, &q.tokens[i]) {
			return true
		}
	}
	return false
}

// MatchAll reports whether every token in q matches text. An empty query always
// returns true. In ModeSubstring, MatchAll tests contiguous substring inclusion.
func (q Query) MatchAll(text string) bool {
	if len(q.tokens) == 0 {
		return true
	}
	if text == "" {
		return false
	}
	runes := foldStringToRunes(text)
	for i := range q.tokens {
		if !kmpContains(runes, &q.tokens[i]) {
			return false
		}
	}
	return true
}

type runeInterval struct {
	start int
	end   int
}

// Spans partitions text into contiguous, non-overlapping spans marking all
// case-insensitive occurrences of q's tokens. Adjacent spans with the same
// Matched state are coalesced. An empty text returns nil; an empty query or a
// non-matching query returns one unmatched span covering all of text.
func (q Query) Spans(text string) []Span {
	if text == "" {
		return nil
	}
	if len(q.tokens) == 0 {
		return []Span{{Start: 0, End: len(text), Matched: false}}
	}
	runes, starts := foldTextWithOffsets(text)
	var intervals []runeInterval
	for i := range q.tokens {
		intervals = kmpCollectIntervals(runes, &q.tokens[i], intervals)
	}
	if len(intervals) == 0 {
		return []Span{{Start: 0, End: len(text), Matched: false}}
	}
	if len(q.tokens) > 1 && len(intervals) > 1 {
		intervals = mergeIntervals(intervals)
	}

	spans := make([]Span, 0, len(intervals)*2+1)
	cursor := 0
	for _, iv := range intervals {
		byteStart := starts[iv.start]
		byteEnd := starts[iv.end]
		if byteStart > cursor {
			spans = append(spans, Span{Start: cursor, End: byteStart, Matched: false})
		}
		spans = append(spans, Span{Start: byteStart, End: byteEnd, Matched: true})
		cursor = byteEnd
	}
	if cursor < len(text) {
		spans = append(spans, Span{Start: cursor, End: len(text), Matched: false})
	}
	return spans
}

// MatchSpans partitions text into contiguous spans matching whitespace-separated
// tokens in query (ModeTokens).
func MatchSpans(text, query string) []Span {
	return Compile(query, ModeTokens).Spans(text)
}

// MatchSubstringSpans partitions text into contiguous spans matching trimmed
// query as a single contiguous substring (ModeSubstring).
func MatchSubstringSpans(text, query string) []Span {
	return Compile(query, ModeSubstring).Spans(text)
}

// HasMatch reports whether at least one whitespace-separated token in query
// matches text case-insensitively. Returns false when text or query is blank.
func HasMatch(text, query string) bool {
	return Compile(query, ModeTokens).MatchAny(text)
}

// MatchAllTokens reports whether every whitespace-separated token in query
// appears in text case-insensitively. A blank query always matches.
func MatchAllTokens(text, query string) bool {
	return Compile(query, ModeTokens).MatchAll(text)
}

// ContainsSubstring reports whether trimmed query appears as a contiguous
// case-insensitive substring of text. A blank query always matches.
func ContainsSubstring(text, query string) bool {
	return Compile(query, ModeSubstring).MatchAll(text)
}

// canonicalFoldRune maps r to a canonical representative of its Unicode
// simple-folding equivalence class (via unicode.SimpleFold), while also folding
// U+0130 ('İ') to 'I' so Turkish dotted I matches ASCII I/i while remaining 1:1
// in rune count for exact UTF-8 byte-offset mapping.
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

func foldStringToRunes(s string) []rune {
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		runes = append(runes, canonicalFoldRune(r))
	}
	return runes
}

func foldTextWithOffsets(text string) (runes []rune, starts []int) {
	runes = make([]rune, 0, len(text))
	starts = make([]int, 0, len(text)+1)
	for i, r := range text {
		runes = append(runes, canonicalFoldRune(r))
		starts = append(starts, i)
	}
	starts = append(starts, len(text))
	return runes, starts
}

func containsCompiledToken(list []compiledToken, target []rune) bool {
	for i := range list {
		if slices.Equal(list[i].runes, target) {
			return true
		}
	}
	return false
}

func compileToken(runes []rune) compiledToken {
	if len(runes) <= 1 {
		return compiledToken{runes: runes}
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
	return compiledToken{runes: runes, lps: lps}
}

func kmpContains(haystack []rune, tok *compiledToken) bool {
	m := len(tok.runes)
	if m == 0 || m > len(haystack) {
		return false
	}
	if m == 1 {
		return slices.Contains(haystack, tok.runes[0])
	}
	j := 0
	for _, r := range haystack {
		for j > 0 && r != tok.runes[j] {
			j = tok.lps[j-1]
		}
		if r == tok.runes[j] {
			j++
			if j == m {
				return true
			}
		}
	}
	return false
}

func kmpCollectIntervals(haystack []rune, tok *compiledToken, dst []runeInterval) []runeInterval {
	m := len(tok.runes)
	if m == 0 || m > len(haystack) {
		return dst
	}
	base := len(dst)
	appendCoalesced := func(start, end int) {
		if len(dst) > base && start <= dst[len(dst)-1].end {
			if end > dst[len(dst)-1].end {
				dst[len(dst)-1].end = end
			}
			return
		}
		dst = append(dst, runeInterval{start: start, end: end})
	}
	if m == 1 {
		target := tok.runes[0]
		for i, r := range haystack {
			if r == target {
				appendCoalesced(i, i+1)
			}
		}
		return dst
	}
	j := 0
	for i, r := range haystack {
		for j > 0 && r != tok.runes[j] {
			j = tok.lps[j-1]
		}
		if r == tok.runes[j] {
			j++
			if j == m {
				appendCoalesced(i-m+1, i+1)
				j = tok.lps[j-1]
			}
		}
	}
	return dst
}

func mergeIntervals(intervals []runeInterval) []runeInterval {
	sort.Slice(intervals, func(_i, _j int) bool {
		return func(a, b runeInterval) int {
			if d := cmp.Compare(a.start, b.start); d != 0 {
				return d
			}
			return cmp.Compare(a.end, b.end)
		}(intervals[_i], intervals[_j]) < 0
	},
	)
	out := intervals[:1]
	for _, iv := range intervals[1:] {
		last := &out[len(out)-1]
		if iv.start <= last.end {
			if iv.end > last.end {
				last.end = iv.end
			}
		} else {
			out = append(out, iv)
		}
	}
	return out
}
