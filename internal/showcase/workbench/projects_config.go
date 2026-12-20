package workbench

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	projectsConfigFallbackWidth float32 = 760
	projectsConfigPageMaxWidth  float32 = 740
	projectsConfigNavRailWidth  float32 = 164
	projectsConfigNavBreakpoint float32 = 680
	projectsConfigBranchWidth   float32 = 168
	projectsConfigKeepNodeW     float32 = 164
	projectsConfigKeepNodePopW  float32 = 264
	projectsConfigScopePickerW  float32 = 192
	projectsConfigScopePopupW   float32 = 256
	projectsConfigPolicyW       float32 = 104
	projectsConfigPolicyPopupW  float32 = 148
	projectsConfigTimeoutWidth  float32 = 96
	projectsConfigTimeoutPopupW float32 = 132
	projectsConfigQANameWidth   float32 = 148
)

type projectConfig struct {
	*projectForm
	kind            *ui.Signal[string]
	keep, nodeScope *ui.Signal[string]
	bindings        ui.Reader[*[]projectNodeBinding]
	automation      *ui.Signal[uint64]
	reset           *ui.Signal[uint64]
}

func newProjectConfig(state *projectManagerState, projects *[]projectRecord, nodes []nodeHostInfo, locale string, reduced bool) *projectConfig {
	d := &state.Draft
	return &projectConfig{
		projectForm: newProjectForm(state, projects, nodes, locale, reduced),
		kind:        ui.NewSignal(string(d.Kind)),
		keep:        ui.NewSignal(d.KeepNodeID),
		nodeScope:   ui.NewSignal(d.ConfigNodeScope),
		automation:  ui.NewSignal[uint64](0),
		reset:       ui.NewSignal(uint64(0)),
		bindings: ui.NewMemoFunc(func() *[]projectNodeBinding {
			state.observe()
			return new(configBoundNodes(state, projects))
		}, func(left, right *[]projectNodeBinding) bool {
			a, b := *left, *right
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i].NodeID != b[i].NodeID || a[i].Path != b[i].Path || a[i].CustomPath != b[i].CustomPath {
					return false
				}
			}
			return true
		}),
	}
}

func (f *projectConfig) title() string {
	if title := strings.TrimSpace(f.name.Get()); title != "" {
		return title
	}
	f.observeRecords()
	if p, ok := findProjectRecord(projectList(f.projects), f.Draft.EditingID); ok && strings.TrimSpace(p.Name) != "" {
		return strings.TrimSpace(p.Name)
	}
	return wbText(f.locale, "配置项目", "Configure project")
}

func (f *projectConfig) scopeLabel() string {
	bound := *f.bindings.Get()
	if projectScope(f.scope.Get()) == projectScopeGlobal {
		return wbText(f.locale, fmt.Sprintf("全局 · %d 节点", len(bound)), fmt.Sprintf("Global · %d nodes", len(bound)))
	}
	if len(bound) == 1 && bound[0].NodeID != "" {
		return bound[0].NodeID
	}
	return wbText(f.locale, "单节点", "Single-node")
}

func (f *projectConfig) saveLabel() string { return wbText(f.locale, "保存更改", "Save changes") }

func renderProjectConfigView(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
	onRemoved func(string),
) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	f := newProjectConfig(state, projects, nodes, locale, reduced)
	return ui.Column().Style(s.Size(s.Fill, s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.MaxWidth(projectsCollectionMaxWidth), s.MinWidth(0), s.MinHeight(0),
			s.Padding(theme.SpaceSection, theme.SpaceSection, theme.SpaceControl, theme.SpaceSection), s.Gap(theme.SpaceSection)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				BackLabel: wbProp(locale, "项目管理", "Projects"), OnBack: f.cancel,
				Title: f.title, Divider: true,
				ContextSlot: func() {
					wbWithReduced(reduced, func() {
						tag.Tag(f.scopeLabel, tag.Options{Tone: func() tag.Tone { return tag.Neutral }, Variant: tag.Subtle})
					})
				},
				Actions: func() { f.actions(f.saveLabel, onSaved) },
			})
			f.sections(true, onRemoved)
		})
	})
}

