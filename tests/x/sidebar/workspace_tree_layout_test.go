package sidebar_test

import (
	"fmt"
	"image/color"
	"testing"
	"testing/fstest"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTreeCollapsedSelectedSessionKeepsBadgesAndWeakSelection(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{
				{
					ID: "proj-git", Label: "mila-ui", Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID: "wt-nav", Branch: "feat/session-nav", Expanded: true, ActiveShells: 1,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID: "s-selected", Title: "Active routing", ProviderIcon: icons.Terminal(),
									Runtime: session.RuntimeAgent, ActiveWorkers: 3,
									Status: sidebar.SessionStatus{Tone: session.Running},
								},
							},
						},
						{
							ID: "wt-other", Branch: "fix/scroll-clip", Expanded: false,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID: "s-other", Title: "Other run", ProviderIcon: icons.Bot(),
									Runtime: session.RuntimeAgent,
									Status:  sidebar.SessionStatus{Tone: session.Running},
								},
							},
						},
					},
				},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			selectedID := "s-selected"

			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					data.track()
					return projects
				}, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("Workspace"),
					SelectedID:    func() string { data.track(); return selectedID },
					ShowWorktrees: true,
					OnWorktreeTail: func(_ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {

						sidebar.RowAction(row, "Open "+wt.Branch, icons.AppWindow())

						sidebar.RowAction(row, "New "+wt.Branch, icons.MessageSquarePlus())
					},
					OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) bool {

						sidebar.RowAction(row, "Archive "+s.Title, icons.Archive())
						return false
					},
				}).Style(style.Width(340)).Style(style.Height(320)).Style(style.Background(app.Theme.Background))
			}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")

			// Single click feat/session-nav to collapse it, then move mouse completely away.
			wtBox, ok := tt.Find("feat/session-nav")
			if !ok {
				t.Fatal("missing feat/session-nav row")
			}
			tt.ClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
			tt.Frame()
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			tt.Frame()

			if projects[0].Worktrees[0].Expanded {
				t.Fatal("clicking feat/session-nav did not collapse it")
			}

			// 1. All three conservation badges ([>_ 1], [• 3], [● 1]) MUST stay visibly painted after pointer leaves.
			runBox, okR := tt.Find("1 running session")
			workerBox, okW := tt.Find("3 active subagents")
			shellBox, okS := tt.Find("1 active shell")
			if !okR || !okW || !okS {
				t.Fatalf("collapsed feat/session-nav missing conservation badges: shell=%v worker=%v run=%v", okS, okW, okR)
			}
			if !(shellBox.X < workerBox.X && workerBox.X < runBox.X) {
				t.Fatalf("collapsed conservation badge order wrong: shell=%.1f worker=%.1f run=%.1f", shellBox.X, workerBox.X, runBox.X)
			}
			gapSW := workerBox.X - (shellBox.X + shellBox.W)
			gapWR := runBox.X - (workerBox.X + workerBox.W)
			if diff := gapSW - gapWR; diff < -0.5 || diff > 0.5 {
				t.Fatalf("%s: collapsed conservation badge gaps uneven: shell->worker=%.1f worker->run=%.1f", mode, gapSW, gapWR)
			}
			if diff := workerBox.W - runBox.W; diff < -0.5 || diff > 0.5 {
				t.Fatalf("%s: single-digit count badge widths mismatched: worker=%.1f run=%.1f", mode, workerBox.W, runBox.W)
			}
			restImg := tt.Image()
			// At rest (pointer outside row), sample the row's own background and verify
			// each of the three badges paints distinct foreground pixels independently.
			rowBg := restImg.RGBAAt(int(shellBox.X-6), int(shellBox.Y+shellBox.H/2))
			for _, b := range []struct {
				name string
				rect ui.Rect
			}{
				{"shell", shellBox},
				{"worker", workerBox},
				{"running", runBox},
			} {
				ink := 0
				for y := int(b.rect.Y); y < int(b.rect.Y+b.rect.H); y++ {
					for x := int(b.rect.X); x < int(b.rect.X+b.rect.W); x++ {
						if restImg.RGBAAt(x, y) != rowBg {
							ink++
						}
					}
				}
				if ink == 0 {
					t.Fatalf("%s: collapsed %s badge painted no visible foreground pixels at rest", mode, b.name)
				}
			}

			// 2. Collapsed worktree containing the selected session keeps a restrained weak-selected visual mark
			//    without setting Selected(true), distinct from unselected collapsed fix/scroll-clip.
			navItem, okN := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · 1 active shell · 3 active subagents · 1 running session")
			otherItem, okO := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · 1 running session")
			if !okN || !okO {
				t.Fatalf("missing collapsed worktree items: nav=%v other=%v", okN, okO)
			}
			if navItem.Selected {
				t.Fatal("collapsed ancestor worktree must not claim direct Selected(true)")
			}
			barX := int(navItem.Bounds.X + 1)
			if mode == theme.AppearanceBlack {
				barX = int(navItem.Bounds.X + 7)
			}
			navBarPx := restImg.RGBAAt(barX, int(navItem.Bounds.Y+navItem.Bounds.H/2))
			otherBarPx := restImg.RGBAAt(barX, int(otherItem.Bounds.Y+otherItem.Bounds.H/2))
			if navBarPx == otherBarPx {
				t.Fatalf("%s: collapsed worktree containing selected session lacks weak-selected indicator: nav=%v other=%v",
					mode, navBarPx, otherBarPx)
			}

			// 3. Counts above 9 cap both badges at "9+" while preserving exact accessible totals.
			projects[0].Worktrees[0].ActiveShells = 12
			projects[0].Worktrees[0].Sessions[0].ActiveWorkers = 14
			data.publish()
			tt.Frame()
			capped := 0
			for _, txt := range tt.Texts() {
				if txt == "9+" {
					capped++
				}
			}
			if capped < 2 {
				t.Fatalf("%s: expected both >9 badges to cap at 9+, got %d in texts=%v", mode, capped, tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · 12 active shells · 14 active subagents · 1 running session"); !ok {
				t.Fatalf("%s: capped 9+ badges lost exact accessible totals", mode)
			}
		})
	}
}

