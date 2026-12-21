package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// View mounts the fullscreen workbench in the current window.
func (s *State) View(host Host) {
	if s == nil || s.closed {
		return
	}
	c := ui.Current()
	if s.workspaceRevision == nil {
		s.workspaceRevision = ui.NewSignal(uint64(0))
		s.projectMgr.observeWorkspace = s.observeWorkspace
		s.projectMgr.workspaceChanged = s.workspaceChanged
	}
	s.panePrefs = ui.NewSignal(s.layoutPrefs)
	notification.Viewport(&s.nav.notices, notification.NotificationViewportOptions{Placement: notification.BottomEnd})
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill),
		style.MinWidth(0), style.MinHeight(0),
		style.Background(func() style.Color { return tokens.Get().Surface.Canvas })).Children(func() {
		ui.DynamicOn(c.Locale, func(locale string) {
			s.nav.init(locale)
			s.ensureProjectsInit(locale)
			s.ensureQuotaPools(locale)
			if id := s.pendingExample; id != "" {
				s.pendingExample = ""
				s.selectExampleSession(id)
			}
			ui.Watch(s.workspaceRevision.Get, func(_, _ uint64) { s.updateWorkspace() })
			s.watchReplyDeadlines(locale)
			s.mountShell(locale, host)
			s.renderCommandPalette(locale)
			s.projectDialogs(locale)
		})
	})
}

func (s *State) mountShell(locale string, host Host) {
	size := ui.Current().Size()
	chrome := resolveChromeStyle(host.Chrome)
	ui.DynamicOn(s.inSettings, func(settings bool) {
		s.registerWorkbenchShortcuts(locale, size.Peek().Width)
		opts := split.ShellLayoutOptions{
			TitleBarHeight: shellTitleBarHeight, RailWidth: shellRailWidth,
			DragCollapse: func() bool {
				s.observeWorkspace()
				return s.dragCollapse
			},
		}
		slots := split.ShellLayoutSlots{
			NavigationRail: func() {
				s.renderNavRail(locale, chrome)
			},
		}
		if chrome != ChromeWeb {
			slots.TitleBar = func() { s.renderTitleBar(locale, chrome, host) }
		}
		key := "workbench-shell"
		if settings {
			key = "workbench-settings-shell"
			s.settingsLayout(locale, host, &opts, &slots)
		} else {
			s.workspaceLayout(locale, host, &opts, &slots)
		}
		split.ShellLayout(opts, slots).Key(key).Style(style.Grow(1), style.MinHeight(0))
	})
}

func (s *State) workspaceLayout(locale string, host Host, o *split.ShellLayoutOptions, slots *split.ShellLayoutSlots) {
	o.Prefs, o.OnPrefsChange = s.panePrefs, s.commitLayout
	o.CardsTopInset = shellHeaderHeight + 16
	o.NavigationReset, o.ToolReset = shellNavDefaultWidth, shellToolDefaultWidth
	o.NavigationMin, o.NavigationMax = shellNavMinWidth, shellNavMaxWidth
	o.NavigationMaxRatio, o.ToolMin = shellNavMaxRatio, shellToolMinWidth
	o.ConversationMin = shellConversationMin
	o.CardsClosed = prop.True
	slots.Navigation = func() {
		s.renderNavSidebar(locale, host)
	}
	slots.Conversation = func() {
		ui.DynamicOn(func() wbWorkspaceSurface {
			s.observeWorkspace()
			return s.activeSurface()
		}, func(wbWorkspaceSurface) {
			s.renderB1Workspace(locale)
		})
	}
	slots.Tool = func() {
		s.renderC1Pane(locale)
	}
}

func (s *State) settingsLayout(locale string, host Host, o *split.ShellLayoutOptions, slots *split.ShellLayoutSlots) {
	s.settings.ensureInit(locale)
	size := ui.Current().Size()
	canMount := func() bool { return s.settingsCanMountStagePane(size.Get().Width) }
	o.NavigationWidth, o.ToolWidth = s.settings.navWidth, s.settings.stageWidth
	o.NavigationReset, o.ToolReset = settingsNavWidth, settingsStageDefaultWidth
	o.NavigationMin, o.NavigationMax = settingsNavMinWidth, settingsNavMaxWidth
	o.NavigationMaxRatio = 0.28
	o.ToolMin, o.ToolMax, o.ToolMaxRatio = settingsStageMinWidth, settingsStageMaxWidth, 0.48
	o.ConversationMin = 440
	o.NavigationClosed = func() bool {
		s.observeWorkspace()
		return s.settings.navCollapsed
	}
	o.ToolClosed = func() bool {
		s.observeWorkspace()
		return !canMount() || s.settings.stageClosed
	}
	o.OnNavigationCollapse = func() {
		s.settings.navCollapsed = true
		s.workspaceChanged()
	}
	o.OnToolCollapse = func() {
		if s.settingsCanMountStagePane(size.Peek().Width) {
			s.settings.stageClosed = true
			s.workspaceChanged()
		}
	}
	o.CardsClosed = prop.True
	slots.Navigation = func() {
		s.renderSettingsNavSidebar(locale)
	}
	slots.Conversation = func() {
		w := size.Peek().Width
		s.renderSettingsCenterCanvas(locale, w, s.settingsCanMountStagePane(w), host)
	}
	slots.Tool = func() {
		ui.Show(func() bool { return !o.ToolClosed() }, func() {
			s.renderSettingsStagePane(locale, true, s.settingsActiveHasStageContent())
		})
	}
}

func (s *State) projectDialogs(locale string) {
	ui.Watch(func() bool {
		s.projectMgr.observe()
		return s.projectMgr.DialogOpen
	}, func(open, _ bool) {
		if !open {
			s.newSession.selectCreatedProject = false
		}
	})
	ui.Show(func() bool {
		s.projectMgr.observe()
		s.observeWorkspace()
		return s.showProjects && s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != ""
	}, func() {
		renderProjectRelinkDialog(&s.projectMgr, &s.projectRecords, s.nodes, locale, func(rec projectRecord) {
			s.syncSavedProject(locale, rec)
		})
	}, func() {
		renderProjectFormDialog(&s.projectMgr, &s.projectRecords, s.nodes, locale, func(rec projectRecord) {
			s.syncSavedProject(locale, rec)
		}, s.syncRemovedProject)
	})
}
