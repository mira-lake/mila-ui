package annotationcore

import (
	"cmp"
	"slices"
	"sort"
)

// RunEmphasis classifies the highest-priority highlight layer for a text run.
type RunEmphasis uint8

const (
	// RunPlain indicates an unannotated, non-draft text run.
	RunPlain RunEmphasis = iota
	// RunDraft indicates a run covered only by the active uncollected selection.
	RunDraft
	// RunNote indicates a run covered by one non-selected annotation.
	RunNote
	// RunOverlap indicates a run covered by multiple non-selected annotations.
	RunOverlap
	// RunSelected indicates a run covered by the currently selected annotation.
	RunSelected
)

// TextRun describes one styled text slice within a paragraph together with its
// source span index, covering note IDs (shortest note first), and draft state.
type TextRun struct {
	SpanIndex int
	End       int
	Text      string
	Notes     []uint64
	Draft     bool
}

// Emphasis returns the highlight priority layer for r given the active selected
// note ID. Draft runs overlapping annotations preserve note emphasis while
// exposing Draft for dotted-underline composition.
func (r TextRun) Emphasis(selectedID uint64) RunEmphasis {
	if len(r.Notes) > 0 {
		if selectedID != 0 && slices.Contains(r.Notes, selectedID) {
			return RunSelected
		}
		if len(r.Notes) > 1 {
			return RunOverlap
		}
		return RunNote
	}
	if r.Draft {
		return RunDraft
	}
	return RunPlain
}

type paragraphRuns struct {
	base     []TextRun
	draft    []TextRun
	hasDraft bool
	markers  []int
}

func (p *paragraphRuns) text() []TextRun {
	if p.hasDraft {
		return p.draft
	}
	return p.base
}

func (p *paragraphRuns) clearDraft() {
	if p.hasDraft {
		clear(p.draft)
		p.draft = p.draft[:0]
		p.hasDraft = false
	}
}

type noteCoverage struct {
	start, end, runeLen, docOrder int
	id                            uint64
}

func compareCoveragePriority(a, b noteCoverage) int {
	if c := cmp.Compare(a.runeLen, b.runeLen); c != 0 {
		return c
	}
	return cmp.Compare(a.docOrder, b.docOrder)
}

func compareCoverageStart(a, b noteCoverage) int {
	if c := cmp.Compare(a.start, b.start); c != 0 {
		return c
	}
	return compareCoveragePriority(a, b)
}

// mergeCoverage merges two priority-ordered slices into dst, reusing dst capacity.
func mergeCoverage(dst, left, right []noteCoverage) []noteCoverage {
	out := slices.Grow(dst[:0], len(left)+len(right))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if compareCoveragePriority(left[i], right[j]) <= 0 {
			out = append(out, left[i])
			i++
		} else {
			out = append(out, right[j])
			j++
		}
	}
	out = append(out, left[i:]...)
	out = append(out, right[j:]...)
	return out
}

// ParagraphRuns returns the active display runs for paragraph index, reflecting
// any open draft selection overlay on top of collected note runs.
func (s *State) ParagraphRuns(index int) []TextRun {
	if index < 0 || index >= len(s.runs) {
		return nil
	}
	return s.runs[index].text()
}

// ParagraphMarkers returns the ordered indices into NoteRecords whose starting
// paragraph is index.
func (s *State) ParagraphMarkers(index int) []int {
	if index < 0 || index >= len(s.runs) {
		return nil
	}
	return s.runs[index].markers
}

