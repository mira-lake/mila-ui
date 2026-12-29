package composer_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCompositionOnPause(t *testing.T) {
	for _, mode := range []string{"disabled", "hidden", "clipped", "replace", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			var calls []string
			disabled, visible := ui.NewSignal(false), ui.NewSignal(true)
			top := ui.NewSignal(float32(0))
			h := testkit.NewToolbar(t, 720, 440, false, func() {
				ui.Show(visible.Get, func() {
					composer.Composer(st, composer.Options{OnTextChange: func(v string) {
						calls = append(calls, v)
						if v == "input" {
							switch mode {
							case "replace":
								st.ReplaceDraft("next")
							case "unmount":
								visible.Set(false)
							}
						}
					}}).Disabled(disabled.Get).Style(s.Dynamic(func() s.Attr { return s.MarginTop(top.Get()) }))
				})
			})
			h.MustFocus("Message composer")
			h.Type("draft")
			h.Key(ui.Cmd, ui.KeyA)
			h.Compose("input", 5)
			switch mode {
			case "hidden":
				h.SetWindowHidden(true)
			case "clipped":
				top.Set(1200)
			default:
				disabled.Set(true)
			}
			h.Frame()
			h.Frame()
			disabled.Set(false)
			top.Set(0)
			h.SetWindowHidden(false)
			visible.Set(true)
			h.Frame()
			want := "input"
			if mode == "replace" {
				want = "next"
			}
			if st.Text != want || !slices.Equal(calls, []string{"draft", "", "input"}) {
				t.Fatalf("draft=%q calls=%q", st.Text, calls)
			}
		})
	}
}
