package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThemeScopeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	baseline := theme.ActiveScopeCount()
	t.Cleanup(func() {
		if got := theme.ActiveScopeCount(); got != baseline {
			t.Fatalf("theme window scope leaked on close: got %d active scopes, want %d", got, baseline)
		}
	})

	mounted := ui.NewSignal(true)
	localOpts := ui.NewSignal(theme.AppearanceOptions{
		Mode:       theme.AppearanceDark,
		DarkPreset: theme.PresetMoon,
		Radius:     theme.RadiusCompact,
	})
	localApp := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{
		Mode:        theme.AppearanceLight,
		LightPreset: theme.PresetPaperSlate,
	}))
	localReduced := ui.NewSignal(false)
	overrideTokens := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))

	var optsScopeMode theme.AppearanceMode
	var appScopeMode theme.AppearanceMode
	var tokScopeMode theme.AppearanceMode

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				theme.WithOptions(localOpts, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12),
						s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
							optsScopeMode = tok.Mode
							return tok.Surface.Raised
						})),
					).Children(func() {
						ui.Text("Options scope")
						theme.WithAppearance(localApp, func() {
							theme.WithReducedMotion(localReduced, func() {
								ui.Box().Style(s.Padding(8),
									s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
										appScopeMode = tok.Mode
										return tok.Surface.Canvas
									})),
								).Children(func() {
									ui.Text("Appearance scope")
								})
							})
						})
						theme.WithTokens(overrideTokens, func() {
							ui.Box().Style(s.Padding(8),
								s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
									tokScopeMode = tok.Mode
									return tok.Surface.Canvas
								})),
							).Children(func() {
								ui.Text("Tokens scope")
							})
						})
					})
				}).Key("theme-scopes-idle")
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight))

	testkit.Settle(t, h, 120)
	if got := theme.ActiveScopeCount(); got != baseline+1 {
		t.Fatalf("expected active theme scope count %d while mounted, got %d", baseline+1, got)
	}
	if optsScopeMode != theme.AppearanceDark || appScopeMode != theme.AppearanceLight || tokScopeMode != theme.AppearanceBlack {
		t.Fatalf("initial scoped modes mismatch: opts=%v app=%v tok=%v", optsScopeMode, appScopeMode, tokScopeMode)
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch root appearance mode and every nested scope reactively, then verify zero idle repaints.
	h.SetMode(theme.AppearanceDark)
	localOpts.Set(theme.AppearanceOptions{
		Mode:   theme.AppearanceBlack,
		Radius: theme.RadiusSoft,
	})
	localApp.Set(theme.NewAppearance(theme.AppearanceOptions{
		Mode:         theme.AppearanceDark,
		HighContrast: true,
	}))
	localReduced.Set(true)
	overrideTokens.Set(theme.Resolve(theme.AppearanceLight, true))
	h.Frame()
	testkit.Settle(t, h, 120)
	if optsScopeMode != theme.AppearanceBlack || appScopeMode != theme.AppearanceDark || tokScopeMode != theme.AppearanceLight {
		t.Fatalf("updated scoped modes mismatch: opts=%v app=%v tok=%v", optsScopeMode, appScopeMode, tokScopeMode)
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
