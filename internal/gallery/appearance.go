package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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

func (s *State) updateAppearanceOptions(mutate func(*theme.AppearanceOptions)) {
	opts := s.currentAppearanceOptions()
	mutate(&opts)
	s.AdoptAppearance(theme.NewAppearance(opts))
}

func (s *State) selectAppearance(mode theme.AppearanceMode) {
	opts := s.currentAppearanceOptions()
	if opts.Mode != mode {
		opts.Mode = mode
		s.AdoptAppearance(theme.NewAppearance(opts))
	}
}

func (s *State) applyPreset(mode theme.AppearanceMode, preset theme.PresetID) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.Mode = mode
		switch mode {
		case theme.AppearanceLight:
			o.LightPreset = preset
		case theme.AppearanceDark:
			o.DarkPreset = preset
		}
	})
}

func (s *State) setRadiusStyle(style theme.RadiusStyle) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.Radius = style
	})
}

func (s *State) setPanelMaterial(material theme.PanelMaterial) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.PanelMaterial = material
	})
}

func (s *State) setAccentColor(accent ui.Color) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.Accent = accent
	})
}

func (s *State) setAppearanceTint(tint theme.Tint) {
	s.appearanceTint = tint
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.Tint = tint
	})
}

func (s *State) previewAppearanceTint(tint theme.Tint) {
	s.tintPreviewing = true
	defer func() { s.tintPreviewing = false }()
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.Tint = tint
	})
}

func (s *State) setTypographyOptions(mutate func(*theme.TypographyOptions)) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		mutate(&o.Typography)
	})
}

func (s *State) setHighContrast(enabled bool) {
	s.HighContrast = enabled
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.HighContrast = enabled
	})
}

func (s *State) setHighContrastDiff(enabled bool) {
	s.HighContrastDiff = enabled
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		o.HighContrastDiff = enabled
	})
}

func (s *State) effectiveCodeStyle() codeblock.CodeStyle {
	if s == nil {
		return codeblock.CodeStyleAuto
	}
	return s.codeStyle
}

func (s *State) setCodeStyle(style codeblock.CodeStyle) {
	s.codeStyle = style
}

func (s *State) effectiveZoom() float32 {
	if s.zoom <= 0 || math.IsNaN(float64(s.zoom)) || math.IsInf(float64(s.zoom), 0) {
		return 1
	}
	return s.zoom
}

func (s *State) setZoom(z float32) {
	if z <= 0 || math.IsNaN(float64(z)) || math.IsInf(float64(z), 0) {
		z = 1
	}
	levels := theme.ZoomLevels()
	z = max(levels[0], min(levels[len(levels)-1], z))
	s.zoom = z
	s.zoomPending = true
}

func (s *State) stepZoom(dir int) {
	s.setZoom(theme.StepZoom(s.effectiveZoom(), dir))
}

func (s *State) effectiveReadingWidth() string {
	switch s.readingWidth {
	case "wide", "expanded":
		return "wide"
	case "full":
		return "full"
	default:
		return "regular"
	}
}

func (s *State) conversationWidthKey() string {
	switch s.effectiveReadingWidth() {
	case "wide":
		return "expanded"
	case "full":
		return "full"
	default:
		return "regular"
	}
}

func (s *State) setReadingWidth(mode string) {
	switch mode {
	case "wide", "expanded":
		s.readingWidth = "wide"
	case "full":
		s.readingWidth = "full"
	default:
		s.readingWidth = "regular"
	}
	key := s.conversationWidthKey()
	s.Composers.ConversationForm.stageWidthKey = key
	s.Composers.ConversationModule.stageWidthKey = key
	s.Composers.ConversationPreview.stageWidthKey = key
}

func (s *State) setTooltipDelay(d time.Duration) {
	s.tooltipDelay = d
	if s.Appearance != nil && s.Appearance.Theme != nil {
		s.Appearance.Theme.TooltipDelay = d
	}
}

func (s *State) appearanceSettingsValue() appearance.SettingsValue {
	opts := s.currentAppearanceOptions()
	// Keep SettingsValue.Theme.Tint bound to the committed tint so live drag
	// previews on s.Appearance never inflate modified counts or reset SliderEdit.
	opts.Tint = s.appearanceTint
	return appearance.SettingsValue{
		Theme:        opts,
		CodeStyle:    s.effectiveCodeStyle(),
		Zoom:         s.effectiveZoom(),
		ReadingWidth: appearance.ReadingWidth(s.effectiveReadingWidth()),
		Motion:       s.motionPolicy,
		TooltipDelay: s.tooltipDelay,
	}
}

func (s *State) resetAllAppearanceSettings() {
	s.appearanceTint = theme.Tint{}
	s.codeStyle = codeblock.CodeStyleAuto
	s.motionPolicy = motion.Policy{}
	s.setTooltipDelay(0)
	s.setZoom(1)
	s.setReadingWidth("regular")
	s.appearanceSettings.ResetDrafts()
	s.moduleAppearanceSettings.ResetDrafts()
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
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
	segmented.Segmented(c, &s.appearanceSelection, choices, segmented.Options{
		Label: galleryText(locale, "shellAppearance"), Size: button.Small, IconOnly: compact,
		OnChange: func(id string) { s.selectAppearance(theme.AppearanceMode(id)) },
	}).Shrink(0)
}

func (s *State) zoomIndicatorBadge(c *ui.Context) {
	z := c.Zoom()
	if math.Abs(float64(z-1)) <= 0.001 {
		return
	}
	locale := c.Locale()
	tok := theme.TokensOf(c)
	pct := int(math.Round(float64(z * 100)))
	label := fmt.Sprintf("%d%%", pct)
	tip := galleryText(locale, "shellZoomResetTooltip", map[string]any{"pct": pct})
	c.Key("browser-zoom-reset")
	btn := button.StyleButton(c, ui.Button(c, label), button.Style{
		Variant: button.Neutral, Size: button.Small, ReduceMotion: true,
	}).Height(24).Padding(0, 7).Shrink(0).
		Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").
		Label(tip).Tooltip(tip).OnClick(func() { s.setZoom(1) })
	_ = btn
}

func (s *State) openAppearanceSettings() {
	if entry, ok := LookupCatalogCode("Settings-03"); ok {
		s.browserNavigateReference(entry)
	}
}

func (s *State) appearanceSettingsButton(c *ui.Context) {
	locale := c.Locale()
	label := galleryText(locale, "shellAppearanceSettings")
	active := s.Mode == "" && catalogEntry(s.Page).Code == "Settings-03"
	variant := button.Quiet
	if active {
		variant = button.Neutral
	}
	c.Key("browser-appearance-settings")
	button.IconButton(c, label, icons.SlidersHorizontal(), button.Style{
		Variant: variant, Size: button.Small, ReduceMotion: true,
	}).Size(28, 28).Shrink(0).Tooltip(label).Selected(active).OnClick(s.openAppearanceSettings)
}
