package sidebar_test

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTreeVirtualizedWholeGroupLongDistanceAutoScroll(t *testing.T) {
	makeSessions := func(prefix, titlePrefix string, n int) []sidebar.WorkspaceSession {
		out := make([]sidebar.WorkspaceSession, n)
		for i := range n {
			out[i] = sidebar.WorkspaceSession{
				ID:     fmt.Sprintf("%s-%03d", prefix, i),
				Title:  fmt.Sprintf("%s %03d", titlePrefix, i),
				Status: sidebar.SessionStatus{Tone: session.Idle},
			}
		}
		return out
	}

	projects := []sidebar.WorkspaceProject{
		{ID: "gp-1", Label: "Group Alpha", Expanded: true, Sessions: makeSessions("ga", "Alpha Sess", 100)},
		{ID: "gp-2", Label: "Group Beta", Expanded: true, Sessions: makeSessions("gb", "Beta Sess", 100)},
	}
	scroll := ui.NewScrollState()
	var movedID string
	var movedTo int

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:  prop.Str("Large Virtual Groups"),
			Scroll: scroll,
			OnReorderProject: func(projID string, to int) {
				movedID, movedTo = projID, to
				for i := range projects {
					if projects[i].ID == projID {
						projects = moveSliceAt(projects, i, to)
						break
					}
				}
			},
		}).Style(s.Width(260)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(280, 380), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	alphaHeader := treeItemBoundsByPrefix(t, tt, "Group Alpha")
	alphaSess0Rest := treeItemBoundsByPrefix(t, tt, "Alpha Sess 000")
	expectedHeaderToChild := alphaSess0Rest.Y - alphaHeader.Y

	// Drag Group Alpha header into the bottom auto-scroll zone and advance well
	// past 1 viewport and past the two-group swap midpoint (~1820 DIP).
	tt.Press(ui.Point{X: alphaHeader.X + 40, Y: alphaHeader.Y + alphaHeader.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaHeader.X + 40, Y: 352})
	for range 12 {
		tt.Advance(600 * time.Millisecond)
		if scroll.Y() > 2050 {
			break
		}
	}
	if scroll.Y() <= 1900 {
		t.Fatalf("expected long-distance auto-scroll past midpoint (>1900 DIP), got scroll.Y()=%.1f", scroll.Y())
	}

	// Move pointer to the middle of the viewport so displaced Beta rows occupy
	// the upper half and the lifted Alpha header + its first children occupy the
	// lower half of the viewport.
	tt.MoveTo(ui.Point{X: alphaHeader.X + 40, Y: 200})
	tt.Frame()

	// 1. Verify Group Alpha header and its immediate child sessions right below it
	//    are mounted and visibly translated together inside the floating card.
	alphaHeaderDrag := treeItemBoundsByPrefix(t, tt, "Group Alpha")
	alphaSess0Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 000")
	alphaSess1Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 001")
	alphaSess2Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 002")
	if alphaHeaderDrag.Y < 150 || alphaHeaderDrag.Y > 240 {
		t.Fatalf("lifted Group Alpha header Y=%.1f outside expected mid-viewport band [150..240]", alphaHeaderDrag.Y)
	}
	if absFloat32((alphaSess0Drag.Y-alphaHeaderDrag.Y)-expectedHeaderToChild) > 1.5 {
		t.Fatalf("Alpha Sess 000 gap below lifted header = %.1f, want %.1f", alphaSess0Drag.Y-alphaHeaderDrag.Y, expectedHeaderToChild)
	}
	if !(alphaSess0Drag.Y < alphaSess1Drag.Y && alphaSess1Drag.Y < alphaSess2Drag.Y) {
		t.Fatalf("lifted child sessions out of order: Ys=(%.1f, %.1f, %.1f)", alphaSess0Drag.Y, alphaSess1Drag.Y, alphaSess2Drag.Y)
	}

	// 2. Verify displaced neighbor Group Beta rows shifted into the visible
	//    upper viewport are actually mounted and visible.
	betaVisibleInViewport := 0
	totalMountedTreeItems := 0
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleTreeItem {
			continue
		}
		totalMountedTreeItems++
		if strings.HasPrefix(info.Name, "Beta Sess") && info.Bounds.Y+info.Bounds.H > 0 && info.Bounds.Y < 200 {
			betaVisibleInViewport++
		}
	}
	if betaVisibleInViewport < 3 {
		t.Fatalf("expected displaced Group Beta sessions mounted in upper viewport, got %d (scroll.Y()=%.1f)", betaVisibleInViewport, scroll.Y())
	}

	// 3. Total mounted tree items must remain strictly viewport-bounded out of 202 total rows.
	if totalMountedTreeItems > 90 {
		t.Fatalf("mounted tree items = %d out of 202 total rows; expected viewport-bounded count (<= 90)", totalMountedTreeItems)
	}

	// Release commits the project reorder cleanly.
	tt.Release(ui.Point{X: alphaHeader.X + 40, Y: 200})
	tt.Frame()
	if movedID != "gp-1" || movedTo != 1 || projects[0].ID != "gp-2" || projects[1].ID != "gp-1" {
		t.Fatalf("long-distance virtual project drop = (%q, %d), order=[%s %s]", movedID, movedTo, projects[0].ID, projects[1].ID)
	}
}

