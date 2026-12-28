package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

// Typing a line number and pressing Enter in one handler must jump to the
// typed line rather than the stale one.
func TestLineCommitAndSubmitInOneHandler(t *testing.T) {
	var c *ui.Context
	d := editor.DiffState{Old: editor.NewBuffer("one\ntwo\nthree"), New: editor.NewBuffer("aaa\nbbb\nccc")}
	tt := tester(t, func() {
		c = ui.Current()
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220, Controls: true})
	}, 760, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyG)
	tt.Key(ui.Ctrl, ui.KeyA)
	c.Post(func() {
		tt.Type("3")
		tt.Key(0, ui.KeyEnter)
	})
	tt.Frame()
	if d.CursorPos().Line != 2 {
		t.Fatalf("line after submit = %d, want 2", d.CursorPos().Line)
	}
}
