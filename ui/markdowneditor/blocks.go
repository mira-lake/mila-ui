package markdowneditor

import (
	"slices"
	"strings"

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
	// Keep a second parse off the synchronous typing path for large files.
	const maxCheckedSize = 64 << 10
	if len(raw) > maxCheckedSize || text.Len() > maxCheckedSize {
		return s.serializeLarge(paragraphsOf(text))
	}
	if s.original == nil {
		s.original = paragraphsOf(s.richSnapshotText)
	}
	current := paragraphsOf(text)
	if candidate, ok := patchProse(raw, s.original, current); ok {
		parsed := richtext.ParseMarkdown(candidate)
		if slices.EqualFunc(current, paragraphsOf(parsed), sameParagraph) {
			return candidate
		}
	}
	return text.Markdown()
}

// Only splice complete, isolated paragraphs. Parser content offsets can
// exclude closing syntax, and one source block can own zero or many paragraphs.
func patchProse(raw string, old, current []richtext.Paragraph) (string, bool) {
	const gap = "\n\n"
	rest := gap + strings.ReplaceAll(raw, "\r\n", "\n") + gap
	var out strings.Builder
	for i, p := range old {
		if len(current) == 0 || current[0].Style.ID != p.Style.ID {
			return "", false
		}
		// Include inserted paragraphs up to the next retained identity.
		count := 1
		for count < len(current) && (i+1 == len(old) || current[count].Style.ID != old[i+1].Style.ID) {
			count++
		}
		part := current[:count]
		current = current[count:]
		if count == 1 && sameParagraph(p, part[0]) {
			continue
		}
		style := p.Style
		style.ID = ""
		if style != (richtext.ParagraphStyle{}) || len(p.Runs) == 0 {
			return "", false
		}
		before := richtext.TextOf(p).Markdown()
		start := strings.Index(rest, gap+before+gap)
		if start < 0 {
			return "", false
		}
		out.WriteString(rest[:start])
		out.WriteString(gap)
		out.WriteString(richtext.TextOf(part...).Markdown())
		rest = rest[start+len(gap)+len(before):]
	}
	if len(current) != 0 || out.Len() == 0 {
		return "", false
	}
	out.WriteString(rest)
	return out.String()[len(gap) : out.Len()-len(gap)], true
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
