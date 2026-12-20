package workbench

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"github.com/mira-lake/mila-ui/ui/undobutton"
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
	if strings.Contains(lower, "pc") || strings.Contains(lower, "desk") || strings.Contains(lower, "mac") || strings.Contains(lower, "laptop") || strings.Contains(lower, "workstation") {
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
	return ui.Column().Style(s.Size(s.Fill, s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.DynamicOn(state.editOwner, func(owner *ui.ScrollState) {
			if owner != nil {
				renderProjectConfigView(state, projects, nodes, locale, reduced, actions.OnSaved, actions.OnRemoved)
				return
			}
			renderProjectCollection(state, projects, nodes, locale, reduced, actions)
			if !actions.ExternalDialog {
				renderProjectAddDialog(state, projects, nodes, locale, reduced, actions.OnSaved)
			}
		})
		if !actions.ExternalDialog {
			renderProjectRelinkDialog(state, projects, nodes, locale, reduced, actions.OnSaved)
		}
	})
}

func renderProjectCollection(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	actions projectManagerActions,
) {
	query := ui.NewSignal(state.Query)
	scope := ui.NewSignal(state.effectiveFilterScope())
	var rows *ui.Signal[uint64]
	// TreeTable owns expansion, sorting and selection. Replace its data only
	// when the cached projection changes, including a finished undo receipt.
	wbWatchChange(func() {
		state.observeRecords()
		query.Get()
		scope.Get()
		for id := range state.HideUndoTarget {
			st := state.HideUndos[id]
			st.Phase()
			st.Settled()
		}
	}, func() {
		state.Query, state.filterScope = query.Peek(), scope.Peek()
		list := projectList(projects)
		state.pruneHideUndos(list)
		if state.syncTree(list, locale) {
			bumpRev(rows)
		}
	})
	rows = ui.NewSignal[uint64](0)
	title := wbText(locale, "项目管理", "Projects")
	columns := []ui.TableColumn{
		{ID: "name", Title: wbText(locale, "项目", "Project"), MinWidth: 210, Sortable: true},
		{ID: "scope", Title: wbText(locale, "范围", "Scope"), Width: 116, Align: s.Start, Sortable: true},
		{ID: "sync", Title: wbText(locale, "同步状态", "Sync"), Width: 144, Align: s.Start, Sortable: true},
		{ID: "worktrees", Title: wbText(locale, "Worktree", "Worktrees"), Width: 84, Align: s.End, Sortable: true},
		{ID: "actions", Title: wbText(locale, "操作", "Actions"), Width: 120, Align: s.End},
	}

	type emptyState struct {
		icon          *ui.SVG
		title, action string
	}
	empty := ui.NewMemoFunc(func() *emptyState {
		rows.Get()
		switch {
		case len(projectList(projects)) == 0:
			return &emptyState{icons.Folder(), wbText(locale, "工作台尚未登记任何项目", "No projects registered"), wbText(locale, "新增项目", "New project")}
		case state.filterScope == projectFilterHidden && strings.TrimSpace(state.Query) == "":
			return &emptyState{icons.EyeOff(), wbText(locale, "没有已隐藏的项目", "No hidden projects"), wbText(locale, "查看全部", "Show all")}
		default:
			return &emptyState{icons.Folder(), wbText(locale, "没有匹配当前筛选条件的项目", "No projects match the current filter"), wbText(locale, "重置筛选", "Reset filter")}
		}
	}, func(a, b *emptyState) bool { return *a == *b })
	headerActions := func() {
		wbWithReduced(reduced, func() {
			segmented.Segmented(scope, []segmented.SegmentOption{
				{ID: projectFilterAll, Label: wbText(locale, "全部", "All")},
				{ID: projectFilterGlobal, Label: wbText(locale, "全局", "Global")},
				{ID: projectFilterSingle, Label: wbText(locale, "单节点", "Single")},
				{ID: projectFilterHidden, Label: wbText(locale, "已隐藏", "Hidden")},
			}, segmented.Options{
				Label: wbProp(locale, "筛选范围", "Filter scope"),
				Size:  button.Small,
			})
		}, s.NoShrink(true))

		addButton := button.Button(wbText(locale, "新增项目", "New project"), button.Options{
			Style: button.Style{
				Variant: button.Primary,
				Size:    button.Small,
			},
			Icon: icons.Plus,
		})
		onProjectClick(addButton, func() {
			state.openNewDialog(nodes)
		})

		if actions.OnClose != nil {
			closeLabel := wbText(locale, "关闭", "Close")

			closeButton := button.IconButton(closeLabel, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			})
			onProjectClick(closeButton, actions.OnClose)
			// Save and Close can share a position. Let the table finish mounting
			// before a stationary pointer can open a tooltip on the new header.
			inView := closeButton.InView(ui.InViewOptions{})
			closeButton.Tooltip(func() string {
				if !inView.Get() {
					return ""
				}
				return wbText(locale, "关闭项目管理", "Close projects")
			})
		}

		if actions.Trailing != nil {
			actions.Trailing()
		}
	}

	wbWithReduced(reduced, func() {
		treetable.CollectionView(state.tree, columns, func(id string, col int) {
			if col == 4 {
				renderProjectActionsCell(state, projects, id, rows, nodes, locale, reduced, actions)
				return
			}
			ui.DynamicOn(func() *projectRecord {
				rows.Get()
				return state.rows[id].project
			}, func(p *projectRecord) {
				if p == nil {
					return
				}
				meta := state.rows[id]
				switch col {
				case 0:
					renderProjectNameCell(meta, locale)
				case 1:
					renderProjectScopeCell(meta, locale)
				case 2:
					renderProjectSyncCell(meta, locale)
				case 3:
					renderProjectWorktreesCell(meta)
				}
			})
		}, treetable.CollectionOptions{
			Title:             prop.Str(title),
			Subtitle:          func() string { rows.Get(); return formatProjectsSubtitle(projectList(projects), locale) },
			MaxWidth:          projectsCollectionMaxWidth,
			Boxed:             false,
			Query:             query,
			SearchPlaceholder: wbProp(locale, "筛选项目…", "Filter projects…"),
			SearchLabel:       wbProp(locale, "搜索项目", "Search projects"),
			SearchWidth:       projectsCollectionSearchW,
			HeaderActions:     headerActions,
			Tree: treetable.Options{
				RetainCells:           true,
				Label:                 prop.Str(title),
				ExpandMode:            treetable.ExpandOnChevronOrDoubleClick,
				Borderless:            true,
				HideSortColumnSurface: true,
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
			Empty:            func() bool { rows.Get(); return len(state.rows) == 0 },
			EmptyIcon:        func() *ui.SVG { return empty.Get().icon },
			EmptyTitle:       func() string { return empty.Get().title },
			EmptyActionLabel: func() string { return empty.Get().action },
			OnEmptyAction: func() {
				if len(projectList(projects)) == 0 {
					state.openNewDialog(nodes)
					return
				}
				query.Set("")
				scope.Set(projectFilterAll)
			},
		})
	}, s.Width(s.Fill), s.MinWidth(0))
}

