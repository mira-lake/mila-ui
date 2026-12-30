package codeeditor

import (
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/filetree"
	markdownpkg "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/status"
)

// FileContent describes the completeness or failure of host-read file content.
// The zero value, FileWaiting, means no read result has been adopted yet.
type FileContent int

const (
	// FileWaiting reports that no host read result has been adopted yet.
	FileWaiting FileContent = iota
	// FileComplete reports complete file content ready for viewing or editing.
	FileComplete
	// FilePartial reports truncated or incomplete content that stays read-only.
	FilePartial
	// FileMissing reports that the target file was not found.
	FileMissing
	// FileDenied reports that access to the target file was refused.
	FileDenied
	// FileUnsupported reports a format that cannot be edited as text.
	FileUnsupported
	// FileReadFailed reports a transient or I/O read failure.
	FileReadFailed
)

// FileSnapshot is host-read disk content, never the editor's normalized buffer.
// Encoding is UTF-8 for editable text. Outside is an explicit read-only grant.
type FileSnapshot struct {
	// Ref identifies the host file this snapshot was read from.
	Ref filetree.FileRef
	// Version is the host-assigned revision token used for optimistic concurrency checks.
	Version string
	// Text holds the verbatim host-read text content for text, code, or Markdown files.
	Text string
	// Language names the syntax language identifier for code highlighting.
	Language string
	// Encoding names the source character encoding (UTF-8 is required for editing).
	Encoding string
	// Detail carries optional host-supplied status or diagnostic context for this read.
	Detail string
	// Kind classifies the content as markdown, text, code, image, or an opaque host-defined format.
	Kind string
	// State reports whether the read completed, was partial, failed, or is unsupported.
	State FileContent
	// Writable reports whether the host permits saving edits back to this file.
	Writable bool
	// Outside reports that the file lies outside the primary workspace under a read-only grant.
	Outside bool
}

// FileRead identifies one read attempt for the original document and window.
// Return it unchanged to that FileDocument.ApplyRead on the owning UI thread.
type FileRead struct {
	// Ref identifies the file being read.
	Ref filetree.FileRef
	// Request is the unique monotonic token matching this read attempt.
	Request uint64
}

// FileSave freezes a write intent: original reference, expected disk version,
// request ID and submitted bytes. The host performs the version-checked write
// and returns this unchanged token to the original document's ApplySave.
type FileSave struct {
	// Ref identifies the target file for this write intent.
	Ref filetree.FileRef
	// Version is the expected disk version checked by the host before writing.
	Version string
	// Request is the unique monotonic token matching this save attempt.
	Request uint64
	// Text is the frozen wire-encoded text payload (preserving CRLF when detected) to write.
	Text string
}

// FileSaveReply is the host's write receipt, not an optimistic UI result.
// Confirmed requires a new, nonempty authoritative Version; SaveUnknown retains
// the original request for reconciliation. Conflict optionally supplies observed disk content.
type FileSaveReply struct {
	// State reports the authoritative write outcome (Confirmed, SaveFailed, or SaveUnknown).
	State status.SaveState
	// Version is the new authoritative disk version returned when State is status.Confirmed.
	Version string
	// Detail carries optional host-supplied diagnostic or error details.
	Detail string
	// Conflict is the actual newly observed disk snapshot, when available.
	Conflict *FileSnapshot
}

