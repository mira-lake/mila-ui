package markdown

import "strings"

// maxInlineNestingDepth bounds concurrent active inline emphasis and bracket
// openers passed to the native Markdown parser so pathological deeply nested
// input cannot overflow the recursive inline parser or span renderer stack.
// Normal Markdown up to this nesting depth is passed through verbatim.
const (
	maxInlineNestingDepth = 64
	maxGuardBackticks     = 1000
	maxGuardBlockDepth    = 64
	guardTabStop          = 4
	guardCodeIndent       = 4
)

type guardOpener struct {
	ch   byte
	n    int
	orig int
}

type guardContainerKind uint8

const (
	gcQuote guardContainerKind = iota + 1
	gcItem
	gcFootnote
)

type guardContainer struct {
	kind  guardContainerKind
	width int
}

type guardLeafKind uint8

const (
	glNone guardLeafKind = iota
	glParagraph
	glIndentedCode
	glFencedCode
)

type guardLine struct {
	line       string
	offset     int
	col        int
	partialTab bool
}

func (ls *guardLine) findNonspace() (first, indent int, blank bool) {
	i := ls.offset
	c := ls.col
	if ls.partialTab {
		i++
		c += guardTabStop - c%guardTabStop
	}
	for i < len(ls.line) {
		switch ls.line[i] {
		case ' ':
			i++
			c++
		case '\t':
			i++
			c += guardTabStop - c%guardTabStop
		default:
			return i, c - ls.col, false
		}
	}
	return i, c - ls.col, true
}

func (ls *guardLine) advance(count int, columns bool) {
	for count > 0 && ls.offset < len(ls.line) {
		if ls.line[ls.offset] == '\t' {
			toTab := guardTabStop - ls.col%guardTabStop
			if columns {
				ls.partialTab = toTab > count
				adv := min(count, toTab)
				ls.col += adv
				if !ls.partialTab {
					ls.offset++
				}
				count -= adv
			} else {
				ls.partialTab = false
				ls.col += toTab
				ls.offset++
				count--
			}
		} else {
			ls.partialTab = false
			ls.offset++
			ls.col++
			count--
		}
	}
}

