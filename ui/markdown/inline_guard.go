package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// maxInlineDelimiters caps nestable inline delimiters (*, _, ~, and ![)
// per inline block and gates progressive streaming reveal on the full
// document. The native parser's inline tree passes and span builder
// recurse by nesting depth, which is bounded by this count (including
// streaming completion, which appends matching closers for unmatched
// openers). Under js/wasm with selective no-inline compilation, worst-case
// nested inputs pass at 40960 delimiters and fault at 44000, while native
// amd64 passes 65536; 32768 leaves comfortable stack headroom on Wasm
// without affecting ordinary documents.
const maxInlineDelimiters = 32 * 1024

// inlineDelimiterCount counts nestable inline delimiters directly,
// including characters inside code spans, so the common path stays
// allocation-free and avoids replicating inline parsing rules.
func inlineDelimiterCount(s string) int {
	return strings.Count(s, "*") + strings.Count(s, "_") + strings.Count(s, "~") + strings.Count(s, "![")
}

// guardDepth leaves documents within maxInlineDelimiters untouched.
// Above that total, it publishes the current update at once (so
// progressive streaming reveal cannot slice incomplete non-paragraph
// blocks or table headers into unbounded paragraphs) and escapes any
// paragraph, heading, or table cell exceeding the ceiling into verbatim
// plain text.
func (st *State) guardDepth(source string) string {
	if inlineDelimiterCount(source) <= maxInlineDelimiters {
		return source
	}
	st.revealWhole = true
	doc := st.parsePrefix(&st.beforeBreaks, source)
	var out strings.Builder
	pos := 0
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind != parser.Paragraph && b.Kind != parser.Heading && b.Kind != parser.TableCell {
			continue
		}
		if b.Start < pos || b.Start >= b.End || b.End > len(source) {
			continue
		}
		text := source[b.Start:b.End]
		if inlineDelimiterCount(text) <= maxInlineDelimiters {
			continue
		}
		if out.Len() == 0 {
			out.Grow(len(source) + len(text)/4)
		}
		out.WriteString(source[pos:b.Start])
		writeLiteralInline(&out, text)
		pos = b.End
	}
	if pos == 0 {
		return source
	}
	out.WriteString(source[pos:])
	return out.String()
}

// writeLiteralInline escapes every character that triggers inline syntax
// so an over-ceiling block renders verbatim. Opening brackets and
// backticks use character references instead of backslash escapes: \[
// opens display math when ExtMath is enabled, and a trailing \` is
// stripped by streaming tail trimming. Because backticks, angle brackets,
// dollar signs, and backslashes are all neutralized, the parser always
// decodes those references back to the original characters.
func writeLiteralInline(out *strings.Builder, s string) {
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[':
			out.WriteString(s[start:i])
			out.WriteString("&#91;")
			start = i + 1
		case '`':
			out.WriteString(s[start:i])
			out.WriteString("&#96;")
			start = i + 1
		case '\\', '*', '_', '~', '!', '<', '&', '$', ':', '.', '|':
			out.WriteString(s[start:i])
			out.WriteByte('\\')
			out.WriteByte(s[i])
			start = i + 1
		}
	}
	out.WriteString(s[start:])
}
