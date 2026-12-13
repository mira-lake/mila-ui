package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) renderC1Pane(locale string) {
	s.c1.init()
	tokens, reduced, size := theme.TokensOf(), motion.Reduced(false), ui.Current().Size()
	hasSession := ui.NewMemo(func() bool {
		s.observeWorkspace()
		return s.activeSurface() == wbSurfaceSession
	})
	selected := ui.NewMemo(func() uint8 {
		s.observeWorkspace()
		return uint8(s.c1Panel)
	})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Background(func() style.Color { return tokens.Get().Surface.Canvas })).
		Label(wbText(locale, "右侧面板", "Tool Panel")).Children(func() {
		ui.DynamicOn(hasSession.Get, func(active bool) {
			s.renderPanelHeader(locale, active, selected, reduced)
		})
		ui.Column().Key("wb-c1-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			ui.Show(hasSession, func() {
				ui.DynamicOn(selected.Get, func(uint8) {
					s.renderC1Body(locale, s.c1EffectiveWidth(size.Peek().Width), reduced.Peek())
				})
			}, func() {
				ui.Box().Key("wb-c1-empty").Style(style.Width(style.Fill), style.Height(style.Fill))
			})
		})
	})
}

func (s *State) renderPanelHeader(locale string, active bool, selected ui.Reader[uint8], reduced ui.Reader[bool]) {
	opts := threadpanel.PanelHeaderOptions{
		ReduceMotion:  reduced.Peek(),
		CollapseKey:   "wb-c1-collapse",
		CollapseLabel: wbText(locale, "收起右侧面板", "Collapse tool panel"),
		OnCollapse:    func() { s.setToolClosed(true) },
	}
	var tabs []threadpanel.PanelTab
	if active {
		order := s.c1.panelOrder
		if len(order) == 0 {
			order = defaultC1PanelOrder()
		}
		tabs = make([]threadpanel.PanelTab, 0, len(order))
		panels := make(map[string]c1Panel, len(order))
		for _, panel := range order {
			key, label, icon := c1PanelMeta(panel, locale)
			panels[key] = panel
			tabs = append(tabs, threadpanel.PanelTab{ID: key, Key: key, Label: label, Icon: icon})
		}
		opts.OnSelect = func(id string) {
			if panel, ok := panels[id]; ok && panel != s.c1Panel && s.activeSurface() == wbSurfaceSession {
				s.c1Panel = panel
				s.workspaceChanged()
			}
		}
	}
	opts.ActiveFunc = func() string {
		if !active {
			return ""
		}
		key, _, _ := c1PanelMeta(c1Panel(selected.Get()), locale)
		return key
	}
	threadpanel.PanelHeader("", tabs, opts).Key("wb-c1-header")
}
