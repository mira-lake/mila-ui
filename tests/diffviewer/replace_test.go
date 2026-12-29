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

	if reopen {
		if err := tt.Click("Close find"); err != nil {
			t.Fatal(err)
		}
	}
	d.New = editor.NewBuffer("B cat cat")
	rev.Set(1)
	tt.Frame()
	tt.Frame()

	if reopen {
		focusNativeCode(t, tt, "New text")
		tt.Key(ui.Cmd, ui.KeyF)
	}
	b, ok := tt.AccessNamed("Find in selection")
	if !ok || b.Checked {
		t.Fatal("expected the find bar to stay open without the previous selection")
	}
	if reopen {
		return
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
