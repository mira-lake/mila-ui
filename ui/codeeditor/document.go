package codeeditor

import (
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/filetree"
	markdownpkg "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/status"
)

// FileContent describes the completeness or failure of host-read file content.
// The zero value, FileWaiting, means no read result has been adopted yet.
type FileContent int

const (
	FileWaiting FileContent = iota
	FileComplete
	FilePartial
	FileMissing
	FileDenied
	FileUnsupported
	FileReadFailed
)

// FileSnapshot is host-read disk content, never the editor's normalized buffer.
// Encoding is UTF-8 for editable text. Outside is an explicit read-only grant.
type FileSnapshot struct {
	Ref                                       filetree.FileRef
	Version, Text, Language, Encoding, Detail string
	Kind                                      string // markdown, text, code, image, or an opaque host-defined format
	State                                     FileContent
	Writable, Outside                         bool
	Media                                     markdownpkg.MediaItem
}

// FileRead identifies one read attempt for the original document and window.
// Return it unchanged to that FileDocument.ApplyRead on the owning UI thread.
type FileRead struct {
	Ref     filetree.FileRef
	Request uint64
}

// FileSave freezes a write intent: original reference, expected disk version,
// request ID and submitted bytes. The host performs the version-checked write
// and returns this unchanged token to the original document's ApplySave.
type FileSave struct {
	Ref     filetree.FileRef
	Version string
	Request uint64
	Text    string
}

// FileSaveReply is the host's write receipt, not an optimistic UI result.
// Confirmed requires a new, nonempty authoritative Version; SaveUnknown retains
// the original request for reconciliation. Conflict optionally supplies observed disk content.
type FileSaveReply struct {
	State           status.SaveState
	Version, Detail string
	// Conflict is the actual newly observed disk snapshot, when available.
	Conflict *FileSnapshot
}

// FileDocument owns modes, native undo/scroll, disk and draft for one open item.
// Initialize it with NewFileDocument; the zero value has no native buffers and
// cannot adopt file content. All methods run on the original UI thread; publish
// host replies in the original Window.Update, even after switching tabs. Editor
// owns the draft. Code owns the read-only source buffer addressed by Locate.
type FileDocument struct {
	Ref                                                        filetree.FileRef
	Disk                                                       FileSnapshot
	Editor, Code                                               editor.State
	Markdown                                                   markdown.Options
	RenderScroll                                               ui.ScrollState
	Mode                                                       string
	Feedback                                                   status.SaveState
	Detail, ReadError, ReadOnlyReason, LocationFeedback        string
	Conflict                                                   *FileSnapshot
	modeMessage, reasonMessage, detailMessage, locationMessage documentMessage
	baseline                                                   string
	dirtyBuffer                                                *editor.Buffer
	dirtyVersion                                               uint64
	dirty                                                      bool
	crlf                                                       bool
	lastLocation                                               FileLocation
	read                                                       FileRead
	saving                                                     FileSave
	closed                                                     bool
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
	m.original = m.format(nil)
	*field = m.original
}

func (m documentMessage) format(c *ui.Context) string {
	if m.key == "" {
		return ""
	}
	var args map[string]any
	if m.key == docLocated {
		args = map[string]any{"id": m.id}
	}
	return i18n.Text(c, string(m.key), args)
}

func (m documentMessage) display(c *ui.Context, field string) string {
	if m.key == "" || field != m.original {
		return field
	}
	return m.format(c)
}

// ModeText returns the mode label in the window locale, preserving host text.
func (d *FileDocument) ModeText(c *ui.Context) string {
	return d.modeMessage.display(c, d.Mode)
}

// ReadOnlyText returns the read-only reason in the window locale, preserving host text.
func (d *FileDocument) ReadOnlyText(c *ui.Context) string {
	return d.reasonMessage.display(c, d.ReadOnlyReason)
}

// DetailText returns the read or save detail in the window locale, preserving host text.
func (d *FileDocument) DetailText(c *ui.Context) string {
	return d.detailMessage.display(c, d.Detail)
}

// LocationText returns the location feedback in the window locale, preserving host text.
func (d *FileDocument) LocationText(c *ui.Context) string {
	return d.locationMessage.display(c, d.LocationFeedback)
}

