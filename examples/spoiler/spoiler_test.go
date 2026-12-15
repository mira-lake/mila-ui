package spoilerexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	spoilerexamples "github.com/mira-lake/mila-ui/examples/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpoilerExamplesSmoke(t *testing.T) {
	t.Run("Spoiler-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model spoilerexamples.Model
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				spoilerexamples.Spoiler01(&model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show Story detail"); err != nil {
			t.Fatalf("click Spoiler-01: %v", err)
		}
		tt.Advance(time.Second)
		if !model.Value.PeekRevealed() {
			t.Fatal("Spoiler-01 did not reveal")
		}
	})

	t.Run("Spoiler-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model spoilerexamples.Model
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				spoilerexamples.Spoiler02(&model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy account")
		if !ok || !copyBtn.Disabled {
			t.Fatalf("Copy account should start disabled: ok=%v acc=%+v", ok, copyBtn)
		}
		if err := tt.Click("Show Subscription account"); err != nil {
			t.Fatalf("reveal account: %v", err)
		}
		tt.Advance(time.Second)
		if err := tt.Click("Copy account"); err != nil {
			t.Fatalf("copy account after reveal: %v", err)
		}
		if tt.Clipboard() != "reader@example.com" || model.URL.PeekRevealed() {
			t.Fatalf("clipboard=%q urlRevealed=%v", tt.Clipboard(), model.URL.PeekRevealed())
		}
	})

	t.Run("Spoiler-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model spoilerexamples.Model
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				spoilerexamples.Spoiler03(&model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show Story detail"); err != nil {
			t.Fatalf("click Spoiler-03: %v", err)
		}
		tt.Advance(time.Second)
		if !model.Value.PeekRevealed() {
			t.Fatal("Spoiler-03 did not reveal")
		}
	})
}
