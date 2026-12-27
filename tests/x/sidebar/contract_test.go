package sidebar_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestSidebarDisabledContractCoverage(t *testing.T) {
	t.Run("Sidebar", func(t *testing.T) {
		rev := ui.NewSignal(0)
		selected := ui.NewSignal("a")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					_ = rev.Get()
					return []sidebar.SidebarNode{
						{ID: "a", Label: "Overview"},
						{ID: "b", Label: "Settings"},
					}
				}, sidebar.Options{
					Label:      prop.Str("Navigation"),
					SelectedID: selected.Get,
					OnSelect: func(string) {
						fires++
					},
				}).Style(s.Width(260), s.Height(220))
			},
			ChurnInternal: func(*testkit.Harness) {
				rev.Set(rev.Peek() + 1)
				selected.Set("a")
			},
			Trigger: func(h *testkit.Harness) {
				if item, ok := h.AccessByRole(ui.RoleTreeItem, "Settings"); ok {
					h.ClickAt(testkit.AccessCenter(item))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("WorkspaceTree", func(t *testing.T) {
		rev := ui.NewSignal(0)
		selected := ui.NewSignal("s1")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					_ = rev.Get()
					return []sidebar.WorkspaceProject{{
						ID: "p1", Label: "Repo", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s1", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Idle}},
							{ID: "s2", Title: "Beta", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					}}
				}, sidebar.WorkspaceTreeOptions{
					Label:      prop.Str("Workspace"),
					SelectedID: selected.Get,
					OnSelectSession: func(_, _, _ string) {
						fires++
					},
				}).Style(s.Width(280), s.Height(240))
			},
			ChurnInternal: func(*testkit.Harness) {
				rev.Set(rev.Peek() + 1)
				selected.Set("s1")
			},
			Trigger: func(h *testkit.Harness) {
				for _, info := range h.AccessAll() {
					if info.Role == ui.RoleTreeItem && strings.HasPrefix(info.Name, "Beta") {
						h.ClickAt(testkit.AccessCenter(info))
						return
					}
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ActionRow", func(t *testing.T) {
		selected := ui.NewSignal(false)
		count := ui.NewSignal(2)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.ActionRow("New Session", icons.Plus(), sidebar.ActionRowOptions{
					Selected: selected.Get,
					Count:    count.Get,
					OnClick:  func() { fires++ },
				}).Style(s.Width(240))
			},
			ChurnInternal: func(*testkit.Harness) {
				selected.Set(!selected.Peek())
				count.Set(count.Peek() + 1)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "New Session"); ok {
					h.ClickAt(testkit.AccessCenter(btn))
				}
			},
			Fires: func() int { return fires },
		})

		// Caller root ObserveInput must coexist with ActionRow's internal release guard.
		obsUp, rowClicks := 0, 0
		var other ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				other = ui.Button("Other")
				sidebar.ActionRow("Create Task", icons.Plus(), sidebar.ActionRowOptions{
					OnClick: func() { rowClicks++ },
				}).Style(s.Width(220)).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
						obsUp++
					}
				})
			})
		}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
		rowInfo := h.MustAccessByRole(ui.RoleButton, "Create Task")
		rowCenter := testkit.AccessCenter(rowInfo)
		otherCenter := other.Bounds().Center()

		// Secondary-button hijack must not activate ActionRow.
		h.Press(otherCenter, 0)
		h.PressButton(rowCenter, 2, 0)
		h.Release(rowCenter)
		h.ReleaseButton(rowCenter, 2)
		if rowClicks != 0 {
			t.Fatalf("ActionRow fired on middle-button hijack: clicks=%d", rowClicks)
		}

		// Normal click fires BOTH caller ObserveInput and ActionRow OnClick once.
		obsUp = 0
		h.ClickAt(rowCenter)
		if obsUp != 1 || rowClicks != 1 {
			t.Fatalf("ActionRow normal click: obsUp=%d rowClicks=%d, want 1, 1", obsUp, rowClicks)
		}
	})

	t.Run("NavRail", func(t *testing.T) {
		active := ui.NewSignal("home")
		rev := ui.NewSignal(0)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.NavRail(func() []sidebar.NavRailItem {
					_ = rev.Get()
					return []sidebar.NavRailItem{
						{ID: "home", Label: "Home", Icon: icons.Home(), OnClick: func() { fires++; active.Set("home") }},
						{ID: "tasks", Label: "Tasks", Icon: icons.ListChecks(), OnClick: func() { fires++; active.Set("tasks") }},
					}
				}, sidebar.NavRailOptions{
					ActiveID: active.Get,
				}).Label("Primary Rail").Style(s.Height(240))
			},
			ChurnInternal: func(*testkit.Harness) {
				rev.Set(rev.Peek() + 1)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Tasks"); ok {
					h.ClickAt(testkit.AccessCenter(btn))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ArchivedSessionsView", func(t *testing.T) {
		var st sidebar.ArchivedSessionsState
		t.Cleanup(st.Close)
		rev := ui.NewSignal(0)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
					_ = rev.Get()
					return []sidebar.ArchivedSession{{
						ID: "a1", Title: "Old Session", ProjectID: "p1", ProjectLabel: "Core",
						ArchivedAtLabel: "1h ago", ArchivedAtOrder: 10,
					}}
				}, sidebar.ArchivedSessionsOptions{
					OnClose: func() { fires++ },
				}).Style(s.Size(s.Fill))
			},
			ChurnInternal: func(*testkit.Harness) {
				rev.Set(rev.Peek() + 1)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "关闭已归档"); ok {
					h.ClickAt(testkit.AccessCenter(btn))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SessionActionMenuInline", func(t *testing.T) {
		var state menu.ActionMenuState
		unread := ui.NewSignal(true)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
					ObjectID:     "s-1",
					Title:        prop.Str("Session 1"),
					TriggerLabel: prop.Str("Session actions"),
					Tone:         func() session.Tone { return session.Idle },
					Unread:       unread.Get,
					OnAction:     func(string, sidebar.SessionMenuActionID) { fires++ },
				}, ui.Element{})
			},
			ChurnInternal: func(*testkit.Harness) {
				unread.Set(!unread.Peek())
			},
			Trigger: func(h *testkit.Harness) {
				if trig, ok := h.AccessByRole(ui.RoleMenuButton, "Session actions"); ok {
					h.ClickAt(testkit.AccessCenter(trig))
					h.Frame()
					if item, ok := h.AccessByRole(ui.RoleMenuItem, "Fork 会话"); ok {
						h.ClickAt(testkit.AccessCenter(item))
					}
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("WorktreeActionMenuInline", func(t *testing.T) {
		var state menu.ActionMenuState
		ahead := ui.NewSignal(1)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sidebar.WorktreeActionMenu(&state, sidebar.WorktreeMenuOptions{
					ObjectID:     "wt-1",
					Branch:       prop.Str("feat/nav"),
					BaseBranch:   prop.Str("main"),
					TriggerLabel: prop.Str("Worktree actions"),
					HasRemote:    prop.True,
					HasUpstream:  prop.True,
					Ahead:        ahead.Get,
					OnAction:     func(string, sidebar.WorktreeMenuActionID) { fires++ },
				}, ui.Element{})
			},
			ChurnInternal: func(*testkit.Harness) {
				ahead.Set(ahead.Peek() + 1)
			},
			Trigger: func(h *testkit.Harness) {
				if trig, ok := h.AccessByRole(ui.RoleMenuButton, "Worktree actions"); ok {
					h.ClickAt(testkit.AccessCenter(trig))
					h.Frame()
					if item, ok := h.AccessByRole(ui.RoleMenuItem, "打开 Workspace"); ok {
						h.ClickAt(testkit.AccessCenter(item))
					}
				}
			},
			Fires: func() int { return fires },
		})
	})
}

