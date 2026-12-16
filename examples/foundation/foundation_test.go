package foundationexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	foundationexamples "github.com/mira-lake/mila-ui/examples/foundation"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertCleanTester(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Close()
	for name, issues := range map[string][]string{
		"untracked read": tt.Untracked(),
		"owned write":    tt.OwnedWrites(),
		"store write":    tt.StoreWrites(),
		"static effect":  tt.StaticEffects(),
		"disposed memo":  tt.DisposedMemos(),
	} {
		if len(issues) > 0 {
			t.Errorf("%s (%d occurrences), first at %s", name, len(issues), issues[0])
		}
	}
}

func TestFoundationOverviewExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	t.Run("surfaces", func(t *testing.T) {
		tt := ui.NewTester(foundationexamples.Surfaces, 640, 320)
		defer assertCleanTester(t, tt)
		tt.Frame()
		if !tt.HasText("OLED panel") {
			t.Fatal("missing OLED panel text")
		}
	})

	t.Run("sections", func(t *testing.T) {
		var reader markdown.State
		defer reader.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
				foundationexamples.Colors()
				foundationexamples.Emphasis()
				foundationexamples.States()
				foundationexamples.Composition()
				foundationexamples.Typography("Role", "Title", "Section", "Body", "Help", "Metadata")
				foundationexamples.ReadingTypography(&reader, "## Reading\n\nBody paragraph.")
				foundationexamples.Geometry()
				foundationexamples.Sizes("Action")
			})
		}, 720, 900)
		defer assertCleanTester(t, tt)
		tt.Frame()
		for _, want := range []string{"Apply", "Ready", "Title", "Reading"} {
			if !tt.HasText(want) {
				t.Fatalf("missing expected overview text %q", want)
			}
		}
	})
}

func TestFoundationColorExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	t.Run("theme-try-on", func(t *testing.T) {
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func() {
			foundationexamples.ThemeTryOn(appearance)
		}, 640, 480)
		defer assertCleanTester(t, tt)
		tt.Frame()
		if !tt.HasText("#f7f6f2") {
			t.Fatal("missing Moon light canvas hex in ThemeTryOn")
		}
	})

	t.Run("live-catalog-high-contrast", func(t *testing.T) {
		options := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptOptions(options)
			foundationexamples.LiveCatalog()
		}, 720, 900)
		defer assertCleanTester(t, tt)
		for _, high := range []bool{false, true, false} {
			options.Set(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: high})
			tt.Frame()
			if tt.HasText("Border.Floating · ") != high {
				t.Fatalf("Border.Floating visibility = %v, want %v", tt.HasText("Border.Floating · "), high)
			}
		}
	})

	t.Run("tones-modes-series", func(t *testing.T) {
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceInline)).Children(func() {
				foundationexamples.ThreeModes()
				foundationexamples.StatusTones()
				foundationexamples.AccentTones()
				foundationexamples.ChartSeries()
			})
		}, 640, 480)
		defer assertCleanTester(t, tt)
		tt.Frame()
		for _, want := range []string{"Healthy", "Breach", "Reasoning", "Streaming"} {
			if !tt.HasText(want) {
				t.Fatalf("missing expected color specimen %q", want)
			}
		}
	})
}

func TestFoundationScalesAndGovernanceExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTesterWith(func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceInline)).Children(func() {
			foundationexamples.TypeRamp()
			foundationexamples.SpaceRadius()
			foundationexamples.ElevationShadows()
			foundationexamples.ControlAlignment()
			foundationexamples.MotionScale()
			foundationexamples.StateMatrix()
			foundationexamples.SelectionMarkers()
			foundationexamples.StyleRecipes()
		})
	}, 720, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer assertCleanTester(t, tt)
	tt.Frame()
	for _, want := range []string{"Page title", "Apply", "Preview", "Action"} {
		if !tt.HasText(want) {
			t.Fatalf("missing expected scale/governance text %q", want)
		}
	}
}
