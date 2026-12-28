package sidebar_test

import (
	"strings"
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

type workspaceFixture struct {
	projects []sidebar.WorkspaceProject
	state    sidebar.WorkspaceState
	data     hostChanges
}

func (f *workspaceFixture) mount(t *testing.T, o sidebar.WorkspaceTreeOptions) *ui.Tester {
	t.Helper()
	o.ShowWorktrees = true
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(&f.state, func() []sidebar.WorkspaceProject { f.data.track(); return f.projects }, o).Style(style.Width(280), style.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(o.RevealHighlight == nil)).Tester
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func workspaceCenter(b ui.Rect) ui.Point { return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2} }

func TestWorkspaceGestureUpdates(t *testing.T) {
	for _, tc := range []struct {
		name      string
		wantMoves int
	}{
		{"escape", 0}, {"enter", 1}, {"space", 1}, {"expand", 0}, {"pending", 0}, {"missing", 1}, {"unchanged", 1}, {"refresh", 1}, {"replace", 0},
		{"disable sibling", 1}, {"disable target", 0}, {"reorder", 0}, {"shift", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := workspaceFixture{projects: reorderSampleProjects()}
			f.projects[0].Expanded = false
			clicks, moves := 0, 0
			tt := f.mount(t, sidebar.WorkspaceTreeOptions{
				OnSelectSession:  func(string, string, string) { clicks++ },
				OnReorderSession: func(string, string, string, int) { moves++ },
			})
			point := workspaceCenter(treeItemBoundsByPrefix(t, tt, "Note One"))
			tt.Press(point, 0)
			if tc.name == "escape" {
				tt.Advance(300 * time.Millisecond)
			} else {
				point.Y += 35
				tt.MoveTo(point)
			}
			tt.Frame()
			switch tc.name {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "enter":
				tt.Key(0, ui.KeyEnter)
			case "space":
				tt.Key(0, ui.KeySpace)
			case "pending":
				tt.Release(point)
				f.state.Reveal(sidebar.WorkspaceTarget{SessionID: "s-a1"})
			case "expand":
				f.state.Reveal(sidebar.WorkspaceTarget{SessionID: "s-a1"})
			case "missing":
				f.state.Reveal(sidebar.WorkspaceTarget{SessionID: "missing"})
			case "unchanged":
				f.state.Reveal(sidebar.WorkspaceTarget{SessionID: "s-n1"})
			case "refresh":
				f.projects[2].Label = "Updated"
				f.data.publish()
			case "replace":
				f.projects[2].Sessions[0].ID = "replacement"
				f.data.publish()
			case "disable target":
				f.projects[2].Sessions[0].Disabled = true
				f.data.publish()
			case "disable sibling":
				f.projects[2].Sessions[1].Disabled = true
				f.data.publish()
			case "reorder":
				items := f.projects[2].Sessions
				items[1], items[2] = items[2], items[1]
				f.data.publish()
			case "shift":
				f.projects[0].Expanded = true
				f.data.publish()
			}
			tt.Frame()
			if tc.name != "pending" {
				tt.Release(point)
			}
			tt.Frame()
			tt.Frame()
			if clicks != 0 || moves != tc.wantMoves {
				t.Fatalf("clicks=%d moves=%d, want 0/%d", clicks, moves, tc.wantMoves)
			}
			if tc.name == "enter" || tc.name == "space" {
				tt.Key(0, ui.KeyEnter)
				if clicks != 1 {
					t.Fatal("keyboard activation did not recover")
				}
			}
		})
	}
}

func TestWorkspaceWorktreeRollbackUpdates(t *testing.T) {
	for _, action := range []string{"restore", "remove", "disable", "collapse parent"} {
		t.Run(action, func(t *testing.T) {
			f := workspaceFixture{projects: makeScaleWorkspace(1)}
			toggles, selected := 0, 0
			tt := f.mount(t, sidebar.WorkspaceTreeOptions{
				OnWorktreeToggle: func(_, _ string, open bool) {
					toggles++
					if action == "restore" {
						f.projects[0].Worktrees[0].Expanded = true
					} else if open {
						switch action {
						case "remove":
							f.projects = nil
						case "disable":
							f.projects[0].Disabled = true
						case "collapse parent":
							f.projects[0].Expanded = false
						}
					}
					f.data.refresh()
				},
				OnSelectWorktree: func(string, string) { selected++ },
			})
			p := workspaceCenter(treeItemBoundsByPrefix(t, tt, "main"))
			tt.ClickAt(p)
			tt.Frame()
			tt.PressButton(p, 0, 2)
			tt.Release(p)
			tt.Frame()
			if action == "restore" {
				if toggles != 1 || !f.projects[0].Worktrees[0].Expanded || selected != 1 {
					t.Fatalf("toggles=%d selected=%d", toggles, selected)
				}
			} else if toggles != 2 || selected != 0 {
				t.Fatalf("toggles=%d selected=%d", toggles, selected)
			}
		})
	}
}

