package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestEscapeAfterFindLayoutChange(t *testing.T) {
	d := editor.DiffState{
		Old:           editor.NewBuffer("old"),
		New:           editor.NewBuffer("new"),
		LineSelection: true,
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260, Controls: true}) }, 920, 440)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)

	for _, label := range []string{"Unified view", "Close find"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()

	d.SetSelectedLines(
		editor.DiffLineRange{Side: editor.DiffNew}, true)
	focusNativeCode(t, tt, "New text")
	// Collapse the native text selection so Escape reaches the line selection.
	tt.Key(0, ui.KeyRight)
	if _, ok := d.SelectedLines(); !ok {
		t.Fatal("lost line selection before Escape")
	}
	tt.Key(0, ui.KeyEscape)

	_, visible := tt.AccessNamed("Find text")
	_, selected := d.SelectedLines()
	if visible || selected {
		t.Fatalf("visible=%v open=%v selected=%v",
			visible, d.BarOpen(), selected)
	}
}

func TestFindReturnsToOriginalPane(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), Editable: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260}) }, 920, 440)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(0, ui.KeyEnd)
	focusNativeCode(t, tt, "Old text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("before")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Type("X")
	if d.BarOpen() || d.ActiveSide() != editor.DiffOld || d.New.String() != "after" {
		t.Fatalf("side %v, new text %q", d.ActiveSide(), d.New.String())
	}
}
