package sidebar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func workspaceBenchmarkProjects(n int) []sidebar.WorkspaceProject {
	projects := make([]sidebar.WorkspaceProject, n)
	for i := range projects {
		label := fmt.Sprint("Project ", i)
		projects[i] = sidebar.WorkspaceProject{ID: label, Label: label}
	}
	return projects
}

func BenchmarkWorkspaceUpdates(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(fmt.Sprintf("Drag/%d", n), func(b *testing.B) {
			projects := workspaceBenchmarkProjects(n)
			tt := testkit.New(b, func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{OnReorderProject: func(string, int) {}}).Style(style.Width(280), style.Height(320))
			}, testkit.WithoutTheme(), testkit.WithSize(320, 360), testkit.WithReduceMotion(true)).Tester
			a, ok := tt.AccessByRole(ui.RoleTreeItem, "Project 2")
			if !ok {
				b.Fatal("missing project")
			}
			p := workspaceCenter(a.Bounds)
			tt.Press(p, 0)
			p.Y += 40
			tt.MoveTo(p)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				tt.MoveTo(ui.Point{X: p.X, Y: p.Y + float32(i%4)})
			}
		})
	}
	b.Run("DragBottom/10000", func(b *testing.B) {
		projects := workspaceBenchmarkProjects(10000)
		scroll := ui.NewScrollState()
		tt := testkit.New(b, func() {
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Scroll:           scroll,
				OnReorderProject: func(string, int) {},
			}).Style(style.Width(280), style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 360), testkit.WithReduceMotion(true)).Tester
		tt.Frame()
		scroll.ScrollTo(0, scroll.MaxY())
		tt.Frame()
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleTreeItem, "Project 9995")
		if !ok || a.Offscreen {
			b.Fatalf("missing visible bottom project: ok=%v bounds=%+v offscreen=%v", ok, a.Bounds, a.Offscreen)
		}
		p := workspaceCenter(a.Bounds)
		tt.Press(p, 0)
		p.Y += 12
		tt.MoveTo(p)
		if tt.Cursor() != style.CursorGrabbing {
			b.Fatalf("bottom drag did not lift: cursor=%v bounds=%+v", tt.Cursor(), a.Bounds)
		}
		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			tt.MoveTo(ui.Point{X: p.X, Y: p.Y + float32(i%2)})
		}
	})
	for _, n := range []int{160, 16000} {
		for _, action := range []string{"Focus", "DeepFocus", "Scroll", "Selection", "Title"} {
			b.Run(fmt.Sprintf("%s/%d", action, n), func(b *testing.B) {
				projects := makeScaleWorkspace(n)
				scroll := ui.NewScrollState()
				var data hostChanges
				var st sidebar.WorkspaceFilterState
				prefs := sidebar.WorkspacePrefs{AttentionOnly: true}
				selected := "first"
				projects[0].Worktrees[0].Expanded = action != "Selection"
				tt := testkit.New(b, func() {
					if action == "Title" {
						sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{Collapsible: true, Prefs: &prefs}).Style(style.Width(280))
						return
					}
					sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{Scroll: scroll, ShowWorktrees: true, SelectedID: func() string { data.track(); return selected }}).Style(style.Width(280), style.Height(320))
				}, testkit.WithoutTheme(), testkit.WithSize(320, 360), testkit.WithReduceMotion(true)).Tester
				tt.Frame()
				if action == "Focus" || action == "DeepFocus" || action == "Scroll" {
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyDown)
					if action != "Focus" {
						tt.Key(0, ui.KeyEnd)
						tt.Frame()
					}
				}
				b.ReportAllocs()
				for i := 0; b.Loop(); i++ {
					switch action {
					case "Focus":
						tt.Key(0, [2]ui.Key{ui.KeyDown, ui.KeyUp}[i%2])
					case "DeepFocus":
						tt.Key(0, [2]ui.Key{ui.KeyUp, ui.KeyDown}[i%2])
					case "Scroll":
						scroll.ScrollTo(0, scroll.MaxY()-float32(i%2))
						tt.Frame()
					case "Selection":
						selected = [2]string{"second", "first"}[i%2]
						data.publish()
						tt.Frame()
					case "Title":
						st.Invalidate()
						tt.Frame()
					}
				}
			})
		}
	}
	b.Run("ClosedMenu", func(b *testing.B) {
		var data hostChanges
		var state menu.ActionMenuState
		tt := testkit.New(b, func() {
			ui.Watch(func() bool { data.track(); return true }, func(bool, bool) {})
			sidebar.WorktreeActionMenu(&state, sidebar.WorktreeMenuOptions{ObjectID: "w", Locked: func() bool { data.track(); return false }}, ui.Element{})
		}, testkit.WithSize(320, 360), testkit.WithReduceMotion(true)).Tester
		tt.Frame()
		b.ReportAllocs()
		for b.Loop() {
			data.publish()
			tt.Frame()
		}
	})
	b.Run("ViewMenu", func(b *testing.B) {
		var st sidebar.WorkspaceFilterState
		projects := workspaceBenchmarkProjects(1000)
		tt := testkit.New(b, func() {
			sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{}).Style(style.Width(280))
		}, testkit.WithoutTheme(), testkit.WithSize(640, 600), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("View and filter"); err != nil {
			b.Fatal(err)
		}
		tt.Frame()
		b.ReportAllocs()
		for b.Loop() {
			st.Invalidate()
			tt.Frame()
		}
	})
}
