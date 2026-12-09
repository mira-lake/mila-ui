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
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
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

// renderProjectConfigView renders the full-pane Project Configuration view
// built on ui/settings (SubNavLayout + Page + grouped Sections and Rows).
// Used in-place inside Projects Manager so configuration gets full reading
// room and matches the rest of the workbench settings aesthetic.
func renderProjectConfigView(
	c *ui.Context,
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
	tok := theme.TokensOf(c)
	curProj, boundNodes := configBoundNodes(state, projects)
	clampConfigNodeScope(state, boundNodes)

	return ui.Column(c.Key("wb-proj-config-page")).Fill().MinWidth(0).MinHeight(0).
		AlignItems(ui.Center).Children(func() {
		ui.Column(c).Fill().MaxWidth(projectsCollectionMaxWidth).MinWidth(0).MinHeight(0).
			Padding(theme.SpaceSection, theme.SpaceSection, theme.SpaceControl, theme.SpaceSection).
			Gap(theme.SpaceSection).Children(func() {
			renderProjectConfigHeader(c, tok, state, projects, curProj, boundNodes, nodes, locale, reduced, onSaved)
			renderProjectConfigSections(c, tok, state, projects, curProj, boundNodes, nodes, locale, reduced, true, onRemoved)
		})
	})
}

