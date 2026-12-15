package sidebar_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func makeScaleWorkspace(count int) []sidebar.WorkspaceProject {
	sessions := make([]sidebar.WorkspaceSession, count)
	for i := range count {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("s%d", i),
			Title:  fmt.Sprintf("Session %d", i),
			Status: sidebar.SessionStatus{Tone: status.SessionIdle},
		}
	}
	return []sidebar.WorkspaceProject{
		{
			ID: "p0", Label: "Project", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w0", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
			},
		},
	}
}

func TestWorkspaceTreeVirtualKeyboardAndAccessibility(t *testing.T) {
	projects := makeScaleWorkspace(160)
	// Disable & exit 10 consecutive sessions (> 6 overscan rows) to ensure
	// Up/Down skip arbitrary runs of non-navigable items across the full tree.
	for i := 3; i < 8; i++ {
		projects[0].Worktrees[0].Sessions[i].Disabled = true
	}
	for i := 8; i < 13; i++ {
		projects[0].Worktrees[0].Sessions[i].Exiting = true
	}
	const wantSetSize = 162 - 10 // 1 project + 1 worktree + 150 navigable sessions

	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("NavTree"),
			ShowWorktrees: true,
			Scroll:        scroll,
		}).Style(style.Width(340)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	requireFocused := func(wantLabel string, wantPos int) ui.AccessInfo {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTreeItem, wantLabel)
		if !ok {
			var focusedLabel string
			for _, it := range tt.AccessAll() {
				if it.Focused {
					focusedLabel = fmt.Sprintf("%q(pos=%d/%d)", it.Name, it.PosInSet, it.SetSize)
				}
			}
			t.Fatalf("missing RoleTreeItem %q (currently focused=%s, scroll.Y()=%.1f)", wantLabel, focusedLabel, scroll.Y())
		}
		if !item.Focused {
			t.Fatalf("expected %q to be focused", wantLabel)
		}
		if wantPos > 0 && (item.PosInSet != wantPos || item.SetSize != wantSetSize) {
			t.Fatalf("%q PosInSet/SetSize = %d/%d, want %d/%d", wantLabel, item.PosInSet, item.SetSize, wantPos, wantSetSize)
		}
		return item
	}

	tt.Key(0, ui.KeyTab)
	requireFocused("Project", 1)

	// Right on open project moves to its first child worktree.
	tt.Key(0, ui.KeyRight)
	requireFocused("main", 2)

	// Right on open worktree moves to its first navigable session.
	tt.Key(0, ui.KeyRight)
	requireFocused("Session 0 · Idle, round finished or interrupted", 3)

	// Left on session moves back to parent worktree.
	tt.Key(0, ui.KeyLeft)
	requireFocused("main", 2)

	// Left on open worktree collapses it while keeping focus on worktree.
	tt.Key(0, ui.KeyLeft)
	if projects[0].Worktrees[0].Expanded {
		t.Fatal("Left did not collapse open worktree")
	}
	requireFocused("main", 0)

	// Right re-expands collapsed worktree and second Right enters Session 0.
	tt.Key(0, ui.KeyRight)
	if !projects[0].Worktrees[0].Expanded {
		t.Fatal("Right did not expand collapsed worktree")
	}
	requireFocused("main", 2)
	tt.Key(0, ui.KeyRight)
	requireFocused("Session 0 · Idle, round finished or interrupted", 3)

	// Down skips past the 10 consecutive disabled/exiting sessions (s3..s12) to s13.
	tt.Key(0, ui.KeyDown) // s1
	tt.Key(0, ui.KeyDown) // s2
	tt.Key(0, ui.KeyDown) // skips s3..s12 -> s13
	requireFocused("Session 13 · Idle, round finished or interrupted", 6)

	// Up skips back across s3..s12 to s2.
	tt.Key(0, ui.KeyUp)
	requireFocused("Session 2 · Idle, round finished or interrupted", 5)

	// End jumps to the true last navigable item (Session 159) and brings it into view.
	tt.Key(0, ui.KeyEnd)
	endItem := requireFocused("Session 159 · Idle, round finished or interrupted", wantSetSize)
	treeNode, _ := tt.AccessByRole(ui.RoleTree, "NavTree")
	if endItem.Bounds.Y < treeNode.Bounds.Y-1 || endItem.Bounds.Y+endItem.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
		t.Fatalf("End target bounds %v outside viewport %v", endItem.Bounds, treeNode.Bounds)
	}

	// Home jumps back to the first navigable item (Project) and brings it into view.
	tt.Key(0, ui.KeyHome)
	homeItem := requireFocused("Project", 1)
	if homeItem.Bounds.Y < treeNode.Bounds.Y-1 || homeItem.Bounds.Y+homeItem.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
		t.Fatalf("Home target bounds %v outside viewport %v", homeItem.Bounds, treeNode.Bounds)
	}

	// RTL reverses Left/Right: Left enters child/opens, Right goes to parent/closes.
	t.Run("RTL", func(t *testing.T) {
		rtlProjects := makeScaleWorkspace(80)
		ttRTL := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, rtlProjects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("NavTreeRTL"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		ttRTL.SetLocale("en")
		ttRTL.SetDirection(ui.RightToLeft)
		ttRTL.Frame()

		ttRTL.Key(0, ui.KeyTab)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "Project"); !ok || !it.Focused {
			t.Fatal("RTL Tab did not focus Project")
		}
		ttRTL.Key(0, ui.KeyLeft)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("RTL Left did not move from open Project to child main")
		}
		ttRTL.Key(0, ui.KeyLeft)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "Session 0 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("RTL Left did not move from open main to child Session 0")
		}
		ttRTL.Key(0, ui.KeyRight)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("RTL Right did not move from Session 0 to parent main")
		}
		ttRTL.Key(0, ui.KeyRight)
		if rtlProjects[0].Worktrees[0].Expanded {
			t.Fatal("RTL Right did not collapse open worktree main")
		}
	})
}

