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
// Notes is shared, read-only, and safe to retain across State mutations.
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
		if selectedID != 0 {
			for _, id := range r.Notes {
				if id == selectedID {
					return RunSelected
				}
			}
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
	if p.hasDraft || len(p.draft) > 0 {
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

// sortNoteCoverageByStart sorts noteCoverage in place without reflect.Swapper
// allocations using insertion sort for small slices and heapsort otherwise.
func sortNoteCoverageByStart(a []noteCoverage) {
	// Paragraphs with distinct note starts already follow document order.
	if slices.IsSortedFunc(a, compareCoverageStart) {
		return
	}
	n := len(a)
	if n <= 16 {
		for i := 1; i < n; i++ {
			v := a[i]
			j := i
			for j > 0 && compareCoverageStart(v, a[j-1]) < 0 {
				a[j] = a[j-1]
				j--
			}
			a[j] = v
		}
		return
	}
	siftDown := func(lo, hi int) {
		root := lo
		for {
			child := 2*root + 1
			if child >= hi {
				return
			}
			if child+1 < hi && compareCoverageStart(a[child], a[child+1]) < 0 {
				child++
			}
			if compareCoverageStart(a[root], a[child]) >= 0 {
				return
			}
			a[root], a[child] = a[child], a[root]
			root = child
		}
	}
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(i, n)
	}
	for hi := n - 1; hi > 0; hi-- {
		a[0], a[hi] = a[hi], a[0]
		siftDown(0, hi)
	}
}

// mergeCoverage merges two priority-ordered slices into dst, reusing dst capacity.
func mergeCoverage(dst, left, right []noteCoverage) []noteCoverage {
	need := len(left) + len(right)
	out := dst[:0]
	if cap(out) < need {
		out = make([]noteCoverage, 0, need)
	}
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

// ParagraphRunsFor returns the active display runs for paragraph index aligned
// to doc's span boundaries. When doc is the currently bound document pointer it
// returns the precomputed slice directly; when doc is a formatting-equivalent
// snapshot with different span boundaries it projects the active runs onto doc's
// spans so every run's SpanIndex stays valid for doc. Borrow bound runs
// read-only until the next mutation. Projected runs have their own storage.
func (s *State) ParagraphRunsFor(doc *Document, index int) []TextRun {
	if doc == nil || s.document == nil || index < 0 || index >= len(s.runs) {
		return nil
	}
	base := s.runs[index].text()
	if doc == s.document {
		return base[:len(base):len(base)]
	}
	if !s.document.Same(doc) || index >= len(doc.paragraphs) {
		return nil
	}
	p := &doc.paragraphs[index]
	if len(base) == 0 || len(p.spanEnds) == 0 {
		return nil
	}
	out := make([]TextRun, 0, max(len(base), len(p.spanEnds)))
	from := 0
	spanIndex := 0
	for _, run := range base {
		runStart := from
		for from < run.End {
			for spanIndex+1 < len(p.spanEnds) && from >= p.spanEnds[spanIndex] {
				spanIndex++
			}
			spanEnd := p.spanEnds[spanIndex]
			if spanEnd <= from {
				break
			}
			to := min(run.End, spanEnd)
			text := run.Text
			if from != runStart || to != run.End {
				text = p.sliceText(from, to)
			}
			out = append(out, TextRun{
				SpanIndex: spanIndex,
				End:       to,
				Text:      text,
				Notes:     run.Notes,
				Draft:     run.Draft,
			})
			from = to
		}
	}
	return out
}

// DraftAnchorParagraph returns the last paragraph index containing active draft
// runes, or -1 when no open selection covers any non-empty paragraph range.
func (s *State) DraftAnchorParagraph() int {
	if !s.hasSelection || s.document == nil {
		return -1
	}
	w, ok := s.document.bounds(s.selection)
	if !ok {
		return -1
	}
	for i := w.last; i >= w.first; i-- {
		start, end := w.paragraph(i, s.document.paragraphs[i].runeCount)
		if start < end {
			return i
		}
	}
	return -1
}

// ParagraphMarkers returns the ordered indices into NoteRecords whose first
// covered paragraph is index. Borrow the indices read-only until the next mutation.
func (s *State) ParagraphMarkers(index int) []int {
	if index < 0 || index >= len(s.runs) {
		return nil
	}
	m := s.runs[index].markers
	return m[:len(m):len(m)]
}

// rebuild adopts new style boundaries across the entire document.
func (s *State) rebuild() {
	if s.document == nil {
		return
	}
	if s.runs == nil {
		s.runs = make([]paragraphRuns, len(s.document.paragraphs))
	}
	s.rebuildRange(rangeWindow{last: len(s.runs) - 1})
	maxPoints := 0
	for i := range s.runs {
		maxPoints = max(maxPoints, len(s.runs[i].base)+1)
	}
	if cap(s.pointScratch) > max(256, 4*maxPoints+2*len(s.notes)) {
		s.pointScratch = nil
	}
}

// Marker indices can shift anywhere after an edit. Only the edited paragraphs
// need fresh coverage, including notes crossing in from earlier paragraphs.
func (s *State) rebuildRange(w rangeWindow) {
	for i := range s.runs {
		s.runs[i].markers = s.runs[i].markers[:0]
	}
	crossing := s.crossingScratch[:0]
	for i, rec := range s.notes {
		p := &s.runs[rec.markerPara]
		p.markers = append(p.markers, i)
		if rec.markerPara < w.first && rec.window.last >= w.first {
			crossing = append(crossing, i)
		}
	}
	sel := s.selectionWindow(s.hasSelection, s.selection)
	for i := w.first; i <= w.last; i++ {
		p := &s.document.paragraphs[i]
		r := &s.runs[i]
		crossing = append(crossing, r.markers...)
		starts := s.activeScratch[:0]
		remaining := crossing[:0]
		for _, n := range crossing {
			rec := s.notes[n]
			if rec.window.last > i {
				remaining = append(remaining, n)
			}
			start, end := rec.window.paragraph(i, p.runeCount)
			if start < end {
				starts = append(starts, noteCoverage{start: start, end: end, runeLen: rec.runeLen, docOrder: n, id: rec.ID})
			}
		}
		crossing = remaining
		s.rebuildParagraph(r, p, starts)
		if start, end := sel.paragraph(i, p.runeCount); start < end {
			r.selectRunes(p, start, end)
		}
	}
	s.crossingScratch = crossing[:0]
}

// coverageSize counts IDs once per distinct coverage interval. At each
// boundary the difference between starts and ends is the active count.
func coverageSize(starts []noteCoverage, ends []int) int {
	total := 0
	for i, j := 0, 0; j < len(ends); {
		at := ends[j]
		if i < len(starts) {
			at = min(at, starts[i].start)
		}
		for i < len(starts) && starts[i].start == at {
			i++
		}
		for j < len(ends) && ends[j] == at {
			j++
		}
		total += i - j
	}
	return total
}

func (s *State) rebuildParagraph(r *paragraphRuns, p *Paragraph, starts []noteCoverage) {
	points := append(s.pointScratch[:0], 0)
	points = append(points, p.spanEnds...)
	endPoints := s.endScratch[:0]
	for _, c := range starts {
		points = append(points, c.start, c.end)
		endPoints = append(endPoints, c.end)
	}
	if len(starts) > 1 {
		sortNoteCoverageByStart(starts)
		slices.Sort(endPoints)
	}
	if len(starts) > 0 {
		slices.Sort(points)
	}
	points = slices.Compact(points)
	need := len(points) - 1
	// Keep room for incremental edits, release outsized style buffers.
	if cap(r.base) < need {
		r.base = make([]TextRun, 0, max(need, 2*cap(r.base)))
	} else if cap(r.base) > max(64, 4*need) {
		r.base = make([]TextRun, 0, need)
	} else if len(r.base) > need {
		clear(r.base[need:])
	}
	if cap(r.draft) > max(64, 4*(need+2)) {
		r.draft = nil
	}
	r.clearDraft()
	runs := r.base[:0]
	covering := s.coverScratch[:0]
	merged := s.mergeScratch[:0]
	slab := make([]uint64, coverageSize(starts, endPoints))
	var ids []uint64
	spanIndex, startIdx, endIdx := 0, 0, 0
	for n := 0; n+1 < len(points); n++ {
		from, to := points[n], points[n+1]
		for spanIndex+1 < len(p.spanEnds) && from >= p.spanEnds[spanIndex] {
			spanIndex++
		}
		changed := false
		// Expire notes whose coverage ended at or before from.
		if endIdx < len(endPoints) && endPoints[endIdx] <= from {
			for endIdx < len(endPoints) && endPoints[endIdx] <= from {
				endIdx++
			}
			changed = true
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
			changed = true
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
				pos := sort.Search(len(covering), func(k int) bool {
					return compareCoveragePriority(covering[k], item) >= 0
				})
				covering = append(covering, noteCoverage{})
				copy(covering[pos+1:], covering[pos:])
				covering[pos] = item
			default:
				merged = mergeCoverage(merged, covering, added)
				covering, merged = merged, covering[:0]
			}
		}

		if changed {
			ids = nil
			if n := len(covering); n > 0 {
				ids, slab = slab[:n:n], slab[n:]
				for j, c := range covering {
					ids[j] = c.id
				}
			}
		}
		runs = append(runs, TextRun{SpanIndex: spanIndex, End: to, Text: p.sliceText(from, to), Notes: ids})
	}
	r.base = runs
	s.activeScratch = starts[:0]
	s.endScratch = endPoints[:0]
	s.coverScratch = covering[:0]
	s.mergeScratch = merged[:0]
	s.pointScratch = points[:0]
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
	draft := p.draft[:0]
	if need := len(p.base) + 2; cap(draft) < need {
		draft = make([]TextRun, 0, need)
	}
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
	if len(draft) < len(p.draft) {
		clear(p.draft[len(draft):])
	}
	p.draft = draft
	p.hasDraft = true
}
