package codeblock_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestReaderPanelCandidateKeys(t *testing.T) {
	for _, tc := range []struct {
		field string
		open  ui.Key
	}{
		{"Find text", ui.KeyF}, {"Go to line", ui.KeyG},
	} {
		t.Run(tc.field, func(t *testing.T) {
			const source = "alpha\r\nalpha\r\nalpha"
			var state codeblock.State
			var tt *ui.Tester
			var batch func()
			var mark string
			tt = ui.NewTester(func(c *ui.Context) {
				if run := batch; run != nil {
					batch = nil
					run()
				}
				ui.Column(c).Fill().ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && mark != "" {
						// Deliver the composition and raw key to the same mounted input.
						tt.Compose(mark, len(mark))
						mark = ""
					}
				}).Children(func() {
					codeblock.CodeBlock(c, &state, source, codeblock.Options{Label: "Source", Height: 220})
				})
			}, 700, 420)
			tt.SetLocale("en")
			clickCodeBody(t, tt, "Source")
			tt.Key(ui.Ctrl, tc.open)
			if tc.open == ui.KeyF {
				tt.Type("alpha")
			}
			before := state.Editor().Selection()
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape, ui.KeyTab} {
				batch = func() {
					mark = "2"
					tt.Key(0, key)
					tt.Compose("", 0)
				}
				tt.Frame()
				if mark != "" || !tt.Focused(tc.field) || state.Editor().Selection() != before || state.Source() != source {
					t.Fatalf("candidate key %v: field focused=%t selection=%v", key, tt.Focused(tc.field), state.Editor().Selection())
				}
			}
			if tc.open == ui.KeyG {
				tt.Type("3:2")
			}
			tt.Key(0, ui.KeyEnter)
			if tc.open == ui.KeyG {
				p := state.Editor().CursorPos()
				if p.Line != 2 || p.Col != 1 || !state.Editor().Focused() {
					t.Fatalf("committed location: cursor=%v", p)
				}
			} else if state.Editor().Selection() == before || state.SelectedSource() != "alpha" {
				t.Fatalf("ordinary Enter did not advance search: selection=%v", state.Editor().Selection())
			}
		})
	}
}
