package gallery

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

const paletteScopeActions = "actions"

func (s *State) openBrowserPalette() {
	if s.Browser.OriginalSizeOpen || s.CommandPalettes.Form.isOpen() || s.CommandPalettes.Module.isOpen() || s.CommandPalettes.Preview.isOpen() || s.SearchResults.isOpen() {
		return
	}
	s.Browser.init()
	s.Browser.componentsMenu.Set(false)
	s.Browser.Palette.Query.Set("")
	s.Browser.Palette.Scope.Set("")
	s.Browser.Palette.Open.Set(true)
}

func browserPaletteShortcutLabel(locale string) string {
	if runtime.GOOS == "darwin" {
		return galleryText(locale, "shellPaletteShort")
	}
	return "Ctrl K"
}

// browserPalette mounts the global Command Palette lazily. When closed, zero
// items are built and zero overlay elements are mounted.
func (s *State) browserPalette() {
	b := &s.Browser
	registerGalleryModShortcut(0, ui.KeyK, s.openBrowserPalette)

	commandpalette.Palette(&b.Palette, func() []commandpalette.Item {
		locale := s.currentLocale()
		appearance := s.window.appearance.Get()
		mode := uitheme.ModeOf(appearance.Theme)
		route := *s.window.route.Get()
		query := b.Palette.Query.Get()
		scope := b.Palette.Scope.Get()
		if b.paletteItems == nil || b.paletteLocale != locale || b.paletteMode != mode ||
			b.paletteHighContrast != s.HighContrast || b.paletteRoute != route ||
			b.paletteQuery != query || b.paletteScope != scope {
			b.paletteItems = s.buildBrowserPaletteItems(locale, mode, route, query, scope)
			b.paletteLocale, b.paletteMode, b.paletteHighContrast = locale, mode, s.HighContrast
			b.paletteRoute = route
			b.paletteQuery, b.paletteScope = query, scope
		}
		return b.paletteItems
	}, commandpalette.Options{
		Title:        browserLabel("shellPaletteTitle"),
		Placeholder:  browserLabel("shellPalettePlaceholder"),
		HostFiltered: prop.True,
		Scopes: func() []commandpalette.Scope {
			locale := s.currentLocale()
			return []commandpalette.Scope{
				{ID: "", Label: galleryText(locale, "shellPaletteScopeAll")},
				{ID: "partition-core", Label: navigationText(locale, "基础界面")},
				{ID: "partition-engineering", Label: navigationText(locale, "专业与工程")},
				{ID: "partition-ai", Label: navigationText(locale, "AI 工作台")},
				{ID: paletteScopeActions, Label: galleryText(locale, "shellPaletteActions")},
			}
		},
		OnChoose: s.runBrowserPaletteCommand,
		OnSearch: func(query string) {
			category := paletteScopePartitionName(b.Palette.Scope.Peek())
			s.applyPaletteSearch(strings.TrimSpace(query), category)
		},
	}).Key("browser-command-palette")
}

func (s *State) applyPaletteSearch(query, category string) {
	s.leaveCurrentView()
	s.browserRemember(true)
	s.Mode = "catalog"
	s.Category = category
	s.Query = query
	b := &s.Browser
	b.CatalogScroll.ScrollTo(0, 0)
	b.CatalogActiveTarget = ""
	b.navRevealEpoch++
	s.publishBrowserRoute()
	s.browserRemember(false)
}