func TestWorkspaceTreeFocusRetentionAndFallback(t *testing.T) {
	t.Run("scroll-out-retains-focus-and-navigates", func(t *testing.T) {
		projects := makeScaleWorkspace(160)
		scroll := ui.NewScrollState()
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("ScrollFocusTree"),
				ShowWorktrees: true,
				Scroll:        scroll,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		for range 15 { // Project -> main -> Session 0..13
			tt.Key(0, ui.KeyDown)
		}
		want13 := "Session 13 · Idle, round finished or interrupted"
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want13); !ok || !it.Focused {
			t.Fatal("expected Session 13 focused before scroll")
		}
		scroll.ScrollTo(0, 2700)
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want13); !ok || !it.Focused {
			t.Fatal("scrolling focused Session 13 out of viewport dropped focus")
		}
		tt.Key(0, ui.KeyDown)
		want14 := "Session 14 · Idle, round finished or interrupted"
		it14, ok := tt.AccessByRole(ui.RoleTreeItem, want14)
		if !ok || !it14.Focused {
			var focusedLabel string
			for _, it := range tt.AccessAll() {
				if it.Focused {
					focusedLabel = fmt.Sprintf("%q(pos=%d/%d)", it.Name, it.PosInSet, it.SetSize)
				}
			}
			t.Fatalf("Down after scrolling away did not move focus to Session 14 (found=%v, focused=%s, scroll.Y()=%.1f)", ok, focusedLabel, scroll.Y())
		}
		treeNode, _ := tt.AccessByRole(ui.RoleTree, "ScrollFocusTree")
		if it14.Bounds.Y < treeNode.Bounds.Y-1 || it14.Bounds.Y+it14.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
			t.Fatalf("Session 14 bounds %v were not scrolled back into viewport %v", it14.Bounds, treeNode.Bounds)
		}
	})

	t.Run("threshold-both-directions-and-no-focus-steal", func(t *testing.T) {
		// 45 sessions + 1 project + 1 worktree = 47 rows (non-virtual).
		projects := makeScaleWorkspace(45)
		scroll := ui.NewScrollState()
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				ui.Button("Outside")
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					data.track()
					return projects
				}, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("ThresholdTree"),
					ShowWorktrees: true,
					Scroll:        scroll,
				}).Style(style.Width(340)).Style(style.Height(320))
			})
		}, testkit.WithoutTheme(), testkit.WithSize(360, 380), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		// Tab to Outside, then Tab into Tree -> Down -> Down to Session 0.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyDown)
		want0 := "Session 0 · Idle, round finished or interrupted"
		want1 := "Session 1 · Idle, round finished or interrupted"
		want2 := "Session 2 · Idle, round finished or interrupted"
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want0); !ok || !it.Focused {
			t.Fatal("Session 0 not focused at 47 rows")
		}

		// Grow across 48-row threshold (47 -> 49 rows, non-virtual -> virtual).
		projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions,
			sidebar.WorkspaceSession{ID: "s45", Title: "Session 45"},
			sidebar.WorkspaceSession{ID: "s46", Title: "Session 46"},
		)
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want0); !ok || !it.Focused {
			t.Fatal("focus lost crossing threshold 47 -> 49")
		}
		tt.Key(0, ui.KeyDown)
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want1); !ok || !it.Focused {
			t.Fatal("Down failed after crossing threshold 47 -> 49")
		}

		// Shrink back across 48-row threshold (49 -> 47 rows, virtual -> non-virtual).
		projects[0].Worktrees[0].Sessions = projects[0].Worktrees[0].Sessions[:45]
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want1); !ok || !it.Focused {
			t.Fatal("focus lost crossing threshold 49 -> 47")
		}
		tt.Key(0, ui.KeyDown)
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want2); !ok || !it.Focused {
			t.Fatal("Down failed after crossing threshold 49 -> 47")
		}

		// Move focus outside the tree; threshold changes, scrolling, and deletion
		// must NEVER steal focus away from the external control.
		tt.Click("Outside")
		if !tt.Focused("Outside") {
			t.Fatal("Outside button did not take focus")
		}
		projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions,
			sidebar.WorkspaceSession{ID: "s45", Title: "Session 45"},
			sidebar.WorkspaceSession{ID: "s46", Title: "Session 46"},
		)
		scroll.ScrollTo(0, 800)
		data.publish()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("virtual switch / scroll stole focus from Outside button")
		}
		projects[0].Worktrees[0].Sessions = projects[0].Worktrees[0].Sessions[3:] // deletes s0..s2
		data.publish()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("deleting previously focused row stole focus from Outside button")
		}
	})

	t.Run("deterministic-fallback-delete-disable-exit-collapse", func(t *testing.T) {
		projects := makeScaleWorkspace(60)
		var data hostChanges
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("FallbackTree"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		for range 7 { // Project -> main -> s0..s5
			tt.Key(0, ui.KeyDown)
		}
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 5 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("Session 5 not focused")
		}
		// Delete Session 5 -> falls back to Session 6.
		ss := projects[0].Worktrees[0].Sessions
		projects[0].Worktrees[0].Sessions = append(ss[:5], ss[6:]...)
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 6 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("deleting Session 5 did not fall back focus to Session 6")
		}
		// Disable Session 6 -> falls back to Session 7.
		projects[0].Worktrees[0].Sessions[5].Disabled = true
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 7 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("disabling Session 6 did not fall back focus to Session 7")
		}
		// Mark Session 7 Exiting -> falls back to Session 8.
		projects[0].Worktrees[0].Sessions[6].Exiting = true
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 8 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("marking Session 7 Exiting did not fall back focus to Session 8")
		}
		// Collapse enclosing worktree -> falls back to worktree row.
		projects[0].Worktrees[0].Expanded = false
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("collapsing worktree did not fall back focus to main")
		}
	})
}

