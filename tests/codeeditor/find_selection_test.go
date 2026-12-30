package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestFindSelectionOnBufferChange(t *testing.T) {
	for _, mode := range []string{"open", "closed", "refresh", "closed-refresh", "same-buffer"} {
		t.Run(mode, func(t *testing.T) {
			closed := mode == "closed" || mode == "closed-refresh"
			refresh := mode == "refresh" || mode == "closed-refresh"
			st := editor.State{Buffer: editor.NewBuffer("cat cat")}
			rev := ui.NewSignal(uint64(0))
			o := codeeditor.Options{Controls: true}
			if !refresh {
				o.Revision = rev.Get
			}
			h := testkit.New(t, func() {
				codeeditor.CodeEditor(&st, o)
			})
			h.SetLocale("en")
			h.MustClick("Find and replace")
			h.Type("cat")
			h.Key(0, ui.KeyTab)
			h.Type("dog")
			h.MustClick("Find in selection")

			if closed {
				h.Key(0, ui.KeyEscape)
				if _, ok := h.AccessNamed("Find text"); ok {
					t.Fatal("find bar still open")
				}
			}
			if mode == "same-buffer" {
				st.Buffer.Reset("cat cat")
				rev.Set(1)
				h.Frame()
				if !h.MustAccessByRole(ui.RoleToggleButton, "Find in selection").Checked {
					t.Fatal("same buffer lost scope option")
				}
				return
			}
			st.Buffer = editor.NewBuffer("cat and cat")
			if refresh {
				st.Refresh()
			} else {
				rev.Set(1)
			}
			h.Frame()
			if closed {
				h.MustClick("Find and replace")
			}
			st.Select(0, 3)
			st.Refresh()
			h.Frame()

			if h.MustAccessByRole(ui.RoleToggleButton, "Find in selection").Checked {
				t.Error("previous selection survived buffer change")
			} else {
				h.MustClick("Find in selection")
			}
			if !h.MustAccessByRole(ui.RoleToggleButton, "Find in selection").Checked {
				t.Fatal("new selection not enabled")
			}
			h.MustClick("Replace all")
			if got := st.Buffer.String(); got != "dog and cat" {
				t.Fatalf("replacement in new selection: %q", got)
			}
			st.Buffer.Undo()
			if got := st.Buffer.String(); got != "cat and cat" {
				t.Fatalf("undo: %q", got)
			}
		})
	}
}