func renderProjectConfigDialog(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
	onRemoved func(string),
) {
	f := newProjectConfig(state, projects, nodes, locale, reduced)
	surface.Dialog(ui.NewSignal(true), surface.DialogOptions{
		Title: f.title, Icon: icons.SlidersHorizontal(), Width: projectsConfigFallbackWidth, OnDismiss: f.cancel,
	}, func() { f.sections(false, onRemoved) }, func() { f.actions(f.saveLabel, onSaved) }, f.owner)
}

func (f *projectConfig) sections(fillHeight bool, onRemoved func(string)) {
	locale := f.locale
	subOpts := settings.SubNavOptions{
		Label:       wbProp(locale, "项目配置分区", "Project configuration sections"),
		Orientation: settings.SubNavAuto, VerticalBreakpoint: projectsConfigNavBreakpoint, RailWidth: projectsConfigNavRailWidth,
		FillHeight: fillHeight,
		OnChange: func(id string) {
			if !f.current() {
				return
			}
			f.Draft.ConfigTab = id
			f.nodeScope.Set(f.Draft.ConfigNodeScope)
			f.Draft.clearInlineInputs()
		},
	}
	wrap := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
	if fillHeight {
		subOpts.Scroll = f.owner
		wrap.Style(s.Grow(1), s.MinHeight(0))
	}
	wrap.Children(func() {
		ui.Show(func() bool { return f.message.Get() != "" }, func() {
			surface.Banner(surface.BannerOptions{Tone: wbBannerTone(surface.BannerDanger), Icon: icons.TriangleAlert, Message: f.message.Get})
		})
		var navWrapAttrs []s.Attr
		navWrapAttrs = append(navWrapAttrs, s.Width(s.Fill), s.MinWidth(0))
		if fillHeight {
			navWrapAttrs = append(navWrapAttrs, s.Grow(1), s.MinHeight(0))
		}
		wbWithReduced(f.reduced, func() {
			nav := settings.SubNavLayout(f.tab, f.navItems, subOpts, func(activeID string) {
				settings.Page(settings.PageOptions{MaxWidth: projectsConfigPageMaxWidth, Gap: 20}, func() {
					switch activeID {
					case projectConfigTabCarryOver, projectConfigTabHooks:
						f.automationSection(activeID)
					default:
						f.general(onRemoved)
					}
				})
			})
			if fillHeight {
				nav.Style(s.Grow(1), s.MinHeight(0))
			}
		}, navWrapAttrs...)
	})
}

func configBoundNodes(state *projectManagerState, projects *[]projectRecord) []projectNodeBinding {
	d := &state.Draft
	bound := d.materializedPendingBindings()
	if len(d.PendingBindings) == 0 {
		state.observeRecords()
		if proj, ok := findProjectRecord(projectList(projects), d.EditingID); ok {
			bound = proj.materializedBindings()
		}
	}
	if len(bound) == 0 && d.NodeID != "" && strings.TrimSpace(d.Path) != "" {
		return []projectNodeBinding{{NodeID: d.NodeID, Path: d.Path, Materialized: true}}
	}
	return bound
}

func (f *projectConfig) navItems() []settings.SubNavItem {
	f.automation.Get()
	f.scope.Get()
	state, locale := f.projectManagerState, f.locale
	carryCount := len(state.Draft.Automation.Symlinks) + len(state.Draft.Automation.CopyPatterns)
	hooksCount := len(state.Draft.Automation.QuickActions)
	if strings.TrimSpace(state.Draft.Automation.Hooks.SetupCommand) != "" {
		hooksCount++
	}
	if strings.TrimSpace(state.Draft.Automation.Hooks.TeardownCommand) != "" {
		hooksCount++
	}
	carryMod, hooksMod := configNodeOverrideFlags(state)

	carryBadge := ""
	if carryCount > 0 {
		carryBadge = strconv.Itoa(carryCount)
	}
	hooksBadge := ""
	if hooksCount > 0 {
		hooksBadge = strconv.Itoa(hooksCount)
	}

	return []settings.SubNavItem{
		{
			ID:    projectConfigTabGeneral,
			Label: wbText(locale, "基础与节点", "General & Nodes"),
			Icon:  icons.SlidersHorizontal(),
		},
		{
			ID:       projectConfigTabCarryOver,
			Label:    wbText(locale, "随树带入", "Carry-Over"),
			Icon:     icons.Link2(),
			Badge:    carryBadge,
			Modified: carryMod,
		},
		{
			ID:       projectConfigTabHooks,
			Label:    wbText(locale, "脚本命令", "Hooks & Actions"),
			Icon:     icons.Terminal(),
			Badge:    hooksBadge,
			Modified: hooksMod,
		},
	}
}

