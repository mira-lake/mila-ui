package kernelbase

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// shortASCIIQueryLimit caps the zero-allocation naive ASCII scan in ContainsFold
// so longer repetitive queries fall back to linear stdlib matching.
const shortASCIIQueryLimit = 16

// HighlightSpan describes one contiguous UTF-8 byte range [Start, End) within
// a matched text string.
type HighlightSpan struct {
	Start   int
	End     int
	Matched bool
}

// FoldQuery holds a pre-parsed, canonically case-folded KMP substring matcher
// reusable across filtering and highlight span generation. Its zero value
// represents an empty query.
type FoldQuery struct {
	runes []rune
	lps   []int
}

// CompileFoldQuery trims surrounding whitespace and canonically case-folds raw
// into a reusable KMP substring query. Blank queries return the zero FoldQuery
// without heap allocations.
func CompileFoldQuery(raw string) FoldQuery {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return FoldQuery{}
	}
	return compileFoldRunes(trimmed)
}

func compileFoldRunes(s string) FoldQuery {
	if s == "" {
		return FoldQuery{}
	}
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		runes = append(runes, CanonicalFoldRune(r))
	}
	if len(runes) == 0 {
		return FoldQuery{}
	}
	if len(runes) == 1 {
		return FoldQuery{runes: runes}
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
	return FoldQuery{runes: runes, lps: lps}
}

// Empty reports whether q contains no searchable runes.
func (q FoldQuery) Empty() bool {
	return len(q.runes) == 0
}

// Equal reports whether both queries match and highlight the same text.
func (q FoldQuery) Equal(other FoldQuery) bool {
	if len(q.runes) != len(other.runes) {
		return false
	}
	for i := range q.runes {
		if q.runes[i] != other.runes[i] {
			return false
		}
	}
	return true
}

// Match reports whether s contains q using canonical Unicode simple case folding.
// An empty query matches every string.
func (q FoldQuery) Match(s string) bool {
	if len(q.runes) == 0 {
		return true
	}
	if s == "" {
		return false
	}
	_, matched := q.FeedString(0, s)
	return matched
}

// FeedRune advances the KMP matcher by one rune from state and returns the next
// state and whether a full match completed on r.
func (q FoldQuery) FeedRune(state int, r rune) (int, bool) {
	m := len(q.runes)
	if m == 0 {
		return 0, true
	}
	fr := CanonicalFoldRune(r)
	if m == 1 {
		return 0, fr == q.runes[0]
	}
	if state == m {
		state = q.lps[m-1]
	} else if state < 0 || state > m {
		state = 0
	}
	for state > 0 && fr != q.runes[state] {
		state = q.lps[state-1]
	}
	if fr == q.runes[state] {
		state++
		if state == m {
			return state, true
		}
	}
	return state, false
}

// FeedString advances the KMP matcher across all runes in s from state, stopping
// early as soon as a full match completes.
func (q FoldQuery) FeedString(state int, s string) (int, bool) {
	m := len(q.runes)
	if m == 0 {
		return 0, true
	}
	if m == 1 {
		target := q.runes[0]
		for _, r := range s {
			if CanonicalFoldRune(r) == target {
				return 0, true
			}
		}
		return 0, false
	}
	if state == m {
		state = q.lps[m-1]
	} else if state < 0 || state > m {
		state = 0
	}
	for _, r := range s {
		fr := CanonicalFoldRune(r)
		for state > 0 && fr != q.runes[state] {
			state = q.lps[state-1]
		}
		if fr == q.runes[state] {
			state++
			if state == m {
				return state, true
			}
		}
	}
	return state, false
}

