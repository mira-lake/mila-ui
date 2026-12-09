package workbench

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

const (
	projectsCollectionMaxWidth float32 = 1040
	projectsCollectionSearchW  float32 = 172
	projectsNodeSelectWidth    float32 = 144
	projectsNodePopupWidth     float32 = 240
	projectsPrefixFieldWidth   float32 = 120
	projectsInlineLabelWidth   float32 = 88
	projectsDialogWidth        float32 = 520
	projectsRelinkDialogWidth  float32 = 480
)

func nodeHostIcon(nodeID string) *ui.SVG {
	lower := strings.ToLower(nodeID)
	if strings.Contains(lower, "pc") || strings.Contains(lower, "desk") || strings.Contains(lower, "mac") || strings.Contains(lower, "laptop") {
		return icons.Laptop()
	}
	return icons.Server()
}

func projectNodeSelectOptions(nodes []nodeHostInfo, locale string) []picker.SelectOption {
	opts := make([]picker.SelectOption, 0, len(nodes))
	for _, n := range nodes {
		label := n.Label
		if label == "" {
			label = n.ID
		}
		meta := ""
		if !n.Online {
			meta = wbText(locale, "离线", "Offline")
		}
		opts = append(opts, picker.SelectOption{
			ID:       n.ID,
			Label:    label,
			Meta:     meta,
			Icon:     nodeHostIcon(n.ID),
			Disabled: !n.Online,
		})
	}
	return opts
}

func formatProjectsSubtitle(projects []projectRecord, locale string) string {
	total := len(projects)
	globalCount := 0
	hiddenCount := 0
	for _, p := range projects {
		if p.Scope == projectScopeGlobal {
			globalCount++
		}
		if p.Hidden {
			hiddenCount++
		}
	}
	if isEnglish(locale) {
		noun := "projects"
		if total == 1 {
			noun = "project"
		}
		summary := fmt.Sprintf("%d %s · %d global", total, noun, globalCount)
		if hiddenCount > 0 {
			summary += fmt.Sprintf(" · %d hidden", hiddenCount)
		}
		return summary
	}
	summary := fmt.Sprintf("%d 个项目 · %d 全局", total, globalCount)
	if hiddenCount > 0 {
		summary += fmt.Sprintf(" · %d 已隐藏", hiddenCount)
	}
	return summary
}