func TestWorkspaceTreeWorktreeDoubleClickReleaseSuppression(t *testing.T) {
	newFixture := func() (*ui.Tester, []sidebar.WorkspaceProject, *int, float32, float32) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "repo", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "w1", Branch: "feat/dbl", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s1", Title: "Session 1", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
				},
			},
		}
		opened := 0
		var data hostChanges
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Nav"),
				ShowWorktrees:    true,
				OnSelectWorktree: func(_, _ string) { defer data.refresh(); opened++ },
			}).Style(style.Width(320)).Style(style.Height(220))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
		wtRow, ok := tt.Find("feat/dbl")
		if !ok {
			t.Fatal("missing feat/dbl worktree row")
		}
		return tt, projects, &opened, wtRow.X + wtRow.W/2, wtRow.Y + wtRow.H/2
	}

	t.Run("coalesced-double-click-then-hover-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Coalesced second click (press+release in same frame) triggers DoubleClicked and Clicked together.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("coalesced double-click failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Stay hovered past the double-click window; the next single click must not be swallowed.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after coalesced double-click while hovered was swallowed")
		}
	})

	t.Run("split-frame-double-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press fires DoubleClicked before release.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("split-frame double-click press failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Trailing release must be suppressed so fold state stays restored.
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("trailing release of split-frame double-click inverted fold state")
		}
		// Subsequent single click while still hovered works normally.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after split-frame double-click while hovered was swallowed")
		}
	})

	t.Run("canceled-second-press-while-hovered", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("second press failed to open and restore: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Cancel the second press while pointer remains over the row.
		tt.CancelPress()
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("canceled second press altered fold state")
		}
		// Next single click while still hovered must toggle fold state.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after canceled second press while hovered was swallowed")
		}
	})

	t.Run("drag-out-and-back-before-second-release", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press triggers DoubleClicked and restores Expanded=true.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("second press failed to open and restore: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Drag pointer outside the row while still holding primary button, then redraw.
		tt.MoveTo(ui.Point{X: wx, Y: wy + 120})
		tt.Frame()
		// Move back inside the row and release: trailing click must stay suppressed.
		tt.MoveTo(ui.Point{X: wx, Y: wy})
		tt.Frame()
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("moving pointer out and back before releasing second press inverted fold state")
		}
		// A later fresh single click while hovered still toggles disclosure.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after move-out-and-back double-click was swallowed")
		}
	})
}

