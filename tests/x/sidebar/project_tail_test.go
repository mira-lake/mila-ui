package sidebar_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTailDuringHoldAndDisable(t *testing.T) {
	for _, kind := range []string{"Project", "Branch", "Session"} {
		t.Run(kind, func(t *testing.T) {
			sessions := []sidebar.WorkspaceSession{{ID: "s", Title: "Session", Status: sidebar.SessionStatus{Tone: session.Waiting}}, {ID: "b", Title: "Background", Status: sidebar.SessionStatus{Tone: session.Running}}}
			projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Expanded: kind != "Project", Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w", Branch: "Branch", Expanded: kind == "Session", Sessions: sessions}, {ID: "x", Branch: "Other"},
			}}, {ID: "q", Label: "Another"}}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			var data hostChanges
			action := func(row ui.Element) { sidebar.RowAction(row, "New", icons.MessageSquarePlus()) }
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{
					ShowWorktrees:  true,
					OnProjectTail:  func(_ sidebar.WorkspaceProject, r ui.Element) { action(r) },
					OnWorktreeTail: func(_ sidebar.WorkspaceProject, _ sidebar.WorkspaceWorktree, r ui.Element) { action(r) },
					OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, _ sidebar.WorkspaceSession, r ui.Element) bool {
						action(r)
						return false
					},
					OnReorderProject:  func(string, int) {},
					OnReorderWorktree: func(string, string, int) {},
					OnReorderSession:  func(string, string, string, int) {},
				}).Style(style.Width(320), style.Height(270))
			}, testkit.WithoutTheme(), testkit.WithSize(350, 300)).Tester
			p := treeItemBoundsByPrefix(t, tt, kind).Center()
			check := func(phase string, summary bool) {
				t.Helper()
				tt.Frame()
				b := treeItemBoundsByPrefix(t, tt, kind)
				x, y := int(b.X+b.W-theme.SpaceTight-14), int(b.Center().Y)
				img := tt.Image()
				colored, icon := 0, 0
				for dy := -10; dy <= 10; dy++ {
					for dx := -10; dx <= 10; dx++ {
						c := img.RGBAAt(x+dx, y+dy)
						if int(c.R)-int(c.B) > 60 || int(c.B)-int(c.R) > 25 {
							colored++
						}
						if (dx*dx+dy*dy) > 20 && c.R > 75 && absDiff8(c.R, c.B) < 18 {
							icon++
						}
					}
				}
				if (colored > 0) != summary || (icon >= 20) == summary {
					t.Errorf("%s: colored=%d icon=%d, want summary=%t", phase, colored, icon, summary)
				}
			}
			check("rest", true)
			tt.MoveTo(p)
			check("hover", false)
			projects[0].Disabled = true
			data.publish()
			check("disabled", false)
			projects[0].Disabled = false
			data.publish()
			tt.Frame()
			tt.Press(p, 0)
			tt.Advance(200 * time.Millisecond)
			check("hold", false)
			tt.MoveTo(ui.Point{X: p.X, Y: p.Y + 3})
			check("lift", false)
			tt.MoveTo(ui.Point{X: p.X, Y: p.Y + 10})
			check("drag", true)
			tt.Key(0, ui.KeyEscape)
			tt.Release(p)
			tt.Advance(time.Second)
			tt.MoveTo(p)
			check("cancel", false)
			tt.MoveTo(ui.Point{})
			check("leave", true)
		})
	}
}