func TestWorkspaceFocusAfterPositionUpdates(t *testing.T) {
	f := workspaceFixture{projects: makeScaleWorkspace(100)}
	selected := ""
	tt := f.mount(t, sidebar.WorkspaceTreeOptions{OnSelectSession: func(_, _, id string) { selected = id }})
	tt.Key(0, ui.KeyTab)
	for range 7 {
		tt.Key(0, ui.KeyDown)
	}
	w := &f.projects[0].Worktrees[0]
	w.Sessions = w.Sessions[4:]
	f.data.publish()
	tt.Frame()
	w.Sessions = append(w.Sessions[:1], w.Sessions[2:]...)
	f.data.publish()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected != "s6" {
		t.Fatalf("activated %q, want s6", selected)
	}
}

func TestWorkspaceSessionAccessUpdates(t *testing.T) {
	f := workspaceFixture{projects: makeScaleWorkspace(2)}
	tt := f.mount(t, sidebar.WorkspaceTreeOptions{})
	s := &f.projects[0].Worktrees[0].Sessions[0]
	check := func(pos, size int, parts ...string) {
		t.Helper()
		f.data.publish()
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTreeItem && strings.HasPrefix(a.Name, "Session 0") {
				if a.PosInSet != pos || a.SetSize != size {
					t.Errorf("position %d/%d, want %d/%d", a.PosInSet, a.SetSize, pos, size)
				}
				for _, part := range parts {
					if !strings.Contains(strings.ToLower(a.Name), part) {
						t.Errorf("%q missing %q", a.Name, part)
					}
				}
				return
			}
		}
		t.Fatal("missing session")
	}
	s.Disabled = true
	check(0, 0)
	s.Disabled = false
	s.Status = sidebar.SessionStatus{Tone: session.Unread, Label: "Deploy", QueuePaused: true}
	check(3, 4, "deploy", "unread", "paused")
	s.Status = sidebar.SessionStatus{Tone: session.Idle}
	check(3, 4, "idle")
}

func TestWorkspaceJumpFocusUpdates(t *testing.T) {
	f := workspaceFixture{projects: makeScaleWorkspace(1)}
	tt := f.mount(t, sidebar.WorkspaceTreeOptions{
		Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True},
		OnSelectSession: func(string, string, string) {},
		OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, _ sidebar.WorkspaceSession, row ui.Element) bool {
			sidebar.RowAction(row, "New", icons.Plus())
			return false
		},
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("New") {
		t.Fatal("missing initial tail focus")
	}
	tt.HoldModifiers(ui.Alt)
	tt.Advance(300 * time.Millisecond)
	if !tt.Focused("New") {
		t.Fatal("jump hid focused tail")
	}
}

func TestWorkspaceSweepUpdates(t *testing.T) {
	for _, mode := range []string{"disabled", "exiting", "parent"} {
		t.Run(mode, func(t *testing.T) {
			f := workspaceFixture{projects: makeScaleWorkspace(4)}
			tt := f.mount(t, sidebar.WorkspaceTreeOptions{RevealHighlight: prop.True})
			f.state.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if !tt.FrameRequested() {
				t.Fatal("sweep did not start")
			}
			w := &f.projects[0].Worktrees[0]
			w.Disabled = mode == "parent"
			w.Sessions[1].Exiting = mode == "exiting"
			w.Sessions[1].Disabled = mode == "disabled"
			f.data.publish()
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			if tt.FrameRequested() {
				t.Error("ineligible sweep still requests frames")
			}
			w.Disabled = false
			w.Sessions[1].Exiting = false
			w.Sessions[1].Disabled = false
			f.data.publish()
			tt.Frame()
			tt.Frame()
			if tt.FrameRequested() {
				t.Error("sweep resumed")
			}
		})
	}
}

