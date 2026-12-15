package workbench

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type projectAddForm struct {
	*projectForm
	mode            *ui.Signal[string]
	node, path, url *ui.Signal[string]
	source          *ui.Signal[*pathpicker.State]
	inspection      *ui.Signal[*nodeDirInspection]
	dedup           ui.Reader[*projectDedupResult]
}

func renderProjectAddDialog(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
) {
	ui.DynamicOn(func() *ui.ScrollState {
		state.observe()
		if state.DialogOpen && state.Draft.EditingID == "" {
			return state.DialogScroll
		}
		return nil
	}, func(owner *ui.ScrollState) {
		if owner == nil {
			return
		}
		d := &state.Draft
		f := &projectAddForm{
			projectForm: newProjectForm(state, projects, nodes, locale, reduced),
			mode:        ui.NewSignal(string(d.effectiveAddMode())),
			node:        ui.NewSignal(d.NodeID),
			path:        ui.NewSignal(d.Path),
			url:         ui.NewSignal(d.CloneURL),
			inspection:  ui.NewSignalFunc(new(d.Inspection), func(a, b *nodeDirInspection) bool { return *a == *b }),
			source:      ui.NewSignal(state.pathPicker),
		}
		f.followText(f.url, &d.CloneURL, func() {
			state.syncDraftCloneURLChange()
			f.path.Set(d.Path)
		})
		f.dedup = ui.NewMemoFunc(func() *projectDedupResult {
			id := f.node.Get()
			f.observeRecords()
			if projectAddMode(f.mode.Get()) == projectAddModeClone {
				return new(state.evaluateCloneDedup(projectList(projects), id, f.path.Get(), f.url.Get()))
			}
			if in := *f.inspection.Get(); in.isSelectable() {
				return new(state.evaluateAddDedup(projectList(projects), id, in.effectivePath(), in.RemoteURL))
			}
			return &projectDedupResult{}
		}, func(a, b *projectDedupResult) bool { return *a == *b })
		surface.Dialog(ui.NewSignal(true), surface.DialogOptions{
			Title: wbProp(locale, "新增项目", "New project"), Icon: icons.FolderGit2(), Width: projectsDialogWidth, OnDismiss: f.cancel,
		}, f.body, func() {
			f.actions(func() string {
				if f.dedup.Get().Kind == projectDedupBindGlobal {
					return wbText(locale, "绑定到已有项目", "Bind to existing project")
				}
				return wbText(locale, "创建项目", "Create project")
			}, onSaved)
		}, owner)
	})
}

func (f *projectAddForm) refreshSource() {
	f.source.Set(f.pathPicker)
	f.inspection.Set(new(f.Draft.Inspection))
	f.path.Set(f.Draft.Path)
	f.refresh()
}

func (f *projectAddForm) body() {
	locale := f.locale
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceGroup)).Children(func() {
		wbWithReduced(f.reduced, func() {
			segmented.Segmented(f.mode, []segmented.SegmentOption{
				{ID: string(projectAddModeExisting), Label: wbText(locale, "目录", "Directory"), Icon: icons.FolderOpen()},
				{ID: string(projectAddModeClone), Label: wbText(locale, "克隆仓库", "Clone repository"), Icon: icons.Download()},
			}, segmented.Options{
				Label: wbProp(locale, "添加方式", "Add mode"), Size: button.Small, Block: true,
				OnChange: func(id string) {
					if !f.current() {
						return
					}
					f.syncDraftAddModeChange(projectAddMode(id))
					f.resetPathPickerForNode(f.Draft.NodeID)
					f.refreshSource()
				},
			})
		}, s.Width(s.Fill), s.MinWidth(0))
		ui.DynamicOn(func() projectAddMode { return projectAddMode(f.mode.Get()) }, func(mode projectAddMode) {
			clone := mode == projectAddModeClone
			if clone {
				f.cloneSource()
			}
			f.destination(clone)
		})
		ui.Show(func() bool { return f.dedup.Get().Kind != projectDedupBindGlobal }, func() {
			f.nameFields(false)
			ui.DynamicOn(func() projectAddMode { return projectAddMode(f.mode.Get()) }, func(mode projectAddMode) {
				if mode == projectAddModeClone {
					f.addScope(false)
					return
				}
				ui.Show(func() bool { return f.dedup.Get().Kind == projectDedupNone && f.inspection.Get().isSelectable() }, func() {
					ui.DynamicOn(func() nodeDirInspection { return *f.inspection.Get() }, f.initialization)
				})
			})
		})
		ui.Show(func() bool {
			if f.message.Get() == "" {
				return false
			}
			if f.field.Get() != "path" {
				return true
			}
			k := f.dedup.Get().Kind
			if k == projectDedupExactBinding || k == projectDedupNodeAlreadyBound {
				return false
			}
			return projectAddMode(f.mode.Get()) != projectAddModeExisting || f.message.Get() != f.inspection.Get().errorMessage(locale)
		}, func() {
			ui.Text(f.message).Style(wbStyle(wbRecipeCaptionRoleDanger))
		})
	})
}

