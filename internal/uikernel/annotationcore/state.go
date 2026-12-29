package annotationcore

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

const clickSlopSquared = float32(16)

// ErrDocumentChanged prevents source location or submission against a different
// document/revision. Old notes remain readable and editable on their original State.
var ErrDocumentChanged = errors.New("annotation: document changed")

// Note pairs a stable local ID, version-bound exact quote, and the person's comment.
// IDs are never reused while the retained State lives; displayed numbers follow
// the current note order and are not document text or source offsets.
type Note struct {
	ID                   uint64
	DocumentID, Revision string
	Range                Range
	Quote, Comment       string
}

// Feedback is one detached submission snapshot. Positive comments are included
// verbatim alongside any overall message.
type Feedback struct {
	DocumentID, Revision string
	Notes                []Note
	Message              string
}

// NoteRecord holds one retained annotation and its review presentation state.
// Its address remains stable across insertions and removal of other notes.
type NoteRecord struct {
	Note
	Preview    string
	Expanded   bool
	runeLen    int
	markerPara int
	window     rangeWindow
}

// LocationRequest identifies one pending scroll-and-focus reveal target in
// either the reader (Source=true) or review panel (Source=false).
type LocationRequest struct {
	ID         uint64
	Source     bool
	Placed     bool
	generation uint64
}

// State retains one document's annotations, active selection, editing/location
// targets, highlight click gesture state, and precomputed paragraph runs.
// Its zero value binds on the first SyncDocument, successful Select, or Reset.
// Use State on a single UI thread and do not copy it after first use.
type State struct {
	document            *Document
	notes               []*NoteRecord
	serial              uint64
	byID                map[uint64]*NoteRecord
	locationGen         uint64
	hasSelection        bool
	selection           Range
	focusInput          bool
	readerNoticeVisible bool
	selected            uint64
	editing             uint64
	location            LocationRequest
	runs                []paragraphRuns
	diffView            string
	clickPending        bool
	clickX, clickY      float32
	clickNotes          []uint64
	clickReady          []uint64
	crossingScratch     []int
	activeScratch       []noteCoverage
	endScratch          []int
	coverScratch        []noteCoverage
	mergeScratch        []noteCoverage
	pointScratch        []int
}

// Reset explicitly replaces the current document and clears its notes and
// transient selection, editing, location, diff-view, and click state while
// preserving monotonic note IDs. Passing nil unbinds the document.
func (s *State) Reset(d *Document) {
	// The mounted reader owns notice visibility across document changes.
	*s = State{document: d, serial: s.serial, readerNoticeVisible: s.readerNoticeVisible}
	s.rebuild()
}

// HasDocument reports whether State is currently bound to a document.
func (s *State) HasDocument() bool {
	return s.document != nil
}

// SameDocument reports whether the bound document matches other in identity,
// revision, and content fingerprint.
func (s *State) SameDocument(other *Document) bool {
	return s.document.Same(other)
}

// SyncDocument checks whether d matches the currently bound document (or binds
// it if unbound). A formatting-only replacement (same anchor, distinct pointer)
// adopts d and rebuilds runs so fresh source span boundaries take effect.
func (s *State) SyncDocument(d *Document) bool {
	if d == nil {
		return false
	}
	current := s.document == nil || s.document.Same(d)
	if current && s.document != d {
		s.document = d
		s.rebuild()
	}
	return current
}

// UnmountReader clears reader-owned notice visibility and transient gesture state.
func (s *State) UnmountReader() {
	s.readerNoticeVisible = false
	s.clickPending = false
	s.clickNotes = nil
	s.clickReady = nil
}

// SetReaderNoticeVisible records whether the reader is currently showing a
// visible source-change notice, returning true on the false-to-true rising edge.
func (s *State) SetReaderNoticeVisible(visible bool) bool {
	becameVisible := visible && !s.readerNoticeVisible
	s.readerNoticeVisible = visible
	return becameVisible
}