// renderProjectConfigDialog mounts the standalone fallback dialog wrapper when
// Project Configuration is rendered outside the full-pane Projects Manager
// (for example in isolated tests).
func renderProjectConfigDialog(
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
	tok := theme.TokensOf(c)
	curProj, boundNodes := configBoundNodes(state, projects)
	clampConfigNodeScope(state, boundNodes)

	title := wbText(locale, "配置项目", "Configure project")
	if name := strings.TrimSpace(state.Draft.Name); name != "" {
		title = name
	} else if curProj != nil && strings.TrimSpace(curProj.Name) != "" {
		title = curProj.Name
	}

	c.Key("wb-proj-config-dialog")
	surface.Dialog(c, &state.DialogOpen, surface.DialogOptions{
		Title: title,
		Icon:  icons.SlidersHorizontal(),
		Width: projectsConfigFallbackWidth,
	}, func() {
		renderProjectConfigSections(c, tok, state, projects, curProj, boundNodes, nodes, locale, reduced, false, onRemoved)
	}, func() {
		c.Key("wb-proj-cfg-cancel")
		button.Button(c, wbText(locale, "取消", "Cancel"), button.Options{
			Style: button.Style{
				Variant:      button.Neutral,
				Size:         button.Small,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			state.closeDialog()
		})

		c.Key("wb-proj-cfg-submit")
		button.Button(c, wbText(locale, "保存更改", "Save changes"), button.Options{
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

func configBoundNodes(state *projectManagerState, projects *[]projectRecord) (curProj *projectRecord, bound []projectNodeBinding) {
	if projects != nil && state.Draft.EditingID != "" {
		if p, ok := findProjectRecord(*projects, state.Draft.EditingID); ok {
			curProj = p
		}
	}
	if len(state.Draft.PendingBindings) > 0 {
		for _, b := range state.Draft.PendingBindings {
			if b.Materialized && strings.TrimSpace(b.Path) != "" {
				bound = append(bound, b)
			}
		}
	} else if curProj != nil {
		bound = curProj.materializedBindings()
	}
	if len(bound) == 0 && state.Draft.NodeID != "" && strings.TrimSpace(state.Draft.Path) != "" {
		bound = []projectNodeBinding{{
			NodeID:       state.Draft.NodeID,
			Path:         state.Draft.Path,
			Materialized: true,
		}}
	}
	return curProj, bound
}

func clampConfigNodeScope(state *projectManagerState, boundNodes []projectNodeBinding) {
	if state.Draft.Scope != projectScopeGlobal || len(boundNodes) == 0 {
		state.Draft.ConfigNodeScope = projectConfigScopeShared
		return
	}
	if activeNode := state.Draft.activeNodeID(); activeNode != "" {
		found := false
		for _, b := range boundNodes {
			if b.NodeID == activeNode {
				found = true
				break
			}
		}
		if !found {
			state.Draft.ConfigNodeScope = projectConfigScopeShared
		}
	}
}

func renderProjectConfigHeader(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	projects *[]projectRecord,
	curProj *projectRecord,
	boundNodes []projectNodeBinding,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
) {
	title := strings.TrimSpace(state.Draft.Name)
	if title == "" && curProj != nil {
		title = strings.TrimSpace(curProj.Name)
	}
	if title == "" {
		title = wbText(locale, "配置项目", "Configure project")
	}

	scopeText := wbText(locale, "单节点", "Single-node")
	if state.Draft.Scope == projectScopeGlobal {
		scopeText = wbText(locale,
			fmt.Sprintf("全局 · %d 节点", len(boundNodes)),
			fmt.Sprintf("Global · %d nodes", len(boundNodes)))
	} else if len(boundNodes) == 1 && boundNodes[0].NodeID != "" {
		scopeText = boundNodes[0].NodeID
	}

	c.Key("wb-proj-cfg-header")
	settings.PageHeader(c, settings.PageHeaderOptions{
		BackLabel: wbText(locale, "项目管理", "Projects"),
		OnBack: func() {
			state.closeDialog()
		},
		Title:        title,
		Divider:      true,
		ReduceMotion: reduced,
		ContextSlot: func() {
			c.Key("wb-proj-cfg-header-scope")
			tag.Tag(c, scopeText, tag.Options{
				Tone:         tag.TagNeutral,
				Variant:      tag.TagSubtle,
				ReduceMotion: reduced,
			})
		},
		Actions: func() {
			c.Key("wb-proj-cfg-cancel")
			button.Button(c, wbText(locale, "取消", "Cancel"), button.Options{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
				state.closeDialog()
			})

			c.Key("wb-proj-cfg-submit")
			button.Button(c, wbText(locale, "保存更改", "Save changes"), button.Options{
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
		},
	})
}

func renderProjectConfigSections(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	projects *[]projectRecord,
	curProj *projectRecord,
	boundNodes []projectNodeBinding,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	fillHeight bool,
	onRemoved func(string),
) {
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

	navItems := []settings.SubNavItem{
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

	subOpts := settings.SubNavOptions{
		Label:              wbText(locale, "项目配置分区", "Project configuration sections"),
		Orientation:        settings.SubNavAuto,
		VerticalBreakpoint: projectsConfigNavBreakpoint,
		RailWidth:          projectsConfigNavRailWidth,
		FillHeight:         fillHeight,
		OnChange: func(string) {
			state.Draft.clearInlineInputs()
		},
	}
	if fillHeight {
		subOpts.Scroll = &state.DialogScroll
	}

	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	if fillHeight {
		wrap.Grow(1).MinHeight(0)
	}
	wrap.Children(func() {
		if state.Draft.Error != "" {
			c.Key("wb-proj-cfg-error")
			surface.Banner(c, surface.BannerOptions{
				Tone:    surface.BannerDanger,
				Icon:    icons.TriangleAlert(),
				Message: state.Draft.Error,
			})
		}
		c.Key("wb-proj-config-subnav")
		nav := settings.SubNavLayout(c, state.Draft.ensureConfigTab(), navItems, subOpts, func(activeID string) {
			c.Key("wb-proj-cfg-page-" + activeID)
			settings.Page(c, settings.PageOptions{
				MaxWidth: projectsConfigPageMaxWidth,
				Gap:      20,
			}, func() {
				switch activeID {
				case projectConfigTabCarryOver:
					renderProjectConfigCarryOverSection(c, tok, state, boundNodes, locale, reduced)
				case projectConfigTabHooks:
					renderProjectConfigHooksSection(c, tok, state, boundNodes, locale, reduced)
				default:
					renderProjectConfigGeneralSection(c, tok, state, projects, curProj, boundNodes, nodes, locale, reduced, onRemoved)
				}
			})
		})
		if fillHeight {
			nav.Grow(1).MinHeight(0)
		}
	})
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

// renderProjectConfigScopeCard renders a scalable per-node override selector
// inside Carry-Over and Hooks & Actions (Global projects only). Using a
// picker.Select handles 2 to 20+ nodes cleanly without horizontal overflow.
func renderProjectConfigScopeCard(
	c *ui.Context,
	state *projectManagerState,
	boundNodes []projectNodeBinding,
	locale string,
	reduced bool,
) {
	if state.Draft.Scope != projectScopeGlobal || len(boundNodes) == 0 {
		return
	}

	activeNode := state.Draft.activeNodeID()
	isNodeScope := activeNode != ""
	overridden := isNodeScope && state.Draft.hasNodeOverride(activeNode)

	scopeOpts := make([]picker.SelectOption, 0, len(boundNodes)+1)
	scopeOpts = append(scopeOpts, picker.SelectOption{
		ID:    projectConfigScopeShared,
		Label: wbText(locale, "全部节点通用", "All nodes"),
		Meta:  wbText(locale, "共享默认", "Shared"),
		Icon:  icons.Globe(),
	})
	for _, b := range boundNodes {
		meta := wbText(locale, "继承通用", "Inherited")
		if state.Draft.hasNodeOverride(b.NodeID) {
			meta = wbText(locale, "已覆写", "Overridden")
		}
		scopeOpts = append(scopeOpts, picker.SelectOption{
			ID:    b.NodeID,
			Label: b.NodeID,
			Meta:  meta,
			Icon:  nodeHostIcon(b.NodeID),
		})
	}

	desc := wbText(locale,
		"默认所有节点共享这套规则；需要给特定节点单独调整路径或脚本时，可切换对应节点覆写。",
		"All nodes share these rules by default; select a specific node to override paths or scripts for that host.")
	badge := ""
	badgeTone := settings.ToneNeutral
	if isNodeScope {
		if overridden {
			badge = wbText(locale, "已覆写", "Overridden")
			badgeTone = settings.ToneAccent
			desc = wbText(locale,
				"当前节点已启用专属覆写，不再跟随全部节点通用配置。",
				"This node uses custom overrides instead of the shared defaults.")
		} else {
			badge = wbText(locale, "继承通用", "Inherited")
			desc = wbText(locale,
				"当前正继承「全部节点通用」配置；修改任意项将转为该节点专属覆写。",
				"Inheriting shared defaults; editing any field creates a node-specific override.")
		}
	}

	var onReset func()
	if overridden {
		onReset = func() {
			state.Draft.resetNodeOverride(activeNode)
		}
	}

	c.Key("wb-proj-cfg-scope-section")
	settings.Section(c, settings.SectionOptions{
		Surface: settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		c.Key("wb-proj-cfg-scope-row")
		sec.Row(c, settings.RowOptions{
			Title:       wbText(locale, "配置作用域", "Configuration scope"),
			Description: desc,
			Badge:       badge,
			BadgeTone:   badgeTone,
			Modified:    overridden,
		}, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Shrink(0).Children(func() {
				if onReset != nil {
					c.Key("wb-proj-cfg-reset-inherit")
					button.Button(c, wbText(locale, "恢复继承", "Reset to inherited"), button.Options{
						Icon: icons.RotateCcw(),
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: reduced,
						},
					}).OnClick(onReset)
				}
				c.Key("wb-proj-cfg-node-scope")
				picker.Select(c, state.Draft.ensureConfigNodeScope(), scopeOpts, picker.SelectOptions{
					Label:      wbText(locale, "配置作用域", "Configuration scope"),
					PopupWidth: projectsConfigScopePopupW,
					OnChange: func() {
						state.Draft.clearInlineInputs()
					},
				}).Width(projectsConfigScopePickerW).Shrink(0)
			})
		})
	})
}

func renderProjectConfigGeneralSection(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	projects *[]projectRecord,
	curProj *projectRecord,
	boundNodes []projectNodeBinding,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onRemoved func(string),
) {
	// Card 1: Cohesive identity + Git sync scope (tight, above-the-fold scannable rhythm).
	_, _, validRemote := parseCanonicalGitRemote(strings.TrimSpace(state.Draft.RemoteURL))
	disableGlobal := state.Draft.Kind == projectKindFolder || (!validRemote && state.Draft.Scope != projectScopeGlobal)

	c.Key("wb-proj-cfg-sec-identity")
	settings.Section(c, settings.SectionOptions{
		Title:   wbText(locale, "基本信息", "General"),
		Surface: settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		c.Key("wb-proj-cfg-row-name")
		sec.Row(c, settings.RowOptions{
			Title:       wbText(locale, "名称与前缀", "Name & prefix"),
			Description: wbText(locale, "前缀用于新建 Worktree 短码命名", "Prefix is used for new Worktree naming"),
		}, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Shrink(0).Children(func() {
				c.Key("wb-proj-cfg-name")
				input.Input(c, &state.Draft.Name, input.Options{
					Label:       wbText(locale, "项目名称", "Project name"),
					Placeholder: wbText(locale, "例如 studio-app", "e.g. studio-app"),
					Size:        button.Small,
					Invalid:     state.Draft.ErrorField == "name",
				}).Width(196).Shrink(0).OnChange(func() {
					state.syncDraftNameChange()
				})
				c.Key("wb-proj-cfg-prefix")
				input.Input(c, &state.Draft.Prefix, input.Options{
					Label:       wbText(locale, "前缀", "Prefix"),
					Placeholder: wbText(locale, "前缀", "Prefix"),
					Size:        button.Small,
				}).Font(tok.Typography.MonoFont).Width(84).Shrink(0).OnChange(func() {
					state.syncDraftPrefixChange()
				})
			})
		})

		kindDesc := ""
		if state.Draft.Kind == projectKindFolder {
			kindDesc = wbText(locale, "普通文件夹无 Worktree，可随时原地初始化", "Plain folder without Worktrees; initialize anytime")
		}
		c.Key("wb-proj-cfg-row-kind")
		sec.Row(c, settings.RowOptions{
			Title:       wbText(locale, "项目类型", "Project type"),
			Description: kindDesc,
		}, func() {
			if state.Draft.Kind == projectKindGit {
				c.Key("wb-proj-cfg-kind-status")
				tag.Tag(c, wbText(locale, "Git 仓库", "Git repo"), tag.Options{
					Tone:         tag.TagNeutral,
					Variant:      tag.TagSubtle,
					Icon:         icons.GitBranch(),
					ReduceMotion: reduced,
				})
				return
			}
			ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Shrink(0).Children(func() {
				c.Key("wb-proj-cfg-kind-status")
				tag.Tag(c, wbText(locale, "普通文件夹", "Plain folder"), tag.Options{
					Tone:         tag.TagNeutral,
					Variant:      tag.TagSubtle,
					Icon:         icons.Folder(),
					ReduceMotion: reduced,
				})
				c.Key("wb-proj-cfg-upgrade-git")
				button.Button(c, wbText(locale, "初始化为 Git 仓库", "Initialize as Git repo"), button.Options{
					Icon: icons.GitBranch(),
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					state.upgradeDraftPlainFolderToGit(projects, locale)
				})
			})
		})

		scopeNotice := ""
		if state.Draft.Kind == projectKindGit && !validRemote && state.Draft.Scope == projectScopeSingleNode {
			scopeNotice = wbText(locale, "填写合法 Git 远端地址后即可升级为全局节点项目", "Enter a valid Git remote URL to upgrade to a Global project")
		}
		c.Key("wb-proj-cfg-row-scope")
		sec.Row(c, settings.RowOptions{
			Title:      wbText(locale, "节点范围", "Node scope"),
			Notice:     scopeNotice,
			NoticeTone: settings.ToneNeutral,
		}, func() {
			c.Key("wb-proj-cfg-scope")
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

		// Explicit node keeper when downgrading a multi-node Global project to Single-node.
		if state.Draft.Scope == projectScopeSingleNode && len(boundNodes) >= 2 {
			validKeep := false
			for _, b := range boundNodes {
				if b.NodeID == state.Draft.KeepNodeID {
					validKeep = true
					break
				}
			}
			if !validKeep {
				state.Draft.KeepNodeID = state.Draft.NodeID
				stillValid := false
				for _, b := range boundNodes {
					if b.NodeID == state.Draft.KeepNodeID {
						stillValid = true
						break
					}
				}
				if !stillValid {
					state.Draft.KeepNodeID = boundNodes[0].NodeID
				}
			}
			keepOpts := make([]picker.SelectOption, 0, len(boundNodes))
			for _, b := range boundNodes {
				keepOpts = append(keepOpts, picker.SelectOption{
					ID:    b.NodeID,
					Label: b.NodeID,
					Meta:  b.Path,
					Icon:  nodeHostIcon(b.NodeID),
				})
			}

			c.Key("wb-proj-cfg-row-keep-node")
			sec.Row(c, settings.RowOptions{
				Title:       wbText(locale, "保留节点", "Keep node"),
				Description: wbText(locale, "仅保留所选节点，其余节点将移出此项目（不删磁盘文件）", "Only the selected node is kept; other nodes are detached without deleting disk files"),
			}, func() {
				c.Key("wb-proj-cfg-keep-node")
				picker.Select(c, &state.Draft.KeepNodeID, keepOpts, picker.SelectOptions{
					Label:      wbText(locale, "保留节点", "Keep node"),
					PopupWidth: projectsConfigKeepNodePopW,
					OnChange: func() {
						state.Draft.NodeID = state.Draft.KeepNodeID
						if b, ok := state.Draft.pendingBindingForNode(state.Draft.KeepNodeID); ok {
							state.Draft.Path = b.Path
						}
					},
				}).Width(projectsConfigKeepNodeW).Shrink(0)
			})
		}

		if state.Draft.Kind == projectKindGit {
			c.Key("wb-proj-cfg-row-remote")
			sec.StackedRow(c, settings.StackedRowOptions{
				Title:       wbText(locale, "Git 远端", "Git remote"),
				Description: wbText(locale, "复用目标节点本机 SSH 或 Git 凭据", "Uses each host's existing SSH or Git credentials"),
			}, func() {
				c.Key("wb-proj-cfg-remote")
				input.Input(c, &state.Draft.RemoteURL, input.Options{
					Label:       wbText(locale, "Git 远端", "Git remote"),
					Placeholder: wbText(locale, "git@github.com:org/repo.git 或 https://...", "git@github.com:org/repo.git or https://..."),
					Icon:        icons.Link2(),
					Size:        button.Small,
					Invalid:     state.Draft.ErrorField == "remote",
				}).Font(tok.Typography.MonoFont).OnChange(func() {
					state.syncDraftRemoteChange()
				})
			})

			c.Key("wb-proj-cfg-row-branch")
			sec.Row(c, settings.RowOptions{
				Title: wbText(locale, "默认基准分支", "Default branch"),
			}, func() {
				c.Key("wb-proj-cfg-branch")
				input.Input(c, &state.Draft.DefaultBaseBranch, input.Options{
					Label:       wbText(locale, "默认基准分支", "Default branch"),
					Placeholder: "main",
					Icon:        icons.GitBranch(),
					Size:        button.Small,
				}).Font(tok.Typography.MonoFont).Width(projectsConfigBranchWidth).Shrink(0)
			})
		}
	})

	// Card 3: Node Directories.
	var bindAction func()
	if state.Draft.Scope == projectScopeGlobal && curProj != nil {
		snap := curProj.clone()
		bindAction = func() {
			c.Key("wb-proj-cfg-bind-node")
			button.Button(c, wbText(locale, "绑定节点路径", "Bind node path"), button.Options{
				Icon: icons.Plus(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
				state.openRelinkDialog(snap, "", "", true, nodes)
			})
		}
	}

	displayNodes := boundNodes
	if state.Draft.Scope == projectScopeSingleNode && len(boundNodes) > 1 {
		keepID := state.Draft.KeepNodeID
		if keepID == "" {
			keepID = state.Draft.NodeID
		}
		for _, b := range boundNodes {
			if b.NodeID == keepID {
				displayNodes = []projectNodeBinding{b}
				break
			}
		}
		if len(displayNodes) > 1 {
			displayNodes = boundNodes[:1]
		}
	}

	c.Key("wb-proj-cfg-sec-nodes")
	settings.Section(c, settings.SectionOptions{
		Title:       wbText(locale, "节点目录", "Node directories"),
		Description: wbText(locale, "管理本项目在各节点上的目录落位；未绑定的在线节点首次启动时会自动拉取到默认根目录。", "Manage directory bindings per host; unbound online nodes auto-clone to their default root on first launch."),
		Surface:     settings.SurfaceGrouped,
		Actions:     bindAction,
	}, func(sec *settings.Scope) {
		for _, b := range displayNodes {
			binding := b
			badge := ""
			if binding.CustomPath {
				badge = wbText(locale, "自定义", "Custom")
			}
			c.Key("wb-proj-cfg-node-" + binding.NodeID)
			sec.Row(c, settings.RowOptions{
				Leading: func() {
					ui.Icon(c, nodeHostIcon(binding.NodeID)).Size(theme.IconSmall, theme.IconSmall).
						Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
				},
				Title:       binding.NodeID,
				Description: binding.Path,
				Badge:       badge,
				BadgeTone:   settings.ToneNeutral,
			}, func() {
				if curProj != nil {
					snap := curProj.clone()
					relinkLabel := wbText(locale, "修改目录", "Change path")
					c.Key("wb-proj-cfg-relink-" + binding.NodeID)
					button.Button(c, relinkLabel, button.Options{
						Icon: icons.FolderOpen(),
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: reduced,
						},
					}).Label(relinkLabel + " · " + binding.NodeID).OnClick(func() {
						state.openRelinkDialog(snap, binding.NodeID, binding.Path, false, nodes)
					})
				}
			})
		}
	})

	// Card 4: Calm project management / non-destructive removal from workbench list.
	c.Key("wb-proj-cfg-sec-manage")
	settings.Section(c, settings.SectionOptions{
		Title:   wbText(locale, "管理", "Manage"),
		Surface: settings.SurfaceGrouped,
		Tone:    settings.ToneNeutral,
	}, func(sec *settings.Scope) {
		projID := state.Draft.EditingID
		removeLabel := wbText(locale, "移出工作台列表", "Remove from workbench")
		c.Key("wb-proj-cfg-row-remove")
		sec.Row(c, settings.RowOptions{
			Title:       wbText(locale, "从工作台移除项目", "Remove from workbench"),
			Description: wbText(locale, "仅移出列表并停止跟踪，绝不删除磁盘上的源代码与目录", "Removes from the workbench list only; never deletes source files on disk"),
		}, func() {
			c.Key("wb-proj-cfg-remove-" + projID)
			button.HoldButton(c, &state.Draft.DangerRemoveConfirmed, removeLabel, button.HoldButtonOptions{
				Style: button.Style{
					Variant:      button.Danger,
					Size:         button.Small,
					ReduceMotion: reduced,
				},
				Icon:           icons.Trash2(),
				ConfirmedLabel: wbText(locale, "已移出", "Removed"),
				OnConfirm: func() {
					if projects != nil {
						if snap, ok := findProjectRecord(*projects, projID); ok {
							state.rememberRemovedProject(snap.clone())
						}
					}
					removeProjectByID(projects, projID)
					if st := state.HideUndos[projID]; st != nil {
						st.Close()
					}
					delete(state.HideUndos, projID)
					delete(state.HideUndoTarget, projID)
					if state.relinkProjectID == projID {
						state.closeRelink()
					}
					state.closeDialog()
					if onRemoved != nil {
						onRemoved(projID)
					}
				},
			})
		})
	})
}

func renderProjectConfigCarryOverSection(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	boundNodes []projectNodeBinding,
	locale string,
	reduced bool,
) {
	if state.Draft.Kind == projectKindFolder {
		c.Key("wb-proj-cfg-carry-folder-note")
		settings.Section(c, settings.SectionOptions{
			Title:   wbText(locale, "随树带入", "Worktree Carry-Over"),
			Surface: settings.SurfaceGrouped,
		}, func(sec *settings.Scope) {
			sec.Block(c, settings.BlockOptions{}, func() {
				renderConfigInfoNote(c, tok, wbText(locale,
					"Worktree 随树带入仅适用于 Git 仓库项目。",
					"Worktree carry-over applies to Git repository projects only."))
			})
		})
		return
	}

	renderProjectConfigScopeCard(c, state, boundNodes, locale, reduced)

	activeNode := state.Draft.activeNodeID()
	isNodeScope := activeNode != ""
	cfg := state.Draft.activeAutomation()

	// Card 1: Symlinks / Junctions.
	c.Key("wb-proj-cfg-sec-symlinks")
	settings.Section(c, settings.SectionOptions{
		Title:       wbText(locale, "软链共享", "Symlinks / Junctions"),
		Description: wbText(locale, "新建 Worktree 时将宿主机目录软链入新树，避免重复同步大目录或文档。", "Link host directories into new Worktrees without duplicating large folders."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		hasAnySymlink := false
		if isNodeScope {
			for _, r := range state.Draft.Automation.Symlinks {
				hasAnySymlink = true
				rule := r
				badge := wbText(locale, "通用", "Shared")
				if rule.AutoGitExclude {
					badge = ".git/info/exclude · " + badge
				}
				c.Key("wb-proj-sym-row-shared-" + rule.ID)
				sec.Row(c, settings.RowOptions{
					Leading: func() {
						ui.Icon(c, icons.Link2()).Size(theme.IconSmall, theme.IconSmall).
							Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					},
					Title:       rule.TargetPath,
					Description: "→ " + rule.SourcePath,
					Badge:       badge,
					BadgeTone:   settings.ToneNeutral,
				}, nil)
			}
		}
		for _, r := range cfg.Symlinks {
			hasAnySymlink = true
			rule := r
			ruleID := rule.ID
			badge := ""
			if rule.AutoGitExclude {
				badge = ".git/info/exclude"
			}
			c.Key("wb-proj-sym-row-own-" + ruleID)
			sec.Row(c, settings.RowOptions{
				Leading: func() {
					ui.Icon(c, icons.Link2()).Size(theme.IconSmall, theme.IconSmall).
						Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
				},
				Title:       rule.TargetPath,
				Description: "→ " + rule.SourcePath,
				Badge:       badge,
				BadgeTone:   settings.ToneNeutral,
			}, func() {
				remLabel := wbText(locale, "删除软链 · "+rule.TargetPath, "Remove symlink · "+rule.TargetPath)
				c.Key("wb-proj-sym-del-own-" + ruleID)
				button.IconButton(c, remLabel, icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(remLabel).OnClick(func() {
					state.Draft.removeSymlink(ruleID)
				})
			})
		}

		c.Key("wb-proj-sym-add-block")
		sec.Block(c, settings.BlockOptions{}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
				if !hasAnySymlink {
					tok.Typography.Apply(ui.Text(c, wbText(locale, "暂无软链规则", "No symlink rules configured")), theme.TextCaption).
						TextColor(tok.Text.Muted)
				}
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
					ui.Box(c).Grow(1).MinWidth(0).Children(func() {
						c.Key("wb-proj-sym-target")
						input.Input(c, &state.Draft.NewSymlinkTarget, input.Options{
							Label:       wbText(locale, "Worktree 内路径", "Worktree relative path"),
							Placeholder: wbText(locale, "如 docs-local", "e.g. docs-local"),
							Size:        button.Small,
						}).Font(tok.Typography.MonoFont)
					})
					ui.Text(c, "→").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Box(c).Grow(2).MinWidth(0).Children(func() {
						c.Key("wb-proj-sym-source")
						input.Input(c, &state.Draft.NewSymlinkSource, input.Options{
							Label:       wbText(locale, "源目录路径", "Source directory path"),
							Placeholder: wbText(locale, "如 ~/notes/studio-docs", "e.g. ~/notes/studio-docs"),
							Size:        button.Small,
						}).Font(tok.Typography.MonoFont).OnSubmit(func() {
							state.Draft.addSymlink()
						})
					})
				})
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
					c.Key("wb-proj-sym-exclude")
					checkbox.Checkbox(c, &state.Draft.NewSymlinkExclude, checkbox.Options{
						Label: wbText(locale, "写入 .git/info/exclude", "Add to .git/info/exclude"),
					})
					ui.Box(c).Grow(1).MinWidth(0)
					canAddSym := strings.TrimSpace(state.Draft.NewSymlinkTarget) != "" &&
						strings.TrimSpace(state.Draft.NewSymlinkSource) != ""
					c.Key("wb-proj-sym-add")
					button.Button(c, wbText(locale, "添加软链", "Add symlink"), button.Options{
						Icon: icons.Plus(),
						Style: button.Style{
							Variant:      button.Neutral,
							Size:         button.Compact,
							Disabled:     !canAddSym,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
						state.Draft.addSymlink()
					})
				})
			})
		})
	})

	// Card 2: Private Copies (.worktreeinclude style).
	c.Key("wb-proj-cfg-sec-copies")
	settings.Section(c, settings.SectionOptions{
		Title:       wbText(locale, "独立复制", "Private copies"),
		Description: wbText(locale, "按 .worktreeinclude 规则将未提交的本地文件独立复制到每个新 Worktree。", "Copy gitignored local files independently into each new Worktree (.worktreeinclude)."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		c.Key("wb-proj-copy-block")
		sec.Block(c, settings.BlockOptions{}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
				hasAnyCopy := len(cfg.CopyPatterns) > 0 || (isNodeScope && len(state.Draft.Automation.CopyPatterns) > 0)
				if hasAnyCopy {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						if isNodeScope {
							for _, pat := range state.Draft.Automation.CopyPatterns {
								c.Key("wb-proj-copy-shared-" + pat)
								tag.Tag(c, pat+" · "+wbText(locale, "通用", "shared"), tag.Options{
									Tone:         tag.TagNeutral,
									Variant:      tag.TagSubtle,
									ReduceMotion: reduced,
								})
							}
						}
						for _, pat := range cfg.CopyPatterns {
							pattern := pat
							c.Key("wb-proj-copy-own-" + pattern)
							tag.Tag(c, pattern, tag.Options{
								Tone:         tag.TagNeutral,
								Variant:      tag.TagOutline,
								CloseLabel:   wbText(locale, "移除复制规则 · "+pattern, "Remove copy pattern · "+pattern),
								ReduceMotion: reduced,
								OnClose: func() {
									state.Draft.removeCopyPattern(pattern)
								},
							})
						}
					})
				} else {
					tok.Typography.Apply(ui.Text(c, wbText(locale, "暂无独立复制规则", "No copy patterns configured")), theme.TextCaption).
						TextColor(tok.Text.Muted)
				}

				var addPatternFn func(string)
				if strings.TrimSpace(state.Draft.NewCopyPattern) != "" {
					addPatternFn = func(string) {
						state.Draft.addCopyPattern()
					}
				}
				c.Key("wb-proj-copy-input")
				input.ActionInput(c, &state.Draft.NewCopyPattern, input.ActionInputOptions{
					Input: input.Options{
						Label:       wbText(locale, "复制路径规则", "Copy pattern"),
						Placeholder: ".env, .env.local, config/*.local",
						Size:        button.Small,
					},
					Action:  wbText(locale, "添加规则", "Add pattern"),
					Icon:    icons.Plus(),
					Variant: button.Neutral,
					Submit:  addPatternFn,
				}).Font(tok.Typography.MonoFont)
			})
		})
	})
}

func renderProjectConfigHooksSection(
	c *ui.Context,
	tok theme.Tokens,
	state *projectManagerState,
	boundNodes []projectNodeBinding,
	locale string,
	reduced bool,
) {
	if state.Draft.Kind == projectKindGit {
		renderProjectConfigScopeCard(c, state, boundNodes, locale, reduced)
	}

	activeNode := state.Draft.activeNodeID()
	isNodeScope := activeNode != ""
	scopeKey := projectConfigScopeShared
	if isNodeScope {
		scopeKey = activeNode
	}
	cfg := state.Draft.activeAutomation()
	promoteIfNode := func() {
		if isNodeScope {
			state.Draft.promoteNodeOverride(activeNode)
		}
	}

	policyOpts := []picker.SelectOption{
		{ID: string(hookPolicyInherit), Label: wbText(locale, "继承通用", "Inherit")},
		{ID: string(hookPolicyAppend), Label: wbText(locale, "追加执行", "Append")},
		{ID: string(hookPolicyLocal), Label: wbText(locale, "仅此节点", "Local only")},
		{ID: string(hookPolicyDisable), Label: wbText(locale, "跳过脚本", "Disable")},
	}

	if state.Draft.Kind == projectKindGit {
		if isNodeScope {
			cfg.Hooks.SetupPolicy = cfg.Hooks.effectiveSetupPolicy()
			cfg.Hooks.TeardownPolicy = cfg.Hooks.effectiveTeardownPolicy()
		}

		c.Key("wb-proj-cfg-sec-lifecycle")
		settings.Section(c, settings.SectionOptions{
			Title:       wbText(locale, "生命周期脚本", "Lifecycle hooks"),
			Description: wbText(locale, "在新建与移除 Worktree 时自动执行的准备与清理命令。", "Commands run automatically when creating or removing a Worktree."),
			Surface:     settings.SurfaceGrouped,
		}, func(sec *settings.Scope) {
			// Setup hook row.
			sharedSetup := strings.TrimSpace(state.Draft.Automation.Hooks.SetupCommand)
			sharedSetupDisplay := sharedSetup
			if sharedSetupDisplay == "" {
				sharedSetupDisplay = wbText(locale, "未配置", "None")
			}
			var setupTrailing func()
			if isNodeScope {
				setupTrailing = func() {
					c.Key("wb-proj-setup-policy-" + activeNode)
					picker.Select(c, (*string)(&cfg.Hooks.SetupPolicy), policyOpts, picker.SelectOptions{
						Label:      wbText(locale, "Setup 覆写策略", "Setup override policy"),
						PopupWidth: projectsConfigPolicyPopupW,
						OnChange: func() {
							if cfg.Hooks.SetupPolicy != hookPolicyInherit {
								state.Draft.promoteNodeOverride(activeNode)
							}
						},
					}).Width(projectsConfigPolicyW).Shrink(0)
				}
			}
			setupDesc := ""
			if isNodeScope && cfg.Hooks.SetupPolicy == hookPolicyAppend && sharedSetup != "" {
				setupDesc = wbText(locale, "将在通用命令后追加：", "Runs after shared: ") + sharedSetup
			}

			c.Key("wb-proj-setup-row-cmd-" + scopeKey)
			sec.StackedRow(c, settings.StackedRowOptions{
				Title:          wbText(locale, "建树后（Setup）", "Post-create (Setup)"),
				Description:    setupDesc,
				HeaderTrailing: setupTrailing,
			}, func() {
				switch {
				case !isNodeScope || cfg.Hooks.SetupPolicy == hookPolicyAppend || cfg.Hooks.SetupPolicy == hookPolicyLocal:
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						c.Key("wb-proj-setup-cmd-" + scopeKey)
						input.Input(c, &cfg.Hooks.SetupCommand, input.Options{
							Label:       wbText(locale, "建树后脚本", "Setup command"),
							Placeholder: "pnpm install",
							Size:        button.Small,
						}).Font(tok.Typography.MonoFont).OnChange(promoteIfNode)

						c.Key("wb-proj-setup-wait-" + scopeKey)
						checkbox.Checkbox(c, &cfg.Hooks.WaitBeforeAgent, checkbox.Options{
							Label: wbText(locale, "等前置脚本完成后再启动 Agent", "Wait for setup before starting Agent"),
						}).OnChange(promoteIfNode)
					})
				case cfg.Hooks.SetupPolicy == hookPolicyInherit:
					renderInheritedHookPreview(c, tok, wbText(locale, "继承通用：", "Inherited: ")+sharedSetupDisplay)
				default:
					renderInheritedHookPreview(c, tok, wbText(locale, "此节点建树后跳过 Setup 脚本", "Setup script skipped on this node"))
				}
			})

			// Teardown hook row.
			sharedTeardown := strings.TrimSpace(state.Draft.Automation.Hooks.TeardownCommand)
			sharedTeardownDisplay := sharedTeardown
			if sharedTeardownDisplay == "" {
				sharedTeardownDisplay = wbText(locale, "未配置", "None")
			}
			var teardownTrailing func()
			if isNodeScope {
				teardownTrailing = func() {
					c.Key("wb-proj-teardown-policy-" + activeNode)
					picker.Select(c, (*string)(&cfg.Hooks.TeardownPolicy), policyOpts, picker.SelectOptions{
						Label:      wbText(locale, "Teardown 覆写策略", "Teardown override policy"),
						PopupWidth: projectsConfigPolicyPopupW,
						OnChange: func() {
							if cfg.Hooks.TeardownPolicy != hookPolicyInherit {
								state.Draft.promoteNodeOverride(activeNode)
							}
						},
					}).Width(projectsConfigPolicyW).Shrink(0)
				}
			}

			c.Key("wb-proj-teardown-row-cmd-" + scopeKey)
			sec.StackedRow(c, settings.StackedRowOptions{
				Title:          wbText(locale, "删树前（Teardown）", "Pre-remove (Teardown)"),
				HeaderTrailing: teardownTrailing,
			}, func() {
				switch {
				case !isNodeScope || cfg.Hooks.TeardownPolicy == hookPolicyAppend || cfg.Hooks.TeardownPolicy == hookPolicyLocal:
					state.Draft.TeardownTimeoutID = formatTeardownTimeoutID(cfg.Hooks.effectiveTeardownTimeout())
					timeoutOpts := []picker.SelectOption{
						{ID: "60", Label: "60s"},
						{ID: "120", Label: "120s"},
						{ID: "300", Label: "300s"},
					}
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						ui.Box(c).Grow(1).MinWidth(0).Children(func() {
							c.Key("wb-proj-teardown-cmd-" + scopeKey)
							input.Input(c, &cfg.Hooks.TeardownCommand, input.Options{
								Label:       wbText(locale, "删树前脚本", "Teardown command"),
								Placeholder: "docker compose down",
								Size:        button.Small,
							}).Font(tok.Typography.MonoFont).OnChange(promoteIfNode)
						})
						c.Key("wb-proj-teardown-timeout-" + scopeKey)
						picker.Select(c, &state.Draft.TeardownTimeoutID, timeoutOpts, picker.SelectOptions{
							Label:      wbText(locale, "删树超时", "Teardown timeout"),
							PopupWidth: projectsConfigTimeoutPopupW,
							OnChange: func() {
								if secVal, err := strconv.Atoi(state.Draft.TeardownTimeoutID); err == nil && secVal > 0 {
									cfg.Hooks.TeardownTimeoutSec = secVal
									promoteIfNode()
								}
							},
						}).Width(projectsConfigTimeoutWidth).Shrink(0)
					})
				case cfg.Hooks.TeardownPolicy == hookPolicyInherit:
					renderInheritedHookPreview(c, tok, fmt.Sprintf("%s%s (%ds)",
						wbText(locale, "继承通用：", "Inherited: "),
						sharedTeardownDisplay,
						state.Draft.Automation.Hooks.effectiveTeardownTimeout()))
				default:
					renderInheritedHookPreview(c, tok, wbText(locale, "此节点删树前跳过 Teardown 脚本", "Teardown script skipped on this node"))
				}
			})
		})
	} else {
		c.Key("wb-proj-cfg-hooks-folder-note")
		settings.Section(c, settings.SectionOptions{
			Title:   wbText(locale, "生命周期脚本", "Lifecycle hooks"),
			Surface: settings.SurfaceGrouped,
		}, func(sec *settings.Scope) {
			sec.Block(c, settings.BlockOptions{}, func() {
				renderConfigInfoNote(c, tok, wbText(locale,
					"建树/删树生命周期脚本仅适用于 Git 仓库项目；快捷命令可直接用于普通文件夹。",
					"Setup and Teardown hooks apply to Git repos; Quick Actions work in plain folders too."))
			})
		})
	}

	// Card 3: Quick Actions.
	c.Key("wb-proj-cfg-sec-qa")
	settings.Section(c, settings.SectionOptions{
		Title:       wbText(locale, "快捷命令", "Quick actions"),
		Description: wbText(locale, "常用开发或测试入口；自动注入 $MILA_ROOT_PATH、$MILA_WORKTREE_PATH、$MILA_BRANCH 与 $MILA_PORT。", "One-click dev or test commands; injects $MILA_ROOT_PATH, $MILA_WORKTREE_PATH, $MILA_BRANCH, and $MILA_PORT."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		hasAnyQA := false
		if isNodeScope {
			for _, act := range state.Draft.Automation.QuickActions {
				hasAnyQA = true
				item := act
				badge := formatQuickActionBadge(item, true, locale)
				c.Key("wb-proj-qa-row-shared-" + item.ID)
				sec.Row(c, settings.RowOptions{
					Leading: func() {
						ui.Icon(c, icons.Terminal()).Size(theme.IconSmall, theme.IconSmall).
							Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					},
					Title:       item.Name,
					Description: item.Command,
					Badge:       badge,
					BadgeTone:   settings.ToneNeutral,
				}, nil)
			}
		}
		for _, act := range cfg.QuickActions {
			hasAnyQA = true
			item := act
			actID := item.ID
			badge := formatQuickActionBadge(item, false, locale)
			c.Key("wb-proj-qa-row-own-" + actID)
			sec.Row(c, settings.RowOptions{
				Leading: func() {
					ui.Icon(c, icons.Terminal()).Size(theme.IconSmall, theme.IconSmall).
						Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
				},
				Title:       item.Name,
				Description: item.Command,
				Badge:       badge,
				BadgeTone:   settings.ToneNeutral,
			}, func() {
				remLabel := wbText(locale, "删除快捷命令 · "+item.Name, "Remove quick action · "+item.Name)
				c.Key("wb-proj-qa-del-own-" + actID)
				button.IconButton(c, remLabel, icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(remLabel).OnClick(func() {
					state.Draft.removeQuickAction(actID)
				})
			})
		}

		c.Key("wb-proj-qa-add-block")
		sec.Block(c, settings.BlockOptions{}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
				if !hasAnyQA {
					tok.Typography.Apply(ui.Text(c, wbText(locale, "暂无快捷命令", "No quick actions configured")), theme.TextCaption).
						TextColor(tok.Text.Muted)
				}
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
					ui.Box(c).Width(projectsConfigQANameWidth).Shrink(0).Children(func() {
						c.Key("wb-proj-qa-name")
						input.Input(c, &state.Draft.NewActionName, input.Options{
							Label:       wbText(locale, "命令名称", "Action name"),
							Placeholder: wbText(locale, "名称，如 开发服", "Name, e.g. Dev server"),
							Size:        button.Small,
						})
					})
					ui.Box(c).Grow(1).MinWidth(0).Children(func() {
						c.Key("wb-proj-qa-cmd")
						input.Input(c, &state.Draft.NewActionCommand, input.Options{
							Label:       wbText(locale, "命令内容", "Action command"),
							Placeholder: wbText(locale, "命令，如 pnpm dev", "Command, e.g. pnpm dev"),
							Size:        button.Small,
						}).Font(tok.Typography.MonoFont).OnSubmit(func() {
							state.Draft.addQuickAction()
						})
					})
				})

				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Wrap().Children(func() {
					c.Key("wb-proj-qa-autorun")
					checkbox.Checkbox(c, &state.Draft.NewActionAutoRun, checkbox.Options{
						Label: wbText(locale, "建树后自动跑", "Auto-run on create"),
					})
					c.Key("wb-proj-qa-stop")
					checkbox.Checkbox(c, &state.Draft.NewActionStopOnArchive, checkbox.Options{
						Label: wbText(locale, "删树时自动停", "Stop on archive"),
					})
					ui.Box(c).Grow(1).MinWidth(0)
					canAddQA := strings.TrimSpace(state.Draft.NewActionName) != "" &&
						strings.TrimSpace(state.Draft.NewActionCommand) != ""
					c.Key("wb-proj-qa-add")
					button.Button(c, wbText(locale, "添加命令", "Add action"), button.Options{
						Icon: icons.Plus(),
						Style: button.Style{
							Variant:      button.Neutral,
							Size:         button.Compact,
							Disabled:     !canAddQA,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
						state.Draft.addQuickAction()
					})
				})
			})
		})
	})
}

func formatQuickActionBadge(act projectQuickAction, inherited bool, locale string) string {
	var parts []string
	if act.AutoRunOnCreate {
		parts = append(parts, wbText(locale, "自动运行", "Auto-run"))
	}
	if act.StopOnArchive {
		parts = append(parts, wbText(locale, "删树停止", "Stop on archive"))
	}
	if inherited {
		parts = append(parts, wbText(locale, "通用", "Shared"))
	}
	return strings.Join(parts, " · ")
}

func renderConfigInfoNote(c *ui.Context, _ theme.Tokens, text string) {
	surface.Banner(c, surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		Message:    text,
		Borderless: true,
	})
}

func renderInheritedHookPreview(c *ui.Context, tok theme.Tokens, text string) {
	ui.Text(c, text).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
		TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
}

func formatTeardownTimeoutID(sec int) string {
	switch sec {
	case 120:
		return "120"
	case 300:
		return "300"
	default:
		return "60"
	}
}
