package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEditingEscapePress(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for tabs := 0; tabs <= 2; tabs++ {
			var state editabletext.State
			escapes := 0
			h := testkit.New(t, func() {
				ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
					editabletext.Text(&state, editabletext.Source{ID: "title", Value: "Project"}, editabletext.Options{
						Multiline: multiline, Label: prop.Str("Title"), OnConfirm: func(editabletext.Change) error { return nil },
					})
				})
			})
			h.MustClick("Title")
			h.Type("draft")
			for range tabs {
				h.Key(0, ui.KeyTab)
			}
			h.KeyPress(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if state.Editing() || !h.Focused("Title") || escapes != 0 {
				t.Fatalf("Escape from tab %d: editing=%t host=%d", tabs, state.Editing(), escapes)
			}
			h.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Fatal("fresh Escape did not reach host")
			}
		}
	}
}
