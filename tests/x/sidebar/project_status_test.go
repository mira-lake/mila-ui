package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestCollapsedProjectStatus(t *testing.T) {
	sessions := []sidebar.WorkspaceSession{
		{ID: "a", Title: "A", Status: sidebar.SessionStatus{Tone: session.Unread}},
		{ID: "b", Title: "B", Status: sidebar.SessionStatus{Tone: session.Running, Unread: true}},
		{ID: "c", Title: "C", Status: sidebar.SessionStatus{Tone: session.Error}},
	}
	projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Sessions: sessions}}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	var data hostChanges
	var row ui.Element
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{
			OnProjectTail: func(_ sidebar.WorkspaceProject, r ui.Element) {
				row = r
				sidebar.RowAction(r, "New", icons.MessageSquarePlus())
			},
		}).Style(style.Width(320), style.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(350, 260), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	bounds := row.Bounds()
	x, y := int(bounds.X+bounds.W-theme.SpaceTight-14), int(bounds.Center().Y)
	check := func(name string, ink style.Color) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
			t.Errorf("missing row %q", name)
		}
		got := tt.Image().RGBAAt(x, y)
		if ink == style.Transparent {
			if colorCloseRGBA(got, tok.Accent.Green.Mark, 4) || colorCloseRGBA(got, tok.Status.Warning.Mark, 4) || colorCloseRGBA(got, tok.Status.Info.Mark, 4) {
				t.Errorf("%q: unexpected dot %v", name, got)
			}
		} else if !colorCloseRGBA(got, ink, 4) {
			t.Errorf("%q: dot = %v, want %v", name, got, ink)
		}
	}
	check("Project · Needs attention", tok.Status.Warning.Mark)
	sessions[2].Exiting = true
	data.publish()
	tt.Frame()
	check("Project · Running", tok.Status.Info.Mark)
	sessions[1].Status = sidebar.SessionStatus{Tone: session.Idle}
	data.publish()
	tt.Frame()
	check("Project · Unread replies", tok.Accent.Green.Mark)
	tt.MoveTo(bounds.Center())
	tt.Frame()
	check("Project · Unread replies", style.Transparent)
	tt.MoveTo(ui.Point{})
	tt.Frame()
	check("Project · Unread replies", tok.Accent.Green.Mark)
	tt.ClickAt(bounds.Center())
	tt.MoveTo(ui.Point{})
	tt.Frame()
	check("Project", style.Transparent)
	tt.ClickAt(bounds.Center())
	tt.MoveTo(ui.Point{})
	tt.Frame()
	check("Project · Unread replies", tok.Accent.Green.Mark)
	row.Focus(ui.FocusOptions{FocusVisible: true})
	tt.Frame()
	check("Project · Unread replies", style.Transparent)
	sessions[0].Status = sidebar.SessionStatus{Tone: session.Offline, QueuePaused: true}
	data.publish()
	tt.Frame()
	check("Project", style.Transparent)
}

func TestCollapsedProjectStatusFilteredWorktrees(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Worktrees: []sidebar.WorkspaceWorktree{
		{ID: "one", Branch: "first", Sessions: []sidebar.WorkspaceSession{{ID: "a", Title: "A", Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Waiting}}}},
		{ID: "two", Branch: "second", Sessions: []sidebar.WorkspaceSession{{ID: "b", Title: "B", Runtime: session.RuntimeCLI, ActiveWorkers: 1}}},
	}}}
	var filter sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	prefs.SetRuntimeIncluded(sidebar.WorkspaceRuntimeAgent, false)
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			filter.Track()
			out, _ := filter.FilterProjects(projects, prefs)
			return out
		}, sidebar.WorkspaceTreeOptions{ShowWorktrees: true}).Style(style.Width(320), style.Height(240))
	}, testkit.WithSize(350, 260), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("zh-Hans")
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Project · 运行中"); !ok {
		t.Error("filtered session displaced active workers")
	}
	prefs.ClearFilters()
	filter.Invalidate()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Project · 需要处理"); !ok {
		t.Error("missing worktree waiting status")
	}
}
