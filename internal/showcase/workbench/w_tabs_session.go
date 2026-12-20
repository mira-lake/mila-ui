package workbench

import "github.com/egoist/mygo/ui"

type sessionTabEnvironment struct {
	meta                                                    b2ContextMeta
	primary                                                 bool
	workingMinimal, hideActivity, planTint, hideUsageBorder bool
}

// workspaceLocation is the shared identity for the session, the inspector
// and file actions. A project folder has a directory but no Git branch.
type workspaceLocation struct {
	parent                                navParentKey
	projectLabel, node, directory, branch string
}

func (l workspaceLocation) environment(locale string) string {
	if l.parent.worktreeID != "" {
		return "Worktree"
	}
	return wbText(locale, "本地", "Local")
}

func (s *State) workspaceLocation(ctx b1ViewContext) workspaceLocation {
	node, directory, branch := s.resolveB1TabWorkspaceContext(ctx)
	return workspaceLocation{
		parent:       navParentKey{ctx.projectID, ctx.worktreeID},
		projectLabel: ctx.projectLabel, node: node, directory: directory,
		branch: branch,
	}
}

func (s *State) tabEnvironment(ctx b1ViewContext, tab *b1Tab) sessionTabEnvironment {
	location := s.workspaceLocation(ctx)
	isPrimaryWorktree := false
	if ctx.worktreeID != "" {
		if wt := s.nav.findWorktreeByID(ctx.worktreeID); wt != nil {
			isPrimaryWorktree = wt.Primary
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
			workspaceLocation: location,
			hasActiveWorkers:  hasActiveWorkers,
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
	panels := s.panels()

	ui.DynamicOn(func() sessionTabEnvironment {
		s.observeWorkspace()
		return s.tabEnvironment(s.resolveActiveB1View(), tab)
	}, func(env sessionTabEnvironment) {
		alive := true
		ui.OnCleanup(func() { alive = false })
		current := func() bool { return alive && s.isActivePanels(panels) && s.isActiveB1Tab(ctx.key, tab) }
		b2Data := defaultSessionB2Data(locale, env.meta, func() {
			if current() {
				s.c1Panel = c1PanelCollaboration
				s.setToolClosed(false)
			}
		})

		renderSessionView(&tab.sessionView, sessionViewOptions{
			Locale:       locale,
			Placeholder:  wbText(locale, "输入指令，或按 @ 引用文件、/ 调用命令…", "Ask anything, type @ for files or / for commands…"),
			ReduceMotion: reduced,
			OnPrefsChange: func() {
				if current() {
					s.workspaceChanged()
				}
			},
			WorkspaceFilesFunc: func() []string {
				s.observeWorkspace()
				return panels.filePaths()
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
				HasWorktree:       env.meta.parent.worktreeID != "",
				OnHide: func() {
					if current() {
						s.hideSessionEnvFooter = true
						s.workspaceChanged()
					}
				},
			},
			OnOpenChanges: func(path string) {
				if current() {
					s.openChangeInC1Changes(path)
				}
			},
			OnOpenFile: func(path string) {
				if current() {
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
