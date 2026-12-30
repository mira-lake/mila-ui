package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestReadOnlyKeepsFocusInside(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		var st editabletext.State
		ro := ui.NewSignal(false)
		var before ui.Element
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyF8, func() {
				if before.Focused() && !st.ReplaceDraft("x", "pending") {
					t.Fatal("host draft rejected")
				}
				ro.Set(true)
			})
			ui.Column().Children(func() {
				before = ui.Button("Before")
				editabletext.Text(&st, editabletext.Source{ID: "x", Value: "old"}, editabletext.Options{
					Label: prop.Str("Body"), ReadOnly: ro.Get, Multiline: multiline,
					OnConfirm: func(editabletext.Change) error { return nil },
				})
				ui.Button("After")
			})
		}, testkit.WithSize(460, 380), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyF8)
		h.SettleFrames(3)
		if st.Editing() || !h.Focused("Before") {
			t.Fatal("read-only mode took outside focus")
		}
		ro.Set(false)
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyF2)
		h.Type("draft")
		if !st.Editing() || st.Draft() != "draft" {
			t.Fatal("draft did not receive typing")
		}
		h.Key(0, ui.KeyF8)
		h.SettleFrames(3)
		if !h.Focused("Body") {
			t.Fatal("read-only field did not receive focus")
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("Tab did not advance to the next control")
		}

		ro.Set(false)
		h.Frame()
		h.MustClick("Body")
		if !st.Editing() {
			t.Fatal("click did not start editing")
		}
		ro.Set(true)
		h.SettleFrames(3)
		if !h.Focused("Body") || st.Editing() {
			t.Fatal("pointer edit did not return to the reader")
		}
		// Focus inherits the window's keyboard ring policy.
		before.Focus()
		if !before.Focused() || before.FocusVisible() {
			t.Fatal("pointer action enabled keyboard focus rings")
		}
	}
}
