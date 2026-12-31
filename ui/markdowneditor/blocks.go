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
		// References can depend on definitions anywhere in the document.
		s.checkWhole = len(s.richSnapshotRaw) <= 64<<10 || strings.Contains(s.richSnapshotRaw, "]:")
		s.preferCRLF = strings.Count(s.richSnapshotRaw, "\r\n")*2 > strings.Count(s.richSnapshotRaw, "\n")
	}
	if len(s.original) == 0 {
		return text.Markdown()
	}
	blocks, current := s.original, paragraphsOf(text)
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
	if md, ok := s.splice(raw, current, r.changes(blocks, current)); ok {
		return md
	}
	return text.Markdown()
}

// [lo,hi) indexes source blocks and [first,last) indexes edited paragraphs.
type editRange struct{ lo, hi, first, last int }

func (r editRange) withNeighbors(blocks []sourceBlock) editRange {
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

// Blank body paragraphs serialize as extra separators. Neither they nor
// trailing prose spaces survive a Markdown parse. Code stays exact.
func equivalent(md string, want []richtext.Paragraph) bool {
	got := richtext.ParseMarkdown(md)
	if len(want) > got.ParagraphCount() {
		body := make([]richtext.Paragraph, 0, len(want))
		for _, p := range want {
			style := p.Style
			style.ID = ""
			if len(p.Runs) != 0 || style != (richtext.ParagraphStyle{}) {
				body = append(body, p)
			}
		}
		want = body
	}
	if len(want) == 0 {
		return got.Equal(richtext.Text{})
	}
	return slices.EqualFunc(want, paragraphsOf(got), func(a, b richtext.Paragraph) bool {
		if i := len(a.Runs) - 1; i >= 0 && !a.Style.CodeBlock && !sameParagraph(a, b) {
			a.Runs = slices.Clone(a.Runs)
			a.Runs[i].Text = strings.TrimRight(a.Runs[i].Text, " \t")
			if a.Runs[i].Text == "" {
				a.Runs = a.Runs[:i]
			}
		}
		return sameParagraph(a, b)
	})
}

// Use the checked bytes directly. Merge overlapping windows so that a
// second edit cannot change the context used to validate the first.
func (s *State) splice(raw string, current []richtext.Paragraph, edits []editRange) (string, bool) {
	blocks := s.original
	var chunks []string
	from := 0
	for len(edits) > 0 {
		w, n := editRange{hi: len(blocks), last: len(current)}, len(edits)
		if !s.checkWhole {
			w, n = edits[0].withNeighbors(blocks), 1
		}
		for n < len(edits) && edits[n].lo <= w.hi+1 {
			next := edits[n].withNeighbors(blocks)
			w.hi, w.last = next.hi, next.last
			n++
		}
		left, right := 0, len(raw)
		if w.lo > 0 {
			left = blocks[w.lo-1].end
		}
		if w.hi < len(blocks) {
			right = blocks[w.hi].start
		}
		var part strings.Builder
		at := left
		for _, r := range edits[:n] {
			start, end, md := r.replacement(raw, blocks, current[r.first:r.last])
			part.WriteString(raw[at:start])
			part.WriteString(richLineEndings(raw[start:end], md, s.preferCRLF))
			at = end
		}
		part.WriteString(raw[at:right])
		// A large indivisible block would require a full parse per key.
		if (!s.checkWhole && part.Len() > 64<<10) || !equivalent(part.String(), current[w.first:w.last]) {
			return "", false
		}
		if s.checkWhole {
			return part.String(), true
		}
		chunks = append(chunks, raw[from:left], part.String())
		edits, from = edits[n:], right
	}
	return strings.Join(append(chunks, raw[from:]), ""), true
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
	lineStart := func(at int) int { return strings.LastIndexAny(raw[:at], "\r\n") + 1 }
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
		start, end := lineStart(b.Start), len(raw)
		if i < d.Len() {
			end = lineStart(d.Block(i).Start)
		}
		if end < b.End {
			return []sourceBlock{}
		}
		// A Setext underline or trailing quote marker may follow the
		// parser's last span. Leave blank lines and definitions in the gap.
		line, rest, _ := strings.Cut(raw[b.End:end], "\n")
		end = b.End + len(line)
		for l := range strings.SplitSeq(rest, "\n") {
			if t := strings.TrimSpace(l); t == "" || strings.Trim(t, "=->") != "" {
				break
			}
			end += 1 + len(l)
		}
		end = len(strings.TrimSuffix(raw[:end], "\r"))
		inner, tail := start, end
		simpleItem := b.Kind == parser.Item && first+2 == i && d.Block(first+1).Kind == parser.Paragraph
		if simpleItem && (b.Task != parser.NoTask || len(old) > 0 && old[0].Style.List != richtext.Tasks) {
			inner = d.Block(first + 1).Start
		}
		count := 1
		switch {
		case b.Kind == parser.ThematicBreak:
			count = 0
		case (simpleItem || b.Kind == parser.Paragraph || b.Kind == parser.Heading) && !strings.ContainsAny(raw[start:end], "\n\r<&"):
		case b.Kind == parser.CodeBlock && b.Fenced && d.LineCount(first) > 0:
			count = d.LineCount(first)
			_, inner = d.Line(first, 0)
			last, offset := d.Line(first, count-1)
			tail = offset + len(last)
		default:
			count = richtext.ParseMarkdown(raw[start:end]).ParagraphCount()
		}
		if count > len(old) {
			return []sourceBlock{}
		}
		blocks = append(blocks, sourceBlock{start, end, inner, tail, old[0].Style.ID, old[:count]})
		old = old[count:]
	}
	if len(old) != 0 {
		return []sourceBlock{}
	}
	return blocks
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
		if hi < len(blocks) && strings.Trim(raw[end:blocks[hi].start], "\r\n") == "" {
			end = blocks[hi].start
		} else if lo > 0 && strings.Trim(raw[blocks[lo-1].end:start], "\r\n") == "" {
			start = blocks[lo-1].end
		}
		return start, end, ""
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
		if part[0].Style.CodeBlock {
			return raw[b.start:b.inner] + richtext.TextOf(part...).String() + raw[b.tail:b.end]
		}
		return raw[b.start:b.inner] + richtext.TextOf(richtext.Paragraph{Runs: part[0].Runs}).Markdown()
	}
	return richtext.TextOf(part...).Markdown()
}
