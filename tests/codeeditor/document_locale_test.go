package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestDocumentMessagesFollowWindowLocale(t *testing.T) {
	page := gallery.New()
	defer page.Close()
	page.ComponentsOnly = true
	page.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := ui.NewTester(page.View, 1440, 1000)
	d := page.CodeEditors.Forms[10].Document
	d.Editor.Buffer.Set("draft")
	save, ok := d.BeginSave()
	if !ok {
		t.Fatal("save rejected")
	}
	tt.SetLocale("en")
	if !tt.HasText("Reading") {
		t.Fatal(tt.Texts())
	}
	s := d.Disk
	s.Writable = false
	if !d.ApplyRead(d.BeginRead(), s) || !d.Locate(codeeditor.FileLocation{Ref: s.Ref, Version: s.Version, ID: "mark", Line: 1, Column: 1}) {
		t.Fatal("read or location rejected")
	}
	s.Version = "v2"
	if !d.ApplyRead(d.BeginRead(), s) {
		t.Fatal("conflict observation rejected")
	}
	for _, locale := range []string{"zh-Hans", "en", "zh-Hans"} {
		tt.SetLocale(locale)
		want := []string{"源码", "当前文件为只读，不可写入", "磁盘观察已变化；本地稿保留，请核对", "已定位 mark"}
		if locale == "en" {
			want = []string{"Source", "This file is read-only.", "The file changed on disk. Review the changes before saving your draft.", "Located mark"}
		}
		for _, label := range want {
			if !tt.HasText(label) {
				t.Fatalf("%s: missing %q in %v", locale, label, tt.Texts())
			}
		}
		if d.Feedback != status.Saving || d.Editor.Buffer.String() != "draft" || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
			t.Fatal("draft, undo or save state changed")
		}
	}
	// Even a host receipt identical to the earlier built-in message is verbatim.
	receipt := d.Detail
	if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.SaveFailed, Detail: receipt}) {
		t.Fatal("receipt rejected")
	}
	d.Mode, d.ReadOnlyReason, d.LocationFeedback = "Custom mode", "", "Custom location"
	tt.SetLocale("en")
	if !tt.HasText(receipt) || !tt.HasText("Custom mode") || !tt.HasText("Custom location") || tt.HasText("This file is read-only.") || d.Editable() {
		t.Fatal(tt.Texts())
	}
}
