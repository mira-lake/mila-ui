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
	return RadioCards(c, selected, []RadioCardOption{
		{ID: string(theme.AppearanceLight), Label: o.LightLabel},
		{ID: string(theme.AppearanceDark), Label: o.DarkLabel},
		{ID: string(theme.AppearanceBlack), Label: o.BlackLabel},
	}, RadioCardsOptions{Label: o.Label, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion,
		Preview: func(c *ui.Context, id string) { appearanceCardPreview(c, theme.AppearanceMode(id)) },
		OnChange: func(id string) {
			*selected = theme.AppearanceMode(id)
			if o.OnChange != nil {
				o.OnChange(*selected)
			}
		},
	})
}

// Miniatures use the same semantic theme roles as the real appearance, without
// changing Context.Theme or allocating an Appearance for every rebuilt card.
var appearanceCardThemes = map[theme.AppearanceMode]*ui.Theme{
	theme.AppearanceLight: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme,
	theme.AppearanceDark:  theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme,
	theme.AppearanceBlack: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme,
}

func appearanceCardPreview(c *ui.Context, mode theme.AppearanceMode) {
	t := appearanceCardThemes[mode]
	ui.Row(c).FillWidth().Height(88).Radius(6).Clip().Border(1, t.Border).Background(t.Background).Children(func() {
		sidebar := ui.Column(c).WidthPercent(27).HeightPercent(100).Padding(8, 6).Gap(5).Background(t.Surface)
		if mode == theme.AppearanceBlack {
			sidebar.Border(1, t.Border).BorderWidth(0, 1, 0, 0)
		}
		sidebar.Children(func() {
			ui.Box(c).WidthPercent(65).Height(4).Radius(2).Background(t.TextMuted)
			choice := ui.Box(c).FillWidth().Height(10).Radius(3)
			if mode == theme.AppearanceBlack {
				choice.Border(1, t.TextMuted)
			} else {
				choice.Background(t.Accent.Alpha(.25))
			}
			ui.Box(c).WidthPercent(75).Height(4).Radius(2).Background(t.TextMuted.Alpha(.4))
		})
		ui.Column(c).Grow(1).MinWidth(0).Padding(12).Gap(7).Children(func() {
			ui.Box(c).WidthPercent(55).Height(5).Radius(2).Background(t.Text)
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(t.TextMuted.Alpha(.4))
			ui.Box(c).WidthPercent(75).Height(4).Radius(2).Background(t.TextMuted.Alpha(.4))
			ui.Box(c).Width(28).Height(12).Radius(3).Background(t.Accent)
		})
	})
}