func TestWorkspaceTreeAccessibleLabelCacheInvalidation(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "feat/cache", Primary: false, Expanded: false, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s1", Title: "Build", ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: session.Running},
						},
					},
				},
			},
		},
	}
	showWT := true
	hideWorkers := false
	peekEnabled := false
	peekForce := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() int {
			data.track()
			k := 0
			if showWT {
				k |= 1
			}
			if hideWorkers {
				k |= 2
			}
			return k
		}, func(k int) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Nav"),
				ShowWorktrees:    k&1 != 0,
				HideWorkerBadges: k&2 != 0,
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:     func() bool { data.track(); return peekEnabled },
					ForceActive: func() bool { data.track(); return peekForce },
				},
			}).Style(style.Width(320)).Style(style.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shell · 2 active subagents · 1 running session"); !ok {
		t.Fatal("initial collapsed worktree label mismatch")
	}

	// HideWorkerBadges invalidates worktree label.
	hideWorkers = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shell · 1 running session"); !ok {
		t.Fatal("HideWorkerBadges change did not update worktree label")
	}

	// Expanding worktree hides folded stats unless worktree spotlight is active.
	projects[0].Worktrees[0].Expanded = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shell"); !ok {
		t.Fatal("expanding worktree did not update worktree label")
	}
	peekEnabled = true
	peekForce = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shell · 1 running session"); !ok {
		t.Fatal("spotlight activation did not restore folded stats in worktree label")
	}
	peekForce = false
	hideWorkers = false

	// Locale switch invalidates both worktree and session labels.
	data.publish()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 个活跃终端"); !ok {
		t.Fatalf("locale switch did not update worktree label: %v", tt.AccessAll())
	}

	// Flattened mode + QueuePaused + Unread uses localized sessionWithUnread and sessionWithQueuePaused templates in both EN and ZH.
	tt.SetLocale("en")
	showWT = false
	projects[0].Worktrees[0].Sessions[0].Status = sidebar.SessionStatus{
		Tone:        session.Idle,
		Unread:      true,
		QueuePaused: true,
	}
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · Worktree: feat/cache · 2 active subagents · Idle, round finished or interrupted · Unread replies · Queue paused"); !ok {
		t.Fatalf("EN session label mismatch: %v", tt.AccessAll())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · Worktree：feat/cache · 2 个活跃子助手 · 空闲、本轮完成或已中断 · 有未读回复 · 队列已暂停"); !ok {
		t.Fatalf("ZH session label mismatch: %v", tt.AccessAll())
	}

	// Runtime i18n.Register override takes effect on the next frame without changing locale or remounting rows.
	showWT = true
	peekEnabled = true
	peekForce = true
	projects[0].Worktrees[0].Expanded = true
	data.publish()
	tt.SetLocale("de")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 个活跃终端 · 2 个活跃子助手"); !ok {
		t.Fatalf("precondition: fallback worktree label mismatch before i18n.Register: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · 2 个活跃子助手 · 空闲、本轮完成或已中断 · 有未读回复 · 队列已暂停"); !ok {
		t.Fatalf("precondition: fallback session label mismatch before i18n.Register: %v", tt.AccessAll())
	}
	cat, err := mygoi18n.NewCatalog(fstest.MapFS{
		"de.json": &fstest.MapFile{Data: []byte(`{
			"@@locale": "de",
			"mila.sessionShellCount": "{count} Shells aktiv",
			"mila.sessionWorkersActive": "{count} Worker aktiv",
			"mila.sessionIdle": "Bereit",
			"mila.sessionWithUnread": "{status} · Ungelesen",
			"mila.sessionWithQueuePaused": "{status} · Pausiert"
		}`)},
	}, "de")
	if err != nil {
		t.Fatal(err)
	}
	mygoi18n.Register(cat)
	t.Cleanup(func() { mygoi18n.Unregister(cat) })
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 Shells aktiv · 2 Worker aktiv"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached worktree label without locale switch: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · 2 Worker aktiv · Bereit · Ungelesen · Pausiert"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached session label without locale switch: %v", tt.AccessAll())
	}
}