func TestCollapsedProjectMinimalMatchesSession(t *testing.T) {
	for _, tone := range []session.Tone{session.Waiting, session.Running, session.Unread} {
		t.Run(string(tone), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Sessions: []sidebar.WorkspaceSession{{ID: "s", Title: "Session", Status: sidebar.SessionStatus{Tone: tone}}}}}
			tt := testkit.New(t, func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{StatusDotSemantics: session.DotMinimal}).Style(style.Width(320), style.Height(240))
			}, testkit.WithSize(350, 260), testkit.WithReduceMotion(true)).Tester
			pixels := func(name string) []byte {
				b := treeItemBoundsByPrefix(t, tt, name)
				return cropBytes(tt.Image(), ui.Rect{X: b.X + b.W - theme.SpaceTight - 20, Y: b.Center().Y - 6, W: 12, H: 12})
			}
			collapsed := pixels("Project")
			tt.ClickAt(treeItemBoundsByPrefix(t, tt, "Project").Center())
			tt.MoveTo(ui.Point{})
			tt.Frame()
			if !bytes.Equal(collapsed, pixels("Session")) {
				t.Error("minimal project and session marks differ")
			}
		})
	}
}

func TestCollapsedProjectHoverRetainsDotAndStopsPulse(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Sessions: []sidebar.WorkspaceSession{{ID: "s", Title: "Session", Status: sidebar.SessionStatus{Tone: session.Running}}}}}
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{OnProjectTail: func(_ sidebar.WorkspaceProject, row ui.Element) {
			sidebar.RowAction(row, "New", icons.MessageSquarePlus())
		}}).Style(style.Width(320), style.Height(240))
	}, testkit.WithSize(350, 260), testkit.WithReduceMotion(false)).Tester
	tt.Advance(time.Second)
	pulse := func() bool {
		before := tt.Stats().Painted
		tt.Advance(time.Second)
		return tt.Stats().Painted > before
	}
	if !pulse() {
		t.Fatal("visible running mark did not animate")
	}
	p := treeItemBoundsByPrefix(t, tt, "Project").Center()
	title, ok := tt.Find("Project")
	if !ok {
		t.Fatal("missing project title")
	}
	made := tt.Stats().Made
	tt.MoveTo(p)
	tt.Advance(time.Second)
	if hovered, ok := tt.Find("Project"); !ok || hovered != title {
		t.Errorf("project title moved on hover: %v -> %v", title, hovered)
	}
	if tt.FrameRequested() || pulse() {
		t.Error("hidden running mark requested animation")
	}
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if animated := pulse(); !animated || tt.Stats().Made != made {
		t.Errorf("returning mark: animated=%v, new elements=%d", animated, tt.Stats().Made-made)
	}
}

func TestEmptyProjectTailKeepsTitleWidth(t *testing.T) {
	const label = "Long project title with a suffix"
	render := func(empty bool, width float32) []byte {
		o := sidebar.WorkspaceTreeOptions{}
		if empty {
			o.OnProjectTail = func(sidebar.WorkspaceProject, ui.Element) {}
		}
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, []sidebar.WorkspaceProject{{ID: "p", Label: label}}, o).Style(style.Width(width), style.Height(120))
		}, testkit.WithSize(220, 150)).Tester
		return cropBytes(tt.Image(), treeItemBoundsByPrefix(t, tt, label))
	}
	for _, width := range []float32{170, 185, 200, 215} {
		if !bytes.Equal(render(false, width), render(true, width)) {
			t.Errorf("empty project tail changed title truncation at width %g", width)
		}
	}
}

func TestEmptyProjectTailKeepsHoveredDot(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Sessions: []sidebar.WorkspaceSession{{ID: "s", Title: "Session", Status: sidebar.SessionStatus{Tone: session.Waiting}}}}}
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{OnProjectTail: func(sidebar.WorkspaceProject, ui.Element) {}}).Style(style.Width(320), style.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(350, 260)).Tester
	b := treeItemBoundsByPrefix(t, tt, "Project")
	tt.MoveTo(b.Center())
	tt.Frame()
	if c := tt.Image().RGBAAt(int(b.X+b.W-theme.SpaceTight-14), int(b.Center().Y)); !colorCloseRGBA(c, app.Tokens().Status.Warning.Mark, 4) {
		t.Errorf("empty action displaced dot: %v", c)
	}
}
