package markdowneditor

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/richtext"
)

func paragraphsOf(text richtext.Text) []richtext.Paragraph {
	out := make([]richtext.Paragraph, 0, text.ParagraphCount())
	for _, p := range text.Paragraphs() {
		out = append(out, p)
	}
	return out
}

func sameParagraph(a, b richtext.Paragraph) bool {
	// Identities belong to the editor and have no Markdown representation.
	a.Style.ID, b.Style.ID = "", ""
	return a.Style == b.Style && slices.Equal(a.Runs, b.Runs)
}

func (s *State) exportBlocks(text richtext.Text) string {
	// Splicing an empty paragraph into the snapshot would retain its terminator.
	if text.Len() == 0 {
		return text.Markdown()
	}
	raw := s.richSnapshotRaw[len(s.frontmatter):]
	current := paragraphsOf(text)
	// Keep a second full parse off the synchronous typing path for large files.
	const maxCheckedSize = 64 << 10
	large := len(raw) > maxCheckedSize || text.Len() > maxCheckedSize
	if large && text.ParagraphCount() != s.richSnapshotText.ParagraphCount() {
		return s.serializeLarge(current)
	}
	if s.original == nil {
		s.original = sourceBlocks(raw, paragraphsOf(s.richSnapshotText))
	}
	if candidate, ok := patchBlocks(raw, s.original, current, large); ok {
		if large || slices.EqualFunc(current, paragraphsOf(richtext.ParseMarkdown(candidate)), sameParagraph) {
			return candidate
		}
	}
	if large {
		return s.serializeLarge(current)
	}
	return text.Markdown()
}

// A source block may own several editor paragraphs. Pair source ranges with
// the editor's original identities so duplicate text cannot move the splice.
type sourceBlock struct {
	start, end  int
	inner, tail int
	paragraphs  []richtext.Paragraph
}

func sourceBlocks(raw string, old []richtext.Paragraph) []sourceBlock {
	d := parser.New(parser.GFM | parser.ExtFootnotes)
	d.Set(raw)
	blocks := make([]sourceBlock, 0, len(old))
	for i := 1; i < d.Len(); {
		b := d.Block(i)
		if b.Kind == parser.List {
			// Split at items, not lists. A sibling may use another marker.
			i++
			continue
		}
		first := i
		i = b.Next
		if b.Kind == parser.ThematicBreak {
			continue
		}
		start, end := b.Start, sourceBlockEnd(raw, b)
		inner, tail := start, end
		count := 1
		switch {
		case b.Kind == parser.Paragraph || b.Kind == parser.Heading:
		case b.Kind == parser.Item && first+2 == i && d.Block(first+1).Kind == parser.Paragraph:
			inner = d.Block(first + 1).Start
		case b.Kind == parser.CodeBlock && b.Fenced && d.LineCount(first) > 0:
			count = d.LineCount(first)
			_, inner = d.Line(first, 0)
			last, offset := d.Line(first, count-1)
			tail = offset + len(last)
		default:
			count = richtext.ParseMarkdown(raw[start:end]).ParagraphCount()
		}
		if count > len(old) {
			return nil
		}
		blocks = append(blocks, sourceBlock{start, end, inner, tail, old[:count]})
		old = old[count:]
	}
	if len(old) != 0 {
		return nil
	}
	return blocks
}

// Parser offsets can stop before closing hashes, an underline, or trailing
// empty quote lines. Include that syntax without consuming the block's EOL.
func sourceBlockEnd(raw string, b *parser.Block) int {
	lineEnd := func(at int) int {
		if n := strings.IndexAny(raw[at:], "\r\n"); n >= 0 {
			return at + n
		}
		return len(raw)
	}
	end := lineEnd(b.End)
	if b.Kind == parser.Quote || b.Kind == parser.Heading && raw[b.Start] != '#' {
		for end < len(raw) {
			at := end + 1
			if strings.HasPrefix(raw[end:], "\r\n") {
				at++
			}
			next := lineEnd(at)
			line := strings.TrimSpace(raw[at:next])
			if b.Kind == parser.Heading {
				if line != "" && (strings.Trim(line, "=") == "" || strings.Trim(line, "-") == "") {
					end = next
				}
				break
			}
			if line == "" || strings.Trim(line, "> \t") != "" {
				break
			}
			end = next
		}
	}
	return end
}

func patchBlocks(raw string, blocks []sourceBlock, current []richtext.Paragraph, large bool) (string, bool) {
	var out strings.Builder
	from := 0
	for i, block := range blocks {
		old := block.paragraphs
		if len(current) < len(old) || current[0].Style.ID != old[0].Style.ID {
			return "", false
		}
		n := len(old)
		for n < len(current) && (i+1 == len(blocks) || current[n].Style.ID != blocks[i+1].paragraphs[0].Style.ID) {
			n++
		}
		part := current[:n]
		current = current[n:]
		if slices.EqualFunc(old, part, sameParagraph) {
			continue
		}
		replacement := block.markdown(raw, part)
		if large && !slices.EqualFunc(part, paragraphsOf(richtext.ParseMarkdown(replacement)), sameParagraph) {
			return "", false
		}
		out.WriteString(raw[from:block.start])
		out.WriteString(replacement)
		from = block.end
	}
	if len(current) != 0 || from == 0 {
		return "", false
	}
	out.WriteString(raw[from:])
	return out.String(), true
}

// Unchanged list structure and code fences belong to the source. Serialize
// only the edited content, preserving the marker or the opening and closing lines.
func (b sourceBlock) markdown(raw string, part []richtext.Paragraph) string {
	if b.inner > b.start && b.tail <= b.end && slices.EqualFunc(b.paragraphs, part, func(a, b richtext.Paragraph) bool {
		return a.Style == b.Style
	}) {
		var body string
		if part[0].Style.CodeBlock {
			body = richtext.TextOf(part...).String()
		} else {
			body = richtext.TextOf(richtext.Paragraph{Runs: part[0].Runs}).Markdown()
		}
		return raw[b.start:b.inner] + body + raw[b.tail:b.end]
	}
	return richtext.TextOf(part...).Markdown()
}

type serializedPart struct {
	paragraphs []richtext.Paragraph
	markdown   string
}

// A plain body paragraph resets the serializer's list, quote, table and
// fence context. Cache complete serializer output between those boundaries
// so a keystroke need not re-escape every run of a large document.
func (s *State) serializeLarge(current []richtext.Paragraph) string {
	const group = 16
	next := make(map[string]serializedPart, len(current)/group+1)
	var out strings.Builder
	start := 0
	for i := group; ; i += group {
		for i < len(current) {
			style := current[i].Style
			style.ID = ""
			if style == (richtext.ParagraphStyle{}) {
				break
			}
			i++
		}
		part := current[start:min(i, len(current))]
		id := part[0].Style.ID
		cached := s.serialized[id]
		if !slices.EqualFunc(part, cached.paragraphs, sameParagraph) {
			cached.markdown = richtext.TextOf(part...).Markdown()
		}
		next[id] = serializedPart{part, cached.markdown}
		if start > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(cached.markdown)
		if i >= len(current) {
			break
		}
		start = i
	}
	s.serialized = next
	return out.String()
}