func TestWorkspacePressEligibilityUpdates(t *testing.T) {
	for _, kind := range []string{"disabled", "exiting", "toggle"} {
		t.Run(kind, func(t *testing.T) {
			f := workspaceFixture{projects: makeScaleWorkspace(2)}
			actions := 0
			tt := f.mount(t, sidebar.WorkspaceTreeOptions{
				OnSelectSession:  func(string, string, string) { actions++ },
				OnWorktreeToggle: func(string, string, bool) { actions++ },
			})
			label := "Session 0"
			if kind == "toggle" {
				label = "main"
			}
			p := workspaceCenter(treeItemBoundsByPrefix(t, tt, label))
			tt.Press(p, 0)
			w := &f.projects[0].Worktrees[0]
			if kind == "toggle" {
				w.Expanded = false
			} else {
				w.Sessions[0].Disabled = kind == "disabled"
				w.Sessions[0].Exiting = kind == "exiting"
				f.data.publish()
				tt.Frame()
				w.Sessions[0].Disabled = false
				w.Sessions[0].Exiting = false
			}
			f.data.publish()
			tt.Frame()
			tt.Release(p)
			if actions != 0 {
				t.Fatalf("retired press activated %d actions", actions)
			}
		})
	}
}

func TestWorkspaceProjectDragAcrossRefresh(t *testing.T) {
	for _, replace := range []bool{false, true} {
		f := workspaceFixture{projects: workspaceBenchmarkProjects(8)}
		to := -1
		tt := f.mount(t, sidebar.WorkspaceTreeOptions{OnReorderProject: func(_ string, index int) { to = index }})
		start := workspaceCenter(treeItemBoundsByPrefix(t, tt, "Project 1"))
		end := workspaceCenter(treeItemBoundsByPrefix(t, tt, "Project 3"))
		tt.Press(start, 0)
		tt.MoveTo(end)
		f.projects = workspaceBenchmarkProjects(8)
		f.projects[1].Label = "Renamed"
		if replace {
			f.projects[1].ID = "replacement"
		}
		f.data.publish()
		tt.Frame()
		tt.Release(end)
		tt.Frame()
		tt.Frame()
		if replace && to != -1 || !replace && to != 3 {
			t.Fatalf("replacement=%v, landed at %d", replace, to)
		}
	}
}

func TestWorkspaceJumpPreviewUpdates(t *testing.T) {
	f := workspaceFixture{projects: makeScaleWorkspace(2)}
	var preview hostChanges
	force := false
	tt := f.mount(t, sidebar.WorkspaceTreeOptions{Jump: sidebar.WorkspaceJumpOptions{Enabled: prop.True, ForceActive: func() bool { preview.track(); return force }}})
	tt.HoldModifiers(ui.Alt)
	tt.Advance(300 * time.Millisecond)
	if tt.HasExactText("2") {
		t.Fatal("modifier exposed an unavailable jump")
	}
	tt.HoldModifiers(0)
	force = true
	preview.publish()
	tt.Frame()
	if !tt.HasExactText("2") {
		t.Fatal("explicit preview did not show keycaps")
	}
}

func TestWorkspaceFocusAfterReorderAndDisable(t *testing.T) {
	projects := makeScaleWorkspace(160)
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{ShowWorktrees: true}).Style(style.Width(340), style.Height(320))
	}, testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	for range 7 {
		tt.Key(0, ui.KeyDown)
	}
	requireFocus := func(title string, pos int) {
		t.Helper()
		for _, row := range tt.AccessAll() {
			if row.Role == ui.RoleTreeItem && row.Focused {
				if !strings.HasPrefix(row.Name, title+" ·") || row.PosInSet != pos {
					t.Fatalf("focused %q at %d, want %q at %d", row.Name, row.PosInSet, title, pos)
				}
				return
			}
		}
		t.Fatalf("missing focus on %q", title)
	}
	requireFocus("Session 5", 8)
	rows := projects[0].Worktrees[0].Sessions
	rows[5], rows[8] = rows[8], rows[5]
	data.publish()
	tt.Frame()
	requireFocus("Session 5", 11)
	rows[8].Disabled = true
	data.publish()
	tt.Frame()
	requireFocus("Session 9", 11)
}
