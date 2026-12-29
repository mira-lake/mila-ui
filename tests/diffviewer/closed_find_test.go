package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestReplaceShortcutRetiresWithFindBar(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("cat cat"), Editable: true}
	d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		editor.DefaultFindBar(bar, f)
		if f.Replacing().Peek() {
			bar.OnShortcut(0, ui.KeyF8, f.ReplaceAll)
		}
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 280}) }, 1200, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	input := func(label, text string) {
		field, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		tt.ClickAt(field.Bounds.Center())
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(text)
	}

	tt.Key(ui.Ctrl, ui.KeyH)
	input("Find", "cat")
	input("Replace", "wolf")
	if err := tt.Click("⇄"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Ctrl, ui.KeyF)
	input("Find", "cat")
	tt.Key(0, ui.KeyF8)
	if got := d.New.String(); got != "cat cat" || d.New.CanUndo() {
		t.Fatalf("closed replace shortcut edited text to %q", got)
	}
}

func TestPanelKeyOnlyReachesCurrentRenderer(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyF, ui.KeyG} {
		d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new")}
		var hits int
		observe := func(bar ui.Element) {
			bar.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyF8 {
					hits++
				}
				return false
			})
		}
		d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
			editor.DefaultFindBar(bar, f)
			observe(bar)
		}
		d.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
			editor.DefaultGoToLine(bar, g)
			observe(bar)
		}
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 280}) }, 1200, 420)
		tt.SetLocale("en")
		focusNativeCode(t, tt, "New text")
		for i := 1; i <= 3; i++ {
			tt.Key(ui.Ctrl, key)
			tt.Key(0, ui.KeyF8)
			if hits != i {
				t.Fatalf("panel %v after %d presses got %d calls", key, i, hits)
			}
			tt.Key(0, ui.KeyEscape)
		}
	}
}
