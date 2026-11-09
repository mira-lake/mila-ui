package mila

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// FileRef is a literal server path in one original session/root/window/source.
// Do not normalize paths or reuse a window incarnation after destruction.
type FileRef struct{ Server, Session, Root, Source, Window, Path string }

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
	Ref                                       FileRef
	Version, Text, Language, Encoding, Detail string
	Kind                                      string // markdown, text, code, image, or an opaque host-defined format
	State                                     FileContent
	Writable, Outside                         bool
	Media                                     MediaItem
}

type FileRead struct {
	Ref     FileRef
	Request uint64
}
type FileSave struct {
	Ref     FileRef
	Version string
	Request uint64
	Text    string
}
type FileSaveReply struct {
	State           SaveState
	Version, Detail string
	// Conflict is the actual newly observed disk snapshot, when available.
	Conflict *FileSnapshot
}

// FileDocument owns modes, native undo/scroll, disk and draft for one open item.
// All methods run on the original UI thread; publish host replies in Window.Update.
type FileDocument struct {
	Ref                                                 FileRef
	Disk                                                FileSnapshot
	Editor, Code                                        editor.State
	Markdown                                            markdown.Options
	RenderScroll                                        ui.ScrollState
	Mode                                                string
	Feedback                                            SaveState
	Detail, ReadError, ReadOnlyReason, LocationFeedback string
	Conflict                                            *FileSnapshot
	baseline                                            string
	serial                                              uint64
	lastLocation                                        string
	read                                                FileRead
	saving                                              FileSave
	closed                                              bool
}

func NewFileDocument(ref FileRef) *FileDocument {
	d := &FileDocument{Ref: ref, Disk: FileSnapshot{Ref: ref}, Mode: "阅读", Markdown: ReadingMarkdown()}
	d.Editor = editor.State{Buffer: editor.NewBuffer(""), KeepScrollbars: true, NoScrollPastEnd: true, Label: "文件编辑"}
	d.Code = editor.State{Buffer: editor.NewBuffer(""), ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true, Label: "文件源码"}
	return d
}
func (d *FileDocument) BeginRead() FileRead {
	d.serial++
	d.read = FileRead{d.Ref, d.serial}
	return d.read
}

// CancelRead invalidates pending reading without cancelling a save or clearing draft.
func (d *FileDocument) CancelRead() { d.serial++; d.read = FileRead{} }

func (d *FileDocument) Dirty() bool { return d.Editor.Buffer.String() != d.baseline }
func (d *FileDocument) Protected() bool {
	return d.Dirty() || d.Feedback == Saving || d.Feedback == SaveUnknown
}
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
	d.Feedback = Unchanged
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
func (d *FileDocument) BeginSave() (FileSave, bool) {
	if !d.Editable() || !d.Dirty() || d.Feedback == Saving || d.Feedback == SaveUnknown || d.Conflict != nil {
		return FileSave{}, false
	}
	text := d.Editor.Buffer.String()
	if strings.Contains(d.Disk.Text, "\r\n") {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	d.serial++
	d.saving = FileSave{d.Ref, d.Disk.Version, d.serial, text}
	d.Feedback = Saving
	d.Detail = ""
	return d.saving, true
}

// ApplySave confirms only the frozen bytes. It never resets the editor or undo.
// Unknown retains this same request for explicit host reconciliation.
func (d *FileDocument) ApplySave(t FileSave, r FileSaveReply) bool {
	if d.closed || t != d.saving || t.Ref != d.Ref || (d.Feedback != Saving && d.Feedback != SaveUnknown) {
		return false
	}
	if r.State != Confirmed && r.State != SaveFailed && r.State != SaveUnknown {
		return false
	}
	if r.State == Confirmed && r.Version == "" {
		return false
	}
	d.Feedback = r.State
	d.Detail = r.Detail
	if r.Conflict != nil && r.Conflict.Ref == d.Ref {
		s := *r.Conflict
		d.Conflict = &s
	}
	if r.State == Confirmed {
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
			d.Feedback = Unsaved
		}
	}
	if r.State != SaveUnknown {
		d.saving = FileSave{}
	}
	return true
}
func (d *FileDocument) PendingSave() (FileSave, bool) { return d.saving, d.Feedback == SaveUnknown }

// Discard is an explicit user action, unavailable during unresolved writes.
func (d *FileDocument) Discard() bool {
	if d.Feedback == Saving || d.Feedback == SaveUnknown {
		return false
	}
	s := d.Disk
	if d.Conflict != nil {
		s = *d.Conflict
	}
	d.adopt(s)
	return true
}
func (d *FileDocument) Close() {
	d.closed = true
	d.serial++
	d.read = FileRead{}
	d.saving = FileSave{}
}

// FileLocation uses one-based lines and Unicode scalar columns, not byte columns.
// It positions the native source caret once; range highlighting is not supplied.
type FileLocation struct {
	Ref          FileRef
	Version, ID  string
	Line, Column int
}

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

type FileReaderOptions struct {
	Height    float32
	Save      func(FileSave)
	Reconcile func(FileSave)
	Refresh   func(FileRead)
	Download  func(FileRef)
	Insert    func(FileRef, string)
}