func TestWorkspaceTreeOLEDSelectionAndWorktreeHierarchy(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w-main", Branch: "main", Node: "west1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-sel", Title: "Selected WWWMMM", ProviderIcon: icons.Terminal(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Idle},
						},
						{
							ID: "s-rest", Title: "Resting WWWMMM", ProviderIcon: icons.Bot(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Idle},
						},
					},
				},
				{
					ID: "w-feat", Branch: "feat/hierarchy", Node: "desk", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-feat", Title: "Feature session", ProviderIcon: icons.Sparkles(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Idle},
						},
					},
				},
			},
		},
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensFor(app.Theme)
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Workspace"),
			SelectedID:    prop.Str("s-sel"),
			ShowWorktrees: true,
		}).Style(style.Width(340)).Style(style.Height(320)).Style(style.Background(app.Theme.Background))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	selRow, okS := tt.AccessByRole(ui.RoleTreeItem, "Selected WWWMMM · Idle, round finished or interrupted")
	restRow, okR := tt.AccessByRole(ui.RoleTreeItem, "Resting WWWMMM · Idle, round finished or interrupted")
	mainWT, okM := tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	featWT, okF := tt.AccessByRole(ui.RoleTreeItem, "feat/hierarchy · desk")
	if !okS || !okR || !okM || !okF {
		t.Fatalf("missing expected rows: sel=%v rest=%v main=%v feat=%v", okS, okR, okM, okF)
	}
	if mainWT.Bounds.H != 30 || featWT.Bounds.H != 30 {
		t.Fatalf("worktree row heights = %.1f/%.1f, want 30", mainWT.Bounds.H, featWT.Bounds.H)
	}
	// Second worktree keeps a subtle top breathing gap above it beyond the 2-DIP session gap.
	if gap := featWT.Bounds.Y - (restRow.Bounds.Y + restRow.Bounds.H); gap < 5 {
		t.Fatalf("inter-worktree breathing gap = %.1f, want >= 5 DIP", gap)
	}

	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	wantSel := color.RGBA{tok.Selection.Surface.R, tok.Selection.Surface.G, tok.Selection.Surface.B, 255}
	// Selected OLED row uses charcoal fill without any stray 2px leading bar.
	if got := img.RGBAAt(int(selRow.Bounds.X+selRow.Bounds.W-60), int(selRow.Bounds.Y+selRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("OLED selected session background = %v, want %v", got, wantSel)
	}
	if got := img.RGBAAt(int(selRow.Bounds.X+23), int(selRow.Bounds.Y+selRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("OLED selected session kept a stray leading bar: got %v, want %v", got, wantSel)
	}
	if got := img.RGBAAt(int(restRow.Bounds.X+restRow.Bounds.W-60), int(restRow.Bounds.Y+restRow.Bounds.H/2)); got != black {
		t.Fatalf("OLED resting unselected session background = %v, want pure black", got)
	}

	// Hovering unselected session gives a quieter charcoal fill strictly below selection fill.
	tt.MoveTo(ui.Point{X: restRow.Bounds.X + restRow.Bounds.W/2, Y: restRow.Bounds.Y + restRow.Bounds.H/2})
	tt.Frame()
	hoverImg := tt.Image()
	restHover := hoverImg.RGBAAt(int(restRow.Bounds.X+restRow.Bounds.W-60), int(restRow.Bounds.Y+restRow.Bounds.H/2))
	if restHover == black || restHover.R >= wantSel.R {
		t.Fatalf("OLED unselected hover fill = %v must sit strictly between black and selection %v", restHover, wantSel)
	}

	// Collapsing the worktree containing the selected session renders a restrained half-step charcoal wash.
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	projects[0].Worktrees[0].Expanded = false
	data.publish()
	tt.Frame()
	collImg := tt.Image()
	collMain, okCM := tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	collFeat, okCF := tt.AccessByRole(ui.RoleTreeItem, "feat/hierarchy · desk")
	if !okCM || !okCF {
		t.Fatalf("missing collapsed worktrees: main=%v feat=%v", okCM, okCF)
	}
	mainBg := collImg.RGBAAt(int(collMain.Bounds.X+collMain.Bounds.W-60), int(collMain.Bounds.Y+collMain.Bounds.H/2))
	featBg := collImg.RGBAAt(int(collFeat.Bounds.X+collFeat.Bounds.W-60), int(collFeat.Bounds.Y+collFeat.Bounds.H/2))
	if featBg != black || mainBg == black || mainBg.R >= wantSel.R {
		t.Fatalf("OLED collapsed ancestor wash = %v (unselected %v), want strictly between black and %v", mainBg, featBg, wantSel)
	}
}

func TestWorkspaceTreeWorktreeIdentityAndTail(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{{
				ID: "p", Label: "Project", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{{
					ID: "w", Branch: "feat/nav-bar", Node: "workstation-a", ActiveShells: 1, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{{ID: "s", Title: "Session"}},
				}},
			}}
			selected := ui.NewSignal("w")
			var open, create ui.Element
			tt := testkit.New(t, func() {
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					ShowWorktrees: true, SelectedID: selected.Get,
					OnWorktreeTail: func(_ sidebar.WorkspaceProject, _ sidebar.WorkspaceWorktree, row ui.Element) {
						open = sidebar.RowAction(row, "Open", icons.AppWindow())
						create = sidebar.RowAction(row, "New", icons.MessageSquarePlus())
					},
				}).Style(style.Width(264), style.Height(160))
			}, testkit.WithSize(280, 180), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode}), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			branch, okB := tt.Find("feat/nav-bar")
			node, okN := tt.Find("workstation-a")
			shell, okS := tt.Find("1 active shell")
			if !okB || !okN || !okS {
				t.Fatalf("missing branch=%v node=%v shell=%v", okB, okN, okS)
			}
			checkBackground := func(state string) {
				img := tt.Image()
				x, y := int(node.X), int(node.Y+node.H/2)
				if inside, outside := img.RGBAAt(x-2, y), img.RGBAAt(x-6, y); inside != outside {
					t.Errorf("%s node interrupts the row background: %v vs %v", state, inside, outside)
				}
			}
			checkBackground("selected")
			selected.Set("")
			tt.MoveTo(ui.Point{X: branch.X + 1, Y: branch.Y + branch.H/2})
			tt.Frame()
			checkBackground("hovered")
			first, last := open.Bounds(), create.Bounds()
			if hovered, ok := tt.Find("feat/nav-bar"); !ok || hovered != branch {
				t.Errorf("hover moved the branch from %v to %v", branch, hovered)
			}
			if gap := first.X - (branch.X + branch.W); gap < 0 || gap > theme.SpaceTight {
				t.Errorf("branch and actions should share the available width: branch=%v actions=%v", branch, first)
			}
			if gap := last.X + last.W - (shell.X + shell.W); gap < -2 || gap > 2 {
				t.Errorf("a lone terminal badge must sit at the end of the row: badge=%v action=%v", shell, last)
			}
		})
	}
}