// Request IDs distinguish different open instances of the same file reference.
var fileRequestID atomic.Uint64

// NewFileDocument initializes independent editable/source buffers and reading
// options for ref. Retain the returned owner for this file/window; do not
// recreate it while rendering or retarget its Ref to a different file.
func NewFileDocument(ref filetree.FileRef) *FileDocument {
	d := &FileDocument{Ref: ref, Disk: FileSnapshot{Ref: ref}, Markdown: markdownpkg.ReadingMarkdown(nil)}
	d.modeMessage.set(&d.Mode, docReading, "")
	d.Editor = editor.State{Buffer: editor.NewBuffer(""), KeepScrollbars: true, NoScrollPastEnd: true}
	d.Code = editor.State{Buffer: editor.NewBuffer(""), ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true}
	return d
}

// BeginRead supersedes the previous read attempt and returns a token for the
// host's next read. It performs no I/O or cancellation of host work. Return the
// snapshot through ApplyRead. A closed or uninitialized document returns a zero token.
func (d *FileDocument) BeginRead() FileRead {
	if d.closed || d.Code.Buffer == nil {
		return FileRead{}
	}
	d.read = FileRead{Ref: d.Ref, Request: fileRequestID.Add(1)}
	return d.read
}

// CancelRead invalidates pending reading without cancelling a save or clearing draft.
func (d *FileDocument) CancelRead() { d.read = FileRead{} }

// Dirty reports whether the current normalized editor text differs from the
// last adopted or confirmed baseline. It does not inspect the filesystem.
func (d *FileDocument) Dirty() bool {
	buffer := d.Editor.Buffer
	if buffer == nil {
		return false
	}
	version := buffer.Version()
	if buffer != d.dirtyBuffer || version != d.dirtyVersion {
		d.dirty = buffer.String() != d.baseline
		d.dirtyBuffer, d.dirtyVersion = buffer, version
	}
	return d.dirty
}

// Protected reports whether a local draft, active save or unknown save outcome
// prevents a read from automatically replacing the editor buffer.
func (d *FileDocument) Protected() bool {
	return d.Dirty() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown
}

// Editable reports whether the adopted file is complete, writable UTF-8 text
// without a read-only reason and the document is open. Editing can continue
// during a save; BeginSave independently prevents duplicate or unresolved writes.
func (d *FileDocument) Editable() bool {
	return d.Disk.State == FileComplete && d.reasonMessage.key == "" && d.ReadOnlyReason == "" && !d.closed
}

func fileTextReason(s FileSnapshot) documentKey {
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
	case s.Encoding != "UTF-8" || !utf8.ValidString(s.Text) || strings.ContainsRune(s.Text, 0):
		return docEncoding
	}
	lf := strings.ReplaceAll(s.Text, "\r\n", "")
	if strings.ContainsRune(lf, '\r') || (strings.Contains(s.Text, "\r\n") && strings.ContainsRune(lf, '\n')) {
		return docLineEndings
	}
	return ""
}

var fileLineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func (d *FileDocument) adopt(s FileSnapshot) {
	d.detailMessage.set(&d.Detail, "", "")
	// A refresh of our just-confirmed single-line text has no line ending
	// to observe. Keep the convention used for that version's write.
	if s.Version != d.Disk.Version || s.Text != d.Disk.Text || s.State != d.Disk.State {
		d.invalidateLocation()
		d.crlf = strings.Contains(s.Text, "\r\n")
	}
	d.Disk = s
	d.reasonMessage.set(&d.ReadOnlyReason, fileTextReason(s), "")
	d.ReadError = ""
	normalized := fileLineEndings.Replace(s.Text)
	if d.Editor.Buffer.String() != normalized {
		d.Editor.Buffer.Reset(s.Text)
	}
	if d.Code.Buffer.String() != normalized {
		d.Code.Buffer.Reset(s.Text)
	}
	d.dirtyBuffer = nil
	d.baseline = normalized
	d.Editor.Buffer.SetLanguage(editor.LanguageNamed(s.Language))
	d.Code.Buffer.SetLanguage(editor.LanguageNamed(s.Language))
	d.Feedback = status.Unchanged
	d.Conflict = nil
}

