package compareexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	compareexamples "github.com/mira-lake/mila-ui/examples/compare"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompareExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Compare-01", func(t *testing.T) {
		model := &compareexamples.SliderModel{Position: ui.NewSignal(0.5)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				compareexamples.Compare01(model, func() { ui.Text("Before") }, func() { ui.Text("After") })
			})
		}, 520, 340)
		defer tt.Close()

		if _, ok := tt.AccessByRole(ui.RoleSlider, "Scene comparison"); !ok {
			t.Fatal("missing Scene comparison slider")
		}
	})

	t.Run("Compare-02", func(t *testing.T) {
		model := &compareexamples.SplitModel{Split: ui.NewSignal(0.5)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				compareexamples.Compare02(model, func() { ui.Text("Structured") }, func() { ui.Text("Console") })
			})
		}, 520, 340)
		defer tt.Close()

		if _, ok := tt.AccessByRole(ui.RoleSlider, "Workspace comparison"); !ok {
			t.Fatal("missing Workspace comparison slider")
		}
	})

	t.Run("Compare-03", func(t *testing.T) {
		model := &compareexamples.WipeModel{Pane: ui.NewSignal(compare.Before)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				compareexamples.Compare03(model, func() { ui.Text("Structured") }, func() { ui.Text("Console") })
			})
		}, 520, 340)
		defer tt.Close()

		if !tt.HasText("Structured") {
			t.Fatal("missing initial structured pane")
		}
		model.Pane.Set(compare.After)
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText("Console") {
			t.Fatal("missing wiped console pane")
		}
	})
}
