package workbench

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type projectAutomationEditor struct {
	*projectConfig
	cfg  *projectAutomationConfig
	node string
}

func (f *projectConfig) automationSection(tab string) {
	locale := f.locale
	git := f.Draft.Kind == projectKindGit
	if !git {
		title := wbText(locale, "生命周期脚本", "Lifecycle hooks")
		text := wbText(locale, "建树/删树生命周期脚本仅适用于 Git 仓库项目；快捷命令可直接用于普通文件夹。",
			"Setup and Teardown hooks apply to Git repos; Quick Actions work in plain folders too.")
		if tab == projectConfigTabCarryOver {
			title = wbText(locale, "随树带入", "Worktree Carry-Over")
			text = wbText(locale, "Worktree 随树带入仅适用于 Git 仓库项目。", "Worktree carry-over applies to Git repository projects only.")
		}
		settings.Section(settings.SectionOptions{Title: prop.Str(title), Surface: settings.SurfaceGrouped}, func(sec *settings.Scope) {
			sec.Block(settings.BlockOptions{}, func() {
				surface.Banner(surface.BannerOptions{Tone: wbBannerTone(surface.BannerNeutral), Message: prop.Str(text), Borderless: true})
			})
		})
		if tab == projectConfigTabCarryOver {
			return
		}
	} else if f.Draft.Scope == projectScopeGlobal && len(*f.bindings.Peek()) > 0 {
		f.scopeCard()
	}
	type selection struct {
		node  string
		reset uint64
	}
	ui.DynamicOn(func() selection { return selection{f.nodeScope.Get(), f.reset.Get()} }, func(_ selection) {
		e := projectAutomationEditor{projectConfig: f, cfg: f.Draft.activeAutomation(), node: f.Draft.activeNodeID()}
		if tab == projectConfigTabCarryOver {
			e.symlinks()
			e.copies()
		} else {
			if git {
				e.hooks()
			}
			e.quickActions()
		}
	})
}

func (f *projectConfig) scopeCard() {
	locale := f.locale
	overridden := ui.NewMemo(func() bool {
		f.automation.Get()
		return f.Draft.hasNodeOverride(f.nodeScope.Get())
	})
	choices := func() []picker.SelectOption {
		f.automation.Get()
		opts := []picker.SelectOption{{ID: projectConfigScopeShared, Label: wbText(locale, "全部节点通用", "All nodes"), Meta: wbText(locale, "共享默认", "Shared"), Icon: icons.Globe()}}
		for _, b := range *f.bindings.Get() {
			meta := wbText(locale, "继承通用", "Inherited")
			if f.Draft.hasNodeOverride(b.NodeID) {
				meta = wbText(locale, "已覆写", "Overridden")
			}
			opts = append(opts, picker.SelectOption{ID: b.NodeID, Label: b.NodeID, Meta: meta, Icon: nodeHostIcon(b.NodeID)})
		}
		return opts
	}
	settings.Section(settings.SectionOptions{Surface: settings.SurfaceGrouped}, func(sec *settings.Scope) {
		sec.Row(settings.RowOptions{
			Title: wbProp(locale, "配置作用域", "Configuration scope"),
			Description: func() string {
				if f.nodeScope.Get() == projectConfigScopeShared {
					return wbText(locale, "默认所有节点共享这套规则；需要给特定节点单独调整路径或脚本时，可切换对应节点覆写。",
						"All nodes share these rules by default; select a specific node to override paths or scripts for that host.")
				}
				if overridden.Get() {
					return wbText(locale, "当前节点已启用专属覆写，不再跟随全部节点通用配置。", "This node uses custom overrides instead of the shared defaults.")
				}
				return wbText(locale, "当前正继承「全部节点通用」配置；修改任意项将转为该节点专属覆写。",
					"Inheriting shared defaults; editing any field creates a node-specific override.")
			},
			Badge: func() string {
				if f.nodeScope.Get() == projectConfigScopeShared {
					return ""
				}
				if overridden.Get() {
					return wbText(locale, "已覆写", "Overridden")
				}
				return wbText(locale, "继承通用", "Inherited")
			},
			BadgeTone: func() settings.Tone {
				if overridden.Get() {
					return settings.ToneAccent
				}
				return settings.ToneNeutral
			},
			Modified: overridden.Get,
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceTight), s.NoShrink(true)).Children(func() {
				ui.Show(overridden, func() {
					reset := button.Button(wbText(locale, "恢复继承", "Reset to inherited"), button.Options{
						Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Compact},
					})
					onProjectClick(reset, func() {
						if !f.current() {
							return
						}
						f.Draft.resetNodeOverride(f.Draft.activeNodeID())
						bumpRev(f.reset)
						bumpRev(f.automation)
					})
				})
				wbWithReduced(f.reduced, func() {
					picker.Select(f.nodeScope, choices, picker.SelectOptions{
						Label: wbProp(locale, "配置作用域", "Configuration scope"), PopupWidth: projectsConfigScopePopupW,
						OnChange: func() {
							if !f.current() {
								return
							}
							f.Draft.ConfigNodeScope = f.nodeScope.Peek()
							f.Draft.clearInlineInputs()
						},
					}).Style(s.Width(projectsConfigScopePickerW), s.NoShrink(true))
				}, s.NoShrink(true))
			})
		})
	})
}