// FileReader composes the same retained document across rendered/source/edit modes.
// Insert is only an independent-paragraph append intent to the original session.
func FileReader(c *ui.Context, d *FileDocument, o FileReaderOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		ui.Text(c, d.Ref.Path).Selectable()
		ActionGroup(c).Children(func() {
			for _, mode := range []string{"阅读", "源码", "编辑"} {
				c.Key(mode)
				StyleButton(c, ui.Button(c, mode), ButtonStyle{Variant: Quiet, Size: Small}).Disabled(mode == "编辑" && !d.Editable()).OnClick(func() { d.Mode = mode })
			}
			StyleButton(c, ui.Button(c, "刷新"), ButtonStyle{Size: Small}).Disabled(o.Refresh == nil).OnClick(func() { o.Refresh(d.BeginRead()) })
			services := c.Services()
			StyleButton(c, ui.Button(c, "复制磁盘原文"), ButtonStyle{Size: Small}).Disabled(d.Disk.State != FileComplete).OnClick(func() { services.WriteClipboard(d.Disk.Text) })
		})
		if d.ReadOnlyReason != "" {
			ui.Text(c, d.ReadOnlyReason).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if d.read.Request != 0 {
			ui.Text(c, "读取中 · 保留已读内容").FontSize(FontCaption)
		}
		if d.ReadError != "" {
			ui.Text(c, d.ReadError).TextColor(c.Theme().Danger)
		}
		if d.Disk.Detail != "" {
			ui.Text(c, d.Disk.Detail).Selectable()
		}
		if d.LocationFeedback != "" {
			ui.Text(c, d.LocationFeedback).FontSize(FontCaption)
		}
		if d.Disk.State == FileWaiting {
			ui.Text(c, "等待读取正文")
		}
		if d.Disk.State == FileMissing {
			ui.Text(c, "文件不存在")
		}
		if d.Disk.State == FileDenied {
			ui.Text(c, "无权限读取")
		}
		if d.Disk.State == FileUnsupported {
			ui.Text(c, "不支持此格式")
		}
		if d.Disk.State == FilePartial {
			ui.Text(c, "部分正文 · 不可编辑")
		}
		h := o.Height
		if h <= 0 {
			h = 300
		}
		c.Key("file-presentations")
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			c.Key("rendered")
			ui.Scroll(c).Hidden(d.Mode != "阅读").TrackScroll(&d.RenderScroll).Height(h).FillWidth().Children(func() {
				if d.Disk.Kind == "markdown" {
					markdown.View(c, d.Disk.Text, &d.Markdown)
				} else if d.Disk.Kind == "image" {
					MediaCard(c, d.Disk.Media)
				} else {
					ui.Text(c, d.Disk.Text).Selectable()
				}
			})
			c.Key("raw")
			ui.Column(c).Hidden(d.Mode != "源码").FillWidth().Children(func() { editor.View(c, &d.Code).Height(h).FillWidth().MinWidth(0) })
			c.Key("edit")
			d.Editor.ReadOnly = !d.Editable()
			ui.Column(c).Hidden(d.Mode != "编辑").FillWidth().Children(func() { editor.View(c, &d.Editor).Height(h).FillWidth().MinWidth(0) })
		})
		state := d.Feedback
		if d.Dirty() && state != Saving && state != SaveUnknown && state != SaveFailed {
			state = Unsaved
		}
		SaveFeedback(c, state, d.Detail)
		if d.Conflict != nil {
			InfoCard(c).FillWidth().Children(func() {
				ui.Text(c, "磁盘与本地稿冲突 · "+d.Conflict.Version).TextColor(c.Theme().Warning)
				ui.Text(c, d.Conflict.Text).Selectable()
			})
		}
		ActionGroup(c).Children(func() {
			StyleButton(c, ui.Button(c, "保存"), ButtonStyle{Variant: Primary, Size: Small, Busy: d.Feedback == Saving}).Disabled(o.Save == nil || !d.Editable() || !d.Dirty() || d.Feedback == SaveUnknown || d.Conflict != nil).OnClick(func() {
				if t, ok := d.BeginSave(); ok {
					o.Save(t)
				}
			})
			StyleButton(c, ui.Button(c, "核对原保存"), ButtonStyle{Size: Small}).Disabled(o.Reconcile == nil || d.Feedback != SaveUnknown).OnClick(func() { o.Reconcile(d.saving) })
			StyleButton(c, ui.Button(c, "下载"), ButtonStyle{Size: Small}).Disabled(o.Download == nil).OnClick(func() { o.Download(d.Ref) })
			why := ""
			if d.read.Request != 0 {
				why = "读取中：保留已有内容，等待原读取结果"
			} else if d.ReadError != "" {
				why = "读取失败：请先刷新核对磁盘路径"
			} else if d.Protected() || d.Conflict != nil {
				why = "未保存或写入未决：请先明确保存并核对"
			} else if d.Disk.State != FileComplete {
				why = "尚未完整读取磁盘路径"
			}
			StyleButton(c, ui.Button(c, "插入对话"), ButtonStyle{Size: Small}).Disabled(o.Insert == nil || why != "").OnClick(func() { o.Insert(d.Ref, "\n\n"+d.Ref.Path+"\n\n") })
			if why != "" {
				ui.Text(c, why).FontSize(FontCaption)
			}
		})
	})
}
