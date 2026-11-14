package annotation

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// ErrDocumentChanged prevents source location or submission against a different
// document/revision. Old notes remain readable and editable on their original State.
var ErrDocumentChanged = errors.New("annotation: document changed")

// Note pairs a stable local ID, version-bound exact quote and the person's comment.
// IDs are never reused while the retained State lives; displayed numbers follow
// the current note order and are not document text or source offsets.
type Note struct {
	ID                   uint64
	DocumentID, Revision string
	Range                Range
	Quote, Comment       string
}

// Feedback is one detached submission snapshot. No request or save happens until
// the host explicitly handles it; positive comments are included verbatim too.
type Feedback struct {
	DocumentID, Revision string
	Notes                []Note
	Message              string
}

type noteState struct {
	Note
	marker, card, editor, reading                    ui.Handle
	number, label, openLabel, sourceLabel, cardLabel string
	expanded                                         bool
	preview                                          string
}

type textRun struct {
	span  ui.Span
	notes []uint64
	draft bool
}

// State retains one document's notes, current selection comment and overall
// message. Its zero value binds on the first Reader call or Reset. Keep one per
// document/window; do not copy after use. All mutations run on the owning UI
// thread. Hidden controls keep this state; the host owns persistence and sending.
type State struct {
	Draft, Message string
	document       *Document
	notes          []noteState
	serial         uint64
	selection      *Range
	open, capture  bool
	showingSource  bool
	selected       uint64
	editing        uint64
	toSource       uint64
	toCard         uint64
	ids            map[uint64]string
	runs           [][]textRun
	reader         ui.Handle
	editor         ui.Handle
	labelsLanguage string
	countLabel     string
}

// Reset explicitly replaces the current document and clears its notes/inputs.
// Passing nil unbinds it. A later reader may bind another document. No history,
// backup draft or automatic quote search is retained.
func (s *State) Reset(d *Document) {
	s.document, s.notes, s.selection = d, nil, nil
	s.Draft, s.Message, s.open, s.capture = "", "", false, false
	s.showingSource = false
	s.selected, s.toSource, s.toCard, s.ids = 0, 0, 0, nil
	s.editing = 0
	s.labelsLanguage = ""
	s.rebuild()
}

// Notes returns a detached copy in document order. Equal ranges keep collection
// order; displayed numbers may change when another note is inserted or removed.
func (s *State) Notes() []Note {
	if len(s.notes) == 0 {
		return nil
	}
	out := make([]Note, len(s.notes))
	for i := range s.notes {
		out[i] = s.notes[i].Note
	}
	return out
}

// Select replaces the current selection and draft. It never creates a numbered
// note or starts a model request. A different document returns ErrDocumentChanged.
func (s *State) Select(d *Document, r Range) error {
	if d == nil {
		return fmt.Errorf("annotation: document is required")
	}
	if s.document == nil {
		s.Reset(d)
	}
	if !s.document.same(d) {
		return ErrDocumentChanged
	}
	if _, err := d.Quote(r); err != nil {
		return err
	}
	s.selection, s.Draft, s.open = &r, "", true
	s.rebuild()
	return nil
}

// Cancel closes the uncollected selection comment. Existing notes and the overall
// message remain with this document.
func (s *State) Cancel() {
	s.selection, s.Draft, s.open = nil, "", false
	s.rebuild()
}

// Add collects a nonblank comment against the bound document, without selecting,
// saving or sending. It supports overlapping and cross-paragraph ranges and
// keeps review/feedback in document order without changing existing IDs.
func (s *State) Add(r Range, comment string) (Note, error) {
	quote, err := s.document.Quote(r)
	if err != nil {
		return Note{}, err
	}
	if strings.TrimSpace(comment) == "" || !utf8.ValidString(comment) {
		return Note{}, fmt.Errorf("annotation: comment must contain valid nonblank text")
	}
	s.serial++
	note := Note{ID: s.serial, DocumentID: s.document.id, Revision: s.document.revision, Range: r, Quote: quote, Comment: comment}
	s.notes = append(s.notes, noteState{Note: note, preview: strings.Join(strings.Fields(quote), " ")})
	slices.SortStableFunc(s.notes, func(a, b noteState) int {
		for _, pair := range [][2]int{
			{s.document.index[a.Range.Start.Paragraph], s.document.index[b.Range.Start.Paragraph]},
			{a.Range.Start.Offset, b.Range.Start.Offset},
			{s.document.index[a.Range.End.Paragraph], s.document.index[b.Range.End.Paragraph]},
			{a.Range.End.Offset, b.Range.End.Offset},
		} {
			if order := cmp.Compare(pair[0], pair[1]); order != 0 {
				return order
			}
		}
		return 0
	})
	s.labelsLanguage = ""
	s.selected = note.ID
	s.rebuild()
	return note, nil
}

