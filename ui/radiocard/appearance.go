package radiocard

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AppearanceCardsOptions names the three explicit appearance choices. The host
// supplies localized labels and owns adopting/persisting the selected appearance.
type AppearanceCardsOptions struct {
	Label, LightLabel, DarkLabel, BlackLabel string
	Disabled, ReduceMotion                   bool
	OnChange                                 func(theme.AppearanceMode)
}

// AppearanceCards composes RadioCards with miniature light, dark and black
// surfaces. It does not infer system appearance, change a window or save settings.
// The host adopts the chosen mode from OnChange on the original window.
func AppearanceCards(c *ui.Context, selected *theme.AppearanceMode, o AppearanceCardsOptions) ui.Element {
	curTok := theme.TokensOf(c)
	highContrast := curTok.HighContrast
	rad := curTok.Radius
	return RadioCards(c, selected, []RadioCardOption{
		{ID: string(theme.AppearanceLight), Label: o.LightLabel},
		{ID: string(theme.AppearanceDark), Label: o.DarkLabel},
		{ID: string(theme.AppearanceBlack), Label: o.BlackLabel},
	}, RadioCardsOptions{Label: o.Label, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion,
		Preview: func(c *ui.Context, id string) { appearanceCardPreview(c, theme.AppearanceMode(id), highContrast, rad) },
		OnChange: func(id string) {
			if o.OnChange != nil {
				o.OnChange(theme.AppearanceMode(id))
			}
		},
	})
}

// Miniatures use the same semantic theme roles as the real appearance, without
// changing Context.Theme or allocating an Appearance for every rebuilt card.
var appearanceCardTokens = [2]map[theme.AppearanceMode]theme.Tokens{
	{
		theme.AppearanceLight: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens(),
		theme.AppearanceDark:  theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens(),
		theme.AppearanceBlack: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens(),
	},
	{
		theme.AppearanceLight: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}).Tokens(),
		theme.AppearanceDark:  theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}).Tokens(),
		theme.AppearanceBlack: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens(),
	},
}

func appearanceCardPreview(c *ui.Context, mode theme.AppearanceMode, highContrast bool, rad theme.RadiusTokens) {
	palette := appearanceCardTokens[0]
	if highContrast {
		palette = appearanceCardTokens[1]
	}
	tok := palette[mode]
	miniRad := min(rad.Small, float32(4))
	ui.Row(c).FillWidth().Height(88).Radius(rad.Card).Clip().Border(1, tok.Border.Subtle).Background(tok.Surface.Canvas).Children(func() {
		sidebar := ui.Column(c).WidthPercent(27).HeightPercent(100).Padding(8, 6).Gap(5).Background(tok.Surface.Base)
		if mode == theme.AppearanceBlack {
			sidebar.Border(1, tok.Border.Subtle).BorderWidth(0, 1, 0, 0)
		}
		sidebar.Children(func() {
			ui.Box(c).WidthPercent(65).Height(4).Radius(rad.Micro).Background(tok.Text.Muted)
			choice := ui.Box(c).FillWidth().Height(10).Radius(miniRad)
			if mode == theme.AppearanceBlack {
				choice.Border(1, tok.Selection.Border)
			} else {
				choice.Background(tok.Selection.SurfaceHover)
			}
			ui.Box(c).WidthPercent(75).Height(4).Radius(rad.Micro).Background(tok.Border.Base)
		})
		ui.Column(c).Grow(1).MinWidth(0).Padding(12).Gap(7).Children(func() {
			ui.Box(c).WidthPercent(55).Height(5).Radius(rad.Micro).Background(tok.Text.Primary)
			ui.Box(c).FillWidth().Height(4).Radius(rad.Micro).Background(tok.Border.Base)
			ui.Box(c).WidthPercent(75).Height(4).Radius(rad.Micro).Background(tok.Border.Base)
			ui.Box(c).Width(28).Height(12).Radius(miniRad).Background(tok.Action.Primary)
		})
	})
}