func TestActionMenuContextOnlyDisabledAndLiveState(t *testing.T) {
	t.Run("SessionContextOnly", func(t *testing.T) {
		var state menu.ActionMenuState
		disabled := ui.NewSignal(false)
		unread := ui.NewSignal(true)
		tone := ui.NewSignal(session.Idle)
		rowClicks := 0
		var actions []sidebar.SessionMenuActionID
		var hostEl ui.Element

		h := testkit.New(t, func() {
			row := ui.Row().Style(s.Width(240), s.Height(34)).OnClick(func() { rowClicks++ }).Label("Live session row")
			row.Children(func() {
				ui.Text("Live session row")
			})
			hostEl = sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
				ObjectID:    "sess-live",
				Title:       prop.Str("Live session"),
				Tone:        tone.Get,
				Unread:      unread.Get,
				ContextOnly: true,
				OnAction:    func(_ string, a sidebar.SessionMenuActionID) { actions = append(actions, a) },
			}, row).Disabled(disabled)
		}, testkit.WithSize(440, 440), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		if !hostEl.Valid() {
			t.Fatal("ContextOnly SessionActionMenu must return a valid chainable element")
		}

		// Right-click opens context menu without selecting the row.
		rowRect := h.MustFind("Live session row")
		center := ui.Point{X: rowRect.X + rowRect.W/2, Y: rowRect.Y + rowRect.H/2}
		h.RightClickAt(center)
		h.Frame()
		if !state.ContextOpen.Peek() || rowClicks != 0 {
			t.Fatalf("right-click open=%v rowClicks=%d, want (true, 0)", state.ContextOpen.Peek(), rowClicks)
		}

		// Mutating live state while open disables MarkRead immediately so stale click cannot fire.
		unread.Set(false)
		h.Frame()
		markRead, ok := h.AccessByRole(ui.RoleMenuItem, "Mark as read")
		if !ok || !markRead.Disabled {
			t.Fatalf("MarkRead item after live unread=false: ok=%v disabled=%v, want (true, true)", ok, markRead.Disabled)
		}
		h.ClickAt(testkit.AccessCenter(markRead))
		h.Frame()
		if len(actions) != 0 {
			t.Fatalf("stale MarkRead dispatched after unread became false: %v", actions)
		}

		// Chaining Disabled(true) dismisses the open context menu and blocks re-opening.
		disabled.Set(true)
		h.Frame()
		h.Frame()
		if state.ContextOpen.Peek() {
			t.Fatal("chaining Disabled(true) on ContextOnly SessionActionMenu did not close open menu")
		}
		h.RightClickAt(center)
		h.Frame()
		if state.ContextOpen.Peek() {
			t.Fatal("disabled ContextOnly SessionActionMenu re-opened on right-click")
		}
	})

	t.Run("WorktreeContextOnly", func(t *testing.T) {
		var state menu.ActionMenuState
		disabled := ui.NewSignal(false)
		dirty := ui.NewSignal(0)
		locked := ui.NewSignal(false)
		rowClicks := 0
		var actions []sidebar.WorktreeMenuActionID
		var hostEl ui.Element

		h := testkit.New(t, func() {
			row := ui.Row().Style(s.Width(260), s.Height(32)).OnClick(func() { rowClicks++ }).Label("feat/ctx")
			row.Children(func() {
				ui.Text("feat/ctx")
			})
			hostEl = sidebar.WorktreeActionMenu(&state, sidebar.WorktreeMenuOptions{
				ObjectID:    "wt-live",
				Branch:      prop.Str("feat/ctx"),
				BaseBranch:  prop.Str("main"),
				HasRemote:   prop.True,
				HasUpstream: prop.True,
				DirtyFiles:  dirty.Get,
				Locked:      locked.Get,
				ContextOnly: true,
				OnAction:    func(_ string, a sidebar.WorktreeMenuActionID) { actions = append(actions, a) },
			}, row).Disabled(disabled)
		}, testkit.WithSize(520, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		if !hostEl.Valid() {
			t.Fatal("ContextOnly WorktreeActionMenu must return a valid chainable element")
		}

		rowRect := h.MustFind("feat/ctx")
		center := ui.Point{X: rowRect.X + rowRect.W/2, Y: rowRect.Y + rowRect.H/2}
		h.RightClickAt(center)
		h.Frame()
		if !state.ContextOpen.Peek() || rowClicks != 0 {
			t.Fatalf("worktree right-click open=%v rowClicks=%d, want (true, 0)", state.ContextOpen.Peek(), rowClicks)
		}

		// Becoming dirty while open disables Merge into base immediately so stale click cannot dispatch.
		dirty.Set(2)
		h.Frame()
		mergeItem, ok := h.AccessByRole(ui.RoleMenuItem, "Merge into base")
		if !ok || !mergeItem.Disabled {
			t.Fatalf("Merge item after live dirty=2: ok=%v disabled=%v, want (true, true)", ok, mergeItem.Disabled)
		}
		h.ClickAt(testkit.AccessCenter(mergeItem))
		h.Frame()
		if len(actions) != 0 {
			t.Fatalf("stale Merge dispatched after worktree became dirty: %v", actions)
		}

		// Chaining Disabled(true) dismisses the open menu and blocks right-click reopen.
		disabled.Set(true)
		h.Frame()
		h.Frame()
		if state.ContextOpen.Peek() {
			t.Fatal("chaining Disabled(true) on ContextOnly WorktreeActionMenu did not close open menu")
		}
		h.RightClickAt(center)
		h.Frame()
		if state.ContextOpen.Peek() {
			t.Fatal("disabled ContextOnly WorktreeActionMenu re-opened on right-click")
		}
	})
}

func TestWorkspaceTreeUnifiedStatusFilterAndWorktreeDisclosureTransitions(t *testing.T) {
	projects := ui.NewSignalFunc([]sidebar.WorkspaceProject{{
		ID: "p1", Label: "repo", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "wt-dyn", Branch: "feat/empty-toggle", Primary: true, Expanded: true,
			Sessions: nil,
		}},
	}}, nil)

	var filterState sidebar.WorkspaceFilterState
	prefs := sidebar.WorkspacePrefs{AttentionOnly: true}

	h := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects.Get, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("UnifiedTree"),
			ShowWorktrees: true,
		}).Style(s.Width(320), s.Height(260))
	}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// 0 sessions: worktree must NOT expose Expanded=true even though WorkspaceWorktree.Expanded is true.
	wt, ok := h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle")
	if !ok {
		t.Fatal("missing empty worktree row")
	}
	if wt.Expanded {
		t.Fatalf("0-session worktree reported Expanded=true: %+v", wt)
	}

	// Focus the 0-session worktree row via Tab -> Down.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	if wt, ok = h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle"); !ok || !wt.Focused {
		t.Fatalf("failed to focus 0-session worktree: ok=%v node=%+v", ok, wt)
	}

	// 0 -> 1 session (with unread waiting status): Expanded flips true, focus stays on worktree,
	// AND filter/attention/row all agree on the unified SessionStatus record.
	withOne := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "repo", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "wt-dyn", Branch: "feat/empty-toggle", Primary: true, Expanded: true,
			Sessions: []sidebar.WorkspaceSession{{
				ID: "s1", Title: "Urgent task",
				Status: sidebar.SessionStatus{Tone: session.Waiting, Unread: true},
			}},
		}},
	}}
	projects.Set(withOne)
	h.Frame()
	h.Frame()

	wt, ok = h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle")
	if !ok || !wt.Expanded || !wt.Focused {
		t.Fatalf("0->1 worktree semantics/focus mismatch: ok=%v node=%+v", ok, wt)
	}
	// Keyboard Left/Right toggles the newly expandable worktree while focused.
	h.Key(0, ui.KeyLeft)
	h.Frame()
	if wt, ok = h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle · 1 waiting"); ok && wt.Expanded {
		t.Fatalf("Left did not collapse 0->1 worktree: %+v", wt)
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if wt, ok = h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle"); !ok || !wt.Expanded || !wt.Focused {
		t.Fatalf("Right did not re-expand 0->1 worktree: ok=%v node=%+v", ok, wt)
	}
	if got := sidebar.AttentionCount(withOne); got != 1 {
		t.Fatalf("AttentionCount = %d, want 1", got)
	}
	if !sidebar.HasUnreadSessions(withOne) {
		t.Fatal("HasUnreadSessions = false, want true")
	}
	vis, filtering := filterState.FilterProjects(withOne, prefs)
	if !filtering || len(vis) != 1 || len(vis[0].Worktrees) != 1 || len(vis[0].Worktrees[0].Sessions) != 1 {
		t.Fatalf("AttentionOnly filter diverged from row status: filtering=%v vis=%+v", filtering, vis)
	}
	if _, ok := h.AccessByRole(ui.RoleTreeItem, "Urgent task · A question or approval needs attention; execution may continue · Unread replies"); !ok {
		t.Fatalf("rendered row status diverged from unified SessionStatus: %v", h.AccessAll())
	}

	// 1 -> 0 sessions: Expanded clears back to false while keeping focus on the worktree row.
	withZero := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "repo", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "wt-dyn", Branch: "feat/empty-toggle", Primary: true, Expanded: true,
			Sessions: nil,
		}},
	}}
	projects.Set(withZero)
	h.Frame()
	h.Frame()

	wt, ok = h.AccessByRole(ui.RoleTreeItem, "feat/empty-toggle")
	if !ok || wt.Expanded || !wt.Focused {
		t.Fatalf("1->0 worktree semantics/focus mismatch: ok=%v node=%+v", ok, wt)
	}
}