func configNodeOverrideFlags(state *projectManagerState) (carryMod, hooksMod bool) {
	if state == nil || state.Draft.Scope != projectScopeGlobal {
		return false, false
	}
	for _, ov := range state.Draft.NodeOverrides {
		if len(ov.Symlinks) > 0 || len(ov.CopyPatterns) > 0 {
			carryMod = true
		}
		if ov.Hooks.SetupPolicy != "" && ov.Hooks.SetupPolicy != hookPolicyInherit ||
			ov.Hooks.TeardownPolicy != "" && ov.Hooks.TeardownPolicy != hookPolicyInherit ||
			strings.TrimSpace(ov.Hooks.SetupCommand) != "" ||
			strings.TrimSpace(ov.Hooks.TeardownCommand) != "" ||
			len(ov.QuickActions) > 0 {
			hooksMod = true
		}
	}
	return carryMod, hooksMod
}

func (f *projectConfig) general(onRemoved func(string)) {
	locale, reduced := f.locale, f.reduced
	projID := f.Draft.EditingID
	reason := ui.NewMemo(func() string { return f.detachReason(projID, "") })
	remote := ui.NewSignal(f.Draft.RemoteURL)
	f.followText(remote, &f.Draft.RemoteURL, f.syncDraftRemoteChange)
	valid := ui.NewMemo(func() bool {
		_, _, ok := parseCanonicalGitRemote(strings.TrimSpace(remote.Get()))
		return ok
	})
	settings.Section(settings.SectionOptions{
		Title: wbProp(locale, "基本信息", "General"), Surface: settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		sec.Row(settings.RowOptions{
			Title: wbProp(locale, "名称与前缀", "Name & prefix"), Description: wbProp(locale, "前缀用于新建 Worktree 短码命名", "Prefix is used for new Worktree naming"),
		}, func() { f.nameFields(true) })
		sec.Row(settings.RowOptions{
			Title: wbProp(locale, "项目类型", "Project type"),
			Description: func() string {
				if projectKind(f.kind.Get()) == projectKindFolder {
					if blocked := reason.Get(); blocked != "" {
						return blocked
					}
					return wbText(locale, "普通文件夹无 Worktree，可随时原地初始化", "Plain folder without Worktrees; initialize anytime")
				}
				return ""
			},
		}, func() {
			ui.Show(func() bool { return projectKind(f.kind.Get()) == projectKindGit }, func() {
				wbWithReduced(reduced, func() {
					tag.Tag(wbText(locale, "Git 仓库", "Git repo"), tag.Options{Tone: func() tag.Tone { return tag.Neutral }, Variant: tag.Subtle, Icon: icons.GitBranch})
				})
			}, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceTight), s.NoShrink(true)).Children(func() {
					wbWithReduced(reduced, func() {
						tag.Tag(wbText(locale, "普通文件夹", "Plain folder"), tag.Options{Tone: func() tag.Tone { return tag.Neutral }, Variant: tag.Subtle, Icon: icons.Folder})
					})
					initialize := button.Button(wbText(locale, "初始化为 Git 仓库", "Initialize as Git repo"), button.Options{
						Icon: icons.GitBranch, Style: button.Style{Variant: button.Neutral, Size: button.Compact},
					}).Disabled(func() bool { return reason.Get() != "" })
					onProjectClick(initialize, func() {
						if !f.current() {
							return
						}
						if f.upgradeDraftPlainFolderToGit(f.projects, locale) {
							f.kind.Set(string(f.Draft.Kind))
							f.recordsChanged()
						}
						f.refresh()
					})
				})
			})
		})
		sec.Row(settings.RowOptions{
			Title: wbProp(locale, "节点范围", "Node scope"),
			Notice: func() string {
				if projectKind(f.kind.Get()) == projectKindGit && !valid.Get() && projectScope(f.scope.Get()) == projectScopeSingleNode {
					return wbText(locale, "填写合法 Git 远端地址后即可升级为全局节点项目", "Enter a valid Git remote URL to upgrade to a Global project")
				}
				return ""
			},
			NoticeTone: func() settings.Tone { return settings.ToneNeutral },
		}, func() {
			f.scopePicker(func() bool {
				return projectKind(f.kind.Get()) == projectKindFolder || !valid.Get() && projectScope(f.scope.Get()) != projectScopeGlobal
			})
		})
		ui.Show(func() bool {
			return projectScope(f.scope.Get()) == projectScopeSingleNode && len(*f.bindings.Get()) >= 2
		}, func() {
			f.keepNode(sec)
		})
		ui.Show(func() bool { return projectKind(f.kind.Get()) == projectKindGit }, func() {
			sec.StackedRow(settings.StackedRowOptions{
				Title:       wbProp(locale, "Git 远端", "Git remote"),
				Description: wbProp(locale, "复用目标节点本机 SSH 或 Git 凭据", "Uses each host's existing SSH or Git credentials"),
			}, func() {
				input.Input(remote, input.Options{
					Label:       wbProp(locale, "Git 远端", "Git remote"),
					Placeholder: wbProp(locale, "git@github.com:org/repo.git 或 https://...", "git@github.com:org/repo.git or https://..."),
					Icon:        icons.Link2, Size: button.Small, Invalid: f.invalid("remote"),
				}).Style(wbStyle(wbRecipeMonoFont))
			})
			sec.Row(settings.RowOptions{Title: wbProp(locale, "默认基准分支", "Default branch")}, func() {
				branch := ui.NewSignal(f.Draft.DefaultBaseBranch)
				f.followText(branch, &f.Draft.DefaultBaseBranch, nil)
				input.Input(branch, input.Options{
					Label: wbProp(locale, "默认基准分支", "Default branch"), Placeholder: prop.Str("main"), Icon: icons.GitBranch, Size: button.Small,
				}).Style(wbStyle(wbRecipeMonoFont), s.Width(projectsConfigBranchWidth), s.NoShrink(true))
			})
		})
	})
	f.directories()
	f.management(projID, reason, onRemoved)
}