func (e projectAutomationEditor) edited() {
	if e.node != "" {
		e.Draft.promoteNodeOverride(e.node)
	}
	bumpRev(e.automation)
}

func (e projectAutomationEditor) hooks() {
	locale := e.locale
	settings.Section(settings.SectionOptions{
		Title:       wbProp(locale, "生命周期脚本", "Lifecycle hooks"),
		Description: wbProp(locale, "在新建与移除 Worktree 时自动执行的准备与清理命令。", "Commands run automatically when creating or removing a Worktree."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		e.hookRow(sec, true)
		e.hookRow(sec, false)
	})
}

func (e projectAutomationEditor) hookRow(sec *settings.Scope, setup bool) {
	locale := e.locale
	h := &e.cfg.Hooks
	shared := e.Draft.Automation.Hooks
	title := wbText(locale, "删树前（Teardown）", "Pre-remove (Teardown)")
	label := wbText(locale, "Teardown 覆写策略", "Teardown override policy")
	skipped := wbText(locale, "此节点删树前跳过 Teardown 脚本", "Teardown script skipped on this node")
	preview := strings.TrimSpace(shared.TeardownCommand)
	policy := ui.NewSignal(string(h.effectiveTeardownPolicy()))
	field := &h.TeardownPolicy
	if setup {
		title = wbText(locale, "建树后（Setup）", "Post-create (Setup)")
		label = wbText(locale, "Setup 覆写策略", "Setup override policy")
		skipped = wbText(locale, "此节点建树后跳过 Setup 脚本", "Setup script skipped on this node")
		preview = strings.TrimSpace(shared.SetupCommand)
		policy = ui.NewSignal(string(h.effectiveSetupPolicy()))
		field = &h.SetupPolicy
	}
	var trailing func()
	if e.node != "" {
		trailing = func() {
			wbWithReduced(e.reduced, func() {
				picker.Select(policy, []picker.SelectOption{
					{ID: string(hookPolicyInherit), Label: wbText(locale, "继承通用", "Inherit")},
					{ID: string(hookPolicyAppend), Label: wbText(locale, "追加执行", "Append")},
					{ID: string(hookPolicyLocal), Label: wbText(locale, "仅此节点", "Local only")},
					{ID: string(hookPolicyDisable), Label: wbText(locale, "跳过脚本", "Disable")},
				}, picker.SelectOptions{
					Label: prop.Str(label), PopupWidth: projectsConfigPolicyPopupW,
					OnChange: func() {
						*field = projectHookPolicy(policy.Peek())
						if *field != hookPolicyInherit {
							e.edited()
						} else {
							bumpRev(e.automation)
						}
					},
				}).Style(s.Width(projectsConfigPolicyW), s.NoShrink(true))
			}, s.NoShrink(true))
		}
	}
	sec.StackedRow(settings.StackedRowOptions{
		Title: prop.Str(title), HeaderTrailing: trailing,
		Description: func() string {
			if setup && e.node != "" && projectHookPolicy(policy.Get()) == hookPolicyAppend && preview != "" {
				return wbText(locale, "将在通用命令后追加：", "Runs after shared: ") + preview
			}
			return ""
		},
	}, func() {
		render := func() {
			if setup {
				e.setup()
			} else {
				e.teardown()
			}
		}
		if e.node == "" {
			render()
			return
		}
		ui.Show(func() bool {
			p := projectHookPolicy(policy.Get())
			return p == hookPolicyAppend || p == hookPolicyLocal
		}, render, func() {
			ui.Text(func() string {
				if projectHookPolicy(policy.Get()) == hookPolicyDisable {
					return skipped
				}
				v := preview
				if v == "" {
					v = wbText(locale, "未配置", "None")
				}
				if !setup {
					v = fmt.Sprintf("%s (%ds)", v, shared.effectiveTeardownTimeout())
				}
				return wbText(locale, "继承通用：", "Inherited: ") + v
			}).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
}

func (e projectAutomationEditor) setup() {
	locale := e.locale
	h := &e.cfg.Hooks
	text := ui.NewSignal(h.SetupCommand)
	e.followText(text, &h.SetupCommand, e.edited)
	wait := ui.NewSignal(h.WaitBeforeAgent)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		input.Input(text, input.Options{
			Label: wbProp(locale, "建树后脚本", "Setup command"), Placeholder: prop.Str("pnpm install"), Size: button.Small,
		}).Style(wbStyle(wbRecipeMonoFont))
		wbWithReduced(e.reduced, func() {
			checkbox.Checkbox(wait, checkbox.Options{
				Label: wbProp(locale, "等前置脚本完成后再启动 Agent", "Wait for setup before starting Agent"),
			}).OnChange(func() { h.WaitBeforeAgent = wait.Peek(); e.edited() })
		})
	})
}

func (e projectAutomationEditor) teardown() {
	locale := e.locale
	h := &e.cfg.Hooks
	text := ui.NewSignal(h.TeardownCommand)
	e.followText(text, &h.TeardownCommand, e.edited)
	timeout := ui.NewSignal(formatTeardownTimeoutID(h.effectiveTeardownTimeout()))
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			input.Input(text, input.Options{
				Label: wbProp(locale, "删树前脚本", "Teardown command"), Placeholder: prop.Str("docker compose down"), Size: button.Small,
			}).Style(wbStyle(wbRecipeMonoFont))
		})
		wbWithReduced(e.reduced, func() {
			picker.Select(timeout, []picker.SelectOption{{ID: "60", Label: "60s"}, {ID: "120", Label: "120s"}, {ID: "300", Label: "300s"}}, picker.SelectOptions{
				Label: wbProp(locale, "删树超时", "Teardown timeout"), PopupWidth: projectsConfigTimeoutPopupW,
				OnChange: func() {
					if n, err := strconv.Atoi(timeout.Peek()); err == nil && n > 0 {
						e.Draft.TeardownTimeoutID = timeout.Peek()
						h.TeardownTimeoutSec = n
						e.edited()
					}
				},
			}).Style(s.Width(projectsConfigTimeoutWidth), s.NoShrink(true))
		}, s.NoShrink(true))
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

func (e projectAutomationEditor) text(field *string) *ui.Signal[string] {
	v := ui.NewSignal(*field)
	e.followText(v, field, nil)
	return v
}

func (e projectAutomationEditor) check(field *bool, label string) *ui.Signal[bool] {
	v := ui.NewSignal(*field)
	wbWithReduced(e.reduced, func() {
		checkbox.Checkbox(v, checkbox.Options{Label: prop.Str(label)}).OnChange(func() { *field = v.Peek() })
	})
	return v
}

func (e projectAutomationEditor) addButton(label string, a, b *ui.Signal[string], add func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0))
	addButton := button.Button(label, button.Options{
		Icon: icons.Plus,
		Style: button.Style{
			Variant: button.Neutral, Size: button.Compact,
		},
	}).Disabled(func() bool { return strings.TrimSpace(a.Get()) == "" || strings.TrimSpace(b.Get()) == "" })
	onProjectClick(addButton, add)
}