func TestWorkspaceTreeDragAutoScrollStopsOnWindowInactive(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 80)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("s-%03d", i),
			Title:  fmt.Sprintf("AutoScroll Sess %03d", i),
			Status: sidebar.SessionStatus{Tone: session.Idle},
		}
	}
	projects := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "Long Repo", Expanded: true, Sessions: sessions,
	}}
	scroll := ui.NewScrollState()
	reorders := 0

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:            prop.Str("AutoScrollTree"),
			Scroll:           scroll,
			OnReorderSession: func(string, string, string, int) { reorders++ },
		}).Style(s.Width(260), s.Height(300))
	}, testkit.WithoutTheme(), testkit.WithSize(280, 320), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	s0 := treeItemBoundsByPrefix(t, tt, "AutoScroll Sess 000")
	tt.Press(ui.Point{X: s0.X + 40, Y: s0.Y + s0.H/2}, 0)
	tt.MoveTo(ui.Point{X: s0.X + 40, Y: 294})
	tt.Advance(250 * time.Millisecond)
	if scroll.Y() <= 0 {
		t.Fatalf("expected drag edge auto-scroll to move viewport, got scroll.Y()=%.1f", scroll.Y())
	}

	// Deactivating the window must cancel the drag and stop auto-scroll immediately.
	tt.SetWindowActive(false)
	tt.Frame()
	stoppedY := scroll.Y()
	tt.Advance(400 * time.Millisecond)
	if scroll.Y() != stoppedY {
		t.Fatalf("auto-scroll kept moving while window inactive: %.1f -> %.1f", stoppedY, scroll.Y())
	}
	if tt.FrameRequested() {
		t.Fatal("inactive window left auto-scroll frame loop active")
	}
	tt.Release(ui.Point{X: s0.X + 40, Y: 294})
	tt.Frame()
	if reorders != 0 {
		t.Fatalf("canceled drag after window inactive fired %d reorders", reorders)
	}
}

