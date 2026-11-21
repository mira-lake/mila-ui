package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The desktop toolbar also needs space for search, language and a build label.
const appearanceTextWidth = 1280

func (s *State) currentAppearanceOptions() theme.AppearanceOptions {
	if s.Appearance != nil {
		opts := s.Appearance.Options
		opts.Mode = theme.ModeOf(s.Appearance.Theme)
		return opts
	}
	return theme.AppearanceOptions{
		Mode:             theme.AppearanceDark,
		HighContrast:     s.HighContrast,
		HighContrastDiff: s.HighContrastDiff,
	}
}

func (s *State) selectAppearance(mode theme.AppearanceMode) {
	opts := s.currentAppearanceOptions()
	if opts.Mode != mode {
		opts.Mode = mode
		s.AdoptAppearance(theme.NewAppearance(opts))
	}
}

func (s *State) setHighContrast(enabled bool) {
	s.HighContrast = enabled
	opts := s.currentAppearanceOptions()
	opts.HighContrast = enabled
	s.AdoptAppearance(theme.NewAppearance(opts))
}

func (s *State) setHighContrastDiff(enabled bool) {
	s.HighContrastDiff = enabled
	opts := s.currentAppearanceOptions()
	opts.HighContrastDiff = enabled
	s.AdoptAppearance(theme.NewAppearance(opts))
}

func (s *State) appearanceSegments(c *ui.Context, width float32) {
	locale := c.Locale()
	choices := []segmented.SegmentOption{
		{ID: string(theme.AppearanceLight), Label: galleryText(locale, "shellLight")},
		{ID: string(theme.AppearanceDark), Label: galleryText(locale, "shellDark")},
		{ID: string(theme.AppearanceBlack), Label: galleryText(locale, "shellBlack")},
	}
	compact := width < appearanceTextWidth
	if compact {
		choices[0].Icon = icons.Sun()
		choices[1].Icon = icons.Moon()
		choices[2].Icon = icons.Eclipse()
	}
	c.Key("showcase-theme")
	segmented.Segmented(c, &s.appearanceSelection, choices, segmented.SegmentedOptions{
		Label: galleryText(locale, "shellAppearance"), Size: button.Small, IconOnly: compact,
		OnChange: func(id string) { s.selectAppearance(theme.AppearanceMode(id)) },
	}).Shrink(0)
}