// Collect adds the current selection comment and closes its input only on success.
func (s *State) Collect() (Note, error) {
	if s.selection == nil {
		return Note{}, fmt.Errorf("annotation: select text first")
	}
	note, err := s.Add(*s.selection, s.Draft)
	if err == nil {
		s.Cancel()
	}
	return note, err
}

// Update replaces one current comment, including with blank text while editing.
// Blank comments remain editable and are omitted from Feedback until filled.
func (s *State) Update(id uint64, comment string) bool {
	if !utf8.ValidString(comment) {
		return false
	}
	for i := range s.notes {
		if s.notes[i].ID == id {
			s.notes[i].Comment = comment
			return true
		}
	}
	return false
}

// Remove deletes one note and its source highlight without renumbering its ID.
func (s *State) Remove(id uint64) bool {
	for i := range s.notes {
		if s.notes[i].ID == id {
			s.notes = slices.Delete(s.notes, i, i+1)
			s.labelsLanguage = ""
			if s.toSource == id {
				s.toSource = 0
			}
			if s.toCard == id {
				s.toCard = 0
			}
			if s.selected == id {
				s.selected = 0
			}
			if s.editing == id {
				s.editing = 0
			}
			s.rebuild()
			return true
		}
	}
	return false
}

// LocateSource selects a note and requests its source marker when Reader is next
// built. It does not replace the current draft or change document content.
func (s *State) LocateSource(id uint64) bool { return s.locate(id, true) }

// LocateNote selects a note and requests its quote in the next Review build.
func (s *State) LocateNote(id uint64) bool { return s.locate(id, false) }

func (s *State) locate(id uint64, source bool) bool {
	for _, note := range s.notes {
		if note.ID == id {
			s.selected = id
			if source {
				s.toSource, s.toCard = id, 0
			} else {
				s.toCard, s.toSource = id, 0
			}
			return true
		}
	}
	return false
}

// Feedback snapshots nonblank notes and the overall message for this exact
// document. It rejects an empty submission or changed source, and leaves all
// edits intact. The host decides when a real receipt permits clearing them.
func (s *State) Feedback(current *Document) (Feedback, error) {
	if !s.document.same(current) {
		return Feedback{}, ErrDocumentChanged
	}
	f := Feedback{DocumentID: current.id, Revision: current.revision, Message: s.Message}
	for _, note := range s.notes {
		if strings.TrimSpace(note.Comment) != "" {
			f.Notes = append(f.Notes, note.Note)
		}
	}
	if len(f.Notes) == 0 && strings.TrimSpace(f.Message) == "" {
		return Feedback{}, fmt.Errorf("annotation: add a comment or overall feedback")
	}
	return f, nil
}

func (s *State) rebuild() {
	s.runs = nil
	if s.document == nil {
		return
	}
	for i, p := range s.document.paragraphs {
		points := []int{0, len(p.runes)}
		inside := func(r Range) (int, int) {
			a, b, _ := s.document.bounds(r)
			if i < a || i > b {
				return 0, 0
			}
			start, end := 0, len(p.runes)
			if i == a {
				start = r.Start.Offset
			}
			if i == b {
				end = r.End.Offset
			}
			return start, end
		}
		for _, note := range s.notes {
			a, b := inside(note.Range)
			points = append(points, a, b)
		}
		if s.selection != nil {
			a, b := inside(*s.selection)
			points = append(points, a, b)
		}
		at := 0
		for _, span := range p.Spans {
			at += utf8.RuneCountInString(span.Text)
			points = append(points, at)
		}
		slices.Sort(points)
		points = slices.Compact(points)
		var runs []textRun
		spanIndex, spanEnd := 0, 0
		if len(p.Spans) > 0 {
			spanEnd = utf8.RuneCountInString(p.Spans[0].Text)
		}
		for n := 0; n+1 < len(points); n++ {
			from, to := points[n], points[n+1]
			for spanIndex+1 < len(p.Spans) && from >= spanEnd {
				spanIndex++
				spanEnd += utf8.RuneCountInString(p.Spans[spanIndex].Text)
			}
			span := p.Spans[spanIndex]
			span.Text = string(p.runes[from:to])
			run := textRun{span: span}
			for _, note := range s.notes {
				a, b := inside(note.Range)
				if a <= from && b >= to && a != b {
					run.notes = append(run.notes, note.ID)
				}
			}
			if s.selection != nil {
				a, b := inside(*s.selection)
				run.draft = a <= from && b >= to && a != b
			}
			runs = append(runs, run)
		}
		s.runs = append(s.runs, runs)
	}
}
