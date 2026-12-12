package gallery

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestGalleryCloseClosesConstructedCodeEditorDocuments(t *testing.T) {
	s := New()
	owners := []*codeEditorDemo{
		s.CodeEditors.form(10, false),
		s.CodeEditors.form(10, true),
		s.CodeEditors.module(10),
	}
	for _, owner := range owners {
		if owner.Document == nil {
			t.Fatal("document demo did not construct its file document")
		}
	}
	pending := owners[0]
	pending.loadFile()
	pending.Views[0].Buffer.Set("unsaved draft")
	pending.beginSave(time.Now())
	if pending.Pending == nil || pending.Due.IsZero() {
		t.Fatal("save fixture did not create a pending owner and deadline")
	}
	saveToken := pending.Pending.Token
	readToken := owners[1].Document.BeginRead()
	s.Close()
	for _, owner := range owners {
		if owner.Document.Editable() {
			t.Fatal("closed gallery left a constructed document editable")
		}
		if owner.Pending != nil || !owner.Due.IsZero() {
			t.Fatal("closed gallery retained a pending save owner or deadline")
		}
	}
	if pending.Document.ApplySave(saveToken, codeeditor.FileSaveReply{State: status.Confirmed, Version: "late"}) {
		t.Fatal("closed gallery accepted a late save receipt")
	}
	lateRead := owners[1].Document.Disk
	lateRead.Version = "late"
	if owners[1].Document.ApplyRead(readToken, lateRead) {
		t.Fatal("closed gallery accepted a late read receipt")
	}
	version, text := pending.Document.Disk.Version, pending.Document.Disk.Text
	s.Close()
	if pending.Document.Disk.Version != version || pending.Document.Disk.Text != text {
		t.Fatal("repeated close changed the disposed document")
	}
}
