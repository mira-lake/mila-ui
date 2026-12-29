package sidebar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func TestWorkspaceDisclosureRejectsStalePress(t *testing.T) {
	for _, mode := range []string{"space", "pointer-return"} {
		t.Run(mode, func(t *testing.T) {
			projects := ui.NewSignalFunc(reorderSampleProjects(), nil)
			toggles := 0
			tt := gestureTree(t, projects, sidebar.WorkspaceTreeOptions{OnProjectToggle: func(string, bool) { toggles++ }})
			p := treeItemBoundsByPrefix(t, tt, "Alpha").Center()
			if mode == "space" {
				if err := tt.Focus("Alpha"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(p, 0)
			}
			next := reorderSampleProjects()
			next[0].Expanded = false
			projects.Set(next)
			tt.Frame()
			if mode == "space" {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				projects.Set(reorderSampleProjects())
				tt.Frame()
				tt.Release(p)
			}
			if toggles != 0 {
				t.Fatal("stale press overwrote host expansion")
			}
			tt.Key(0, ui.KeySpace)
			if toggles != 1 {
				t.Fatal("fresh Space did not toggle")
			}
		})
	}
}

func TestWorkspaceIgnoredRelease(t *testing.T) {
	for _, drag := range []bool{false, true} {
		ignored := ui.NewSignal(false)
		clicks, drops := 0, 0
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, reorderSampleProjects(), sidebar.WorkspaceTreeOptions{
				ShowWorktrees: true, OnSelectSession: func(string, string, string) { clicks++ },
				OnReorderSession: func(string, string, string, int) { drops++ },
			}).IgnoreInput(ignored).Style(s.Width(280), s.Height(720))
		}, testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
		tt.Frame()
		p := treeItemBoundsByPrefix(t, tt, "Alpha One").Center()
		tt.Press(p, 0)
		if drag {
			p = treeItemBoundsByPrefix(t, tt, "Alpha Three").Center()
			tt.MoveTo(p)
		}
		ignored.Set(true)
		tt.Frame()
		tt.Release(p)
		tt.Frame()
		if clicks+drops != 0 {
			t.Errorf("drag=%v clicks=%d drops=%d", drag, clicks, drops)
		}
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

func TestWorkspaceDropAtViewportEdge(t *testing.T) {
	for _, tc := range []struct {
		name, from string
		height, y  float32
		ignored    bool
		want       int
	}{
		{"footer", "Alpha One", 240, 225, false, 2},
		{"header", "Feat Two", 240, 15, false, 0},
		{"blank", "Alpha One", 520, 460, false, 2},
		{"ignored-blank", "Alpha One", 520, 460, true, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ignored := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			to := -1
			bar := func() { ui.Box().Style(s.Height(30), s.Width(s.Fill)) }
			tt := testkit.New(t, func() {
				sidebar.WorkspaceTree(nil, reorderSampleProjects()[:1], sidebar.WorkspaceTreeOptions{
					Scroll: scroll, ShowWorktrees: true, Header: bar, Footer: bar,
					OnReorderSession: func(_, _, _ string, index int) { to = index },
				}).IgnoreInput(ignored).Style(s.Width(280), s.Height(tc.height))
			}, testkit.WithSize(320, 560), testkit.WithReduceMotion(true)).Tester
			tt.Frame()
			if tc.name == "header" {
				scroll.ScrollTo(0, scroll.MaxY())
				tt.Frame()
			}
			from := treeItemBoundsByPrefix(t, tt, tc.from).Center()
			end := ui.Point{X: from.X, Y: tc.y}
			tt.Press(from, 0)
			tt.MoveTo(end)
			ignored.Set(tc.ignored)
			tt.Frame()
			tt.Release(end)
			tt.Frame()
			if to != tc.want {
				t.Fatalf("drop from %v to %v requested index %d, want %d", from, end, to, tc.want)
			}
		})
	}
}