// FileDocument owns modes, native undo/scroll, disk and draft for one open item.
// Initialize it with NewFileDocument; the zero value has no native buffers and
// cannot adopt file content. All methods run on the original UI thread; publish
// host replies in the original Window.Update, even after switching tabs. Editor
// owns the draft. Code owns the read-only source buffer addressed by Locate.
type FileDocument struct {
	// Ref identifies the open file owned by this document.
	Ref filetree.FileRef
	// Disk holds the latest adopted host FileSnapshot.
	Disk FileSnapshot
	// Editor holds the editable native editor state and undo history for the active draft.
	Editor editor.State
	// Code holds the read-only source view state targeted by Locate.
	Code editor.State
	// Markdown holds native Markdown rendering options for rendered Markdown previews.
	Markdown markdown.Options
	// RenderScroll retains scroll position for the rendered Markdown view.
	RenderScroll ui.ScrollState
	// Mode holds the current display mode label (localized via ModeText when untouched).
	Mode string
	// Feedback reports the current save lifecycle state.
	Feedback status.SaveState
	// Detail holds the current save or status detail message.
	Detail string
	// ReadError holds the host diagnostic message when the latest read failed.
	ReadError string
	// ReadOnlyReason explains why editing is disabled (localized via ReadOnlyText when untouched).
	ReadOnlyReason string
	// LocationFeedback reports the outcome of the latest Locate call (localized via LocationText when untouched).
	LocationFeedback string
	// Conflict retains the latest conflicting disk snapshot observed during save or refresh.
	Conflict                                                   *FileSnapshot
	modeMessage, reasonMessage, detailMessage, locationMessage documentMessage
	metadataReason                                             documentKey
	baseline                                                   string
	dirtyBuffer                                                *editor.Buffer
	dirtyVersion                                               uint64
	dirty                                                      bool
	crlf                                                       bool
	lastLocation                                               FileLocation
	lifecycle                                                  uint64
	read                                                       FileRead
	saving                                                     FileSave
	closed                                                     bool
	revision                                                   *ui.Signal[uint64]
}

type documentKey string

const (
	docReading         documentKey = "fileDocumentReading"
	docUnknownVersion  documentKey = "fileDocumentUnknownVersion"
	docIncomplete      documentKey = "fileDocumentIncomplete"
	docUnsupported     documentKey = "fileDocumentUnsupported"
	docOutside         documentKey = "fileDocumentOutside"
	docReadOnly        documentKey = "fileDocumentReadOnly"
	docEncoding        documentKey = "fileDocumentEncoding"
	docLineEndings     documentKey = "fileDocumentLineEndings"
	docConflict        documentKey = "fileDocumentConflict"
	docLocationChanged documentKey = "fileDocumentLocationChanged"
	docLocationInvalid documentKey = "fileDocumentLocationInvalid"
	docLocationRange   documentKey = "fileDocumentLocationRange"
	docSource          documentKey = "fileDocumentSource"
	docLocated         documentKey = "fileDocumentLocated"
)

// Keep the public field's original value so a host replacement takes precedence.
type documentMessage struct {
	key      documentKey
	original string
	id       string
}

func (m *documentMessage) set(field *string, key documentKey, id string) {
	*m = documentMessage{key: key, id: id}
	m.original = m.format("")
	*field = m.original
}

func (m documentMessage) format(locale string) string {
	if m.key == "" {
		return ""
	}
	var args map[string]any
	if m.key == docLocated {
		args = map[string]any{"id": m.id}
	}
	return i18n.TextFor(locale, string(m.key), args)
}

func (m documentMessage) display(locale, field string) string {
	if m.key == "" || field != m.original {
		return field
	}
	return m.format(locale)
}

// ModeText returns the mode label in the given locale, preserving host text.
func (d *FileDocument) ModeText(locale string) string {
	d.Revision()
	return d.modeMessage.display(locale, d.Mode)
}

// ReadOnlyText returns the read-only reason in the given locale, preserving host text.
func (d *FileDocument) ReadOnlyText(locale string) string {
	d.Revision()
	return d.reasonMessage.display(locale, d.ReadOnlyReason)
}

// DetailText returns the read or save detail in the given locale, preserving host text.
func (d *FileDocument) DetailText(locale string) string {
	d.Revision()
	return d.detailMessage.display(locale, d.Detail)
}

// LocationText returns the location feedback in the given locale, preserving host text.
func (d *FileDocument) LocationText(locale string) string {
	d.Revision()
	return d.locationMessage.display(locale, d.LocationFeedback)
}

// Request IDs distinguish different open instances of the same file reference.
var fileRequestID atomic.Uint64