// ApplyRead rejects late identities; failed refresh keeps the prior disk and draft.
// Protected content receives a conflict observation without replacing its buffer.
func (d *FileDocument) ApplyRead(t FileRead, s FileSnapshot) bool {
	if d.closed || t.Request == 0 || t != d.read || t.Ref != d.Ref || s.Ref != d.Ref {
		return false
	}
	d.read = FileRead{}
	if s.State == FileReadFailed {
		d.ReadError = s.Detail
		if d.Disk.State == FileWaiting {
			d.Disk = s
		}
		return true
	}
	d.ReadError = ""
	if d.Protected() {
		if s.Version == d.Disk.Version && s.Text == d.Disk.Text && s.State == d.Disk.State {
			d.Disk = s
			d.reasonMessage.set(&d.ReadOnlyReason, fileTextReason(s), "")
			if d.Conflict != nil {
				d.Conflict = nil
				d.detailMessage.set(&d.Detail, "", "")
			}
			return true
		}
		d.Conflict = &s
		d.detailMessage.set(&d.Detail, docConflict, "")
		return true
	}
	d.adopt(s)
	return true
}

// BeginSave freezes the current draft and expected disk version, entering Saving.
// It returns false for an uneditable or unchanged file, a pending/unknown save,
// or an unresolved disk conflict. The host owns I/O; later typing stays local.
// Submitted bytes preserve the adopted file's CRLF convention when present.
func (d *FileDocument) BeginSave() (FileSave, bool) {
	if !d.Editable() || !d.Dirty() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown || d.Conflict != nil {
		return FileSave{}, false
	}
	text := d.Editor.Buffer.String()
	if d.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	d.saving = FileSave{Ref: d.Ref, Version: d.Disk.Version, Request: fileRequestID.Add(1), Text: text}
	d.Feedback = status.Saving
	d.detailMessage.set(&d.Detail, "", "")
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
	d.Feedback = r.State
	d.detailMessage = documentMessage{}
	d.Detail = r.Detail
	if r.Conflict != nil && r.Conflict.Ref == d.Ref {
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
			d.Disk = *observed
			d.reasonMessage.set(&d.ReadOnlyReason, fileTextReason(d.Disk), "")
			d.Conflict = nil
		}
		d.Disk.Text = t.Text
		d.Disk.Version = r.Version
		d.dirtyBuffer = nil
		d.baseline = fileLineEndings.Replace(t.Text)
		d.Code.Buffer.Reset(t.Text)
		if d.Dirty() {
			d.Feedback = status.Unsaved
		}
	}
	if r.State != status.SaveUnknown {
		d.saving = FileSave{}
	}
	return true
}

// PendingSave returns the retained write request and whether its outcome is
// unknown and needs explicit host reconciliation. The boolean is false during
// ordinary Saving; it is not a general in-flight indicator.
func (d *FileDocument) PendingSave() (FileSave, bool) {
	return d.saving, d.saving.Request != 0 && d.Feedback == status.SaveUnknown
}

// Discard is an explicit user action on an open document, unavailable during
// unresolved writes. It adopts Conflict when available, otherwise Disk, and
// synchronizes both buffers and their baseline before clearing Conflict.
func (d *FileDocument) Discard() bool {
	if d.closed || d.Code.Buffer == nil || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown {
		return false
	}
	s := d.Disk
	if d.Conflict != nil {
		s = *d.Conflict
	}
	d.adopt(s)
	return true
}

// Close permanently invalidates this document's read and save receipts. It does
// not cancel host I/O or resolve an unknown write. The host handles leave/save
// guards before closing and releases this owner to reclaim retained buffers.
func (d *FileDocument) Close() {
	d.closed = true
	d.read = FileRead{}
	d.saving = FileSave{}
}

// FileLocation uses one-based lines and Unicode scalar columns, not byte columns.
// It positions the native source caret once; range highlighting is not supplied.
type FileLocation struct {
	Ref          filetree.FileRef
	Version, ID  string
	Line, Column int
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
// It rejects a closed document, mismatched file/version, incomplete content or
// out-of-range one-based line/Unicode column, updating LocationFeedback.
func (d *FileDocument) Locate(l FileLocation) bool {
	if l.ID == "" || l.Ref != d.Ref || l.Version != d.Disk.Version || d.Disk.State != FileComplete || d.closed {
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
