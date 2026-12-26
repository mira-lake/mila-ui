package mdroundtrip

// A zero width represents a quote, a positive width the indentation required
// to continue a list item. Bound nesting so even blank lines have bounded cost.
type containers struct {
	width [100]byte
	depth int
}

// blockLine keeps tab stops relative to the original line. A tab crossing a
// container boundary leaves some columns of indentation for the next block.
type blockLine struct {
	text           string
	column, indent int
}

func (l *blockLine) readIndent(limit int) {
	for l.indent < limit && len(l.text) > 0 {
		switch l.text[0] {
		case ' ':
			l.indent++
		case '\t':
			l.indent += 4 - (l.column+l.indent)%4
		default:
			return
		}
		l.text = l.text[1:]
	}
}

func (l *blockLine) marker(n int) {
	l.column += l.indent + n
	l.indent = 0
	l.text = l.text[n:]
}

func (l *blockLine) quote() bool {
	l.readIndent(4)
	if l.indent >= 4 || len(l.text) == 0 || l.text[0] != '>' {
		return false
	}
	l.marker(1)
	l.readIndent(1)
	if l.indent > 0 {
		l.column++
		l.indent--
	}
	return true
}

// match consumes existing prefixes and returns the matched depth. Keep the
// stack intact until the caller has ruled out a lazy paragraph continuation.
func (c *containers) match(l *blockLine) int {
	for i, w := range c.width[:c.depth] {
		if w == 0 {
			if l.quote() {
				continue
			}
		} else {
			width := int(w)
			l.readIndent(width)
			if l.indent >= width {
				l.column += width
				l.indent -= width
				continue
			}
			if len(l.text) == 0 {
				continue
			}
		}
		return i
	}
	return c.depth
}

func (c *containers) open(l *blockLine, paragraph bool) (overflow bool) {
	for {
		l.readIndent(4)
		if l.indent >= 4 || len(l.text) == 0 {
			return false
		}
		width := 0
		if !l.quote() {
			n := listMarker(l.text, paragraph)
			if n == 0 || isThematicBreak(l.text) {
				return false
			}
			width = l.indent + n
			l.marker(n)
			l.readIndent(5)
			padding := l.indent
			if padding == 0 || padding > 4 || len(l.text) == 0 {
				padding = 1
			}
			width += padding
			l.column += padding
			l.indent = max(0, l.indent-padding)
		}
		if c.depth == len(c.width) {
			return true
		}
		c.width[c.depth] = byte(width)
		c.depth++
		paragraph = false
	}
}

func listMarker(s string, paragraph bool) int {
	n := 1
	switch s[0] {
	case '-', '*', '+':
	default:
		n = 0
		number := 0
		for n < len(s) && n < 9 && s[n] >= '0' && s[n] <= '9' {
			number = number*10 + int(s[n]-'0')
			n++
		}
		if n == 0 || n == len(s) || (s[n] != '.' && s[n] != ')') || (paragraph && number != 1) {
			return 0
		}
		n++
	}
	if n < len(s) && s[n] != ' ' && s[n] != '\t' {
		return 0
	}
	if paragraph && isBlankLine(s[n:]) {
		return 0
	}
	return n
}