func TestWorkspaceTreePeekKeepsCountsClearOfActions(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p", Label: "Project", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{ID: "w", Branch: "feature", ActiveShells: 1}},
	}}
	peek := ui.NewSignal(false)
	var clicks int
	var action ui.Element
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			ShowWorktrees: true,
			WorktreePeek:  sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.True, ForceActive: peek.Get},
			OnWorktreeTail: func(_ sidebar.WorkspaceProject, _ sidebar.WorkspaceWorktree, row ui.Element) {
				action = sidebar.RowAction(row, "New", icons.Plus()).OnClick(func() { clicks++ })
			},
		}).Style(style.Width(280), style.Height(120))
	}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
	tt.Frame()
	p := action.Bounds().Center()
	tt.MoveTo(p)
	peek.Set(true)
	tt.Frame()
	tt.ClickAt(p)
	if clicks != 0 {
		t.Fatal("worktree summary overlapped a live action")
	}
	peek.Set(false)
	tt.Frame()
	tt.ClickAt(p)
	if clicks != 1 {
		t.Fatal("action did not return under a stationary pointer")
	}
}

func TestWorktreePeekKeepsFocusedActionReachable(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p", Label: "Project", Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{ID: "w", Branch: "feature", ActiveShells: 1}},
	}}
	var clicks int
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			ShowWorktrees: true,
			WorktreePeek:  sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.True},
			OnWorktreeTail: func(_ sidebar.WorkspaceProject, _ sidebar.WorkspaceWorktree, row ui.Element) {
				sidebar.RowAction(row, "New", icons.Plus()).OnClick(func() { clicks++ })
			},
		}).Style(style.Width(280), style.Height(120))
	}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("New") {
		t.Fatal("Tab did not reach the action")
	}
	tt.HoldModifiers(ui.Alt | ui.Shift)
	tt.Advance(300 * time.Millisecond)
	if !tt.Focused("New") {
		t.Fatal("worktree summary hid the focused action")
	}
	tt.HoldModifiers(0)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatal("keyboard activation failed after peeking")
	}
}

