// Package searchmatch provides case-insensitive substring/multi-token match
// segmentation and restrained inline highlight rendering for filterable lists,
// palettes, pickers, selects, and trees.
package searchmatch

import (
	"slices"
	"strings"
	"unicode"
)

// Span describes one contiguous byte range [Start, End) within the original
// text. Start and End always align to valid UTF-8 rune boundaries.
type Span struct {
	Start   int
	End     int
	Matched bool
}

// MatchSpans partitions text into contiguous, non-overlapping spans marking
// all case-insensitive occurrences of each whitespace-separated token in query.
// Adjacent spans with the same Matched state are coalesced. An empty text
// returns nil; a blank query returns one unmatched span covering all of text.
func MatchSpans(text, query string) []Span {
	if text == "" {
		return nil
	}
	tokens := foldQueryTokens(query)
	if len(tokens) == 0 {
		return []Span{{Start: 0, End: len(text), Matched: false}}
	}
	runes, starts := foldTextRunes(text)
	matched := make([]bool, len(runes))
	anyHit := false
	for _, tok := range tokens {
		if markTokenMatches(runes, tok, matched) {
			anyHit = true
		}
	}
	if !anyHit {
		return []Span{{Start: 0, End: len(text), Matched: false}}
	}

	var spans []Span
	runStart := 0
	for i := 1; i < len(matched); i++ {
		if matched[i] != matched[runStart] {
			spans = append(spans, Span{
				Start:   starts[runStart],
				End:     starts[i],
				Matched: matched[runStart],
			})
			runStart = i
		}
	}
	spans = append(spans, Span{
		Start:   starts[runStart],
		End:     len(text),
		Matched: matched[runStart],
	})
	return spans
}

// HasMatch reports whether at least one whitespace-separated token in query
// matches text case-insensitively. Returns false when text or query is blank.
func HasMatch(text, query string) bool {
	if text == "" {
		return false
	}
	tokens := foldQueryTokens(query)
	if len(tokens) == 0 {
		return false
	}
	runes, _ := foldTextRunes(text)
	for _, tok := range tokens {
		if findTokenIndex(runes, tok, 0) >= 0 {
			return true
		}
	}
	return false
}

// MatchAllTokens reports whether every whitespace-separated token in query
// appears in text case-insensitively. A blank query always matches.
func MatchAllTokens(text, query string) bool {
	tokens := foldQueryTokens(query)
	if len(tokens) == 0 {
		return true
	}
	if text == "" {
		return false
	}
	runes, _ := foldTextRunes(text)
	for _, tok := range tokens {
		if findTokenIndex(runes, tok, 0) < 0 {
			return false
		}
	}
	return true
}

func foldQueryTokens(query string) [][]rune {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return nil
	}
	tokens := make([][]rune, 0, len(fields))
	for _, field := range fields {
		tok := make([]rune, 0, len(field))
		for _, r := range field {
			tok = append(tok, unicode.ToLower(r))
		}
		if len(tok) > 0 && !containsRuneSlice(tokens, tok) {
			tokens = append(tokens, tok)
		}
	}
	return tokens
}

func containsRuneSlice(list [][]rune, target []rune) bool {
	for _, existing := range list {
		if slices.Equal(existing, target) {
			return true
		}
	}
	return false
}

func foldTextRunes(text string) (runes []rune, starts []int) {
	runes = make([]rune, 0, len(text))
	starts = make([]int, 0, len(text)+1)
	for i, r := range text {
		runes = append(runes, unicode.ToLower(r))
		starts = append(starts, i)
	}
	starts = append(starts, len(text))
	return runes, starts
}

func markTokenMatches(runes, tok []rune, matched []bool) bool {
	hit := false
	for pos := 0; pos <= len(runes)-len(tok); {
		idx := findTokenIndex(runes, tok, pos)
		if idx < 0 {
			break
		}
		hit = true
		for k := idx; k < idx+len(tok); k++ {
			matched[k] = true
		}
		pos = idx + 1
	}
	return hit
}

func findTokenIndex(haystack, needle []rune, start int) int {
	n := len(needle)
	if n == 0 || start < 0 || start+n > len(haystack) {
		return -1
	}
	first := needle[0]
	limit := len(haystack) - n
	for i := start; i <= limit; i++ {
		if haystack[i] != first {
			continue
		}
		if slices.Equal(haystack[i:i+n], needle) {
			return i
		}
	}
	return -1
}
