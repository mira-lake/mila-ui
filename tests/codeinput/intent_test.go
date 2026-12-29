package codeinput_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBlurPreservesHostCellChanges(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"a", "1A3"},
		{"abc", "1AB"},
	} {
		t.Run(tc.text, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			var search ui.Element
			cleared := false

			h := testkit.New(t, func() {
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == ui.Ctrl && k.Key == ui.KeyK {
						search.Focus()
						return true
					}
					return false
				}).Children(func() {
					codeinput.Input(st, codeinput.Options{
						Label:     prop.Str("Code"),
						Uppercase: true,
					}).OnFocusLeave(func() {
						st.SetCell(3, "")
						cleared = st.Cell(3) == ""
					})
					search = ui.TextInput(ui.NewSignal("")).Label("Search")
				})
			})

			h.SetLocale("en")
			h.MustClick("Code, digit 2")
			h.Compose(tc.text, len(tc.text))
			h.Key(ui.Ctrl, ui.KeyK)
			h.SettleFrames(2)

			if !h.Focused("Search") || !cleared || st.Value() != tc.want {
				t.Fatalf("search=%v cleared=%v cells=%q",
					h.Focused("Search"), cleared, st.Cells())
			}
		})
	}
}