func paletteActionMatches(item commandpalette.Item, words []string) bool {
	if len(words) == 0 {
		return true
	}
	hay := strings.ToLower(item.Label + " " + item.Detail + " " + item.Meta + " " + item.Keywords)
	for _, w := range words {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func paletteScopePartitionName(scope string) string {
	for _, p := range catalogPartitions {
		if p.id == scope {
			return p.name
		}
	}
	return ""
}

func (s *State) buildBrowserPaletteItems(locale string, mode uitheme.AppearanceMode, route galleryRoute, query, scope string) []commandpalette.Item {
	actionsGroup := galleryText(locale, "shellPaletteActions")
	activeMark := galleryText(locale, "shellPaletteActive")
	trimmed := strings.TrimSpace(query)
	words := strings.Fields(strings.ToLower(trimmed))
	mark := func(on bool) string {
		if on {
			return activeMark
		}
		return ""
	}

	var matchedActions []commandpalette.Item
	if scope == "" || scope == paletteScopeActions {
		candidates := []commandpalette.Item{
			{
				ID:       "action:home",
				Label:    galleryText(locale, "shellNavOverview"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Home(),
				Meta:     mark(route.mode == "home"),
				Keywords: "home overview landing start 首页 概览",
			},
			{
				ID:       "action:catalog",
				Label:    galleryText(locale, "shellAll"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.LayoutGrid(),
				Meta:     mark(route.mode == "catalog"),
				Keywords: "catalog components directory all 组件 目录 全部",
			},
			{
				ID:       "action:foundations",
				Label:    galleryText(locale, "shellNavFoundations"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Palette(),
				Meta:     mark(browserIsDesignFoundations(route)),
				Keywords: "design foundations tokens colors typography scales 设计基础 色彩 字体 尺度",
			},
			{
				ID:       "action:ai",
				Label:    galleryText(locale, "shellNavForAI"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Bot(),
				Meta:     mark(route.mode == "ai"),
				Keywords: "ai mcp skill agent guide docs 指南 文档",
			},
			{
				ID:       "action:mode:black",
				Label:    galleryText(locale, "shellBlack"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Eclipse(),
				Meta:     mark(mode == uitheme.AppearanceBlack),
				Keywords: "oled pure black dark theme appearance 纯黑 外观 主题",
			},
			{
				ID:       "action:mode:dark",
				Label:    galleryText(locale, "shellDark"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Moon(),
				Meta:     mark(mode == uitheme.AppearanceDark),
				Keywords: "dark theme appearance 深色 外观 主题",
			},
			{
				ID:       "action:mode:light",
				Label:    galleryText(locale, "shellLight"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Sun(),
				Meta:     mark(mode == uitheme.AppearanceLight),
				Keywords: "light theme appearance 浅色 外观 主题",
			},
			{
				ID:       "action:high-contrast",
				Label:    foundationCopy(locale, "HighContrast"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Sparkles(),
				Meta:     mark(s.HighContrast),
				Keywords: "contrast wcag a11y 高对比度 对比度",
			},
		}
		if s.setLocale != nil {
			candidates = append(candidates, commandpalette.Item{
				ID:       "action:toggle-locale",
				Label:    galleryText(locale, "shellPaletteSwitchLanguage"),
				Group:    actionsGroup,
				Scope:    paletteScopeActions,
				Icon:     icons.Languages(),
				Keywords: "language locale chinese english 语言 中文 英文",
			})
		}
		for _, item := range candidates {
			if paletteActionMatches(item, words) {
				matchedActions = append(matchedActions, item)
			}
		}
	}

	var matchedForms []commandpalette.Item
	exactDirect := false
	if scope != paletteScopeActions {
		category := paletteScopePartitionName(scope)
		entries := browserMatches(trimmed, category)
		if trimmed != "" {
			if direct, ok := submittedCatalogEntry(trimmed); ok {
				exactDirect = true
				for i, e := range entries {
					if e.Code == direct.Code {
						if i > 0 {
							entries = cloneCatalogEntries(entries)
							copy(entries[1:i+1], entries[0:i])
							entries[0] = direct
						}
						break
					}
				}
			}
		}
		matchedForms = make([]commandpalette.Item, 0, len(entries)+1)
		if !exactDirect && trimmed != "" && scope == "" {
			if modKey, ok := lookupBrowserModule(trimmed); ok {
				exactDirect = true
				group, modName := splitBrowserModuleKey(modKey)
				partScope := ""
				if part, ok := catalogPartitionForGroup(group); ok {
					partScope = part.id
				}
				matchedForms = append(matchedForms, commandpalette.Item{
					ID:    "module:" + modKey,
					Label: navigationText(locale, modName),
					Group: galleryText(locale, "shellComponents"),
					Scope: partScope,
					Icon:  icons.LayoutGrid(),
				})
			}
		}
		for _, entry := range entries {
			group := navigationGroup(entry)
			partScope := ""
			if part, ok := catalogPartitionForGroup(group); ok {
				partScope = part.id
			}
			matchedForms = append(matchedForms, commandpalette.Item{
				ID:       "form:" + entry.Code,
				Label:    displayName(locale, entry),
				Group:    navigationText(locale, group),
				Scope:    partScope,
				Detail:   catalogText(locale, entry, "purpose"),
				Meta:     entry.Code,
				Keywords: entry.ID + " " + entry.EnglishName + " " + entry.NavigationModule,
			})
		}
	}

	items := make([]commandpalette.Item, 0, len(matchedActions)+len(matchedForms))
	// Exact code, pasted form link, or exact module leads ahead of actions so Enter jumps straight there.
	if exactDirect && len(matchedForms) > 0 {
		items = append(items, matchedForms...)
		items = append(items, matchedActions...)
	} else {
		items = append(items, matchedActions...)
		items = append(items, matchedForms...)
	}
	return items
}

func (s *State) runBrowserPaletteCommand(id string) {
	switch id {
	case "action:home":
		s.navigateHome()
	case "action:catalog":
		s.browserNavigate(-1, "~")
	case "action:foundations":
		s.browserNavigateModule(browserModuleKey("视觉与动效", "设计基础"))
	case "action:ai":
		s.navigateForAI()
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
		if key, ok := strings.CutPrefix(id, "module:"); ok {
			s.showAllVariants(key)
			return
		}
		if code, ok := strings.CutPrefix(id, "form:"); ok {
			if entry, found := LookupCatalogCode(code); found {
				s.Browser.focusDocumentPending = true
				s.browserNavigateReference(entry)
			}
		}
	}
}
