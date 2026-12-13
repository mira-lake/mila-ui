package workbench

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func defaultWorkbenchKeybindings(locale string) []keybindings.Item {
	mod := shortcut.PrimaryModifier(shortcut.PlatformAuto)
	return []keybindings.Item{
		{
			ID: "wb.toggle_sidebar", Group: "shell",
			Title:        wbText(locale, "展开 / 收起左侧栏", "Toggle left sidebar"),
			DefaultScope: "global", Scope: "global",
			Default:     shortcut.NewChord(mod, ui.KeyB),
			Chord:       shortcut.NewChord(mod, ui.KeyB),
			SearchTerms: []string{"sidebar", "navigation", "panel", "侧边栏"},
		},
		{
			ID: "wb.toggle_tool", Group: "shell",
			Title:        wbText(locale, "展开 / 收起右侧面板", "Toggle right tool panel"),
			DefaultScope: "global", Scope: "global",
			Default:     shortcut.NewChord(mod, ui.KeyJ),
			Chord:       shortcut.NewChord(mod, ui.KeyJ),
			SearchTerms: []string{"tool", "inspector", "changes", "files", "右侧面板"},
		},
		{
			ID: "wb.command_palette", Group: "shell",
			Title:        wbText(locale, "打开命令面板", "Open command palette"),
			DefaultScope: "global", Scope: "global",
			Default:     shortcut.NewChord(mod, ui.KeyK),
			Chord:       shortcut.NewChord(mod, ui.KeyK),
			SearchTerms: []string{"palette", "search", "quick open", "命令面板"},
		},
		{
			ID: "wb.open_settings", Group: "shell",
			Title:        wbText(locale, "打开设置中心", "Open Settings"),
			DefaultScope: "global", Scope: "global",
			Default:     shortcut.NewChord(mod, ui.KeyComma),
			Chord:       shortcut.NewChord(mod, ui.KeyComma),
			SearchTerms: []string{"settings", "preferences", "设置"},
		},
		{
			ID: "wb.new_session", Group: "navigation",
			Title:        wbText(locale, "新建会话", "New session"),
			DefaultScope: "global", Scope: "global",
			Default:     shortcut.NewChord(mod, ui.KeyN),
			Chord:       shortcut.NewChord(mod, ui.KeyN),
			SearchTerms: []string{"new", "session", "chat", "新会话"},
		},
		{
			ID: "wb.open_projects", Group: "navigation",
			Title:        wbText(locale, "打开项目管理", "Open project management"),
			DefaultScope: "workspace", Scope: "workspace",
			Default:     shortcut.NewChord(mod|ui.Shift, ui.KeyP),
			Chord:       shortcut.NewChord(mod|ui.Shift, ui.KeyP),
			SearchTerms: []string{"projects", "workspace", "repositories", "项目管理"},
		},
		{
			ID: "wb.open_archived", Group: "navigation",
			Title:        wbText(locale, "查看已归档会话", "Open archived sessions"),
			DefaultScope: "workspace", Scope: "workspace",
			Default:     shortcut.NewChord(mod|ui.Shift, ui.KeyH),
			Chord:       shortcut.NewChord(mod|ui.Shift, ui.KeyH),
			SearchTerms: []string{"archived", "history", "已归档"},
		},
	}
}

func (s *State) registerWorkbenchShortcuts(locale string, windowW float32) {
	s.settings.ensureKeybindingsSeeded(locale)
	size := ui.Current().Size()
	items := func() []keybindings.Item { return *s.settings.kbItems.Get() }
	bindWorkbenchShortcuts(&s.settings.kbState, items, func() shortcutScope {
		s.observeWorkspace()
		inSettings := s.activeRailID == railIDSettings
		return shortcutScope{settings: inSettings, editing: inSettings && s.settings.activePage == settingsPageKeybindings}
	}, func(id string) {
		if s.closed {
			return
		}
		width := size.Peek().Width
		if width <= 0 {
			width = windowW
		}
		if run := s.workbenchCommandHandler(id, locale, width); run != nil {
			run()
			s.workspaceChanged()
		}
	})
}

