package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func fileTestRef() FileRef {
	return FileRef{Server: "A", Session: "甲", Root: "/项目", Source: "disk", Window: "w1", Path: "/项目/中文 空格 [a].md"}
}
func fileTestDocument(text string) *FileDocument {
	r := fileTestRef()
	d := NewFileDocument(r)
	d.ApplyRead(d.BeginRead(), FileSnapshot{Ref: r, Version: "v1", Text: text, Kind: "markdown", State: FileComplete, Writable: true, Encoding: "UTF-8"})
	return d
}
func TestFileSaveFrozenIdentity(t *testing.T) {
	d := fileTestDocument("甲  \r\n尾\r\n")
	d.Editor.Buffer.Set("新稿  \n尾\n")
	tok, ok := d.BeginSave()
	if !ok || tok.Text != "新稿  \r\n尾\r\n" {
		t.Fatal(tok)
	}
	d.Editor.Buffer.Set("保存后继续中文\n")
	old := tok
	old.Ref.Window = "w2"
	if d.ApplySave(old, FileSaveReply{State: Confirmed, Version: "v2"}) {
		t.Fatal("wrong window")
	}
	if !d.ApplySave(tok, FileSaveReply{State: Confirmed, Version: "v2"}) || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
		t.Fatal("new draft or undo lost")
	}
	if d.Disk.Text != tok.Text || d.Editor.Buffer.String() != "保存后继续中文\n" {
		t.Fatal("snapshot replaced")
	}
	d.Editor.Buffer.Undo()
	if d.Editor.Buffer.String() != "新稿  \n尾\n" {
		t.Fatal("undo lost")
	}
}
func TestFileUnknownConflictRead(t *testing.T) {
	d := fileTestDocument("disk")
	d.Editor.Buffer.Set("draft")
	tok, _ := d.BeginSave()
	d.ApplySave(tok, FileSaveReply{State: SaveUnknown})
	if _, ok := d.BeginSave(); ok || d.Discard() {
		t.Fatal("unknown write repeated/discarded")
	}
	if got, ok := d.PendingSave(); !ok || got != tok {
		t.Fatal("lost request")
	}
	s := d.Disk
	s.Version = "external"
	s.Text = "external"
	d.ApplyRead(d.BeginRead(), s)
	if d.Conflict == nil || d.Editor.Buffer.String() != "draft" {
		t.Fatal("conflict lost")
	}
	d.ApplySave(tok, FileSaveReply{State: SaveFailed})
	if !d.Discard() || d.Editor.Buffer.String() != "external" {
		t.Fatal("explicit discard")
	}
	late := d.BeginRead()
	d.Close()
	if d.ApplyRead(late, s) {
		t.Fatal("closed reply")
	}
}
func TestFileReadAndEncoding(t *testing.T) {
	for _, s := range []string{"a\r\nb\n", "a\rb", string([]byte{0xff}), "x\x00"} {
		d := fileTestDocument(s)
		if d.Editable() {
			t.Fatalf("editable %q", s)
		}
	}
	d := fileTestDocument("")
	if !d.Editable() {
		t.Fatal("real empty")
	}
	s := d.Disk
	s.Outside = true
	d.ApplyRead(d.BeginRead(), s)
	if d.Editable() {
		t.Fatal("outside writable")
	}
	s.Outside = false
	d.ApplyRead(d.BeginRead(), s)
	old := d.BeginRead()
	fresh := d.BeginRead()
	if d.ApplyRead(old, s) {
		t.Fatal("old request")
	}
	s.State = FileReadFailed
	s.Detail = "failed"
	d.ApplyRead(fresh, s)
	if d.Disk.State != FileComplete || d.ReadError != "failed" {
		t.Fatal("failure cleared data")
	}
}
func TestFileLocationOnce(t *testing.T) {
	d := fileTestDocument("甲乙\n" + strings.Repeat("中文行\n", 80))
	l := FileLocation{Ref: d.Ref, Version: "v1", ID: "loc", Line: 50, Column: 2}
	if !d.Locate(l) {
		t.Fatal(d.LocationFeedback)
	}
	d.Code.GoTo(struct{ Line, Col int }{Line: 1, Col: 0})
	d.Locate(l)
	if d.Code.CursorPos().Line != 1 {
		t.Fatal("repositioned")
	}
	l.Version = "old"
	if d.Locate(l) {
		t.Fatal("stale location")
	}
}
func TestFileNativeModes(t *testing.T) {
	d := fileTestDocument("# 原文\n\n正文\n")
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(false)); FileReader(c, d, FileReaderOptions{Height: 200}) }, 800, 600)
	tt.Frame()
	d.Mode = "编辑"
	tt.Frame()
	d.Editor.Insert("中文")
	d.Mode = "源码"
	tt.Frame()
	d.Mode = "阅读"
	tt.Frame()
	d.Mode = "编辑"
	tt.Frame()
	if !d.Dirty() || !d.Editor.Buffer.CanUndo() {
		t.Fatal("draft/undo lost across modes")
	}
}

func TestFileSameReadAndCancellation(t *testing.T) {
	d := fileTestDocument("disk\r\n")
	d.Editor.Buffer.Set("draft\n")
	d.ApplyRead(d.BeginRead(), d.Disk)
	if d.Conflict != nil || !d.Dirty() {
		t.Fatal("unchanged read manufactured conflict")
	}
	tok := d.BeginRead()
	d.CancelRead()
	if d.ApplyRead(tok, d.Disk) {
		t.Fatal("cancelled read accepted")
	}
}

func TestFileRejectAllSaveIdentityMutations(t *testing.T) {
	d := fileTestDocument("disk")
	d.Editor.Buffer.Set("draft")
	tok, _ := d.BeginSave()
	for _, change := range []func(*FileSave){func(v *FileSave) { v.Ref.Server = "other" }, func(v *FileSave) { v.Ref.Session = "other" }, func(v *FileSave) { v.Ref.Source = "other" }, func(v *FileSave) { v.Ref.Path = "/other" }, func(v *FileSave) { v.Version = "other" }, func(v *FileSave) { v.Request++ }, func(v *FileSave) { v.Text = "other" }} {
		bad := tok
		change(&bad)
		if d.ApplySave(bad, FileSaveReply{State: Confirmed, Version: "v2"}) {
			t.Fatal("mutated identity accepted")
		}
	}
	d.Editor.Buffer.Set("new draft")
	if !d.ApplySave(tok, FileSaveReply{State: SaveFailed}) || d.Editor.Buffer.String() != "new draft" {
		t.Fatal("failure cleared new draft")
	}
	next, ok := d.BeginSave()
	if !ok || next.Text != "new draft" {
		t.Fatal("retry did not use explicit new snapshot")
	}
	d.Close()
	if d.ApplySave(next, FileSaveReply{State: Confirmed, Version: "v2"}) {
		t.Fatal("closed save accepted")
	}
}
