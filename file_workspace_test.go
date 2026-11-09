package mila

import "testing"

func TestFileWorkspaceReuseCloseGuard(t *testing.T) {
	var w FileWorkspace
	r := fileTestRef()
	a := w.Open(r)
	r.Path = "/other/中文 空格 [a].md"
	b := w.Open(r)
	r.Path = "/third/中文 空格 [a].md"
	cc := w.Open(r)
	if w.Open(a.Ref) != a || len(w.Items) != 3 {
		t.Fatal("dedup")
	}
	w.Current = b
	if !w.RequestClose(a) || w.Current != b {
		t.Fatal("noncurrent jumped")
	}
	w.RequestClose(b)
	if w.Current != cc {
		t.Fatal("next")
	}
	w.RequestClose(cc)
	if w.Current != nil {
		t.Fatal("last")
	}
	a = w.Open(fileTestRef())
	a.adopt(FileSnapshot{Ref: a.Ref, State: FileComplete, Text: "disk", Version: "1", Kind: "text", Writable: true, Encoding: "UTF-8"})
	a.Editor.Buffer.Set("draft")
	r = a.Ref
	r.Path = "/clean"
	w.Open(r)
	if w.RequestLeave() {
		t.Fatal("noncurrent dirty ignored")
	}
	w.CancelLeave()
	w.Current = a
	tok, _ := a.BeginSave()
	if w.RequestClose(a) {
		t.Fatal("saving closed")
	}
	a.ApplySave(tok, FileSaveReply{State: SaveUnknown})
	if w.RequestClose(a) {
		t.Fatal("unknown closed")
	}
}