func TestWorkspaceTreeReleaseCommitRevalidationGuards(t *testing.T) {
	t.Run("same-frame backing slice mutation aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		arm, mutated := false, false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			route := ui.Column().Style(s.Width(s.Fill))
			route.Children(func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label:            prop.Str("Mutate Guard"),
					ShowWorktrees:    true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
			route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				if arm {
					arm = false
					mutated = true
					projects[0].Worktrees[0].Sessions[2].ID = "s-replaced"

				}
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		arm = true
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !mutated || moves != 0 {
			t.Fatalf("mutated=%v moves=%d, want true / 0", mutated, moves)
		}
	})

	t.Run("group collapse on release pass aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		arm, collapsed := false, false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			route := ui.Column().Style(s.Width(s.Fill))
			route.Children(func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label:            prop.Str("Collapse Guard"),
					ShowWorktrees:    true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
			route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				if arm {
					arm = false
					collapsed = true
					projects[0].Worktrees[0].Expanded = false

				}
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		arm = true
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !collapsed || moves != 0 {
			t.Fatalf("collapsed=%v moves=%d, want true / 0", collapsed, moves)
		}
	})

	t.Run("late Hidden after WorkspaceTree returns aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		hideTree := false
		moves, builds := 0, 0
		var data hostChanges
		tt := testkit.New(t, func() {
			builds++
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			tree := sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Hidden Guard"),
				ShowWorktrees:    true,
				OnReorderSession: func(string, string, string, int) { moves++ },
			}).Style(s.Width(260)).Style(s.Height(420))
			tree.Hidden(func() bool { data.track(); return hideTree })
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		hideTree = true
		data.publish()
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if moves != 0 {
			t.Fatalf("late Hidden(true) still delivered reorder (%d)", moves)
		}
		idle := builds
		tt.Advance(100 * time.Millisecond)
		if builds != idle {
			t.Fatalf("unexpected idle builds after hidden abort: %d", builds-idle)
		}
	})

	t.Run("same-frame OnChange backing slice mutation aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		var guard ui.Element
		mutated := false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				// Earlier sibling control whose OnChange mutates the backing slice on the release pass.
				guard = ui.Box().Key("early-onchange-guard").Style(s.Width(1), s.Height(1))
				guard.OnChange(func() {
					mutated = true
					projects[0].Worktrees[0].Sessions[1].ID = "s-swapped"
				})
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label:            prop.Str("OnChange Mutate Guard"),
					ShowWorktrees:    true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		guard.SetChanged()
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !mutated || moves != 0 {
			t.Fatalf("OnChange mutated=%v moves=%d, want true / 0", mutated, moves)
		}
	})

	t.Run("same-length sibling replacement skips stale settle and glow", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			replacement []sidebar.WorkspaceSession
			wantAtIdx   int
		}{
			{
				name: "moved-index-with-replaced-sibling",
				replacement: []sidebar.WorkspaceSession{
					{ID: "s-new-1", Title: "New One", Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s-a3", Title: "Alpha Three", Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s-a1", Title: "Alpha One", Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
				wantAtIdx: 2,
			},
			{
				name: "original-index-with-replaced-sibling",
				replacement: []sidebar.WorkspaceSession{
					{ID: "s-a1", Title: "Alpha One", Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s-new-1", Title: "New One", Status: sidebar.SessionStatus{Tone: session.Idle}},
					{ID: "s-new-2", Title: "New Two", Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
				wantAtIdx: 0,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				projects := reorderSampleProjects()
				var capturedTok theme.Tokens
				moves := 0
				tt := testkit.New(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					capturedTok = *theme.TokensOf().Peek()
					sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
						Label:         prop.Str("Replace Guard"),
						ShowWorktrees: true,
						OnReorderSession: func(_, _, _ string, _ int) {
							moves++
							projects[0].Worktrees[0].Sessions = slices.Clone(tc.replacement)
						},
					}).Style(s.Width(260)).Style(s.Height(420))
				}, testkit.WithoutTheme(), testkit.WithSize(280, 440)).Tester
				tt.Frame()

				s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
				s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
				wantY := s1Rest.Y
				if tc.wantAtIdx == 2 {
					wantY = s3Rest.Y
				}
				tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
				tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
				tt.Advance(240 * time.Millisecond)
				tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
				tt.Frame()
				if moves != 1 {
					t.Fatalf("expected callback once, got %d", moves)
				}
				// Alpha One must land directly at its resting slot with no stale
				// settle offset and no Selection.Mark drop glow border.
				s1Now := treeItemBoundsByPrefix(t, tt, "Alpha One")
				if absFloat32(s1Now.Y-wantY) > 0.5 {
					t.Fatalf("same-length replacement seeded stale settle offset: Y=%.1f, want %.1f", s1Now.Y, wantY)
				}
				img := tt.Image()
				glowHits := 0
				for y := int(s1Now.Y) - 1; y <= int(s1Now.Y)+1; y++ {
					for x := int(s1Now.X) + 16; x < int(s1Now.X+s1Now.W)-16; x++ {
						if colorCloseRGBA(img.RGBAAt(x, y), capturedTok.Selection.Mark, 24) {
							glowHits++
						}
					}
				}
				if glowHits != 0 {
					t.Fatalf("same-length replacement unexpectedly painted %d drop glow pixels", glowHits)
				}
			})
		}
	})
}

