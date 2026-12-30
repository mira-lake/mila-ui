package picker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSelectEscapePress(t *testing.T) {
	for _, kind := range []string{"single", "tree", "multiple trees"} {
		t.Run(kind, func(t *testing.T) {
			escapes := 0
			h := testkit.New(t, func() {
				ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
					o := picker.TreeSelectOptions{Label: prop.Str("Choice")}
					switch kind {
					case "single":
						picker.Select(ui.NewSignal(""), []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: o.Label})
					case "tree":
						picker.TreeSelect(ui.NewSignal(""), nil, treeChoices(), o)
					default:
						picker.TreeMultiSelect(ui.NewSignalFunc([]string{}, nil), nil, treeChoices(), picker.TreeMultiSelectOptions{TreeSelectOptions: o})
					}
				})
			}, testkit.WithSize(360, 500), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			for range 2 {
				h.Key(0, ui.KeyDown)
				if !h.MustAccessByRole(ui.RolePopUpButton, "Choice").Expanded {
					t.Fatal("did not open")
				}
				h.KeyPress(0, ui.KeyEscape)
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				if h.MustAccessByRole(ui.RolePopUpButton, "Choice").Expanded || escapes != 0 {
					t.Fatal("held Escape did not dismiss just the picker")
				}
			}
			h.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Fatal("fresh Escape did not reach host")
			}
		})
	}
}
