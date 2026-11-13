package codeeditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/filetree"
	markdownpkg "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/status"
	"strings"
	"unicode/utf8"
)

// FileContent defines a codeeditor model or configuration value.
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

// FileRead defines a codeeditor model or configuration value.
type FileRead struct {
	Ref     filetree.FileRef
	Request uint64
}

// FileSave defines a codeeditor model or configuration value.
type FileSave struct {
	Ref     filetree.FileRef
	Version string
	Request uint64
	Text    string
}

// FileSaveReply defines a codeeditor model or configuration value.
type FileSaveReply struct {
	State           status.SaveState
	Version, Detail string
	// Conflict is the actual newly observed disk snapshot, when available.
	Conflict *FileSnapshot
}

// FileDocument owns modes, native undo/scroll, disk and draft for one open item.
// All methods run on the original UI thread; publish host replies in Window.Update.
type FileDocument struct {
	Ref                                                 filetree.FileRef
	Disk                                                FileSnapshot
	Editor, Code                                        editor.State
	Markdown                                            markdown.Options
	RenderScroll                                        ui.ScrollState
	Mode                                                string
	Feedback                                            status.SaveState
	Detail, ReadError, ReadOnlyReason, LocationFeedback string
	Conflict                                            *FileSnapshot
	baseline                                            string
	serial                                              uint64
	lastLocation                                        string
	read                                                FileRead
	saving                                              FileSave
	closed                                              bool
}

// NewFileDocument constructs an initialized FileDocument value.
func NewFileDocument(ref filetree.FileRef) *FileDocument {
	d := &FileDocument{Ref: ref, Disk: FileSnapshot{Ref: ref}, Mode: "阅读", Markdown: markdownpkg.ReadingMarkdown()}
	d.Editor = editor.State{Buffer: editor.NewBuffer(""), KeepScrollbars: true, NoScrollPastEnd: true, Label: "文件编辑"}
	d.Code = editor.State{Buffer: editor.NewBuffer(""), ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true, Label: "文件源码"}
	return d
}

// BeginRead performs the BeginRead operation on this codeeditor state.
func (d *FileDocument) BeginRead() FileRead {
	d.serial++
	d.read = FileRead{d.Ref, d.serial}
	return d.read
}

// CancelRead invalidates pending reading without cancelling a save or clearing draft.
func (d *FileDocument) CancelRead() { d.serial++; d.read = FileRead{} }

// Dirty performs the Dirty operation on this codeeditor state.
func (d *FileDocument) Dirty() bool { return d.Editor.Buffer.String() != d.baseline }

// Protected performs the Protected operation on this codeeditor state.
func (d *FileDocument) Protected() bool {
	return d.Dirty() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown
}

// Editable performs the Editable operation on this codeeditor state.
func (d *FileDocument) Editable() bool {
	return d.Disk.State == FileComplete && d.ReadOnlyReason == "" && !d.closed
}

func fileTextReason(s FileSnapshot) string {
	switch {
	case s.Version == "":
		return "读取版本未知，无法安全保存"
	case s.State != FileComplete:
		return "正文未完整读取"
	case s.Kind != "text" && s.Kind != "code" && s.Kind != "markdown":
		return "此格式不支持文本编辑"
	case s.Outside:
		return "工作区外授权仅可只读"
	case !s.Writable:
		return "没有写入权限"
	case s.Encoding != "UTF-8" || !utf8.ValidString(s.Text) || strings.ContainsRune(s.Text, 0):
		return "仅支持无损 UTF-8 文本；此编码或二进制内容只读"
	}
	lf := strings.ReplaceAll(s.Text, "\r\n", "")
	if strings.ContainsRune(lf, '\r') || (strings.Contains(s.Text, "\r\n") && strings.ContainsRune(lf, '\n')) {
		return "混合或独立 CR 换行只读，避免静默改写"
	}
	return ""
}

func (d *FileDocument) adopt(s FileSnapshot) {
	if d.Disk.Version != "" && d.Disk.Version != s.Version && d.LocationFeedback != "" {
		d.LocationFeedback = "原定位版本已变化；请显式重新定位"
	}
	d.Detail = ""
	d.Disk = s
	d.ReadOnlyReason = fileTextReason(s)
	d.ReadError = ""
	normalized := strings.ReplaceAll(s.Text, "\r\n", "\n")
	if d.Editor.Buffer.String() != normalized {
		d.Editor.Buffer.Reset(s.Text)
	}
	if d.Code.Buffer.String() != normalized {
		d.Code.Buffer.Reset(s.Text)
	}
	d.baseline = normalized
	d.Editor.Buffer.SetLanguage(editor.LanguageNamed(s.Language))
	d.Code.Buffer.SetLanguage(editor.LanguageNamed(s.Language))
	d.Feedback = status.Unchanged
	d.Conflict = nil
}

