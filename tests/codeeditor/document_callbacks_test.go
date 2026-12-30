package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestReadPublishesBaselineBeforeEdit(t *testing.T) {
	d := fileTestDocument("a")
	defer d.Close()
	var sent codeeditor.FileSave
	defer d.Editor.Buffer.OnEdit(func(
		_, _ editor.Snapshot, _ []editor.Change,
	) {
		if d.Dirty() {
			sent, _ = d.BeginSave()
		}
	})()

	s := d.Disk
	s.Text, s.Version = "b", "v2"
	d.ApplyRead(d.BeginRead(), s)
	if sent.Request != 0 {
		t.Fatalf("clean read triggered save request: %+v", sent)
	}
	d.Editor.Buffer.Set("draft")
	if sent.Text != "draft" || sent.Version != "v2" {
		t.Fatal("edit after reload did not start save")
	}
}

func TestSaveFromConfirmationEdit(t *testing.T) {
	d := fileTestDocument("a")
	defer d.Close()
	d.Editor.Buffer.Set("b")
	first, _ := d.BeginSave()
	d.Editor.Buffer.Set("c")

	var next codeeditor.FileSave
	defer d.Code.Buffer.OnEdit(func(
		_, _ editor.Snapshot, _ []editor.Change,
	) {
		if d.Dirty() {
			next, _ = d.BeginSave()
		}
	})()

	d.ApplySave(first, codeeditor.FileSaveReply{
		State: status.Confirmed, Version: "v2",
	})
	if next.Text != "c" || next.Version != "v2" || !d.ApplySave(next,
		codeeditor.FileSaveReply{
			State: status.Confirmed, Version: "v3",
		}) {
		t.Fatal("second save token cleared by outer confirmation")
	}
	if d.Dirty() || d.Disk.Text != "c" {
		t.Fatal("latest draft was not saved")
	}
}