// renderProjectsManagerView renders the standalone main-pane project registry
// on treetable.CollectionView, assembled exclusively from public mila-ui
// controls.
func renderProjectsManagerView(
	c *ui.Context,
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	actions projectManagerActions,
) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	effReduced := motion.Reduced(c, reduced)

	var list []projectRecord
	if projects != nil {
		list = *projects
	}
	if !actions.ExternalDialog {
		state.pruneHideUndos(list)
	}
	if state.DialogOpen && state.Draft.EditingID != "" {
		view := renderProjectConfigView(c, state, projects, nodes, locale, effReduced, actions.OnSaved, actions.OnRemoved)
		if !actions.ExternalDialog {
			renderProjectRelinkDialog(c, state, projects, nodes, locale, effReduced, actions.OnSaved)
		}
		return view
	}
	state.syncTree(list, locale)

	title := wbText(locale, "项目管理", "Projects")
	subtitle := formatProjectsSubtitle(list, locale)
	scope := state.effectiveFilterScope()

	columns := []ui.TableColumn{
		{ID: "name", Title: wbText(locale, "项目", "Project"), MinWidth: 210, Sortable: true},
		{ID: "scope", Title: wbText(locale, "范围", "Scope"), Width: 116, Align: ui.Start, Sortable: true},
		{ID: "sync", Title: wbText(locale, "同步状态", "Sync"), Width: 144, Align: ui.Start, Sortable: true},
		{ID: "worktrees", Title: wbText(locale, "Worktree", "Worktrees"), Width: 84, Align: ui.End, Sortable: true},
		{ID: "actions", Title: wbText(locale, "操作", "Actions"), Width: 120, Align: ui.End},
	}

	empty := len(state.rows) == 0
	emptyIcon := icons.Folder()
	emptyTitle := wbText(locale, "工作台尚未登记任何项目", "No projects registered")
	emptyDetail := ""
	emptyActionLabel := wbText(locale, "新增项目", "New project")
	onEmptyAction := func() {
		state.openNewDialog(nodes)
	}
	if empty && len(list) > 0 {
		if scope == projectFilterHidden && strings.TrimSpace(state.Query) == "" {
			emptyIcon = icons.EyeOff()
			emptyTitle = wbText(locale, "没有已隐藏的项目", "No hidden projects")
			emptyActionLabel = wbText(locale, "查看全部", "Show all")
			onEmptyAction = func() {
				state.filterScope = projectFilterAll
			}
		} else {
			emptyTitle = wbText(locale, "没有匹配当前筛选条件的项目", "No projects match the current filter")
			emptyActionLabel = wbText(locale, "重置筛选", "Reset filter")
			onEmptyAction = func() {
				state.Query = ""
				state.filterScope = projectFilterAll
			}
		}
	}

	headerActions := func(c *ui.Context) {
		c.Key("wb-proj-scope-filter")
		segmented.Segmented(c, state.ensureFilterScope(), []segmented.SegmentOption{
			{ID: projectFilterAll, Label: wbText(locale, "全部", "All")},
			{ID: projectFilterGlobal, Label: wbText(locale, "全局", "Global")},
			{ID: projectFilterSingle, Label: wbText(locale, "单节点", "Single")},
			{ID: projectFilterHidden, Label: wbText(locale, "已隐藏", "Hidden")},
		}, segmented.Options{
			Label:        wbText(locale, "筛选范围", "Filter scope"),
			Size:         button.Small,
			ReduceMotion: effReduced,
		})

		c.Key("wb-proj-new")
		button.Button(c, wbText(locale, "新增项目", "New project"), button.Options{
			Style: button.Style{
				Variant:      button.Primary,
				Size:         button.Small,
				ReduceMotion: effReduced,
			},
			Icon: icons.Plus(),
		}).OnClick(func() {
			state.openNewDialog(nodes)
		})

		if actions.OnClose != nil {
			closeLabel := wbText(locale, "关闭", "Close")
			c.Key("wb-proj-close")
			button.IconButton(c, closeLabel, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: effReduced,
			}).Tooltip(wbText(locale, "关闭项目管理", "Close projects")).OnClick(actions.OnClose)
		}

		if actions.Trailing != nil {
			actions.Trailing(c)
		}
	}

	c.Key("wb-proj-collection")
	view := treetable.CollectionView(c, state.tree, columns, func(id string, col int) {
		meta, ok := state.rows[id]
		if !ok {
			return
		}
		switch col {
		case 0:
			renderProjectNameCell(c, tok, meta, locale)
		case 1:
			renderProjectScopeCell(c, tok, meta, locale)
		case 2:
			renderProjectSyncCell(c, tok, meta, locale)
		case 3:
			renderProjectWorktreesCell(c, tok, meta)
		case 4:
			renderProjectActionsCell(c, state, projects, meta, nodes, locale, effReduced, actions)
		}
	}, treetable.CollectionOptions{
		Title:             title,
		Subtitle:          subtitle,
		MaxWidth:          projectsCollectionMaxWidth,
		Boxed:             false,
		Query:             &state.Query,
		SearchPlaceholder: wbText(locale, "筛选项目…", "Filter projects…"),
		SearchLabel:       wbText(locale, "搜索项目", "Search projects"),
		SearchWidth:       projectsCollectionSearchW,
		HeaderActions:     headerActions,
		Tree: treetable.Options{
			Label:                 title,
			ExpandMode:            treetable.ExpandOnChevronOrDoubleClick,
			Borderless:            true,
			HideSortColumnSurface: true,
			ReduceMotion:          effReduced,
			Compare: func(col, a, b string) int {
				ma, mb := state.rows[a], state.rows[b]
				switch col {
				case "scope":
					if ma.scopeRank != mb.scopeRank {
						return ma.scopeRank - mb.scopeRank
					}
					if ma.materializedCount != mb.materializedCount {
						return mb.materializedCount - ma.materializedCount
					}
				case "sync":
					if ma.syncRank != mb.syncRank {
						return ma.syncRank - mb.syncRank
					}
				case "worktrees":
					if ma.worktreeCount != mb.worktreeCount {
						return ma.worktreeCount - mb.worktreeCount
					}
				}
				return strings.Compare(ma.sortName, mb.sortName)
			},
			OnActivate: func(id string) {
				meta, ok := state.rows[id]
				if !ok {
					return
				}
				if meta.project == nil {
					return
				}
				if meta.kind == projectTreeRowProject {
					state.openEditDialog(*meta.project, nodes)
					return
				}
				state.openRelinkDialog(*meta.project, meta.binding.NodeID, meta.binding.Path, false, nodes)
			},
		},
		Empty:            empty,
		EmptyIcon:        emptyIcon,
		EmptyTitle:       emptyTitle,
		EmptyDetail:      emptyDetail,
		EmptyActionLabel: emptyActionLabel,
		OnEmptyAction:    onEmptyAction,
	})

	if !actions.ExternalDialog {
		renderProjectFormDialog(c, state, projects, nodes, locale, effReduced, actions.OnSaved, actions.OnRemoved)
	}

	return view
}

func renderProjectNameCell(c *ui.Context, tok theme.Tokens, meta projectTreeRowMeta, locale string) {
	if meta.kind == projectTreeRowNode {
		b := meta.binding
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			c.Key("node-badge")
			tag.Tag(c, b.NodeID, tag.Options{
				Tone:       tag.TagNeutral,
				Variant:    tag.TagSubtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
			ui.Text(c, b.Path).Grow(1).MinWidth(0).
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Tooltip(b.Path)
		})
		return
	}

	if meta.project == nil {
		return
	}
	proj := *meta.project
	tip := strings.TrimSpace(proj.RemoteURL)
	if tip == "" {
		if primary, ok := proj.primaryBinding(); ok {
			tip = primary.Path
		}
	}

	row := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight)
	if tip != "" {
		row.Tooltip(tip)
	}
	row.Children(func() {
		kindIcon := icons.Folder()
		if proj.Kind == projectKindGit {
			kindIcon = icons.GitBranch()
		}
		ui.Icon(c, kindIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
			TextColor(tok.Text.Secondary).AccessHidden(true)

		ui.Text(c, proj.Name).MinWidth(0).Shrink(1).
			FontSize(tok.Typography.Label).FontWeight(600).
			TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")

		if proj.Prefix != "" {
			c.Key("prefix-badge")
			tag.Tag(c, proj.Prefix, tag.Options{
				Tone:       tag.TagNeutral,
				Variant:    tag.TagSubtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
		}

		if proj.Hidden {
			c.Key("hidden-badge")
			tag.Tag(c, wbText(locale, "已隐藏", "Hidden"), tag.Options{
				Tone:       tag.TagNeutral,
				Variant:    tag.TagSubtle,
				Size:       tag.TagMicro,
				Borderless: true,
			})
		}
	})
}

func renderProjectScopeCell(c *ui.Context, tok theme.Tokens, meta projectTreeRowMeta, locale string) {
	if meta.kind == projectTreeRowNode {
		if meta.binding.CustomPath {
			ui.Text(c, wbText(locale, "自定义目录", "Custom")).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		}
		return
	}

	if meta.project == nil {
		return
	}
	proj := *meta.project
	if proj.Scope == projectScopeGlobal {
		ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			ui.Icon(c, icons.Globe()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
			label := wbText(locale,
				fmt.Sprintf("全局 · %d 节点", meta.materializedCount),
				fmt.Sprintf("Global · %d", meta.materializedCount))
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(tok.Text.Secondary).SingleLine()
		})
		return
	}

	nodeID := proj.PinnedNodeID
	if nodeID == "" {
		if primary, ok := proj.primaryBinding(); ok {
			nodeID = primary.NodeID
		}
	}
	if nodeID == "" {
		return
	}
	ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		ui.Icon(c, nodeHostIcon(nodeID)).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, nodeID).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
			TextColor(tok.Text.Secondary).SingleLine()
	})
}