// guardInlineDepth scans Markdown source in O(N) time and escapes excess
// opening inline delimiters (*, _, ~, [) once concurrent active nesting within
// a block exceeds maxInlineNestingDepth. Normal documents return source
// unchanged with zero allocations. Fenced code blocks, indented code blocks,
// inline code spans, and backslash escapes are preserved verbatim.
func guardInlineDepth(source string) string {
	if len(source) <= maxInlineNestingDepth || !strings.ContainsAny(source, "*_~[") {
		return source
	}

	var (
		out        strings.Builder
		copied     int
		stack      []guardOpener
		depth      int
		containers []guardContainer
		leaf       guardLeafKind
		fenceCh    byte
		fenceLen   int
		backticks  [maxGuardBackticks + 1]int
	)

	resetInline := func() {
		stack = stack[:0]
		depth = 0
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

	for lineStart := 0; lineStart < len(source); {
		lineEnd := strings.IndexByte(source[lineStart:], '\n')
		if lineEnd < 0 {
			lineEnd = len(source)
		} else {
			lineEnd += lineStart
		}
		contentEnd := lineEnd
		if contentEnd > lineStart && source[contentEnd-1] == '\r' {
			contentEnd--
		}
		ls := guardLine{line: source[lineStart:contentEnd]}

		// Phase 1: match open block containers (quotes, list items, footnotes).
		matched := 0
		for matched < len(containers) {
			first, indent, blank := ls.findNonspace()
			gc := containers[matched]
			ok := false
			switch gc.kind {
			case gcQuote:
				if !blank && indent <= 3 && ls.line[first] == '>' {
					ls.advance(indent+1, true)
					if ls.offset < len(ls.line) && (ls.line[ls.offset] == ' ' || ls.line[ls.offset] == '\t') {
						ls.advance(1, true)
					}
					ok = true
				}
			case gcItem, gcFootnote:
				if indent >= gc.width {
					ls.advance(gc.width, true)
					ok = true
				} else if blank {
					ls.advance(first-ls.offset, false)
					ok = true
				}
			}
			if !ok {
				break
			}
			matched++
		}
		allMatched := matched == len(containers)

		// Phase 2: check active leaf block continuation.
		if !allMatched {
			if leaf == glFencedCode || leaf == glIndentedCode {
				leaf = glNone
				containers = containers[:matched]
				allMatched = true
				resetInline()
			}
		} else {
			switch leaf {
			case glFencedCode:
				first, indent, blank := ls.findNonspace()
				if !blank && indent <= 3 && isGuardClosingFence(ls.line[first:], fenceCh, fenceLen) {
					leaf = glNone
				}
				lineStart = min(lineEnd+1, len(source))
				continue
			case glIndentedCode:
				_, indent, blank := ls.findNonspace()
				if indent >= guardCodeIndent || blank {
					lineStart = min(lineEnd+1, len(source))
					continue
				}
				leaf = glNone
			case glParagraph:
				_, _, blank := ls.findNonspace()
				if blank {
					leaf = glNone
					resetInline()
					lineStart = min(lineEnd+1, len(source))
					continue
				}
			}
		}

		// Phase 3: open new container or leaf blocks.
		maybeLazy := leaf == glParagraph
		scanInline := false
		scanFrom := 0
		singleLineHeading := false

		for {
			first, indent, blank := ls.findNonspace()
			if blank {
				if !allMatched {
					containers = containers[:matched]
				}
				leaf = glNone
				resetInline()
				break
			}
			indented := indent >= guardCodeIndent
			rest := ls.line[first:]
			c := rest[0]

			if !indented && c == '>' && len(containers) < maxGuardBlockDepth {
				containers = containers[:matched]
				leaf = glNone
				resetInline()
				ls.advance(first+1-ls.offset, false)
				if ls.offset < len(ls.line) && (ls.line[ls.offset] == ' ' || ls.line[ls.offset] == '\t') {
					ls.advance(1, true)
				}
				containers = append(containers, guardContainer{kind: gcQuote})
				matched = len(containers)
				allMatched = true
				maybeLazy = false
				continue
			}
			if !indented && c == '#' {
				if n := scanGuardATXStart(rest); n > 0 {
					containers = containers[:matched]
					leaf = glNone
					resetInline()
					scanInline = true
					scanFrom = lineStart + first + n
					singleLineHeading = true
					break
				}
			}
			if !indented && (c == '`' || c == '~') {
				if ch, flen, ok := isGuardOpeningFence(rest); ok {
					containers = containers[:matched]
					leaf = glFencedCode
					fenceCh, fenceLen = ch, flen
					resetInline()
					break
				}
			}
			if !indented && allMatched && maybeLazy && (c == '=' || c == '-') && isGuardSetextUnderline(rest) {
				leaf = glNone
				resetInline()
				break
			}
			if !indented && (c == '*' || c == '-' || c == '_') && isGuardThematicBreak(rest) {
				containers = containers[:matched]
				leaf = glNone
				resetInline()
				break
			}
			if !indented && c == '[' && len(containers) < maxGuardBlockDepth {
				if n := scanGuardFootnoteDef(rest); n > 0 {
					containers = containers[:matched]
					leaf = glNone
					resetInline()
					ls.advance(first+n-ls.offset, false)
					containers = append(containers, guardContainer{kind: gcFootnote, width: 4})
					matched = len(containers)
					allMatched = true
					maybeLazy = false
					continue
				}
			}
			if !indented && len(containers) < maxGuardBlockDepth {
				if width, ok := consumeGuardListItem(&ls, first, indent, maybeLazy); ok {
					containers = containers[:matched]
					leaf = glNone
					resetInline()
					containers = append(containers, guardContainer{kind: gcItem, width: width})
					matched = len(containers)
					allMatched = true
					maybeLazy = false
					continue
				}
			}
			if indented && !maybeLazy {
				containers = containers[:matched]
				leaf = glIndentedCode
				resetInline()
				break
			}
			if !maybeLazy {
				containers = containers[:matched]
				leaf = glParagraph
				resetInline()
			}
			scanInline = true
			scanFrom = lineStart + first
			break
		}

		if scanInline {
			scannedBackticks := false
			for i := scanFrom; i < contentEnd; {
				c := source[i]
				switch c {
				case '\\':
					if i+1 < contentEnd {
						i += 2
						continue
					}
					i++
				case '`':
					runStart := i
					for i < contentEnd && source[i] == '`' {
						i++
					}
					runLen := i - runStart
					if closePos := findLineBackticks(source, i, contentEnd, runLen, &backticks, &scannedBackticks); closePos > 0 {
						i = closePos
					}
				case '[':
					if depth >= maxInlineNestingDepth {
						escapeAt(i)
					} else {
						stack = append(stack, guardOpener{ch: '[', n: 1, orig: 1})
						depth++
					}
					i++
				case ']':
					for j := len(stack) - 1; j >= 0; j-- {
						if stack[j].ch == '[' {
							for k := j; k < len(stack); k++ {
								depth -= stack[k].n
							}
							stack = stack[:j]
							break
						}
					}
					i++
				case '*', '_', '~':
					runStart := i
					for i < contentEnd && source[i] == c {
						i++
					}
					runLen := i - runStart
					if c == '~' && runLen > 2 {
						continue
					}
					prev := byte(' ')
					if runStart > scanFrom {
						prev = source[runStart-1]
					}
					next := byte(' ')
					if i < contentEnd {
						next = source[i]
					}
					if c == '_' && isASCIIAlnum(prev) && isASCIIAlnum(next) {
						continue
					}
					canClose := prev != ' ' && prev != '\t' && prev != '\r'
					canOpen := next != ' ' && next != '\t' && next != '\r'
					if !canOpen && !canClose {
						continue
					}
					rem := runLen
					if canClose {
						for rem > 0 && len(stack) > 0 {
							matchedIdx := -1
							for j := len(stack) - 1; j >= 0; j-- {
								if stack[j].ch == '[' {
									break
								}
								if stack[j].ch == c && (!canOpen || stack[j].orig == runLen) {
									matchedIdx = j
									break
								}
							}
							if matchedIdx < 0 {
								break
							}
							for k := matchedIdx + 1; k < len(stack); k++ {
								depth -= stack[k].n
							}
							stack = stack[:matchedIdx+1]
							use := 1
							if stack[matchedIdx].n >= 2 && rem >= 2 {
								use = 2
							}
							stack[matchedIdx].n -= use
							depth -= use
							rem -= use
							if stack[matchedIdx].n <= 0 {
								stack = stack[:matchedIdx]
							}
						}
					}
					if rem > 0 && canOpen {
						keep := min(rem, max(0, maxInlineNestingDepth-depth))
						if keep > 0 {
							stack = append(stack, guardOpener{ch: c, n: keep, orig: runLen})
							depth += keep
						}
						for pos := i - (rem - keep); pos < i; pos++ {
							escapeAt(pos)
						}
					}
				default:
					i++
				}
			}
			if singleLineHeading {
				resetInline()
			}
		}

		lineStart = min(lineEnd+1, len(source))
	}

	if copied == 0 && out.Len() == 0 {
		return source
	}
	out.WriteString(source[copied:])
	return out.String()
}

func scanGuardATXStart(rest string) int {
	n := 0
	for n < len(rest) && n < 7 && rest[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return 0
	}
	if n == len(rest) {
		return n
	}
	if rest[n] == ' ' || rest[n] == '\t' {
		return n + 1
	}
	return 0
}

func isGuardSetextUnderline(rest string) bool {
	ch := rest[0]
	i := 0
	for i < len(rest) && rest[i] == ch {
		i++
	}
	if i == 0 {
		return false
	}
	for i < len(rest) {
		if rest[i] != ' ' && rest[i] != '\t' {
			return false
		}
		i++
	}
	return true
}

func isGuardThematicBreak(rest string) bool {
	ch := rest[0]
	count := 0
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case ch:
			count++
		case ' ', '\t':
		default:
			return false
		}
	}
	return count >= 3
}

