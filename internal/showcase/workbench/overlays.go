package workbench

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderCommandPalette(c *ui.Context, host Host, locale string) {
	if !s.palette.Open {
		if s.paletteMounted {
			s.paletteMounted = false
			c.Key("wb-command-palette")
			commandpalette.Palette(c, &s.palette, nil, commandpalette.Options{})
		}
		return
	}
	s.paletteMounted = true

	groupSessions := wbText(locale, "会话跳转", "Sessions")
	groupFiles := wbText(locale, "工作区文件", "Workspace Files")
	groupPanes := wbText(locale, "面板与操作", "Workbench Actions")

	items := make([]commandpalette.Item, 0, 24)

	// Sessions
	for _, p := range s.projects {
		for _, wt := range p.Worktrees {
			for _, sess := range wt.Sessions {
				items = append(items, commandpalette.Item{
					ID:       "sess:" + sess.ID,
					Label:    sess.Title,
					Group:    groupSessions,
					Detail:   p.Label + " · " + wt.Branch,
					Icon:     sess.ProviderIcon,
					Keywords: p.Label + " " + wt.Branch + " " + sess.ID,
				})
			}
		}
		for _, sess := range p.Sessions {
			items = append(items, commandpalette.Item{
				ID:       "sess:" + sess.ID,
				Label:    sess.Title,
				Group:    groupSessions,
				Detail:   p.Label,
				Icon:     sess.ProviderIcon,
				Keywords: p.Label + " " + sess.ID,
			})
		}
	}

	// Modified diffs & workspace files
	for _, df := range s.diffFiles {
		items = append(items, commandpalette.Item{
			ID:       "diff:" + df.ID,
			Label:    wbText(locale, "查看变更: ", "Inspect diff: ") + df.Path,
			Group:    groupFiles,
			Icon:     icons.Diff(),
			Keywords: df.Path + " diff review",
		})
	}
	for _, path := range s.filePaths {
		items = append(items, commandpalette.Item{
			ID:       "file:" + path,
			Label:    path,
			Group:    groupFiles,
			Icon:     icons.File(),
			Keywords: path + " code open",
		})
	}

	// Workbench actions
	items = append(items,
		commandpalette.Item{ID: "act:new-session", Label: wbText(locale, "新建工作区会话", "New workspace session"), Group: groupPanes, Icon: icons.Plus(), Keywords: "new session thread"},
		commandpalette.Item{ID: "act:toggle-nav", Label: wbText(locale, "切换左侧工作区侧栏", "Toggle workspace sidebar"), Group: groupPanes, Icon: icons.PanelLeft(), Meta: "⌘B"},
		commandpalette.Item{ID: "act:toggle-tool", Label: wbText(locale, "切换右侧检查面板", "Toggle inspector pane"), Group: groupPanes, Icon: icons.PanelRight(), Meta: "⌘J"},
		commandpalette.Item{ID: "act:toggle-workers", Label: wbText(locale, "切换活跃工作链浮层", "Toggle worker chain card"), Group: groupPanes, Icon: icons.Layers()},
		commandpalette.Item{ID: "act:insp-info", Label: wbText(locale, "检查面板：会话详情", "Inspector: Session Info"), Group: groupPanes, Icon: icons.Info()},
		commandpalette.Item{ID: "act:insp-files", Label: wbText(locale, "检查面板：文件树", "Inspector: Files"), Group: groupPanes, Icon: icons.Folder()},
		commandpalette.Item{ID: "act:insp-diff", Label: wbText(locale, "检查面板：代码变更", "Inspector: Diff"), Group: groupPanes, Icon: icons.Diff()},
	)
	if host.OnAppearance != nil {
		items = append(items,
			commandpalette.Item{ID: "act:theme-light", Label: wbText(locale, "切换浅色主题", "Switch to Light theme"), Group: groupPanes, Icon: icons.Sun()},
			commandpalette.Item{ID: "act:theme-dark", Label: wbText(locale, "切换深色主题", "Switch to Dark theme"), Group: groupPanes, Icon: icons.Moon()},
			commandpalette.Item{ID: "act:theme-black", Label: wbText(locale, "切换纯黑 OLED 主题", "Switch to Pure Black (OLED)"), Group: groupPanes, Icon: icons.Eclipse()},
		)
	}
	if host.OnExit != nil {
		items = append(items, commandpalette.Item{
			ID:       "act:exit-gallery",
			Label:    wbText(locale, "返回组件库展厅", "Return to Component Gallery"),
			Group:    groupPanes,
			Icon:     icons.ArrowLeft(),
			Keywords: "gallery exit back components 返回 组件库",
		})
	}

	c.Key("wb-command-palette")
	commandpalette.Palette(c, &s.palette, items, commandpalette.Options{
		Title:       wbText(locale, "工作台命令面板", "Workbench Commands"),
		Placeholder: wbText(locale, "跳转会话、打开文件或执行工作台操作…", "Jump to session, open file, or run action…"),
		OnChoose: func(id string) {
			s.runPaletteAction(host, locale, id)
		},
	})
}

func (s *State) runPaletteAction(host Host, locale, id string) {
	switch {
	case strings.HasPrefix(id, "sess:"):
		s.openSession(strings.TrimPrefix(id, "sess:"))
	case strings.HasPrefix(id, "diff:"):
		s.openDiffFile(strings.TrimPrefix(id, "diff:"))
	case strings.HasPrefix(id, "file:"):
		s.openFileTab(strings.TrimPrefix(id, "file:"))
	case id == "act:new-session":
		sess := s.activeSession()
		pid, wtid := "proj-atlas", "wt-atlas-main"
		if sess != nil {
			pid, wtid = sess.ProjectID, sess.WorktreeID
		}
		s.createNewSession(locale, pid, wtid)
	case id == "act:toggle-nav":
		s.navClosed = !s.navClosed
	case id == "act:toggle-tool":
		s.toolClosed = !s.toolClosed
	case id == "act:toggle-workers":
		s.cardsClosed = !s.cardsClosed
	case id == "act:insp-info":
		s.activeInspector = inspectorInfo
		s.toolClosed = false
	case id == "act:insp-files":
		s.activeInspector = inspectorFiles
		s.toolClosed = false
	case id == "act:insp-diff":
		s.activeInspector = inspectorDiff
		s.toolClosed = false
	case id == "act:theme-light":
		if host.OnAppearance != nil {
			host.OnAppearance(theme.AppearanceLight)
		}
	case id == "act:theme-dark":
		if host.OnAppearance != nil {
			host.OnAppearance(theme.AppearanceDark)
		}
	case id == "act:theme-black":
		if host.OnAppearance != nil {
			host.OnAppearance(theme.AppearanceBlack)
		}
	case id == "act:exit-gallery":
		if host.OnExit != nil {
			host.OnExit()
		}
	}
}