func renderProjectSyncCell(c *ui.Context, tok theme.Tokens, meta projectTreeRowMeta, locale string) {
	if meta.project == nil {
		return
	}
	proj := *meta.project
	if proj.Kind != projectKindGit {
		if meta.kind == projectTreeRowProject {
			ui.Text(c, wbText(locale, "普通目录", "Plain folder")).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		}
		return
	}

	if meta.kind == projectTreeRowNode {
		b := meta.binding
		branch := strings.TrimSpace(b.DefaultBranch)
		if branch == "" {
			branch = proj.defaultBranchName()
		}
		statusText, warn := formatNodeSyncStatus(b, locale)
		statusColor := tok.Text.Muted
		if warn {
			statusColor = tok.Status.Warning.Text
		}
		ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, branch).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			ui.Text(c, statusText).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(statusColor).SingleLine().Ellipsis("…")
		})
		return
	}

	if proj.Scope == projectScopeGlobal {
		if summary := formatGlobalDriftCompact(proj, locale); summary != "" {
			el := ui.Text(c, summary).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(tok.Status.Warning.Text).SingleLine().Ellipsis("…")
			if tip := formatProjectDriftBannerText(proj, locale); tip != "" {
				el.Tooltip(tip)
			}
			return
		}
		synced := wbText(locale, "已同步 · ", "In sync · ") + proj.defaultBranchName()
		ui.Text(c, synced).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
		return
	}

	// Single-node Git project.
	primary, ok := proj.primaryBinding()
	branch := proj.defaultBranchName()
	if ok && strings.TrimSpace(primary.DefaultBranch) != "" {
		branch = primary.DefaultBranch
	}
	delta := ""
	if ok {
		delta = formatNodeDelta(primary.AheadOfRemote, primary.BehindRemote)
		if delta == "" && primary.DirtyFiles > 0 {
			delta = wbText(locale, fmt.Sprintf("%d 未提交", primary.DirtyFiles), fmt.Sprintf("%d dirty", primary.DirtyFiles))
		}
	}
	ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		ui.Text(c, branch).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
			TextColor(tok.Text.Muted).SingleLine().Shrink(0)
		if ok && primary.Unborn {
			ui.Text(c, wbText(locale, "尚无提交", "No commits")).FontSize(tok.Typography.Caption).
				TextColor(tok.Status.Warning.Text).SingleLine()
		} else if delta != "" {
			ui.Text(c, delta).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(tok.Status.Warning.Text).SingleLine()
		}
	})
}

func formatGlobalDriftCompact(proj projectRecord, locale string) string {
	var parts []string
	for _, b := range proj.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if delta := formatNodeDelta(b.AheadOfRemote, b.BehindRemote); delta != "" {
			parts = append(parts, b.NodeID+" "+delta)
		} else if b.DirtyFiles > 0 {
			parts = append(parts, wbText(locale,
				fmt.Sprintf("%s %d 未提交", b.NodeID, b.DirtyFiles),
				fmt.Sprintf("%s %d dirty", b.NodeID, b.DirtyFiles)))
		}
	}
	return strings.Join(parts, " · ")
}

func formatNodeSyncStatus(b projectNodeBinding, locale string) (text string, warn bool) {
	switch {
	case b.AheadOfRemote > 0 && b.BehindRemote > 0:
		return wbText(locale,
			fmt.Sprintf("领先 %d / 落后 %d", b.AheadOfRemote, b.BehindRemote),
			fmt.Sprintf("Ahead %d / Behind %d", b.AheadOfRemote, b.BehindRemote)), true
	case b.AheadOfRemote > 0:
		return wbText(locale,
			fmt.Sprintf("领先 %d", b.AheadOfRemote),
			fmt.Sprintf("Ahead %d", b.AheadOfRemote)), true
	case b.BehindRemote > 0:
		return wbText(locale,
			fmt.Sprintf("落后 %d", b.BehindRemote),
			fmt.Sprintf("Behind %d", b.BehindRemote)), true
	case b.DirtyFiles > 0:
		return wbText(locale,
			fmt.Sprintf("%d 未提交", b.DirtyFiles),
			fmt.Sprintf("%d dirty", b.DirtyFiles)), true
	default:
		return wbText(locale, "已同步", "In sync"), false
	}
}

func renderProjectWorktreesCell(c *ui.Context, tok theme.Tokens, meta projectTreeRowMeta) {
	if meta.project == nil || meta.project.Kind != projectKindGit {
		ui.Text(c, "—").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		return
	}
	ink := tok.Text.Secondary
	if meta.kind == projectTreeRowNode {
		ink = tok.Text.Muted
	}
	ui.Text(c, strconv.Itoa(meta.worktreeCount)).
		FontSize(tok.Typography.Caption).FontFeatures("tnum").
		TextColor(ink).SingleLine()
}