func TestWorkspaceTreeWorktreeNodeSlotAndToggle(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-multi", Label: "multi-host", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w1", Branch: "main", Node: "west1", Primary: true, ActiveShells: 1},
				{ID: "w2", Branch: "feat/nav", Node: "desk"},
				{ID: "w3", Branch: "feat/long-host", Node: "cluster-node-09"},
				{ID: "w4", Branch: "chore/no-node", Node: "", ActiveShells: 1},
			},
		},
		{
			ID: "p-single", Label: "single-host", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w5", Branch: "solo-main", Primary: true, ActiveShells: 1},
			},
		},
	}

	hideNodes := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() bool { data.track(); return hideNodes }, func(hn bool) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:             prop.Str("Workspace"),
				ShowWorktrees:     true,
				HideWorktreeNodes: hn,
			}).Style(style.Width(340)).Style(style.Height(340))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 360), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	b1, ok1 := tt.Find("main")
	b2, ok2 := tt.Find("feat/nav")
	b3, ok3 := tt.Find("feat/long-host")
	b4, ok4 := tt.Find("chore/no-node")
	bSolo, okSolo := tt.Find("solo-main")
	if !ok1 || !ok2 || !ok3 || !ok4 || !okSolo {
		t.Fatalf("missing worktree branches: %v %v %v %v %v", ok1, ok2, ok3, ok4, okSolo)
	}
	// All sibling branches in a project with node labels align on one straight vertical column,
	// regardless of whether each node is 4 chars, 5 chars, overflowing, or empty.
	for name, b := range map[string]ui.Rect{"feat/nav": b2, "feat/long-host": b3, "chore/no-node": b4} {
		if diff := b.X - b1.X; diff < -0.5 || diff > 0.5 {
			t.Fatalf("branch %s X=%.1f misaligned with main X=%.1f", name, b.X, b1.X)
		}
	}
	// A project whose worktrees supply no Node reserves zero slot width.
	if b1.X-bSolo.X < 40 {
		t.Fatalf("single-host branch X=%.1f should sit left of multi-host branch X=%.1f", bSolo.X, b1.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · desk"); !ok {
		t.Fatal("worktree accessible label missing visible node short-name")
	}

	// Enabling HideWorktreeNodes hides all node slots and aligns multi-host branches with single-host.
	hideNodes = true
	data.publish()
	tt.Frame()
	b1Hidden, ok1H := tt.Find("main")
	bSoloHidden, okSH := tt.Find("solo-main")
	if !ok1H || !okSH {
		t.Fatal("missing branches after HideWorktreeNodes")
	}
	if diff := b1Hidden.X - bSoloHidden.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("HideWorktreeNodes did not collapse slot: main X=%.1f solo X=%.1f", b1Hidden.X, bSoloHidden.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav"); !ok {
		t.Fatal("HideWorktreeNodes did not omit node short-name from accessible label")
	}
}