func (f *projectConfig) keepNode(sec *settings.Scope) {
	locale := f.locale
	choices := func() []picker.SelectOption {
		bound := *f.bindings.Get()
		opts := make([]picker.SelectOption, 0, len(bound))
		for _, b := range bound {
			opts = append(opts, picker.SelectOption{ID: b.NodeID, Label: b.NodeID, Meta: b.Path, Icon: nodeHostIcon(b.NodeID)})
		}
		return opts
	}
	sec.Row(settings.RowOptions{
		Title:       wbProp(locale, "保留节点", "Keep node"),
		Description: wbProp(locale, "仅保留所选节点，其余节点将移出此项目（不删磁盘文件）", "Only the selected node is kept; other nodes are detached without deleting disk files"),
	}, func() {
		wbWithReduced(f.reduced, func() {
			picker.Select(f.keep, choices, picker.SelectOptions{
				Label: wbProp(locale, "保留节点", "Keep node"), PopupWidth: projectsConfigKeepNodePopW,
				OnChange: func() {
					if !f.current() {
						return
					}
					id := f.keep.Peek()
					f.Draft.KeepNodeID = id
					f.Draft.NodeID = id
					if b, ok := f.Draft.pendingBindingForNode(id); ok {
						f.Draft.Path = b.Path
					}
				},
			}).Style(s.Width(projectsConfigKeepNodeW), s.NoShrink(true))
		}, s.NoShrink(true))
	})
}