func TestSidebarAndWorkspaceStateRevealCommands(t *testing.T) {
	t.Run("SidebarStateRevealIndependentOfAutoFollow", func(t *testing.T) {
		open := []bool{true, true, true}
		nodes := makeLongSidebarNodes(3, 12, open)
		scroll := ui.NewScrollState()
		var state sidebar.State

		h := testkit.New(t, func() {
			sidebar.Sidebar(&state, nodes, sidebar.Options{
				Label:          prop.Str("ManualReveal"),
				SelectedID:     prop.Str("item-2-10"),
				RevealSelected: false,
				Scroll:         scroll,
			}).Style(s.Width(260), s.Height(220))
		}, testkit.WithSize(320, 300), testkit.WithReduceMotion(true))
		h.Frame()
		h.Frame()
		if scroll.Y() != 0 {
			t.Fatalf("RevealSelected=false scrolled unexpectedly on mount: %g", scroll.Y())
		}

		state.RevealSelected()
		h.Frame()
		h.Frame()
		if scroll.Y() <= 0 {
			t.Fatalf("State.RevealSelected did not scroll when RevealSelected option is false: %g", scroll.Y())
		}
	})

	t.Run("WorkspaceStateRepeatedAndMissingReveal", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{{
			ID: "p1", Label: "alpha", Expanded: false,
			Worktrees: []sidebar.WorkspaceWorktree{{
				ID: "wt1", Branch: "main", Primary: true, Expanded: false,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "s1", Title: "Target", Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
			}},
		}}
		var ws sidebar.WorkspaceState
		// Pre-mount reveal on a missing target must be consumed once on mount without lingering.
		ws.Reveal(sidebar.WorkspaceTarget{SessionID: "nonexistent"})

		var data hostChanges
		h := testkit.New(t, func() {
			sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("CmdTree"),
				ShowWorktrees: true,
			}).Style(s.Width(280), s.Height(220))
		}, testkit.WithSize(320, 260), testkit.WithReduceMotion(true))
		h.Frame()
		if projects[0].Expanded {
			t.Fatal("missing pre-mount reveal expanded unrelated project")
		}

		// Adding the missing target later must NOT fire the already-consumed missing request.
		projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions, sidebar.WorkspaceSession{
			ID: "nonexistent", Title: "Added Later", Status: sidebar.SessionStatus{Tone: session.Idle},
		})
		data.publish()
		h.Frame()
		if projects[0].Expanded {
			t.Fatal("consumed missing reveal lingered and expanded later-added target")
		}

		// Repeated Reveal calls with the same ID re-expand after manual collapse.
		ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
		h.Frame()
		if !projects[0].Expanded || !projects[0].Worktrees[0].Expanded {
			t.Fatal("first Reveal(s1) did not expand collapsed ancestors")
		}
		projects[0].Expanded = false
		data.publish()
		h.Frame()
		ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
		h.Frame()
		if !projects[0].Expanded {
			t.Fatal("second Reveal(s1) with same ID did not re-trigger")
		}
	})
}

