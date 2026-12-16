package codeeditor_test

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/status"
	"testing"
)

func fileTestRef() filetree.FileRef {
	return filetree.FileRef{Server: "A", Session: "甲", Root: "/项目", Source: "disk", Window: "w1", Path: "/项目/中文 空格 [a].md"}
}
func fileTestDocument(text string) *codeeditor.FileDocument {
	r := fileTestRef()
	d := codeeditor.NewFileDocument(r)
	d.ApplyRead(d.BeginRead(), codeeditor.FileSnapshot{Ref: r, Version: "v1", Text: text, Kind: "markdown", State: codeeditor.FileComplete, Writable: true, Encoding: "UTF-8"})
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
	if d.ApplySave(old, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("wrong window")
	}
	if !d.ApplySave(tok, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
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

func TestDirtyTracksBufferIdentityAndSavedBaseline(t *testing.T) {
	d := fileTestDocument("saved")
	if d.Dirty() {
		t.Fatal("freshly read document marked dirty")
	}
	d.Editor.Buffer = editor.NewBuffer("draft")
	if !d.Dirty() {
		t.Fatal("replacement buffer marked clean")
	}
	req, ok := d.BeginSave()
	if !ok || !d.ApplySave(req, codeeditor.FileSaveReply{State: status.Confirmed, Version: "next"}) || d.Dirty() {
		t.Fatal("confirmed draft marked dirty")
	}
}

func TestFileDocumentCloseNilSafeAndIdempotent(t *testing.T) {
	var nilDoc *codeeditor.FileDocument
	nilDoc.Close()
	nilDoc.Close()

	d := fileTestDocument("saved")
	d.Editor.Buffer.Set("draft")
	saveTok, ok := d.BeginSave()
	if !ok {
		t.Fatal("expected BeginSave before Close")
	}
	readTok := d.BeginRead()
	revBefore := d.Revision()

	d.Close()
	revAfterFirst := d.Revision()
	if revAfterFirst != revBefore+1 {
		t.Fatalf("first Close revision = %d, want %d", revAfterFirst, revBefore+1)
	}
	if d.Editable() {
		t.Fatal("closed document remained editable")
	}
	if d.ApplyRead(readTok, codeeditor.FileSnapshot{Ref: d.Ref, Version: "v2", Text: "new", Kind: "markdown", State: codeeditor.FileComplete, Writable: true, Encoding: "UTF-8"}) {
		t.Fatal("closed document accepted late read")
	}
	if d.ApplySave(saveTok, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("closed document accepted late save")
	}

	d.Close()
	d.Close()
	if got := d.Revision(); got != revAfterFirst {
		t.Fatalf("repeated Close bumped revision from %d to %d", revAfterFirst, got)
	}
}