func scanGuardFootnoteDef(rest string) int {
	if len(rest) < 5 || rest[0] != '[' || rest[1] != '^' {
		return 0
	}
	i := 2
	for i < len(rest) {
		b := rest[i]
		if b == ']' {
			break
		}
		if b == ' ' || b == '\t' || b == '[' {
			return 0
		}
		i++
	}
	if i == 2 || i+1 >= len(rest) || rest[i] != ']' || rest[i+1] != ':' {
		return 0
	}
	n := i + 2
	if n < len(rest) && (rest[n] == ' ' || rest[n] == '\t') {
		n++
	}
	return n
}

func consumeGuardListItem(ls *guardLine, first, indent int, inParagraph bool) (int, bool) {
	rest := ls.line[first:]
	var matched int
	switch rest[0] {
	case '-', '+', '*':
		matched = 1
		if len(rest) > 1 && rest[1] != ' ' && rest[1] != '\t' {
			return 0, false
		}
		if inParagraph && strings.Trim(rest[1:], " \t") == "" {
			return 0, false
		}
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		i := 0
		num := 0
		for i < len(rest) && i < 9 && rest[i] >= '0' && rest[i] <= '9' {
			num = num*10 + int(rest[i]-'0')
			i++
		}
		if i == 0 || i >= len(rest) || (rest[i] != '.' && rest[i] != ')') {
			return 0, false
		}
		i++
		if i < len(rest) && rest[i] != ' ' && rest[i] != '\t' {
			return 0, false
		}
		if inParagraph && (num != 1 || strings.Trim(rest[i:], " \t") == "") {
			return 0, false
		}
		matched = i
	default:
		return 0, false
	}

	ls.advance(first+matched-ls.offset, false)
	savedTab, savedOffset, savedCol := ls.partialTab, ls.offset, ls.col
	for ls.col-savedCol <= 5 && ls.offset < len(ls.line) && (ls.line[ls.offset] == ' ' || ls.line[ls.offset] == '\t') {
		ls.advance(1, true)
	}
	spaces := ls.col - savedCol
	padding := matched + spaces
	if spaces >= 5 || spaces < 1 || ls.offset >= len(ls.line) {
		padding = matched + 1
		ls.partialTab, ls.offset, ls.col = savedTab, savedOffset, savedCol
		if spaces > 0 {
			ls.advance(1, true)
		}
	}
	return indent + padding, true
}

func isGuardOpeningFence(trimmed string) (byte, int, bool) {
	if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, false
	}
	ch := trimmed[0]
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 || (ch == '`' && strings.IndexByte(trimmed[n:], '`') >= 0) {
		return 0, 0, false
	}
	return ch, n, true
}

func isGuardClosingFence(trimmed string, ch byte, minLen int) bool {
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	return n >= minLen && strings.Trim(trimmed[n:], " \t") == ""
}

func findLineBackticks(source string, from, end, runLen int, backticks *[maxGuardBackticks + 1]int, scanned *bool) int {
	if runLen > maxGuardBackticks {
		return 0
	}
	if *scanned && backticks[runLen] < from {
		return 0
	}
	for j := from; j < end; {
		rel := strings.IndexByte(source[j:end], '`')
		if rel < 0 {
			break
		}
		j += rel
		k := j
		for k < end && source[k] == '`' {
			k++
		}
		m := k - j
		if m <= maxGuardBackticks && !*scanned {
			backticks[m] = j
		}
		if m == runLen {
			return k
		}
		j = k
	}
	*scanned = true
	return 0
}

func isASCIIAlnum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}
