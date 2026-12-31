package diffviewer_test

import (
	"errors"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func editingView(t *testing.T) (*ui.Tester, *editor.DiffState) {
	old := "package config\n\ntype Options struct {\n Name string\n Timeout int\n}\n\nfunc Default() Options {\n return Options{\n Name: preview,\n Timeout: 10,\n }\n}\n\nfunc Enabled() bool {\n return false\n}\n"
	next := strings.NewReplacer("10", "30", "false", "true").Replace(old)
	d := &editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(next), Editable: true, KeepScrollbars: true}
	tt := tester(t, func() { diffviewer.DiffViewer(d, diffviewer.Options{Controls: true, CopyNew: true, Height: 340}) }, 880, 520)
	tt.SetLocale("en")
	tt.Frame()
	return tt, d
}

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

func TestLayoutLeavesAuxiliaryInputAlone(t *testing.T) {
	for _, field := range []string{"annotation", "line action", "Find text", "Replacement text", "Go to line"} {
		t.Run(field, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("a\nb\n"), New: editor.NewBuffer("a\nc\n"), Editable: true}
			note := ui.NewSignal("hello")
			render := func() { ui.TextInput(note).Label(field) }
			switch field {
			case "annotation":
				d.Annotations = []editor.DiffAnnotation{{Side: editor.DiffNew, Line: 1, Height: 30, Key: "note"}}
				d.RenderAnnotation = func(editor.DiffAnnotation) { render() }
			case "line action":
				d.LineActions = []editor.DiffLineAction{{Side: editor.DiffNew, Line: 1, Key: "action"}}
				d.RenderLineActions = func(bar ui.Element, _ editor.DiffLineAction) { bar.Children(render) }
			}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300}) }, 880, 500)
			tt.SetLocale("en")
			switch field {
			case "Find text", "Replacement text":
				clickEditingTool(t, tt, "Find in code")
				if field == "Replacement text" {
					clickEditingTool(t, tt, "Find and replace")
				}
			case "Go to line":
				clickEditingTool(t, tt, field)
			}
			if err := tt.Focus(field); err != nil {
				t.Fatal(err)
			}
			clickEditingTool(t, tt, "Unified view")
			tt.Type("!")
			if d.New.String() != "a\nc\n" {
				t.Fatalf("typed into document: %q", d.New.String())
			}
		})
	}
}

func TestEditingLayoutRoundTrip(t *testing.T) {
	tt, d := editingView(t)
	pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + 90})
	tt.Key(ui.Cmd, ui.KeyEnd)
	if d.CursorPos().Line != 17 {
		t.Fatal(d.CursorPos())
	}
	before := d.New.String()
	for i, text := range []string{"abc", "def", "ghi", "jkl"} {
		if i == 2 {
			clickEditingTool(t, tt, "Find in code")
			tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + 90})
			tt.Key(ui.Cmd, ui.KeyEnd)
		}
		clickEditingTool(t, tt, "Unified view")
		tt.Type(text)
		before += text
		if d.New.String() != before {
			t.Fatalf("lost input at %v: %q", d.CursorPos(), d.New.String())
		}
	}
}

func TestCopyNewIcon(t *testing.T) {
	tt, d := editingView(t)
	p := buttonCenter(t, tt, "Copy new text")
	type face [15][15]color.RGBA
	icon := func() (out face) {
		tt.MoveTo(ui.Point{})
		tt.Advance(300 * time.Millisecond)
		im := tt.Image()
		for y := range out {
			for x := range out[y] {
				out[y][x] = im.RGBAAt(int(p.X)+x-7, int(p.Y)+y-7)
			}
		}
		return out
	}
	idle := icon()
	tt.FailClipboard(errors.New("refused"))
	tt.ClickAt(p)
	if icon() == idle {
		t.Error("unchanged failed copy icon")
	}
	tt.FailClipboard(nil)
	tt.ClickAt(p)
	if tt.Clipboard() != d.New.String() {
		t.Fatal("copy failed")
	}
	if copied := icon(); copied == idle || copied[0][0] == idle[0][0] {
		t.Error("missing copy feedback or active background")
	}
	tt.Advance(2 * time.Second)
	if icon() != idle {
		t.Error("copy icon did not reset")
	}
}

