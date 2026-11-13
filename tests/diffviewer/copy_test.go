package diffviewer_test

import (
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
	if err := tt.Click("复制新版本文本"); err != nil {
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
}
