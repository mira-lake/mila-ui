package messagenavcore

import (
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// pattern pairs each lowercase rune with the length of the longest proper
// prefix ending there. Carrying the prefix across fields avoids joining them.
type pattern []patternRune

type patternRune struct {
	value    rune
	fallback int
}

func compilePattern(buf pattern, query string) pattern {
	n := utf8.RuneCountInString(query)
	if cap(buf) < n {
		buf = make(pattern, n)
	}
	p := buf[:n]
	i := 0
	for _, r := range query {
		r = kernelbase.LowerRune(r)
		j := 0
		if i > 0 {
			j = p.advance(p[i-1].fallback, r)
		}
		p[i] = patternRune{r, j}
		i++
	}
	return p
}

func (p pattern) advance(j int, r rune) int {
	for j > 0 && p[j].value != r {
		j = p[j-1].fallback
	}
	if p[j].value == r {
		j++
	}
	return j
}

// scan stops at the first complete match, returning its exclusive byte end.
// A miss preserves the partial match length for the next field.
func (p pattern) scan(text string, j int) (int, int) {
	for i, r := range text {
		j = p.advance(j, kernelbase.LowerRune(r))
		if j == len(p) {
			_, size := utf8.DecodeRuneInString(text[i:])
			return i + size, 0
		}
	}
	return -1, j
}

func (p pattern) matches(e Entry) bool {
	j := 0
	for _, field := range [...]string{e.Label, "\n", e.Detail, "\n", e.Meta} {
		var end int
		end, j = p.scan(field, j)
		if end >= 0 {
			return true
		}
	}
	return false
}

// Only matched runes are revisited, once each. Use original byte boundaries
// even when a lowercase rune has a different encoding length.
func (p pattern) next(text string, pos int) (start, end int) {
	if len(p) == 1 && pos < len(text) && text[pos] < utf8.RuneSelf && rune(kernelbase.ToLowerASCII(text[pos])) == p[0].value {
		return pos, pos + 1
	}
	n, _ := p.scan(text[pos:], 0)
	if n < 0 {
		return -1, -1
	}
	end = pos + n
	start = end
	for range p {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	return start, end
}

// HighlightSpan locates one contiguous byte range [Start, End) in the displayed
// text and indicates whether it matched the active query.
type HighlightSpan = kernelbase.HighlightSpan

// TextScratch reuses bounded query and span storage on a single UI thread.
// Returned spans are borrowed until the next use. Clone them with slices.Clone
// before retaining them across calls.
type TextScratch struct {
	needle pattern
	spans  []HighlightSpan
}

// Reset drops all retained text scratch buffers.
func (ts *TextScratch) Reset() {
	if ts != nil {
		*ts = TextScratch{}
	}
}

// HighlightSpans partitions text in linear time. Each non-overlapping hit
// gets its own span, including adjacent hits. The query is lowercased without
// trimming. With scratch, spans are borrowed until its next use.
func HighlightSpans(text, query string, scratch *TextScratch) []HighlightSpan {
	_, spans := matchSpans(text, query, false, scratch, nil, nil)
	return spans
}

// ExcerptHighlightSpans keeps up to eight runes before the first hit and
// prefixes an ellipsis when trimmed. Spans follow HighlightSpans borrowing rules.
func ExcerptHighlightSpans(text, query string, scratch *TextScratch) (string, []HighlightSpan) {
	return matchSpans(text, query, true, scratch, nil, nil)
}

// ExcerptHighlightSpansFit keeps the original prefix if fits accepts it,
// otherwise the longest fitting lead of up to eight runes after an ellipsis.
// If even the ellipsis crowds out the match, the excerpt starts at the match.
// A nil fits uses the fixed eight-rune rule. Spans follow HighlightSpans
// borrowing rules.
// An optional window returns the byte length of a renderable prefix of
// the chosen suffix. Crossing matches highlight their displayed portion.
func ExcerptHighlightSpansFit(text, query string, scratch *TextScratch, fits func(prefixEllipsis bool, lead, match string, hasTail bool) bool, window func(string) int) (string, []HighlightSpan) {
	return matchSpans(text, query, true, scratch, fits, window)
}

const excerptLeadRunes = 8

func chooseExcerptTrim(text string, start, end int, fits func(bool, string, string, bool) bool) (int, bool) {
	if start == 0 {
		return 0, false
	}
	match, tail := text[start:end], end < len(text)
	if fits != nil && fits(false, text[:start], match, tail) {
		return 0, false
	}
	var offsets [excerptLeadRunes + 1]int
	offsets[0] = start
	n := 0
	for n < excerptLeadRunes && offsets[n] > 0 {
		_, size := utf8.DecodeLastRuneInString(text[:offsets[n]])
		offsets[n+1] = offsets[n] - size
		n++
	}
	if fits == nil {
		return offsets[n], offsets[n] > 0
	}
	if offsets[n] == 0 {
		n--
	}
	lo, hi := 0, n
	best := -1
	for lo <= hi {
		mid := (lo + hi) / 2
		if fits(true, text[offsets[mid]:start], match, tail) {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if best < 0 {
		return start, false
	}
	return offsets[best], true
}

func matchSpans(text, query string, excerpt bool, scratch *TextScratch, fits func(bool, string, string, bool) bool, window func(string) int) (string, []HighlightSpan) {
	if text == "" {
		return "", nil
	}
	if scratch == nil {
		scratch = &TextScratch{}
	}
	p := compilePattern(scratch.needle, query)
	if cap(p) <= maxTextScratchRunes {
		scratch.needle = p
	}
	start, end := -1, -1
	if len(p) > 0 {
		start, end = p.next(text, 0)
	}
	cut, ellipsis := 0, false
	if excerpt && start > 0 {
		cut, ellipsis = chooseExcerptTrim(text, start, end, fits)
	}
	limit := len(text)
	if window != nil {
		w := min(max(0, window(text[cut:])), len(text)-cut)
		limit = cut + w
		// Look past the window only far enough to verify a crossing match.
		if len(p) < (len(text)-limit)/utf8.UTFMax {
			text = text[:limit+len(p)*utf8.UTFMax]
		}
	}
	display := text[cut:limit]
	if ellipsis {
		display = "…" + display
	}
	shift := len(display) - limit
	spans := scratch.spans[:0]
	// Size large results exactly. A second linear scan avoids repeated
	// allocation and copying for dense hits without overallocating sparse ones.
	if len(display) > maxTextScratchBytes && start >= 0 {
		count := 0
		pos := 0
		for a, b := start, end; a >= 0 && a < limit; a, b = p.next(text, b) {
			if a+shift > pos {
				count++
			}
			count++
			pos = b + shift
		}
		if pos < len(display) {
			count++
		}
		if cap(spans) < count {
			spans = make([]HighlightSpan, 0, count)
		}
	}
	pos := 0
	for ; start >= 0 && start < limit; start, end = p.next(text, end) {
		if start+shift > pos {
			spans = append(spans, HighlightSpan{Start: pos, End: start + shift})
		}
		spans = append(spans, HighlightSpan{Start: start + shift, End: min(end, limit) + shift, Matched: true})
		pos = end + shift
	}
	if pos < len(display) {
		spans = append(spans, HighlightSpan{Start: pos, End: len(display)})
	}
	if cap(spans) <= maxTextScratchRunes {
		scratch.spans = spans
	}
	return display, spans
}
