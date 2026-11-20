package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) selectAppearance(mode theme.AppearanceMode) {
	if theme.ModeOf(s.Appearance.Theme) != mode {
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
	}
}

func (s *State) appearancePicker(c *ui.Context, narrow bool) {
	locale := c.Locale()
	mode := string(theme.ModeOf(s.Appearance.Theme))
	choices := []picker.SelectOption{
		{ID: string(theme.AppearanceLight), Label: galleryText(locale, "shellLight")},
		{ID: string(theme.AppearanceDark), Label: galleryText(locale, "shellDark")},
		{ID: string(theme.AppearanceBlack), Label: galleryText(locale, "shellBlack")},
	}
	width := float32(204)
	if narrow {
		width = 184
	}
	c.Key("showcase-theme")
	picker.Select(c, &mode, choices, picker.SelectOptions{
		Label: galleryText(locale, "shellAppearance"), Variant: picker.SelectMinimal,
		Placement: picker.SelectBelowEnd, PopupWidth: 220, Appearance: s.Appearance,
		OnChange: func() { s.selectAppearance(theme.AppearanceMode(mode)) },
	}).MaxWidth(width)
}