func (e projectAutomationEditor) removeButton(label string, remove func()) {
	removeButton := button.IconButton(label, icons.X(), button.Style{
		Variant: button.Quiet, Size: button.Compact,
	})
	onProjectClick(removeButton, func() {
		remove()
		bumpRev(e.automation)
	})
}

// Rules and actions are added or removed as units. Existing rows keep
// their controls when deleting a neighbor changes their position.
func (e projectAutomationEditor) automationRows(ids func() []string, row func(int)) {
	indices := make(map[string]int)
	ui.For(func() []string {
		e.automation.Get()
		keys := ids()
		clear(indices)
		for i, key := range keys {
			indices[key] = i
		}
		return keys
	}, stringKey, func(id string) { row(indices[id]) })
}

func (e projectAutomationEditor) symlinks() {
	locale, d := e.locale, &e.Draft
	settings.Section(settings.SectionOptions{
		Title:       wbProp(locale, "软链共享", "Symlinks / Junctions"),
		Description: wbProp(locale, "新建 Worktree 时将宿主机目录软链入新树，避免重复同步大目录或文档。", "Link host directories into new Worktrees without duplicating large folders."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		row := func(rule projectSymlinkRule, shared bool) {
			var control func()
			badge := ""
			if rule.AutoGitExclude {
				badge = ".git/info/exclude"
			}
			if shared {
				if badge != "" {
					badge += " · "
				}
				badge += wbText(locale, "通用", "Shared")
			} else {
				control = func() {
					e.removeButton(wbText(locale, "删除软链 · "+rule.TargetPath, "Remove symlink · "+rule.TargetPath), func() { d.removeSymlink(rule.ID) })
				}
			}
			sec.Row(settings.RowOptions{
				Leading: func() {
					ui.Icon(icons.Link2()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
				},
				Title: prop.Str(rule.TargetPath), Description: prop.Str("→ " + rule.SourcePath), Badge: prop.Str(badge), BadgeTone: func() settings.Tone { return settings.ToneNeutral },
			}, control)
		}
		if e.node != "" {
			for _, r := range d.Automation.Symlinks {
				row(r, true)
			}
		}
		e.automationRows(func() []string {
			ids := make([]string, len(e.cfg.Symlinks))
			for i, item := range e.cfg.Symlinks {
				ids[i] = item.ID
			}
			return ids
		}, func(i int) { row(e.cfg.Symlinks[i], false) })
		sec.Block(settings.BlockOptions{}, func() {
			target, source := e.text(&d.NewSymlinkTarget), e.text(&d.NewSymlinkSource)
			var exclude *ui.Signal[bool]
			add := func() {
				if d.addSymlink() {
					target.Set("")
					source.Set("")
					exclude.Set(d.NewSymlinkExclude)
					bumpRev(e.automation)
				}
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Show(func() bool {
					e.automation.Get()
					return len(e.cfg.Symlinks) == 0 && (e.node == "" || len(d.Automation.Symlinks) == 0)
				}, func() {
					ui.Text(wbText(locale, "暂无软链规则", "No symlink rules configured")).Style(wbStyle(wbRecipeCaptionRoleMuted))
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						input.Input(target, input.Options{
							Label:       wbProp(locale, "Worktree 内路径", "Worktree relative path"),
							Placeholder: wbProp(locale, "如 docs-local", "e.g. docs-local"), Size: button.Small,
						}).Style(wbStyle(wbRecipeMonoFont))
					})
					ui.Text("→").Style(wbStyle(wbRecipeMutedCaption), s.NoShrink(true)).AccessHidden(true)
					ui.Column().Style(s.Grow(2), s.MinWidth(0)).Children(func() {
						input.Input(source, input.Options{
							Label:       wbProp(locale, "源目录路径", "Source directory path"),
							Placeholder: wbProp(locale, "如 ~/notes/studio-docs", "e.g. ~/notes/studio-docs"), Size: button.Small,
						}).OnSubmit(add).Style(wbStyle(wbRecipeMonoFont))
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
					exclude = e.check(&d.NewSymlinkExclude, wbText(locale, "写入 .git/info/exclude", "Add to .git/info/exclude"))
					e.addButton(wbText(locale, "添加软链", "Add symlink"), target, source, add)
				})
			})
		})
	})
}

func (e projectAutomationEditor) copies() {
	locale, d := e.locale, &e.Draft
	settings.Section(settings.SectionOptions{
		Title:       wbProp(locale, "独立复制", "Private copies"),
		Description: wbProp(locale, "按 .worktreeinclude 规则将未提交的本地文件独立复制到每个新 Worktree。", "Copy gitignored local files independently into each new Worktree (.worktreeinclude)."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		sec.Block(settings.BlockOptions{}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
				ui.Show(func() bool {
					e.automation.Get()
					return len(e.cfg.CopyPatterns) > 0 || e.node != "" && len(d.Automation.CopyPatterns) > 0
				}, func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
						if e.node != "" {
							for _, pat := range d.Automation.CopyPatterns {
								p := pat
								wbWithReduced(e.reduced, func() {
									tag.Tag(p+" · "+wbText(locale, "通用", "shared"), tag.Options{Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle})
								})
							}
						}
						ui.For(func() []string { e.automation.Get(); return e.cfg.CopyPatterns }, stringKey, func(pattern string) {
							wbWithReduced(e.reduced, func() {
								tag.Tag(pattern, tag.Options{
									Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Outline,
									CloseLabel: wbProp(locale, "移除复制规则 · "+pattern, "Remove copy pattern · "+pattern),
									OnClose:    func() { d.removeCopyPattern(pattern); bumpRev(e.automation) },
								})
							})
						})
					})
				}, func() {
					ui.Text(wbText(locale, "暂无独立复制规则", "No copy patterns configured")).Style(wbStyle(wbRecipeCaptionRoleMuted))
				})
				value := e.text(&d.NewCopyPattern)
				add := func(string) {
					if d.addCopyPattern() {
						value.Set("")
						bumpRev(e.automation)
					}
				}
				input.ActionInput(value, input.ActionInputOptions{
					Input:  input.Options{Label: wbProp(locale, "复制路径规则", "Copy pattern"), Placeholder: prop.Str(".env, .env.local, config/*.local"), Size: button.Small},
					Action: wbProp(locale, "添加规则", "Add pattern"), Icon: icons.Plus, Variant: button.Neutral,
					OnSubmit: func(text string) {
						if strings.TrimSpace(text) != "" {
							add(text)
						}
					},
				}).Style(wbStyle(wbRecipeMonoFont))
			})
		})
	})
}