func renderProjectNameCell(meta projectTreeRowMeta, locale string) {
	if meta.kind == projectTreeRowNode {
		b := meta.binding
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
			tag.Tag(b.NodeID, tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Variant:    tag.Subtle,
				Size:       tag.Micro,
				Monospace:  true,
				Borderless: true,
			})
			ui.Text(b.Path).Style(s.Grow(1), s.MinWidth(0), wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.Ellipsis("…")).Tooltip(b.Path)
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

	row := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight))
	if tip != "" {
		row.Tooltip(tip)
	}
	row.Children(func() {
		kindIcon := icons.Folder()
		if proj.Kind == projectKindGit {
			kindIcon = icons.GitBranch()
		}
		ui.Icon(kindIcon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), wbStyle(wbRecipeSecondaryInk)).AccessHidden(true)
		ui.Text(proj.Name).Style(s.MinWidth(0), wbStyle(wbRecipePrimaryLabel), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"))

		if proj.Prefix != "" {
			tag.Tag(proj.Prefix, tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Variant:    tag.Subtle,
				Size:       tag.Micro,
				Monospace:  true,
				Borderless: true,
			})
		}

		if proj.Hidden {
			tag.Tag(wbText(locale, "已隐藏", "Hidden"), tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Variant:    tag.Subtle,
				Size:       tag.Micro,
				Borderless: true,
			})
		}
	})
}

