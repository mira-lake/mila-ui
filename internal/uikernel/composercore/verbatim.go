package composercore

import (
	"strings"
	"unicode/utf8"
)

// VerbatimSpan describes one paired "[[...]]" (or fullwidth "【【...】】")
// protected literal span inside a composer draft.
type VerbatimSpan struct {
	RawByteStart     int
	RawByteEnd       int
	RawRuneStart     int
	RawRuneEnd       int
	ContentByteStart int
	ContentByteEnd   int
	PlainByteStart   int
	PlainByteEnd     int
	Content          string
}

// ScanVerbatimSpans returns all non-overlapping single-line verbatim blocks
// delimited by "[[...]]" or fullwidth "【【...】】" in text, including empty
// "[[]]" blocks so live auto-paired spans render immediately while typing.
func ScanVerbatimSpans(text string) []VerbatimSpan {
	if len(text) < 4 || !strings.ContainsAny(text, "[【") {
		return nil
	}
	var out []VerbatimSpan
	pos := 0
	runePos := 0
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
		out = append(out, VerbatimSpan{
			RawByteStart:     pos,
			RawByteEnd:       rawEnd,
			RawRuneStart:     runePos,
			RawRuneEnd:       runePos + rawRunes,
			ContentByteStart: pos + openLen,
			ContentByteEnd:   foundClose,
			Content:          text[pos+openLen : foundClose],
		})
		runePos += rawRunes
		pos = rawEnd
	}
	return out
}

// ExtractVerbatimSpans strips the outer delimiters from every verbatim block
// in text and returns the clean text together with UTF-8 byte offsets into the
// stripped text for each non-empty protected literal segment.
func ExtractVerbatimSpans(text string) (string, []VerbatimSpan) {
	raw := ScanVerbatimSpans(text)
	if len(raw) == 0 {
		return text, nil
	}
	var b strings.Builder
	b.Grow(len(text))
	out := make([]VerbatimSpan, 0, len(raw))
	cursor := 0
	for _, sp := range raw {
		b.WriteString(text[cursor:sp.RawByteStart])
		plainStart := b.Len()
		b.WriteString(sp.Content)
		plainEnd := b.Len()
		cursor = sp.RawByteEnd
		if sp.Content != "" {
			sp.PlainByteStart = plainStart
			sp.PlainByteEnd = plainEnd
			out = append(out, sp)
		}
	}
	b.WriteString(text[cursor:])
	return b.String(), out
}

// ApplyVerbatimAutoPair detects forward insertion of a verbatim opening pair
// ("[[" or fullwidth "【【") between prevText and nextText and inserts the
// matching closing "]]" right after the caret so the user can type directly
// inside "[[|]]". It never triggers on deletions, paste-replacements, nested
// blocks, or when closing brackets already follow the caret.
func ApplyVerbatimAutoPair(prevText, nextText string) (updated string, caretRune int, paired bool) {
	if len(nextText) <= len(prevText) || !strings.ContainsAny(nextText, "[【") {
		return nextText, -1, false
	}
	prevRunes := []rune(prevText)
	nextRunes := []rune(nextText)
	if len(nextRunes) <= len(prevRunes) {
		return nextText, -1, false
	}

	prefix := 0
	for prefix < len(prevRunes) && prefix < len(nextRunes) && prevRunes[prefix] == nextRunes[prefix] {
		prefix++
	}
	suffix := 0
	maxSuffix := min(len(prevRunes)-prefix, len(nextRunes)-prefix)
	for suffix < maxSuffix && prevRunes[len(prevRunes)-1-suffix] == nextRunes[len(nextRunes)-1-suffix] {
		suffix++
	}
	// Only trigger on pure insertions (zero deleted runes).
	if prefix+suffix != len(prevRunes) {
		return nextText, -1, false
	}
	ins := nextRunes[prefix : len(nextRunes)-suffix]
	tail := nextRunes[len(nextRunes)-suffix:]
	if len(tail) >= 2 && ((tail[0] == ']' && tail[1] == ']') || (tail[0] == '】' && tail[1] == '】')) {
		return nextText, -1, false
	}
	if runeInsideVerbatimSpan(prevText, prefix) {
		return nextText, -1, false
	}

	if len(ins) == 1 {
		r := ins[0]
		if r == '[' && prefix > 0 && prevRunes[prefix-1] == '[' {
			if prefix >= 2 && prevRunes[prefix-2] == '[' {
				return nextText, -1, false
			}
			var b strings.Builder
			b.Grow(len(nextText) + 2)
			b.WriteString(string(nextRunes[:prefix+1]))
			b.WriteString("]]")
			b.WriteString(string(tail))
			return b.String(), prefix + 1, true
		}
		if r == '【' && prefix > 0 && prevRunes[prefix-1] == '【' {
			if prefix >= 2 && prevRunes[prefix-2] == '【' {
				return nextText, -1, false
			}
			var b strings.Builder
			b.Grow(len(nextText) + 2)
			b.WriteString(string(prevRunes[:prefix-1]))
			b.WriteString("[[]]")
			b.WriteString(string(tail))
			return b.String(), prefix + 1, true
		}
		return nextText, -1, false
	}

	// Multi-rune forward insertion (such as an IME commit or batched typing) ending in "[[" or "【【".
	for _, r := range ins {
		if r == '\n' || r == '\r' || r == ']' || r == '】' {
			return nextText, -1, false
		}
	}
	nIns := len(ins)
	last2ASCII := ins[nIns-2] == '[' && ins[nIns-1] == '['
	last2CJK := ins[nIns-2] == '【' && ins[nIns-1] == '【'
	if !last2ASCII && !last2CJK {
		return nextText, -1, false
	}
	if nIns >= 3 {
		if (last2ASCII && ins[nIns-3] == '[') || (last2CJK && ins[nIns-3] == '【') {
			return nextText, -1, false
		}
	} else if prefix > 0 && (prevRunes[prefix-1] == '[' || prevRunes[prefix-1] == '【') {
		return nextText, -1, false
	}
	var b strings.Builder
	b.Grow(len(nextText) + 2)
	b.WriteString(string(nextRunes[:prefix+nIns-2]))
	b.WriteString("[[]]")
	b.WriteString(string(tail))
	return b.String(), prefix + nIns, true
}

func runeInsideVerbatimSpan(text string, runePos int) bool {
	for _, sp := range ScanVerbatimSpans(text) {
		if sp.RawRuneStart < runePos && runePos < sp.RawRuneEnd {
			return true
		}
	}
	return false
}
