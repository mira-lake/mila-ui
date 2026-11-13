package codeeditor_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestCodeEditorCopyFeedbackTracksBufferIdentity(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("first document")}
	copyEnabled := true
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Controls: true, Copy: copyEnabled})
	}, 480, 420)
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已复制编辑内容") || tt.Clipboard() != "first document" {
		t.Fatal("initial copy did not confirm the original buffer")
	}
	originalVersion := state.Buffer.Version()
	state.Buffer = editor.NewBuffer("second document")
	if state.Buffer.Version() != originalVersion {
		t.Fatal("fixture buffers must have the same version")
	}
	tt.Frame()
	if tt.HasText("已复制编辑内容") {
		t.Fatal("same-version replacement inherited the original copy confirmation")
	}
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "second document" || !tt.HasText("已复制编辑内容") {
		t.Fatal("copying the replacement buffer did not provide fresh confirmation")
	}
	tt.Advance(1999 * time.Millisecond)
	if !tt.HasText("已复制编辑内容") {
		t.Fatal("copy confirmation expired before two seconds")
	}
	tt.Advance(time.Millisecond)
	if tt.HasText("已复制编辑内容") {
		t.Fatal("copy confirmation remained at two seconds")
	}
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	copyEnabled = false
	tt.Frame()
	if tt.HasText("已复制编辑内容") || tt.HasText("复制编辑内容") {
		t.Fatal("disabling copy retained its action or confirmation")
	}
	copyEnabled = true
	tt.Frame()
	if tt.HasText("已复制编辑内容") {
		t.Fatal("re-enabling copy restored stale confirmation")
	}
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "second document" || !tt.HasText("已复制编辑内容") {
		t.Fatal("recopy after re-enabling did not use the current buffer")
	}
}