func TestEditingKeepsCaretVisibleWhenHunkDisappears(t *testing.T) {
	tt, d := editingView(t)
	pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	const line = 10
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, line)) + 8})
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Type("1")
	tt.Type("0")
	tt.Frame()
	top := d.LineTop(editor.DiffNew, line)
	if d.New.Line(line) != d.Old.Line(line) || top == d.LineTop(editor.DiffNew, line+1) || top < d.ScrollY() || top >= d.ScrollY()+d.ViewportHeight() {
		t.Fatalf("editing %q at y=%v, scroll=%v", d.New.Line(line), top, d.ScrollY())
	}
}

func TestEditingLineSurvivesRefolding(t *testing.T) {
	for _, mode := range []string{"wrap", "fit", "find", "delete", "undo", "original"} {
		t.Run(mode, func(t *testing.T) {
			tt, d := editingView(t)
			side, name, value := editor.DiffNew, "New text", "10"
			if mode == "original" {
				d.EditableOriginal = true
				side, name, value = editor.DiffOld, "Old text", "30"
			}
			d.Wrap = mode == "wrap"
			d.FitContent = mode == "fit"
			d.Refresh()
			tt.Frame()
			if mode == "find" {
				clickEditingTool(t, tt, "Find in code")
			}
			pane, _ := tt.AccessByRole(ui.RoleTextField, name)
			tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + float32(d.LineTop(side, 10)-d.ScrollY()) + 8})
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyLeft)
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.Key(ui.Shift, ui.KeyLeft)
			switch mode {
			case "delete":
				tt.Type("10\n")
				tt.Key(0, ui.KeyBackspace)
			case "undo":
				tt.Type(value)
				tt.Key(0, ui.KeyEnter)
				d.CollapseAll()
				tt.Frame()
				tt.Key(ui.Cmd, ui.KeyZ)
			default:
				tt.Type(value)
			}
			tt.Frame()
			line := d.CursorPos().Line
			y := d.LineTop(side, line)
			if line != 10 || d.New.Line(line) != d.Old.Line(line) || y == d.LineTop(side, line+1) {
				t.Fatalf("caret %v on %q at %g, next %g", d.CursorPos(), d.New.Line(line), y, d.LineTop(side, line+1))
			}
		})
	}
}

func TestEditingFarFromGapEdgeKeepsCaretOnScreen(t *testing.T) {
	for _, tc := range []struct {
		name   string
		render func(ui.Element, *editor.FindBar)
	}{{"default", nil}, {"host", editor.DefaultFindBar}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := strings.Repeat("context\n", 80)
			d := editor.DiffState{RenderFindBar: tc.render, Old: editor.NewBuffer(ctx + "a\n" + ctx + "old"), New: editor.NewBuffer(ctx + "b\n" + ctx + "new"), Editable: true, Wrap: true}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 240, Controls: true}) }, 920, 420)
			tt.SetLocale("en")
			clickEditingTool(t, tt, "Find in code")
			pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
			tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 80)-d.ScrollY()) + 8})
			tt.Key(0, ui.KeyEnd)
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.Type("a")
			for range 3 {
				tt.Frame()
			}
			top := d.LineTop(editor.DiffNew, 80)
			y := top - d.ScrollY()
			if d.CursorPos().Line != 80 || d.New.Line(80) != "a" || top == d.LineTop(editor.DiffNew, 81) || y < 0 || y >= d.ViewportHeight() {
				t.Fatalf("caret %v, line %q, top %g, y %g", d.CursorPos(), d.New.Line(80), top, y)
			}
		})
	}
}