// ShouldShowReviewNotice reports whether the review panel should display its
// own source-change notice for current (when the document changed and no visible
// reader already owns the merged notice).
func (s *State) ShouldShowReviewNotice(current *Document) bool {
	return s.document != nil && !s.document.Same(current) && !s.readerNoticeVisible
}

// Notes returns a detached copy of all notes in document order, or nil when empty.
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

// NoteRecords returns the live slice of stable-address note records in document order.
// Borrow it read-only until the next mutation. Use State methods to edit records.
func (s *State) NoteRecords() []*NoteRecord {
	return s.notes[:len(s.notes):len(s.notes)]
}

// NoteByID returns a detached copy of the note with id, if still present.
func (s *State) NoteByID(id uint64) (Note, bool) {
	if note := s.note(id); note != nil {
		return note.Note, true
	}
	return Note{}, false
}

// Select validates r against d, binds d when unbound, and updates the active
// selection and draft runs. A different document returns ErrDocumentChanged.
func (s *State) Select(d *Document, r Range) error {
	if d == nil {
		return errors.New("annotation: document is required")
	}
	if s.document != nil && !s.document.Same(d) {
		return ErrDocumentChanged
	}
	if err := d.validateNonBlank(r); err != nil {
		return err
	}
	if s.document == nil {
		s.document = d
		s.rebuild()
	}
	s.replaceSelection(true, r)
	return nil
}

// Cancel closes any uncollected selection and restores collected highlight runs.
func (s *State) Cancel() {
	s.replaceSelection(false, Range{})
}

func (s *State) replaceSelection(has bool, r Range) {
	hadPrev, prev := s.hasSelection, s.selection
	s.hasSelection, s.selection = has, r
	s.focusInput = has
	s.refreshSelection(hadPrev, prev)
}

// HasOpenSelection reports whether an uncollected selection input is open.
func (s *State) HasOpenSelection() bool {
	return s.hasSelection
}

// ConsumeFocusInput returns true once when a newly opened selection requests
// editor focus, then clears the one-shot flag.
func (s *State) ConsumeFocusInput() bool {
	if !s.focusInput {
		return false
	}
	s.focusInput = false
	return true
}

// ClearFocusInput clears any pending one-shot selection focus request.
func (s *State) ClearFocusInput() {
	s.focusInput = false
}

// Add collects a nonblank comment against the bound document in document order
// without opening a selection input or changing existing IDs.
func (s *State) Add(r Range, comment string) (Note, error) {
	rec, err := s.add(r, comment)
	if err != nil {
		return Note{}, err
	}
	s.rebuildRange(rec.window)
	return rec.Note, nil
}

// add validates and inserts a record before the caller updates the affected runs.
func (s *State) add(r Range, comment string) (*NoteRecord, error) {
	quote, err := s.document.Quote(r)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(comment) == "" || !utf8.ValidString(comment) {
		return nil, errors.New("annotation: comment must contain valid nonblank text")
	}
	s.serial++
	note := Note{
		ID:         s.serial,
		DocumentID: s.document.id,
		Revision:   s.document.revision,
		Range:      r,
		Quote:      quote,
		Comment:    comment,
	}
	// Formatting-only replacements preserve paragraph identities and rune counts.
	w, _ := s.document.bounds(r)
	rec := &NoteRecord{
		Note:    note,
		window:  w,
		Preview: strings.Join(strings.Fields(quote), " "),
	}
	markerPara := w.first
	hasMarker := false
	for i := w.first; i <= w.last; i++ {
		start, end := w.paragraph(i, s.document.paragraphs[i].runeCount)
		if start < end {
			if !hasMarker {
				markerPara = i
				hasMarker = true
			}
			rec.runeLen += end - start
		}
	}
	rec.markerPara = markerPara
	if s.byID == nil {
		s.byID = make(map[uint64]*NoteRecord)
	}
	s.byID[note.ID] = rec
	insertAt := sort.Search(len(s.notes), func(i int) bool {
		return noteRangeLess(rec, s.notes[i])
	})
	s.notes = append(s.notes, nil)
	copy(s.notes[insertAt+1:], s.notes[insertAt:])
	s.notes[insertAt] = rec
	s.selectNote(note.ID)
	return rec, nil
}

