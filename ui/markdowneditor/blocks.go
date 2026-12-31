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
	if text.Len() == 0 {
		return text.Markdown()
	}
	raw := s.richSnapshotRaw[len(s.frontmatter):]
	if s.original == nil {
		s.original = sourceBlocks(raw, paragraphsOf(s.richSnapshotText))
	}
	blocks, current := s.original, paragraphsOf(text)
	if len(blocks) == 0 {
		return text.Markdown()
	}
	r := editRange{hi: len(blocks), last: len(current)}
	for r.lo < r.hi && blocks[r.lo].matches(current, r.first) {
		r.first += len(blocks[r.lo].paragraphs)
		r.lo++
	}
	for r.hi > r.lo {
		at := r.last - len(blocks[r.hi-1].paragraphs)
		if at < r.first || !blocks[r.hi-1].matches(current, at) {
			break
		}
		r.last, r.hi = at, r.hi-1
	}
	if r.lo == r.hi && r.first == r.last {
		return raw
	}
	// A blank body paragraph disappears on parse in any context.
	for _, p := range current[r.first:r.last] {
		p.Style.ID = ""
		if len(p.Runs) == 0 && p.Style == (richtext.ParagraphStyle{}) {
			return text.Markdown()
		}
	}
	edits := r.changes(blocks, current)
	for {
		if md, ok := splice(raw, blocks, current, edits); ok {
			return md
		}
		wider := r.expand(blocks)
		if wider == r {
			return text.Markdown()
		}
		r, edits = wider, []editRange{wider}
	}
}

// [lo,hi) in the original source blocks corresponds to [first,last)
// in the edited paragraphs.
type editRange struct{ lo, hi, first, last int }

func (r editRange) expand(blocks []sourceBlock) editRange {
	if r.lo > 0 {
		r.lo--
		r.first -= len(blocks[r.lo].paragraphs)
	}
	if r.hi < len(blocks) {
		r.last += len(blocks[r.hi].paragraphs)
		r.hi++
	}
	return r
}

// A snapshot can contain several independent edits. Keep intact islands
// between them, including source-only separators such as thematic breaks.
func (r editRange) changes(blocks []sourceBlock, current []richtext.Paragraph) []editRange {
	if r.hi-r.lo <= 1 {
		return []editRange{r}
	}
	positions := make(map[string]int, r.last-r.first)
	for j := r.first; j < r.last; j++ {
		positions[current[j].Style.ID] = j
	}
	var edits []editRange
	for i := r.lo + 1; i < r.hi; i++ {
		b := blocks[i]
		j, ok := positions[b.id]
		if !ok || j < r.first || !b.matches(current[:r.last], j) {
			continue
		}
		if r.lo < i || r.first < j {
			edits = append(edits, editRange{r.lo, i, r.first, j})
		}
		r.lo, r.first = i+1, j+len(b.paragraphs)
	}
	return append(edits, r)
}

func equivalent(md string, want []richtext.Paragraph) bool {
	return slices.EqualFunc(want, paragraphsOf(richtext.ParseMarkdown(md)), sameParagraph)
}

func splice(raw string, blocks []sourceBlock, current []richtext.Paragraph, edits []editRange) (string, bool) {
	large := len(raw) > 64<<10
	var out strings.Builder
	out.Grow(len(raw))
	from := 0
	for _, r := range edits {
		start, end, md := r.replacement(raw, blocks, current[r.first:r.last])
		// Check both joins with one intact block on either side, without
		// reparsing the rest of a large document on every keystroke.
		if large {
			w := r.expand(blocks)
			check := raw[blocks[w.lo].start:start] + md + raw[end:blocks[w.hi-1].end]
			if !equivalent(check, current[w.first:w.last]) {
				return "", false
			}
		}
		out.WriteString(raw[from:start])
		out.WriteString(md)
		from = end
	}
	out.WriteString(raw[from:])
	md := out.String()
	return md, large || equivalent(md, current)
}

// One source block may own several editor paragraphs, e.g. a table.
type sourceBlock struct {
	start, end  int
	inner, tail int
	id          string // A rule without a paragraph sits just before this identity.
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
		if b.Kind == parser.ThematicBreak && len(old) == 0 {
			continue
		}
		start, end := b.Start, sourceBlockEnd(raw, b)
		inner, tail := start, end
		count := 1
		switch {
		case b.Kind == parser.ThematicBreak:
			count = 0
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
		blocks = append(blocks, sourceBlock{start, end, inner, tail, old[0].Style.ID, old[:count]})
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

func (b sourceBlock) matches(current []richtext.Paragraph, at int) bool {
	end := at + len(b.paragraphs)
	return end <= len(current) && slices.EqualFunc(b.paragraphs, current[at:end], sameParagraph)
}

func (r editRange) replacement(raw string, blocks []sourceBlock, part []richtext.Paragraph) (int, int, string) {
	lo, hi := r.lo, r.hi
	if lo == hi {
		if lo == 0 {
			at := blocks[0].start
			return at, at, richtext.TextOf(part...).Markdown() + "\n\n"
		}
		prev := blocks[lo-1]
		if len(prev.paragraphs) > 0 && prev.paragraphs[0].Style.List != richtext.NoList && part[0].Style.List != richtext.NoList {
			return prev.end, prev.end, "\n" + prev.markdown(raw, part)
		}
		return prev.end, prev.end, "\n\n" + richtext.TextOf(part...).Markdown()
	}
	start, end := blocks[lo].start, blocks[hi-1].end
	if len(part) == 0 {
		if hi < len(blocks) && strings.TrimSpace(raw[end:blocks[hi].start]) == "" {
			end = blocks[hi].start
		} else if lo > 0 && strings.TrimSpace(raw[blocks[lo-1].end:start]) == "" {
			start = blocks[lo-1].end
		}
		return start, end, ""
	}
	if hi-lo > 1 {
		return start, end, richtext.TextOf(part...).Markdown()
	}
	return start, end, blocks[lo].markdown(raw, part)
}

// Unchanged list structure and code fences belong to the source. Serialize
// only the edited content, preserving the marker or the opening and closing lines.
func (b sourceBlock) markdown(raw string, part []richtext.Paragraph) string {
	if b.inner > b.start && b.tail <= b.end && slices.EqualFunc(b.paragraphs, part, func(a, b richtext.Paragraph) bool {
		a.Style.ID, b.Style.ID = "", ""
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
