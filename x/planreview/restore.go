package planreview

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Restore replaces the staged review of a ready plan with a matching decision.
// It validates every edit and attached quote before changing state. Action,
// Markdown and Changed are ignored. A false return leaves the review intact.
func (st *State) Restore(p *Plan, d Decision) bool {
	if st == nil || p == nil || p.Phase != Ready || p.ID != d.ID || p.Version != d.Version || !utf8.ValidString(d.Overall) {
		return false
	}
	// Validate against a clean copy, even when the mounted review has edits.
	var staged State
	candidate := staged.bind(p)
	byOffset := make(map[int]*block, len(candidate.blocks))
	for _, b := range candidate.blocks {
		byOffset[b.start] = b
	}
	seen := make(map[int]bool)
	for _, edit := range d.Edits {
		b := byOffset[edit.Offset]
		if b == nil || seen[edit.Offset] || edit.Original != b.original || !utf8.ValidString(edit.Replacement) || !b.replace(edit.Replacement) {
			return false
		}
		seen[edit.Offset] = true
	}
	for _, comment := range d.Comments {
		b := byOffset[comment.Offset]
		if b == nil || !candidate.restoreComment(b, comment) {
			return false
		}
	}
	r := st.bind(p)
	r.active.Set(nil)
	r.target.Set(nil)
	for i, b := range r.blocks {
		b.text.Set(candidate.blocks[i].text.Peek())
		byOffset[b.start] = b
	}
	notes := candidate.notes.Peek()
	for _, n := range notes {
		n.block = byOffset[n.block.start]
		r.nextID++
		n.id = r.nextID
	}
	r.notes.Set(notes)
	r.overall.Set(d.Overall)
	return true
}

func (r *review) restoreComment(b *block, c Comment) bool {
	if !utf8.ValidString(c.Text) || !utf8.ValidString(c.Quote) || c.Start < 0 || c.End < 0 {
		return false
	}
	var parts []ui.SelectedText
	if c.SourceChanged {
		parts = []ui.SelectedText{{Text: c.Quote, End: utf8.RuneCountInString(c.Quote)}}
	} else {
		parts = quoteParts(b.text.Peek(), c)
	}
	n := r.selection(b, parts)
	if n == nil || n.item.Quote != c.Quote {
		return false
	}
	// Update permits a temporarily blank comment in an editable snapshot.
	if !r.collect(n, c.Quote) || !n.state.Update(n.item.ID, c.Text) {
		return false
	}
	if c.SourceChanged {
		n.detached = true
		n.item.Range.Start.Offset = c.Start
		n.item.Range.End.Offset = c.End
	}
	return true
}

func quoteParts(src string, c Comment) []ui.SelectedText {
	if c.Start == 0 && c.End == utf8.RuneCountInString(src) && c.Quote == src {
		return []ui.SelectedText{{Text: src, End: c.End}}
	}
	doc := parser.Parse(src)
	var texts []string
	for i := 1; i < doc.Len(); i++ {
		switch doc.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			texts = append(texts, parser.PlainText(doc.Inlines(i)))
		case parser.CodeBlock, parser.HTMLBlock:
			texts = append(texts, doc.Lines(i))
		}
	}
	// Annotation joins consecutive native text runs with a blank line.
	for i := range texts {
		var parts []ui.SelectedText
		remaining := c.Quote
		for j, text := range texts[i:] {
			start := 0
			if j == 0 {
				start = c.Start
			}
			runes := []rune(text)
			if start > len(runes) {
				break
			}
			if start <= c.End && c.End <= len(runes) && string(runes[start:c.End]) == remaining {
				return append(parts, ui.SelectedText{Text: text, Start: start, End: c.End})
			}
			rest, ok := strings.CutPrefix(remaining, string(runes[start:])+"\n\n")
			if !ok {
				break
			}
			remaining = rest
			parts = append(parts, ui.SelectedText{Text: text, Start: start, End: len(runes)})
		}
	}
	return nil
}