func TestArchivedDeleteDialogRejectsSecondaryButtonHijack(t *testing.T) {
	entries := []sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha session", ProjectID: "p1", ProjectLabel: "alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
		{ID: "s2", Title: "Beta session", ProjectID: "p1", ProjectLabel: "alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "2h ago", ArchivedAtOrder: 10},
	}
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)
	var deleted [][]string
	var data hostChanges
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
			data.track()
			return entries
		}, sidebar.ArchivedSessionsOptions{
			OnDelete: func(ids []string) {
				deleted = append(deleted, append([]string(nil), ids...))
				data.refresh()
			},
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if err := h.Click("Select"); err != nil {
		t.Fatalf("enter batch mode: %v", err)
	}
	h.Frame()
	if err := h.Click("Select Alpha session"); err != nil {
		t.Fatalf("check Alpha session: %v", err)
	}
	h.Frame()
	if err := h.Click("Delete permanently"); err != nil {
		t.Fatalf("open delete dialog: %v", err)
	}
	h.Frame()

	cancelBtn := h.MustAccessByRole(ui.RoleButton, "Cancel")
	confirmBtn := h.MustAccessByRole(ui.RoleButton, "Delete (1)")
	cancelCenter := testkit.AccessCenter(cancelBtn)
	confirmCenter := testkit.AccessCenter(confirmBtn)

	// Primary press on Cancel -> middle press on Confirm -> primary release on Confirm must NEVER delete.
	h.Press(cancelCenter, 0)
	h.PressButton(confirmCenter, 2, 0)
	h.Release(confirmCenter)
	h.ReleaseButton(confirmCenter, 2)
	h.Frame()

	if len(deleted) != 0 {
		t.Fatalf("hijacked release triggered OnDelete: %v", deleted)
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Delete (1)"); !ok {
		t.Fatal("delete confirmation dialog closed or lost checked target on hijacked release")
	}

	// Subsequent normal Confirm click deletes exactly once.
	h.ClickAt(confirmCenter)
	h.Frame()
	if len(deleted) != 1 || len(deleted[0]) != 1 || deleted[0][0] != "s1" {
		t.Fatalf("normal Confirm after hijack = %v, want [[s1]]", deleted)
	}
}

