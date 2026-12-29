package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchComposerPopups(t *testing.T) {
	for _, mode := range []string{"menu", "enter", "tab"} {
		t.Run(mode, func(t *testing.T) {
			active := ui.NewSignal(false)
			st := composer.NewState()
			t.Cleanup(st.Close)
			calls := 0
			var state sessioncanvas.LaunchState
			opts := composer.Options{
				Toolbar: composer.ToolbarOptions{
					Actions: func() []composer.ToolbarAction {
						return []composer.ToolbarAction{
							{ID: "run", Label: "Run action"},
							{ID: "refs", Label: "References", Completion: composer.TriggerMention},
						}
					},
					OnAction: func(string) { calls++ },
				},
				Completion: composer.CompletionOptions{Items: func() []composer.CompletionItem {
					return []composer.CompletionItem{{ID: "z", Label: "zed", Trigger: composer.TriggerMention}}
				}},
			}
			tt := panelTester(t, func() {
				sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
					Active:      active.Get,
					Title:       func() { ui.Text("Start") },
					SessionView: func() { ui.Text("Session") },
					Composer:    func() { composer.Composer(st, opts) },
				})
			}, 860, 680)
			tt.SetLocale("en")
			tt.Frame()
			clickNamed(t, tt, "More actions")
			r, ok := tt.Find("Run action")
			if !ok {
				t.Fatal("menu missing")
			}
			if mode != "menu" {
				clickNamed(t, tt, "References")
				if !tt.Focused("Filter…") {
					t.Fatal("filter missing")
				}
			}
			active.Set(true)
			tt.Frame()
			if !tt.HasText("Start") {
				t.Fatal("launch already removed")
			}
			if mode == "menu" {
				tt.ClickAt(r.Center())
			} else {
				tt.Type("z")
				if mode == "tab" {
					tt.Key(0, ui.KeyTab)
				} else {
					tt.Key(0, ui.KeyEnter)
				}
			}
			if calls != 0 || st.Text != "" {
				t.Fatalf("retired actions %d draft %q", calls, st.Text)
			}
		})
	}
}
