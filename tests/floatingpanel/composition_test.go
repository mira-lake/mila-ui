package floatingpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestCompositionChangesBetweenBuildAndTextKey(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		mods      ui.Modifiers
		key       ui.Key
	}{
		{"single line Enter", false, 0, ui.KeyEnter},
		{"multiline Ctrl+Enter", true, ui.Ctrl, ui.KeyEnter},
		{"multiline Escape", true, 0, ui.KeyEscape},
		{"multiline Ctrl+Escape", true, ui.Ctrl, ui.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, start := range []bool{true, false} {
				var state floatingpanel.State
				source := floatingpanel.Source{ID: "note"}
				state.OpenDraft(nil, source)
				var tt *ui.Tester
				var batch bool
				builds, keys, confirms := 0, 0, 0
				tt = ui.NewTester(func(c *ui.Context) {
					builds++
					floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{Title: "Edit", ReduceMotion: true},
						Multiline:    tc.multiline, ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error { confirms++; return nil },
					})
					if batch {
						batch = false
						// Tester runs clipboard completions before rebuilding. Deliver
						// both native events there so the editor has one build snapshot.
						c.WriteClipboardThen("", func(error) {
							if start {
								tt.Compose("候", 1)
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
							tt.Key(tc.mods, tc.key)
						})
					}
				}, 640, 400)
				if !start {
					tt.Compose("候", 1)
				}
				batch = true
				tt.Frame()
				wantConfirms := 0
				if !start && tc.key == ui.KeyEnter {
					wantConfirms = 1
				}
				if keys != 1 || state.IsOpen() != start || confirms != wantConfirms || state.Draft() != source.Value {
					t.Errorf("start=%t key=%v: keys=%d open=%v confirms=%d draft=%q", start, tc.key, keys, state.IsOpen(), confirms, state.Draft())
				}
			}
		})
	}
}
