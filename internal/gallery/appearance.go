package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func (s *State) setAccentColor(accent style.Color) {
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
	opts := s.currentAppearanceOptions()
	opts.Tint = tint
	s.adoptPreview(theme.NewAppearance(opts))
}

// Preserve the committed tint when publishing a transient or unrelated change.
func (s *State) adoptPreview(next *theme.Appearance) {
	prev := s.tintPreviewing
	s.tintPreviewing = true
	defer func() { s.tintPreviewing = prev }()
	s.AdoptAppearance(next)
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

func (s *State) liveCodeStyleReader() func() codeblock.CodeStyle {
	if s == nil || s.window == nil {
		return nil
	}
	w := s.window
	return func() codeblock.CodeStyle { return w.settings.Get().CodeStyle }
}

func (s *State) setCodeStyle(style codeblock.CodeStyle) {
	s.codeStyle = style
	s.settingsChanged()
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
	s.settingsChanged()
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
	s.applyReadingWidth(mode)
	s.settingsChanged()
}

func (s *State) applyReadingWidth(mode string) {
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
		// The adopted theme may still be in use by the previous frame.
		next, native := *s.Appearance, *s.Appearance.Theme
		native.TooltipDelay = d
		next.Theme = &native
		s.adoptPreview(&next)
		return
	}
	s.settingsChanged()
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
	s.tooltipDelay = 0
	s.zoom, s.zoomPending = 1, true
	s.applyReadingWidth("regular")
	s.appearanceSettings.ResetDrafts()
	s.moduleAppearanceSettings.ResetDrafts()
	s.drawerAppearanceSettings.ResetDrafts()
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
}

func (s *State) appearanceSegments(width float32) {
	c := ui.Current()
	size := c.Size()
	compact := ui.NewMemo(func() bool {
		if s.ComponentsOnly {
			return true
		}
		w := size.Get().Width
		if w <= 0 {
			w = width
		}
		return w < appearanceTextWidth
	})
	selected := ui.NewSignal(string(s.appearanceSelection))
	readers.WatchString(func() string { return string(s.liveSettings().Theme.Mode) }, func(mode, _ string) {
		selected.Set(mode)
	})
	choices := func() []segmented.SegmentOption {
		locale := c.Locale()
		items := []segmented.SegmentOption{
			{ID: string(theme.AppearanceLight), Label: galleryText(locale, "shellLight")},
			{ID: string(theme.AppearanceDark), Label: galleryText(locale, "shellDark")},
			{ID: string(theme.AppearanceBlack), Label: galleryText(locale, "shellBlack")},
		}
		if compact.Get() {
			items[0].Icon = icons.Sun()
			items[1].Icon = icons.Moon()
			items[2].Icon = icons.Eclipse()
		}
		return items
	}
	ui.DynamicOn(compact.Get, func(iconOnly bool) {
		segmented.Segmented(selected, choices, segmented.Options{
			Label: browserLabel("shellAppearance"), Size: button.Small, IconOnly: iconOnly,
			OnChange: func(id string) { s.selectAppearance(theme.AppearanceMode(id)) },
		}).Key("showcase-theme").Style(style.NoShrink(true))
	})
}

func (s *State) zoomIndicatorBadge() {
	c := ui.Current()
	ui.Show(func() bool { return math.Abs(float64(c.Zoom()-1)) > 0.001 }, func() {
		pct := ui.NewMemo(func() int { return int(math.Round(float64(c.Zoom() * 100))) })
		label := func() string { return fmt.Sprintf("%d%%", pct.Get()) }
		tip := func() string {
			return galleryText(c.Locale(), "shellZoomResetTooltip", map[string]any{"pct": pct.Get()})
		}
		btn := button.StyleButton(ui.Button(label), button.Style{
			Variant: button.Neutral, Size: button.Small,
		}).Key("browser-zoom-reset").Style(
			style.Height(button.Small.Height()), style.Padding(0, 5), style.NoShrink(true),
			style.FontWeight(600), style.FontFeatures("tnum"),
			theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Micro))
			}),
		).Label(tip).Tooltip(tip)
		settingsAction(btn, func() { s.setZoom(1) })
	})
}

func (s *State) openAppearanceSettings() {
	s.Browser.AppearanceDrawerOpen = !s.Browser.AppearanceDrawerOpen
	s.drawerChanged()
}

func (s *State) appearanceSettingsButton() {
	ui.DynamicOn(func() button.Variant {
		if s.drawerOpen() {
			return button.Neutral
		}
		return button.Quiet
	}, func(variant button.Variant) {
		btn := button.IconButton(browserLabel("shellAppearanceSettings"), icons.SlidersHorizontal(), button.Style{
			Variant: variant,
			Size:    button.Small,
		}).Key("browser-appearance-settings").Style(style.Width(28), style.Height(28), style.NoShrink(true)).Selected(s.drawerOpen)
		settingsAction(btn, s.openAppearanceSettings)
	})
}