func (f *projectConfig) directories() {
	locale := f.locale
	projID := f.Draft.EditingID
	relink := func(id, path string, choose bool) {
		if p, ok := findProjectRecord(projectList(f.projects), projID); ok && f.current() {
			f.openRelinkDialog(*p, id, path, choose, f.nodes)
		}
	}
	ui.Dynamic(func() {
		bound := *f.bindings.Get()
		global := projectScope(f.scope.Get()) == projectScopeGlobal
		var bindAction func()
		if global {
			bindAction = func() {
				bind := button.Button(wbText(locale, "绑定节点路径", "Bind node path"), button.Options{
					Icon: icons.Plus, Style: button.Style{Variant: button.Quiet, Size: button.Compact},
				})
				onProjectClick(bind, func() { relink("", "", true) })
			}
		} else if len(bound) > 1 {
			id := f.keep.Get()
			i := -1
			for idx, b := range bound {
				if b.NodeID == id {
					i = idx
					break
				}
			}
			if i < 0 {
				i = 0
			}
			bound = bound[i : i+1]
		}
		settings.Section(settings.SectionOptions{
			Title:       wbProp(locale, "节点目录", "Node directories"),
			Description: wbProp(locale, "管理本项目在各节点上的目录落位；未绑定的在线节点首次启动时会自动拉取到默认根目录。", "Manage directory bindings per host; unbound online nodes auto-clone to their default root on first launch."),
			Surface:     settings.SurfaceGrouped, Actions: bindAction,
		}, func(sec *settings.Scope) {
			for _, b := range bound {
				badge := ""
				if b.CustomPath {
					badge = wbText(locale, "自定义", "Custom")
				}
				sec.Row(settings.RowOptions{
					Leading: func() {
						ui.Icon(nodeHostIcon(b.NodeID)).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), wbStyle(wbRecipeSecondaryInk)).AccessHidden(true)
					},
					Title: prop.Str(b.NodeID), Description: prop.Str(b.Path), Badge: prop.Str(badge), BadgeTone: func() settings.Tone { return settings.ToneNeutral },
				}, func() {
					label := wbText(locale, "修改目录", "Change path")
					change := button.Button(label, button.Options{
						Icon: icons.FolderOpen, Style: button.Style{Variant: button.Quiet, Size: button.Compact},
					}).Label(label + " · " + b.NodeID)
					onProjectClick(change, func() { relink(b.NodeID, b.Path, false) })
				})
			}
		})
	})
}

func (f *projectConfig) management(projID string, reason ui.Reader[string], onRemoved func(string)) {
	locale := f.locale
	settings.Section(settings.SectionOptions{
		Title: wbProp(locale, "管理", "Manage"), Surface: settings.SurfaceGrouped, Tone: func() settings.Tone { return settings.ToneNeutral },
	}, func(sec *settings.Scope) {
		sec.Row(settings.RowOptions{
			Title: wbProp(locale, "从工作台移除项目", "Remove from workbench"),
			Description: func() string {
				if blocked := reason.Get(); blocked != "" {
					return blocked
				}
				return wbText(locale, "仅移出列表并停止跟踪，绝不删除磁盘上的源代码与目录", "Removing a project from the workbench leaves its files on disk")
			},
		}, func() {
			confirmed := ui.NewSignal(f.Draft.DangerRemoveConfirmed)
			holdbutton.Button(confirmed, wbText(locale, "移出工作台列表", "Remove from workbench"), holdbutton.Options{
				Style: button.Style{Variant: button.Danger, Size: button.Small},
				Icon:  icons.Trash2, ConfirmedLabel: wbProp(locale, "已移出", "Removed"),
				OnConfirm: func() {
					p, ok := findProjectRecord(projectList(f.projects), projID)
					if !ok || !f.current() || f.detachReason(projID, "") != "" {
						confirmed.Set(false)
						return
					}
					f.rememberRemovedProject(*p)
					removeProjectByID(f.projects, projID)
					if st := f.HideUndos[projID]; st != nil {
						st.Reset()
					}
					delete(f.HideUndos, projID)
					delete(f.HideUndoTarget, projID)
					f.closeDialog()
					if onRemoved != nil {
						onRemoved(projID)
					}
					f.recordsChanged()
				},
			}).Disabled(func() bool { return reason.Get() != "" })
		})
	})
}
