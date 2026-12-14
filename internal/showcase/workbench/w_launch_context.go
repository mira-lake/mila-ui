package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Picker selections are also changed by the project manager and by other
// pickers. Follow only the committed ID, keeping search and focus local.
func (f *launchForm) selection(s *State, id *string) *ui.Signal[string] {
	selected := ui.NewSignal(*id)
	ui.Watch(func() string {
		f.observe(s)
		return *id
	}, func(next, _ string) {
		if selected.Peek() != next {
			selected.Set(next)
		}
	})
	return selected
}

func (s *State) renderLaunchContextBar(f *launchForm, locale string, reduced bool) {
	ns := &s.newSession
	row := style.Of(style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight), style.Wrap(true))
	ui.Column().Key("wb-launch-ctx-col").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Key("wb-launch-ctx-row").Style(row, style.Width(style.Fill)).Children(func() {
			ui.Row().Key("wb-launch-ctx-where").Style(row).Children(func() {
				s.renderLaunchLocation(f, locale, reduced)
			})
			ui.Box().Style(style.Grow(1), style.MinWidth(theme.SpaceTight))
			ui.Row().Key("wb-launch-ctx-how").Style(style.MinWidth(0), style.NoShrink(true), style.Align(style.Center)).Children(func() {
				f.mode.render(locale, reduced, func(mode, kind string) {
					if f.editable(s) {
						ns.launchMode, ns.cliKind = mode, kind
					}
				})
			})
		})

		// Starting another branch draft retires the previous editor's undo stack.
		ui.DynamicOn(func() launchBranchOwner {
			f.observe(s)
			return ns.branchOwner(s.projectRecords)
		}, func(owner launchBranchOwner) {
			if owner.project != "" {
				s.renderLaunchBranch(f, owner, locale, reduced)
			}
		})
	})
}

func (s *State) renderLaunchLocation(f *launchForm, locale string, reduced bool) {
	ns := &s.newSession
	project := f.selection(s, &ns.projectID)
	wbWithReduced(reduced, func() {
		picker.Select(project, func() []picker.SelectOption {
			s.observeWorkspace()
			return s.launchProjectSelectOptions(locale)
		}, picker.SelectOptions{
			Variant: picker.SelectMinimal, PopupSearch: true, Query: f.query, PopupWidth: 260,
			Label:             wbProp(locale, "项目", "Project"),
			Placeholder:       wbProp(locale, "选择项目", "Select project"),
			SearchPlaceholder: wbProp(locale, "搜索项目…", "Search projects…"),
			OnChange: func() {
				if !f.editable(s) {
					return
				}
				if project.Peek() == launchProjectActionNew {
					project.Set(ns.projectID)
					ns.selectCreatedProject = true
					s.openNewProjectDialog(locale)
					s.workspaceChanged()
					return
				}
				ns.projectID = project.Peek()
				s.onLaunchProjectChanged(locale)
				f.changed()
			},
		}).Key("wb-launch-project")
	})

	readProject := func() *projectRecord {
		f.observe(s)
		proj, _ := findProjectRecord(s.projectRecords, ns.projectID)
		return proj
	}
	ui.DynamicOn(func() projectScope {
		if proj := readProject(); proj != nil {
			return proj.Scope
		}
		return ""
	}, func(scope projectScope) {
		switch scope {
		case "":
			return
		case projectScopeSingleNode:
			node := ui.NewMemo(func() string {
				proj := readProject()
				if ns.nodeID == "" && proj != nil {
					return proj.PinnedNodeID
				}
				return ns.nodeID
			})
			wbWithReduced(reduced, func() {
				tag.Tag(func() string { return node.Get() + " · " + wbText(locale, "单节点", "Single-node") }, tag.Options{
					Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle,
					Icon: func() *ui.SVG { return nodeHostIcon(node.Get()) },
				}).Key("wb-launch-node-locked").Tooltip(wbText(locale, "该项目绑定到单节点，不可跨节点切换", "Bound strictly to this single node"))
			})
		default:
			node := f.selection(s, &ns.nodeID)
			wbWithReduced(reduced, func() {
				picker.Select(node, func() []picker.SelectOption {
					if proj := readProject(); proj != nil {
						return s.launchNodeOptions(*proj, locale)
					}
					return nil
				}, picker.SelectOptions{
					Variant: picker.SelectMinimal, PopupWidth: 280,
					Label:       wbProp(locale, "服务器", "Node"),
					Placeholder: wbProp(locale, "选择节点", "Select node"),
					OnChange: func() {
						if f.editable(s) {
							ns.nodeID = node.Peek()
							s.onLaunchNodeChanged(locale)
							f.changed()
						}
					},
				}).Key("wb-launch-node")
			})
		}
	})
	ui.Show(func() bool {
		proj := readProject()
		return proj != nil && proj.Kind == projectKindGit
	}, func() {
		target := f.selection(s, &ns.worktreeTarget)
		wbWithReduced(reduced, func() {
			picker.Select(target, func() []picker.SelectOption {
				if proj := readProject(); proj != nil {
					return s.launchWorktreeOptions(*proj, locale)
				}
				return nil
			}, picker.SelectOptions{
				Variant: picker.SelectMinimal, PopupWidth: 280, Label: prop.Str("Worktree"), Placeholder: prop.Str("Worktree"),
				OnChange: func() {
					if f.editable(s) {
						ns.worktreeTarget = target.Peek()
						s.onLaunchWorktreeChanged(locale)
						f.changed()
					}
				},
			}).Disabled(func() bool {
				proj := readProject()
				return proj == nil || proj.Kind != projectKindGit || projectNodeUnborn(*proj, ns.nodeID)
			}).Key("wb-launch-worktree")
		})
	})
}