func TestWorkspaceDisclosureAcrossLabelEdge(t *testing.T) {
	for _, label := range []string{"Alpha", "main"} {
		t.Run(label, func(t *testing.T) {
			toggles, tails := 0, 0
			var tail ui.Element
			data := reorderSampleProjects()
			data[0].Expanded = label == "main"
			data[0].Worktrees[0].ActiveShells = 1
			data[0].Worktrees[0].Sessions[0].Status.Unread = true
			tt := gestureTree(t, ui.NewSignalFunc(data, nil), sidebar.WorkspaceTreeOptions{
				OnProjectToggle:  func(string, bool) { toggles++ },
				OnWorktreeToggle: func(string, string, bool) { toggles++ },
				OnWorktreeTail: func(_ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					if wt.ID == "wt-main" {
						tail = sidebar.RowAction(row, "New", icons.Plus()).OnClick(func() { tails++ })
					}
				},
			})
			text, ok := tt.Find(label)
			if !ok {
				t.Fatal("missing title")
			}
			from := ui.Point{X: text.X + 4, Y: text.Y - 2}
			to := ui.Point{X: from.X, Y: text.Y + 2}
			row := treeItemBoundsByPrefix(t, tt, label)
			if from.Y <= row.Y || to.Y >= row.Y+row.H {
				t.Fatalf("title=%v row=%v", text, row)
			}
			tt.Press(from, 0)
			tt.MoveTo(to)
			tt.Release(to)
			tt.Frame()
			if toggles != 1 {
				t.Errorf("moving from %v to %v across %v toggled %d times", from, to, text, toggles)
			}
			if label == "main" {
				tt.MoveTo(tail.Bounds().Center())
				tt.Frame()
				tt.ClickAt(tail.Bounds().Center())
				if tails != 1 || toggles != 1 {
					t.Errorf("tail clicks=%d toggles=%d", tails, toggles)
				}
			}
		})
	}
}

func TestWorkspaceDisclosureAcrossBadgeEdge(t *testing.T) {
	data := reorderSampleProjects()
	data[0].Worktrees[0].ActiveShells = 1
	toggles := 0
	tt := gestureTree(t, ui.NewSignalFunc(data, nil), sidebar.WorkspaceTreeOptions{
		OnWorktreeToggle: func(string, string, bool) { toggles++ },
	})
	tt.SetLocale("en")
	tt.Frame()
	badge, ok := tt.Find("1 active shell")
	if !ok {
		t.Fatal("missing badge")
	}
	from := ui.Point{X: badge.Center().X, Y: badge.Y - 2}
	to := ui.Point{X: from.X, Y: badge.Y + 2}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	if toggles != 1 {
		t.Fatalf("moving from %v to %v across %v toggled %d times", from, to, badge, toggles)
	}
}

func TestWorkspaceStaticOverlayAllowsPointer(t *testing.T) {
	data := []sidebar.WorkspaceProject{{
		ID: "p", Label: "Project", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "a", Title: "One"},
			{ID: "b", Title: "Two"},
		},
	}}
	selects, moves, toggles := 0, 0, 0
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(280), s.Height(240)).Children(func() {
			sidebar.WorkspaceTree(nil, data, sidebar.WorkspaceTreeOptions{
				OnSelectSession:  func(string, string, string) { selects++ },
				OnReorderSession: func(string, string, string, int) { moves++ },
				OnProjectToggle:  func(string, bool) { toggles++ },
			}).Style(s.Width(280), s.Height(240))
			// Static decoration without input handlers.
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.Background(s.Color{A: 10}),
			).AccessHidden(true)
		})
	}, testkit.WithSize(320, 280), testkit.WithReduceMotion(true))
	a := h.MustFind("One").Center()
	b := h.MustFind("Two").Center()
	h.ClickAt(a)
	if !h.Focused("One") {
		t.Fatal("row missed focus")
	}
	h.Press(a, 0)
	h.MoveTo(b)
	h.Release(b)
	h.Frame()
	h.ClickAt(h.MustFind("Project").Center())
	if selects != 1 || moves != 1 || toggles != 1 || data[0].Expanded {
		t.Fatalf("select=%d move=%d toggle=%d expanded=%t",
			selects, moves, toggles, data[0].Expanded)
	}
}

