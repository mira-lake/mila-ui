package contextmeterexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	contextmeterexamples "github.com/mira-lake/mila-ui/examples/contextmeter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)

	t.Run("ContextMeter-01", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		reads, compacts := 0, 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
				contextmeterexamples.Context01(
					func(contextmeter.ContextRead) { reads++ },
					func() { compacts++ },
				)
			})
		}, 480, 420)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("67.0%") {
			t.Fatalf("missing 67.0%% reading: %v", tt.Texts())
		}
		if err := tt.Click("Context capacity 67.0%"); err != nil {
			t.Fatalf("open capacity popover: %v", err)
		}
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("134k / 200k") {
			t.Fatalf("missing popover summary: %v", tt.Texts())
		}
		if err := tt.Click("Compact context"); err != nil {
			t.Fatalf("click Compact context: %v", err)
		}
		if compacts != 1 {
			t.Fatalf("compacts = %d, want 1", compacts)
		}
		_ = reads
	})

	t.Run("ContextMeter-02", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &contextmeterexamples.ContextUsageModel{Expanded: ui.NewSignal(true)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(380), style.Padding(theme.SpaceGroup)).Children(func() {
				contextmeterexamples.Context02(model)
			})
		}, 440, 520)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("64.0%") || !tt.HasText("Tool definitions") {
			t.Fatalf("missing context usage breakdown: %v", tt.Texts())
		}
	})

	t.Run("ContextMeter-03", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		compacts := 0
		model := contextmeterexamples.NewContextWindowModel(func() { compacts++ })
		defer model.Capacity.Dismiss()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(380), style.Padding(theme.SpaceGroup)).Children(func() {
				contextmeterexamples.Context03(model)
			})
		}, 440, 620)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("318.4k") {
			t.Fatalf("missing context window reading: %v", tt.Texts())
		}
		if err := tt.Click("Compact context"); err != nil {
			t.Fatalf("click Compact context: %v", err)
		}
		if compacts != 1 {
			t.Fatalf("compacts = %d, want 1", compacts)
		}
	})
}
