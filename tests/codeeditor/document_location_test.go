package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func checkFileLocation(t *testing.T, d *codeeditor.FileDocument, l codeeditor.FileLocation, wantOK bool, wantPos editor.Pos, wantMode, wantFeedback string) {
	t.Helper()
	ok := d.Locate(l)
	pos := d.Code.CursorPos()
	if ok != wantOK || pos != wantPos || d.Mode != wantMode || d.LocationFeedback != wantFeedback {
		t.Errorf("Locate(%+v) = %t, cursor %+v, mode %q, feedback %q; want %t, %+v, %q, %q",
			l, ok, pos, d.Mode, d.LocationFeedback, wantOK, wantPos, wantMode, wantFeedback)
	}
}

func TestFileDocumentLocateAcrossReads(t *testing.T) {
	d := fileTestDocument("one\ntwo")
	defer d.Close()
	l := codeeditor.FileLocation{Ref: d.Ref, Version: d.Disk.Version, ID: "bookmark", Line: 1, Column: 2}
	first := editor.Pos{Line: 0, Col: 1}
	checkFileLocation(t, d, l, true, first, "源码", "已定位 bookmark")
	outside := l
	outside.Line = 99
	checkFileLocation(t, d, outside, false, first, "源码", "行列超出已读原文")

	moved := editor.Pos{Line: 1, Col: 2}
	d.Code.GoTo(moved)
	d.Mode = "阅读"
	if !d.ApplyRead(d.BeginRead(), d.Disk) {
		t.Fatal("refresh of the current version was rejected")
	}
	checkFileLocation(t, d, l, true, moved, "阅读", "已定位 bookmark")

	next := d.Disk
	next.Version, next.Text = "v2", "new\nsecond\nbookmark"
	if !d.ApplyRead(d.BeginRead(), next) {
		t.Fatal("new version was rejected")
	}
	if d.LocationFeedback != "原定位版本已变化；请显式重新定位" {
		t.Errorf("feedback after read = %q", d.LocationFeedback)
	}
	stale := l
	l.Version, l.Line = next.Version, 3
	p := editor.Pos{Line: 2, Col: 1}
	checkFileLocation(t, d, l, true, p, "源码", "已定位 bookmark")
	checkFileLocation(t, d, stale, false, p, "源码", "定位失效或正文不完整")
	foreign := l
	foreign.Ref.Window = "w2"
	checkFileLocation(t, d, foreign, false, p, "源码", "定位失效或正文不完整")
}

func TestFileDocumentLocateAcrossSaveConfirmation(t *testing.T) {
	d := fileTestDocument("one\ntwo")
	defer d.Close()
	l := codeeditor.FileLocation{Ref: d.Ref, Version: d.Disk.Version, ID: "bookmark", Line: 1, Column: 2}
	checkFileLocation(t, d, l, true, editor.Pos{Line: 0, Col: 1}, "源码", "已定位 bookmark")
	d.Editor.Buffer.Set("new\nsecond\nbookmark")
	save, ok := d.BeginSave()
	if !ok || !d.ApplySave(save, codeeditor.FileSaveReply{State: status.SaveUnknown}) {
		t.Fatal("could not retain the save for confirmation")
	}
	d.Editor.Buffer.Set("later draft")
	next := d.Disk
	next.Version, next.Text = "v2", save.Text
	if !d.ApplyRead(d.BeginRead(), next) || d.Conflict == nil {
		t.Fatal("expected a protected observation of the pending write")
	}
	moved := editor.Pos{Line: 1, Col: 2}
	d.Code.GoTo(moved)
	d.Mode = "阅读"
	checkFileLocation(t, d, l, true, moved, "阅读", "已定位 bookmark")
	if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: next.Version}) {
		t.Fatal("confirmation was rejected")
	}
	if d.LocationFeedback != "原定位版本已变化；请显式重新定位" {
		t.Errorf("feedback after confirmation = %q", d.LocationFeedback)
	}
	l.Version, l.Line = next.Version, 3
	checkFileLocation(t, d, l, true, editor.Pos{Line: 2, Col: 1}, "源码", "已定位 bookmark")
	if d.Editor.Buffer.String() != "later draft" || !d.Editor.Buffer.CanUndo() || !d.Dirty() {
		t.Error("locating in confirmed source lost the newer draft or its undo history")
	}
}

func TestFileDocumentLocateUnicodeColumns(t *testing.T) {
	d := codeeditor.NewFileDocument(fileTestRef())
	defer d.Close()
	// A complete snapshot without a version still supports source navigation.
	s := codeeditor.FileSnapshot{Ref: d.Ref, Text: "head\r\n界🙂e\u0301\r\n", State: codeeditor.FileComplete}
	if !d.ApplyRead(d.BeginRead(), s) {
		t.Fatal("read rejected")
	}
	l := codeeditor.FileLocation{Ref: d.Ref, ID: "mark", Line: 2, Column: 3}
	p := editor.Pos{Line: 1, Col: len("界🙂")}
	checkFileLocation(t, d, l, true, p, "源码", "已定位 mark")
	for _, outside := range []struct{ line, column int }{{0, 1}, {2, 0}, {2, 6}, {3, 2}} {
		bad := l
		bad.Line, bad.Column = outside.line, outside.column
		checkFileLocation(t, d, bad, false, p, "源码", "行列超出已读原文")
	}
	l.ID, l.Column = "end", 5
	checkFileLocation(t, d, l, true, editor.Pos{Line: 1, Col: len("界🙂e\u0301")}, "源码", "已定位 end")
	l.ID, l.Line, l.Column = "empty", 3, 1
	checkFileLocation(t, d, l, true, editor.Pos{Line: 2, Col: 0}, "源码", "已定位 empty")
	s.Text = "head"
	if !d.ApplyRead(d.BeginRead(), s) {
		t.Fatal("replacement read rejected")
	}
	checkFileLocation(t, d, l, false, d.Code.CursorPos(), "源码", "行列超出已读原文")
}