func renderProjectActionsCell(
	c *ui.Context,
	state *projectManagerState,
	projects *[]projectRecord,
	meta projectTreeRowMeta,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	actions projectManagerActions,
) {
	if meta.project == nil {
		return
	}
	projCopy := meta.project.clone()
	projID := projCopy.ID

	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
		if meta.kind == projectTreeRowNode {
			binding := meta.binding
			relinkTip := wbText(locale, "修改目录路径 · "+binding.NodeID, "Change directory path · "+binding.NodeID)
			c.Key("relink-" + projID + "-" + binding.NodeID)
			button.IconButton(c, relinkTip, icons.FolderOpen(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: reduced,
			}).Tooltip(relinkTip).OnClick(func() {
				state.openRelinkDialog(projCopy, binding.NodeID, binding.Path, false, nodes)
			})

			unbindTip := wbText(locale, "解绑节点 · "+binding.NodeID, "Unbind node · "+binding.NodeID)
			c.Key("unbind-" + projID + "-" + binding.NodeID)
			button.IconButton(c, unbindTip, icons.Unlink(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     meta.materializedCount <= 1,
				ReduceMotion: reduced,
			}).Tooltip(unbindTip).OnClick(func() {
				if unbindProjectNode(projects, projID, binding.NodeID) && actions.OnSaved != nil && projects != nil {
					if updated, ok := findProjectRecord(*projects, projID); ok {
						actions.OnSaved(updated.clone())
					}
				}
			})
			return
		}

		configTip := wbText(locale, "配置项目 · "+projCopy.Name, "Configure project · "+projCopy.Name)
		c.Key("config-" + projID)
		button.IconButton(c, configTip, icons.SlidersHorizontal(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			ReduceMotion: reduced,
		}).Tooltip(configTip).OnClick(func() {
			state.openEditDialog(projCopy, nodes)
		})

		st := state.hideUndoState(projID)
		targetHidden := !projCopy.Hidden
		if st.Phase() != button.UndoIdle && st.Phase() != button.UndoFailed {
			if recorded, ok := state.HideUndoTarget[projID]; ok {
				if st.Phase() == button.UndoPending && projCopy.Hidden == recorded {
					st.Reset()
					delete(state.HideUndoTarget, projID)
				} else {
					targetHidden = recorded
				}
			}
		}

		visIcon := icons.EyeOff()
		visLabel := wbText(locale, "在侧栏隐藏 · "+projCopy.Name, "Hide in sidebar · "+projCopy.Name)
		successLabel := wbText(locale, "已隐藏", "Hidden") + " · " + projCopy.Name
		if !targetHidden {
			visIcon = icons.Eye()
			visLabel = wbText(locale, "恢复到侧栏 · "+projCopy.Name, "Restore to sidebar · "+projCopy.Name)
			successLabel = wbText(locale, "已恢复", "Restored") + " · " + projCopy.Name
		}
		undoLabel := wbText(locale, "撤销", "Undo") + " · " + projCopy.Name

		c.Key("vis-" + projID)
		button.UndoButton(c, st, visLabel, button.UndoButtonOptions{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				IconOnly:     true,
				ReduceMotion: reduced,
			},
			Icon:         visIcon,
			UndoLabel:    undoLabel,
			SuccessLabel: successLabel,
			OnCommit: func(ticket uint64) {
				if st.Complete(ticket, nil) {
					setProjectHiddenByID(projects, projID, targetHidden)
					if actions.OnToggleHidden != nil {
						actions.OnToggleHidden(projID, targetHidden)
					}
				}
			},
		})
		switch st.Phase() {
		case button.UndoPending:
			if state.HideUndoTarget == nil {
				state.HideUndoTarget = make(map[string]bool)
			}
			if _, ok := state.HideUndoTarget[projID]; !ok {
				state.HideUndoTarget[projID] = targetHidden
			}
		case button.UndoIdle, button.UndoFailed:
			delete(state.HideUndoTarget, projID)
		}
		if st.Settled() {
			c.After(1)
		}
	})
}

// renderProjectFormDialog mounts the ultra-light Add Project modal, the 3-tab
// Project Configuration modal, and the per-node Relink/Bind directory modal
// via surface.Dialog so both Project Management and New Session share them.
func renderProjectFormDialog(
	c *ui.Context,
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
	onRemoved func(string),
) {
	if state == nil {
		return
	}
	effReduced := motion.Reduced(c, reduced)

	// Reclaim pathpicker and draft state whenever DialogOpen was cleared externally (e.g. Escape/backdrop/X).
	if !state.DialogOpen && (state.pathPicker != nil || state.Draft.EditingID != "" || state.Draft.Path != "" || state.Draft.CloneURL != "") {
		state.closeDialog()
	}

	if state.DialogOpen && state.Draft.EditingID != "" {
		renderProjectConfigDialog(c, state, projects, nodes, locale, effReduced, onSaved, onRemoved)
	} else {
		renderProjectAddDialog(c, state, projects, nodes, locale, effReduced, onSaved)
	}

	renderProjectRelinkDialog(c, state, projects, nodes, locale, effReduced, onSaved)
}

