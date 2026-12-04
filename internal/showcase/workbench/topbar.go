package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

const topBarHeight float32 = 40

func (s *State) renderTopBar(c *ui.Context, host Host, locale string, width float32, reduced bool) {
	tok := theme.TokensOf(c)
	sess := s.activeSession()
	projectName := "atlas-engine"
	branchName := ""
	sessionTitle := ""
	if sess != nil {
		if p, _, ws := s.findWorkspaceSession(sess.ID); p != nil {
			projectName = p.Label
			if ws != nil {
				sessionTitle = ws.Title
			}
		}
		branchName = sess.Branch
	}

	barBg := tok.Surface.Canvas
	if tok.Mode == theme.AppearanceLight {
		barBg = tok.Surface.Subtle
	}
	c.Key("workbench-topbar")
	ui.Row(c).FillWidth().Height(topBarHeight).Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).
		AlignItems(ui.Center).Background(barBg).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
		if host.OnExit != nil {
			c.Key("wb-exit-gallery")
			button.Button(c, wbText(locale, "返回组件库", "Gallery"), button.Options{
				Icon:  icons.ArrowLeft(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
			}).Shrink(0).OnClick(host.OnExit)
			ui.Box(c).Width(1).Height(16).Background(tok.Border.Hairline).Shrink(0)
		}

		// Active project / branch / session breadcrumb.
		ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Shrink(1).Children(func() {
			ui.Text(c, projectName).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Shrink(0)
			if branchName != "" {
				ui.Row(c).Gap(4).Padding(2, 6).Radius(tok.Radius.Pill).
					Background(tok.Surface.Inset).Border(1, tok.Border.Hairline).
					AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Icon(c, icons.GitBranch()).Size(12, 12).TextColor(tok.Text.Tertiary)
					ui.Text(c, branchName).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						TextColor(tok.Text.Secondary).SingleLine()
				})
			}
			if sessionTitle != "" && width >= 1040 {
				ui.Text(c, "/").FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Shrink(0)
				ui.Text(c, sessionTitle).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
					SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
			}
		})

		ui.Box(c).Grow(1).MinWidth(8)

		// Action toolbar (command palette + pane toggles).
		navOpen := !s.navClosed
		toolOpen := !s.toolClosed
		cardsOpen := !s.cardsClosed
		var workerBadge *badge.Options
		if sess != nil && len(sess.Workers) > 0 {
			workerBadge = &badge.Options{Count: len(sess.Workers), Tone: badge.BadgeAccent, Size: badge.BadgeSmall}
		}
		groups := []toolbar.Group{
			{
				ID: "wb-commands",
				Items: []toolbar.Item{
					{
						ID:        "wb-palette",
						Label:     wbText(locale, "命令 ⌘K", "Commands ⌘K"),
						Tooltip:   wbText(locale, "打开工作台命令面板 (⌘/Ctrl+K)", "Open Command Palette (⌘/Ctrl+K)"),
						Icon:      icons.Command(),
						ShowLabel: width >= 1120,
						Pinned:    true,
						OnClick: func() {
							s.palette.Query = ""
							s.palette.Open = true
						},
					},
				},
			},
			{
				ID: "wb-panes",
				Items: []toolbar.Item{
					{
						ID:      "wb-toggle-nav",
						Label:   wbText(locale, "工作区侧栏", "Workspace Sidebar"),
						Tooltip: wbText(locale, "切换左侧工作区 (⌘/Ctrl+B)", "Toggle Workspace Sidebar (⌘/Ctrl+B)"),
						Icon:    icons.PanelLeft(),
						Checked: &navOpen,
						OnClick: func() { s.navClosed = !s.navClosed },
					},
					{
						ID:      "wb-toggle-workers",
						Label:   wbText(locale, "活跃工作链", "Worker Chain"),
						Tooltip: wbText(locale, "切换后台协作浮层", "Toggle Worker Chain Card"),
						Icon:    icons.Layers(),
						Badge:   workerBadge,
						Checked: &cardsOpen,
						OnClick: func() { s.cardsClosed = !s.cardsClosed },
					},
					{
						ID:      "wb-toggle-tool",
						Label:   wbText(locale, "检查面板", "Inspector Pane"),
						Tooltip: wbText(locale, "切换右侧检查面板 (⌘/Ctrl+J)", "Toggle Inspector Pane (⌘/Ctrl+J)"),
						Icon:    icons.PanelRight(),
						Checked: &toolOpen,
						OnClick: func() { s.toolClosed = !s.toolClosed },
					},
				},
			},
		}
		tbWidth := float32(156)
		if width >= 1120 {
			tbWidth = 244
		}
		ui.Box(c).Width(tbWidth).Shrink(0).Children(func() {
			c.Key("wb-header-toolbar")
			toolbar.Toolbar(c, &s.headerToolbar, groups, toolbar.Options{
				Label:        wbText(locale, "工作台操作栏", "Workbench Actions"),
				Size:         button.Small,
				Align:        toolbar.AlignEnd,
				Width:        tbWidth,
				ReduceMotion: reduced,
			})
		})

		// Optional host zoom / locale / theme controls.
		if host.OnResetZoom != nil {
			if z := c.Zoom(); z < 0.999 || z > 1.001 {
				pct := int(z*100 + 0.5)
				c.Key("wb-zoom-badge")
				button.Button(c, fmt.Sprintf("%d%%", pct), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
				}).Shrink(0).OnClick(host.OnResetZoom)
			}
		}
		if host.SetLocale != nil {
			nextTag := "en"
			nextLabel := "EN"
			if isEnglish(locale) {
				nextTag = "zh-Hans"
				nextLabel = "中"
			}
			c.Key("wb-locale-toggle")
			button.Button(c, nextLabel, button.Options{
				Icon:  icons.Languages(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
			}).Shrink(0).Tooltip(wbText(locale, "切换英文", "Switch to Chinese")).OnClick(func() {
				host.SetLocale(nextTag)
			})
		}
		if host.AppearanceMode != nil && host.OnAppearance != nil {
			mode := host.AppearanceMode()
			choices := []segmented.SegmentOption{
				{ID: string(theme.AppearanceLight), Label: wbText(locale, "浅色", "Light"), Icon: icons.Sun()},
				{ID: string(theme.AppearanceDark), Label: wbText(locale, "深色", "Dark"), Icon: icons.Moon()},
				{ID: string(theme.AppearanceBlack), Label: wbText(locale, "纯黑", "OLED"), Icon: icons.Eclipse()},
			}
			c.Key("wb-theme-switch")
			segmented.Segmented(c, &mode, choices, segmented.Options{
				Label:        wbText(locale, "外观模式", "Appearance"),
				Size:         button.Small,
				IconOnly:     true,
				ReduceMotion: reduced,
				OnChange:     func(id string) { host.OnAppearance(theme.AppearanceMode(id)) },
			}).Shrink(0)
		}
	})
}