func TestSidebarInternalButtonsGuardHijackAndAncestorDisable(t *testing.T) {
	t.Run("WorkspaceSectionBarAndEmptyFooter", func(t *testing.T) {
		ancDis := ui.NewSignal(false)
		var filterSt sidebar.WorkspaceFilterState
		prefs := sidebar.WorkspacePrefs{HideHibernated: true}
		footerPrefs := sidebar.WorkspacePrefs{AttentionOnly: true}
		var other ui.Element
		newProj, clearCount, footerClear := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				other = ui.Button("Other")
				ui.Column().Style(s.Width(280), s.Gap(6)).KeepFocus().Disabled(ancDis).Children(func() {
					sidebar.WorkspaceSectionBar(&filterSt, []sidebar.WorkspaceProject{{ID: "p1", Label: "Core"}}, sidebar.WorkspaceSectionBarOptions{
						Title:          prop.Str("Projects"),
						Collapsible:    true,
						Prefs:          &prefs,
						OnNewProject:   func() { newProj++ },
						OnClearFilters: func() { clearCount++ },
					})
					sidebar.WorkspaceEmptyFilterFooter(&filterSt, sidebar.WorkspaceEmptyFilterOptions{
						Prefs:   &footerPrefs,
						OnClear: func() { footerClear++ },
					})
				})
			})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		otherPt := other.Bounds().Center()
		headPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Projects"))
		addPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "New project"))
		clearPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Clear filters"))
		footerPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show all projects"))

		// Mid-press ancestor disable on collapsible header and New project button.
		h.Press(headPt, 0)
		ancDis.Set(true)
		h.Release(headPt)
		if prefs.SectionCollapsed {
			t.Fatal("mid-press ancestor disable still toggled SectionCollapsed")
		}
		ancDis.Set(false)
		h.Frame()

		// Secondary-button hijack on New project, Clear filter, and EmptyFooter button.
		for _, pt := range []ui.Point{addPt, clearPt, footerPt} {
			h.Press(otherPt, 0)
			h.PressButton(pt, 2, 0)
			h.Release(pt)
			h.ReleaseButton(pt, 2)
		}
		if newProj != 0 || clearCount != 0 || footerClear != 0 {
			t.Fatalf("hijacked release fired workspace toolbar actions: newProj=%d clear=%d footer=%d", newProj, clearCount, footerClear)
		}

		// Keyboard activation still works normally.
		if err := h.Focus("New project"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnter)
		if newProj != 1 {
			t.Fatalf("Enter on New project = %d, want 1", newProj)
		}
	})

	t.Run("SidebarRowsAndNavRailAndArchivedClose", func(t *testing.T) {
		ancDis := ui.NewSignal(false)
		var other ui.Element
		var navSt sidebar.State
		var archSt sidebar.ArchivedSessionsState
		t.Cleanup(archSt.Close)
		rowClicks, railClicks, closeClicks := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				other = ui.Button("Other")
				ui.Column().Style(s.Width(420), s.Gap(8)).KeepFocus().Disabled(ancDis).Children(func() {
					sidebar.Sidebar(&navSt, []sidebar.SidebarNode{
						{ID: "a", Label: "Overview"},
						{ID: "b", Label: "Settings"},
					}, sidebar.Options{
						Label:      prop.Str("Nav"),
						SelectedID: prop.Str("a"),
						OnSelect:   func(string) { rowClicks++ },
					}).Style(s.Width(220), s.Height(90))
					sidebar.NavRail([]sidebar.NavRailItem{
						{ID: "tasks", Label: "Tasks", Icon: icons.ListChecks(), OnClick: func() { railClicks++ }},
					}, sidebar.NavRailOptions{}).Style(s.Height(48))
					sidebar.ArchivedSessionsView(&archSt, []sidebar.ArchivedSession{
						{ID: "s1", Title: "Old", ProjectID: "p1", ProjectLabel: "Core", ArchivedAtLabel: "1h"},
					}, sidebar.ArchivedSessionsOptions{
						OnClose: func() { closeClicks++ },
					}).Style(s.Width(420), s.Height(140))
				})
			})
		}, testkit.WithSize(480, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		otherPt := other.Bounds().Center()
		rowPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleTreeItem, "Settings"))
		railPt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Tasks"))
		closePt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Close archived"))

		for _, pt := range []ui.Point{rowPt, railPt, closePt} {
			h.Press(otherPt, 0)
			h.PressButton(pt, 2, 0)
			h.Release(pt)
			h.ReleaseButton(pt, 2)
		}
		if rowClicks != 0 || railClicks != 0 || closeClicks != 0 {
			t.Fatalf("hijacked release fired sidebar buttons: row=%d rail=%d close=%d", rowClicks, railClicks, closeClicks)
		}

		// Mid-press ancestor disable on NavRail & Close.
		h.Press(railPt, 0)
		ancDis.Set(true)
		h.Release(railPt)
		ancDis.Set(false)
		h.Frame()
		h.Press(closePt, 0)
		ancDis.Set(true)
		h.Release(closePt)
		ancDis.Set(false)
		h.Frame()
		if railClicks != 0 || closeClicks != 0 {
			t.Fatalf("mid-press ancestor disable fired: rail=%d close=%d", railClicks, closeClicks)
		}

		// Normal clicks still work.
		h.ClickAt(rowPt)
		h.ClickAt(railPt)
		h.ClickAt(closePt)
		if rowClicks != 1 || railClicks != 1 || closeClicks != 1 {
			t.Fatalf("normal clicks after guards: row=%d rail=%d close=%d, want 1, 1, 1", rowClicks, railClicks, closeClicks)
		}
	})
}