func renderProjectScopeCell(meta projectTreeRowMeta, locale string) {
	if meta.kind == projectTreeRowNode {
		if meta.binding.CustomPath {
			ui.Text(wbText(locale, "自定义目录", "Custom")).
				Style(wbStyle(wbRecipeMutedCaption), s.SingleLine(true))
		}
		return
	}
	if meta.project == nil {
		return
	}
	proj := *meta.project

	if proj.Scope == projectScopeGlobal {
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Icon(icons.Globe()).Style(s.Width(13), s.Height(13), s.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
			label := wbText(locale,
				fmt.Sprintf("全局 · %d 节点", meta.materializedCount),
				fmt.Sprintf("Global · %d", meta.materializedCount))
			ui.Text(label).Style(wbStyle(wbRecipeSecondaryCaption), s.FontFeatures("tnum"), s.SingleLine(true))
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
	ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Icon(nodeHostIcon(nodeID)).Style(s.Width(13), s.Height(13), s.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
		ui.Text(nodeID).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeSecondaryCaption), s.SingleLine(true))
	})
}

func renderProjectSyncCell(meta projectTreeRowMeta, locale string) {
	if meta.project == nil {
		return
	}
	proj := *meta.project

	if proj.Kind != projectKindGit {
		if meta.kind == projectTreeRowProject {
			ui.Text(wbText(locale, "普通目录", "Plain folder")).
				Style(wbStyle(wbRecipeMutedCaption), s.SingleLine(true))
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
		statusStyle := wbStyle(wbRecipeMutedCaption)
		if warn {
			statusStyle = wbStyle(wbRecipeWarningCaption)
		}
		ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(branch).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.NoShrink(true))
			ui.Text(statusText).Style(statusStyle, s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"))
		})
		return
	}

	if proj.Scope == projectScopeGlobal {
		if summary := formatGlobalDriftCompact(proj, locale); summary != "" {
			el := ui.Text(summary).Style(wbStyle(wbRecipeWarningCaption), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"))
			if tip := formatProjectDriftBannerText(proj, locale); tip != "" {
				el.Tooltip(tip)
			}
			return
		}
		synced := wbText(locale, "已同步 · ", "In sync · ") + proj.defaultBranchName()
		ui.Text(synced).Style(wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.Ellipsis("…"))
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
	ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(branch).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.NoShrink(true))

		if ok && primary.Unborn {
			ui.Text(wbText(locale, "尚无提交", "No commits")).Style(wbStyle(wbRecipeWarningCaption), s.SingleLine(true))
		} else if delta != "" {
			ui.Text(delta).Style(wbStyle(wbRecipeWarningCaption), s.FontFeatures("tnum"), s.SingleLine(true))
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

func renderProjectWorktreesCell(meta projectTreeRowMeta) {
	if meta.project == nil || meta.project.Kind != projectKindGit {
		ui.Text("—").Style(wbStyle(wbRecipeMutedCaption), s.SingleLine(true))
		return
	}
	cellStyle := wbStyle(wbRecipeSecondaryCaption)
	if meta.kind == projectTreeRowNode {
		cellStyle = wbStyle(wbRecipeMutedCaption)
	}
	ui.Text(strconv.Itoa(meta.worktreeCount)).
		Style(cellStyle, s.FontFeatures("tnum"), s.SingleLine(true))
}

func renderProjectActionsCell(
	state *projectManagerState,
	projects *[]projectRecord,
	id string,
	rows *ui.Signal[uint64],
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	actions projectManagerActions,
) {
	meta := state.rows[id]
	if meta.project == nil {
		return
	}
	projID := meta.project.ID
	current := func() *projectRecord {
		p, _ := findProjectRecord(projectList(projects), projID)
		return p
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
		if meta.kind == projectTreeRowNode {
			nodeID := meta.binding.NodeID
			relinkTip := wbText(locale, "修改目录路径 · "+nodeID, "Change directory path · "+nodeID)
			relink := button.IconButton(relinkTip, icons.FolderOpen(), button.Style{
				Variant: button.Quiet, Size: button.Small,
			})
			onProjectClick(relink, func() {
				if p := current(); p != nil {
					if b, ok := p.bindingForNode(nodeID); ok {
						state.openRelinkDialog(*p, nodeID, b.Path, false, nodes)
					}
				}
			})
			blocked := ui.NewMemo(func() string {
				rows.Get()
				return state.detachReason(projID, nodeID)
			})
			unbindTip := func() string {
				label := wbText(locale, "解绑节点 · "+nodeID, "Unbind node · "+nodeID)
				if reason := blocked.Get(); reason != "" {
					return label + " · " + reason
				}
				return label
			}
			unbind := button.IconButton(unbindTip, icons.Unlink(), button.Style{
				Variant: button.Quiet, Size: button.Small,
			}).Disabled(func() bool {
				rows.Get()
				return state.rows[id].materializedCount <= 1 || blocked.Get() != ""
			})
			onProjectClick(unbind, func() {
				if state.unbindProjectNode(projects, projID, nodeID) {
					if p := current(); p != nil && actions.OnSaved != nil {
						actions.OnSaved(p.clone())
					}
					state.recordsChanged()
				}
			})
			return
		}
		name := func() string {
			rows.Get()
			if p := state.rows[id].project; p != nil {
				return p.Name
			}
			return ""
		}
		configTip := func() string { n := name(); return wbText(locale, "配置项目 · "+n, "Configure project · "+n) }
		configure := button.IconButton(configTip, icons.SlidersHorizontal(), button.Style{
			Variant: button.Quiet, Size: button.Small,
		})
		onProjectClick(configure, func() {
			if p := current(); p != nil {
				state.openEditDialog(*p, nodes)
			}
		})
		st := state.hideUndoState(projID)
		target := ui.NewMemo(func() bool {
			rows.Get()
			if keep, hidden := state.keepRowForHideUndo(projID); keep {
				return hidden
			}
			p := state.rows[id].project
			return p != nil && !p.Hidden
		})
		ui.Watch(func() int { return int(st.Phase()) }, func(phase, _ int) {
			switch undobutton.Phase(phase) {
			case undobutton.Pending:
				if state.HideUndoTarget == nil {
					state.HideUndoTarget = make(map[string]bool)
				}
				state.HideUndoTarget[projID] = target.Peek()
			case undobutton.Idle, undobutton.Failed:
				delete(state.HideUndoTarget, projID)
			}
		})
		label := func() string {
			n := name()
			if target.Get() {
				return wbText(locale, "在侧栏隐藏 · "+n, "Hide in sidebar · "+n)
			}
			return wbText(locale, "恢复到侧栏 · "+n, "Restore to sidebar · "+n)
		}
		undobutton.Button(st, label, undobutton.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
			Icon: func() *ui.SVG {
				if target.Get() {
					return icons.EyeOff()
				}
				return icons.Eye()
			},
			UndoLabel: func() string { return wbText(locale, "撤销", "Undo") + " · " + name() },
			SuccessLabel: func() string {
				if target.Get() {
					return wbText(locale, "已隐藏", "Hidden") + " · " + name()
				}
				return wbText(locale, "已恢复", "Restored") + " · " + name()
			},
			OnCommit: func(ticket uint64) {
				hidden, ok := state.HideUndoTarget[projID]
				p := current()
				if !ok || p == nil || p.Hidden == hidden {
					st.Reset()
					return
				}
				if st.Complete(ticket, nil) && setProjectHiddenByID(projects, projID, hidden) {
					if actions.OnToggleHidden != nil {
						actions.OnToggleHidden(projID, hidden)
					}
					state.recordsChanged()
				}
			},
		})
	})
}