type launchBranchOwner struct {
	project, node string
	seq           int
}

func (ns *newSessionState) branchOwner(records []projectRecord) launchBranchOwner {
	if ns.worktreeTarget == launchWorktreeNew {
		if p, ok := findProjectRecord(records, ns.projectID); ok && p.Kind == projectKindGit && !projectNodeUnborn(*p, ns.nodeID) {
			return launchBranchOwner{p.ID, ns.nodeID, ns.newWorktreeAutoSeq}
		}
	}
	return launchBranchOwner{}
}

func (s *State) renderLaunchBranch(f *launchForm, owner launchBranchOwner, locale string, reduced bool) {
	ns := &s.newSession
	proj, _ := findProjectRecord(s.projectRecords, owner.project)
	prefix := normalizeProjectPrefix(proj.Prefix, proj.Name)
	auto := ui.NewMemo(func() string {
		s.observeWorkspace()
		if current, ok := findProjectRecord(s.projectRecords, owner.project); ok {
			return s.uniqueAutoWorktreeBranch(*current, owner.node)
		}
		return ""
	})
	current := func() bool { return f.editable(s) && ns.branchOwner(s.projectRecords) == owner }
	tokens := theme.TokensOf()
	secondary := wbSecondaryText(tokens)
	caption := style.Of(theme.TextRoleStyle(theme.TextCaption), style.SingleLine(true), style.NoShrink(true))
	ui.Row().Key("wb-launch-new-wt-bar").Style(style.Width(style.Fill), style.MinWidth(0),
		style.Align(style.Center), style.Gap(theme.SpaceTight), style.Wrap(true),
		style.Padding(theme.SpaceTight, theme.SpaceControl), style.Dynamic(func() style.Attr {
			tok := tokens.Get()
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Raised), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
		})).Children(func() {
		ui.Icon(icons.GitBranchPlus()).Style(style.Size(theme.IconSmall), secondary, style.NoShrink(true)).AccessHidden(true)
		ui.Text(wbText(locale, "新建分支", "New branch")).Style(caption, secondary)
		ui.Box().Style(style.Width(launchNewWorktreeInputWidth), style.MinWidth(160)).Children(func() {
			input.AutoValue(ui.NewSignal(ns.newWorktreeName), input.AutoValueOptions{
				Label:       wbProp(locale, "分支名", "Branch name"),
				AutoValue:   auto.Get,
				BadgeLabel:  wbProp(locale, "随机", "Auto"),
				SeedText:    prop.Str(prefix + "-"),
				Placeholder: auto.Get,
				ResetLabel:  wbProp(locale, "恢复随机分支名", "Reset to auto branch"),
				Size:        button.Compact, Monospace: true,
				OnChange: func(value string) {
					if current() {
						ns.newWorktreeName = value
						if ns.launchError != "" {
							ns.launchError = ""
							f.changed()
						}
					}
				},
			}).Key("wb-launch-new-wt-name")
		})
		ui.Text(wbText(locale, "基准", "Base")).Style(caption, wbMutedText(tokens))
		base := f.selection(s, &ns.newWorktreeBase)
		wbWithReduced(reduced, func() {
			picker.Select(base, func() []picker.SelectOption {
				s.observeWorkspace()
				if p, ok := findProjectRecord(s.projectRecords, owner.project); ok {
					_, sources := p.versionDriftSummary(owner.node, locale)
					return launchBaselineOptions(*p, owner.node, locale, sources)
				}
				return nil
			}, picker.SelectOptions{
				Variant: picker.SelectMinimal, PopupWidth: 260,
				Label: wbProp(locale, "Worktree 基准", "Worktree baseline"),
				OnChange: func() {
					if current() {
						ns.newWorktreeBase = base.Peek()
						f.changed()
					}
				},
			}).Key("wb-launch-new-wt-base")
		})
		ui.Box().Style(style.Grow(1), style.MinWidth(0))
		cancel := wbText(locale, "取消新建 Worktree", "Cancel new Worktree")
		action := button.IconButton(cancel, icons.X(), button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).Key("wb-launch-new-wt-cancel").Tooltip(cancel)
		onLaunchClick(action, func() {
			if current() {
				ns.worktreeTarget = launchWorktreeMain
				f.changed()
			}
		})
	})
}