// NewFileDocument initializes independent editable/source buffers and reading
// options for ref. Retain the returned owner for this file/window; do not
// recreate it while rendering or retarget its Ref to a different file.
func NewFileDocument(ref filetree.FileRef) *FileDocument {
	d := &FileDocument{Ref: ref, Disk: FileSnapshot{Ref: ref}, Markdown: markdownpkg.ReadingMarkdown(), revision: ui.NewSignal(uint64(0))}
	d.metadataReason = fileMetadataReason(d.Disk)
	d.modeMessage.set(&d.Mode, docReading, "")
	d.Editor = editor.State{Buffer: editor.NewBuffer(""), KeepScrollbars: true, NoScrollPastEnd: true}
	d.Code = editor.State{Buffer: editor.NewBuffer(""), ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true}
	return d
}

// Revision tracks document changes in bindings, including read and save
// receipts, discard, location and close. Use Editor.Version for text edits.
// After directly changing public fields call Refresh on the UI thread.
func (d *FileDocument) Revision() uint64 {
	if d.revision == nil {
		return 0
	}
	return d.revision.Get()
}

// Refresh publishes host changes to document fields. Pass Revision as
// Options.Revision to update an editor bound to this document.
func (d *FileDocument) Refresh() {
	// Recheck the file text only when a metadata restriction changes.
	if reason := fileMetadataReason(d.Disk); reason != d.metadataReason {
		d.metadataReason = reason
		override := d.ReadOnlyReason
		custom := override != "" && override != d.reasonMessage.original
		d.reasonMessage.set(&d.ReadOnlyReason, fileTextReason(d.Disk), "")
		if custom {
			// Even identical text belongs to the host until it clears the restriction.
			d.reasonMessage.original = ""
			d.ReadOnlyReason = override
		}
	}
	if d.revision != nil {
		d.revision.Set(d.revision.Peek() + 1)
	}
}

// BeginRead supersedes the previous read attempt and returns a token for the
// host's next read. It performs no I/O or cancellation of host work. Return the
// snapshot through ApplyRead. A closed or uninitialized document returns a zero token.
func (d *FileDocument) BeginRead() FileRead {
	if d.closed || d.Code.Buffer == nil {
		return FileRead{}
	}
	d.lifecycle++
	d.read = FileRead{Ref: d.Ref, Request: fileRequestID.Add(1)}
	return d.read
}

// CancelRead invalidates pending reading without cancelling a save or clearing draft.
func (d *FileDocument) CancelRead() {
	if d == nil || d.closed {
		return
	}
	d.lifecycle++
	d.read = FileRead{}
}

// Dirty reports whether the current normalized editor text differs from the
// last adopted or confirmed baseline. It does not inspect the filesystem.
func (d *FileDocument) Dirty() bool {
	d.Revision()
	if d.Editor.Buffer != nil {
		d.Editor.Version()
	}
	return d.dirtyNow()
}

func (d *FileDocument) dirtyNow() bool {
	buffer := d.Editor.Buffer
	if buffer == nil {
		return false
	}
	version := buffer.Version()
	if buffer != d.dirtyBuffer || version != d.dirtyVersion {
		d.dirty = !codechrome.BufferTextEquals(buffer, d.baseline)
		d.dirtyBuffer, d.dirtyVersion = buffer, version
	}
	return d.dirty
}

// Protected reports whether a local draft, active save or unknown save outcome
// prevents a read from automatically replacing the editor buffer.
func (d *FileDocument) Protected() bool {
	return d.Dirty() || d.composingDraft() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown
}

// Provisional text can match the baseline even when the selection it
// replaced was dirty. Compare against the current baseline, since a save
// can finish while the input method is open.
func (d *FileDocument) composingDraft() bool {
	peerMarks.Get()
	for st, v := range mounted {
		if st.Buffer != d.Editor.Buffer || !st.Composing() {
			continue
		}
		if v.beforeBuffer != st.Buffer || !codechrome.SnapshotTextEquals(v.beforeMark, d.baseline) {
			return true
		}
	}
	return false
}

// Editable reports whether the adopted file is complete, writable UTF-8 text
// without a read-only reason and the document is open. Editing can continue
// during a save; BeginSave independently prevents duplicate or unresolved writes.
func (d *FileDocument) Editable() bool {
	d.Revision()
	return d.editableNow()
}