func noteRangeLess(a, b *NoteRecord) bool {
	x, y := a.window, b.window
	if x.first != y.first {
		return x.first < y.first
	}
	if x.start != y.start {
		return x.start < y.start
	}
	if x.last != y.last {
		return x.last < y.last
	}
	return x.end < y.end
}

// Collect adds draft against the current selection and closes the selection
// only on success.
func (s *State) Collect(draft string) (Note, error) {
	if !s.hasSelection {
		return Note{}, errors.New("annotation: select text first")
	}
	rec, err := s.add(s.selection, draft)
	if err != nil {
		return Note{}, err
	}
	s.hasSelection, s.selection, s.focusInput = false, Range{}, false
	s.rebuildRange(rec.window)
	return rec.Note, nil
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

// Remove deletes one note and its source highlight without renumbering IDs.
func (s *State) Remove(id uint64) bool {
	for i, note := range s.notes {
		if note.ID == id {
			copy(s.notes[i:], s.notes[i+1:])
			s.notes[len(s.notes)-1] = nil
			s.notes = s.notes[:len(s.notes)-1]
			if s.location.ID == id {
				s.location = LocationRequest{}
			}
			if s.selected == id {
				s.selected = 0
			}
			if s.editing == id {
				s.editing = 0
			}
			delete(s.byID, id)
			s.rebuildRange(note.window)
			return true
		}
	}
	return false
}

// ToggleExpanded toggles whether the quote for note id is expanded in review.
func (s *State) ToggleExpanded(id uint64) bool {
	if note := s.note(id); note != nil {
		note.Expanded = !note.Expanded
		return true
	}
	return false
}

// SelectedID returns the currently highlighted note ID, or zero if none.
func (s *State) SelectedID() uint64 {
	return s.selected
}

// EditingID returns the note ID currently being edited inline, or zero if none.
func (s *State) EditingID() uint64 {
	return s.editing
}

func (s *State) selectNote(id uint64) {
	if s.location.ID != id {
		s.location = LocationRequest{}
	}
	s.selected = id
}

// BeginEditing enters inline editing for note id and selects it when present.
func (s *State) BeginEditing(id uint64) bool {
	if s.note(id) == nil {
		return false
	}
	s.editing = id
	s.selectNote(id)
	return true
}

// FinishEditing ends inline editing and returns the previously edited note ID
// (or zero if no note was being edited).
func (s *State) FinishEditing() uint64 {
	prev := s.editing
	s.editing = 0
	return prev
}

// LocateSource selects a note and requests its source marker on the next reader build.
func (s *State) LocateSource(id uint64) bool { return s.locate(id, true) }

// LocateNote selects a note and requests its review quote on the next review build.
func (s *State) LocateNote(id uint64) bool { return s.locate(id, false) }

func (s *State) locate(id uint64, source bool) bool {
	if s.note(id) == nil {
		return false
	}
	s.selected = id
	s.locationGen++
	s.location = LocationRequest{ID: id, Source: source, generation: s.locationGen}
	return true
}

// MatchesLocation reports whether the active location request targets (id, source).
func (s *State) MatchesLocation(id uint64, source bool) bool {
	return id != 0 && s.location.ID == id && s.location.Source == source
}

// ConsumeLocationIfPlaced clears and consumes the pending location request when
// it targets (id, source), has already been laid out visibly, and has positive bounds.
func (s *State) ConsumeLocationIfPlaced(id uint64, source, hasVisibleBounds bool) bool {
	if s.MatchesLocation(id, source) && s.location.Placed && hasVisibleBounds {
		s.location = LocationRequest{}
		return true
	}
	return false
}

// BeginLocationPlacement snapshots the pending request without mutating it
// during paint. A later placement must present this exact request generation.
func (s *State) BeginLocationPlacement() LocationRequest {
	return s.location
}

// MarkLocationPlaced marks the pending location request as visibly placed when
// it still matches expected, returning true if the caller should invalidate.
func (s *State) MarkLocationPlaced(expected LocationRequest) bool {
	if expected.ID == 0 || expected.Placed || expected != s.location {
		return false
	}
	s.location.Placed = true
	return true
}

// ClearClick resets any pending or ready highlight-click gesture.
func (s *State) ClearClick() {
	s.clickPending = false
	s.clickNotes = nil
	s.clickReady = nil
}

// BeginClick records the pointer-down origin on a paragraph containing annotated runs.
func (s *State) BeginClick(x, y float32) {
	s.clickPending = false
	s.clickNotes = nil
	s.clickReady = nil
	s.clickX, s.clickY = x, y
}

// ArmClick records the covering note IDs for a pointer-down inside an annotated run.
// The IDs are borrowed read-only through release and TakeReadyClick.
func (s *State) ArmClick(noteIDs []uint64) {
	s.clickPending = true
	s.clickNotes = noteIDs
}

// EndClick promotes an armed highlight click to ready when the pointer release
// is not canceled and stays within the 4-DIP click-slop radius.
func (s *State) EndClick(x, y float32, canceled bool) {
	s.clickReady = nil
	if !canceled && s.clickPending {
		dx, dy := x-s.clickX, y-s.clickY
		if dx*dx+dy*dy <= clickSlopSquared {
			s.clickReady = s.clickNotes
		}
	}
	s.clickPending = false
	s.clickNotes = nil
}

// TakeReadyClick returns and clears any ready highlight-click candidate note IDs.
func (s *State) TakeReadyClick() []uint64 {
	ready := s.clickReady
	s.clickReady = nil
	return ready
}

// PickNoteClick chooses the next live note ID to focus from an overlapping run's
// ordered candidates, cycling past the currently selected note and wrapping to
// the shortest/first candidate.
func (s *State) PickNoteClick(ids []uint64) uint64 {
	if len(ids) == 0 || len(s.notes) == 0 {
		return 0
	}
	var first uint64
	seenSelected := false
	for _, id := range ids {
		if s.note(id) == nil {
			continue
		}
		if first == 0 {
			first = id
		}
		if seenSelected {
			return id
		}
		seenSelected = id == s.selected
	}
	return first
}

// HasSubmittableFeedback reports whether message or any retained note comment
// contains non-whitespace text.
func (s *State) HasSubmittableFeedback(message string) bool {
	if strings.TrimSpace(message) != "" {
		return true
	}
	for _, note := range s.notes {
		if strings.TrimSpace(note.Comment) != "" {
			return true
		}
	}
	return false
}

// Feedback snapshots nonblank notes and message for this exact document.
// It rejects an empty submission or changed source, leaving all edits intact.
func (s *State) Feedback(current *Document, message string) (Feedback, error) {
	if !s.document.Same(current) {
		return Feedback{}, ErrDocumentChanged
	}
	f := Feedback{DocumentID: current.id, Revision: current.revision, Message: message}
	for _, note := range s.notes {
		if strings.TrimSpace(note.Comment) != "" {
			f.Notes = append(f.Notes, note.Note)
		}
	}
	if len(f.Notes) == 0 && strings.TrimSpace(f.Message) == "" {
		return Feedback{}, errors.New("annotation: add a comment or overall feedback")
	}
	return f, nil
}

// DiffViewMode returns the current revision view mode, defaulting to
// DiffViewDocument when unset.
func (s *State) DiffViewMode() string {
	if s.diffView == "" {
		return DiffViewDocument
	}
	return s.diffView
}

// SetDiffViewMode updates the revision view mode (defaulting empty strings to
// DiffViewDocument) and reports whether the mode changed.
func (s *State) SetDiffViewMode(mode string) bool {
	if mode == "" {
		mode = DiffViewDocument
	}
	if s.DiffViewMode() == mode {
		return false
	}
	s.diffView = mode
	return true
}

// IsDiffView reports whether the reader is showing the revision diff view.
func (s *State) IsDiffView() bool {
	return s.diffView == DiffViewDiff
}

func (s *State) note(id uint64) *NoteRecord {
	return s.byID[id]
}
