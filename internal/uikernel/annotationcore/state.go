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
// Records are heap-allocated at stable addresses so native text inputs bound
// to &record.Comment survive insertions, sorting, and removal of other notes.
type NoteRecord struct {
	Note
	Preview  string
	Expanded bool
	runeLen  int
}

// LocationRequest identifies one pending scroll-and-focus reveal target in
// either the reader (Source=true) or review panel (Source=false).
type LocationRequest struct {
	ID     uint64
	Source bool
	Placed bool
}

// State retains one document's annotations, active selection, editing/location
// targets, highlight click gesture state, and precomputed paragraph runs.
// Its zero value binds on the first SyncDocument, successful Select, or Reset.
type State struct {
	document            *Document
	notes               []*NoteRecord
	serial              uint64
	hasSelection        bool
	selection           Range
	open, capture       bool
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
	windowScratch       []rangeWindow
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
	s.document = d
	s.notes = nil
	s.hasSelection, s.selection = false, Range{}
	s.open, s.capture, s.focusInput = false, false, false
	s.selected, s.editing, s.location = 0, 0, LocationRequest{}
	s.diffView = ""
	s.clickPending, s.clickNotes, s.clickReady = false, nil, nil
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
	current := s.document == nil || s.document.Same(d)
	if current && s.document != d {
		s.document = d
		s.rebuild()
	}
	return current
}

// UnmountReader clears reader-owned notice visibility and transient click state.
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
func (s *State) NoteRecords() []*NoteRecord {
	return s.notes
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
	s.open = has
	s.focusInput = has
	s.refreshSelection(hadPrev, prev)
}

// HasOpenSelection reports whether an uncollected selection input is open.
func (s *State) HasOpenSelection() bool {
	return s.hasSelection && s.open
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

// RequestCapture arms one selection-capture pass on the next reader build.
func (s *State) RequestCapture() {
	s.capture = true
}

// TakeCapture consumes and returns whether a selection capture was requested.
func (s *State) TakeCapture() bool {
	was := s.capture
	s.capture = false
	return was
}

// Add collects a nonblank comment against the bound document in document order
// without opening a selection input or changing existing IDs.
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
		return Note{}, errors.New("annotation: comment must contain valid nonblank text")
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
	// Native inputs and deferred actions keep the note's address through
	// insertions, sorting and removal of other notes. s.notes is maintained in
	// document-range order, so inserting at the upper bound preserves stability
	// without allocating a reflection swapper.
	rec := &NoteRecord{
		Note:    note,
		Preview: strings.Join(strings.Fields(quote), " "),
	}
	insertAt := sort.Search(len(s.notes), func(i int) bool {
		return s.noteRangeLess(rec, s.notes[i])
	})
	s.notes = append(s.notes, nil)
	copy(s.notes[insertAt+1:], s.notes[insertAt:])
	s.notes[insertAt] = rec
	s.selected = note.ID
	return note, nil
}

func (s *State) noteRangeLess(a, b *NoteRecord) bool {
	if sa, sb := s.document.index[a.Range.Start.Paragraph], s.document.index[b.Range.Start.Paragraph]; sa != sb {
		return sa < sb
	}
	if a.Range.Start.Offset != b.Range.Start.Offset {
		return a.Range.Start.Offset < b.Range.Start.Offset
	}
	if ea, eb := s.document.index[a.Range.End.Paragraph], s.document.index[b.Range.End.Paragraph]; ea != eb {
		return ea < eb
	}
	return a.Range.End.Offset < b.Range.End.Offset
}

// Collect adds draft against the current selection and closes the selection
// only on success.
func (s *State) Collect(draft string) (Note, error) {
	if !s.hasSelection {
		return Note{}, errors.New("annotation: select text first")
	}
	note, err := s.add(s.selection, draft)
	if err == nil {
		s.hasSelection, s.selection = false, Range{}
		s.open, s.focusInput = false, false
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
			s.rebuild()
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

// BeginEditing enters inline editing for note id and selects it when present.
func (s *State) BeginEditing(id uint64) bool {
	if s.note(id) == nil {
		return false
	}
	s.editing = id
	s.selected = id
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
	s.location = LocationRequest{ID: id, Source: source}
	return true
}

// MatchesLocation reports whether the active location request targets (id, source).
func (s *State) MatchesLocation(id uint64, source bool) bool {
	return s.location.ID == id && s.location.Source == source
}

// ConsumeLocationIfPlaced clears and consumes the pending location request when
// it targets (id, source), has already been laid out visibly, and has positive bounds.
func (s *State) ConsumeLocationIfPlaced(id uint64, source, hasVisibleBounds bool) bool {
	if s.location.ID == id && s.location.Source == source && s.location.Placed && hasVisibleBounds {
		s.location = LocationRequest{}
		return true
	}
	return false
}

// BeginLocationPlacement resets the Placed flag and returns the unplaced token
// for DrawOver verification.
//
// A Hidden ancestor still builds the target, whose previous bounds can
// be visible. Wait for the requested target's first visible layout.
func (s *State) BeginLocationPlacement() LocationRequest {
	s.location.Placed = false
	return s.location
}

// MarkLocationPlaced marks the pending location request as visibly placed when
// it still matches expected, returning true if the caller should invalidate.
func (s *State) MarkLocationPlaced(expected LocationRequest) bool {
	if s.location != expected {
		return false
	}
	s.location.Placed = true
	return true
}

// ClearClick resets any pending highlight-click gesture on pointer down outside runs.
func (s *State) ClearClick() {
	s.clickPending = false
	s.clickNotes = nil
}

// BeginClick records the pointer-down origin on a paragraph containing annotated runs.
func (s *State) BeginClick(x, y float32) {
	s.clickPending = false
	s.clickNotes = nil
	s.clickX, s.clickY = x, y
}

// ArmClick records the covering note IDs for a pointer-down inside an annotated run.
func (s *State) ArmClick(noteIDs []uint64) {
	s.clickPending = true
	s.clickNotes = noteIDs
}

// EndClick promotes an armed highlight click to ready when the pointer release
// is not canceled and stays within the 4-DIP click-slop radius.
func (s *State) EndClick(x, y float32, canceled bool) {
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
	live := make(map[uint64]struct{}, len(s.notes))
	for _, note := range s.notes {
		live[note.ID] = struct{}{}
	}
	var first, next uint64
	seenSelected := false
	for _, id := range ids {
		if _, ok := live[id]; !ok {
			continue
		}
		if first == 0 {
			first = id
		}
		if seenSelected && next == 0 {
			next = id
			break
		}
		if id == s.selected {
			seenSelected = true
		}
	}
	if seenSelected && next != 0 {
		return next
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
	if s.diffView == mode {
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
	for _, note := range s.notes {
		if note.ID == id {
			return note
		}
	}
	return nil
}
