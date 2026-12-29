package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func replaceViewer(t *testing.T, d *editor.DiffState, rev func() uint64, scoped bool) *ui.Tester {
	t.Helper()
	tt := tester(t, func() {
		diffviewer.DiffViewer(d, diffviewer.Options{Height: 260, Controls: true, Revision: rev})
	}, 920, 440)
	tt.SetLocale("en")

	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("cat")
	if scoped {
		if err := tt.Click("Find in selection"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("1 of 1") {
			t.Fatal("scope not established")
		}
	}
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	tt.Type("dog")
	return tt
}

func TestFindSelectionExpiresOnBufferChange(t *testing.T) {
	t.Run("open", func(t *testing.T) { checkFindSelection(t, false) })
	t.Run("reopened", func(t *testing.T) { checkFindSelection(t, true) })
}

func checkFindSelection(t *testing.T, reopen bool) {
	t.Helper()
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{
		Old:      editor.NewBuffer("old"),
		New:      editor.NewBuffer("cat A cat"),
		Editable: true,
	}
	tt := replaceViewer(t, &d, rev.Get, true)
	options := []string{"Match case", "Whole word", "Regular expression"}
	for _, name := range options {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}

	if reopen {
		if err := tt.Click("Close find"); err != nil {
			t.Fatal(err)
		}
	}
	d.New = editor.NewBuffer("B cat cat")
	rev.Set(1)
	tt.Frame()

	if reopen {
		focusNativeCode(t, tt, "New text")
		tt.Key(ui.Cmd, ui.KeyF)
	}
	b, ok := tt.AccessNamed("Find in selection")
	if !ok || b.Checked {
		t.Fatal("expected the find bar to stay open without the previous selection")
	}
	for _, name := range options {
		if b, ok := tt.AccessNamed(name); !ok || !b.Checked {
			t.Fatalf("lost %s", name)
		}
	}
	for name, want := range map[string]string{"Find text": "cat", "Replacement text": "dog"} {
		if field, ok := tt.AccessByRole(ui.RoleTextField, name); !ok || field.Value != want {
			t.Fatalf("%s = %q, want %q", name, field.Value, want)
		}
	}
	if err := tt.Click("Replace all"); err != nil {
		t.Fatal(err)
	}
	if got := d.New.String(); got != "B dog dog" {
		t.Fatalf("fresh replace lost its query or replacement: %q", got)
	}
}

func TestReplacePressExpiresOnTextChange(t *testing.T) {
	for _, undo := range []bool{false, true} {
		d := editor.DiffState{
			Old:      editor.NewBuffer("old"),
			New:      editor.NewBuffer("cat A"),
			Editable: true,
		}
		if undo {
			d.New.Edit(editor.Edit{End: 3, Text: "kitten"})
		}
		tt := replaceViewer(t, &d, nil, false)

		p := buttonCenter(t, tt, "Replace all")
		tt.Press(p, 0)
		if undo {
			d.New.Undo()
		} else {
			d.New.Reset("B cat cat")
		}
		tt.Frame()
		want := d.New.String()
		tt.Release(p)

		if got := d.New.String(); got != want {
			t.Errorf("undo=%v: stale press changed %q to %q", undo, want, got)
		}
	}
}

func TestFindScopeSurvivesBaselineChange(t *testing.T) {
	for _, change := range []string{"old", "same text"} {
		t.Run(change, func(t *testing.T) {
			rev := ui.NewSignal(uint64(0))
			d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("cat A cat"), Editable: true}
			tt := replaceViewer(t, &d, rev.Get, true)
			if change == "old" {
				d.Old = editor.NewBuffer("before")
			} else {
				d.New.Reset(d.New.String())
			}
			rev.Set(1)
			tt.Frame()
			tt.Frame()
			if b, ok := tt.AccessNamed("Find in selection"); !ok || !b.Checked {
				t.Fatal("lost the current selection")
			}
			if err := tt.Click("Replace all"); err != nil {
				t.Fatal(err)
			}
			if got := d.New.String(); got != "dog A cat" && got != "cat A dog" {
				t.Fatalf("scoped replace = %q", got)
			}
		})
	}
}

func TestFindScopeOnFirstOpenAfterSwap(t *testing.T) {
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("previous"), Editable: true}
	var bar *editor.FindBar
	d.RenderFindBar = func(el ui.Element, f *editor.FindBar) { bar = f; editor.DefaultFindBar(el, f) }
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260, Revision: rev.Get}) }, 920, 440)
	d.New = editor.NewBuffer("cat A cat")
	rev.Set(1)
	for range 10 {
		tt.Frame()
	}
	focusNativeCode(t, tt, "New text")
	d.Run(editor.Find)
	ui.Flush()
	if bar == nil {
		t.Fatal("missing find bar")
	}
	bar.InSelection().Set(true)
	for range 5 {
		tt.Frame()
	}
	if !bar.InSelection().Peek() {
		t.Fatal("new selection cleared after opening find")
	}
}

func TestFindScopeAtBarConstruction(t *testing.T) {
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("cat A cat"), Editable: true}
	var inherited bool
	d.RenderFindBar = func(el ui.Element, f *editor.FindBar) {
		if rev.Peek() != 0 && f.InSelection().Peek() {
			inherited = true
		}
		editor.DefaultFindBar(el, f)
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260, Revision: rev.Get}) }, 920, 440)
	focusNativeCode(t, tt, "New text")
	d.Run(editor.FindInSelection)
	tt.Frame()
	d.New = editor.NewBuffer("next")
	rev.Set(1)
	tt.Frame()
	if inherited {
		t.Fatal("replacement bar built with stale selection scope")
	}
}