func TestWorkspaceTreeFlattenedDisabledWorktree(t *testing.T) {
	for _, total := range []int{10, 60} {
		for _, showWT := range []bool{false, true} {
			t.Run(fmt.Sprintf("n=%d/showWT=%v", total, showWT), func(t *testing.T) {
				disabledSess := []sidebar.WorkspaceSession{
					{ID: "s-dis", Title: "DisabledWT Session", Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
				}
				enabledSess := make([]sidebar.WorkspaceSession, total)
				for i := range total {
					enabledSess[i] = sidebar.WorkspaceSession{
						ID:     fmt.Sprintf("s-ok-%d", i),
						Title:  fmt.Sprintf("Enabled Session %d", i),
						Status: sidebar.SessionStatus{Tone: status.SessionIdle},
					}
				}
				projects := []sidebar.WorkspaceProject{
					{
						ID: "p0", Label: "Repo", Expanded: true,
						Worktrees: []sidebar.WorkspaceWorktree{
							{ID: "w-dis", Branch: "frozen", Primary: true, Expanded: true, Disabled: true, Sessions: disabledSess},
							{ID: "w-ok", Branch: "active", Expanded: true, Sessions: enabledSess},
						},
					},
				}
				var selected string
				var data hostChanges
				tt := testkit.New(t, func() {
					sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
						data.track()
						return projects
					}, sidebar.WorkspaceTreeOptions{
						Label:           prop.Str("FlatDisabledTree"),
						ShowWorktrees:   showWT,
						Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True, Modifier: ui.Alt},
						OnSelectSession: func(_, _, id string) { defer data.refresh(); selected = id },
					}).Style(style.Width(340)).Style(style.Height(320))
				}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
				tt.SetLocale("en")
				tt.Frame()

				// Clicking session inside disabled worktree must not trigger selection.
				if rect, ok := tt.Find("DisabledWT Session"); ok {
					tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
				}
				if selected != "" {
					t.Fatalf("clicked session under disabled worktree selected %q, want empty", selected)
				}

				// Alt+1 must skip the disabled worktree's sessions and select s-ok-0.
				tt.Key(ui.Alt, ui.Key1)
				tt.Frame()
				if selected != "s-ok-0" {
					t.Fatalf("Alt+1 selected %q, want s-ok-0", selected)
				}
			})
		}
	}
}

