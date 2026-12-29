package sessioncanvas_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	sc "github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchCommitsCompositionOnExit(t *testing.T) {
	for _, mode := range []string{"keep", "replace", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			var launch sc.LaunchState
			visible := ui.NewSignal(true)
			draft := composer.NewState()
			t.Cleanup(draft.Close)

			active := ui.NewSignal(false)
			saved := ui.NewSignal("")
			var changes []string

			tt := panelTester(t, func() {
				sc.LaunchCanvas(&launch, sc.LaunchCanvasOptions{
					Active: active.Get,
					Composer: func() {
						ui.Show(visible.Get, func() {
							composer.Composer(draft, composer.Options{
								OnTextChange: func(v string) {
									changes = append(changes, v)
									saved.Set(v)
									if v == "输入" {
										switch mode {
										case "replace":
											draft.ReplaceDraft("next")
										case "unmount":
											visible.Set(false)
										}
									}
								},
							})
						})
					},
					SessionView: func() { ui.Text("Session") },
				})
			}, 940, 640)

			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("Message composer"); err != nil {
				t.Fatal(err)
			}

			tt.Type("原稿")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Compose("输入", 2)

			if !slices.Equal(changes, []string{"原稿", ""}) ||
				draft.Text != "" {
				t.Fatal("selection not replaced")
			}

			active.Set(true)
			tt.Frame()
			tt.Advance(time.Second)

			want := "输入"
			if mode == "replace" {
				want = "next"
			}
			if draft.Text != want ||
				saved.Peek() != "输入" ||
				!slices.Equal(changes, []string{"原稿", "", "输入"}) {
				t.Fatalf("draft=%q saved=%q changes=%q",
					draft.Text, saved.Peek(), changes)
			}
		})
	}
}
