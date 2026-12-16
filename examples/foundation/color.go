package foundationexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ThemeTryOn demonstrates adopting a host appearance while scoping independent
// preset previews via theme.WithAppearance.
//
//mila:example DesignFoundation-02#theme-try-on
func ThemeTryOn(appearance *theme.Appearance) {
	// The window adopts the host's appearance. Each preview has its own scope.
	theme.AdoptAppearance(appearance)
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		for _, info := range theme.PresetsFor(theme.AppearanceLight) {
			candidate := theme.NewAppearance(theme.AppearanceOptions{
				Mode:          info.Mode,
				LightPreset:   info.ID,
				Radius:        theme.RadiusCompact,
				PanelMaterial: theme.PanelTranslucent,
				Tint:          theme.TintPercent(40),
			})
			theme.WithAppearance(candidate, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(style.Background(style.Palette.Background), style.Padding(theme.SpaceControl)).Children(func() {
					button.Button(func() string { return theme.FormatHex(tokens.Get().Surface.Canvas) }, button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Small},
					})
				})
			})
		}
	})
}

// ThreeModes demonstrates resolving light, dark, and pure black token sets side by side.
//
//mila:example DesignFoundation-02#three-modes
func ThreeModes() {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	ui.Row().Style(style.Gap(theme.SpaceInline)).Children(func() {
		for _, tokens := range []*theme.Tokens{&light, &dark, &black} {
			ui.Box().Style(style.Width(48), style.Height(32), style.Background(tokens.Surface.Base),
				style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tokens.Border.Base))
		}
	})
}

// StatusTones demonstrates subtle and solid semantic status tone surfaces.
//
//mila:example DesignFoundation-02#status-tones
func StatusTones() {
	ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return tok.ToneSurfaceStyle(tok.Status.Success, false)
		})).Children(func() {
		ui.Text("Healthy").Style(theme.TextRoleStyle(theme.TextLabel))
	})
	ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return tok.ToneSurfaceStyle(tok.Status.Danger, true)
		})).Children(func() {
		ui.Text("Breach").Style(theme.TextRoleStyle(theme.TextCaption))
	})
}

// AccentTones demonstrates categorical accent tone surfaces and interactive states.
//
//mila:example DesignFoundation-02#accent-tones
func AccentTones() {
	ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return tok.ToneSurfaceStyle(tok.Accent.Purple, false)
		})).Children(func() {
		ui.Text("Reasoning").Style(theme.TextRoleStyle(theme.TextLabel))
	})
	ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return tok.ToneInteractiveStateStyle(tok.Accent.Teal, false, true, false)
		})).Children(func() {
		ui.Text("Streaming").Style(theme.TextRoleStyle(theme.TextLabel))
	})
}

// LiveCatalog demonstrates inspecting every token's live contrast grade against its assigned surface.
//
//mila:example DesignFoundation-02#live-catalog
func LiveCatalog() {
	// Check the contrast of each token against its assigned surface.
	tokens := theme.TokensOf()
	catalog := ui.NewMemoFunc(func() []theme.TokenSpec { return tokens.Get().Catalog() }, nil)
	ui.Column().Style(style.Gap(theme.SpaceInline)).Children(func() {
		for i := range catalog.Peek() {
			ui.Show(func() bool { return catalog.Get()[i].Contrast != theme.ContrastUnchecked }, func() {
				ui.Text(func() string {
					spec := catalog.Get()[i]
					ratio := theme.ContrastRatio(spec.Color, spec.Against)
					return spec.Name + " · " + theme.ContrastGradeFor(ratio, spec.Contrast)
				}).Style(theme.TextRoleStyle(theme.TextMono))
			})
		}
	})
}

// ChartSeries demonstrates iterating over the theme's categorical chart series palette.
//
//mila:example DesignFoundation-02#chart-series
func ChartSeries() {
	tokens := theme.TokensOf()
	for i := range tokens.Peek().Chart.Series {
		ui.Box().Style(style.Width(24), style.Height(12), theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Chart.Series[i]))
		}))
	}
}
