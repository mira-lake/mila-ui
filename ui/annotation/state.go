package annotation

import (
	"errors"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

func (s *State) stateID() string {
	if s.instanceID == 0 {
		s.instanceID = nextAnnotationStateID.Add(1)
	}
	return strconv.FormatUint(s.instanceID, 16)
}

func annotationSafeKey(prefix, raw string) string {
	return keyutil.SafeKey(prefix, raw)
}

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

type noteUIState struct {
	marker, editor, reading                          ui.Handle
	number, label, openLabel, sourceLabel, cardLabel string
}

var nextAnnotationStateID atomic.Uint64

// State retains one document's notes, current selection comment and overall
// message. Its zero value binds on the first Reader call, successful Select,
// or Reset with a document. Keep one per document/window. Do not copy after use.
// All mutations run on the owning UI thread. Hidden controls keep this state.
// The host owns persistence and sending.
type State struct {
	Draft, Message  string
	core            annotationcore.State
	doc             *Document
	instanceID      uint64
	ids             map[uint64]string
	selectedScratch []annotationcore.SelectedSpan
	diff            revisionDiff
	diffScratch     []annotationcore.DiffRow
	noteUI          map[uint64]*noteUIState
	noteHandles     *handlepool.Pool
	reader          ui.Handle
	editor          ui.Handle
	labelsLanguage  string
	countLabel      string
}

func mapCoreErr(err error) error {
	if errors.Is(err, annotationcore.ErrDocumentChanged) {
		return ErrDocumentChanged
	}
	return err
}

func fromCoreNote(n annotationcore.Note) Note {
	return Note{
		ID:         n.ID,
		DocumentID: n.DocumentID,
		Revision:   n.Revision,
		Range:      fromCoreRange(n.Range),
		Quote:      n.Quote,
		Comment:    n.Comment,
	}
}

func fromCoreFeedback(f annotationcore.Feedback) Feedback {
	var notes []Note
	if len(f.Notes) > 0 {
		notes = make([]Note, len(f.Notes))
		for i, n := range f.Notes {
			notes[i] = fromCoreNote(n)
		}
	}
	return Feedback{
		DocumentID: f.DocumentID,
		Revision:   f.Revision,
		Notes:      notes,
		Message:    f.Message,
	}
}

func (s *State) noteUIFor(id uint64) *noteUIState {
	if s.noteUI == nil {
		s.noteUI = make(map[uint64]*noteUIState)
	}
	u := s.noteUI[id]
	if u == nil {
		u = &noteUIState{}
		s.noteUI[id] = u
	}
	return u
}

// Reset explicitly replaces the current document and clears its notes/inputs.
// Passing nil unbinds it. A later reader may bind another document. No history,
// backup draft or automatic quote search is retained.
func (s *State) Reset(d *Document) {
	for id, u := range s.noteUI {
		s.releaseHandles(u)
		delete(s.noteUI, id)
	}
	s.doc = d
	s.Draft, s.Message = "", ""
	s.ids = nil
	clear(s.selectedScratch[:cap(s.selectedScratch)])
	s.selectedScratch = s.selectedScratch[:0]
	s.diff = revisionDiff{}
	clear(s.diffScratch[:cap(s.diffScratch)])
	s.diffScratch = s.diffScratch[:0]
	s.labelsLanguage = ""
	s.core.Reset(d.coreDoc())
}

// Notes returns a detached copy in document order. Equal ranges keep collection
// order; displayed numbers may change when another note is inserted or removed.
func (s *State) Notes() []Note {
	coreNotes := s.core.Notes()
	if len(coreNotes) == 0 {
		return nil
	}
	out := make([]Note, len(coreNotes))
	for i, n := range coreNotes {
		out[i] = fromCoreNote(n)
	}
	return out
}

// Select replaces the current selection and draft. It never creates a numbered
// note or starts a model request. A different document returns ErrDocumentChanged.
func (s *State) Select(d *Document, r Range) error {
	if err := s.core.Select(d.coreDoc(), toCoreRange(r)); err != nil {
		return mapCoreErr(err)
	}
	if s.doc == nil {
		s.doc = d
	}
	s.Draft = ""
	return nil
}

// Cancel closes the uncollected selection comment. Existing notes and the overall
// message remain with this document.
func (s *State) Cancel() {
	s.Draft = ""
	s.core.Cancel()
}

// Add collects a nonblank comment against the bound document, without opening
// a selection input, saving or sending. It supports overlapping and
// cross-paragraph ranges and keeps review/feedback in document order without
// changing existing IDs.
func (s *State) Add(r Range, comment string) (Note, error) {
	note, err := s.core.Add(toCoreRange(r), comment)
	if err != nil {
		return Note{}, err
	}
	s.labelsLanguage = ""
	return fromCoreNote(note), nil
}

// Collect adds the current selection comment and closes its input only on success.
func (s *State) Collect() (Note, error) {
	note, err := s.core.Collect(s.Draft)
	if err != nil {
		return Note{}, err
	}
	s.Draft = ""
	s.labelsLanguage = ""
	return fromCoreNote(note), nil
}

// Update replaces one current comment, including with blank text while editing.
// Blank comments remain editable and are omitted from Feedback until filled.
func (s *State) Update(id uint64, comment string) bool {
	return s.core.Update(id, comment)
}

// Remove deletes one note and its source highlight without renumbering its ID.
func (s *State) Remove(id uint64) bool {
	if !s.core.Remove(id) {
		return false
	}
	if u := s.noteUI[id]; u != nil {
		s.releaseHandles(u)
		delete(s.noteUI, id)
	}
	s.labelsLanguage = ""
	return true
}

// LocateSource selects a note and requests its source marker when Reader is next
// built. It does not replace the current draft or change document content.
func (s *State) LocateSource(id uint64) bool { return s.core.LocateSource(id) }

// LocateNote selects a note and requests its quote in the next Review build.
func (s *State) LocateNote(id uint64) bool { return s.core.LocateNote(id) }

// Feedback snapshots nonblank notes and the overall message for this exact
// document. It rejects an empty submission or changed source, and leaves all
// edits intact. The host decides when a real receipt permits clearing them.
func (s *State) Feedback(current *Document) (Feedback, error) {
	f, err := s.core.Feedback(current.coreDoc(), s.Message)
	if err != nil {
		return Feedback{}, mapCoreErr(err)
	}
	return fromCoreFeedback(f), nil
}

func (s *State) bindNote(c *ui.Context, e ui.Element, handle *ui.Handle) ui.Element {
	if *handle == (ui.Handle{}) {
		s.noteHandles = handlepool.For(c)
		*handle = s.noteHandles.Take()
	}
	return e.Bind(handle)
}

func (s *State) releaseHandles(u *noteUIState) {
	if s.noteHandles != nil {
		s.noteHandles.Put(u.marker)
		s.noteHandles.Put(u.editor)
		s.noteHandles.Put(u.reading)
	}
}

func (s *State) unmountReader() {
	s.core.UnmountReader()
	s.diff = revisionDiff{}
	clear(s.diffScratch[:cap(s.diffScratch)])
	s.diffScratch = s.diffScratch[:0]
}
