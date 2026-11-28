package annotation

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
)

type textRun struct {
	span  ui.Span
	end   int
	notes []uint64
	draft bool
}

type paragraphRuns struct {
	base, draft []textRun
	markers     []int
}

func (p *paragraphRuns) text() []textRun {
	if p.draft != nil {
		return p.draft
	}
	return p.base
}

// rebuild prepares styled runs and ordered note IDs for a new document or note
// collection. A formatting-only replacement also needs fresh source spans.
func (s *State) rebuild() {
	s.runs = nil
	if s.document == nil {
		return
	}
	s.runs = make([]paragraphRuns, len(s.document.paragraphs))
	windows := make([]rangeWindow, len(s.notes))
	for n := range s.notes {
		// Add/Select validate ranges against this immutable source. A styled
		// equivalent Document keeps the same paragraph identities and order.
		windows[n], _ = s.document.bounds(s.notes[n].Range)
		first := windows[n].first
		s.runs[first].markers = append(s.runs[first].markers, n)
		length := 0
		for pIdx := windows[n].first; pIdx <= windows[n].last; pIdx++ {
			start, end := windows[n].paragraph(pIdx, len(s.document.paragraphs[pIdx].runes))
			length += end - start
		}
		s.notes[n].runeLen = length
	}
	type coverage struct {
		start, end int
		id         uint64
	}
	var active []coverage
	var points []int
	for i, p := range s.document.paragraphs {
		points = append(points[:0], 0)
		points = append(points, p.spanEnds...)
		active = active[:0]
		for n, window := range windows {
			start, end := window.paragraph(i, len(p.runes))
			if start < end {
				points = append(points, start, end)
				active = append(active, coverage{start: start, end: end, id: s.notes[n].ID})
			}
		}
		slices.Sort(points)
		points = slices.Compact(points)
		runs := make([]textRun, 0, len(points)-1)
		spanIndex := 0
		for n := 0; n+1 < len(points); n++ {
			from, to := points[n], points[n+1]
			for spanIndex+1 < len(p.Spans) && from >= p.spanEnds[spanIndex] {
				spanIndex++
			}
			span := p.Spans[spanIndex]
			span.Text = string(p.runes[from:to])
			run := textRun{span: span, end: to}
			for _, cover := range active {
				if cover.start <= from && cover.end >= to {
					run.notes = append(run.notes, cover.id)
				}
			}
			if len(run.notes) > 1 {
				slices.SortStableFunc(run.notes, func(a, b uint64) int {
					na, nb := s.note(a), s.note(b)
					if na == nil || nb == nil {
						return 0
					}
					return cmp.Compare(na.runeLen, nb.runeLen)
				})
			}
			runs = append(runs, run)
		}
		s.runs[i].base = runs
	}
	s.refreshSelection(nil)
}

func (s *State) selectionWindow(r *Range) rangeWindow {
	if r == nil {
		return rangeWindow{last: -1}
	}
	window, _ := s.document.bounds(*r)
	return window
}

func (s *State) refreshSelection(previous *Range) {
	before, after := s.selectionWindow(previous), s.selectionWindow(s.selection)
	if before == after {
		return
	}
	// Visit the two ranges separately so a move across the document skips
	// the paragraphs between them. Empty endpoints have no draft runs.
	for i := before.first; i <= before.last; i++ {
		start, end := after.paragraph(i, len(s.document.paragraphs[i].runes))
		if start == end {
			s.runs[i].draft = nil
		}
	}
	for i := after.first; i <= after.last; i++ {
		runes := s.document.paragraphs[i].runes
		start, end := after.paragraph(i, len(runes))
		oldStart, oldEnd := before.paragraph(i, len(runes))
		if start < end && (start != oldStart || end != oldEnd) {
			s.runs[i].selectRunes(runes, start, end)
		}
	}
}

// selectRunes splits base runs only at the two draft boundaries. Each piece
// keeps its source style and the complete ordered slice of covering notes.
func (p *paragraphRuns) selectRunes(runes []rune, start, end int) {
	draft := slices.Grow(p.draft[:0], len(p.base)+2)
	from := 0
	for _, run := range p.base {
		runStart := from
		for from < run.end {
			part := run
			switch {
			case from < start:
				part.end = min(start, run.end)
			case from < end:
				part.end = min(end, run.end)
				part.draft = true
			}
			if from != runStart || part.end != run.end {
				part.span.Text = string(runes[from:part.end])
			}
			draft = append(draft, part)
			from = part.end
		}
	}
	p.draft = draft
}