// ApplyRead rejects late identities; failed refresh keeps the prior disk and draft.
// Protected content receives a conflict observation without replacing its buffer.
func (d *FileDocument) ApplyRead(t FileRead, s FileSnapshot) bool {
	if d.closed || t != d.read || t.Ref != d.Ref || s.Ref != d.Ref {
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
			d.ReadOnlyReason = fileTextReason(s)
			return true
		}
		d.Conflict = &s
		d.Detail = "磁盘观察已变化；本地稿保留，请核对"
		return true
	}
	d.adopt(s)
	return true
}

// BeginSave performs the BeginSave operation on this codeeditor state.
func (d *FileDocument) BeginSave() (FileSave, bool) {
	if !d.Editable() || !d.Dirty() || d.Feedback == status.Saving || d.Feedback == status.SaveUnknown || d.Conflict != nil {
		return FileSave{}, false
	}
	text := d.Editor.Buffer.String()
	if strings.Contains(d.Disk.Text, "\r\n") {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	d.serial++
	d.saving = FileSave{d.Ref, d.Disk.Version, d.serial, text}
	d.Feedback = status.Saving
	d.Detail = ""
	return d.saving, true
}

// ApplySave confirms only the frozen bytes. It never resets the editor or undo.
// Unknown retains this same request for explicit host reconciliation.
func (d *FileDocument) ApplySave(t FileSave, r FileSaveReply) bool {
	if d.closed || t != d.saving || t.Ref != d.Ref || (d.Feedback != status.Saving && d.Feedback != status.SaveUnknown) {
		return false
	}
	if r.State != status.Confirmed && r.State != status.SaveFailed && r.State != status.SaveUnknown {
		return false
	}
	if r.State == status.Confirmed && r.Version == "" {
		return false
	}
	d.Feedback = r.State
	d.Detail = r.Detail
	if r.Conflict != nil && r.Conflict.Ref == d.Ref {
		s := *r.Conflict
		d.Conflict = &s
	}
	if r.State == status.Confirmed {
		// An explicit refresh may observe this exact write before its receipt.
		// Adopt only that confirmed observation; a later external version stays.
		if observed := d.Conflict; observed != nil && observed.Ref == d.Ref && observed.State == FileComplete && observed.Version == r.Version && observed.Text == t.Text {
			d.Disk = *observed
			d.ReadOnlyReason = fileTextReason(d.Disk)
			d.Conflict = nil
		}
		d.Disk.Text = t.Text
		d.Disk.Version = r.Version
		d.baseline = strings.ReplaceAll(t.Text, "\r\n", "\n")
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

// PendingSave performs the PendingSave operation on this codeeditor state.
func (d *FileDocument) PendingSave() (FileSave, bool) {
	return d.saving, d.Feedback == status.SaveUnknown
}

// Discard is an explicit user action, unavailable during unresolved writes.
func (d *FileDocument) Discard() bool {
	if d.Feedback == status.Saving || d.Feedback == status.SaveUnknown {
		return false
	}
	s := d.Disk
	if d.Conflict != nil {
		s = *d.Conflict
	}
	d.adopt(s)
	return true
}

// Close performs the Close operation on this codeeditor state.
func (d *FileDocument) Close() {
	d.closed = true
	d.serial++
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

// Locate performs the Locate operation on this codeeditor state.
func (d *FileDocument) Locate(l FileLocation) bool {
	if l.ID == "" || l.Ref != d.Ref || l.Version != d.Disk.Version || d.Disk.State != FileComplete || d.closed {
		d.LocationFeedback = "定位失效或正文不完整"
		return false
	}
	if d.lastLocation == l.ID {
		return true
	}
	lines := strings.Split(d.baseline, "\n")
	if l.Line < 1 || l.Line > len(lines) || l.Column < 1 || l.Column > utf8.RuneCountInString(lines[l.Line-1])+1 {
		d.LocationFeedback = "行列超出已读原文"
		return false
	}
	d.lastLocation = l.ID
	d.Mode = "源码"
	d.Code.GoTo(editor.Pos{Line: l.Line - 1, Col: len(string([]rune(lines[l.Line-1])[:l.Column-1]))})
	d.LocationFeedback = "已定位 " + l.ID
	return true
}
