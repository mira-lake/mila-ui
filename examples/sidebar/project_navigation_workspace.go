package sidebarexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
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
//mila:example ProjectNavigation-02
func ProjectNavigation02() {
	expanded := false
	// Worktree row trailing badges (left-to-right: rare shells -> purple workers -> right-anchored running).
	status.SessionShellBadge(1, status.SessionShellBadgeOptions{Max: 9})
	if !expanded {
		status.SessionWorkerBadge(3, status.SessionWorkerBadgeOptions{
			Max:  9,
			Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
		})
		status.SessionRunningBadge(1, status.SessionRunningBadgeOptions{Max: 9})
	}
	// Session row trailing badges align column-for-column (runtime -> purple workers -> 28 DIP status slot).
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeAgent }, status.SessionRuntimeOptions{})
	status.SessionWorkerBadge(3, status.SessionWorkerBadgeOptions{
		Max:  9,
		Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
	})
	status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{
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
//mila:example ProjectNavigation-03
func ProjectNavigation03(
	navScope *hovercard.Scope,
	sessionTrigger, worktreeTrigger ui.Element,
	title string,
	orderedFields func([]string) []sidebar.SessionHoverField,
	openFamilyPanel func(),
) {
	// Shared scope coordinates 380ms slow dwell and warm handoff across triggers.
	ui.OnCleanup(navScope.Close)
	sessionCardOpts := sidebar.SessionHoverCardOptions{
		ID:              "session-routing",
		Scope:           navScope,
		OpenDelay:       hovercard.SlowOpenDelay,
		WarmDelay:       hovercard.SlowWarmDelay,
		SuppressPreview: prop.False,
		Title:           prop.Str(title),
		Runtime:         func() status.SessionRuntimeKind { return status.RuntimeAgent },
		Status: func() sidebar.SessionStatus {
			return sidebar.SessionStatus{Tone: status.SessionRunning, QueuePaused: true}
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
//mila:example ProjectNavigation-04
func ProjectNavigation04(
	model *WorkspaceModel,
	visibleProjects func() []sidebar.WorkspaceProject,
	renderSidebarTopBar func(),
	attachWorktreeHoverAndMenu func(sidebar.WorkspaceProject, sidebar.WorkspaceWorktree, ui.Element),
	attachSessionHoverAndMenu func(sidebar.WorkspaceProject, *sidebar.WorkspaceWorktree, sidebar.WorkspaceSession, ui.Element),
) {
	model.Prefs.DisableHoverCard = false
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
		StatusDotSemantics:  status.SessionDotFull,
		StatusDotSaturation: status.SessionDotStandard,
		Jump:                sidebar.WorkspaceJumpOptions{Enabled: prop.True},
		WorktreePeek:        sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.True},
		AnimateChanges:      true,
		Scroll:              model.Scroll,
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
//mila:example ProjectNavigation-05
func ProjectNavigation05(
	model *WorkspaceModel,
	dotSemantics *ui.Signal[string],
	visibleProjects func() []sidebar.WorkspaceProject,
) {
	if model.Scroll == nil {
		model.Scroll = ui.NewScrollState()
	}
	showWorktrees := ui.NewSignal(model.Prefs.ShowWorktrees())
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
				Title:       prop.Str("Status dot semantics"),
				Description: prop.Str("Choose full status tones or focus-only emphasis."),
			}, func() {
				segmented.Segmented(dotSemantics, []segmented.SegmentOption{
					{ID: "full", Label: "Full"},
					{ID: "focused", Label: "Focused"},
				}, segmented.Options{
					Label: prop.Str("Status dot semantics"),
					Size:  button.Small,
				})
			})
		})
	})

	type treePrefs struct {
		showWorktrees bool
		semantics     status.SessionDotSemantics
	}
	readPrefs := func() treePrefs {
		model.Filter.Track()
		sem := status.SessionDotFull
		if dotSemantics.Get() == "focused" {
			sem = status.SessionDotFocused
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
