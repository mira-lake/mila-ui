package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type toolKind string

const (
	toolKindNew      toolKind = "new"
	toolKindFiles    toolKind = "files"
	toolKindDiff     toolKind = "diff"
	toolKindAgents   toolKind = "agents"
	toolKindTerminal toolKind = "terminal"
	toolKindPreview  toolKind = "preview"
)

type toolTab struct {
	ID   string
	Kind toolKind
}

type toolMeta struct {
	kind   toolKind
	icon   func() *ui.SVG
	zhName string
	enName string
	zhDesc string
	enDesc string
}

var c1ToolCatalog = [...]toolMeta{
	{
		kind:   toolKindFiles,
		icon:   icons.FolderOpen,
		zhName: "文件",
		enName: "Files",
		zhDesc: "浏览当前工作树文件与产物",
		enDesc: "Browse workspace files and outputs",
	},
	{
		kind:   toolKindDiff,
		icon:   icons.FileDiff,
		zhName: "变更",
		enName: "Changes",
		zhDesc: "查看 Git 差异、暂存与提交",
		enDesc: "Inspect Git diffs, staging, and commits",
	},
	{
		kind:   toolKindAgents,
		icon:   icons.GitFork,
		zhName: "协作树",
		enName: "Agents",
		zhDesc: "查看多代子任务与派工血缘",
		enDesc: "Follow delegated sub-tasks and lineage",
	},
	{
		kind:   toolKindTerminal,
		icon:   icons.Terminal,
		zhName: "终端",
		enName: "Terminal",
		zhDesc: "当前工作树里的轻量副终端",
		enDesc: "Companion shell in the active worktree",
	},
	{
		kind:   toolKindPreview,
		icon:   icons.Globe,
		zhName: "预览",
		enName: "Preview",
		zhDesc: "内置网页与界面实时预览",
		enDesc: "Live web and interface preview",
	},
}

func toolMetaFor(kind toolKind) (toolMeta, bool) {
	for _, m := range c1ToolCatalog {
		if m.kind == kind {
			return m, true
		}
	}
	return toolMeta{}, false
}

func (s *State) nextTabID() string {
	if s.nextToolTabID <= 0 {
		s.nextToolTabID = 1
	}
	id := fmt.Sprintf("tab-%d", s.nextToolTabID)
	s.nextToolTabID++
	return id
}

func (s *State) initToolTabs() {
	if len(s.toolTabs) > 0 {
		return
	}
	id := s.nextTabID()
	s.toolTabs = []toolTab{{ID: id, Kind: toolKindNew}}
	s.activeToolTabID = id
}

func (s *State) addToolTab() {
	id := s.nextTabID()
	s.toolTabs = append(s.toolTabs, toolTab{ID: id, Kind: toolKindNew})
	s.activeToolTabID = id
}