func renderProjectAddDialog(
	c *ui.Context,
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
) {
	if !state.DialogOpen {
		c.Key("wb-proj-form-dialog")
		surface.Dialog(c, &state.DialogOpen, surface.DialogOptions{
			Title: wbText(locale, "新增项目", "New project"),
			Icon:  icons.FolderGit2(),
			Width: projectsDialogWidth,
		}, nil, nil, &state.DialogScroll)
		return
	}
	var curProjects []projectRecord
	if projects != nil {
		curProjects = *projects
	}
	dedup, insp := state.currentAddDedupWithInspection(curProjects)
	if state.Draft.effectiveAddMode() == projectAddModeExisting {
		state.Draft.Inspection = insp
	}
	submitLabel := wbText(locale, "创建项目", "Create project")
	if dedup.Kind == projectDedupBindGlobal {
		submitLabel = wbText(locale, "绑定到已有项目", "Bind to existing project")
	}

	c.Key("wb-proj-form-dialog")
	surface.Dialog(c, &state.DialogOpen, surface.DialogOptions{
		Title: wbText(locale, "新增项目", "New project"),
		Icon:  icons.FolderGit2(),
		Width: projectsDialogWidth,
	}, func() {
		renderProjectAddBody(c, state, dedup, insp, nodes, locale, reduced)
	}, func() {
		c.Key("wb-proj-form-cancel")
		button.Button(c, wbText(locale, "取消", "Cancel"), button.Options{
			Style: button.Style{
				Variant:      button.Neutral,
				Size:         button.Small,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			state.closeDialog()
		})

		c.Key("wb-proj-form-submit")
		button.Button(c, submitLabel, button.Options{
			Style: button.Style{
				Variant:      button.Primary,
				Size:         button.Small,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			if saved, ok := state.saveDraft(projects, nodes, locale); ok && onSaved != nil {
				onSaved(saved)
			}
		})
	}, &state.DialogScroll)
}

func renderProjectAddBody(
	c *ui.Context,
	state *projectManagerState,
	dedup projectDedupResult,
	insp nodeDirInspection,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	nodeOpts := projectNodeSelectOptions(nodes, locale)
	fs := state.ensureFS()

	nodeID := state.Draft.NodeID
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
		state.Draft.NodeID = nodeID
	}
	pickerState := state.ensurePathPicker(nodeID)
	addMode := state.Draft.effectiveAddMode()

	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceGroup).Children(func() {
		// Top 2-mode switcher: Directory vs Clone repository.
		c.Key("wb-proj-add-mode")
		segmented.Segmented(c, state.Draft.ensureAddMode(), []segmented.SegmentOption{
			{ID: string(projectAddModeExisting), Label: wbText(locale, "目录", "Directory"), Icon: icons.FolderOpen()},
			{ID: string(projectAddModeClone), Label: wbText(locale, "克隆仓库", "Clone repository"), Icon: icons.Download()},
		}, segmented.Options{
			Label:        wbText(locale, "添加方式", "Add mode"),
			Size:         button.Small,
			Block:        true,
			ReduceMotion: reduced,
			OnChange: func(id string) {
				state.syncDraftAddModeChange(projectAddMode(id))
			},
		})

		if addMode == projectAddModeClone {
			renderProjectAddCloneSections(c, tok, state, fs, dedup, nodeID, nodeOpts, pickerState, locale, reduced)
		} else {
			renderProjectAddExistingSections(c, tok, state, fs, dedup, insp, nodeID, nodeOpts, pickerState, locale, reduced)
		}

		suppressDupErr := (dedup.Kind == projectDedupExactBinding || dedup.Kind == projectDedupNodeAlreadyBound) && state.Draft.ErrorField == "path"
		suppressInspectErr := addMode == projectAddModeExisting && state.Draft.ErrorField == "path" &&
			state.Draft.Error != "" && state.Draft.Error == state.Draft.Inspection.errorMessage(locale)
		if state.Draft.Error != "" && !suppressDupErr && !suppressInspectErr {
			tok.Typography.Apply(ui.Text(c, state.Draft.Error), theme.TextCaption).
				TextColor(tok.Status.Danger.Text)
		}
	})
}

func renderProjectAddExistingSections(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	fs *workbenchNodeFS,
	dedup projectDedupResult,
	insp nodeDirInspection,
	nodeID string,
	nodeOpts []picker.SelectOption,
	pickerState *pathpicker.State,
	locale string,
	reduced bool,
) {
	pathPlaceholder := joinNodeStylePath(fs.defaultStartPath(nodeID), "studio-app", fs.styleForNode(nodeID))
	if slug := sanitizeProjectSlug(state.Draft.Name); slug != "" {
		pathPlaceholder = joinNodeStylePath(fs.defaultStartPath(nodeID), slug, fs.styleForNode(nodeID))
	}

	// Section 1: Server + directory pathpicker + read-only probe status line.
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		tok.Typography.Apply(ui.Text(c, wbText(locale, "服务器与目录", "Node & directory")), theme.TextLabel).
			TextColor(tok.Text.Primary)

		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			c.Key("wb-proj-form-node")
			picker.Select(c, &state.Draft.NodeID, nodeOpts, picker.SelectOptions{
				Label:       wbText(locale, "所在节点", "Node"),
				Placeholder: wbText(locale, "选择节点", "Select node"),
				PopupWidth:  projectsNodePopupWidth,
				Invalid:     state.Draft.ErrorField == "node",
				OnChange: func() {
					state.syncDraftNodeChange()
				},
			}).Width(projectsNodeSelectWidth).Shrink(0)

			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				c.Key("wb-proj-form-path")
				pathpicker.PathInput(c, &state.Draft.Path, pickerState, pathpicker.InputOptions{
					Label:       wbText(locale, "项目目录", "Directory path"),
					DialogTitle: wbText(locale, "选择项目目录 · ", "Select directory · ") + nodeID,
					Compact:     false,
					Invalid:     state.Draft.ErrorField == "path" || insp.Kind == dirInspectUnsafe || insp.Kind == dirInspectBareRepo,
					OnChange: func(string) {
						state.syncDraftPathChange(false)
					},
					Options: fs.pickerOptionsWithPolicy(nodeID, pickerState, locale, reduced, pathPlaceholder, pathpicker.CreateExplicit, func(pathpicker.ConfirmEvent) {
						state.syncDraftPathChange(true)
					}),
				})
			})
		})

		renderProjectAddInspectionStatus(c, tok, insp, locale, reduced)
		renderProjectAddDedupNotice(c, tok, dedup, nodeID, locale)
	})

	if dedup.Kind == projectDedupBindGlobal {
		return
	}

	// Section 2: Project Name + Secondary Prefix (no AutoFocus so typing/selecting path stays natural).
	renderProjectAddNamePrefixRow(c, tok, state, locale)

	// Section 3: Initialization & Node Scope driven strictly by read-only inspection.
	if !insp.isSelectable() || dedup.Kind == projectDedupExactBinding || dedup.Kind == projectDedupNodeAlreadyBound {
		return
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
		switch {
		case insp.Kind == dirInspectPlainFolder:
			c.Key("wb-proj-form-init-git")
			checkbox.Checkbox(c, &state.Draft.InitGit, checkbox.Options{
				Label: wbText(locale,
					"初始化为 Git 仓库（自动创建初始提交以启用 Worktree）",
					"Initialize as Git repo (creates initial commit for Worktrees)"),
			})

			state.Draft.Scope = projectScopeSingleNode
			renderProjectAddScopeRow(c, tok, state, true, locale, reduced)
			tok.Typography.Apply(ui.Text(c, wbText(locale,
				"普通文件夹与本地无远端仓库默认单节点",
				"Plain folders and local-only repos default to single-node")), theme.TextCaption).
				TextColor(tok.Text.Muted)

		case insp.isGit():
			_, _, hasValidRemote := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL))
			if hasValidRemote {
				renderProjectAddScopeRow(c, tok, state, false, locale, reduced)
				ui.Row(c.Key("wb-proj-form-remote-readonly")).FillWidth().MinWidth(0).
					AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.Link2()).Size(theme.IconMicro, theme.IconMicro).
						Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, wbText(locale, "远端：", "Remote: ")+insp.RemoteURL).
						Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Tooltip(insp.RemoteURL)
				})
			} else {
				state.Draft.Scope = projectScopeSingleNode
				renderProjectAddScopeRow(c, tok, state, true, locale, reduced)
				tok.Typography.Apply(ui.Text(c, wbText(locale,
					"本地无远端仓库默认单节点，本地 Worktree 照常可用；后续配置远端可升级全局",
					"Local-only repos default to single-node with full local Worktree support; add a remote later to go global")), theme.TextCaption).
					TextColor(tok.Text.Muted)
			}
		}
	})
}