func (s *State) workbenchCommandHandler(id, locale string, windowW float32) func() {
	switch id {
	case "wb.toggle_sidebar":
		return func() {
			if s.activeRailID == railIDSettings {
				s.settings.navCollapsed = !s.settings.navCollapsed
				return
			}
			s.setNavClosed(!s.layoutPrefs.NavigationClosed)
		}
	case "wb.toggle_tool":
		return func() {
			if s.activeRailID == railIDSettings {
				if s.settingsCanMountStagePane(windowW) {
					s.settings.stageClosed = !s.settings.stageClosed
				}
				return
			}
			s.setToolClosed(!s.layoutPrefs.ToolClosed)
		}
	case "wb.command_palette":
		return func() {
			s.openCommandPalette()
		}
	case "wb.open_settings":
		return func() {
			s.openSettings()
		}
	case "wb.new_session":
		return func() {
			s.activeRailID = railIDWorkspace
			s.settings.dismissTransient()
			s.setNavClosed(false)
			s.openNewSession(locale, "", "")
		}
	case "wb.open_projects":
		return func() {
			s.activeRailID = railIDWorkspace
			s.settings.dismissTransient()
			s.openProjectsManager(locale)
		}
	case "wb.open_archived":
		return func() {
			s.activeRailID = railIDWorkspace
			s.settings.dismissTransient()
			s.leaveProjectsManager()
			s.closeNewSession()
			s.showArchived = true
		}
	default:
		return nil
	}
}

func (st *wbSettingsState) ensureKeybindingsSeeded(locale string) {
	if st.kbItems == nil {
		st.kbItems = ui.NewSignal(new(defaultWorkbenchKeybindings(locale)))
	}
}

func (s *State) editKeybindings(edit func(*keybindings.Item)) {
	items := slices.Clone(*s.settings.kbItems.Peek())
	for i := range items {
		edit(&items[i])
	}
	s.settings.kbItems.Set(new(items))
	s.workspaceChanged()
}

func (s *State) renderSettingsKeybindingsPage(locale string, availW float32, reduced bool) {
	s.settings.ensureKeybindingsSeeded(locale)
	titles := make(map[string]string)
	for _, item := range defaultWorkbenchKeybindings(locale) {
		titles[item.ID] = item.Title
	}
	data := keybindings.Data{
		Groups: []keybindings.Group{
			{ID: "shell", Title: wbText(locale, "工作台壳层", "Workbench Shell"), SearchTerms: []string{"shell", "panel", "sidebar"}},
			{ID: "navigation", Title: wbText(locale, "导航与会话", "Navigation & Sessions"), SearchTerms: []string{"nav", "session", "projects", "archived"}},
		},
		Scopes: []keybindings.ScopeOption{
			{ID: "global", Label: wbText(locale, "全局", "Global"), Description: wbText(locale, "在工作台任意位置生效", "Active anywhere in the workbench")},
			{ID: "workspace", Label: wbText(locale, "主工作台", "Workspace"), Description: wbText(locale, "仅在主会话工作台激活时生效", "Active while viewing the workspace")},
			{ID: "settings", Label: wbText(locale, "设置中心", "Settings"), Description: wbText(locale, "仅在设置中心页面生效", "Active while viewing Settings")},
		},
	}

	// Centered reading table layout inside B; single outer scroll.
	ui.ScrollView().Key("settings-page-keybindings").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		TrackScroll(s.settings.keybindingsScroll).Children(func() {
		ui.Column().Key("wb-kb-center").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(24, 32, 36, 32)).Children(func() {
			col := ui.Column().Key("wb-kb-col").Style(style.Width(style.Fill), style.MaxWidth(920), style.MinWidth(0))
			size := col.Size()
			col.Children(func() {
				keybindings.Panel(&s.settings.kbState, func() keybindings.Data {
					localized := data
					localized.Items = slices.Clone(*s.settings.kbItems.Get())
					for i, item := range localized.Items {
						if title, ok := titles[item.ID]; ok {
							localized.Items[i].Title = title
						}
					}
					return localized
				}, keybindings.Options{
					Heading:       wbText(locale, "快捷键", "Keybindings"),
					MaxListHeight: -1,
					NarrowWidthFunc: func() float32 {
						if w := size.Get().Width; w > 0 {
							return w
						}
						return max(0, availW-64)
					},
					ReduceMotion: reduced,
					OnChordChange: func(id string, detail shortcut.ChangeDetail) {
						s.editKeybindings(func(item *keybindings.Item) {
							if item.ID == id {
								item.Chord = detail.Current
							}
						})
					},
					OnScopeChange: func(id, scope string) {
						s.editKeybindings(func(item *keybindings.Item) {
							if item.ID == id {
								item.Scope = scope
							}
						})
					},
					OnResetAll: func() {
						s.editKeybindings(func(item *keybindings.Item) {
							item.Chord, item.Scope = item.Default, item.DefaultScope
						})
					},
				}).Key("wb-keybindings-panel")
			})
		})
	})
}
