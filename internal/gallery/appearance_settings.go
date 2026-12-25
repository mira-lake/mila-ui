package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		HostUIFont:  prop.Str(s.fontFamily),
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
	appearance.SettingsPanel(st, memoAppearanceSettings(s.liveSettings), s.appearanceSettingsOptions(false, false)).Key("appearance-panel")
}

func (s *State) browserAppearanceDrawer(viewportWidth float32) {
	b := &s.Browser
	open := ui.NewSignal(b.AppearanceDrawerOpen)
	ui.Watch(s.drawerOpen, func(next, _ bool) { open.Set(next) })
	value := memoAppearanceSettings(s.liveSettings)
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
		Title: settingsLabel("shellAppearanceSettings"),
		Description: func() string {
			summary := appearance.ContextSummary(value.Get())
			if s.PreviewVersion == "" {
				return summary
			}
			ver := strings.Replace(s.PreviewVersion, "build-", "build ", 1)
			if summary == "" {
				return ver
			}
			return summary + " · " + ver
		},
		Side:      surface.DrawerRight,
		Scrim:     surface.DrawerScrimSubtle,
		Width:     appearanceDrawerWidth,
		Configure: func(panel ui.Element) { panel.Key("browser-appearance-drawer") },
		OnDismiss: func() {
			b.AppearanceDrawerOpen = false
			s.drawerChanged()
		},
	}, func() {
		opts := s.appearanceSettingsOptions(true, true)
		appearance.SettingsPanel(&s.drawerAppearanceSettings, value, opts).Key("drawer-appearance-panel").
			Disabled(inverted(open)).
			Style(style.MaxWidth(panelWidth))
	}, func() {
		btn := button.Button(settingsLabel("shellAppearanceRestoreDefaults"), button.Options{
			Icon: icons.RotateCcw,
			Style: button.Style{
				Variant: button.Quiet, Size: button.Small,
			},
		}).Disabled(func() bool { return !open.Get() || appearance.TotalModifiedCount(value.Get()) == 0 }).Key("drawer-restore-defaults")
		settingsAction(btn, s.resetAllAppearanceSettings)
	}, b.AppearanceDrawerScroll)
}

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
				Code: compiledExample("Settings-03"),
			}
		},
		customRender: func(s *State, size demoSize) {
			s.renderAppearanceSettingsPage(size.ContentWidth)
		},
	}
}
