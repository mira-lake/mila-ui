package markdown

import (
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
func (st *State) collapseCJKSoftBreaks(source string) string {
	if !strings.ContainsAny(source, "\n\r") || !containsCJKBreakRune(source) {
		return source
	}
	doc := st.document(source)
	var cuts []byteSpan
	for i := range doc.Len() {
		if doc.Block(i).Kind != parser.Paragraph {
			continue
		}
		inlines := doc.Inlines(i)
		for k := range inlines {
			if inlines[k].Kind != parser.SoftBreak {
				continue
			}
			start, end := inlines[k].Start, inlines[k].End
			if start <= 0 || end <= start || end >= len(source) {
				continue
			}
			if !isSoftBreakSlice(source[start:end]) {
				continue
			}
			if collidesMarkdownDelimiter(source[start-1], source[end]) {
				continue
			}
			prev, okPrev := prevInlineRune(inlines, k)
			next, okNext := nextInlineRune(inlines, k)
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
	cursor := 0
	for _, cut := range cuts {
		if cut.start < cursor {
			continue
		}
		b.WriteString(source[cursor:cut.start])
		cursor = cut.end
	}
	b.WriteString(source[cursor:])
	return b.String()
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

func collidesMarkdownDelimiter(left, right byte) bool {
	if left == right && (left == '*' || left == '_' || left == '~' || left == '`') {
		return true
	}
	return left == ']' && (right == '(' || right == '[')
}

func prevInlineRune(inlines []parser.Inline, idx int) (rune, bool) {
	for i := idx - 1; i >= 0; i-- {
		switch inlines[i].Kind {
		case parser.Text, parser.Code, parser.Mention, parser.Reference, parser.FootnoteRef:
			if inlines[i].Text != "" {
				r, _ := utf8.DecodeLastRuneInString(inlines[i].Text)
				return r, r != utf8.RuneError
			}
		case parser.SoftBreak, parser.LineBreak:
			return 0, false
		}
	}
	return 0, false
}

func nextInlineRune(inlines []parser.Inline, idx int) (rune, bool) {
	for i := idx + 1; i < len(inlines); i++ {
		switch inlines[i].Kind {
		case parser.Text, parser.Code, parser.Mention, parser.Reference, parser.FootnoteRef:
			if inlines[i].Text != "" {
				r, _ := utf8.DecodeRuneInString(inlines[i].Text)
				return r, r != utf8.RuneError
			}
		case parser.SoftBreak, parser.LineBreak:
			return 0, false
		}
	}
	return 0, false
}

func containsCJKBreakRune(s string) bool {
	for _, r := range s {
		if isCJKNoSpaceRune(r) || isCJKFullwidthPunct(r) {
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
	return (r >= 0x3000 && r <= 0x303F) ||
		(r >= 0xFE30 && r <= 0xFE4F) ||
		(r >= 0xFF01 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6)
}