func TestWorkspaceTreeScaleAllocationAndIdle(t *testing.T) {
	measure := func(count int) (totalAlloc uint64, idleBuilds int) {
		projects := makeScaleWorkspace(count)
		// Mark every session past index 10 as Running to verify offscreen
		// running sessions do not wake idle rebuilds in virtual mode.
		for i := 10; i < count; i++ {
			projects[0].Worktrees[0].Sessions[i].Status.Tone = status.SessionRunning
		}
		var builds int
		tt := testkit.New(t, func() {
			builds++
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("ScaleTree"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Idle 2s check: offscreen Running sessions must cause 0 rebuilds.
		beforeIdle := builds
		tt.Advance(2 * time.Second)
		idleBuilds = builds - beforeIdle

		// Force 100 warm frames and measure TotalAlloc delta.
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		for range 100 {
			tt.Frame()
		}
		runtime.ReadMemStats(&m1)
		return m1.TotalAlloc - m0.TotalAlloc, idleBuilds
	}

	smallAlloc, smallIdle := measure(160)
	largeAlloc, largeIdle := measure(16000)
	t.Logf("100 frames TotalAlloc: 160 sessions=%d B, 16000 sessions=%d B (ratio=%.2fx)", smallAlloc, largeAlloc, float64(largeAlloc)/float64(max(smallAlloc, 1)))
	if smallIdle != 0 || largeIdle != 0 {
		t.Fatalf("offscreen running sessions caused idle rebuilds: small=%d large=%d", smallIdle, largeIdle)
	}
	if largeAlloc > smallAlloc*3 {
		t.Fatalf("16000-session allocation %d B exceeds 3x 160-session baseline %d B (O(N) allocation regression)", largeAlloc, smallAlloc)
	}
}

func BenchmarkWorkspaceTreeWarmFrame(b *testing.B) {
	sessions := make([]sidebar.WorkspaceSession, 0, 20)
	for i := range 20 {
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:            fmt.Sprintf("s-%02d", i),
			Title:         fmt.Sprintf("Session %02d", i),
			Runtime:       status.RuntimeAgent,
			ActiveWorkers: i % 3,
			Status:        sidebar.SessionStatus{Tone: status.SessionIdle, Unread: i%4 == 0, QueuePaused: i%5 == 0},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w1", Branch: "main", Primary: true, Expanded: true, ActiveShells: 2, Sessions: sessions[:10]},
				{ID: "w2", Branch: "feat/cache", Expanded: false, ActiveShells: 1, Sessions: sessions[10:]},
			},
		},
	}
	tt := testkit.New(b, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Nav"),
			ShowWorktrees: true,
		}).Style(style.Width(320)).Style(style.Height(420))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestWorkspaceTreePeekPreservesNonGitPendingAndSafeKeys(t *testing.T) {
	dirtyID := "bad\x00id\n{1}"
	projects := []sidebar.WorkspaceProject{
		{
			ID: "editor", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-feat", Branch: "feat/very-long-worktree-branch-name", Node: "desk", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "editor", Title: "Git running child", Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: status.SessionRunning},
						},
					},
				},
			},
		},
		{
			ID: dirtyID, Label: "Local notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: dirtyID, Title: "Pending non-Git review", Runtime: status.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: status.SessionWaiting},
				},
				{
					ID: "non-git-idle", Title: "Idle non-Git memo", Runtime: status.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: status.SessionIdle},
				},
			},
		},
	}

	peekActive := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Workspace"),
			ShowWorktrees: true,
			WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
				Enabled:     prop.True,
				ForceActive: func() bool { data.track(); return peekActive },
			},
		}).Style(style.Width(340)).Style(style.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 380), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// Verify 4-char server/host chip stays strictly before the worktree branch name.
	nodeRect, okNode := tt.Find("desk")
	branchRect, okBranch := tt.Find("feat/very-long-worktree-branch-name")
	if !okNode || !okBranch || nodeRect.X >= branchRect.X {
		t.Fatalf("host chip must precede branch name: node=%+v branch=%+v", nodeRect, branchRect)
	}

	// Capture row pixel slices at rest for Git child, non-Git pending, and non-Git idle.
	captureRow := func(label string) []byte {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing row text %q", label)
		}
		img := tt.Image()
		var out []byte
		x0, y0 := int(r.X), int(r.Y)
		x1, y1 := int(r.X+r.W), int(r.Y+r.H)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				out = append(out, px.R, px.G, px.B, px.A)
			}
		}
		return out
	}

	gitRest := captureRow("Git running child")
	nonGitPendingRest := captureRow("Pending non-Git review")
	nonGitIdleRest := captureRow("Idle non-Git memo")

	peekActive = true
	data.publish()
	tt.Frame()

	gitPeek := captureRow("Git running child")
	nonGitPendingPeek := captureRow("Pending non-Git review")
	nonGitIdlePeek := captureRow("Idle non-Git memo")

	if string(gitPeek) == string(gitRest) {
		t.Fatal("Git child session was not dimmed during WorktreePeek")
	}
	if string(nonGitIdlePeek) == string(nonGitIdleRest) {
		t.Fatal("Idle non-Git session was not dimmed during WorktreePeek")
	}
	if string(nonGitPendingPeek) != string(nonGitPendingRest) {
		t.Fatal("Pending non-Git attention session was dimmed/suppressed during WorktreePeek")
	}
}