func TestWorkspaceTreeDragIdentityScopedByParentContainer(t *testing.T) {
	for _, tc := range []struct {
		name          string
		showWorktrees bool
		extraSessions int
	}{
		{name: "standard-3level", showWorktrees: true},
		{name: "standard-flattened", showWorktrees: false},
		{name: "virtual-3level", showWorktrees: true, extraSessions: 55},
	} {
		t.Run(tc.name, func(t *testing.T) {
			extra := make([]sidebar.WorkspaceSession, tc.extraSessions)
			for i := range extra {
				extra[i] = sidebar.WorkspaceSession{
					ID:     fmt.Sprintf("pad-%02d", i),
					Title:  fmt.Sprintf("Pad Session %02d", i),
					Status: sidebar.SessionStatus{Tone: session.Idle},
				}
			}
			projects := []sidebar.WorkspaceProject{
				{
					ID: "p-dup", Label: "Shared IDs", Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID: "wt-one", Branch: "branch-one", Primary: true, Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-shared", Title: "One Shared", Status: sidebar.SessionStatus{Tone: session.Idle}},
								{ID: "s-one-2", Title: "One Second", Status: sidebar.SessionStatus{Tone: session.Idle}},
							},
						},
						{
							ID: "wt-two", Branch: "branch-two", Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-shared", Title: "Two Shared", Status: sidebar.SessionStatus{Tone: session.Idle}},
								{ID: "s-two-2", Title: "Two Second", Status: sidebar.SessionStatus{Tone: session.Idle}},
							},
						},
						{
							ID: "", Branch: "empty-id-branch", Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-ambig-1", Title: "Ambig One", Status: sidebar.SessionStatus{Tone: session.Idle}},
								{ID: "s-ambig-2", Title: "Ambig Two", Status: sidebar.SessionStatus{Tone: session.Idle}},
							},
						},
					},
				},
			}
			if len(extra) > 0 {
				projects = append(projects, sidebar.WorkspaceProject{
					ID: "p-pad", Label: "Padding Repo", Expanded: true, Sessions: extra,
				})
			}

			var events []string
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("Container Scoped"),
					ShowWorktrees: tc.showWorktrees,
					OnReorderSession: func(projID, wtID, sessID string, to int) {
						events = append(events, fmt.Sprintf("%s/%s/%s->%d", projID, wtID, sessID, to))
						for pi := range projects {
							if projects[pi].ID != projID {
								continue
							}
							for wi := range projects[pi].Worktrees {
								if projects[pi].Worktrees[wi].ID != wtID {
									continue
								}
								for si := range projects[pi].Worktrees[wi].Sessions {
									if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
										projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
										return
									}
								}
							}
						}
					},
				}).Style(s.Width(280)).Style(s.Height(520))
			}, testkit.WithoutTheme(), testkit.WithSize(300, 560), testkit.WithReduceMotion(true)).Tester
			tt.Frame()

			// Drag s-shared in wt-one: must not be overwritten by wt-two's s-shared.
			oneShared := treeItemBoundsByPrefix(t, tt, "One Shared")
			oneSecond := treeItemBoundsByPrefix(t, tt, "One Second")
			tt.Press(ui.Point{X: oneShared.X + 40, Y: oneShared.Y + oneShared.H/2}, 0)
			tt.MoveTo(ui.Point{X: oneShared.X + 40, Y: oneSecond.Y + oneSecond.H - 4})
			tt.Release(ui.Point{X: oneShared.X + 40, Y: oneSecond.Y + oneSecond.H - 4})
			tt.Frame()

			if !slices.Equal(events, []string{"p-dup/wt-one/s-shared->1"}) {
				t.Fatalf("wt-one drag events = %v, want [p-dup/wt-one/s-shared->1]", events)
			}
			if projects[0].Worktrees[0].Sessions[1].ID != "s-shared" || projects[0].Worktrees[1].Sessions[0].ID != "s-shared" {
				t.Fatalf("unexpected orders after wt-one drag: wt1=%+v wt2=%+v",
					projects[0].Worktrees[0].Sessions, projects[0].Worktrees[1].Sessions)
			}

			// Drag s-shared in wt-two independently.
			twoShared := treeItemBoundsByPrefix(t, tt, "Two Shared")
			twoSecond := treeItemBoundsByPrefix(t, tt, "Two Second")
			tt.Press(ui.Point{X: twoShared.X + 40, Y: twoShared.Y + twoShared.H/2}, 0)
			tt.MoveTo(ui.Point{X: twoShared.X + 40, Y: twoSecond.Y + twoSecond.H - 4})
			tt.Release(ui.Point{X: twoShared.X + 40, Y: twoSecond.Y + twoSecond.H - 4})
			tt.Frame()

			if !slices.Equal(events, []string{"p-dup/wt-one/s-shared->1", "p-dup/wt-two/s-shared->1"}) {
				t.Fatalf("wt-two drag events = %v", events)
			}
			if projects[0].Worktrees[1].Sessions[1].ID != "s-shared" {
				t.Fatalf("wt-two did not reorder s-shared: %+v", projects[0].Worktrees[1].Sessions)
			}

			// Sessions inside an empty-ID worktree must not be draggable or alias direct sessions.
			ambig1 := treeItemBoundsByPrefix(t, tt, "Ambig One")
			ambig2 := treeItemBoundsByPrefix(t, tt, "Ambig Two")
			tt.Press(ui.Point{X: ambig1.X + 40, Y: ambig1.Y + ambig1.H/2}, 0)
			tt.MoveTo(ui.Point{X: ambig1.X + 40, Y: ambig2.Y + ambig2.H - 4})
			if tt.Cursor() == s.CursorGrabbing {
				t.Fatal("session inside empty-ID worktree entered grabbing state")
			}
			tt.Release(ui.Point{X: ambig1.X + 40, Y: ambig2.Y + ambig2.H - 4})
			tt.Frame()
			if len(events) != 2 {
				t.Fatalf("empty-ID worktree session unexpectedly emitted reorder: %v", events)
			}
		})
	}
}

