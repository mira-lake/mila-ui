package workbench

import "github.com/egoist/mygo/ui"

type sessionTabEnvironment struct {
	meta                                                    b2ContextMeta
	primary                                                 bool
	workingMinimal, hideActivity, planTint, hideUsageBorder bool
}

func (s *State) tabEnvironment(ctx b1ViewContext, tab *b1Tab) sessionTabEnvironment {
	var wtPath string
	hasWorktree := ctx.worktreeID != ""
	isPrimaryWorktree := false
	if hasWorktree {
		if m := s.nav.worktreeMeta[ctx.worktreeID]; m != nil {
			wtPath = m.path
		}
		if wt := s.nav.findWorktreeByID(ctx.worktreeID); wt != nil {
			isPrimaryWorktree = wt.Primary
		}
	}
	envNode := ctx.node
	if envNode == "" && ctx.projectID != "" {
		if proj, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
				envNode = primary.NodeID
			} else if proj.PinnedNodeID != "" {
				envNode = proj.PinnedNodeID
			}
		}
	}
	hasActiveWorkers := false
	for _, sess := range ctx.sessions {
		if sess.ID == tab.ownerSessionID {
			hasActiveWorkers = sess.ActiveWorkers > 0
			break
		}
	}

	return sessionTabEnvironment{
		meta: b2ContextMeta{
			projectLabel:     ctx.projectLabel,
			branch:           ctx.branch,
			node:             envNode,
			directory:        wtPath,
			hasWorktree:      hasWorktree,
			hasActiveWorkers: hasActiveWorkers,
		},
		primary:         isPrimaryWorktree,
		workingMinimal:  s.uiPrefs.workingMinimal,
		hideActivity:    s.uiPrefs.workingHideActivity,
		planTint:        s.uiPrefs.composerPlanTint,
		hideUsageBorder: s.uiPrefs.composerHideUsageBorder,
	}
}

func (s *State) renderB1SessionTab(locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	if tab.cliViewport {
		renderCLISessionViewport(&tab.cli, locale, reduced)
		return
	}
	s.c1.init()

	ui.DynamicOn(func() sessionTabEnvironment {
		s.observeWorkspace()
		return s.tabEnvironment(s.resolveActiveB1View(), tab)
	}, func(env sessionTabEnvironment) {
		b2Data := defaultSessionB2Data(locale, env.meta, func() {
			if s.isActiveB1Tab(ctx.key, tab) {
				s.c1Panel = c1PanelCollaboration
				s.setToolClosed(false)
			}
		})

		renderSessionView(&tab.sessionView, sessionViewOptions{
			Locale:        locale,
			Placeholder:   wbText(locale, "输入指令，或按 @ 引用文件、/ 调用命令…", "Ask anything, type @ for files or / for commands…"),
			ReduceMotion:  reduced,
			OnPrefsChange: s.workspaceChanged,
			WorkspaceFilesFunc: func() []string {
				s.observeWorkspace()
				return s.c1.filePaths()
			},
			B2Prefs:         &s.b2Prefs,
			B2Data:          b2Data,
			WorkingMinimal:  env.workingMinimal,
			WorkingHideAct:  env.hideActivity,
			PlanTint:        env.planTint,
			HideUsageBorder: env.hideUsageBorder,
			EnvFooter: &sessionEnvFooterData{
				VisibleFunc: func() bool {
					s.observeWorkspace()
					return !s.hideSessionEnvFooter
				},
				Node:              env.meta.node,
				ProjectLabel:      env.meta.projectLabel,
				Branch:            env.meta.branch,
				IsPrimaryWorktree: env.primary,
				HasWorktree:       env.meta.hasWorktree,
				OnHide: func() {
					if s.isActiveB1Tab(ctx.key, tab) {
						s.hideSessionEnvFooter = true
						s.workspaceChanged()
					}
				},
			},
			OnOpenChanges: func(path string) {
				if s.isActiveB1Tab(ctx.key, tab) {
					s.openChangeInC1Changes(path)
				}
			},
			OnOpenFile: func(path string) {
				if s.isActiveB1Tab(ctx.key, tab) {
					s.openFileInC1Files(path)
				}
			},
			ProviderRemaining: func(providerID string) (float64, bool) {
				s.observeWorkspace()
				return s.providerRemaining(providerID)
			},
		})
	})
}
