package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) renderExpandToolButton(locale string, reduced bool) {
	ui.Show(func() bool {
		s.observeWorkspace()
		return s.layoutPrefs.ToolClosed
	}, func() {
		label := wbText(locale, "展开右侧面板", "Expand tool panel")
		button.IconButton(label, icons.PanelRight(), button.Style{
			Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced,
		}).Key("wb-open-tool").Tooltip(label).OnClick(func() {
			s.setToolClosed(false)
		})
	})
}

func (s *State) renderRestoreEnvFooterButton(locale string, reduced bool) {
	ui.Show(func() bool {
		s.observeWorkspace()
		return s.hideSessionEnvFooter
	}, func() {
		threadpanel.SessionEnvRestoreButton(threadpanel.SessionEnvRestoreOptions{
			Label:        wbText(locale, "显示底部环境条", "Show environment bar"),
			ReduceMotion: reduced,
			OnRestore: func() {
				s.hideSessionEnvFooter = false
				s.workspaceChanged()
			},
		}).Key("wb-show-env-footer")
	})
}

func (s *State) renderSidebarToggleButton(locale string, size button.Size, reduced bool) {
	settings := s.activeRailID == railIDSettings
	key := "wb-rail-toggle-nav"
	if settings {
		key = "wb-rail-toggle-settings-nav"
	}
	label := ui.NewMemo(func() string {
		s.observeWorkspace()
		if settings {
			if s.settings.navCollapsed {
				return wbText(locale, "展开设置导航", "Expand settings navigation")
			}
			return wbText(locale, "收起设置导航", "Collapse settings navigation")
		}
		if s.layoutPrefs.NavigationClosed {
			return wbText(locale, "展开侧边栏", "Expand sidebar")
		}
		return wbText(locale, "收起侧边栏", "Collapse sidebar")
	})
	button.IconButton(label, icons.PanelLeft(), button.Style{
		Variant: button.Quiet, Size: size, ReduceMotion: reduced,
	}).Key(key).Tooltip(label).OnClick(func() {
		if settings {
			s.settings.navCollapsed = !s.settings.navCollapsed
			s.workspaceChanged()
		} else {
			s.setNavClosed(!s.layoutPrefs.NavigationClosed)
		}
	})
}

func (s *State) renderTitleBar(locale string, chrome ChromeStyle, host Host) {
	var controls *split.WindowControlsOptions
	if chrome == ChromeWindows {
		controls = &split.WindowControlsOptions{
			OnMinimize:       host.OnMinimize,
			OnToggleMaximize: host.OnToggleMaximize,
			OnClose:          host.OnExit,
		}
		if host.OnToggleMaximize != nil {
			controls.MaximizedFunc = host.IsMaximized
		}
	}
	tokens, reduced := theme.TokensOf(), motion.Reduced(false)
	split.TitleBar(split.TitleBarOptions{
		Chrome:         chrome,
		Height:         shellTitleBarHeight,
		RailWidth:      shellRailWidth,
		BackgroundFunc: func() style.Color { return split.ChromeSurface(*tokens.Get()) },
		WindowControls: controls,
		Leading:        func() { s.renderSidebarToggleButton(locale, button.Compact, reduced.Peek()) },
	}).Key("wb-titlebar")
}
