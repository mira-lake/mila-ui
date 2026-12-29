package workingexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	workingexamples "github.com/mira-lake/mila-ui/examples/working"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Working-01", func(t *testing.T) {
		exec := ui.NewSignal(working.ExecutionWorking)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				workingexamples.Working01(exec)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok {
			t.Fatal("missing Working status")
		}
		exec.Set(working.ExecutionThinking)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Thinking"); !ok {
			t.Fatal("Working01 did not react to ExecutionThinking")
		}
	})

	t.Run("Working-02", func(t *testing.T) {
		ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
		snap := ui.NewSignalFunc(workingexamples.SampleRoundMetrics(ref, false, ""), nil)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(560), style.Padding(theme.SpaceGroup)).Children(func() {
				workingexamples.Working02(true, ref, snap)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Details"); err != nil {
			t.Fatalf("open round details: %v", err)
		}
		if !tt.HasText("24,800 Token") {
			t.Fatal("missing round metric reading in details")
		}
		tt.Key(0, ui.KeyEscape)
		snap.Set(workingexamples.SampleRoundMetrics(ref, true, "Completed"))
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Completed"); !ok {
			t.Fatalf("missing terminal status: %v", tt.Texts())
		}
	})

	t.Run("Working-03..10", func(t *testing.T) {
		variants := []struct {
			name string
			view func()
		}{
			{"Working-03", workingexamples.Working03},
			{"Working-04", workingexamples.Working04},
			{"Working-05", workingexamples.Working05},
			{"Working-06", workingexamples.Working06},
			{"Working-07", workingexamples.Working07},
			{"Working-08", workingexamples.Working08},
			{"Working-09", workingexamples.Working09},
			{"Working-10", workingexamples.Working10},
		}
		for _, tc := range variants {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(tc.view)
				}, 960, 640)
				defer tt.Close()
				tt.SetLocale("en")

				if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok {
					t.Fatalf("%s: missing Working status", tc.name)
				}
			})
		}
	})

	t.Run("Working-11", func(t *testing.T) {
		forks := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(640), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceInline)).Children(func() {
				workingexamples.Working11(forks)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Copy reply"); err != nil {
			t.Fatalf("click Copy reply: %v", err)
		}
		if tt.Clipboard() == "" {
			t.Fatal("Copy reply did not copy reply text")
		}
		if err := tt.Click("Fork from here"); err != nil {
			t.Fatalf("click fork: %v", err)
		}
		if forks.Peek() != 1 || !tt.HasText("Forked a new conversation from Round 4 (#1)") {
			t.Fatalf("forks=%d status missing", forks.Peek())
		}
	})

	t.Run("ParticleOrb-01_and_ParticleRing-01", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			view func()
		}{
			{"ParticleOrb-01", workingexamples.ActivityIndicator01},
			{"ParticleRing-01", workingexamples.ActivityIndicator02},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(tc.view)
				}, 960, 640)
				defer tt.Close()
				tt.SetLocale("en")

				if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok {
					t.Fatalf("%s: missing Working status", tc.name)
				}
			})
		}
	})
}