func (s *State) closeToolTab(id string) {
	idx := -1
	for i, tab := range s.toolTabs {
		if tab.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	s.toolTabs = append(s.toolTabs[:idx], s.toolTabs[idx+1:]...)
	if len(s.toolTabs) == 0 {
		s.initToolTabs()
		return
	}
	if s.activeToolTabID == id {
		nextIdx := min(idx, len(s.toolTabs)-1)
		s.activeToolTabID = s.toolTabs[nextIdx].ID
	}
}

func (s *State) setToolTabKind(id string, kind toolKind) {
	for i := range s.toolTabs {
		if s.toolTabs[i].ID == id {
			s.toolTabs[i].Kind = kind
			s.activeToolTabID = id
			return
		}
	}
}

func wbSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func (s *State) renderWorkspaceHeader(c *ui.Context, locale string, chrome ChromeStyle, reduced bool, host Host) {
	tok := theme.TokensOf(c)
	seam := wbSeamColor(tok)
	title := wbText(locale, "主工作区", "Main Workspace")
	if s.showArchived {
		title = wbText(locale, "已归档", "Archived")
	} else if active := s.nav.activeSessionTitle(); active != "" {
		title = active
	}
	ui.Row(c).FillWidth().Height(shellHeaderHeight).Shrink(0).
		Padding(0, theme.SpaceTight, 0, theme.SpaceGroup).
		AlignItems(ui.Center).Gap(theme.SpaceInline).
		BorderWidth(0, 0, 1, 0).BorderColor(seam).Children(func() {
		ui.Text(c, title).FontSize(tok.Typography.Caption).FontWeight(500).
			TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Shrink(1)
		ui.Box(c).Grow(1).MinWidth(0)
		if chrome == ChromeWeb && host.OnExit != nil {
			exitLabel := wbText(locale, "返回展厅", "Back to gallery")
			c.Key("wb-exit-showcase")
			button.Button(c, exitLabel, button.Options{
				Icon: icons.ArrowLeft(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			}).OnClick(host.OnExit)
		}
		if s.toolClosed {
			openLabel := wbText(locale, "展开右侧面板", "Expand tool panel")
			c.Key("wb-open-tool")
			button.IconButton(c, openLabel, icons.PanelRight(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).Tooltip(openLabel).OnClick(func() {
				s.toolClosed = false
			})
		}
	})
}

func (s *State) renderToolTabContent(c *ui.Context, locale string, tab toolTab) {
	tok := theme.TokensOf(c)
	ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Padding(theme.SpaceSection, theme.SpaceGroup).
		Gap(theme.SpaceInline).Children(func() {
		if tab.Kind == toolKindNew {
			ui.Text(c, wbText(locale, "打开工具", "Open tool")).
				FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted)
			ui.Column(c).FillWidth().Gap(theme.SpaceHairline).Children(func() {
				for _, item := range c1ToolCatalog {
					m := item
					name := wbText(locale, m.zhName, m.enName)
					desc := wbText(locale, m.zhDesc, m.enDesc)
					c.Key("wb-tool-launch-" + string(m.kind))
					sidebar.ActionRow(c, name, m.icon(), sidebar.ActionRowOptions{
						Trailing: func(c *ui.Context) {
							ui.Text(c, desc).FontSize(tok.Typography.Caption).
								TextColor(tok.Text.Muted).SingleLine().MinWidth(0).Shrink(1).AccessHidden(true)
						},
						OnClick: func() {
							s.setToolTabKind(tab.ID, m.kind)
						},
					})
				}
			})
			return
		}

		if m, ok := toolMetaFor(tab.Kind); ok {
			name := wbText(locale, m.zhName, m.enName)
			desc := wbText(locale, m.zhDesc, m.enDesc)
			ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				ui.Icon(c, m.icon()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Secondary).AccessHidden(true)
				ui.Text(c, name).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
			})
			ui.Text(c, desc).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		}
	})
}

func (s *State) renderToolPane(c *ui.Context, locale string, canvasBg ui.Color, reduced bool) {
	s.initToolTabs()
	multi := len(s.toolTabs) > 1
	items := make([]tabs.TabItem, len(s.toolTabs))
	for i, t := range s.toolTabs {
		tab := t
		label := wbText(locale, "新标签页", "New tab")
		icon := icons.Plus()
		if m, ok := toolMetaFor(tab.Kind); ok {
			label = wbText(locale, m.zhName, m.enName)
			icon = m.icon()
		}
		items[i] = tabs.TabItem{
			ID:       tab.ID,
			Label:    label,
			Icon:     icon,
			Closable: multi || tab.Kind != toolKindNew,
			Content: func(c *ui.Context) {
				s.renderToolTabContent(c, locale, tab)
			},
		}
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "右侧面板", "Tool Panel")).Children(func() {
		c.Key("wb-tool-tabs")
		tabs.Tabs(c, &s.activeToolTabID, items, tabs.Options{
			Label:        wbText(locale, "右侧面板标签页", "Tool panel tabs"),
			Variant:      tabs.TabsLine,
			Compact:      true,
			MaxTabWidth:  160,
			ReduceMotion: reduced,
			OnAdd:        s.addToolTab,
			OnClose:      s.closeToolTab,
			Trailing: func() {
				collapseLabel := wbText(locale, "收起右侧面板", "Collapse tool panel")
				c.Key("wb-tool-collapse")
				button.IconButton(c, collapseLabel, icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Selected:     true,
					ReduceMotion: reduced,
				}).Tooltip(collapseLabel).OnClick(func() {
					s.toolClosed = true
				})
			},
		}).FillHeight()
	})
}