func (d *FileDocument) editableNow() bool {
	return fileMetadataReason(d.Disk) == "" && d.reasonMessage.key == "" && d.ReadOnlyReason == "" && !d.closed
}

func fileMetadataReason(s FileSnapshot) documentKey {
	switch {
	case s.Version == "":
		return docUnknownVersion
	case s.State != FileComplete:
		return docIncomplete
	case s.Kind != "text" && s.Kind != "code" && s.Kind != "markdown":
		return docUnsupported
	case s.Outside:
		return docOutside
	case !s.Writable:
		return docReadOnly
	case s.Encoding != "UTF-8":
		return docEncoding
	}
	return ""
}

func fileTextReason(s FileSnapshot) documentKey {
	if reason := fileMetadataReason(s); reason != "" {
		return reason
	}
	if !validFileText(s.Text) {
		return docEncoding
	}
	lf := strings.ReplaceAll(s.Text, "\r\n", "")
	if strings.ContainsRune(lf, '\r') || (strings.Contains(s.Text, "\r\n") && strings.ContainsRune(lf, '\n')) {
		return docLineEndings
	}
	return ""
}

var fileLineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func validFileText(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

func (d *FileDocument) setDisk(s FileSnapshot) {
	d.Disk = s
	d.metadataReason = fileMetadataReason(s)
	d.reasonMessage.set(&d.ReadOnlyReason, fileTextReason(s), "")
	lang := editor.LanguageNamed(s.Language)
	d.Editor.Buffer.SetLanguage(lang)
	d.Code.Buffer.SetLanguage(lang)
}

// A shared view can own the native mark. Blurring it may synchronously
// close this document, replace its buffers or begin a newer read.
func (d *FileDocument) endInput() bool {
	buf, code := d.Editor.Buffer, d.Code.Buffer
	// A newer request can finish or be canceled during blur and leave
	// the same disk contents. Display-only refreshes do not supersede it.
	lifecycle := d.lifecycle
	for st, v := range mounted {
		if st.Buffer != buf {
			continue
		}
		v.endComposition(false)
		if d.lifecycle != lifecycle || d.Editor.Buffer != buf || d.Code.Buffer != code {
			return false
		}
	}
	return true
}

func (d *FileDocument) adopt(s FileSnapshot, discard bool) {
	d.detailMessage.set(&d.Detail, "", "")
	// A refresh of our just-confirmed single-line text has no line ending
	// to observe. Keep the convention used for that version's write.
	if s.Version != d.Disk.Version || s.Text != d.Disk.Text || s.State != d.Disk.State {
		d.invalidateLocation()
		d.crlf = strings.Contains(s.Text, "\r\n")
	}
	d.setDisk(s)
	d.ReadError = ""
	normalized := fileLineEndings.Replace(s.Text)
	reload := !codechrome.BufferTextEquals(d.Editor.Buffer, normalized)
	if discard || reload {
		if mounted[&d.Editor] == nil && d.Editor.Buffer != nil {
			codechrome.ReleaseDetachedMark(&d.Editor)
			d.Editor.ShowCompletions(0, nil)
		}
		for st, v := range mounted {
			if st.Buffer == d.Editor.Buffer {
				v.closeCompletion()
			}
		}
	}
	// Reset notifies edit listeners synchronously. Publish the new baseline first.
	d.dirtyBuffer = nil
	d.baseline = normalized
	d.Feedback = status.Unchanged
	d.Conflict = nil
	if reload {
		d.Editor.Buffer.Reset(s.Text)
	}
	if !codechrome.BufferTextEquals(d.Code.Buffer, normalized) {
		d.Code.Buffer.Reset(s.Text)
	}
}

// ApplyRead rejects late identities; failed refresh keeps the prior disk and draft.
// Protected content receives a conflict observation without replacing its buffer.
func (d *FileDocument) ApplyRead(t FileRead, s FileSnapshot) bool {
	if d.closed || t.Request == 0 || t != d.read || t.Ref != d.Ref || s.Ref != d.Ref {
		return false
	}
	d.lifecycle++
	d.read = FileRead{}

	if s.State == FileReadFailed {
		d.ReadError = s.Detail
		if d.Disk.State == FileWaiting {
			d.Disk = s
		}
		d.Refresh()
		return true
	}
	protected := ui.Untrack(func() bool { return d.Protected() })
	if !protected && s != d.Disk {
		if !d.endInput() {
			return false
		}
		// A new local edit during blur still needs the conflict receipt.
		protected = ui.Untrack(func() bool { return d.Protected() })
	}
	if protected {
		d.ReadError = ""
		if s.Version == d.Disk.Version && s.Text == d.Disk.Text && s.State == d.Disk.State {
			d.setDisk(s)
			if d.Conflict != nil {
				d.Conflict = nil
				d.detailMessage.set(&d.Detail, "", "")
			}
			d.Refresh()
			return true
		}
		d.Conflict = &s
		d.detailMessage.set(&d.Detail, docConflict, "")
		d.Refresh()
		return true
	}
	d.adopt(s, false)
	d.Refresh()
	return true
}

// BeginSave freezes the current draft and expected disk version, entering Saving.
// It returns false for an uneditable or unchanged file, a pending/unknown save,
// an unresolved disk conflict, active composition or invalid draft text.
// The host owns I/O; later typing stays local.
// Submitted bytes preserve the adopted file's CRLF convention when present.
func (d *FileDocument) BeginSave() (FileSave, bool) {
	if !d.editableNow() || ui.Untrack(func() bool { return bufferComposing(&d.Editor) }) || !d.dirtyNow() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown || d.Conflict != nil {
		return FileSave{}, false
	}
	d.lifecycle++
	text := d.Editor.Buffer.String()
	if !validFileText(text) {
		d.Feedback = status.SaveFailed
		d.detailMessage.set(&d.Detail, docEncoding, "")
		d.Refresh()
		return FileSave{}, false
	}
	if d.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	d.saving = FileSave{Ref: d.Ref, Version: d.Disk.Version, Request: fileRequestID.Add(1), Text: text}
	d.Feedback = status.Saving
	d.detailMessage.set(&d.Detail, "", "")
	defer d.Refresh()
	return d.saving, true
}

// ApplySave confirms only the frozen bytes. It never resets the editor or undo.
// A confirmation invalidates reads begun before it; a later refresh must begin
// a new read. Already observed external conflicts remain available. Unknown
// retains this same request for explicit host reconciliation.
func (d *FileDocument) ApplySave(t FileSave, r FileSaveReply) bool {
	if d.closed || t.Request == 0 || t != d.saving || t.Ref != d.Ref || (d.Feedback != status.Saving && d.Feedback != status.SaveUnknown) {
		return false
	}
	if r.State != status.Confirmed && r.State != status.SaveFailed && r.State != status.SaveUnknown {
		return false
	}
	if r.State == status.Confirmed && (r.Version == "" || r.Version == t.Version) {
		return false
	}
	d.lifecycle++
	defer d.Refresh()
	if r.State != status.SaveUnknown {
		d.saving = FileSave{}
	}
	d.Feedback = r.State
	d.detailMessage = documentMessage{}
	d.Detail = r.Detail
	if r.Conflict != nil && r.Conflict.Ref == d.Ref {
		d.CancelRead()
		s := *r.Conflict
		d.Conflict = &s
	}
	if r.State == status.Confirmed {
		d.invalidateLocation()
		// Any read already in flight may have observed disk before this write.
		// A refresh begun after confirmation gets a new token; observations
		// already applied below remain available for conflict reconciliation.
		d.CancelRead()
		// An explicit refresh may observe this exact write before its receipt.
		// Adopt only that confirmed observation; a later external version stays.
		if observed := d.Conflict; observed != nil && observed.Ref == d.Ref && observed.State == FileComplete && observed.Version == r.Version && observed.Text == t.Text {
			d.setDisk(*observed)
			d.Conflict = nil
		}
		d.Disk.Text = t.Text
		d.Disk.Version = r.Version
		d.dirtyBuffer = nil
		d.baseline = fileLineEndings.Replace(t.Text)
		if d.dirtyNow() {
			d.Feedback = status.Unsaved
		}
		// A listener can start saving a newer draft during Reset.
		d.Code.Buffer.Reset(t.Text)
	}
	return true
}

// PendingSave returns the retained write request and whether its outcome is
// unknown and needs explicit host reconciliation. The boolean is false during
// ordinary Saving; it is not a general in-flight indicator.
func (d *FileDocument) PendingSave() (FileSave, bool) {
	d.Revision()
	return d.saving, d.saving.Request != 0 && d.Feedback == status.SaveUnknown
}

// Discard is an explicit user action on an open document, unavailable during
// unresolved writes. It adopts Conflict when available, otherwise Disk, and
// synchronizes both buffers and their baseline before clearing Conflict.
func (d *FileDocument) Discard() bool {
	if d.closed || d.Code.Buffer == nil || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown {
		return false
	}
	d.lifecycle++
	s := d.Disk
	if d.Conflict != nil {
		s = *d.Conflict
	}
	version := d.Editor.Buffer.Version()
	if !d.endInput() || d.Editor.Buffer.Version() != version {
		return false
	}
	d.adopt(s, true)
	d.Refresh()
	return true
}

// Close permanently disposes this document and invalidates its read and save
// receipts; a closed document cannot be reused. It does not cancel host I/O or
// resolve an unknown write. The host handles leave/save guards before closing
// and releases this owner to reclaim retained buffers. Safe on a nil receiver
// and idempotent.
func (d *FileDocument) Close() {
	if d == nil || d.closed {
		return
	}
	d.lifecycle++
	d.closed = true
	d.read = FileRead{}
	d.saving = FileSave{}
	d.Refresh()
}

// FileLocation uses one-based lines and Unicode scalar columns, not byte columns.
// It positions the native source caret once; range highlighting is not supplied.
type FileLocation struct {
	// Ref identifies the target file matching FileDocument.Ref.
	Ref filetree.FileRef
	// Version must match FileDocument.Disk.Version for Locate to succeed.
	Version string
	// ID uniquely names the location request displayed in LocationFeedback.
	ID string
	// Line is the 1-based line number in the source buffer.
	Line int
	// Column is the 1-based Unicode scalar column offset within Line.
	Column int
}

func (d *FileDocument) invalidateLocation() {
	if d.lastLocation.ID != "" {
		d.lastLocation = FileLocation{}
		d.locationMessage.set(&d.LocationFeedback, docLocationChanged, "")
	}
}

// Locate selects source mode and moves its caret to the requested location.
// Repeating the same location in the same snapshot preserves the user's mode
// and caret. After a new read version or confirmed write, locate explicitly.
// A nil or closed document returns false without mutating feedback or revision.
// Mismatched file/version, incomplete content, or out-of-range one-based
// line/Unicode column returns false and updates LocationFeedback.
func (d *FileDocument) Locate(l FileLocation) bool {
	if d == nil || d.closed {
		return false
	}
	defer d.Refresh()
	if l.ID == "" || l.Ref != d.Ref || l.Version != d.Disk.Version || d.Disk.State != FileComplete {
		d.locationMessage.set(&d.LocationFeedback, docLocationInvalid, "")
		return false
	}
	if d.lastLocation != l {
		pos, ok := l.position(d.Code.Buffer)
		if !ok {
			d.locationMessage.set(&d.LocationFeedback, docLocationRange, "")
			return false
		}
		d.Code.GoTo(pos)
		d.Code.Refresh()
		d.modeMessage.set(&d.Mode, docSource, "")
		d.lastLocation = l
	}
	d.locationMessage.set(&d.LocationFeedback, docLocated, l.ID)
	return true
}

func (l FileLocation) position(source *editor.Buffer) (editor.Pos, bool) {
	if l.Line < 1 || l.Line > source.LineCount() || l.Column < 1 {
		return editor.Pos{}, false
	}
	line := source.Line(l.Line - 1)
	pos := editor.Pos{Line: l.Line - 1}
	for col := 1; col < l.Column; col++ {
		_, size := utf8.DecodeRuneInString(line[pos.Col:])
		if size == 0 {
			return editor.Pos{}, false
		}
		pos.Col += size
	}
	return pos, true
}