func TestActionMenuNonContextOnlyDisabledDoesNotClobberCaller(t *testing.T) {
	var state menu.ActionMenuState
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Width(240), s.Height(34)).Label("Session Row")
		row.Children(func() {
			ui.Text("Session Row")
			sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
				ObjectID:     "s1",
				Title:        prop.Str("Session 1"),
				TriggerLabel: prop.Str("Session actions"),
				OnAction:     func(string, sidebar.SessionMenuActionID) {},
			}, row).Disabled(disabled)
		})
	}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	rowPt := h.MustFind("Session Row").Center()
	trigInfo := h.MustAccessByRole(ui.RoleMenuButton, "Session actions")
	trigPt := testkit.AccessCenter(trigInfo)

	// Rapid toggle: disable -> frame -> re-enable -> press -> disable before release must keep caller Disabled(true) intact.
	disabled.Set(true)
	h.Frame()
	disabled.Set(false)
	h.Press(trigPt, 0)
	disabled.Set(true)
	h.Release(trigPt)
	h.Frame()
	h.Frame()

	if state.IsOpen() || state.IsContextOpen() {
		t.Fatalf("disabled trigger opened menu: open=%v ctx=%v", state.IsOpen(), state.IsContextOpen())
	}
	if trig := h.MustAccessByRole(ui.RoleMenuButton, "Session actions"); !trig.Disabled {
		t.Fatal("delayed Post overwrote caller .Disabled(true) on inline SessionActionMenu trigger")
	}

	// Chaining .Disabled(true) on the returned trigger also blocks row right-click.
	h.RightClickAt(rowPt)
	h.Frame()
	if state.IsContextOpen() {
		t.Fatal("disabled SessionActionMenu trigger still allowed row context menu to open")
	}

	// Re-enabling restores both trigger click and row right-click.
	disabled.Set(false)
	h.Frame()
	h.ClickAt(trigPt)
	h.Frame()
	if !state.IsOpen() {
		t.Fatal("re-enabled SessionActionMenu trigger failed to open")
	}
}