func TestWorkspaceTreeLargeSiblingDragBoundedAllocations(t *testing.T) {
	measure := func(peerCount int) (idleBytesPerFrame, dragBytesPerStep uint64) {
		t.Helper()
		sessions := make([]sidebar.WorkspaceSession, peerCount)
		for i := range sessions {
			sessions[i] = sidebar.WorkspaceSession{
				ID:     fmt.Sprintf("peer-%04d", i),
				Title:  fmt.Sprintf("Peer Session %04d", i),
				Status: sidebar.SessionStatus{Tone: session.Idle},
			}
		}
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p-huge", Label: "Huge Repo", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{ID: "wt-huge", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
				},
			},
		}
		scroll := ui.NewScrollState()
		var movedID string
		var movedTo int

		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("Huge Virtual Tree"),
				ShowWorktrees: true,
				Scroll:        scroll,
				OnReorderSession: func(projID, wtID, sessID string, to int) {
					movedID, movedTo = sessID, to
					if projID == "p-huge" && wtID == "wt-huge" {
						for i := range projects[0].Worktrees[0].Sessions {
							if projects[0].Worktrees[0].Sessions[i].ID == sessID {
								projects[0].Worktrees[0].Sessions = moveSliceAt(projects[0].Worktrees[0].Sessions, i, to)
								return
							}
						}
					}
				},
			}).Style(s.Width(260)).Style(s.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(280, 380), testkit.WithReduceMotion(true)).Tester
		tt.Frame()
		tt.Frame()

		var idleBefore, idleAfter runtime.MemStats
		const idleFrames = 20
		runtime.GC()
		runtime.ReadMemStats(&idleBefore)
		for range idleFrames {
			tt.Frame()
		}
		runtime.ReadMemStats(&idleAfter)
		idleBytesPerFrame = (idleAfter.TotalAlloc - idleBefore.TotalAlloc) / idleFrames

		s0 := treeItemBoundsByPrefix(t, tt, "Peer Session 0000")
		s3 := treeItemBoundsByPrefix(t, tt, "Peer Session 0003")
		tt.Press(ui.Point{X: s0.X + 40, Y: s0.Y + s0.H/2}, 0)
		tt.MoveTo(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H/2})
		tt.Frame()

		var before, after runtime.MemStats
		const dragSteps = 20
		runtime.GC()
		runtime.ReadMemStats(&before)
		for i := range dragSteps {
			y := s3.Y + s3.H/2 + float32(i%2)*4
			tt.MoveTo(ui.Point{X: s0.X + 40, Y: y})
		}
		runtime.ReadMemStats(&after)
		dragBytesPerStep = (after.TotalAlloc - before.TotalAlloc) / dragSteps

		tt.Release(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H/2})
		tt.Frame()
		if movedID != "peer-0000" || movedTo != 3 || projects[0].Worktrees[0].Sessions[3].ID != "peer-0000" {
			t.Fatalf("peerCount=%d drag drop = (%q, %d), idx3=%q", peerCount, movedID, movedTo, projects[0].Worktrees[0].Sessions[3].ID)
		}
		return idleBytesPerFrame, dragBytesPerStep
	}

	smallIdle, smallDrag := measure(200)
	largeIdle, largeDrag := measure(2500)
	t.Logf("virtual tree allocs: 200 peers (idle=%d B, drag=%d B) vs 2,500 peers (idle=%d B, drag=%d B)",
		smallIdle, smallDrag, largeIdle, largeDrag)

	// With idle collection skipped, uniform pitch math, in-place snapshot
	// verification, and reused scratch buffers, both idle and active drag
	// allocations stay viewport-bounded rather than scaling with 2,500 peers.
	if largeIdle > 24*1024 {
		t.Fatalf("2,500-sibling idle frame allocated %d B/frame, want <= 24576 B/frame", largeIdle)
	}
	if largeDrag > 48*1024 {
		t.Fatalf("2,500-sibling drag allocated %d B/step, want <= 49152 B/step", largeDrag)
	}
	if smallDrag > 0 && float64(largeDrag)/float64(smallDrag) > 1.5 {
		t.Fatalf("drag allocations scaled with peer count: 200=%d B/step, 2500=%d B/step", smallDrag, largeDrag)
	}
}