func TestWorkspaceDoubleClickAcrossTailGap(t *testing.T) {
	data := []sidebar.WorkspaceProject{{
		ID: "p", Label: "Project", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "w", Branch: "main",
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s", Title: "One"},
			},
		}},
	}}
	var row, a, b ui.Element
	toggles, actions, opens := 0, 0, 0
	h := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, data, sidebar.WorkspaceTreeOptions{
			ShowWorktrees:    true,
			OnWorktreeToggle: func(string, string, bool) { toggles++ },
			OnSelectWorktree: func(string, string) { opens++ },
			OnWorktreeTail: func(_ sidebar.WorkspaceProject, _ sidebar.WorkspaceWorktree, r ui.Element) {
				row = r
				a = sidebar.RowAction(r, "New", icons.Plus()).OnClick(func() { actions++ })
				b = sidebar.RowAction(r, "More", icons.Plus()).OnClick(func() { actions++ })
			},
		}).Style(s.Width(280), s.Height(240))
	}, testkit.WithSize(320, 280), testkit.WithReduceMotion(true))
	h.MoveTo(row.Bounds().Center())
	h.Frame()
	// Release between the actions.
	x := (a.Bounds().X + a.Bounds().W + b.Bounds().X) / 2
	start := ui.Point{X: x, Y: row.Bounds().Y}
	end := ui.Point{X: x, Y: start.Y + 3}
	h.Press(start, 0)
	h.MoveTo(end)
	h.Release(end)
	first := toggles
	// Second click of a double click.
	h.PressButton(end, 0, 2)
	h.Release(end)
	expanded := data[0].Worktrees[0].Expanded
	if first != 1 || toggles != 2 || opens != 1 || actions != 0 || expanded {
		t.Fatalf("first=%d total=%d open=%d action=%d expanded=%t", first, toggles, opens, actions, expanded)
	}
}

func TestWorkspaceOverlayClickAfterTailPress(t *testing.T) {
	for _, end := range []string{"outside", "cancel"} {
		t.Run(end, func(t *testing.T) {
			data := []sidebar.WorkspaceProject{{
				ID: "p", Label: "Project", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{{ID: "s", Title: "Session"}},
			}}
			var tail ui.Element
			clicks := 0
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(280), s.Height(240)).Children(func() {
					sidebar.WorkspaceTree(nil, data, sidebar.WorkspaceTreeOptions{
						OnProjectTail: func(_ sidebar.WorkspaceProject, row ui.Element) {
							tail = sidebar.RowAction(row, "New", icons.Plus()).OnClick(func() { t.Fatal("unexpected tail click") })
						},
						OnSelectSession: func(string, string, string) { clicks++ },
					}).Style(s.Width(280), s.Height(240))
					ui.Box().Style(s.Position(s.Absolute), s.Insets(0, 90, 0, 0), s.Background(s.Color{A: 10})).AccessHidden(true)
				})
			}, testkit.WithSize(340, 280), testkit.WithReduceMotion(true))
			h.Frame()
			h.MoveTo(tail.Bounds().Center())
			h.Frame()
			h.Press(tail.Bounds().Center(), 0)
			if !tail.Focused() {
				t.Fatal("tail did not receive press")
			}
			if end == "outside" {
				out := ui.Point{X: 320, Y: 100}
				h.MoveTo(out)
				h.Release(out)
			} else {
				h.CancelPress()
			}
			h.ClickAt(h.MustFind("Session").Center())
			if clicks != 1 {
				t.Fatalf("session clicks = %d", clicks)
			}
		})
	}
}
