package sessioncanvas_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestSessionCanvasZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("CanvasWithCompanion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st sessioncanvas.State
		var prefs sessioncanvas.CompanionPrefs
		envOpen := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					sessioncanvas.Canvas(&st, sessioncanvas.Options{
						Body: func() {
							ui.Text("Session body")
						},
						BottomDock: func() {
							sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
								Node:   prop.Str("node-a"),
								Branch: prop.Str("main"),
							})
						},
						Companion: sessioncanvas.CompanionOptions{
							Prefs: &prefs,
							Cards: []sessioncanvas.CompanionCard{{
								ID:    "env",
								Title: "Environment",
								Render: func() {
									sessioncanvas.EnvironmentCard(envOpen, sessioncanvas.EnvironmentCardOptions{
										Node:   prop.Str("node-a"),
										Branch: prop.Str("main"),
									})
								},
							}},
						},
					}).Key("canvas-idle")
				})
			})
		}, testkit.WithSize(1024, 680))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("LaunchCanvasResting", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st sessioncanvas.LaunchState

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					sessioncanvas.LaunchCanvas(&st, sessioncanvas.LaunchCanvasOptions{
						Title:    func() { ui.Text("Start a session") },
						Composer: func() { ui.Text("Prompt") },
					}).Key("launch-idle")
				})
			})
		}, testkit.WithSize(800, 560))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
