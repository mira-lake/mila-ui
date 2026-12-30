package sidebarexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// WorkspaceModel holds host-owned workspace tree state, filter state, and preferences.
type WorkspaceModel struct {
	Workspace  sidebar.WorkspaceState
	Filter     sidebar.WorkspaceFilterState
	Prefs      sidebar.WorkspacePrefs
	Scroll     *ui.ScrollState
	SelectedID string
}

// ProjectNavigation02 demonstrates column-aligned worktree and session row trailing badges.
//
//mila:example Session-03
func ProjectNavigation02() {
	expanded := false
	// Worktree row trailing badges (left-to-right: rare shells -> purple workers -> right-anchored running).
	session.ShellBadge(1, session.ShellBadgeOptions{Max: 9})
	if !expanded {
		session.WorkerBadge(3, session.WorkerBadgeOptions{
			Max:  9,
			Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
		})
		session.RunningBadge(1, session.RunningBadgeOptions{Max: 9})
	}
	// Session row trailing badges align column-for-column (runtime -> purple workers -> 28 DIP status slot).
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{})
	session.WorkerBadge(3, session.WorkerBadgeOptions{
		Max:  9,
		Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
	})
	session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
		Unread:           prop.True,
		QueuePaused:      prop.True,
		ReservePauseSlot: true,
	})

	// Column alignment across worktree and session rows:
	// Collapsed worktree: [>_ 1] [• 3] [● 1]
	// Session row:        [Agent] [• 3] || ●
}

// ProjectNavigation03 demonstrates slow hover cards for session and worktree rows
// coordinated through a shared hovercard.Scope, plus inline card content rendering.
//
//mila:example Sidebar-11
func ProjectNavigation03(
	navScope *hovercard.Scope,
	sessionTrigger, worktreeTrigger ui.Element,
	title string,
	orderedFields func([]string) []sidebar.SessionHoverField,
	openFamilyPanel func(),
) {
	// Shared scope coordinates 380ms slow dwell and warm handoff across triggers.
	ui.OnCleanup(navScope.Dismiss)
	sessionCardOpts := sidebar.SessionHoverCardOptions{
		ID:              "session-routing",
		Scope:           navScope,
		OpenDelay:       hovercard.SlowOpenDelay,
		WarmDelay:       hovercard.SlowWarmDelay,
		SuppressPreview: prop.False,
		Title:           prop.Str(title),
		Runtime:         func() session.RuntimeKind { return session.RuntimeAgent },
		Status: func() sidebar.SessionStatus {
			return sidebar.SessionStatus{Tone: session.Running, QueuePaused: true}
		},
		Fields:        func() []sidebar.SessionHoverField { return orderedFields([]string{"node", "worktree", "git", "queue"}) },
		ActiveWorkers: func() int { return 3 },
		FamilyWorkers: func() int { return 12 },
		OnOpenFamily:  openFamilyPanel,
	}
	worktreeCardOpts := sidebar.WorktreeHoverCardOptions{
		ID:              "wt-session-nav",
		Scope:           navScope,
		OpenDelay:       hovercard.SlowOpenDelay,
		WarmDelay:       hovercard.SlowWarmDelay,
		SuppressPreview: prop.False,
		Branch:          prop.Str("feat/session-nav"),
		ActiveShells:    func() []string { return []string{"zsh"} },
	}
	sidebar.SessionHoverCard(sessionTrigger, sessionCardOpts)
	sidebar.WorktreeHoverCard(worktreeTrigger, worktreeCardOpts)

	// Inline card content rendering
	sidebar.SessionHoverCardContent(sessionCardOpts)
	sidebar.WorktreeHoverCardContent(worktreeCardOpts)
}