func TestWorkspaceTreeViewportWindowingLargeList(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 0, 160)
	for i := range 160 {
		tone := session.Idle
		if i%5 == 0 {
			tone = session.Running
		}
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:           fmt.Sprintf("sess-%03d", i),
			Title:        fmt.Sprintf("Session %03d", i),
			ProviderIcon: icons.Terminal(),
			Runtime:      session.RuntimeAgent,
			Status:       sidebar.SessionStatus{Tone: tone},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-big", Label: "large-repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "wt-1", Branch: "main", Node: "west1", Primary: true, Expanded: true, Sessions: sessions[:80]},
				{ID: "wt-2", Branch: "feat/scale", Node: "desk", Expanded: true, Sessions: sessions[80:]},
			},
		},
	}

	scroll := ui.NewScrollState()
	var ws sidebar.WorkspaceState
	selectedID := "sess-000"
	var jumpedID string

	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("LargeWorkspace"),
			SelectedID:      func() string { data.track(); return selectedID },
			ShowWorktrees:   true,
			Scroll:          scroll,
			Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True, Modifier: ui.Alt},
			OnSelectSession: func(_, _, id string) { defer data.refresh(); jumpedID = id; selectedID = id },
		}).Style(style.Width(340)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	mounted := 0
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTreeItem {
			mounted++
		}
	}
	if mounted == 0 || mounted >= 45 {
		t.Fatalf("windowed 160-session tree mounted %d RoleTreeItems, want 1..44", mounted)
	}
	if !tt.HasText("Session 000") || tt.HasText("Session 140") {
		t.Fatalf("initial viewport window wrong: has0=%v has140=%v", tt.HasText("Session 000"), tt.HasText("Session 140"))
	}

	// Scrolling down mounts middle sessions and unmounts top sessions.
	scroll.ScrollTo(0, 2600)
	data.publish()
	tt.Frame()
	if tt.HasText("Session 000") || !tt.HasText("Session 075") {
		t.Fatalf("scrolled viewport window wrong at Y=%.0f: has0=%v has75=%v", scroll.Y(), tt.HasText("Session 000"), tt.HasText("Session 075"))
	}

	// RevealID brings a deep offscreen session strictly inside the scroll viewport
	// on both the request frame and the following frame, and does not yank back
	// when the user manually scrolls away under the same RevealSeq.
	assertRowInViewport := func(t *testing.T, tt *ui.Tester, label, stage string) {
		t.Helper()
		treeNode, okTree := tt.AccessByRole(ui.RoleTree, "LargeWorkspace")
		row, okRow := tt.AccessByRole(ui.RoleTreeItem, label)
		if !okTree || !okRow {
			t.Fatalf("%s: missing tree (%v) or row %q (%v)", stage, okTree, label, okRow)
		}
		if row.Bounds.H <= 0 || row.Bounds.Y < treeNode.Bounds.Y-1 || row.Bounds.Y+row.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
			t.Fatalf("%s: row %q bounds %v outside viewport %v", stage, label, row.Bounds, treeNode.Bounds)
		}
	}
	wantLabel145 := "Session 145 · Running"
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "sess-145"})
	tt.Frame()
	assertRowInViewport(t, tt, wantLabel145, "external-scroll reveal request frame")
	tt.Frame()
	assertRowInViewport(t, tt, wantLabel145, "external-scroll reveal settled frame")

	// Manual scroll away with unchanged RevealSeq must stay where the user scrolled.
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if scroll.Y() > 1 {
		t.Fatalf("unchanged RevealSeq snapped scroll back to Y=%.1f, want 0", scroll.Y())
	}
	if !tt.HasText("Session 000") {
		t.Fatal("manual scroll back to top did not remount Session 000")
	}

	// Scroll back down to verify Alt+1 resolves the first session while offscreen.
	scroll.ScrollTo(0, 2600)
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	tt.Frame()
	if jumpedID != "sess-000" {
		t.Fatalf("Alt+1 while scrolled in windowed tree selected %q, want sess-000", jumpedID)
	}

	// Internal Scroll (Scroll: nil) and initial-frame Reveal across both compact
	// and tall viewports must land the target strictly inside the visible viewport.
	for _, viewH := range []float32{320, 1500} {
		t.Run(fmt.Sprintf("internal-scroll-h%.0f", viewH), func(t *testing.T) {
			var ws2 sidebar.WorkspaceState
			ws2.Reveal(sidebar.WorkspaceTarget{SessionID: "sess-150"})
			tt2 := testkit.New(t, func() {
				sidebar.WorkspaceTree(&ws2, projects, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("LargeWorkspace"),
					ShowWorktrees: true,
				}).Style(style.Width(340)).Style(style.Height(viewH))
			}, testkit.WithoutTheme(), testkit.WithSize(360, float32(int(viewH)+20)), testkit.WithReduceMotion(true)).Tester
			tt2.SetLocale("en")
			wantLabel150 := "Session 150 · Running"
			tt2.Frame()
			assertRowInViewport(t, tt2, wantLabel150, "internal-scroll initial reveal frame")
			tt2.Frame()
			assertRowInViewport(t, tt2, wantLabel150, "internal-scroll next frame")
		})
	}
}
