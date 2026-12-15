package sidebar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func idleWorkspaceProjects() []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "proj-atlas", Label: "atlas-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-main", Title: "Release review", ProviderIcon: icons.Sparkles(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Idle, Unread: true},
						},
						{
							ID: "s-docs", Title: "Update guide", ProviderIcon: icons.Terminal(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Waiting},
						},
					},
				},
			},
		},
	}
}

func TestWorkspaceTreeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("SettledNormalMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st sidebar.WorkspaceState
		projects := ui.NewSignalFunc(idleWorkspaceProjects(), nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Height(480)).Children(func() {
				ui.Show(mounted, func() {
					sidebar.WorkspaceTree(&st, projects, sidebar.WorkspaceTreeOptions{
						Label:         prop.Str("Workspaces"),
						SelectedID:    prop.Str("s-main"),
						ShowWorktrees: true,
					}).Key("workspace-tree-idle")
				})
			})
		}, testkit.WithSize(360, 520))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("ActiveSessionsReducedMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st sidebar.WorkspaceState
		projects := ui.NewSignalFunc(sampleWorkspaceProjects(), nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Height(480)).Children(func() {
				ui.Show(mounted, func() {
					sidebar.WorkspaceTree(&st, projects, sidebar.WorkspaceTreeOptions{
						Label:         prop.Str("Workspaces"),
						SelectedID:    prop.Str("s-main"),
						ShowWorktrees: true,
					}).Key("workspace-tree-reduced")
				})
			})
		}, testkit.WithSize(360, 520), testkit.WithReduceMotion(true))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
