package codeinput_test

import (
	"slices"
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

func TestBlurPublishesOneCompletedCode(t *testing.T) {
	for _, tc := range []struct{ middle, want string }{{"", "1ABC"}, {"9", "1A9C"}} {
		t.Run(tc.want, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCell(0, "1")
			var values []string
			var completions []bool
			var other ui.Element
			h := newCompositionTest(t, "Code, digit 2", func() {
				ui.Watch(st.Value, func(v, _ string) { values = append(values, v) })
				ui.Watch(st.Complete, func(v, _ bool) { completions = append(completions, v) })
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == ui.Ctrl && k.Key == ui.KeyK {
						other.Focus()
						return true
					}
					return false
				}).Children(func() {
					codeinput.Input(st, codeinput.Options{Label: prop.Str("Code"), Uppercase: true}).OnFocusLeave(func() {
						if tc.middle != "" {
							st.SetCell(2, tc.middle)
						}
					})
					other = ui.TextInput(ui.NewSignal("")).Label("Other")
				})
			})
			values, completions = nil, nil
			h.Compose("abc", 3)
			h.Key(ui.Ctrl, ui.KeyK)
			h.SettleFrames(2)
			if st.Value() != tc.want || !slices.Equal(completions, []bool{true}) || tc.middle == "" && !slices.Equal(values, []string{tc.want}) {
				t.Fatalf("code=%q values=%q completions=%v", st.Value(), values, completions)
			}
		})
	}
}
