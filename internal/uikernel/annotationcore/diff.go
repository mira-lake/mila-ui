package annotationcore

const (
	// DiffViewDocument displays the replacement revision without inline deletions.
	DiffViewDocument = "document"
	// DiffViewDiff displays paragraph-aligned inline revision differences.
	DiffViewDiff = "diff"
)

// DiffRowKind classifies one aligned paragraph row between two revisions.
type DiffRowKind uint8

const (
	// DiffUnchanged marks a paragraph present in both revisions with identical text.
	DiffUnchanged DiffRowKind = iota
	// DiffChanged marks a paragraph present in both revisions with modified text.
	DiffChanged
	// DiffAdded marks a paragraph present only in the replacement revision.
	DiffAdded
	// DiffRemoved marks a paragraph present only in the original revision.
	DiffRemoved
)

// DiffRow describes one aligned paragraph pair in a revision comparison.
// OldIndex is -1 for DiffAdded rows; NewIndex is -1 for DiffRemoved rows.
type DiffRow struct {
	Kind        DiffRowKind
	ParagraphID string
	Heading     int
	OldIndex    int
	NewIndex    int
	OldText     string
	NewText     string
}

// AlignRevision aligns paragraphs from old and next by stable paragraph ID,
// emitting removed paragraphs ahead of the next kept anchor and appending any
// remaining removed paragraphs at the end. It clears dst's backing capacity
// before reuse so shorter results or nil inputs never retain stale strings.
func AlignRevision(old, next *Document, dst []DiffRow) []DiffRow {
	clear(dst[:cap(dst)])
	rows := dst[:0]
	if old == nil || next == nil {
		return rows
	}
	need := max(len(old.paragraphs), len(next.paragraphs))
	if cap(rows) < need {
		rows = make([]DiffRow, 0, need)
	}
	var emittedBuf [MaxParagraphs]bool
	emitted := emittedBuf[:len(old.paragraphs)]
	oldCursor := 0

	emitRemoved := func(i int) {
		emitted[i] = true
		oldP := &old.paragraphs[i]
		rows = append(rows, DiffRow{
			Kind:        DiffRemoved,
			ParagraphID: oldP.ID,
			Heading:     oldP.Heading,
			OldIndex:    i,
			NewIndex:    -1,
			OldText:     oldP.Text,
		})
	}

	for newIdx := range next.paragraphs {
		p := &next.paragraphs[newIdx]
		if oldIdx, ok := old.index[p.ID]; ok {
			for oldCursor < oldIdx {
				if !emitted[oldCursor] {
					if _, kept := next.index[old.paragraphs[oldCursor].ID]; !kept {
						emitRemoved(oldCursor)
					}
				}
				oldCursor++
			}
			emitted[oldIdx] = true
			oldP := &old.paragraphs[oldIdx]
			kind := DiffChanged
			if oldP.Text == p.Text {
				kind = DiffUnchanged
			}
			rows = append(rows, DiffRow{
				Kind:        kind,
				ParagraphID: p.ID,
				Heading:     p.Heading,
				OldIndex:    oldIdx,
				NewIndex:    newIdx,
				OldText:     oldP.Text,
				NewText:     p.Text,
			})
		} else {
			rows = append(rows, DiffRow{
				Kind:        DiffAdded,
				ParagraphID: p.ID,
				Heading:     p.Heading,
				OldIndex:    -1,
				NewIndex:    newIdx,
				NewText:     p.Text,
			})
		}
	}
	for i := range old.paragraphs {
		if !emitted[i] {
			emitRemoved(i)
		}
	}
	return rows
}
