package gallery

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) openBrowserPalette() {
	if s.Browser.OriginalSizeOpen || s.CommandPalettes.Form.isOpen() || s.CommandPalettes.Module.isOpen() || s.CommandPalettes.Preview.isOpen() {
		return
	}
	s.Browser.init()
	s.Browser.Palette.Query.Set("")
	s.Browser.Palette.Open.Set(true)
}

func browserPaletteShortcutLabel(locale string) string {
	if runtime.GOOS == "darwin" {
		return galleryText(locale, "shellPaletteShort")
	}
	return "Ctrl K"
}

func (s *State) browserPaletteButton() {
	button.Button(func() string { return browserPaletteShortcutLabel(s.currentLocale()) }, button.Options{
		Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
	}).Key("browser-palette-trigger").Tooltip(browserLabel("shellPaletteHint")).OnClick(s.openBrowserPalette)
}

// browserPalette mounts the global Command Palette lazily. When closed, zero
// items are built and zero overlay elements are mounted.
func (s *State) browserPalette() {
	b := &s.Browser
	registerGalleryModShortcut(0, ui.KeyK, s.openBrowserPalette)
	ui.Watch(b.Palette.Open.Get, func(open, _ bool) { b.paletteMounted = open })

	commandpalette.Palette(&b.Palette, nil, commandpalette.Options{
		TitleFunc:       browserLabel("shellPaletteTitle"),
		PlaceholderFunc: browserLabel("shellPalettePlaceholder"),
		ItemsFunc: func() []commandpalette.Item {
			locale := s.currentLocale()
			appearance := s.window.appearance.Get()
			mode := uitheme.ModeOf(appearance.Theme)
			if b.paletteItems == nil || b.paletteLocale != locale || b.paletteMode != mode || b.paletteHighContrast != s.HighContrast {
				b.paletteItems = s.buildBrowserPaletteItems(locale, mode)
				b.paletteLocale, b.paletteMode, b.paletteHighContrast = locale, mode, s.HighContrast
			}
			return b.paletteItems
		},
		OnChoose: s.runBrowserPaletteCommand,
		OnSearch: func(query string) { s.searchCatalog(strings.TrimSpace(query)) },
	}).Key("browser-command-palette")
}

func (s *State) buildBrowserPaletteItems(locale string, mode uitheme.AppearanceMode) []commandpalette.Item {
	actionsGroup := galleryText(locale, "shellPaletteActions")
	activeMark := galleryText(locale, "shellPaletteActive")
	items := make([]commandpalette.Item, 0, 8+len(catalogEntries))
	mark := func(on bool) string {
		if on {
			return activeMark
		}
		return ""
	}
	items = append(items,
		commandpalette.Item{
			ID:       "action:catalog",
			Label:    galleryText(locale, "shellAll"),
			Group:    actionsGroup,
			Icon:     icons.LayoutGrid(),
			Keywords: "home catalog overview all components 目录 全部",
		},
		commandpalette.Item{
			ID:       "action:workbench",
			Label:    galleryText(locale, "shellPaletteWorkbench"),
			Group:    actionsGroup,
			Icon:     icons.Layers(),
			Keywords: "workbench ade showcase fullscreen ide 工作台 全屏 示例",
		},
		commandpalette.Item{
			ID:       "action:mode:black",
			Label:    galleryText(locale, "shellBlack"),
			Group:    actionsGroup,
			Icon:     icons.Eclipse(),
			Meta:     mark(mode == uitheme.AppearanceBlack),
			Keywords: "oled pure black dark theme appearance 纯黑 外观 主题",
		},
		commandpalette.Item{
			ID:       "action:mode:dark",
			Label:    galleryText(locale, "shellDark"),
			Group:    actionsGroup,
			Icon:     icons.Moon(),
			Meta:     mark(mode == uitheme.AppearanceDark),
			Keywords: "dark theme appearance 深色 外观 主题",
		},
		commandpalette.Item{
			ID:       "action:mode:light",
			Label:    galleryText(locale, "shellLight"),
			Group:    actionsGroup,
			Icon:     icons.Sun(),
			Meta:     mark(mode == uitheme.AppearanceLight),
			Keywords: "light theme appearance 浅色 外观 主题",
		},
		commandpalette.Item{
			ID:       "action:high-contrast",
			Label:    foundationCopy(locale, "HighContrast"),
			Group:    actionsGroup,
			Icon:     icons.Sparkles(),
			Meta:     mark(s.HighContrast),
			Keywords: "contrast wcag a11y 高对比度 对比度",
		},
	)
	if s.setLocale != nil {
		items = append(items, commandpalette.Item{
			ID:       "action:toggle-locale",
			Label:    galleryText(locale, "shellPaletteSwitchLanguage"),
			Group:    actionsGroup,
			Icon:     icons.Languages(),
			Keywords: "language locale chinese english 语言 中文 英文",
		})
	}
	for _, entry := range catalogEntries {
		items = append(items, commandpalette.Item{
			ID:       "form:" + entry.Code,
			Label:    displayName(locale, entry),
			Group:    navigationText(locale, navigationGroup(entry)),
			Detail:   catalogText(locale, entry, "purpose"),
			Meta:     entry.Code,
			Keywords: entry.ID + " " + entry.EnglishName + " " + entry.NavigationModule,
		})
	}
	return items
}

func (s *State) runBrowserPaletteCommand(id string) {
	switch id {
	case "action:catalog":
		s.browserNavigate(-1, "~")
	case "action:workbench":
		s.openWorkbenchShowcase()
	case "action:mode:light":
		s.selectAppearance(uitheme.AppearanceLight)
	case "action:mode:dark":
		s.selectAppearance(uitheme.AppearanceDark)
	case "action:mode:black":
		s.selectAppearance(uitheme.AppearanceBlack)
	case "action:high-contrast":
		s.setHighContrast(!s.HighContrast)
	case "action:toggle-locale":
		if s.setLocale != nil {
			if strings.HasPrefix(s.locale, "en") {
				s.setLocale("zh-Hans")
			} else {
				s.setLocale("en")
			}
		}
	default:
		if code, ok := strings.CutPrefix(id, "form:"); ok {
			if entry, found := LookupCatalogCode(code); found {
				s.browserNavigateReference(entry)
			}
		}
	}
}