func renderProjectAddCloneSections(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	fs *workbenchNodeFS,
	dedup projectDedupResult,
	nodeID string,
	nodeOpts []picker.SelectOption,
	pickerState *pathpicker.State,
	locale string,
	reduced bool,
) {
	_, repoSlug, okRemote := parseCanonicalGitRemote(strings.TrimSpace(state.Draft.CloneURL))
	pathPlaceholder := joinNodeStylePath(fs.defaultStartPath(nodeID), "repo", fs.styleForNode(nodeID))
	if okRemote && repoSlug != "" {
		pathPlaceholder = joinNodeStylePath(fs.defaultStartPath(nodeID), repoSlug, fs.styleForNode(nodeID))
	}

	// Section 1: Git repository URL + auth caption.
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		urlLbl := tok.Typography.Apply(ui.Text(c, wbText(locale, "Git 仓库地址", "Git repository URL")), theme.TextLabel).
			TextColor(tok.Text.Primary)
		c.Key("wb-proj-clone-url")
		input.Input(c, &state.Draft.CloneURL, input.Options{
			Placeholder: wbText(locale,
				"git@github.com:org/repo.git 或 https://...",
				"git@github.com:org/repo.git or https://..."),
			Icon:    icons.Link2(),
			Invalid: state.Draft.ErrorField == "remote",
		}).Font(tok.Typography.MonoFont).LabelledBy(urlLbl).OnChange(func() {
			state.syncDraftCloneURLChange()
		})

		tok.Typography.Apply(ui.Text(c, wbText(locale,
			"使用目标节点已配置的 SSH 密钥或 Git 凭据，无需在此登录",
			"Uses target node's existing SSH keys or Git credentials; no separate sign-in required")), theme.TextCaption).
			TextColor(tok.Text.Muted)

		renderProjectAddDedupNotice(c, tok, dedup, nodeID, locale)
	})

	// Section 2: Target node & destination pathpicker.
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		tok.Typography.Apply(ui.Text(c, wbText(locale, "落地节点与保存目录", "Target node & destination")), theme.TextLabel).
			TextColor(tok.Text.Primary)

		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			c.Key("wb-proj-form-node")
			picker.Select(c, &state.Draft.NodeID, nodeOpts, picker.SelectOptions{
				Label:       wbText(locale, "落地节点", "Target node"),
				Placeholder: wbText(locale, "选择节点", "Select node"),
				PopupWidth:  projectsNodePopupWidth,
				Invalid:     state.Draft.ErrorField == "node",
				OnChange: func() {
					state.syncDraftNodeChange()
				},
			}).Width(projectsNodeSelectWidth).Shrink(0)

			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				c.Key("wb-proj-form-path")
				pathpicker.PathInput(c, &state.Draft.Path, pickerState, pathpicker.InputOptions{
					Label:       wbText(locale, "保存目录", "Destination directory"),
					DialogTitle: wbText(locale, "选择保存目录 · ", "Select destination · ") + nodeID,
					Compact:     false,
					Invalid:     state.Draft.ErrorField == "path",
					OnChange: func(string) {
						state.syncDraftPathChange(false)
					},
					Options: fs.pickerOptionsWithPolicy(nodeID, pickerState, locale, reduced, pathPlaceholder, pathpicker.CreateAuto, func(pathpicker.ConfirmEvent) {
						state.syncDraftPathChange(true)
					}),
				})
			})
		})

		if okRemote && strings.TrimSpace(state.Draft.Path) != "" {
			resolved := fs.resolveCloneDestination(nodeID, state.Draft.Path, repoSlug)
			norm := normalizeNodePath(state.Draft.Path, fs.styleForNode(nodeID))
			if resolved != "" && norm != "" && !fs.samePathOnNode(nodeID, resolved, norm) {
				ui.Text(c, wbText(locale, "将克隆至：", "Will clone to: ")+resolved).
					Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
			}
		}
	})

	if dedup.Kind == projectDedupBindGlobal {
		return
	}

	// Section 3: Name + Prefix + Node scope (Global default).
	renderProjectAddNamePrefixRow(c, tok, state, locale)
	renderProjectAddScopeRow(c, tok, state, false, locale, reduced)
}