func (s *State) launchProjectSelectOptions(locale string) []picker.SelectOption {
	projOpts := make([]picker.SelectOption, 0, len(s.projectRecords)+1)
	grpProjects := wbText(locale, "项目", "Projects")
	for _, p := range s.projectRecords {
		icon := icons.Folder()
		if p.Kind == projectKindGit {
			icon = icons.GitBranch()
		}
		projOpts = append(projOpts, picker.SelectOption{
			ID:    p.ID,
			Label: p.Name,
			Group: grpProjects,
			Meta:  p.Prefix,
			Icon:  icon,
		})
	}
	projOpts = append(projOpts, picker.SelectOption{
		ID:    launchProjectActionNew,
		Label: wbText(locale, "+ 新增项目", "+ New project"),
		Group: wbText(locale, "操作", "Actions"),
		Icon:  icons.Plus(),
	})
	return projOpts
}

func (s *State) launchNodeOptions(proj projectRecord, locale string) []picker.SelectOption {
	ready, onDemand := proj.availableNodes(s.nodes)
	nodeOpts := make([]picker.SelectOption, 0, len(ready)+len(onDemand))
	grpReady := wbText(locale, "已就绪节点", "Ready nodes")
	for _, n := range ready {
		meta := ""
		if b, ok := proj.bindingForNode(n.ID); ok {
			meta = formatNodeDelta(b.AheadOfRemote, b.BehindRemote)
		}
		nodeOpts = append(nodeOpts, picker.SelectOption{
			ID:    n.ID,
			Label: n.ID,
			Group: grpReady,
			Meta:  meta,
			Icon:  nodeHostIcon(n.ID),
		})
	}
	grpOnDemand := wbText(locale, "其他在线节点 · 首次自动拉取", "Other online nodes · Auto-clone")
	for _, n := range onDemand {
		nodeOpts = append(nodeOpts, picker.SelectOption{
			ID:    n.ID,
			Label: n.ID,
			Group: grpOnDemand,
			Meta:  joinNodeWorkspacePath(n.DefaultRoot, proj.effectiveSlug()),
			Icon:  nodeHostIcon(n.ID),
		})
	}
	return nodeOpts
}

func (s *State) launchWorktreeOptions(proj projectRecord, locale string) []picker.SelectOption {
	ns := &s.newSession
	defaultBranch := projectDefaultBranchOnNode(proj, ns.nodeID)
	mainMeta := ""
	if proj.Scope == projectScopeGlobal && !projectNodeMaterialized(proj, ns.nodeID) {
		mainMeta = wbText(locale, "首次自动拉取", "Auto-clone")
	}
	grpExisting := wbText(locale, "当前目录与已有 Worktree", "Current & existing Worktrees")
	existingWTs := s.existingNonMainWorktrees(proj, ns.nodeID)
	wtOpts := make([]picker.SelectOption, 0, len(existingWTs)+2)
	wtOpts = append(wtOpts, picker.SelectOption{
		ID:    launchWorktreeMain,
		Label: wbText(locale, "主目录 · "+defaultBranch, "Main directory · "+defaultBranch),
		Group: grpExisting,
		Meta:  mainMeta,
		Icon:  icons.FolderGit2(),
	})
	for _, wt := range existingWTs {
		branchLabel := wt.Branch
		if branchLabel == "" {
			branchLabel = wt.Name
		}
		wtOpts = append(wtOpts, picker.SelectOption{
			ID:    wt.ID,
			Label: branchLabel,
			Group: grpExisting,
			Icon:  icons.GitBranch(),
		})
	}
	wtOpts = append(wtOpts, picker.SelectOption{
		ID:    launchWorktreeNew,
		Label: wbText(locale, "+ 从分支新建 Worktree…", "+ New Worktree from branch…"),
		Group: wbText(locale, "新建 Worktree", "New Worktree"),
		Icon:  icons.GitBranchPlus(),
	})
	return wtOpts
}
