package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestFindSelectionOnBufferChange(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("cat cat")}
	rev := ui.NewSignal(uint64(0))
	h := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{
			Controls: true, Revision: rev.Get,
		})
	})
	h.SetLocale("en")
	h.MustClick("Find and replace")
	h.Type("cat")
	h.Key(0, ui.KeyTab)
	h.Type("dog")
	h.MustClick("Find in selection")

	st.Buffer = editor.NewBuffer("cat and cat")
	rev.Set(1)
	h.Frame()
	st.Select(0, 3)
	st.Refresh()
	h.Frame()

	if h.MustAccessByRole(ui.RoleToggleButton, "Find in selection").Checked {
		t.Fatal("previous selection survived buffer change")
	}
	h.MustClick("Find in selection")
	h.MustClick("Replace all")
	if got := st.Buffer.String(); got != "dog and cat" {
		t.Fatalf("replacement in new selection: %q", got)
	}
}
