package codeeditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func documentView(t *testing.T, d *codeeditor.FileDocument) *testkit.Harness {
	return testkit.New(t, func() {
		c := ui.Current()
		ui.Column().Children(func() {
			ui.Text(func() string { return d.ModeText(c.Locale()) })
			ui.Text(func() string { return d.ReadOnlyText(c.Locale()) })
			ui.Text(func() string { return d.LocationText(c.Locale()) })
			status.SaveFeedback(func() status.SaveState { d.Revision(); return d.Feedback }, func() string { return d.DetailText(c.Locale()) })
		})
	}, testkit.WithSize(720, 300))
}

func checkDocumentLabels(t *testing.T, view *testkit.Harness, zh, en string) {
	t.Helper()
	for _, pair := range []struct{ tag, label string }{{"zh-Hans", zh}, {"en", en}} {
		view.SetLocale(pair.tag)
		if !slices.Contains(view.Texts(), pair.label) {
			t.Fatalf("%s: want %q in %v", pair.tag, pair.label, view.Texts())
		}
	}
}

func TestDocumentReadOnlyMessages(t *testing.T) {
	for _, tc := range []struct {
		name, zh, en string
		change       func(*codeeditor.FileSnapshot)
	}{
		{"UnknownVersion", "读取版本未知，无法安全保存", "The file version is unknown. Saving is unavailable.", func(s *codeeditor.FileSnapshot) { s.Version = "" }},
		{"Incomplete", "正文未完整读取", "The file content is incomplete.", func(s *codeeditor.FileSnapshot) { s.State = codeeditor.FilePartial }},
		{"Unsupported", "此格式不支持文本编辑", "This format does not support text editing.", func(s *codeeditor.FileSnapshot) { s.Kind = "image" }},
		{"Outside", "Workspace 外文件仅可只读", "Files outside the workspace are read-only.", func(s *codeeditor.FileSnapshot) { s.Outside = true }},
		{"ReadOnly", "当前文件为只读，不可写入", "This file is read-only.", func(s *codeeditor.FileSnapshot) { s.Writable = false }},
		{"Encoding", "仅支持无损 UTF-8 文本；此编码或二进制内容只读", "Only lossless UTF-8 text can be edited. This encoding or binary content is read-only.", func(s *codeeditor.FileSnapshot) { s.Encoding = "UTF-16" }},
		{"LineEndings", "混合或独立 CR 换行只读，避免静默改写", "Mixed or CR-only line endings are read-only to preserve the original text.", func(s *codeeditor.FileSnapshot) { s.Text = "one\rtwo" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fileTestDocument("line")
			defer d.Close()
			s := d.Disk
			tc.change(&s)
			if !d.ApplyRead(d.BeginRead(), s) || d.Editable() {
				t.Fatal("expected read-only snapshot")
			}
			checkDocumentLabels(t, documentView(t, d), tc.zh, tc.en)
		})
	}
}

func TestDocumentLocationMessages(t *testing.T) {
	d := fileTestDocument("line")
	defer d.Close()
	view := documentView(t, d)
	l := codeeditor.FileLocation{Ref: d.Ref, Version: d.Disk.Version, ID: "mark", Line: 1, Column: 2}
	if !d.Locate(l) {
		t.Fatal("valid location rejected")
	}
	checkDocumentLabels(t, view, "已定位 mark", "Located mark")
	l.Line++
	if d.Locate(l) {
		t.Fatal("out-of-range line accepted")
	}
	checkDocumentLabels(t, view, "行列超出已读原文", "The line or column is outside the loaded text.")
	s := d.Disk
	s.Version = "updated"
	if !d.ApplyRead(d.BeginRead(), s) {
		t.Fatal("refresh rejected")
	}
	checkDocumentLabels(t, view, "原定位版本已变化；请显式重新定位", "The file version changed. Locate the position again.")
	if d.Locate(l) {
		t.Fatal("stale location accepted")
	}
	checkDocumentLabels(t, view, "定位失效或正文不完整", "The location is stale or the file is incomplete.")
}

func TestDocumentHostMessageOverrides(t *testing.T) {
	d := fileTestDocument("line")
	defer d.Close()
	d.ReadOnlyReason = "Host policy"
	if d.Editable() {
		t.Fatal("host read-only reason ignored")
	}
	view := documentView(t, d)
	checkDocumentLabels(t, view, d.ReadOnlyReason, d.ReadOnlyReason)
	d.ReadOnlyReason = ""
	d.Editor.Buffer.Set("draft")
	s := d.Disk
	s.Version = "updated"
	if !d.ApplyRead(d.BeginRead(), s) || d.Conflict == nil {
		t.Fatal("expected a conflict")
	}
	d.Detail = "Host conflict details"
	d.Refresh()
	checkDocumentLabels(t, view, d.Detail, d.Detail)
}
