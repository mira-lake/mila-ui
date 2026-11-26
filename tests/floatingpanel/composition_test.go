package floatingpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestCompositionChangesBetweenBuildAndTextKey(t *testing.T) {
	if _, live := any(ui.TextKey{}).(interface{ Composing() bool }); !live {
		t.Skip("SDK exposes composition only during builds")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		for _, start := range []bool{true, false} {
			var state floatingpanel.State
			source := floatingpanel.Source{ID: "note", Value: "Draft"}
			state.OpenDraft(nil, source)
			var tt *ui.Tester
			var batch bool
			builds, keys, confirms := 0, 0, 0
			tt = ui.NewTester(func(c *ui.Context) {
				builds++
				floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{Title: "Edit", ReduceMotion: true},
					Multiline:    true, ConfirmUnchanged: true,
					OnConfirm: func(floatingpanel.Change) error { confirms++; return nil },
				})
				if batch {
					batch = false
					// Tester runs clipboard completions before rebuilding. Deliver
					// both native events there so the editor has one build snapshot.
					c.WriteClipboardThen("", func(error) {
						if start {
							tt.Compose("候補", 2)
						} else {
							tt.Compose("", 0)
						}
					})
					version := builds
					c.WriteClipboardThen("", func(error) {
						if builds != version {
							t.Fatal("unexpected build between composition and key")
						}
						keys++
						tt.Key(ui.Ctrl, key)
					})
				}
			}, 640, 400)
			if !start {
				tt.Compose("候補", 2)
			}
			batch = true
			tt.Frame()
			wantConfirms := 0
			if !start && key == ui.KeyEnter {
				wantConfirms = 1
			}
			if keys != 1 || state.IsOpen() != start || confirms != wantConfirms || state.Draft() != "Draft" {
				t.Errorf("start=%t key=%v: keys=%d open=%v confirms=%d draft=%q", start, key, keys, state.IsOpen(), confirms, state.Draft())
			}
		}
	}
}
