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
	copyNew := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		ui.DynamicOn(copyNew.Get, func(showCopy bool) {
			diffviewer.DiffViewer(&state, diffviewer.Options{Revision: rev.Get, Controls: true, CopyNew: showCopy})
		})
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
	rev.Set(rev.Peek() + 1)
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
	// Click and Advance each render a 16 ms frame.
	tt.Advance((1999 - 32) * time.Millisecond)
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
	copyNew.Set(false)
	tt.Frame()
	if tt.HasText("已复制新版本文本") || tt.HasText("复制新版本文本") {
		t.Fatal("disabling copy retained its action or confirmation")
	}
	copyNew.Set(true)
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
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&state, diffviewer.Options{Revision: rev.Get, Controls: true, CopyNew: true})
	}, 480, 420)
	const label = "复制新版本文本"
	button, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing copy tool")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.SetClipboard("previous")
	tt.Press(ui.Point{X: x, Y: y}, 0)
	state.New = editor.NewBuffer("replacement")
	rev.Set(rev.Peek() + 1)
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
