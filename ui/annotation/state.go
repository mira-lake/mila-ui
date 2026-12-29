package annotation

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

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
	// ID is the monotonic local identifier assigned when the note was added to State.
	ID uint64
	// DocumentID is the host Document.ID to which this note is bound.
	DocumentID string
	// Revision is the host Document.Revision against which Range was recorded.
	Revision string
	// Range is the exact rune range within the bound document.
	Range Range
	// Quote is the verbatim selected document text captured for this note.
	Quote string
	// Comment is the user's annotation comment text.
	Comment string
}

// Feedback is one detached submission snapshot. No request or save happens until
// the host explicitly handles it; positive comments are included verbatim too.
type Feedback struct {
	// DocumentID identifies the document this feedback snapshot targets.
	DocumentID string
	// Revision identifies the source revision this feedback snapshot targets.
	Revision string
	// Notes holds the ordered detached copy of all collected notes.
	Notes []Note
	// Message is the optional overall review comment accompanying Notes.
	Message string
}

type noteUIState struct {
	commentSig *ui.Signal[string]
}

func (u *noteUIState) release() {
	if u == nil {
		return
	}
	u.commentSig = nil
}

// State retains one document's notes, current selection comment and overall
// message. Its zero value is ready to use both off-window and inside mounted
// views; all methods are nil-safe and reactive on their first tracked read.
// State binds on the first Reader call, successful Select, or Reset with a
// document. Keep one per document/window and do not copy after use. All
// mutations run on the owning UI thread; hidden controls keep this state and
// the host owns persistence and sending.
type State struct {
	draft             string
	message           string
	core              annotationcore.State
	doc               *Document
	selectedScratch   []annotationcore.SelectedSpan
	noteUI            map[uint64]*noteUIState
	noteListVer       uint64
	noteIndexVer      uint64
	noteIndexReady    bool
	noteIndex         map[uint64]int
	readers           *readerMount
	noticeVisCount    int
	draftOwner        *ui.Signal[uint64]
	popoverDismissGen uint64
	markerClick       markerClick
	clickMount        uint64
	clickPara         string

	version      uint64
	draftVer     uint64
	messageVer   uint64
	draftGen     uint64
	resetGen     uint64
	locSeq       uint64
	commentVer   uint64
	readerMount  uint64
	reviewMount  uint64
	editingMount uint64

	// Lazily initialized reactive signals (off-window safe).
	// Public read methods observe the committed snapshot via versionSig
	// (plus fine-grained draftVerSig/messageVerSig/commentVerSig for text edits),
	// while draftSig and messageSig synchronize mounted native editors.
	versionSig    *ui.Signal[uint64]
	draftVerSig   *ui.Signal[uint64]
	messageVerSig *ui.Signal[uint64]
	draftSig      *ui.Signal[string]
	messageSig    *ui.Signal[string]
	draftGenSig   *ui.Signal[uint64]
	resetGenSig   *ui.Signal[uint64]
	locSeqSig     *ui.Signal[uint64]
	commentVerSig *ui.Signal[uint64]
	diffViewSig   *ui.Signal[string]
	noticeVisSig  *ui.Signal[bool]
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

func (s *State) noteLookup(noteID uint64) (*annotationcore.NoteRecord, int, bool) {
	if s == nil {
		return nil, 0, false
	}
	recs := s.core.NoteRecords()
	if len(recs) == 0 {
		s.noteIndex = nil
		s.noteIndexVer = s.noteListVer
		s.noteIndexReady = true
		return nil, 0, false
	}
	if !s.noteIndexReady || s.noteIndexVer != s.noteListVer {
		if s.noteIndex == nil {
			s.noteIndex = make(map[uint64]int, len(recs))
		} else {
			clear(s.noteIndex)
		}
		for i, rec := range recs {
			s.noteIndex[rec.ID] = i
		}
		s.noteIndexVer = s.noteListVer
		s.noteIndexReady = true
	}
	idx, ok := s.noteIndex[noteID]
	if !ok || idx < 0 || idx >= len(recs) || recs[idx].ID != noteID {
		return nil, 0, false
	}
	return recs[idx], idx + 1, true
}

func (s *State) versionSignal() *ui.Signal[uint64] {
	if s.versionSig == nil {
		s.versionSig = ui.NewSignal(s.version)
	}
	return s.versionSig
}

func (s *State) draftVerSignal() *ui.Signal[uint64] {
	if s.draftVerSig == nil {
		s.draftVerSig = ui.NewSignal(s.draftVer)
	}
	return s.draftVerSig
}

func (s *State) messageVerSignal() *ui.Signal[uint64] {
	if s.messageVerSig == nil {
		s.messageVerSig = ui.NewSignal(s.messageVer)
	}
	return s.messageVerSig
}

func (s *State) draftSignal() *ui.Signal[string] {
	if s.draftSig == nil {
		s.draftSig = ui.NewSignal(s.draft)
	}
	return s.draftSig
}

func (s *State) messageSignal() *ui.Signal[string] {
	if s.messageSig == nil {
		s.messageSig = ui.NewSignal(s.message)
	}
	return s.messageSig
}

func (s *State) draftGenSignal() *ui.Signal[uint64] {
	if s.draftGenSig == nil {
		s.draftGenSig = ui.NewSignal(s.draftGen)
	}
	return s.draftGenSig
}

func (s *State) resetGenSignal() *ui.Signal[uint64] {
	if s.resetGenSig == nil {
		s.resetGenSig = ui.NewSignal(s.resetGen)
	}
	return s.resetGenSig
}

func (s *State) locSeqSignal() *ui.Signal[uint64] {
	if s.locSeqSig == nil {
		s.locSeqSig = ui.NewSignal(s.locSeq)
	}
	return s.locSeqSig
}

func (s *State) commentVerSignal() *ui.Signal[uint64] {
	if s.commentVerSig == nil {
		s.commentVerSig = ui.NewSignal(s.commentVer)
	}
	return s.commentVerSig
}

func (s *State) diffViewSignal() *ui.Signal[string] {
	if s.diffViewSig == nil {
		s.diffViewSig = ui.NewSignal(s.core.DiffViewMode())
	}
	return s.diffViewSig
}

func (s *State) noticeVisSignal() *ui.Signal[bool] {
	if s.noticeVisSig == nil {
		s.noticeVisSig = ui.NewSignal(s.noticeVisCount > 0)
	}
	return s.noticeVisSig
}

func (s *State) adjustReaderNoticeVisible(vis bool) {
	if s == nil {
		return
	}
	if vis {
		s.noticeVisCount++
	} else if s.noticeVisCount > 0 {
		s.noticeVisCount--
	}
	anyVis := s.noticeVisCount > 0
	s.core.SetReaderNoticeVisible(anyVis)
	if s.noticeVisSig != nil && s.noticeVisSig.Peek() != anyVis {
		s.noticeVisSig.Set(anyVis)
	}
}

func (s *State) clearClick(mountID uint64) {
	if s == nil || (mountID != 0 && s.clickMount != mountID) {
		return
	}
	s.clickMount = 0
	s.clickPara = ""
	s.core.ClearClick()
}

func (s *State) beginClick(mountID uint64, paraID string, x, y float32) {
	if s == nil {
		return
	}
	s.clickMount = mountID
	s.clickPara = paraID
	s.core.BeginClick(x, y)
}

func (s *State) endClick(mountID uint64, paraID string, x, y float32, canceled bool) []uint64 {
	if s == nil {
		return nil
	}
	var ready []uint64
	if s.clickMount == mountID && s.clickPara == paraID {
		s.core.EndClick(x, y, canceled)
		ready = s.core.TakeReadyClick()
	} else {
		s.core.ClearClick()
	}
	s.clickMount = 0
	s.clickPara = ""
	return ready
}

func (s *State) setDiffView(mode string) {
	if s == nil {
		return
	}
	if mode == "" {
		mode = annotationcore.DiffViewDocument
	}
	changed := s.core.SetDiffViewMode(mode)
	if s.diffViewSig != nil && s.diffViewSig.Peek() != mode {
		s.diffViewSig.Set(mode)
	}
	if changed {
		s.bumpVersion()
	}
}

func (s *State) bumpVersion() {
	if s == nil {
		return
	}
	s.version++
	if s.versionSig != nil {
		s.versionSig.Set(s.version)
	}
}

func (s *State) bumpDraftVer() {
	if s == nil {
		return
	}
	s.draftVer++
	if s.draftVerSig != nil {
		s.draftVerSig.Set(s.draftVer)
	}
}

func (s *State) bumpMessageVer() {
	if s == nil {
		return
	}
	s.messageVer++
	if s.messageVerSig != nil {
		s.messageVerSig.Set(s.messageVer)
	}
}

func (s *State) bumpLocSeq() {
	if s == nil {
		return
	}
	s.locSeq++
	if s.locSeqSig != nil {
		s.locSeqSig.Set(s.locSeq)
	}
}

func (s *State) bumpCommentVer() {
	if s == nil {
		return
	}
	s.commentVer++
	if s.commentVerSig != nil {
		s.commentVerSig.Set(s.commentVer)
	}
}

func (s *State) syncEditorDraft(text string) {
	if s.draftSig != nil && s.draftSig.Peek() != text {
		s.draftSig.Set(text)
	}
}

func (s *State) syncEditorMessage(text string) {
	if s.messageSig != nil && s.messageSig.Peek() != text {
		s.messageSig.Set(text)
	}
}

func (s *State) applyDraft(text string) {
	if s == nil {
		return
	}
	if s.draft == text {
		s.syncEditorDraft(text)
		return
	}
	s.draft = text
	s.syncEditorDraft(text)
	s.bumpDraftVer()
}

func (s *State) applyMessage(text string) {
	if s == nil {
		return
	}
	if s.message == text {
		s.syncEditorMessage(text)
		return
	}
	s.message = text
	s.syncEditorMessage(text)
	s.bumpMessageVer()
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

func (s *State) commentSignalFor(id uint64, initial string) *ui.Signal[string] {
	u := s.noteUIFor(id)
	if u.commentSig == nil {
		u.commentSig = ui.NewSignal(initial)
	}
	return u.commentSig
}

// Draft returns the current uncollected selection comment text.
func (s *State) Draft() string {
	if s == nil {
		return ""
	}
	_ = s.versionSignal().Get()
	_ = s.draftVerSignal().Get()
	return s.draft
}

// SetDraft replaces the current uncollected selection comment text.
func (s *State) SetDraft(text string) {
	s.applyDraft(text)
}

// Message returns the current overall feedback message.
func (s *State) Message() string {
	if s == nil {
		return ""
	}
	_ = s.versionSignal().Get()
	_ = s.messageVerSignal().Get()
	return s.message
}

// SetMessage replaces the current overall feedback message. Each run of
// invalid UTF-8 bytes is replaced with one U+FFFD replacement character.
func (s *State) SetMessage(text string) {
	s.applyMessage(strings.ToValidUTF8(text, "\uFFFD"))
}

// SelectedID returns the currently selected note ID, or zero when none.
func (s *State) SelectedID() uint64 {
	if s == nil {
		return 0
	}
	_ = s.versionSignal().Get()
	return s.core.SelectedID()
}

// HasSelection reports whether an uncollected selection input is currently open.
func (s *State) HasSelection() bool {
	if s == nil {
		return false
	}
	_ = s.versionSignal().Get()
	return s.core.HasOpenSelection()
}

// Reset explicitly replaces the current document and clears its notes/inputs.
// Passing nil unbinds it. A later reader may bind another document. No history,
// backup draft or automatic quote search is retained.
func (s *State) Reset(d *Document) {
	if s == nil {
		return
	}
	if !d.valid() {
		d = nil
	}
	for id, u := range s.noteUI {
		u.release()
		delete(s.noteUI, id)
	}
	s.noteIndex = nil
	s.noteIndexReady = false
	s.noteListVer++
	s.markerClick = markerClick{}
	s.doc = d
	s.draft = ""
	s.message = ""
	s.editingMount = 0
	s.popoverDismissGen = 0
	s.clickMount = 0
	s.clickPara = ""
	clear(s.selectedScratch[:cap(s.selectedScratch)])
	s.selectedScratch = s.selectedScratch[:0]
	s.core.Reset(d.coreDoc())
	s.chooseDraftOwner(0)
	s.resetGen++
	s.draftGen++
	s.version++

	if s.diffViewSig != nil && s.diffViewSig.Peek() != annotationcore.DiffViewDocument {
		s.diffViewSig.Set(annotationcore.DiffViewDocument)
	}
	s.syncEditorDraft("")
	s.syncEditorMessage("")
	if s.resetGenSig != nil {
		s.resetGenSig.Set(s.resetGen)
	}
	if s.draftGenSig != nil {
		s.draftGenSig.Set(s.draftGen)
	}
	if s.versionSig != nil {
		s.versionSig.Set(s.version)
	}
}

// Notes returns a detached copy in document order. Equal ranges keep collection
// order; displayed numbers may change when another note is inserted or removed.
func (s *State) Notes() []Note {
	if s == nil {
		return nil
	}
	_ = s.versionSignal().Get()
	_ = s.commentVerSignal().Get()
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
	return s.selectFrom(0, d, r)
}

func (s *State) selectFrom(mountID uint64, d *Document, r Range) error {
	if s == nil {
		return errors.New("annotation: state is required")
	}
	if err := s.core.Select(d.coreDoc(), toCoreRange(r)); err != nil {
		return mapCoreErr(err)
	}
	if s.doc == nil {
		s.doc = d
	}
	s.popoverDismissGen = 0
	s.draft = ""
	s.draftGen++
	s.version++
	s.syncEditorDraft("")
	s.chooseDraftOwner(mountID)
	if s.readers != nil && s.draftOwner.Peek() == 0 {
		s.core.ClearFocusInput()
	}
	if s.draftGenSig != nil {
		s.draftGenSig.Set(s.draftGen)
	}
	if s.versionSig != nil {
		s.versionSig.Set(s.version)
	}
	return nil
}

// Cancel closes the uncollected selection comment. Existing notes and the overall
// message remain with this document.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	wasOpen := s.core.HasOpenSelection()
	hadDraft := s.draft != ""
	s.popoverDismissGen = 0
	s.draft = ""
	s.core.Cancel()
	s.chooseDraftOwner(0)
	if wasOpen || hadDraft {
		s.draftGen++
		s.version++
		s.syncEditorDraft("")
		if s.draftGenSig != nil {
			s.draftGenSig.Set(s.draftGen)
		}
		if s.versionSig != nil {
			s.versionSig.Set(s.version)
		}
	}
}

// Add collects a nonblank comment against the bound document, without opening
// a selection input, saving or sending. It supports overlapping and
// cross-paragraph ranges and keeps review/feedback in document order without
// changing existing IDs.
func (s *State) Add(r Range, comment string) (Note, error) {
	if s == nil {
		return Note{}, errors.New("annotation: state is required")
	}
	note, err := s.core.Add(toCoreRange(r), comment)
	if err != nil {
		return Note{}, err
	}
	s.noteListVer++
	s.bumpVersion()
	return fromCoreNote(note), nil
}

// Collect adds the current selection comment and closes its input only on success.
func (s *State) Collect() (Note, error) {
	if s == nil {
		return Note{}, errors.New("annotation: state is required")
	}
	note, err := s.core.Collect(s.draft)
	if err != nil {
		return Note{}, err
	}
	s.noteListVer++
	s.chooseDraftOwner(0)
	s.popoverDismissGen = 0
	s.draft = ""
	s.draftGen++
	s.version++
	s.syncEditorDraft("")
	if s.draftGenSig != nil {
		s.draftGenSig.Set(s.draftGen)
	}
	if s.versionSig != nil {
		s.versionSig.Set(s.version)
	}
	return fromCoreNote(note), nil
}

// Update replaces one current comment, including with blank text while editing.
// Blank comments remain editable and are omitted from Feedback until filled.
func (s *State) Update(id uint64, comment string) bool {
	return s.applyNoteComment(id, comment)
}

func (s *State) applyNoteComment(id uint64, comment string) bool {
	if s == nil || !utf8.ValidString(comment) {
		return false
	}
	rec, _, ok := s.noteLookup(id)
	if !ok {
		return false
	}
	if rec.Comment == comment {
		if u := s.noteUI[id]; u != nil && u.commentSig != nil && u.commentSig.Peek() != comment {
			u.commentSig.Set(comment)
		}
		return true
	}
	if !s.core.Update(id, comment) {
		return false
	}
	if u := s.noteUI[id]; u != nil && u.commentSig != nil && u.commentSig.Peek() != comment {
		u.commentSig.Set(comment)
	}
	s.bumpCommentVer()
	return true
}

// Remove deletes one note and its source highlight without renumbering its ID.
func (s *State) Remove(id uint64) bool {
	if s == nil {
		return false
	}
	if !s.core.Remove(id) {
		return false
	}
	if s.markerClick.noteID == id {
		s.markerClick = markerClick{}
	}
	if u := s.noteUI[id]; u != nil {
		u.release()
		delete(s.noteUI, id)
	}
	if s.core.EditingID() == 0 {
		s.editingMount = 0
	}
	s.noteListVer++
	s.bumpVersion()
	return true
}

// LocateSource selects a note and requests its source marker in Reader. It does
// not replace the current draft or change document content.
func (s *State) LocateSource(id uint64) bool {
	if s == nil {
		return false
	}
	if !s.core.LocateSource(id) {
		return false
	}
	s.bumpLocSeq()
	s.bumpVersion()
	return true
}

// LocateNote selects a note and requests its quote in Review.
func (s *State) LocateNote(id uint64) bool {
	if s == nil {
		return false
	}
	if !s.core.LocateNote(id) {
		return false
	}
	s.bumpLocSeq()
	s.bumpVersion()
	return true
}

func (s *State) toggleExpanded(id uint64) bool {
	if s == nil || !s.core.ToggleExpanded(id) {
		return false
	}
	s.bumpVersion()
	return true
}

func (s *State) isEditingFor(noteID, mountID uint64) bool {
	return s != nil && s.core.EditingID() == noteID && (s.editingMount == 0 || s.editingMount == mountID)
}

func (s *State) beginEditingFor(id, mountID uint64) bool {
	if s == nil || !s.core.BeginEditing(id) {
		return false
	}
	s.editingMount = mountID
	s.bumpVersion()
	return true
}

func (s *State) finishEditing() {
	s.finishEditingFor(0)
}

func (s *State) finishEditingFor(mountID uint64) {
	if s == nil {
		return
	}
	if mountID != 0 && s.editingMount != 0 && s.editingMount != mountID {
		return
	}
	if prev := s.core.FinishEditing(); prev != 0 {
		s.editingMount = 0
		s.bumpVersion()
	}
}

func (s *State) syncReaderDocument(next *Document) bool {
	if s == nil || !next.valid() {
		return false
	}
	prevBound := s.core.HasDocument()
	prevDoc := s.doc
	cur := s.core.SyncDocument(next.coreDoc())
	if cur && s.doc != next {
		s.doc = next
	}
	return (!prevBound && cur) || prevDoc != s.doc
}

// Feedback snapshots nonblank notes and the overall message for this exact
// document. It rejects an empty submission or changed source, and leaves all
// edits intact. The host decides when a real receipt permits clearing them.
func (s *State) Feedback(current *Document) (Feedback, error) {
	if s == nil {
		return Feedback{}, errors.New("annotation: state is required")
	}
	_ = s.versionSignal().Get()
	_ = s.commentVerSignal().Get()
	_ = s.messageVerSignal().Get()
	f, err := s.core.Feedback(current.coreDoc(), s.message)
	if err != nil {
		return Feedback{}, mapCoreErr(err)
	}
	return fromCoreFeedback(f), nil
}

func (s *State) mountReader(r *readerMount) uint64 {
	if s.draftOwner == nil {
		s.draftOwner = ui.NewSignal(uint64(0)).OwnedWrite()
	}
	s.readerMount++
	r.nextReader = s.readers
	s.readers = r
	return s.readerMount
}

// A preselected draft can wait for its first permission result only
// when a visible reader already has the matching document.
func (s *State) deferPermissionFocus() {
	waiting := false
	for r := s.readers; r != nil; r = r.nextReader {
		gate := r.gate.Peek()
		if !r.alive || !gate.CanAnimate() || !r.pending.Peek() || !r.anchorVisible(gate.BeforeLayout) {
			continue
		}
		if sourcesReady(func() bool {
			doc := r.docMemo.Get()
			return doc.valid() && s.core.SameDocument(doc.coreDoc())
		}) {
			r.waitFocusGen = s.draftGen
			waiting = true
		}
	}
	if !waiting {
		s.core.ClearFocusInput()
	}
}

func (r *readerMount) anchorVisible(beforeLayout bool) bool {
	if beforeLayout {
		return true
	}
	entry := r.pickDraftAnchorEntry()
	return entry.inView == nil || entry.inView.Peek()
}

// Only a visible editor may displace a refreshing owner. Keep an
// offscreen anchor as a last resort without queuing focus for later.
func (s *State) chooseDraftOwner(preferred uint64) {
	if s.draftOwner == nil {
		return
	}
	if !s.core.HasOpenSelection() {
		s.draftOwner.Set(0)
		return
	}
	var owner *readerMount
	var offscreen, pending uint64
	var deferred, ownerWaited bool
	for r := s.readers; r != nil; r = r.nextReader {
		gate := r.gate.Peek()
		// An initially suspended document has no content to lay out yet.
		if !r.scope.Valid() {
			gate.BeforeLayout = true
		}
		waitingFocus := r.waitFocusGen == s.draftGen
		deferred = deferred || waitingFocus
		if !r.alive || !gate.CanAnimate() {
			if waitingFocus {
				r.waitFocusGen = 0
				s.core.ClearFocusInput()
			}
			continue
		}
		ready, waiting := r.draftAccess()
		visible := r.anchorVisible(gate.BeforeLayout)
		if waitingFocus && (!visible || !waiting) {
			r.waitFocusGen = 0
			if !visible || !ready {
				s.core.ClearFocusInput()
			}
		}
		switch {
		case ready && visible:
			if owner == nil || owner.mountID != preferred {
				owner, ownerWaited = r, waitingFocus
			}
		case waiting && r.mountID == s.draftOwner.Peek():
			pending = r.mountID
		case ready:
			if offscreen == 0 || offscreen != preferred {
				offscreen = r.mountID
			}
		}
	}
	if owner != nil {
		// Only the first permission result can consume a delayed request.
		// A different reader unlocking in the meantime cannot inherit it.
		if deferred && (!ownerWaited || owner.c.FocusInOverlay() || ui.Untrack(owner.c.Root().FocusWithin)) {
			s.core.ClearFocusInput()
		}
		s.draftOwner.Set(owner.mountID)
		return
	}
	if s.draftOwner.Peek() != 0 || offscreen != 0 {
		s.core.ClearFocusInput()
	}
	if pending != 0 {
		s.draftOwner.Set(pending)
	} else {
		s.draftOwner.Set(offscreen)
	}
}

func (s *State) clearReaderDocument(mountID uint64) {
	if s == nil {
		return
	}
	s.clearClick(mountID)
	if s.readers == nil || s.readers.nextReader == nil {
		s.core.UnmountReader()
		s.bumpVersion()
	}
}

func (s *State) unmountReader(r *readerMount) {
	if s == nil {
		return
	}
	for pp := &s.readers; *pp != nil; pp = &(*pp).nextReader {
		if *pp == r {
			*pp = r.nextReader
			r.nextReader = nil
			break
		}
	}
	if r.waitFocusGen == s.draftGen {
		s.core.ClearFocusInput()
	}
	s.clearClick(r.mountID)
	s.chooseDraftOwner(s.draftOwner.Peek())
	if s.readers == nil {
		s.core.UnmountReader()
		s.bumpVersion()
	}
}