func (f *projectAddForm) notice() {
	ui.Dynamic(func() {
		renderProjectAddDedupNotice(*f.dedup.Get(), f.node.Get(), f.locale)
	})
}

func (f *projectAddForm) cloneSource() {
	locale := f.locale
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		lbl := ui.Text(wbText(locale, "Git 仓库地址", "Git repository URL")).Style(wbStyle(wbRecipeLabelRolePrimary))
		input.Input(f.url, input.Options{
			Placeholder: wbProp(locale, "git@github.com:org/repo.git 或 https://...", "git@github.com:org/repo.git or https://..."),
			Icon:        icons.Link2, Invalid: f.invalid("remote"),
		}).Style(wbStyle(wbRecipeMonoFont)).LabelledBy(lbl)
		ui.Text(wbText(locale, "使用目标节点已配置的 SSH 密钥或 Git 凭据，无需在此登录",
			"Uses target node's existing SSH keys or Git credentials; no separate sign-in required")).Style(wbStyle(wbRecipeCaptionRoleMuted))
		f.notice()
	})
}

func (f *projectAddForm) destination(clone bool) {
	locale := f.locale
	title := wbText(locale, "服务器与目录", "Node & directory")
	nodeLabel := wbText(locale, "所在节点", "Node")
	pathLabel := wbText(locale, "项目目录", "Directory path")
	dialogTitle := wbText(locale, "选择项目目录 · ", "Select directory · ")
	policy := pathpicker.CreateExplicit
	if clone {
		title = wbText(locale, "落地节点与保存目录", "Target node & destination")
		nodeLabel = wbText(locale, "落地节点", "Target node")
		pathLabel = wbText(locale, "保存目录", "Destination directory")
		dialogTitle = wbText(locale, "选择保存目录 · ", "Select destination · ")
		policy = pathpicker.CreateAuto
	}
	fs := f.ensureFS()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		ui.Text(title).Style(wbStyle(wbRecipeLabelRolePrimary))
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
			wbWithReduced(f.reduced, func() {
				picker.Select(f.node, projectNodeSelectOptions(f.nodes, locale), picker.SelectOptions{
					Label: prop.Str(nodeLabel), Placeholder: wbProp(locale, "选择节点", "Select node"), PopupWidth: projectsNodePopupWidth,
					Invalid: f.invalid("node"),
					OnChange: func() {
						if !f.current() {
							return
						}
						f.Draft.NodeID = f.node.Peek()
						f.syncDraftNodeChange()
						f.refreshSource()
					},
				}).Style(s.Width(projectsNodeSelectWidth), s.NoShrink(true))
			}, s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.DynamicOn(f.source.Get, func(st *pathpicker.State) {
					id := f.node.Peek()
					change := func(confirmed bool) {
						if !f.current() || f.pathPicker != st {
							return
						}
						f.Draft.Path = f.path.Peek()
						f.syncDraftPathChange(confirmed)
						f.refreshSource()
					}
					opts := fs.pickerOptionsWithPolicy(id, st, locale, f.reduced, "", policy, func(pathpicker.ConfirmEvent) { change(true) })
					opts.Placeholder = func() string {
						slug := "studio-app"
						if clone {
							slug = "repo"
							if _, v, ok := parseCanonicalGitRemote(strings.TrimSpace(f.url.Get())); ok && v != "" {
								slug = v
							}
						} else if v := sanitizeProjectSlug(f.name.Get()); v != "" {
							slug = v
						}
						return joinNodeStylePath(fs.defaultStartPath(id), slug, fs.styleForNode(id))
					}
					wbWithReduced(f.reduced, func() {
						pathpicker.PathInput(f.path, st, pathpicker.InputOptions{
							Label: prop.Str(pathLabel), DialogTitle: prop.Str(dialogTitle + id),
							Invalid: func() bool {
								k := f.inspection.Get().Kind
								return f.field.Get() == "path" || !clone && (k == dirInspectUnsafe || k == dirInspectBareRepo)
							},
							OnChange: func(string) { change(false) }, Options: opts,
						})
					}, s.Width(s.Fill), s.MinWidth(0))
				})
			})
		})
		if !clone {
			ui.DynamicOn(func() nodeDirInspection { return *f.inspection.Get() }, func(in nodeDirInspection) { renderProjectAddInspectionStatus(in, locale, f.reduced) })
			f.notice()
			return
		}
		preview := ui.NewMemo(func() string {
			id, path := f.node.Get(), f.path.Get()
			if _, slug, ok := parseCanonicalGitRemote(strings.TrimSpace(f.url.Get())); ok && strings.TrimSpace(path) != "" {
				resolved := fs.resolveCloneDestination(id, path, slug)
				norm := normalizeNodePath(path, fs.styleForNode(id))
				if resolved != "" && norm != "" && !fs.samePathOnNode(id, resolved, norm) {
					return wbText(locale, "将克隆至：", "Will clone to: ") + resolved
				}
			}
			return ""
		})
		ui.Show(func() bool { return preview.Get() != "" }, func() {
			ui.Text(preview).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
}

func (f *projectAddForm) initialization(in nodeDirInspection) {
	locale := f.locale
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		if in.Kind == dirInspectPlainFolder {
			initGit := ui.NewSignal(f.Draft.InitGit)
			wbWithReduced(f.reduced, func() {
				checkbox.Checkbox(initGit, checkbox.Options{
					Label: wbProp(locale, "初始化为 Git 仓库（自动创建初始提交以启用 Worktree）", "Initialize as Git repo (creates initial commit for Worktrees)"),
				}).OnChange(func() {
					if f.current() {
						f.Draft.InitGit = initGit.Peek()
					}
				})
			})
			f.addScope(true)
			ui.Text(wbText(locale, "普通文件夹与本地无远端仓库默认单节点", "Plain folders and local-only repos default to single-node")).Style(wbStyle(wbRecipeCaptionRoleMuted))
			return
		}
		_, _, valid := parseCanonicalGitRemote(strings.TrimSpace(in.RemoteURL))
		f.addScope(!valid)
		if valid {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Link2()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
				ui.Text(wbText(locale, "远端：", "Remote: ")+in.RemoteURL).Style(wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption), s.SingleLine(true), s.Ellipsis("…")).Tooltip(in.RemoteURL)
			})
		} else {
			ui.Text(wbText(locale, "本地无远端仓库默认单节点，本地 Worktree 照常可用；后续配置远端可升级全局",
				"Local-only repos default to single-node with full local Worktree support; add a remote later to go global")).Style(wbStyle(wbRecipeCaptionRoleMuted))
		}
	})
}

