package diffviewer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func clickEditingTool(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}

func TestReplaceFoldedContext(t *testing.T) {
	for _, action := range []string{"button", "shortcut", "current", "layout"} {
		t.Run(action, func(t *testing.T) {
			rev := ui.NewSignal(uint64(0))
			prefix := strings.Repeat("cat\n", 15)
			d := editor.DiffState{Old: editor.NewBuffer(prefix + "old"), New: editor.NewBuffer(prefix + "catA"), Editable: true, ExpandUnchanged: true}
			old, before := d.Old.String(), d.New.String()
			tt := replaceViewer(t, &d, rev.Get, false)
			d.CollapseAll()
			rev.Set(1)
			tt.Frame()
			switch action {
			case "layout":
				clickEditingTool(t, tt, "Unified view")
				if d.ExpandUnchanged {
					t.Error("layout expanded hidden rows")
				}
				clickEditingTool(t, tt, "Replace all")
			case "current":
				clickEditingTool(t, tt, "Next match")
				clickEditingTool(t, tt, "Replace current")
				if strings.Count(d.New.String(), "dog") != 1 {
					t.Fatalf("visible match not replaced: %q", d.New.String())
				}
				return
			case "button":
				clickEditingTool(t, tt, "Replace all")
			case "shortcut":
				tt.Key(ui.Cmd, ui.KeyEnter)
			}
			if got := d.New.String(); got != strings.ReplaceAll(before, "cat", "dog") || d.Old.String() != old {
				t.Fatalf("replacement: %q", got)
			}
			d.New.Undo()
			if d.New.String() != before {
				t.Fatal("single undo did not restore the text")
			}
		})
	}
}

func TestReplacementTogglePreservesViewport(t *testing.T) {
	for _, mode := range []string{"expanded", "no matches", "old match"} {
		t.Run(mode, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer(strings.Repeat("old\n", 45)), New: editor.NewBuffer(strings.Repeat("new\n", 5) + "cat\n" + strings.Repeat("new\n", 39)), Editable: true, ExpandUnchanged: true}
			if mode == "old match" {
				prefix := strings.Repeat("same\n", 20)
				d.Old = editor.NewBuffer(prefix + "cat\n" + d.Old.String())
				d.New = editor.NewBuffer(prefix + strings.Repeat("new\n", 46))
				d.ExpandUnchanged = false
			}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300}) }, 880, 500)
			tt.SetLocale("en")
			clickEditingTool(t, tt, "Find in code")
			tt.Type("cat")
			if mode == "old match" {
				tt.Key(ui.Shift, ui.KeyEnter)
			}
			if mode == "no matches" {
				clickEditingTool(t, tt, "Regular expression")
				clickEditingTool(t, tt, "Find and replace")
				clickEditingTool(t, tt, "Replace all")
				clickEditingTool(t, tt, "Find and replace")
				d.SetScrollY(0)
				tt.Frame()
			}
			y := d.ScrollY()
			for range 3 {
				clickEditingTool(t, tt, "Find and replace")
				tt.Frame()
				if d.ScrollY() != y || mode == "old match" && d.ExpandUnchanged {
					t.Fatalf("opening changed viewport: %g -> %g, expanded=%v", y, d.ScrollY(), d.ExpandUnchanged)
				}
				clickEditingTool(t, tt, "Find and replace")
			}
		})
	}
}

func TestReplaceAfterMovingOldCaret(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("cat1\ncat2\ncat3\n"), New: editor.NewBuffer("catA\ncatB\n"), Editable: true, ExpandUnchanged: true}
	tt := replaceViewer(t, &d, nil, false)
	for i := 0; i < 5 && !tt.HasText("1 of 5"); i++ {
		clickEditingTool(t, tt, "Next match")
	}
	if !tt.HasText("1 of 5") {
		t.Fatal(tt.Texts())
	}
	pane, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: pane.Bounds.Y + 48})
	tt.Key(0, ui.KeyHome)
	if d.CursorPos().Line != 2 {
		t.Fatal(d.CursorPos())
	}
	for i := 0; i < 5 && d.New.String() == "catA\ncatB\n"; i++ {
		clickEditingTool(t, tt, "Replace current")
	}
	if d.New.String() != "dogA\ncatB\n" {
		t.Fatalf("first replacement: %q", d.New.String())
	}
	clickEditingTool(t, tt, "Replace current")
	if d.New.String() != "dogA\ndogB\n" {
		t.Fatal(d.New.String())
	}
	if err := tt.Focus("Replacement text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Replacement text") || d.New.String() != "dogA\ndogB\n" {
		t.Fatal("no editable matches")
	}
}

func TestReplaceDenseOldMatches(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer(strings.Repeat("cat ", 50000)), New: editor.NewBuffer("cat"), Editable: true, ExpandUnchanged: true}
	tt := replaceViewer(t, &d, nil, false)
	clickEditingTool(t, tt, "Regular expression")
	clickEditingTool(t, tt, "Next match")
	if !tt.HasText("1 of 50,001") {
		t.Fatal(tt.Texts())
	}
	clickEditingTool(t, tt, "Replace current")
	if !tt.HasText("2 of 50,001") {
		t.Fatal("expected one native navigation step")
	}
}
