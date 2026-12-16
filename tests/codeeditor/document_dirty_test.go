package codeeditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestFileDocumentDirtyAcrossChunksAndReceipts(t *testing.T) {
	prefix := strings.Repeat("const item = 1;\n", 520)
	base := prefix + "界\n"
	d := fileTestDocument(base)
	t.Cleanup(d.Close)
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&d.Editor, codeeditor.Options{
			Controls: true, Height: 220, Modified: d.Dirty, Revision: d.Revision,
		})
	}, testkit.WithSize(560, 360))
	tt.SetLocale("en")
	check := func(dirty bool) {
		t.Helper()
		tt.Frame()
		if d.Dirty() != dirty || tt.HasText("Modified") != dirty || tt.HasText("Unmodified") == dirty {
			t.Fatalf("expected dirty=%t in both document and status", dirty)
		}
	}
	edit := func(text string) {
		d.Editor.Buffer.Edit(editor.Edit{Start: len(prefix), End: len(base) - 1, Text: text})
	}
	check(false)
	edit("畍")
	check(true)
	edit("界")
	check(false)
	edit("文")
	save, ok := d.BeginSave()
	if !ok {
		t.Fatal("save rejected")
	}
	edit("字")
	if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) || d.Feedback != status.Unsaved {
		t.Fatal("confirmation lost newer edit")
	}
	check(true)
	d.Editor.Buffer.Undo()
	check(false)
	d.Editor.Buffer.Undo()
	check(true)
	d.Editor.Buffer.Redo()
	check(false)

	// A same-length disk change must still refresh both views.
	next := d.Disk
	next.Text, next.Version = base, "v3"
	if !d.ApplyRead(d.BeginRead(), next) || d.Editor.Buffer.String() != base || d.Code.Buffer.String() != base {
		t.Fatal("read did not replace both buffers")
	}
	check(false)
}

func TestFileDocumentSwapAtSameVersion(t *testing.T) {
	d := fileTestDocument("alpha")
	t.Cleanup(d.Close)
	clean, changed := editor.NewBuffer("alpha"), editor.NewBuffer("bravo")
	d.Editor.Buffer = clean
	if d.Dirty() || clean.Version() != changed.Version() {
		t.Fatal("expected same-version buffers and clean initial text")
	}
	d.Editor.Buffer = changed
	if !d.Dirty() {
		t.Fatal("cached result survived buffer replacement")
	}
	d.Editor.Buffer = nil
	if d.Dirty() {
		t.Fatal("missing buffer marked dirty")
	}
}

func TestFileDocumentNormalizedReadBack(t *testing.T) {
	for _, tc := range []struct {
		text     string
		editable bool
	}{{"a\r\nb\r\n", true}, {"a\r\nb\n", false}} {
		d := fileTestDocument(tc.text)
		t.Cleanup(d.Close)
		buf := d.Editor.Buffer
		version := buf.Version()
		if d.Dirty() || !d.ApplyRead(d.BeginRead(), d.Disk) || buf.Version() != version {
			t.Fatalf("unchanged read reset %q", tc.text)
		}
		if d.Editable() != tc.editable {
			t.Fatalf("unexpected editability for %q", tc.text)
		}
		buf.Edit(editor.Edit{Start: 2, End: 3, Text: "c"})
		if !d.Dirty() || !buf.Undo() || d.Dirty() {
			t.Fatalf("dirty state did not follow edit and undo for %q", tc.text)
		}
	}
}
