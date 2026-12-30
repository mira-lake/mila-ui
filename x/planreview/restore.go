package planreview

import (
	"strings"
	"unicode/utf8"
)

// Restore replaces the staged review of a ready plan with a matching decision.
// It checks the plan identity, original blocks, edits, UTF-8 and range shape
// before changing state. Rendered quotes and offsets are preserved verbatim,
// even when the reader cannot unambiguously highlight them. Action, Markdown
// and Changed are ignored. A false return leaves the review intact.
func (st *State) Restore(p *Plan, d Decision) bool {
	if st == nil || p == nil || p.Phase != Ready || p.ID == "" || p.Version == "" || p.ID != d.ID || p.Version != d.Version ||
		!utf8.ValidString(p.ID) || !utf8.ValidString(p.Version) || !utf8.ValidString(p.Markdown) || !utf8.ValidString(d.Overall) {
		return false
	}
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
	for _, c := range d.Comments {
		// Across native text elements each offset starts at its own origin.
		if byOffset[c.Offset] == nil || !utf8.ValidString(c.Text) || !utf8.ValidString(c.Quote) ||
			c.Start < 0 || c.End < 0 || c.Start > c.End && !strings.Contains(c.Quote, "\n\n") {
			return false
		}
	}
	r := st.bind(p)
	r.active.Set(nil)
	for i, b := range r.blocks {
		b.text.Set(candidate.blocks[i].text.Peek())
		byOffset[b.start] = b
	}
	var notes []*note
	for _, c := range d.Comments {
		if strings.TrimSpace(c.Text) != "" {
			b := byOffset[c.Offset]
			notes = append(notes, r.newNote(b, c))
		}
	}
	r.notes.Set(notes)
	r.overall.Set(d.Overall)
	return true
}