func TestWorkspaceTreeReorderCallbackDispatchesAfterBuildOutsidePaintAndHandlesRejection(t *testing.T) {
	projects := reorderSampleProjects()
	acceptMove := false
	inBuild := false
	inPaint := false
	ranInBuild := false
	ranInPaint := false
	var calls []string

	tt := testkit.New(t, func() {
		inBuild = true
		defer func() { inBuild = false }()
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		tree := sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Action Phase Dispatch"),
			ShowWorktrees: true,
			OnReorderSession: func(projID, wtID, sessID string, to int) {
				if inBuild {
					ranInBuild = true
				}
				if inPaint {
					ranInPaint = true
				}
				calls = append(calls, fmt.Sprintf("S:%s->%d", sessID, to))
				if !acceptMove {
					return
				}
				for pi := range projects {
					if projects[pi].ID != projID {
						continue
					}
					for wi := range projects[pi].Worktrees {
						if projects[pi].Worktrees[wi].ID != wtID {
							continue
						}
						for si := range projects[pi].Worktrees[wi].Sessions {
							if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
								projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
								return
							}
						}
					}
				}
			},
			OnReorderProject: func(projID string, to int) {
				if inBuild {
					ranInBuild = true
				}
				if inPaint {
					ranInPaint = true
				}
				calls = append(calls, fmt.Sprintf("P:%s->%d", projID, to))
				if !acceptMove {
					return
				}
				for pi := range projects {
					if projects[pi].ID == projID {
						projects = moveSliceAt(projects, pi, to)
						return
					}
				}
			},
		}).Style(s.Width(280)).Style(s.Height(520))
		tree.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Host rejection: callback runs in post-build action phase (neither mid-build nor inside DrawOver) strictly once.
	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if ranInPaint {
		t.Fatal("OnReorderSession ran inside DrawOver paint stack")
	}
	if ranInBuild {
		t.Fatal("OnReorderSession ran mid-build before chained tree/ancestor modifiers finished")
	}
	if len(calls) != 1 || calls[0] != "S:s-a1->2" {
		t.Fatalf("host-rejected reorder calls = %v, want single [S:s-a1->2]", calls)
	}
	if projects[0].Worktrees[0].Sessions[0].ID != "s-a1" {
		t.Fatalf("rejected move mutated order unexpectedly: %s", projects[0].Worktrees[0].Sessions[0].ID)
	}

	// 2. Accepted top-level project move: callback runs in post-build action phase strictly once,
	// and subsequent frames do not re-fire it.
	acceptMove = true
	calls = nil
	alpha := treeItemBoundsByPrefix(t, tt, "Alpha")
	notes := treeItemBoundsByPrefix(t, tt, "Notes")
	tt.Press(ui.Point{X: alpha.X + 40, Y: alpha.Y + alpha.H/2}, 0)
	tt.MoveTo(ui.Point{X: alpha.X + 40, Y: notes.Y + notes.H - 4})
	tt.Release(ui.Point{X: alpha.X + 40, Y: notes.Y + notes.H - 4})
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if ranInPaint {
		t.Fatal("OnReorderProject ran inside DrawOver paint stack")
	}
	if ranInBuild {
		t.Fatal("OnReorderProject ran mid-build before chained tree/ancestor modifiers finished")
	}
	if len(calls) != 1 || calls[0] != "P:p-alpha->2" {
		t.Fatalf("accepted project reorder calls = %v, want single [P:p-alpha->2]", calls)
	}
	if projects[2].ID != "p-alpha" {
		t.Fatalf("expected p-alpha at index 2, got %q", projects[2].ID)
	}
}

