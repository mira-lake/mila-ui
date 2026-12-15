package sessionstatusexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sessionstatusexamples "github.com/mira-lake/mila-ui/examples/sessionstatus"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionStatusExamplesSmoke(t *testing.T) {
	t.Run("SessionStatus-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup), style.Align(style.Center)).Children(func() {
				sessionstatusexamples.SessionStatus01(status.SessionWaiting, true)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Codex") || !tt.HasText("Queue paused") {
			t.Fatalf("missing expected SessionStatus-01 texts: %v", tt.Texts())
		}
	})

	t.Run("SessionStatus-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup), style.Align(style.Center)).Children(func() {
				sessionstatusexamples.SessionStatus02(3, 12)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		for _, want := range []string{"feat/session-nav", "Agent", "CLI", "Exec", "zsh"} {
			if !tt.HasText(want) {
				t.Fatalf("missing expected SessionStatus-02 text %q in %v", want, tt.Texts())
			}
		}
	})
}