func renderProjectAddNamePrefixRow(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	locale string,
) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(3).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			nameLbl := tok.Typography.Apply(ui.Text(c, wbText(locale, "项目名称", "Project name")), theme.TextLabel).
				TextColor(tok.Text.Primary)
			c.Key("wb-proj-form-name")
			input.Input(c, &state.Draft.Name, input.Options{
				Placeholder: wbText(locale, "例如 studio-app", "e.g. studio-app"),
				Invalid:     state.Draft.ErrorField == "name",
			}).LabelledBy(nameLbl).OnChange(func() {
				state.syncDraftNameChange()
			})
		})

		ui.Column(c).Width(projectsPrefixFieldWidth).Shrink(0).Gap(theme.SpaceMicro).Children(func() {
			prefixLbl := tok.Typography.Apply(ui.Text(c, wbText(locale, "前缀", "Prefix")), theme.TextLabel).
				TextColor(tok.Text.Primary)
			c.Key("wb-proj-form-prefix")
			input.Input(c, &state.Draft.Prefix, input.Options{
				Placeholder: wbText(locale, "自动", "Auto"),
			}).LabelledBy(prefixLbl).OnChange(func() {
				state.syncDraftPrefixChange()
			})
		})
	})
}

func renderProjectAddScopeRow(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	disableGlobal bool,
	locale string,
	reduced bool,
) {
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
		ui.Box(c).Width(projectsInlineLabelWidth).Shrink(0).Children(func() {
			tok.Typography.Apply(ui.Text(c, wbText(locale, "节点范围", "Node scope")), theme.TextLabel).
				TextColor(tok.Text.Secondary).SingleLine()
		})
		c.Key("wb-proj-form-scope")
		segmented.Segmented(c, &state.Draft.Scope, []segmented.SegmentOption{
			{
				ID:       string(projectScopeGlobal),
				Label:    wbText(locale, "全局节点", "Global"),
				Icon:     icons.Globe(),
				Disabled: disableGlobal,
			},
			{
				ID:    string(projectScopeSingleNode),
				Label: wbText(locale, "单节点", "Single-node"),
				Icon:  icons.Laptop(),
			},
		}, segmented.Options{
			Label:        wbText(locale, "节点范围", "Node scope"),
			Size:         button.Small,
			ReduceMotion: reduced,
			OnChange: func(id string) {
				state.syncDraftScopeChange(projectScope(id))
			},
		})
	})
}

func renderProjectAddInspectionStatus(
	c *ui.Context,
	tok theme.Tokens,
	insp nodeDirInspection,
	locale string,
	reduced bool,
) {
	switch insp.Kind {
	case dirInspectEmpty:
		return
	case dirInspectGitRepo:
		if canonID, _, okRemote := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL)); okRemote {
			c.Key("wb-proj-inspect-status")
			tag.Tag(c, wbText(locale,
				fmt.Sprintf("Git 仓库 · 已识别远端 (%s)", canonID),
				fmt.Sprintf("Git repo · remote detected (%s)", canonID)), tag.Options{
				Tone:         tag.TagSuccess,
				Variant:      tag.TagSubtle,
				Icon:         icons.GitBranch(),
				ReduceMotion: reduced,
			})
			return
		}
		if insp.Unborn {
			c.Key("wb-proj-inspect-status")
			tag.Tag(c, wbText(locale,
				"Git 仓库 · 尚无提交（首次提交后可建 Worktree）",
				"Git repo · no commits yet (commit once to use Worktrees)"), tag.Options{
				Tone:         tag.TagWarning,
				Variant:      tag.TagSubtle,
				Icon:         icons.TriangleAlert(),
				ReduceMotion: reduced,
			})
			return
		}
		c.Key("wb-proj-inspect-status")
		tag.Tag(c, wbText(locale,
			"Git 仓库 · 仅本地（支持本地 Worktree）",
			"Git repo · local only (local Worktrees supported)"), tag.Options{
			Tone:         tag.TagNeutral,
			Variant:      tag.TagSubtle,
			Icon:         icons.GitBranch(),
			ReduceMotion: reduced,
		})
	case dirInspectPlainFolder:
		c.Key("wb-proj-inspect-status")
		tag.Tag(c, wbText(locale, "普通文件夹", "Plain folder"), tag.Options{
			Tone:         tag.TagNeutral,
			Variant:      tag.TagSubtle,
			Icon:         icons.Folder(),
			ReduceMotion: reduced,
		})
	case dirInspectGitSubdir:
		c.Key("wb-proj-inspect-status")
		surface.Banner(c, surface.BannerOptions{
			Tone: surface.BannerInfo,
			Message: wbText(locale,
				"检测到仓库子目录，将按仓根注册："+insp.RepoRoot,
				"Subdirectory inside Git repo; will register repo root: "+insp.RepoRoot),
		})
	case dirInspectLinkedWorktree:
		c.Key("wb-proj-inspect-status")
		surface.Banner(c, surface.BannerOptions{
			Tone: surface.BannerInfo,
			Message: wbText(locale,
				"检测到已有 Worktree，将归并至主仓库："+insp.MainRepoRoot,
				"Linked Worktree detected; will consolidate to main repo: "+insp.MainRepoRoot),
		})
	case dirInspectUnsafe, dirInspectBareRepo:
		c.Key("wb-proj-inspect-status")
		surface.Banner(c, surface.BannerOptions{
			Tone:    surface.BannerDanger,
			Icon:    icons.TriangleAlert(),
			Message: insp.errorMessage(locale),
		})
	case dirInspectNotFound:
		c.Key("wb-proj-inspect-status")
		surface.Banner(c, surface.BannerOptions{
			Tone:    surface.BannerWarning,
			Icon:    icons.TriangleAlert(),
			Message: insp.errorMessage(locale),
		})
	}
}