func (f *projectAddForm) addScope(locked bool) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Column().Style(s.Width(projectsInlineLabelWidth), s.NoShrink(true)).Children(func() {
			ui.Text(wbText(f.locale, "节点范围", "Node scope")).Style(wbStyle(wbRecipeLabelRoleSecondary), s.SingleLine(true))
		})
		f.scopePicker(func() bool { return locked })
	})
}

func renderProjectAddInspectionStatus(
	insp nodeDirInspection,
	locale string,
	reduced bool,
) {
	switch insp.Kind {
	case dirInspectEmpty:
		return
	case dirInspectGitRepo:
		if canonID, _, okRemote := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL)); okRemote {
			wbWithReduced(reduced, func() {
				tag.Tag(wbText(locale,
					fmt.Sprintf("Git 仓库 · 已识别远端 (%s)", canonID),
					fmt.Sprintf("Git repo · remote detected (%s)", canonID)), tag.Options{
					Tone:    func() tag.Tone { return tag.TagSuccess },
					Variant: tag.Subtle,
					Icon:    icons.GitBranch,
				})
			})
			return
		}
		if insp.Unborn {
			wbWithReduced(reduced, func() {
				tag.Tag(wbText(locale,
					"Git 仓库 · 尚无提交（首次提交后可建 Worktree）",
					"Git repo · no commits yet (commit once to use Worktrees)"), tag.Options{
					Tone:    func() tag.Tone { return tag.TagWarning },
					Variant: tag.Subtle,
					Icon:    icons.TriangleAlert,
				})
			})
			return
		}
		wbWithReduced(reduced, func() {
			tag.Tag(wbText(locale,
				"Git 仓库 · 仅本地（支持本地 Worktree）",
				"Git repo · local only (local Worktrees supported)"), tag.Options{
				Tone:    func() tag.Tone { return tag.TagNeutral },
				Variant: tag.Subtle,
				Icon:    icons.GitBranch,
			})
		})
	case dirInspectPlainFolder:
		wbWithReduced(reduced, func() {
			tag.Tag(wbText(locale, "普通文件夹", "Plain folder"), tag.Options{
				Tone:    func() tag.Tone { return tag.TagNeutral },
				Variant: tag.Subtle,
				Icon:    icons.Folder,
			})
		})
	case dirInspectGitSubdir:
		surface.Banner(surface.BannerOptions{
			Tone: wbBannerTone(surface.BannerInfo),
			Message: wbProp(locale,
				"检测到仓库子目录，将按仓根注册："+insp.RepoRoot,
				"Subdirectory inside Git repo; will register repo root: "+insp.RepoRoot),
		})
	case dirInspectLinkedWorktree:
		surface.Banner(surface.BannerOptions{
			Tone: wbBannerTone(surface.BannerInfo),
			Message: wbProp(locale,
				"检测到已有 Worktree，将归并至主仓库："+insp.MainRepoRoot,
				"Linked Worktree detected; will consolidate to main repo: "+insp.MainRepoRoot),
		})
	case dirInspectUnsafe, dirInspectBareRepo:
		surface.Banner(surface.BannerOptions{
			Tone:    wbBannerTone(surface.BannerDanger),
			Icon:    icons.TriangleAlert,
			Message: prop.Str(insp.errorMessage(locale)),
		})
	case dirInspectNotFound:
		surface.Banner(surface.BannerOptions{
			Tone:    wbBannerTone(surface.BannerWarning),
			Icon:    icons.TriangleAlert,
			Message: prop.Str(insp.errorMessage(locale)),
		})
	}
}

func renderProjectAddDedupNotice(
	dedup projectDedupResult,
	nodeID string,
	locale string,
) {
	switch dedup.Kind {
	case projectDedupBindGlobal:
		surface.Banner(surface.BannerOptions{
			Tone: wbBannerTone(surface.BannerInfo),
			Message: wbProp(locale,
				fmt.Sprintf("已存在全局项目「%s」，确认后将直接把 %s 绑定到该项目（不重复创建）", dedup.ProjectName, nodeID),
				fmt.Sprintf("Global project \"%s\" already exists; confirming will bind %s to it without creating a duplicate", dedup.ProjectName, nodeID)),
		})
	case projectDedupExactBinding:
		surface.Banner(surface.BannerOptions{
			Tone:    wbBannerTone(surface.BannerDanger),
			Icon:    icons.TriangleAlert,
			Message: prop.Str(formatDuplicateBindingError(dedup.ProjectName, locale)),
		})
	case projectDedupNodeAlreadyBound:
		surface.Banner(surface.BannerOptions{
			Tone:    wbBannerTone(surface.BannerWarning),
			Icon:    icons.TriangleAlert,
			Message: prop.Str(formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale)),
		})
	}
}
