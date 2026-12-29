package sessioncanvas_test

import (
	"fmt"
	"math/rand/v2"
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

func TestLaunchPauseBatch(t *testing.T) {
	for seed := range 16 {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(418, uint64(seed)))
			var launch sc.LaunchState
			draft := composer.NewState()
			t.Cleanup(draft.Close)
			active := ui.NewSignal(false)
			var changes, want []string
			var ctx *ui.Context
			submitted := 0
			tt := panelTester(t, func() {
				ctx = ui.Current()
				sc.LaunchCanvas(&launch, sc.LaunchCanvasOptions{
					Active: active.Get,
					Composer: func() {
						composer.Composer(draft, composer.Options{
							OnTextChange: func(v string) { changes = append(changes, v) },
							OnSubmit:     func(composer.SubmitEvent) { submitted++ },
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
			text := fmt.Sprintf("draft%d", seed)
			tt.Type(text)
			want = append(want, text)
			op := r.IntN(3)
			if op == 2 {
				tt.Compose("字", 1)
			}
			ctx.Post(func() {
				active.Set(true)
				switch op {
				case 0:
					tt.Type("last")
					text += "last"
				case 1:
					tt.Command("undo")
					text = ""
				case 2:
					text += "字"
				}
				tt.Key(ui.Cmd, ui.KeyEnter)
			})
			tt.Frame()
			tt.Advance(time.Second)
			want = append(want, text)
			if submitted != 0 || draft.Text != text || !slices.Equal(changes, want) {
				t.Fatalf("op=%d text=%q calls=%q submitted=%d want %q", op, draft.Text, changes, submitted, want)
			}
			draft.ReplaceDraft("next")
			active.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			if draft.Text != "next" || !slices.Equal(changes, want) {
				t.Fatalf("next=%q calls=%q", draft.Text, changes)
			}
		})
	}
}
