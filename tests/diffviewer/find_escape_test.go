package diffviewer_test

import (
	"strings"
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

func TestSplitFindReturnsToNewMatchOrOpeningPane(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		side        editor.DiffSide
		want        string
	}{
		{"button", "before", editor.DiffOld, "after"},
		{"new match", "after", editor.DiffNew, "X"},
		{"previous", "same", editor.DiffOld, "same"},
		{"line panel", "before", editor.DiffNew, "afterX"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old, next := "before", "after"
			if tc.name == "previous" {
				old, next = "same", "same"
			}
			d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(next), Editable: true, ExpandUnchanged: true, NoCaretFind: tc.name == "line panel"}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260}) }, 920, 440)
			tt.SetLocale("en")
			focusNativeCode(t, tt, "New text")
			tt.Key(0, ui.KeyEnd)
			focusNativeCode(t, tt, "Old text")
			if tc.name == "line panel" {
				tt.Key(ui.Ctrl, ui.KeyG)
				focusNativeCode(t, tt, "New text")
				tt.Key(0, ui.KeyEnd)
			}
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(tc.query)
			switch tc.name {
			case "button":
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEscape)
			case "line panel":
				focusNativeCode(t, tt, "Old text")
				clickEditingTool(t, tt, "Close find")
			case "previous":
				clickEditingTool(t, tt, "Previous match")
				clickEditingTool(t, tt, "Close find")
			default:
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			tt.Type("X")
			if _, visible := tt.AccessNamed("Find text"); visible || d.ActiveSide() != tc.side || d.New.String() != tc.want {
				t.Fatalf("visible=%t side=%v new=%q", visible, d.ActiveSide(), d.New.String())
			}
		})
	}
}

func TestCloseFindRevealsReturningEditableCaret(t *testing.T) {
	ctx := strings.Repeat("context\n", 60)
	d := editor.DiffState{Old: editor.NewBuffer(ctx + "before"), New: editor.NewBuffer(ctx + "after"), Editable: true, ExpandUnchanged: true, NoCaretFind: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220}) }, 920, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("before")
	clickEditingTool(t, tt, "Next match")
	if d.ScrollY() == 0 {
		t.Fatal("did not reach old match")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	y := d.LineTop(editor.DiffNew, d.CursorPos().Line) - d.ScrollY()
	if d.ActiveSide() != editor.DiffNew || y < 0 || y >= d.ViewportHeight() {
		t.Fatalf("returned to side %v with caret at %g", d.ActiveSide(), y)
	}
}

func TestReopenFindReturnsToLatestPane(t *testing.T) {
	for _, tc := range []struct{ first, last, query, want string }{
		{"New text", "Old text", "before", "after"},
		{"Old text", "New text", "nomatch", "afterX"},
	} {
		t.Run(tc.last, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), Editable: true}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260}) }, 920, 440)
			tt.SetLocale("en")
			focusNativeCode(t, tt, tc.first)
			tt.Key(ui.Cmd, ui.KeyF)
			focusNativeCode(t, tt, tc.last)
			tt.Key(0, ui.KeyEnd)
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(tc.query)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tt.Type("X")
			if d.BarOpen() || !tt.Focused(tc.last) || d.New.String() != tc.want {
				t.Fatalf("open=%v active=%v new=%q", d.BarOpen(), d.ActiveSide(), d.New.String())
			}
		})
	}
}

func TestClosingFindKeepsOtherPaneLineBar(t *testing.T) {
	for _, origin := range []string{"Old text", "New text"} {
		t.Run(origin, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), Editable: true}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260}) }, 920, 440)
			tt.SetLocale("en")
			focusNativeCode(t, tt, origin)
			tt.Key(ui.Ctrl, ui.KeyG)
			if !tt.Focused("Go to line") {
				t.Fatal("line bar did not open")
			}
			focusNativeCode(t, tt, "Old text")
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("before")
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			_, find := tt.AccessNamed("Find text")
			_, line := tt.AccessNamed("Close go to line")
			if find || line != (origin == "New text") || !tt.Focused("Old text") {
				t.Fatalf("find=%t line=%t old focus=%t", find, line, tt.Focused("Old text"))
			}
		})
	}
}
