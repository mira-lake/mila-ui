package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestCodeEditorCopyActionKeepsFocusAndSelection(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("first\nsecond")}
	var input ui.Element
	h := testkit.New(t, func() {
		input = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Copy: true})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	input.Focus()
	st.Select(0, 5)
	h.Frame()
	bounds := h.MustAccessByRole(ui.RoleButton, "Copy edited text").Bounds
	h.MustClick("Copy edited text")
	if !input.Focused() || st.SelectedText() != "first" || h.Clipboard() != st.Buffer.String() {
		t.Fatalf("focus %v, selection %q, clipboard %q", input.Focused(), st.SelectedText(), h.Clipboard())
	}
	if got := h.MustAccessByRole(ui.RoleButton, "Edited text copied").Bounds; got != bounds {
		t.Fatalf("feedback moved from %v to %v", bounds, got)
	}
	h.MustFocus("Edited text copied")
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h.SetClipboard("untouched")
		h.Key(0, key)
		if h.Clipboard() != st.Buffer.String() || !h.Focused("Edited text copied") {
			t.Fatalf("key %v lost copy or keyboard focus", key)
		}
	}
}
