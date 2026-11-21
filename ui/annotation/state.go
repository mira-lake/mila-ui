package annotation

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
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
	marker, editor, reading                          ui.Handle
	number, label, openLabel, sourceLabel, cardLabel string
	expanded                                         bool
	preview                                          string
}

type textRun struct {
	span  ui.Span
	notes []uint64
	draft bool
}

type paragraphRuns struct {
	text    []textRun
	markers []int
}

type noteLocation struct {
	id             uint64
	source, placed bool
}

// State retains one document's notes, current selection comment and overall
// message. Its zero value binds on the first Reader call, successful Select,
// or Reset with a document. Keep one per document/window. Do not copy after use.
// All mutations run on the owning UI thread. Hidden controls keep this state.
// The host owns persistence and sending.
type State struct {
	Draft, Message string
	document       *Document
	notes          []*noteState
	serial         uint64
	selection      *Range
	open, capture  bool
	selected       uint64
	editing        uint64
	location       noteLocation
	ids            map[uint64]string
	runs           []paragraphRuns
	noteHandles    *handlepool.Pool
	reader         ui.Handle
	editor         ui.Handle
	labelsLanguage string
	countLabel     string
}

// Reset explicitly replaces the current document and clears its notes/inputs.
// Passing nil unbinds it. A later reader may bind another document. No history,
// backup draft or automatic quote search is retained.
func (s *State) Reset(d *Document) {
	for _, note := range s.notes {
		s.releaseNoteHandles(note)
	}
	s.document, s.notes, s.selection = d, nil, nil
	s.Draft, s.Message, s.open, s.capture = "", "", false, false
	s.selected, s.location, s.ids = 0, noteLocation{}, nil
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
	if s.document != nil && !s.document.same(d) {
		return ErrDocumentChanged
	}
	if _, err := d.Quote(r); err != nil {
		return err
	}
	if s.document == nil {
		s.document = d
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

// Add collects a nonblank comment against the bound document, without opening
// a selection input, saving or sending. It supports overlapping and
// cross-paragraph ranges and keeps review/feedback in document order without
// changing existing IDs.
func (s *State) Add(r Range, comment string) (Note, error) {
	note, err := s.add(r, comment)
	if err == nil {
		s.rebuild()
	}
	return note, err
}

// add changes note data only after validation; the caller rebuilds the final
// presentation after deciding whether to clear the selection input too.
func (s *State) add(r Range, comment string) (Note, error) {
	quote, err := s.document.Quote(r)
	if err != nil {
		return Note{}, err
	}
	if strings.TrimSpace(comment) == "" || !utf8.ValidString(comment) {
		return Note{}, fmt.Errorf("annotation: comment must contain valid nonblank text")
	}
	s.serial++
	note := Note{ID: s.serial, DocumentID: s.document.id, Revision: s.document.revision, Range: r, Quote: quote, Comment: comment}
	// Native inputs and deferred actions keep the note's address through
	// insertions, sorting and removal of other notes.
	s.notes = append(s.notes, &noteState{Note: note, preview: strings.Join(strings.Fields(quote), " ")})
	slices.SortStableFunc(s.notes, func(a, b *noteState) int {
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
	return note, nil
}

// Collect adds the current selection comment and closes its input only on success.
func (s *State) Collect() (Note, error) {
	if s.selection == nil {
		return Note{}, fmt.Errorf("annotation: select text first")
	}
	note, err := s.add(*s.selection, s.Draft)
	if err == nil {
		s.selection, s.Draft, s.open = nil, "", false
		s.rebuild()
	}
	return note, err
}

// Update replaces one current comment, including with blank text while editing.
// Blank comments remain editable and are omitted from Feedback until filled.
func (s *State) Update(id uint64, comment string) bool {
	if !utf8.ValidString(comment) {
		return false
	}
	if note := s.note(id); note != nil {
		note.Comment = comment
		return true
	}
	return false
}

// Remove deletes one note and its source highlight without renumbering its ID.
func (s *State) Remove(id uint64) bool {
	for i, note := range s.notes {
		if note.ID == id {
			s.releaseNoteHandles(note)
			s.notes = slices.Delete(s.notes, i, i+1)
			s.labelsLanguage = ""
			if s.location.id == id {
				s.location = noteLocation{}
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
	if s.note(id) == nil {
		return false
	}
	s.selected = id
	s.location = noteLocation{id: id, source: source}
	return true
}

func (s *State) note(id uint64) *noteState {
	for _, note := range s.notes {
		if note.ID == id {
			return note
		}
	}
	return nil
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
	s.runs = make([]paragraphRuns, len(s.document.paragraphs))
	windows := make([]rangeWindow, len(s.notes))
	for n := range s.notes {
		// Add/Select validate ranges against this immutable source. A styled
		// equivalent Document keeps the same paragraph identities and order.
		windows[n], _ = s.document.bounds(s.notes[n].Range)
		first := windows[n].first
		s.runs[first].markers = append(s.runs[first].markers, n)
	}
	var draft rangeWindow
	if s.selection != nil {
		draft, _ = s.document.bounds(*s.selection)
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
		draftStart, draftEnd := 0, 0
		if s.selection != nil {
			draftStart, draftEnd = draft.paragraph(i, len(p.runes))
			points = append(points, draftStart, draftEnd)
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
			run := textRun{span: span, draft: draftStart <= from && draftEnd >= to && draftStart != draftEnd}
			for _, cover := range active {
				if cover.start <= from && cover.end >= to {
					run.notes = append(run.notes, cover.id)
				}
			}
			runs = append(runs, run)
		}
		s.runs[i].text = runs
	}
}

func (s *State) bindNote(c *ui.Context, e ui.Element, handle *ui.Handle) ui.Element {
	if *handle == (ui.Handle{}) {
		s.noteHandles = handlepool.For(c)
		*handle = s.noteHandles.Take()
	}
	return e.Bind(handle)
}

func (s *State) releaseNoteHandles(n *noteState) {
	if s.noteHandles != nil {
		s.noteHandles.Put(n.marker)
		s.noteHandles.Put(n.editor)
		s.noteHandles.Put(n.reading)
	}
}
