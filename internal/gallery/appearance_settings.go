package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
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

func (s *State) appearanceSettingsOptions(hidePreview, hideHeader bool) appearance.SettingsOptions {
	return appearance.SettingsOptions{
		MaxWidth:    780,
		HidePreview: hidePreview,
		HideHeader:  hideHeader,
		HostUIFont:  s.fontFamily,
		OnThemeChange: func(next theme.AppearanceOptions) {
			s.AdoptAppearance(theme.NewAppearance(next))
		},
		OnTintPreview:        s.previewAppearanceTint,
		OnTintCommit:         s.setAppearanceTint,
		OnCodeStyleChange:    s.setCodeStyle,
		OnZoomChange:         s.setZoom,
		OnReadingWidthChange: func(rw appearance.ReadingWidth) { s.setReadingWidth(string(rw)) },
		OnMotionChange: func(p motion.Policy) {
			s.motionPolicy = p
			s.settingsChanged()
		},
		OnTooltipDelayChange: s.setTooltipDelay,
		OnResetAll:           s.resetAllAppearanceSettings,
	}
}

func (s *State) renderAppearanceSettingsPage(_ float32) {
	st := &s.appearanceSettings
	if s.Browser.ModuleStageOnly {
		st = &s.moduleAppearanceSettings
	}
	// Let the workbench measure its live width so a narrow first layout
	// doesn't cap the preview after the window grows.
	appearance.SettingsPanel(st, readers.Memo(s.liveSettings), s.appearanceSettingsOptions(false, false)).Key("appearance-panel")
}

func (s *State) browserAppearanceDrawer(viewportWidth float32) {
	b := &s.Browser
	open := ui.NewSignal(b.AppearanceDrawerOpen)
	ui.Watch(s.drawerOpen, func(next, _ bool) { open.Set(next) })
	value := readers.Memo(s.liveSettings)
	size := ui.Current().Size()
	panelWidth := func() float32 {
		w := size.Get().Width
		if w <= 0 {
			w = viewportWidth
		}
		if w >= 720 {
			w = appearanceDrawerWidth
		}
		return max(0, w-40)
	}
	surface.Drawer(open, surface.DrawerOptions{
		TitleFunc:       settingsLabel("shellAppearanceSettings"),
		DescriptionFunc: func() string { return appearance.ContextSummary(value.Get()) },
		Side:            surface.DrawerRight,
		Scrim:           surface.DrawerScrimSubtle,
		Width:           appearanceDrawerWidth,
		Configure:       func(panel ui.Element) { panel.Key("browser-appearance-drawer") },
		OnDismiss: func() {
			b.AppearanceDrawerOpen = false
			s.drawerChanged()
		},
	}, func() {
		opts := s.appearanceSettingsOptions(true, true)
		opts.MaxWidthFunc, opts.AvailableWidthFunc = panelWidth, panelWidth
		opts.DisabledFunc = inverted(open)
		appearance.SettingsPanel(&s.drawerAppearanceSettings, value, opts).Key("drawer-appearance-panel")
	}, func() {
		btn := button.Button(settingsLabel("shellAppearanceRestoreDefaults"), button.Options{
			Icon: icons.RotateCcw(),
			Style: button.Style{
				Variant: button.Quiet, Size: button.Small, ReduceMotion: true,
				DisabledFunc: func() bool { return !open.Get() || appearance.TotalModifiedCount(value.Get()) == 0 },
			},
		}).Key("drawer-restore-defaults")
		settingsAction(btn, s.resetAllAppearanceSettings)
	}, b.AppearanceDrawerScroll)
}

const appearanceSettingsExampleCode = `// Set up the window once. Keep drafts local to each settings panel.
c := ui.Current()
defaults := appearance.SettingsValue{
    Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
    Zoom: 1, ReadingWidth: appearance.ReadingWidthRegular,
}
value := ui.NewSignal(defaults)
state := appearance.NewSettingsState()
edit := func(change func(*appearance.SettingsValue)) {
    v := value.Peek()
    change(&v)
    value.Set(v)
}

// Live tint is separate from the saved value while dragging.
current := ui.NewMemo(func() theme.AppearanceOptions { return value.Get().Theme })
delay := ui.NewMemo(func() time.Duration { return value.Get().TooltipDelay })
theme.AdoptAppearance(func() *theme.Appearance {
    app := theme.NewAppearance(current.Get())
    app.Theme.TooltipDelay = delay.Get()
    return app
})
motion.Adopt(func() motion.Policy { return value.Get().Motion })
ui.Watch(func() float32 { return value.Get().Zoom }, func(z, _ float32) { c.SetZoom(z) })
zoom := func(z float32) { edit(func(v *appearance.SettingsValue) { v.Zoom = z }) }
ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { zoom(theme.StepZoom(value.Peek().Zoom, 1)) })
ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { zoom(theme.StepZoom(value.Peek().Zoom, -1)) })
ui.Shortcut(ui.Cmd, ui.Key0, func() { zoom(1) })

appearance.SettingsPanel(&state, value, appearance.SettingsOptions{
    OnThemeChange: func(next theme.AppearanceOptions) {
        edit(func(v *appearance.SettingsValue) { v.Theme = next })
    },
    OnTintPreview: func(t theme.Tint) {
        next := value.Peek().Theme
        next.Tint = t
        current.Set(next)
    },
    OnTintCommit: func(t theme.Tint) {
        edit(func(v *appearance.SettingsValue) { v.Theme.Tint = t })
    },
    OnCodeStyleChange: func(s codeblock.CodeStyle) {
        edit(func(v *appearance.SettingsValue) { v.CodeStyle = s })
    },
    OnZoomChange: zoom,
    OnReadingWidthChange: func(w appearance.ReadingWidth) {
        edit(func(v *appearance.SettingsValue) { v.ReadingWidth = w })
    },
    OnMotionChange: func(p motion.Policy) {
        edit(func(v *appearance.SettingsValue) { v.Motion = p })
    },
    OnTooltipDelayChange: func(d time.Duration) {
        edit(func(v *appearance.SettingsValue) { v.TooltipDelay = d })
    },
    OnResetAll: func() {
        value.Set(defaults)
        current.Set(defaults.Theme)
    },
}).Key("appearance")`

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
					ID:      "usage",
					Title:   galleryText(s.locale, "appearancePageTitle"),
					Preview: s.renderAppearanceSettingsPage,
				}},
				Code: appearanceSettingsExampleCode,
			}
		},
		render: func(s *State, size demoSize) {
			s.renderAppearanceSettingsPage(size.ContentWidth)
		},
	}
}
