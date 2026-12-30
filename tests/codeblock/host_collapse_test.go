package codeblock_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHostCollapseReturnsFocusToDisclosure(t *testing.T) {
	for _, compact := range []bool{false, true} {
		var st codeblock.State
		var before ui.Element
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyF8, func() { st.SetCollapsed(true) })
			ui.Column().Children(func() {
				before = ui.Button("Before")
				codeblock.CodeBlock(&st, "code", codeblock.Options{Label: prop.Str("Reader"), Collapsible: true, Controls: true, Compact: compact})
			})
		}, testkit.WithSize(520, 360))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyF8)
		if !h.Focused("Before") {
			t.Fatal("collapse took outside focus")
		}
		h.MustFocus("Expand code")
		h.Key(0, ui.KeyEnter)
		if st.Collapsed() {
			t.Fatal("Enter did not expand the reader")
		}
		for _, source := range []string{"Reader", "Find in code", "Find text"} {
			if source == "Find text" {
				h.MustFocus("Reader")
				h.Key(ui.Cmd, ui.KeyF)
				if !h.Focused(source) {
					t.Fatal("find query did not take focus")
				}
			} else {
				h.MustFocus(source)
			}
			h.Key(0, ui.KeyF8)
			if !st.Collapsed() || !h.Focused("Expand code") {
				t.Fatalf("compact=%t: host collapse from %s lost focus", compact, source)
			}
			h.MustClick("Expand code")
		}

		h.MustFocus("Reader")
		h.MustClick("Collapse code")
		if !st.Collapsed() || !h.Focused("Expand code") {
			t.Fatal("pointer collapse lost the disclosure")
		}
		// Focus inherits the window's keyboard ring policy.
		before.Focus()
		if !before.Focused() || before.FocusVisible() {
			t.Fatal("pointer action enabled keyboard focus rings")
		}
	}
}
