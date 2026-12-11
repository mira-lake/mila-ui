package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxInlineNestingDepth bounds concurrent active inline emphasis and bracket
// openers passed to the native Markdown parser so pathological deeply nested
// input cannot overflow the recursive inline parser or span renderer stack.
// Normal Markdown up to this nesting depth is passed through verbatim.
const maxInlineNestingDepth = 64

type guardDelim struct {
	ch       byte
	n        int
	orig     int
	canOpen  bool
	canClose bool
}

// guardInlineDepth linearly scans Markdown source in O(N) time and escapes
// excess opening inline delimiters (*, _, ~, [) once concurrent active nesting
// within a block exceeds maxInlineNestingDepth. Normal documents return source
// unchanged with zero allocations. Fenced code blocks, indented code blocks,
// inline code spans, backslash escapes, and thematic breaks are preserved
// verbatim.
func guardInlineDepth(source string) string {
	if len(source) <= maxInlineNestingDepth {
		return source
	}
	if !strings.ContainsAny(source, "*_~[") {
		return source
	}

	var (
		out             strings.Builder
		copied          int
		stack           []guardDelim
		activeDepth     int
		inParagraph     bool
		inList          bool
		inFence         bool
		fenceChar       byte
		fenceLen        int
		atLineStart     = true
		noCloseBacktick [33]int
	)

	resetBlock := func() {
		stack = stack[:0]
		activeDepth = 0
		inParagraph = false
		clear(noCloseBacktick[:])
	}

	escapeAt := func(pos int) {
		if copied == 0 && out.Len() == 0 {
			out.Grow(len(source) + 64)
		}
		out.WriteString(source[copied:pos])
		out.WriteByte('\\')
		out.WriteByte(source[pos])
		copied = pos + 1
	}

	n := len(source)
	i := 0
	for i < n {
		if atLineStart {
			lineEnd := strings.IndexByte(source[i:], '\n')
			if lineEnd < 0 {
				lineEnd = n
			} else {
				lineEnd += i
			}
			line := source[i:lineEnd]
			trimmed := stripQuotePrefix(line)

			if inFence {
				if isClosingFence(trimmed, fenceChar, fenceLen) {
					inFence = false
					fenceChar = 0
					fenceLen = 0
				}
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			if isBlankLine(trimmed) {
				resetBlock()
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			if ch, flen, ok := isOpeningFence(trimmed); ok {
				resetBlock()
				inList = false
				inFence = true
				fenceChar = ch
				fenceLen = flen
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			if !inParagraph && !inList && isIndentedCodeLine(trimmed) {
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			if isThematicBreakLine(trimmed) {
				resetBlock()
				inList = false
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			if isListMarkerLine(trimmed) {
				inList = true
			} else if !isIndentedCodeLine(trimmed) && len(trimmed) > 0 && trimmed[0] != ' ' && trimmed[0] != '\t' {
				inList = false
			}

			if isATXHeadingLine(trimmed) {
				resetBlock()
				inList = false
				// Scan this single heading line with fresh stack, then reset after '\n'.
				guardInlineLine(source, i, lineEnd, &stack, &activeDepth, &noCloseBacktick, escapeAt)
				resetBlock()
				i = advanceLine(lineEnd, n)
				atLineStart = true
				continue
			}

			inParagraph = true
			atLineStart = false
		}

		// Scan up to end of current line.
		lineEnd := strings.IndexByte(source[i:], '\n')
		if lineEnd < 0 {
			lineEnd = n
		} else {
			lineEnd += i
		}
		guardInlineLine(source, i, lineEnd, &stack, &activeDepth, &noCloseBacktick, escapeAt)
		i = advanceLine(lineEnd, n)
		atLineStart = true
	}

	if copied == 0 && out.Len() == 0 {
		return source
	}
	out.WriteString(source[copied:])
	return out.String()
}

func guardInlineLine(
	source string,
	start, end int,
	stack *[]guardDelim,
	activeDepth *int,
	noCloseBacktick *[33]int,
	escapeAt func(pos int),
) {
	i := start
	for i < end {
		c := source[i]
		switch c {
		case '\\':
			if i+1 < end && isGuardEscapable(source[i+1]) {
				i += 2
				continue
			}
			i++
		case '`':
			runStart := i
			for i < end && source[i] == '`' {
				i++
			}
			runLen := i - runStart
			if closePos, ok := findClosingBackticks(source, i, runLen, noCloseBacktick); ok {
				if closePos > end {
					// Span crosses lines inside this paragraph; skip only to end of line
					// is unsafe because the next line would think it's outside code.
					// Handle multi-line code span safely by leaving it verbatim only on same line.
					i = runStart + runLen
				} else {
					i = closePos
				}
			}
		case '<':
			if adv := scanGuardAngle(source, i, end); adv > 0 {
				i += adv
				continue
			}
			i++
		case '[':
			if *activeDepth >= maxInlineNestingDepth {
				escapeAt(i)
			} else {
				*stack = append(*stack, guardDelim{ch: '[', n: 1, orig: 1, canOpen: true})
				*activeDepth++
			}
			i++
		case ']':
			s := *stack
			for j := len(s) - 1; j >= 0; j-- {
				if s[j].ch == '[' {
					for k := j; k < len(s); k++ {
						*activeDepth -= s[k].n
					}
					*stack = s[:j]
					break
				}
			}
			i++
		case '*', '_', '~':
			runStart := i
			for i < end && source[i] == c {
				i++
			}
			runLen := i - runStart
			if c == '~' && runLen > 2 {
				continue
			}
			canOpen, canClose := scanGuardDelimFlank(source, runStart, i, c, runLen)
			if !canOpen && !canClose {
				continue
			}
			rem := runLen
			if canClose {
				rem = closeGuardDelims(stack, activeDepth, c, runLen, canOpen)
			}
			if rem > 0 && canOpen {
				avail := maxInlineNestingDepth - *activeDepth
				if avail < 0 {
					avail = 0
				}
				keep := min(rem, avail)
				// Escape trailing excess delimiters in the run so any kept openers
				// remain contiguous and excess delimiters render as literal text.
				if keep > 0 {
					*stack = append(*stack, guardDelim{
						ch:       c,
						n:        keep,
						orig:     runLen,
						canOpen:  true,
						canClose: canClose,
					})
					*activeDepth += keep
				}
				escapeFrom := runStart + (runLen - (rem - keep))
				for pos := escapeFrom; pos < i; pos++ {
					escapeAt(pos)
				}
			}
		default:
			i++
		}
	}
}

func closeGuardDelims(stack *[]guardDelim, activeDepth *int, c byte, orig int, closerCanOpen bool) int {
	rem := orig
	s := *stack
	for rem > 0 {
		matched := -1
		for j := len(s) - 1; j >= 0; j-- {
			if s[j].ch == '[' {
				break
			}
			od := &s[j]
			odd := (closerCanOpen || od.canClose) && orig%3 != 0 && (od.orig+orig)%3 == 0
			if od.ch == c && od.canOpen && !odd {
				matched = j
				break
			}
		}
		if matched < 0 {
			break
		}
		// Discard any unclosed emphasis openers nested inside the matched opener.
		for k := matched + 1; k < len(s); k++ {
			*activeDepth -= s[k].n
		}
		s = s[:matched+1]
		use := 1
		if s[matched].n >= 2 && rem >= 2 {
			use = 2
		}
		s[matched].n -= use
		*activeDepth -= use
		rem -= use
		if s[matched].n <= 0 {
			s = s[:matched]
		}
	}
	*stack = s
	return rem
}

func findClosingBackticks(source string, from, runLen int, noClose *[33]int) (int, bool) {
	if runLen <= 0 || runLen >= len(noClose) {
		return 0, false
	}
	if from < noClose[runLen] {
		return 0, false
	}
	// Search to end of current line so multi-line code spans do not disrupt line scanning.
	limit := strings.IndexByte(source[from:], '\n')
	if limit < 0 {
		limit = len(source)
	} else {
		limit += from
	}
	j := from
	for j < limit {
		if source[j] == '`' {
			k := j
			for k < limit && source[k] == '`' {
				k++
			}
			if k-j == runLen {
				return k, true
			}
			j = k
			continue
		}
		j++
	}
	noClose[runLen] = limit
	return 0, false
}

func scanGuardAngle(source string, start, end int) int {
	// Skip autolinks (<scheme:...>) or simple inline HTML tags (<...>) on the same line.
	if start+2 >= end {
		return 0
	}
	next := source[start+1]
	if !(isGuardASCIILetter(next) || next == '/' || next == '!') {
		return 0
	}
	for j := start + 1; j < end; j++ {
		if source[j] == '>' {
			return j + 1 - start
		}
		if source[j] == '<' || source[j] == '\n' {
			return 0
		}
	}
	return 0
}

func scanGuardDelimFlank(s string, start, end int, c byte, n int) (canOpen, canClose bool) {
	before, after := '\n', '\n'
	if start > 0 {
		before, _ = utf8.DecodeLastRuneInString(s[:start])
	}
	if end < len(s) {
		after, _ = utf8.DecodeRuneInString(s[end:])
	}
	afterSpace, afterPunct := isGuardSpace(after), isGuardPunct(after)
	beforeSpace, beforePunct := isGuardSpace(before), isGuardPunct(before)
	left := !afterSpace && (!afterPunct || beforeSpace || beforePunct)
	right := !beforeSpace && (!beforePunct || afterSpace || afterPunct)
	if (c == '*' || (c == '~' && n > 1)) && (isGuardCJK(before) || isGuardCJK(after)) {
		left, right = !afterSpace, !beforeSpace
	}
	switch c {
	case '_':
		return left && (!right || beforePunct), right && (!left || afterPunct)
	case '~':
		if n == 1 && isGuardAlnum(before) && isGuardAlnum(after) {
			return false, false
		}
		return left, right
	default:
		return left, right
	}
}

func stripQuotePrefix(line string) string {
	i := 0
	for i < len(line) {
		sp := 0
		for i < len(line) && line[i] == ' ' && sp < 3 {
			i++
			sp++
		}
		if i < len(line) && line[i] == '>' {
			i++
			if i < len(line) && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			continue
		}
		return line[i-sp:]
	}
	return ""
}

func isBlankLine(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' && line[i] != '\t' && line[i] != '\r' {
			return false
		}
	}
	return true
}

func isIndentedCodeLine(line string) bool {
	if len(line) == 0 {
		return false
	}
	if line[0] == '\t' {
		return true
	}
	sp := 0
	for sp < len(line) && line[sp] == ' ' {
		sp++
	}
	return sp >= 4
}

func isOpeningFence(line string) (byte, int, bool) {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	if i >= len(line) || (line[i] != '`' && line[i] != '~') {
		return 0, 0, false
	}
	ch := line[i]
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	flen := j - i
	if flen < 3 {
		return 0, 0, false
	}
	if ch == '`' && strings.IndexByte(line[j:], '`') >= 0 {
		return 0, 0, false
	}
	return ch, flen, true
}

func isClosingFence(line string, ch byte, openLen int) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	if j-i < openLen {
		return false
	}
	for k := j; k < len(line); k++ {
		if line[k] != ' ' && line[k] != '\t' && line[k] != '\r' {
			return false
		}
	}
	return true
}

func isThematicBreakLine(line string) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	if i >= len(line) {
		return false
	}
	ch := line[i]
	if ch != '*' && ch != '-' && ch != '_' {
		return false
	}
	count := 0
	for ; i < len(line); i++ {
		switch line[i] {
		case ch:
			count++
		case ' ', '\t', '\r':
		default:
			return false
		}
	}
	return count >= 3
}

func isListMarkerLine(line string) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	if i >= len(line) {
		return false
	}
	if line[i] == '-' || line[i] == '+' || line[i] == '*' {
		return i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t'
	}
	j := i
	for j < len(line) && line[j] >= '0' && line[j] <= '9' && j-i < 9 {
		j++
	}
	if j > i && j < len(line) && (line[j] == '.' || line[j] == ')') {
		return j+1 == len(line) || line[j+1] == ' ' || line[j+1] == '\t'
	}
	return false
}

func isATXHeadingLine(line string) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	j := i
	for j < len(line) && line[j] == '#' && j-i < 6 {
		j++
	}
	if j == i {
		return false
	}
	if j == len(line) {
		return true
	}
	return line[j] == ' ' || line[j] == '\t' || line[j] == '\r'
}

func advanceLine(lineEnd, total int) int {
	if lineEnd < total {
		return lineEnd + 1
	}
	return total
}

func isGuardASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isGuardEscapable(b byte) bool {
	return b >= '!' && b <= '~' && !isGuardASCIILetter(b) && !(b >= '0' && b <= '9')
}

func isGuardAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func isGuardSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || unicode.Is(unicode.Zs, r)
}

func isGuardPunct(r rune) bool {
	if r < utf8.RuneSelf {
		return isGuardEscapable(byte(r))
	}
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func isGuardCJK(r rune) bool {
	if r < 0x2E80 {
		return r >= 0x2018 && r <= 0x201F
	}
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
		(r >= 0x3000 && r <= 0x303F) ||
		(r >= 0xFF00 && r <= 0xFFEF)
}