// ProjectNavigation04 demonstrates a full worktree and session navigation tree
// with top-bar search/filter, spotlight shortcuts, and row-level overlay hooks.
//
//mila:example WorkspaceTree-01
func ProjectNavigation04(
	model *WorkspaceModel,
	visibleProjects func() []sidebar.WorkspaceProject,
	renderSidebarTopBar func(),
	attachWorktreeHoverAndMenu func(sidebar.WorkspaceProject, sidebar.WorkspaceWorktree, ui.Element),
	attachSessionHoverAndMenu func(sidebar.WorkspaceProject, *sidebar.WorkspaceWorktree, sidebar.WorkspaceSession, ui.Element),
) {
	if model.Scroll == nil {
		model.Scroll = ui.NewScrollState()
	}
	sidebar.WorkspaceTree(&model.Workspace, func() []sidebar.WorkspaceProject {
		model.Filter.Track()
		return visibleProjects()
	}, sidebar.WorkspaceTreeOptions{
		Label:               prop.Str("Workspace Navigation"),
		SelectedID:          func() string { model.Filter.Track(); return model.SelectedID },
		ShowWorktrees:       true,
		HideWorktreeGuides:  false,
		HideWorktreeNodes:   false,
		RuntimeTagMode:      sidebar.RuntimeTagHover,
		HideWorkerBadges:    false,
		BadgeTint:           theme.Tint{},
		StatusDotSemantics:  session.DotFull,
		StatusDotSaturation: session.DotStandard,
		Jump:                sidebar.WorkspaceJumpOptions{Enabled: prop.True},
		WorktreePeek:        sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.True},
		AnimateChanges:      true,
		Scroll:              model.Scroll,
		Filter:              &model.Filter,
		Header:              renderSidebarTopBar, // quick search + composable view/filter menu
		OnSelectSession: func(_, _, id string) {
			model.SelectedID = id
			model.Filter.Invalidate()
		},
		OnSelectWorktree: func(_, id string) {
			model.SelectedID = id
			model.Filter.Invalidate()
		},
		OnWorktreeRow: attachWorktreeHoverAndMenu,
		OnSessionRow:  attachSessionHoverAndMenu,
	}).Style(style.Width(340), style.Height(512))
}

// ProjectNavigation05 demonstrates navigation list preference rows synchronized
// live with a WorkspaceTree preview.
//
//mila:example WorkspaceTree-02
func ProjectNavigation05(
	model *WorkspaceModel,
	dotSemantics *ui.Signal[string],
	visibleProjects func() []sidebar.WorkspaceProject,
) {
	if model.Scroll == nil {
		model.Scroll = ui.NewScrollState()
	}
	showWorktrees := ui.NewSignal(model.Prefs.ShowWorktrees())
	ui.Watch(func() bool {
		model.Filter.Track()
		return model.Prefs.ShowWorktrees()
	}, func(show, _ bool) { showWorktrees.Set(show) })
	settings.Page(settings.PageOptions{MaxWidth: 720, Gap: 16}, func() {
		settings.Section(settings.SectionOptions{
			Title:       prop.Str("Hierarchy and status dots"),
			Description: prop.Str("Control worktree grouping and resting dot density."),
		}, func(s *settings.Scope) {
			s.Row(settings.RowOptions{
				Title:       prop.Str("Show Git worktrees"),
				Description: prop.Str("Group sessions under their checked-out worktree branches."),
			}, func() {
				toggle.Switch(showWorktrees, toggle.SwitchOptions{
					Label: prop.Str("Show Git worktrees"),
				}).OnChange(func() {
					model.Prefs.HideWorktrees = !showWorktrees.Peek()
					model.Filter.Invalidate()
				})
			})
			s.Row(settings.RowOptions{
				Title:       prop.Str("Status display"),
				Description: prop.Str("Minimal leaves resting rows blank and keeps unread cues on the left."),
			}, func() {
				segmented.Segmented(dotSemantics, []segmented.SegmentOption{
					{ID: "full", Label: "Full"},
					{ID: "minimal", Label: "Minimal"},
				}, segmented.Options{
					Label: prop.Str("Status display"),
					Size:  button.Small,
				})
			})
		})
	})

	type treePrefs struct {
		showWorktrees bool
		semantics     session.DotSemantics
	}
	readPrefs := func() treePrefs {
		model.Filter.Track()
		sem := session.DotFull
		if dotSemantics.Get() == "minimal" {
			sem = session.DotMinimal
		}
		return treePrefs{
			showWorktrees: model.Prefs.ShowWorktrees(),
			semantics:     sem,
		}
	}
	ui.DynamicOn(readPrefs, func(cfg treePrefs) {
		sidebar.WorkspaceTree(&model.Workspace, func() []sidebar.WorkspaceProject {
			model.Filter.Track()
			return visibleProjects()
		}, sidebar.WorkspaceTreeOptions{
			Label:              prop.Str("Workspace Navigation"),
			SelectedID:         func() string { model.Filter.Track(); return model.SelectedID },
			ShowWorktrees:      cfg.showWorktrees,
			StatusDotSemantics: cfg.semantics,
			Scroll:             model.Scroll,
			OnSelectSession: func(_, _, id string) {
				model.SelectedID = id
				model.Filter.Invalidate()
			},
		}).Style(style.Width(340), style.Height(360))
	})
}
