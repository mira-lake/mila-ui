package composercore

import (
	"strings"
	"unicode/utf8"
)

// VerbatimSpan describes one paired "[[...]]" (or fullwidth "【【...】】")
// protected literal span. Raw byte and rune ranges include both delimiters.
// Plain byte ranges refer to the stripped text and are set only by
// ExtractVerbatimSpans. All ranges are half-open.
type VerbatimSpan struct {
	RawByteStart   int
	RawByteEnd     int
	RawRuneStart   int
	RawRuneEnd     int
	PlainByteStart int
	PlainByteEnd   int
	Content        string
}

// ScanVerbatimSpans returns all non-overlapping single-line verbatim blocks
// delimited by "[[...]]" or fullwidth "【【...】】" in text, including empty
// "[[]]" blocks so live auto-paired spans render immediately while typing.
func ScanVerbatimSpans(text string) []VerbatimSpan {
	var out []VerbatimSpan
	var sp VerbatimSpan
	for sp.next(text) {
		out = append(out, sp)
	}
	return out
}

// next advances from the previous span's end, starting at zero. The first
// matching closing delimiter ends a span even in a longer run of brackets.
func (sp *VerbatimSpan) next(text string) bool {
	pos, runePos := sp.RawByteEnd, sp.RawRuneEnd
	if pos == 0 && (len(text) < 4 || !strings.ContainsAny(text, "[【")) {
		return false
	}
	for pos < len(text) {
		var closeDelim string
		var openLen int
		switch {
		case strings.HasPrefix(text[pos:], "[["):
			openLen = 2
			closeDelim = "]]"
		case strings.HasPrefix(text[pos:], "【【"):
			openLen = len("【【")
			closeDelim = "】】"
		default:
			_, sz := utf8.DecodeRuneInString(text[pos:])
			pos += sz
			runePos++
			continue
		}

		scan := pos + openLen
		foundClose := -1
		for scan < len(text) {
			if text[scan] == '\n' || text[scan] == '\r' {
				break
			}
			if strings.HasPrefix(text[scan:], closeDelim) {
				foundClose = scan
				break
			}
			if strings.HasPrefix(text[scan:], "[[") || strings.HasPrefix(text[scan:], "【【") {
				break
			}
			_, sz := utf8.DecodeRuneInString(text[scan:])
			scan += sz
		}
		if foundClose < 0 {
			_, sz := utf8.DecodeRuneInString(text[pos:])
			pos += sz
			runePos++
			continue
		}

		rawEnd := foundClose + len(closeDelim)
		rawRunes := utf8.RuneCountInString(text[pos:rawEnd])
		*sp = VerbatimSpan{
			RawByteStart: pos,
			RawByteEnd:   rawEnd,
			RawRuneStart: runePos,
			RawRuneEnd:   runePos + rawRunes,
			Content:      text[pos+openLen : foundClose],
		}
		return true
	}
	return false
}

// ExtractVerbatimSpans strips the outer delimiters from every verbatim block
// in text and returns the clean text together with UTF-8 byte offsets into the
// stripped text for each non-empty protected literal segment.
func ExtractVerbatimSpans(text string) (string, []VerbatimSpan) {
	var b strings.Builder
	var out []VerbatimSpan
	cursor := 0
	var sp VerbatimSpan
	for sp.next(text) {
		if cursor == 0 {
			b.Grow(len(text))
		}
		b.WriteString(text[cursor:sp.RawByteStart])
		cursor = sp.RawByteEnd
		if sp.Content != "" {
			sp.PlainByteStart = b.Len()
			b.WriteString(sp.Content)
			sp.PlainByteEnd = b.Len()
			// Keep the stripped text alive instead of the original draft.
			sp.Content = b.String()[sp.PlainByteStart:sp.PlainByteEnd]
			out = append(out, sp)
		}
	}
	if cursor == 0 {
		return text, nil
	}
	b.WriteString(text[cursor:])
	return b.String(), out
}

// ApplyVerbatimAutoPair completes an inserted "[[" or "【【" as "[[]]".
// The caller excludes replacements and supplies the pre-edit canonical rune
// position. If unknown (-1), the longest common prefix estimates the
// insertion point and cannot distinguish every replacement from an insertion.
func ApplyVerbatimAutoPair(prevText, nextText string, start int) (updated string, caretRune int, paired bool) {
	added := len(nextText) - len(prevText)
	if added <= 0 {
		return nextText, -1, false
	}

	var at int
	if start >= 0 {
		var pos int
		at, pos = runeToByteOffset(prevText, start)
		if pos != start || prevText[:at] != nextText[:at] {
			return nextText, -1, false
		}
	} else if strings.HasPrefix(nextText, prevText) {
		at = len(prevText)
	} else {
		for at < len(prevText) && prevText[at] == nextText[at] {
			at++
		}
		at = clampToRuneBoundary(nextText, at)
	}

	// The pair can straddle the insertion boundary or arrive together
	// in an IME commit. Check the opener before scanning the draft.
	head, tail := nextText[:at+added], nextText[at+added:]
	prefix, ok := strings.CutSuffix(head, "[[")
	if !ok {
		prefix, ok = strings.CutSuffix(head, "【【")
	}
	if !ok || tail != prevText[at:] || strings.HasPrefix(tail, "]]") || strings.HasPrefix(tail, "】】") {
		return nextText, -1, false
	}
	// Treat both opening brackets alike at the normalization boundary.
	before, _ := utf8.DecodeLastRuneInString(prefix)
	if before == '[' || before == '【' || strings.ContainsAny(head[at:], "\n\r]】") {
		return nextText, -1, false
	}
	var sp VerbatimSpan
	for sp.next(prevText) && sp.RawByteStart < at {
		if at < sp.RawByteEnd {
			return nextText, -1, false
		}
	}
	return prefix + "[[]]" + tail, utf8.RuneCountInString(head), true
}
