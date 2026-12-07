package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	appearanceSettingsID    = "settings-appearance"
	appearanceSettingsIndex = 819
	appearanceDrawerWidth   = float32(672)
)

func (s *State) appearanceSettingsOptions(width float32, hidePreview, hideHeader bool) appearance.SettingsOptions {
	return appearance.SettingsOptions{
		MaxWidth:       780,
		AvailableWidth: width,
		HidePreview:    hidePreview,
		HideHeader:     hideHeader,
		HostUIFont:     s.fontFamily,
		OnThemeChange: func(next theme.AppearanceOptions) {
			s.AdoptAppearance(theme.NewAppearance(next))
		},
		OnTintPreview: func(t theme.Tint) {
			s.previewAppearanceTint(t)
		},
		OnTintCommit: func(t theme.Tint) {
			s.setAppearanceTint(t)
		},
		OnCodeStyleChange: func(style codeblock.CodeStyle) {
			s.setCodeStyle(style)
		},
		OnZoomChange: func(z float32) {
			s.setZoom(z)
		},
		OnReadingWidthChange: func(rw appearance.ReadingWidth) {
			s.setReadingWidth(string(rw))
		},
		OnMotionChange: func(p motion.Policy) {
			s.motionPolicy = p
		},
		OnTooltipDelayChange: func(d time.Duration) {
			s.setTooltipDelay(d)
		},
		OnResetAll: s.resetAllAppearanceSettings,
	}
}

func (s *State) renderAppearanceSettingsPage(c *ui.Context, width float32) {
	st := &s.appearanceSettings
	if s.Browser.ModuleStageOnly {
		st = &s.moduleAppearanceSettings
	}
	appearance.SettingsPanel(c.Key("appearance-panel"), st, s.appearanceSettingsValue(), s.appearanceSettingsOptions(width, false, false))
}

func (s *State) browserAppearanceDrawer(c *ui.Context, viewportWidth float32) {
	b := &s.Browser
	locale := c.Locale()
	val := s.appearanceSettingsValue()
	drawerW := min(appearanceDrawerWidth, viewportWidth)
	if viewportWidth < 720 {
		drawerW = viewportWidth
	}
	panelW := max(float32(0), drawerW-40)
	totalMod := appearance.TotalModifiedCount(val)
	c.Key("browser-appearance-drawer")
	surface.Drawer(c, &b.AppearanceDrawerOpen, surface.DrawerOptions{
		Title:       galleryText(locale, "shellAppearanceSettings"),
		Description: appearance.ContextSummary(c, val),
		Side:        surface.DrawerRight,
		Scrim:       surface.DrawerScrimSubtle,
		Width:       appearanceDrawerWidth,
	}, func() {
		opts := s.appearanceSettingsOptions(panelW, true, true)
		opts.MaxWidth = panelW
		opts.ViewportHeight = 0
		opts.FillHeight = false
		appearance.SettingsPanel(c.Key("drawer-appearance-panel"), &s.drawerAppearanceSettings, val, opts)
	}, func() {
		button.Button(c.Key("drawer-restore-defaults"), galleryText(locale, "shellAppearanceRestoreDefaults"), button.Options{
			Icon: icons.RotateCcw(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     totalMod == 0,
				ReduceMotion: true,
			},
		}).OnClick(s.resetAllAppearanceSettings)
	}, &b.AppearanceDrawerScroll)
}

const appearanceSettingsExampleCode = `// Retain SettingsState and SettingsValue fields on the window model outside View.
app := theme.NewAppearance(m.Value.Theme)
app.Theme.TooltipDelay = m.Value.TooltipDelay

c.SetZoom(m.Value.Zoom)
theme.Adopt(c, app)
motion.Adopt(c, m.Value.Motion)

c.OnWindowShortcut(ui.Cmd, ui.KeyEqual, func() { m.Value.Zoom = theme.StepZoom(m.Value.Zoom, 1) })
c.OnWindowShortcut(ui.Cmd, ui.KeyMinus, func() { m.Value.Zoom = theme.StepZoom(m.Value.Zoom, -1) })
c.OnWindowShortcut(ui.Cmd, ui.Key0, func() { m.Value.Zoom = 1 })

appearance.SettingsPanel(c.Key("appearance"), &m.Settings, m.Value, appearance.SettingsOptions{
    OnThemeChange:        func(next theme.AppearanceOptions) { m.Value.Theme = next; m.rebuild(next) },
    OnTintPreview:        func(t theme.Tint) { p := m.Value.Theme; p.Tint = t; m.rebuild(p) },
    OnTintCommit:         func(t theme.Tint) { m.Value.Theme.Tint = t; m.rebuild(m.Value.Theme) },
    OnCodeStyleChange:    func(s codeblock.CodeStyle) { m.Value.CodeStyle = s },
    OnZoomChange:         func(z float32) { m.Value.Zoom = z },
    OnReadingWidthChange: func(rw appearance.ReadingWidth) { m.Value.ReadingWidth = rw },
    OnMotionChange:       func(p motion.Policy) { m.Value.Motion = p },
    OnTooltipDelayChange: func(d time.Duration) { m.Value.TooltipDelay = d },
    OnResetAll:           m.ResetAppearance,
})`

func appearanceSettingsCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_settings_appearance_name")
	purpose := galleryText("zh-Hans", "catalog_settings_appearance_purpose")
	return CatalogEntry{
		Index:            appearanceSettingsIndex,
		ID:               appearanceSettingsID,
		Name:             name,
		ShortName:        name,
		Purpose:          purpose,
		NavigationGroup:  "布局、浮层与设置",
		NavigationModule: "外观设置",
		Category:         "容器与布局",
		Topic:            "appearance",
		Guide:            "appearance",
		sourceFile:       "appearance_settings.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections: func(s *State) documentDetail {
			return documentDetail{
				Stages: []documentStage{{
					ID:    "usage",
					Title: galleryText(s.locale, "appearancePageTitle"),
					Preview: func(c *ui.Context, width float32) {
						s.renderAppearanceSettingsPage(c, width)
					},
				}},
				Code: appearanceSettingsExampleCode,
			}
		},
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderAppearanceSettingsPage(c, size.ContentWidth)
		},
	}
}
