package codeeditor_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestCodeEditorCopyFeedbackTracksBufferIdentity(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("first document")}
	copyEnabled := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	tt := testkit.New(t, func() {
		ui.DynamicOn(copyEnabled.Get, func(on bool) {
			codeeditor.CodeEditor(&state, codeeditor.Options{Revision: rev.Get, Controls: true, Copy: on})
		})
	}, testkit.WithSize(480, 420))
	tt.SetClipboard("previous")
	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "previous" || tt.HasText("已复制编辑内容") || !tt.HasText("复制失败") {
		t.Fatalf("refused copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
	tt.FailClipboard(nil)
	if err := tt.Click("复制失败"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已复制编辑内容") || tt.Clipboard() != "first document" {
		t.Fatal("initial copy did not confirm the original buffer")
	}
	originalVersion := state.Buffer.Version()
	state.Buffer = editor.NewBuffer("second document")
	rev.Set(1)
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
	// Both Click and Advance include one 16 ms frame.
	tt.Advance((1999 - 2*16) * time.Millisecond)
	if wait, ok := tt.NextTimer(); !ok || wait != time.Millisecond {
		t.Fatalf("receipt deadline is %v away, want 1 ms", wait)
	}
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
	copyEnabled.Set(false)
	tt.Frame()
	if tt.HasText("已复制编辑内容") || tt.HasText("复制编辑内容") {
		t.Fatal("disabling copy retained its action or confirmation")
	}
	copyEnabled.Set(true)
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
	state.Buffer.Reset("edited\r\nbuffer")
	tt.Frame()
	if tt.HasText("已复制编辑内容") {
		t.Fatal("editing the same buffer retained its previous copy confirmation")
	}
	if err := tt.Click("复制编辑内容"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "edited\nbuffer" || !tt.HasText("已复制编辑内容") {
		t.Fatalf("copy after edit: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
}

func TestCodeEditorCopyPressDoesNotCrossBufferSwap(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("original")}
	rev := ui.NewSignal(uint64(0))
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Revision: rev.Get, Controls: true, Copy: true})
	}, testkit.WithSize(480, 420))
	const label = "复制编辑内容"
	button, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing copy tool")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.SetClipboard("previous")
	tt.Press(ui.Point{X: x, Y: y}, 0)
	state.Buffer = editor.NewBuffer("replacement")
	rev.Set(1)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	if got := tt.Clipboard(); got != "previous" {
		t.Errorf("press on the original copy tool overwrote the clipboard with %q", got)
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "replacement" {
		t.Fatal("fresh copy did not export the replacement buffer")
	}
}