func renderProjectAddDedupNotice(
	c *ui.Context,
	_ theme.Tokens,
	dedup projectDedupResult,
	nodeID string,
	locale string,
) {
	switch dedup.Kind {
	case projectDedupBindGlobal:
		c.Key("wb-proj-form-dedup-banner")
		surface.Banner(c, surface.BannerOptions{
			Tone: surface.BannerInfo,
			Message: wbText(locale,
				fmt.Sprintf("已存在全局项目「%s」，确认后将直接把 %s 绑定到该项目（不重复创建）", dedup.ProjectName, nodeID),
				fmt.Sprintf("Global project \"%s\" already exists; confirming will bind %s to it without creating a duplicate", dedup.ProjectName, nodeID)),
		})
	case projectDedupExactBinding:
		c.Key("wb-proj-form-dup-binding")
		surface.Banner(c, surface.BannerOptions{
			Tone:    surface.BannerDanger,
			Icon:    icons.TriangleAlert(),
			Message: formatDuplicateBindingError(dedup.ProjectName, locale),
		})
	case projectDedupNodeAlreadyBound:
		c.Key("wb-proj-form-node-bound")
		surface.Banner(c, surface.BannerOptions{
			Tone:    surface.BannerWarning,
			Icon:    icons.TriangleAlert(),
			Message: formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale),
		})
	}
}

func renderProjectRelinkDialog(
	c *ui.Context,
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
) {
	if state == nil {
		return
	}
	if !state.relinkOpen && state.relinkPicker != nil {
		state.closeRelink()
	}

	tok := theme.TokensOf(c)
	title := wbText(locale, "修改目录路径", "Change directory path")
	if state.relinkAllowNodePick {
		title = wbText(locale, "绑定自定义节点路径", "Bind custom node path")
	}

	c.Key("wb-proj-relink-dialog")
	surface.Dialog(c, &state.relinkOpen, surface.DialogOptions{
		Title: title,
		Icon:  icons.FolderOpen(),
		Width: projectsRelinkDialogWidth,
	}, func() {
		nodeOpts := projectNodeSelectOptions(nodes, locale)
		fs := state.ensureFS()
		nodeID := state.relinkNodeID
		if nodeID == "" {
			nodeID = defaultPreferredNodeID(nodes)
			state.relinkNodeID = nodeID
		}
		pickerState := state.ensureRelinkPicker(nodeID)
		projSlug := "project"
		if projects != nil {
			if p, ok := findProjectRecord(*projects, state.relinkProjectID); ok {
				projSlug = p.effectiveSlug()
			}
		}
		placeholder := joinNodeStylePath(fs.defaultStartPath(nodeID), projSlug, fs.styleForNode(nodeID))

		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				c.Key("wb-proj-relink-node")
				picker.Select(c, &state.relinkNodeID, nodeOpts, picker.SelectOptions{
					Label:       wbText(locale, "目标节点", "Target node"),
					Placeholder: wbText(locale, "选择节点", "Select node"),
					PopupWidth:  projectsNodePopupWidth,
					Disabled:    !state.relinkAllowNodePick,
					OnChange: func() {
						state.relinkError = ""
						state.resetRelinkPickerForNode(state.relinkNodeID)
						if state.DialogOpen && state.Draft.EditingID == state.relinkProjectID {
							if b, exists := state.Draft.pendingBindingForNode(state.relinkNodeID); exists && strings.TrimSpace(b.Path) != "" {
								state.relinkPath = b.Path
								return
							}
						} else if projects != nil {
							if p, ok := findProjectRecord(*projects, state.relinkProjectID); ok {
								if b, exists := p.bindingForNode(state.relinkNodeID); exists && strings.TrimSpace(b.Path) != "" {
									state.relinkPath = b.Path
									return
								}
							}
						}
						state.relinkPath = ""
					},
				}).Width(projectsNodeSelectWidth).Shrink(0)

				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					c.Key("wb-proj-relink-path-" + nodeID)
					pathpicker.PathInput(c, &state.relinkPath, pickerState, pathpicker.InputOptions{
						Label:       wbText(locale, "节点目录路径", "Node directory path"),
						DialogTitle: wbText(locale, "选择节点目录 · ", "Select node directory · ") + nodeID,
						Compact:     false,
						Invalid:     state.relinkError != "",
						OnChange: func(string) {
							state.relinkError = ""
						},
						Options: fs.pickerOptions(nodeID, pickerState, locale, reduced, placeholder, func(pathpicker.ConfirmEvent) {
							state.relinkError = ""
						}),
					})
				})
			})

			if state.relinkError != "" {
				tok.Typography.Apply(ui.Text(c, state.relinkError), theme.TextCaption).
					TextColor(tok.Status.Danger.Text)
			}
		})
	}, func() {
		c.Key("wb-proj-relink-cancel")
		button.Button(c, wbText(locale, "取消", "Cancel"), button.Options{
			Style: button.Style{
				Variant:      button.Neutral,
				Size:         button.Small,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			state.closeRelink()
		})

		c.Key("wb-proj-relink-save")
		button.Button(c, wbText(locale, "保存路径", "Save path"), button.Options{
			Style: button.Style{
				Variant:      button.Primary,
				Size:         button.Small,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			if updated, immediate, ok := state.saveRelink(projects, nodes, locale); ok && immediate && onSaved != nil {
				onSaved(updated)
			}
		})
	}, &state.relinkScroll)
}
