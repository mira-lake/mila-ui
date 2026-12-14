package codeblock_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestReaderPanelCandidateKeys(t *testing.T) {
	for _, tc := range []struct {
		field string
		open  ui.Key
	}{
		{"Find text", ui.KeyF}, {"Go to line", ui.KeyG},
	} {
		t.Run(tc.field+"/platform_filter", func(t *testing.T) {
			const source = "alpha\r\nalpha\r\nalpha"
			var state codeblock.State
			var mark string
			var tt *testkit.Harness
			tt = testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && mark != "" {
						// Deliver the composition during the capture phase of the raw key
						// so the key enters the active panel input while composing.
						tt.Compose(mark, len(mark))
						mark = ""
					}
				}).Children(func() {
					codeblock.CodeBlock(&state, source, codeblock.Options{Label: prop.Str("Source"), Height: 220})
				})
			}, testkit.WithSize(700, 420))
			tt.SetLocale("en")
			tt.Frame()
			clickCodeBody(t, tt.Tester, "Source")
			tt.Key(ui.Ctrl, tc.open)
			if tc.open == ui.KeyF {
				tt.Type("alpha")
			}
			before := state.Editor().Selection()
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape, ui.KeyTab} {
				mark = "2"
				tt.Key(0, key)
				tt.Compose("", 0)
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

		t.Run(tc.field+"/content_layer_keypress", func(t *testing.T) {
			const source = "alpha\r\nalpha\r\nalpha"
			var state codeblock.State
			arrived := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape || ev.Key == ui.KeyTab) {
						arrived++
					}
				}).Children(func() {
					codeblock.CodeBlock(&state, source, codeblock.Options{Label: prop.Str("Source"), Height: 220})
				})
			}, testkit.WithSize(700, 420))
			tt.SetLocale("en")
			tt.Frame()
			clickCodeBody(t, tt.Tester, "Source")
			tt.Key(ui.Ctrl, tc.open)
			if tc.open == ui.KeyF {
				tt.Type("alpha")
			}
			before := state.Editor().Selection()
			tt.Compose("2", 1)
			arrived = 0
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape, ui.KeyTab} {
				prev := arrived
				tt.KeyPress(0, key)
				tt.KeyRelease(0, key)
				if arrived != prev+1 {
					t.Fatalf("unmodified candidate key %v did not reach content layer: arrived %d->%d", key, prev, arrived)
				}
				if !tt.Focused(tc.field) || state.Editor().Selection() != before || state.Source() != source {
					t.Fatalf("content-layer candidate key %v broke panel: focused=%t selection=%v", key, tt.Focused(tc.field), state.Editor().Selection())
				}
			}
			tt.Compose("", 0)
			if tc.open == ui.KeyG {
				tt.Type("3:2")
			}
			tt.KeyPress(0, ui.KeyEnter)
			tt.KeyRelease(0, ui.KeyEnter)
			if tc.open == ui.KeyG {
				p := state.Editor().CursorPos()
				if p.Line != 2 || p.Col != 1 || !state.Editor().Focused() {
					t.Fatalf("post-composition Enter failed to navigate: cursor=%v", p)
				}
			} else if state.Editor().Selection() == before || state.SelectedSource() != "alpha" {
				t.Fatalf("post-composition Enter did not advance search: selection=%v", state.Editor().Selection())
			}
		})
	}
}
