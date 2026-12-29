package markdowneditor

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/richtext"
)

// A source block can span several rich paragraphs (table rows, code
// lines, list items). Keep its spelling and the gaps between blocks.
type sourceBlock struct {
	start, end   int
	first, limit int
}

func sourceBlocks(body string, paragraphs int) []sourceBlock {
	d := parser.New(parser.GFM | parser.ExtFootnotes)
	d.Set(body)
	var blocks []sourceBlock
	first := 0
	for i := range d.Children(0) {
		b := d.Block(i)
		start, end := b.Start, b.End
		for start > 0 && body[start-1] != '\n' {
			start--
		}
		for end > start && (body[end-1] == '\n' || body[end-1] == '\r') {
			end--
		}
		count := 1
		switch b.Kind {
		case parser.ThematicBreak:
			continue
		case parser.Paragraph, parser.Heading:
		case parser.CodeBlock:
			count = max(1, d.LineCount(i))
		case parser.Table:
			count = 0
			for range d.Children(i) {
				count++
			}
		default:
			count = richtext.ParseMarkdown(body[start:end]).ParagraphCount()
		}
		if len(blocks) > 0 && start < blocks[len(blocks)-1].end {
			return nil
		}
		blocks = append(blocks, sourceBlock{start, end, first, first + count})
		first += count
	}
	if first != paragraphs {
		return nil
	}
	return blocks
}

func paragraphsOf(text richtext.Text) []richtext.Paragraph {
	out := make([]richtext.Paragraph, 0, text.ParagraphCount())
	for _, p := range text.Paragraphs() {
		out = append(out, p)
	}
	return out
}

func unchanged(a, b []richtext.Paragraph) bool {
	return slices.EqualFunc(a, b, func(x, y richtext.Paragraph) bool {
		return x.Style == y.Style && slices.Equal(x.Runs, y.Runs)
	})
}

func (s *State) exportBlocks(text richtext.Text) string {
	raw := s.richSnapshotRaw[len(s.frontmatter):]
	if s.blocks == nil {
		s.blocks = sourceBlocks(raw, s.richSnapshotText.ParagraphCount())
	}
	if len(s.blocks) == 0 {
		return text.Markdown()
	}
	original, current := paragraphsOf(s.richSnapshotText), paragraphsOf(text)
	// Ordinary typing preserves paragraph identities and block boundaries.
	// Serialize only touched blocks, including when a neighboring paragraph
	// has no representation in the canonical Markdown (e.g. a separator).
	if slices.EqualFunc(original, current, func(a, b richtext.Paragraph) bool { return a.Style == b.Style }) {
		var out strings.Builder
		pos := 0
		for _, b := range s.blocks {
			part := current[b.first:b.limit]
			if unchanged(original[b.first:b.limit], part) {
				continue
			}
			out.WriteString(raw[pos:b.start])
			out.WriteString(richtext.TextOf(part...).Markdown())
			pos = b.end
		}
		out.WriteString(raw[pos:])
		return out.String()
	}
	// Serialize new or regrouped blocks with their full surrounding context.
	// Match by identity, since repeated paragraphs can have different syntax.
	exported := text.Markdown()
	// Blank body paragraphs live in the separators of serialized blocks.
	visible := current[:0]
	for _, p := range current {
		style := p.Style
		style.ID = ""
		if len(p.Runs) > 0 || style != (richtext.ParagraphStyle{}) {
			visible = append(visible, p)
		}
	}
	current = visible
	next := sourceBlocks(exported, len(current))
	if len(next) == 0 {
		return exported
	}
	old := make(map[string]int, len(s.blocks))
	for i, b := range s.blocks {
		old[original[b.first].Style.ID] = i
	}
	var out strings.Builder
	prev, pos := -1, 0
	for _, b := range next {
		i, ok := old[current[b.first].Style.ID]
		if !ok {
			out.WriteString(exported[pos:b.end])
			pos = b.end
			prev = -2
			continue
		}
		source := s.blocks[i]
		gap := exported[pos:b.start]
		if i == prev+1 {
			start := 0
			if i > 0 {
				start = s.blocks[i-1].end
			}
			originalGap := raw[start:source.start]
			if strings.Count(originalGap, "\n") >= strings.Count(gap, "\n") {
				gap = originalGap
			}
		}
		out.WriteString(gap)
		if unchanged(original[source.first:source.limit], current[b.first:b.limit]) {
			out.WriteString(raw[source.start:source.end])
		} else {
			out.WriteString(exported[b.start:b.end])
		}
		prev, pos = i, b.end
	}
	if prev == len(s.blocks)-1 && pos == len(exported) {
		out.WriteString(raw[s.blocks[prev].end:])
	} else {
		out.WriteString(exported[pos:])
	}
	return out.String()
}