func TestWorkspaceTreeDispatchFrameLateDisableAbortsAndDoesNotReplayOnRecovery(t *testing.T) {
	for _, disableAncestor := range []bool{false, true} {
		name := "late-tree-disabled-on-dispatch-frame"
		if disableAncestor {
			name = "late-ancestor-disabled-on-dispatch-frame"
		}
		t.Run(name, func(t *testing.T) {
			projects := reorderSampleProjects()
			disabled := ui.NewSignal(false)
			moves := 0

			var data hostChanges
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				host := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
				host.Children(func() {
					tree := sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
						data.track()
						return projects
					}, sidebar.WorkspaceTreeOptions{
						Label:            prop.Str("Dispatch Disable Guard"),
						ShowWorktrees:    true,
						OnReorderSession: func(string, string, string, int) { moves++ },
					}).Style(s.Width(280)).Style(s.Height(520))
					if !disableAncestor {
						tree.Disabled(disabled)
					}
				})
				if disableAncestor {
					host.Disabled(disabled)
				}
			}, testkit.WithoutTheme(), testkit.WithSize(320, 560), testkit.WithReduceMotion(true)).Tester
			tt.Frame()

			s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
			s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
			tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
			tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
			// Disable after the release pass and before the scheduled delivery.
			tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
			disabled.Set(true)
			tt.Frame()
			if moves != 0 {
				t.Fatalf("dispatch-frame late Disabled(true) still delivered reorder (%d)", moves)
			}

			// Re-enabling on subsequent frames must not replay the retired commit.
			disabled.Set(false)

			tt.Frame()
			tt.Frame()
			if moves != 0 {
				t.Fatalf("re-enabling tree replayed retired reorder (%d)", moves)
			}
		})
	}
}
