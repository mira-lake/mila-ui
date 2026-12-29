package sidebar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func gestureTree(t *testing.T, projects *ui.Signal[[]sidebar.WorkspaceProject], o sidebar.WorkspaceTreeOptions) *ui.Tester {
	t.Helper()
	o.ShowWorktrees = true
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects.Get, o).Style(s.Width(280), s.Height(720))
	}, testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	return tt
}

func TestWorkspaceDragPrependClearsOffsets(t *testing.T) {
	projects := ui.NewSignalFunc(reorderSampleProjects(), nil)
	tt := gestureTree(t, projects, sidebar.WorkspaceTreeOptions{OnReorderSession: func(string, string, string, int) { t.Error("unexpected drop") }})
	first := treeItemBoundsByPrefix(t, tt, "Alpha One").Center()
	last := treeItemBoundsByPrefix(t, tt, "Alpha Three").Center()
	tt.Press(last, 0)
	tt.MoveTo(first)
	tt.Frame()
	if treeItemBoundsByPrefix(t, tt, "Alpha Three").Center().Y >= last.Y {
		t.Fatal("drag did not start")
	}
	next := reorderSampleProjects()
	wt := &next[0].Worktrees[0]
	wt.Sessions = append([]sidebar.WorkspaceSession{{ID: "new", Title: "New session"}}, wt.Sessions...)
	projects.Set(next)
	tt.Frame()
	tt.Release(first)
	tt.Advance(time.Second)
	prev := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	got := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	if got.Y < prev.Y+prev.H {
		t.Fatalf("dragged row still displaced: previous=%v last=%v", prev, got)
	}
}

func TestWorkspaceDragRemountedWorktreeUnlocksKeys(t *testing.T) {
	data := reorderSampleProjects()
	data[0].Worktrees[0].Expanded = false
	data[0].Worktrees[0].Sessions = nil
	projects := ui.NewSignalFunc(data, nil)
	toggles := 0
	tt := gestureTree(t, projects, sidebar.WorkspaceTreeOptions{
		OnReorderWorktree: func(string, string, int) { t.Error("unexpected drop") },
		OnWorktreeToggle:  func(string, string, bool) { toggles++ },
	})
	start := treeItemBoundsByPrefix(t, tt, "main").Center()
	end := treeItemBoundsByPrefix(t, tt, "feat/drag").Center()
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Frame()
	next := reorderSampleProjects()
	next[0].Worktrees[0].Expanded = false
	projects.Set(next)
	tt.Frame()
	tt.Release(end)
	tt.Frame()
	if !tt.Focused("main") {
		t.Fatal("worktree lost focus")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if toggles != 1 {
		t.Fatalf("Enter toggled %d times after remount", toggles)
	}
}

func TestWorkspaceDragSiblingCollapseBeforeDelivery(t *testing.T) {
	data := reorderSampleProjects()
	moves := 0
	arm := false
	tt := testkit.New(t, func() {
		parent := ui.Column()
		parent.Children(func() {
			sidebar.WorkspaceTree(nil, data, sidebar.WorkspaceTreeOptions{
				ShowWorktrees: true, OnReorderProject: func(string, int) { moves++ },
			}).Style(s.Width(280), s.Height(720))
		})
		parent.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if arm {
				arm = false
				data[0].Expanded = false
			}
		})
	}, testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	p := treeItemBoundsByPrefix(t, tt, "Alpha").Center()
	tt.Press(treeItemBoundsByPrefix(t, tt, "Notes").Center(), 0)
	tt.MoveTo(p)
	arm = true
	tt.Release(p)
	tt.Frame()
	if arm || moves != 0 {
		t.Fatalf("pending collapse=%v moves=%d", arm, moves)
	}
}