func (e projectAutomationEditor) quickActions() {
	locale, d := e.locale, &e.Draft
	settings.Section(settings.SectionOptions{
		Title:       wbProp(locale, "快捷命令", "Quick actions"),
		Description: wbProp(locale, "常用开发或测试入口；自动注入 $MILA_ROOT_PATH、$MILA_WORKTREE_PATH、$MILA_BRANCH 与 $MILA_PORT。", "One-click dev or test commands; injects $MILA_ROOT_PATH, $MILA_WORKTREE_PATH, $MILA_BRANCH, and $MILA_PORT."),
		Surface:     settings.SurfaceGrouped,
	}, func(sec *settings.Scope) {
		row := func(item projectQuickAction, shared bool) {
			var control func()
			if !shared {
				control = func() {
					e.removeButton(wbText(locale, "删除快捷命令 · "+item.Name, "Remove quick action · "+item.Name), func() { d.removeQuickAction(item.ID) })
				}
			}
			sec.Row(settings.RowOptions{
				Leading: func() {
					ui.Icon(icons.Terminal()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
				},
				Title: prop.Str(item.Name), Description: prop.Str(item.Command), Badge: prop.Str(formatQuickActionBadge(item, shared, locale)), BadgeTone: func() settings.Tone { return settings.ToneNeutral },
			}, control)
		}
		if e.node != "" {
			for _, a := range d.Automation.QuickActions {
				row(a, true)
			}
		}
		e.automationRows(func() []string {
			ids := make([]string, len(e.cfg.QuickActions))
			for i, item := range e.cfg.QuickActions {
				ids[i] = item.ID
			}
			return ids
		}, func(i int) { row(e.cfg.QuickActions[i], false) })
		sec.Block(settings.BlockOptions{}, func() {
			name, cmd := e.text(&d.NewActionName), e.text(&d.NewActionCommand)
			var run, stop *ui.Signal[bool]
			add := func() {
				if d.addQuickAction() {
					name.Set("")
					cmd.Set("")
					run.Set(false)
					stop.Set(false)
					bumpRev(e.automation)
				}
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Show(func() bool {
					e.automation.Get()
					return len(e.cfg.QuickActions) == 0 && (e.node == "" || len(d.Automation.QuickActions) == 0)
				}, func() {
					ui.Text(wbText(locale, "暂无快捷命令", "No quick actions configured")).Style(wbStyle(wbRecipeCaptionRoleMuted))
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
					ui.Column().Style(s.Width(projectsConfigQANameWidth), s.NoShrink(true)).Children(func() {
						input.Input(name, input.Options{Label: wbProp(locale, "命令名称", "Action name"), Placeholder: wbProp(locale, "名称，如 开发服", "Name, e.g. Dev server"), Size: button.Small})
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						input.Input(cmd, input.Options{
							Label:       wbProp(locale, "命令内容", "Action command"),
							Placeholder: wbProp(locale, "命令，如 pnpm dev", "Command, e.g. pnpm dev"),
							Size:        button.Small,
						}).OnSubmit(add).Style(wbStyle(wbRecipeMonoFont))
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceControl), s.Wrap(true)).Children(func() {
					run = e.check(&d.NewActionAutoRun, wbText(locale, "建树后自动跑", "Auto-run on create"))
					stop = e.check(&d.NewActionStopOnArchive, wbText(locale, "删树时自动停", "Stop on archive"))
					e.addButton(wbText(locale, "添加命令", "Add action"), name, cmd, add)
				})
			})
		})
	})
}
