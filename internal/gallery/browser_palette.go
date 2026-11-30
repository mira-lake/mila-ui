package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

const (
	browserPhonePreviewWidth      float32 = 390
	browserPhonePreviewBorder     float32 = 1
	browserPhonePreviewBodyPad    float32 = 16
	browserPhonePreviewInnerWidth float32 = browserPhonePreviewWidth - 2*browserPhonePreviewBorder - 2*browserPhonePreviewBodyPad
	browserPhonePreviewMinWidth   float32 = 600
	browserPhonePreviewDimension          = "390 DIP"
)

func (s *State) phonePreviewActive(width float32) bool {
	return s.Browser.PhonePreview && !s.Browser.ModuleStageOnly && width >= browserPhonePreviewMinWidth
}

func (s *State) openBrowserPalette() {
	if s.CommandPalettes.Form.Palette.Open {
		return
	}
	s.Browser.Palette.Query = ""
	s.Browser.Palette.Open = true
}

func (s *State) browserPaletteButton(c *ui.Context) {
	c.Key("browser-palette-trigger")
	button.Button(c, galleryText(c.Locale(), "shellPaletteShort"), button.Options{
		Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
	}).Tooltip(galleryText(c.Locale(), "shellPaletteHint")).OnClick(s.openBrowserPalette)
}

func (s *State) browserPhonePreviewToggle(c *ui.Context) {
	c.Key("browser-phone-preview")
	button.ToggleButton(c, &s.Browser.PhonePreview, galleryText(c.Locale(), "shellPhonePreview"), button.Options{
		Icon:  icons.MonitorSmartphone(),
		Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
	}).Tooltip(galleryText(c.Locale(), "shellPhonePreviewHint"))
}

// browserPalette mounts the global Command Palette lazily. When closed, zero
// items are built and zero overlay elements are mounted.
func (s *State) browserPalette(c *ui.Context) {
	b := &s.Browser
	if b.paletteOpenFn == nil {
		b.paletteOpenFn = s.openBrowserPalette
	}
	// Register window fallback; element-scoped shortcuts inside CommandPalette-01 take precedence when focused.
	c.OnWindowShortcut(ui.Cmd, ui.KeyK, b.paletteOpenFn)
	c.OnWindowShortcut(ui.Ctrl, ui.KeyK, b.paletteOpenFn)
	if !b.Palette.Open {
		if b.paletteMounted {
			b.paletteMounted = false
			c.Key("browser-command-palette")
			commandpalette.Palette(c, &b.Palette, nil, commandpalette.Options{})
		}
		return
	}
	b.paletteMounted = true
	locale := c.Locale()
	mode := uitheme.ModeOf(c.Theme())
	if b.paletteItems == nil || b.paletteLocale != locale || b.paletteMode != mode ||
		b.paletteHighContrast != s.HighContrast || b.palettePhonePreview != b.PhonePreview {
		b.paletteItems = s.buildBrowserPaletteItems(locale, mode)
		b.paletteLocale = locale
		b.paletteMode = mode
		b.paletteHighContrast = s.HighContrast
		b.palettePhonePreview = b.PhonePreview
	}
	c.Key("browser-command-palette")
	commandpalette.Palette(c, &b.Palette, b.paletteItems, commandpalette.Options{
		Appearance:  s.Appearance,
		Title:       galleryText(locale, "shellPaletteTitle"),
		Placeholder: galleryText(locale, "shellPalettePlaceholder"),
		OnChoose: func(id string) {
			s.runBrowserPaletteCommand(id)
		},
		OnSearch: func(query string) {
			s.leaveCurrentView()
			s.Query = strings.TrimSpace(query)
			s.Mode = "catalog"
			s.Browser.CatalogScroll.Y = 0
			s.Browser.CatalogActiveTarget = ""
			s.browserRemember(true)
		},
	})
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
		commandpalette.Item{
			ID:       "action:phone-preview",
			Label:    galleryText(locale, "shellPhonePreview"),
			Group:    actionsGroup,
			Icon:     icons.MonitorSmartphone(),
			Meta:     mark(s.Browser.PhonePreview),
			Keywords: "mobile phone 390 narrow viewport 手机 窄屏 预览",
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
	case "action:mode:light":
		s.selectAppearance(uitheme.AppearanceLight)
	case "action:mode:dark":
		s.selectAppearance(uitheme.AppearanceDark)
	case "action:mode:black":
		s.selectAppearance(uitheme.AppearanceBlack)
	case "action:high-contrast":
		s.setHighContrast(!s.HighContrast)
	case "action:phone-preview":
		s.Browser.PhonePreview = !s.Browser.PhonePreview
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
