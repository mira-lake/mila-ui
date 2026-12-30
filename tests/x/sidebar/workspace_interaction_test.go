package sidebar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTreeArchiveRemovalConsumesRepeatClick(t *testing.T) {
	t.Run("shifted-worktree-new-session", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "mila-ui", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "w1", Branch: "main", Primary: true, Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s1", Title: "Archive target", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
					{
						ID: "w2", Branch: "feat/next", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s2", Title: "Neighbor session", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
				},
			},
		}
		var data hostChanges
		archived, created, toggled := 0, 0, 0
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("Workspace"),
				ShowWorktrees: true,
				OnWorktreeToggle: func(_, wtID string, _ bool) {
					if wtID == "w2" {
						toggled++
					}
				},
				OnWorktreeTail: func(_ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					sidebar.RowAction(row, "New session · "+wt.Branch, icons.MessageSquarePlus()).OnClick(func() { created++ })
				},
				OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
					id := sess.ID
					sidebar.RowAction(row, "Archive · "+sess.Title, icons.Archive()).OnClick(func() {
						if id != "s1" {
							return
						}
						archived++
						projects[0].Worktrees[0].Sessions = nil
						data.publish()
					})
					return false
				},
			}).Style(style.Width(340), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 400), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.Find("Archive target")
		if !ok {
			t.Fatal("missing Archive target row")
		}
		tt.MoveTo(row.Center())
		tt.Frame()
		archBox, ok := tt.Find("Archive · Archive target")
		if !ok {
			t.Fatal("missing Archive · Archive target button")
		}
		p := archBox.Center()
		tt.MoveTo(p)
		tt.Frame()
		tt.ClickAt(p)
		tt.Frame()
		if archived != 1 || tt.HasText("Archive target") {
			t.Fatalf("first click did not archive target: archived=%d", archived)
		}

		// The second click of the same rapid multi-click must not activate the shifted row or its tail action.
		tt.ClickCount(p, 2)
		tt.Frame()
		if created != 0 || toggled != 0 {
			t.Fatalf("repeat click after row removal hit shifted worktree: created=%d toggled=%d", created, toggled)
		}

		// Pausing and clicking normally must still work on the shifted row's tail button.
		tt.Advance(time.Second)
		tt.MoveTo(p)
		tt.Frame()
		tt.ClickAt(p)
		tt.Frame()
		if created != 1 {
			t.Fatalf("fresh click after pause did not activate shifted action: created=%d", created)
		}
	})

	t.Run("rapid-distinct-rows-and-unmount", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "mila-ui", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "s1", Title: "Row A", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s2", Title: "Row B", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
			},
		}
		mounted := ui.NewSignal(true)
		var selected []string
		afterClicks := 0
		tt := testkit.New(t, func() {
			ui.Show(mounted.Get, func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label: prop.Str("Workspace"),
					OnSelectSession: func(_, _, id string) {
						selected = append(selected, id)
					},
				}).Style(style.Width(340), style.Height(240))
			})
			ui.Show(func() bool { return !mounted.Get() }, func() {
				ui.ButtonBase().Label("After unmount").Style(style.Width(200), style.Height(40)).OnClick(func() { afterClicks++ })
			})
		}, testkit.WithoutTheme(), testkit.WithSize(360, 300), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		// Rapid clicks across two surviving rows must both activate on the first try.
		a, okA := tt.Find("Row A")
		b, okB := tt.Find("Row B")
		if !okA || !okB {
			t.Fatal("missing Row A or Row B")
		}
		tt.ClickAt(a.Center())
		tt.ClickCount(b.Center(), 2)
		tt.Frame()
		if len(selected) != 2 || selected[0] != "s1" || selected[1] != "s2" {
			t.Fatalf("rapid clicks on distinct rows failed: %v", selected)
		}

		// Unmounting the tree leaves no click interception behind.
		mounted.Set(false)
		tt.Frame()
		btn, ok := tt.Find("After unmount")
		if !ok {
			t.Fatal("missing replacement button after unmount")
		}
		tt.ClickCount(btn.Center(), 2)
		tt.Frame()
		if afterClicks != 1 {
			t.Fatalf("unmounted tree left click blocker behind: afterClicks=%d", afterClicks)
		}
	})

	t.Run("shifted-session-archive", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "mila-ui", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "s1", Title: "First session", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s2", Title: "Second session", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
			},
		}
		var data hostChanges
		var archived []string
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label: prop.Str("Workspace"),
				OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
					id := sess.ID
					sidebar.RowAction(row, "Archive · "+sess.Title, icons.Archive()).OnClick(func() {
						archived = append(archived, id)
						keep := projects[0].Sessions[:0]
						for _, s := range projects[0].Sessions {
							if s.ID != id {
								keep = append(keep, s)
							}
						}
						projects[0].Sessions = keep
						data.publish()
					})
					return false
				},
			}).Style(style.Width(340), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 400), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.Find("First session")
		if !ok {
			t.Fatal("missing First session row")
		}
		tt.MoveTo(row.Center())
		tt.Frame()
		archBox, ok := tt.Find("Archive · First session")
		if !ok {
			t.Fatal("missing Archive · First session button")
		}
		p := archBox.Center()
		tt.MoveTo(p)
		tt.Frame()
		tt.ClickAt(p)
		tt.Frame()
		tt.ClickCount(p, 2)
		tt.Frame()
		if len(archived) != 1 || archived[0] != "s1" {
			t.Fatalf("repeat click archived shifted session: %v", archived)
		}

		// Consecutive single-click archiving after a pause still works.
		tt.Advance(time.Second)
		tt.MoveTo(p)
		tt.Frame()
		tt.ClickAt(p)
		tt.Frame()
		if len(archived) != 2 || archived[1] != "s2" {
			t.Fatalf("fresh click after pause did not archive second session: %v", archived)
		}
	})

	t.Run("normal-double-click-worktree-and-project", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "mila-ui", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "w1", Branch: "feat/keep", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s1", Title: "Child", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
				},
			},
		}
		var data hostChanges
		openedWt := 0
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Workspace"),
				ShowWorktrees:    true,
				OnSelectWorktree: func(_, _ string) { openedWt++ },
			}).Style(style.Width(340), style.Height(300))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		wtBox, ok := tt.Find("feat/keep")
		if !ok {
			t.Fatal("missing feat/keep")
		}
		tt.ClickAt(wtBox.Center())
		tt.Frame()
		tt.ClickCount(wtBox.Center(), 2)
		tt.Frame()
		if openedWt != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("worktree double-click broke: opened=%d expanded=%v", openedWt, projects[0].Worktrees[0].Expanded)
		}

		projBox, ok := tt.Find("mila-ui")
		if !ok {
			t.Fatal("missing mila-ui")
		}
		tt.ClickAt(projBox.Center())
		tt.Frame()
		tt.ClickCount(projBox.Center(), 2)
		tt.Frame()
		if !projects[0].Expanded {
			t.Fatal("project double-click did not toggle back open")
		}
	})
}