// rebuild prepares styled runs and ordered note IDs for a new document or note
// collection. A formatting-only replacement also needs fresh source spans.
func (s *State) rebuild() {
	if s.document == nil {
		clear(s.runs)
		s.runs = nil
		return
	}
	nPara := len(s.document.paragraphs)
	if cap(s.runs) < nPara {
		s.runs = make([]paragraphRuns, nPara)
	} else {
		if len(s.runs) > nPara {
			clear(s.runs[nPara:])
		}
		s.runs = s.runs[:nPara]
		for i := range s.runs {
			clear(s.runs[i].base)
			s.runs[i].base = s.runs[i].base[:0]
			s.runs[i].clearDraft()
			s.runs[i].markers = s.runs[i].markers[:0]
		}
	}

	if cap(s.windowScratch) < len(s.notes) {
		s.windowScratch = make([]rangeWindow, len(s.notes))
	} else {
		s.windowScratch = s.windowScratch[:len(s.notes)]
	}
	windows := s.windowScratch
	for n := range s.notes {
		// Add/Select validate ranges against this immutable source. A styled
		// equivalent Document keeps the same paragraph identities and order.
		windows[n], _ = s.document.bounds(s.notes[n].Range)
		first := windows[n].first
		s.runs[first].markers = append(s.runs[first].markers, n)
		length := 0
		for pIdx := windows[n].first; pIdx <= windows[n].last; pIdx++ {
			start, end := windows[n].paragraph(pIdx, s.document.paragraphs[pIdx].runeCount)
			length += end - start
		}
		s.notes[n].runeLen = length
	}

	// Allocate a fresh backing slab per rebuild so previously published
	// TextRun.Notes slices captured by click handlers remain immutable.
	var noteIDSlab []uint64
	if len(s.notes) > 0 {
		noteIDSlab = make([]uint64, 0, len(s.notes)*2)
	}

	starts := s.activeScratch
	endPoints := s.endScratch
	covering := s.coverScratch
	merged := s.mergeScratch
	points := s.pointScratch
	for i := range s.document.paragraphs {
		p := &s.document.paragraphs[i]
		points = append(points[:0], 0)
		points = append(points, p.spanEnds...)
		starts = starts[:0]
		endPoints = endPoints[:0]
		for n, window := range windows {
			start, end := window.paragraph(i, p.runeCount)
			if start < end {
				points = append(points, start, end)
				starts = append(starts, noteCoverage{
					start:    start,
					end:      end,
					runeLen:  s.notes[n].runeLen,
					docOrder: n,
					id:       s.notes[n].ID,
				})
				endPoints = append(endPoints, end)
			}
		}
		if len(starts) > 1 {
			sort.Slice(starts, func(_i, _j int) bool {
				return compareCoverageStart(starts[_i], starts[_j]) < 0
			})
			slices.Sort(endPoints)
		}
		slices.Sort(points)
		points = slices.Compact(points)

		runs := slices.Grow(s.runs[i].base[:0], max(0, len(points)-1))
		covering = covering[:0]
		spanIndex, startIdx, endIdx := 0, 0, 0
		for n := 0; n+1 < len(points); n++ {
			from, to := points[n], points[n+1]
			for spanIndex+1 < len(p.spanEnds) && from >= p.spanEnds[spanIndex] {
				spanIndex++
			}
			// Expire notes whose coverage ended at or before from.
			if endIdx < len(endPoints) && endPoints[endIdx] <= from {
				for endIdx < len(endPoints) && endPoints[endIdx] <= from {
					endIdx++
				}
				kept := 0
				for _, cover := range covering {
					if cover.end > from {
						covering[kept] = cover
						kept++
					}
				}
				covering = covering[:kept]
			}
			// Activate notes starting at from while preserving (runeLen, docOrder) order.
			if startIdx < len(starts) && starts[startIdx].start == from {
				batchStart := startIdx
				for startIdx < len(starts) && starts[startIdx].start == from {
					startIdx++
				}
				added := starts[batchStart:startIdx]
				switch {
				case len(covering) == 0:
					// starts is already ordered by compareCoveragePriority within equal start.
					covering = append(covering, added...)
				case len(added) == 1:
					item := added[0]
					pos, _ := slices.BinarySearchFunc(covering, item, compareCoveragePriority)
					covering = slices.Insert(covering, pos, item)
				default:
					merged = mergeCoverage(merged, covering, added)
					covering, merged = merged, covering[:0]
				}
			}

			run := TextRun{
				SpanIndex: spanIndex,
				End:       to,
				Text:      p.sliceText(from, to),
			}
			if len(covering) > 0 {
				lo := len(noteIDSlab)
				for _, cover := range covering {
					noteIDSlab = append(noteIDSlab, cover.id)
				}
				hi := len(noteIDSlab)
				run.Notes = noteIDSlab[lo:hi:hi]
			}
			runs = append(runs, run)
		}
		s.runs[i].base = runs
	}
	s.activeScratch = starts[:0]
	s.endScratch = endPoints[:0]
	s.coverScratch = covering[:0]
	s.mergeScratch = merged[:0]
	s.pointScratch = points[:0]
	s.refreshSelection(false, Range{})
}

func (s *State) selectionWindow(has bool, r Range) rangeWindow {
	if !has || s.document == nil {
		return rangeWindow{last: -1}
	}
	window, ok := s.document.bounds(r)
	if !ok {
		return rangeWindow{last: -1}
	}
	return window
}

func (s *State) refreshSelection(hadPrev bool, previous Range) {
	before := s.selectionWindow(hadPrev, previous)
	after := s.selectionWindow(s.hasSelection, s.selection)
	if before == after {
		return
	}
	// Visit the two ranges separately so a move across the document skips
	// the paragraphs between them. Empty endpoints have no draft runs.
	for i := before.first; i <= before.last; i++ {
		start, end := after.paragraph(i, s.document.paragraphs[i].runeCount)
		if start == end {
			s.runs[i].clearDraft()
		}
	}
	for i := after.first; i <= after.last; i++ {
		p := &s.document.paragraphs[i]
		start, end := after.paragraph(i, p.runeCount)
		oldStart, oldEnd := before.paragraph(i, p.runeCount)
		if start < end && (start != oldStart || end != oldEnd) {
			s.runs[i].selectRunes(p, start, end)
		}
	}
}

// selectRunes splits base runs only at the two draft boundaries. Each piece
// keeps its source style and the complete ordered slice of covering notes.
func (p *paragraphRuns) selectRunes(para *Paragraph, start, end int) {
	draft := slices.Grow(p.draft[:0], len(p.base)+2)
	from := 0
	for _, run := range p.base {
		runStart := from
		for from < run.End {
			part := run
			switch {
			case from < start:
				part.End = min(start, run.End)
			case from < end:
				part.End = min(end, run.End)
				part.Draft = true
			}
			if from != runStart || part.End != run.End {
				part.Text = para.sliceText(from, part.End)
			}
			draft = append(draft, part)
			from = part.End
		}
	}
	p.draft = draft
	p.hasDraft = true
}
