package diffviewer_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestDiffViewerCopyFeedbackTracksNewBufferIdentity(t *testing.T) {
	state := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("first document")}
	copyNew := true
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &state, diffviewer.DiffViewerOptions{Controls: true, CopyNew: copyNew})
	}, 620, 420)
	tt.SetClipboard("previous")
	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "previous" || tt.HasText("已复制新版本文本") || !tt.HasText("复制失败") {
		t.Fatalf("refused copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
	tt.FailClipboard(nil)
	if err := tt.Click("复制失败"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已复制新版本文本") || tt.Clipboard() != "first document" {
		t.Fatal("initial copy did not confirm the original new buffer")
	}
	originalVersion := state.New.Version()
	state.New = editor.NewBuffer("second document")
	if state.New.Version() != originalVersion {
		t.Fatal("fixture buffers must have the same version")
	}
	tt.Frame()
	if tt.HasText("已复制新版本文本") {
		t.Fatal("same-version replacement inherited the original copy confirmation")
	}
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "second document" || !tt.HasText("已复制新版本文本") {
		t.Fatal("copying the replacement buffer did not provide fresh confirmation")
	}
	tt.Advance(1999 * time.Millisecond)
	if !tt.HasText("已复制新版本文本") {
		t.Fatal("copy confirmation expired before two seconds")
	}
	tt.Advance(time.Millisecond)
	if tt.HasText("已复制新版本文本") {
		t.Fatal("copy confirmation remained at two seconds")
	}
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	copyNew = false
	tt.Frame()
	if tt.HasText("已复制新版本文本") || tt.HasText("复制新版本文本") {
		t.Fatal("disabling copy retained its action or confirmation")
	}
	copyNew = true
	tt.Frame()
	if tt.HasText("已复制新版本文本") {
		t.Fatal("re-enabling copy restored stale confirmation")
	}
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "second document" || !tt.HasText("已复制新版本文本") {
		t.Fatal("recopy after re-enabling did not use the current buffer")
	}
	state.New.Reset("edited\r\nbuffer")
	tt.Frame()
	if tt.HasText("已复制新版本文本") {
		t.Fatal("editing the same buffer retained its previous copy confirmation")
	}
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "edited\nbuffer" || !tt.HasText("已复制新版本文本") {
		t.Fatalf("copy after edit: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
}

func TestDiffViewerCopyPressDoesNotCrossBufferSwap(t *testing.T) {
	state := editor.DiffState{Old: editor.NewBuffer("base"), New: editor.NewBuffer("original")}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &state, diffviewer.DiffViewerOptions{Controls: true, CopyNew: true})
	}, 480, 420)
	const label = "复制新版本文本"
	button, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing copy tool")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.SetClipboard("previous")
	tt.Press(x, y)
	state.New = editor.NewBuffer("replacement")
	tt.Frame()
	tt.Release(x, y)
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
