package workbench

import (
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

func (st *wbSettingsState) keybindingRecording() bool {
	if st.kbState.AddRecorder.Recording() {
		return true
	}
	for _, it := range st.kbItems {
		if rec := st.kbState.Recorder(it.ID); rec != nil && rec.Recording() {
			return true
		}
	}
	return false
}

func (s *State) registerWorkbenchShortcuts(c *ui.Context, locale string, windowW float32) {
	s.settings.ensureKeybindingsSeeded(locale)
	inSettings := s.activeRailID == railIDSettings
	if inSettings && s.settings.activePage == settingsPageKeybindings && s.settings.keybindingRecording() {
		// Yield window shortcuts while a keybinding recorder is actively capturing keys.
		return
	}
	for _, it := range s.settings.kbItems {
		if it.Chord.IsZero() {
			continue
		}
		if !workbenchScopeActive(it.Scope, inSettings) {
			continue
		}
		fn := s.workbenchCommandHandler(it.ID, locale, windowW)
		if fn == nil {
			continue
		}
		registerShortcutChord(c, it.Chord, fn)
	}
}

func workbenchScopeActive(scope string, inSettings bool) bool {
	switch scope {
	case "", "global":
		return true
	case "workspace":
		return !inSettings
	case "settings":
		return inSettings
	default:
		return false
	}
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

func registerShortcutChord(c *ui.Context, chord shortcut.Chord, fn func()) {
	norm := chord.Normalized()
	if norm.IsZero() {
		return
	}
	c.OnWindowShortcut(norm.Modifiers, norm.Key, fn)
	// Preserve Ctrl/Cmd fallback parity for primary-modifier chords.
	if ui.Ctrl != ui.Cmd {
		if norm.Modifiers&ui.Cmd != 0 && norm.Modifiers&ui.Ctrl == 0 {
			c.OnWindowShortcut((norm.Modifiers&^ui.Cmd)|ui.Ctrl, norm.Key, fn)
		} else if norm.Modifiers&ui.Ctrl != 0 && norm.Modifiers&ui.Cmd == 0 {
			c.OnWindowShortcut((norm.Modifiers&^ui.Ctrl)|ui.Cmd, norm.Key, fn)
		}
	}
}

func (st *wbSettingsState) ensureKeybindingsSeeded(locale string) {
	if len(st.kbItems) == 0 {
		st.kbItems = defaultWorkbenchKeybindings(locale)
		st.kbLocale = locale
		return
	}
	if st.kbLocale != locale {
		fresh := defaultWorkbenchKeybindings(locale)
		byID := make(map[string]string, len(fresh))
		for _, it := range fresh {
			byID[it.ID] = it.Title
		}
		for i := range st.kbItems {
			if title, ok := byID[st.kbItems[i].ID]; ok {
				st.kbItems[i].Title = title
			}
		}
		st.kbLocale = locale
	}
}

func (s *State) renderSettingsKeybindingsPage(c *ui.Context, locale string, availW float32, reduced bool) {
	s.settings.ensureKeybindingsSeeded(locale)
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
		Items: s.settings.kbItems,
	}

	// Centered reading table layout inside B; single outer scroll.
	ui.Scroll(c.Key("settings-page-keybindings")).Fill().MinWidth(0).MinHeight(0).
		TrackScroll(&s.settings.keybindingsScroll).Children(func() {
		ui.Column(c.Key("wb-kb-center")).FillWidth().MinWidth(0).AlignItems(ui.Center).
			Padding(24, 32, 36, 32).Children(func() {
			ui.Column(c.Key("wb-kb-col")).FillWidth().MaxWidth(920).MinWidth(0).Children(func() {
				c.Key("wb-keybindings-panel")
				keybindings.Panel(c, &s.settings.kbState, data, keybindings.Options{
					Heading:       wbText(locale, "快捷键", "Keybindings"),
					MaxListHeight: -1,
					NarrowWidth:   max(0, availW-64),
					ReduceMotion:  reduced,
					OnChordChange: func(id string, detail shortcut.ChangeDetail) {
						for i := range s.settings.kbItems {
							if s.settings.kbItems[i].ID == id {
								s.settings.kbItems[i].Chord = detail.Current
								break
							}
						}
					},
					OnScopeChange: func(id, scope string) {
						for i := range s.settings.kbItems {
							if s.settings.kbItems[i].ID == id {
								s.settings.kbItems[i].Scope = scope
								break
							}
						}
					},
					OnResetAll: func() {
						for i := range s.settings.kbItems {
							s.settings.kbItems[i].Chord = s.settings.kbItems[i].Default
							s.settings.kbItems[i].Scope = s.settings.kbItems[i].DefaultScope
						}
					},
				})
			})
		})
	})
}
