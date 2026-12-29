package markdown

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

type byteSpan struct {
	start, end int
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
	var cuts []byteSpan
	hasDefinitions := strings.Contains(source, "]:")
	for i := range doc.Len() {
		if doc.Block(i).Kind != parser.Paragraph {
			continue
		}
		inlines := doc.Inlines(i)
		cursor, inLabel := doc.Block(i).Start, false
		for k := range inlines {
			if inlines[k].Kind != parser.SoftBreak {
				continue
			}
			start, end := inlines[k].Start, inlines[k].End
			if start <= 0 || end <= start || end >= len(source) {
				continue
			}
			// Even an unresolved label can become a reference when joined.
			// Preserve whitespace between unescaped label delimiters.
			if hasDefinitions {
				for ; cursor < start; cursor++ {
					switch source[cursor] {
					case '\\':
						cursor++
					case '[':
						inLabel = true
					case ']':
						inLabel = false
					}
				}
				if inLabel {
					continue
				}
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
				cuts = append(cuts, byteSpan{start: start, end: end})
			}
		}
	}
	if len(cuts) == 0 {
		return source
	}
	var b strings.Builder
	b.Grow(len(source))
	st.joinedLines = make([]int, 0, len(cuts))
	cursor, line := 0, 1
	for _, cut := range cuts {
		if cut.start < cursor {
			continue
		}
		part := source[cursor:cut.start]
		b.WriteString(part)
		// Each soft break joins one more source line to this display line.
		line += strings.Count(part, "\n") + strings.Count(part, "\r") - strings.Count(part, "\r\n")
		st.joinedLines = append(st.joinedLines, line)
		cursor = cut.end
	}
	b.WriteString(source[cursor:])
	return b.String()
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
