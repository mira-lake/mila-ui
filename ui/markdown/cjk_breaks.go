package markdown

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

type byteSpan struct {
	start, end, block int
}

// collapseCJKSoftBreaks removes CommonMark soft line breaks between CJK text
// (or adjacent to CJK fullwidth punctuation) so native Markdown rendering does
// not turn source-wrapped CJK lines into unwanted ASCII spaces. Original source
// bytes remain untouched for CopySource; code blocks, code spans, hard breaks,
// and block boundaries are never modified.
func (st *State) collapseCJKSoftBreaks(source string, cacheRaw bool) string {
	if !strings.ContainsAny(source, "\n\r") || !containsCJKBreakRune(source) {
		return source
	}
	slot := &st.beforeBreaks
	if !cacheRaw {
		slot = &st.parsed
	}
	doc := st.parsePrefix(slot, source)
	cuts := make([]byteSpan, 0, cap(st.joinedLines))
	checkLinks := false
	for i := range doc.Len() {
		if doc.Block(i).Kind != parser.Paragraph {
			continue
		}
		inlines := doc.Inlines(i)
		// Only a label spanning the break can change its target. An
		// unresolved opening bracket stays in the parser's text nodes.
		labelEnd := 0
		for k := range inlines {
			in := &inlines[k]
			if in.Kind != parser.SoftBreak {
				// Only reference links end in a closing bracket.
				if (in.Kind == parser.Link || in.Kind == parser.Image) && in.End > 0 && source[in.End-1] == ']' {
					labelEnd = max(labelEnd, in.Next)
				} else if in.Kind == parser.Text && strings.Contains(in.Text, "[") {
					labelEnd = len(inlines)
				}
				continue
			}
			start, end := in.Start, in.End
			if start <= 0 || end <= start || end >= len(source) {
				continue
			}
			if !isSoftBreakSlice(source[start:end]) {
				continue
			}
			// Joining punctuation to a delimiter can change its flanking,
			// or turn two independent tokens into a link or image.
			prev, lp := utf8.DecodeLastRuneInString(source[:start])
			next, rp := utf8.DecodeRuneInString(source[end:])
			okPrev, okNext := lp > 1 || isASCIIAlnum(byte(prev)), rp > 1 || isASCIIAlnum(byte(next))
			if k == 0 || inlines[k-1].Kind != parser.Text || k+1 >= len(inlines) || inlines[k+1].Kind != parser.Text {
				continue
			}
			if !okPrev || !okNext {
				continue
			}
			if (isCJKNoSpaceRune(prev) && isCJKNoSpaceRune(next)) || isCJKFullwidthPunct(prev) || isCJKFullwidthPunct(next) {
				cut := byteSpan{start: start, end: end, block: -1}
				if k < labelEnd {
					cut.block = i
					checkLinks = true
				}
				cuts = append(cuts, cut)
			}
		}
	}
	joined := joinBreaks(source, cuts)
	if checkLinks {
		safe := st.linkSafeBreaks(doc, joined, cuts)
		if len(safe) != len(cuts) {
			cuts = safe
			joined = joinBreaks(source, cuts)
		}
	}
	// Each removed break joins one more source line to this display line.
	if len(cuts) != 0 {
		cursor, line := 0, 1
		for _, cut := range cuts {
			part := source[cursor:cut.start]
			line += strings.Count(part, "\n") + strings.Count(part, "\r") - strings.Count(part, "\r\n")
			st.joinedLines = append(st.joinedLines, line)
			cursor = cut.end
		}
	}
	return joined
}

func joinBreaks(source string, cuts []byteSpan) string {
	if len(cuts) == 0 {
		return source
	}
	var b strings.Builder
	b.Grow(len(source))
	cursor := 0
	for _, cut := range cuts {
		b.WriteString(source[cursor:cut.start])
		cursor = cut.end
	}
	b.WriteString(source[cursor:])
	return b.String()
}

func (st *State) linkSafeBreaks(doc *parser.Document, joined string, cuts []byteSpan) []byteSpan {
	// A reference definition can turn plain text into a link, or map the
	// joined label elsewhere. Compare the parsed targets at each join.
	// Cached inlines retain slices of the source. Append into the parser's
	// growing buffer so they do not pin a full string for every update.
	probe := st.joinProbe
	if probe == nil || probe.Extensions() != doc.Extensions() || !strings.HasPrefix(joined, probe.Source()) {
		probe = parser.New(doc.Extensions())
		st.joinProbe = probe
	}
	probe.Append(joined[len(probe.Source()):])
	if probe.Len() != doc.Len() {
		return nil
	}
	var before, after linkCursor
	offset, block := 0, -1
	keep := cuts[:0]
	for _, cut := range cuts {
		if cut.block >= 0 && block != cut.block {
			block = cut.block
			before = linkCursor{in: doc.Inlines(block)}
			after = linkCursor{in: probe.Inlines(block)}
		}
		if cut.block < 0 || before.at(cut.start) == after.at(cut.start-offset) {
			keep = append(keep, cut)
		}
		offset += cut.end - cut.start
	}
	return keep
}

type linkTarget struct {
	kind parser.InlineKind
	dest string
}

type linkCursor struct {
	in   []parser.Inline
	last parser.Inline
}

func (c *linkCursor) at(offset int) linkTarget {
	for len(c.in) > 0 && c.in[0].Start <= offset {
		x := c.in[0]
		c.in = c.in[1:]
		if x.Kind == parser.Link || x.Kind == parser.Image {
			c.last = x
		}
	}
	if offset < c.last.End {
		return linkTarget{c.last.Kind, c.last.Dest}
	}
	return linkTarget{}
}

func (st *State) sourceLine(line int) int {
	removed, _ := slices.BinarySearch(st.joinedLines, line)
	return line + removed
}

func isSoftBreakSlice(seg string) bool {
	seenNL := false
	for i := 0; i < len(seg); i++ {
		switch seg[i] {
		case '\n', '\r':
			seenNL = true
		case ' ', '\t':
		case '>':
			if !seenNL {
				return false
			}
		default:
			return false
		}
	}
	return seenNL
}

func containsCJKBreakRune(s string) bool {
	for _, r := range s {
		if r >= utf8.RuneSelf && isCJKNoSpaceRune(r) {
			return true
		}
	}
	return false
}

func isCJKNoSpaceRune(r rune) bool {
	if r < 0x2E80 {
		return false
	}
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Bopomofo, r) ||
		isCJKFullwidthPunct(r)
}

func isCJKFullwidthPunct(r rune) bool {
	return unicode.IsPunct(r) && ((r >= 0x3000 && r <= 0x303F) ||
		(r >= 0xFE30 && r <= 0xFE4F) ||
		(r >= 0xFF01 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6))
}