// HighlightSpans partitions text into contiguous, non-overlapping UTF-8 byte
// spans marking all case-insensitive occurrences of q. Adjacent or overlapping
// matched ranges are coalesced. Empty text returns nil; an empty or non-matching
// query returns one unmatched span covering all of text. Results append into
// dst[:0] so callers can reuse backing storage.
func (q FoldQuery) HighlightSpans(text string, dst []HighlightSpan) []HighlightSpan {
	dst = dst[:0]
	if text == "" {
		return nil
	}
	if len(q.runes) == 0 {
		return append(dst, HighlightSpan{Start: 0, End: len(text), Matched: false})
	}
	m := len(q.runes)
	// Keep short labels stack-resident so steady-state highlighting avoids heap
	// allocations when callers reuse dst.
	var startsBuf [65]int
	var foldedBuf [64]rune
	starts := startsBuf[:0]
	folded := foldedBuf[:0]
	if len(text) > len(foldedBuf) {
		starts = make([]int, 0, len(text)+1)
		folded = make([]rune, 0, len(text))
	}
	for i, r := range text {
		folded = append(folded, CanonicalFoldRune(r))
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

// CanonicalFoldRune maps r to a canonical representative of its Unicode
// simple-folding equivalence class (via unicode.SimpleFold), folding U+0130
// ('İ') to 'I' so dotted I matches ASCII I/i while preserving 1:1 rune counts
// for exact UTF-8 byte-offset highlighting.
func CanonicalFoldRune(r rune) rune {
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

// NormalizeQuery trims surrounding whitespace and lowercases q. Already-trimmed
// lowercase ASCII strings return without heap allocation.
func NormalizeQuery(q string) string {
	trimmed := strings.TrimSpace(q)
	if trimmed == "" {
		return ""
	}
	for i := range len(trimmed) {
		b := trimmed[i]
		if b >= utf8.RuneSelf || (b >= 'A' && b <= 'Z') {
			return strings.ToLower(trimmed)
		}
	}
	return trimmed
}

// ContainsFold reports whether haystack contains normalizedNeedle
// case-insensitively. Short pure-ASCII queries use a zero-allocation linear
// scan; longer queries and non-ASCII inputs fall back to linear stdlib matching
// so repetitive prefixes cannot trigger quadratic runtime.
func ContainsFold(haystack, normalizedNeedle string) bool {
	if normalizedNeedle == "" {
		return true
	}
	if haystack == "" {
		return false
	}
	nLen := len(normalizedNeedle)
	hLen := len(haystack)
	if IsASCII(haystack) && IsASCII(normalizedNeedle) {
		if nLen > hLen {
			return false
		}
		if nLen <= shortASCIIQueryLimit {
			first := ToLowerASCII(normalizedNeedle[0])
			limit := hLen - nLen
			for i := 0; i <= limit; i++ {
				if ToLowerASCII(haystack[i]) != first {
					continue
				}
				match := true
				for j := 1; j < nLen; j++ {
					if ToLowerASCII(haystack[i+j]) != ToLowerASCII(normalizedNeedle[j]) {
						match = false
						break
					}
				}
				if match {
					return true
				}
			}
			return false
		}
	}
	return compileFoldRunes(normalizedNeedle).Match(haystack)
}

// CompareFold orders a and b using case-folded lexicographical comparison
// consistent with CanonicalFoldRune / FoldQuery.
// Pure-ASCII inputs compare in place without heap allocations.
func CompareFold(a, b string) int {
	if !IsASCII(a) || !IsASCII(b) {
		for len(a) > 0 && len(b) > 0 {
			ra, sa := utf8.DecodeRuneInString(a)
			rb, sb := utf8.DecodeRuneInString(b)
			fa, fb := CanonicalFoldRune(ra), CanonicalFoldRune(rb)
			if fa < fb {
				return -1
			}
			if fa > fb {
				return 1
			}
			a = a[sa:]
			b = b[sb:]
		}
		if len(a) < len(b) {
			return -1
		}
		if len(a) > len(b) {
			return 1
		}
		return 0
	}
	n := min(len(a), len(b))
	for i := range n {
		ca := ToLowerASCII(a[i])
		cb := ToLowerASCII(b[i])
		if ca < cb {
			return -1
		}
		if ca > cb {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

// IsASCII reports whether every byte in s is a 7-bit ASCII byte (< 0x80).
func IsASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// ToLowerASCII converts ASCII uppercase bytes 'A'..'Z' to lowercase and returns
// all other bytes unchanged.
func ToLowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// IsCJKWordRune reports whether r belongs to the Han, Hiragana, Katakana, or
// Hangul Unicode scripts where word boundaries occur per character.
func IsCJKWordRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}
