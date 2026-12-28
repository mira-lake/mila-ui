package sidebar_test

import (
	"fmt"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestSidebarNestedBranchAccessibilityLevelAndPositionInSet(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{
			ID: "root", Label: "Root", Expanded: true,
			Children: []sidebar.SidebarNode{
				{ID: "sib", Label: "Sib"},
				{
					ID: "sub", Label: "Sub", Expanded: false,
					Children: []sidebar.SidebarNode{
						{ID: "leaf", Label: "Leaf"},
					},
				},
			},
		},
	}
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{}).Style(s.Width(260), s.Height(240))
	}, testkit.WithSize(300, 280), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	sub, ok := tt.AccessByRole(ui.RoleTreeItem, "Sub")
	if !ok {
		t.Fatal("missing nested branch Sub")
	}
	sib, ok := tt.AccessByRole(ui.RoleTreeItem, "Sib")
	if !ok {
		t.Fatal("missing sibling leaf Sib")
	}
	if sub.Level != 2 || sib.Level != 2 {
		t.Fatalf("Level mismatch: sub=%d sib=%d, want 2/2", sub.Level, sib.Level)
	}
	if sub.PosInSet != 2 || sub.SetSize != 2 {
		t.Fatalf("nested branch PosInSet/SetSize = %d/%d, want 2/2", sub.PosInSet, sub.SetSize)
	}
	if sib.PosInSet != 1 || sib.SetSize != 2 {
		t.Fatalf("sibling leaf PosInSet/SetSize = %d/%d, want 1/2", sib.PosInSet, sib.SetSize)
	}

	// Expanding sub must preserve its true level and sibling set position.
	tt.ClickAt(testkit.AccessCenter(sub))
	tt.Frame()
	sub, _ = tt.AccessByRole(ui.RoleTreeItem, "Sub")
	if sub.Level != 2 || sub.PosInSet != 2 || sub.SetSize != 2 {
		t.Fatalf("after expand: level=%d pos=%d/%d, want 2, 2/2", sub.Level, sub.PosInSet, sub.SetSize)
	}
}

func TestSidebarAndActionRowTrailingGuardedControlsReceiveClicks(t *testing.T) {
	t.Run("SidebarTrailingCheckableAndCloseTag", func(t *testing.T) {
		checked := ui.NewSignal(false)
		ignore := ui.NewSignal(false)
		closed, selected := 0, 0
		var pinEl, draftEl ui.Element
		nodes := []sidebar.SidebarNode{
			{ID: "a", Label: "Row A"},
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Height(140)).IgnoreInput(ignore).Children(func() {
				sidebar.Sidebar(nil, nodes, sidebar.Options{
					OnSelect: func(string) { selected++ },
					Trailing: func(_ string, _ ui.Element) {
						pinEl = tag.CheckableTag(checked, "Pin", tag.Options{Size: tag.Micro})
						draftEl = tag.Tag("Draft", tag.Options{
							Size:       tag.Micro,
							CloseLabel: prop.Str("Remove draft"),
							OnClose:    func() { closed++ },
						})
					},
				}).Style(s.Width(320), s.Height(120))
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		if !pinEl.Valid() || !draftEl.Valid() {
			t.Fatal("missing trailing controls")
		}
		tt.ClickAt(pinEl.Bounds().Center())
		tt.Frame()
		if !checked.Peek() {
			t.Fatal("Sidebar Trailing CheckableTag click was swallowed")
		}

		// Close button sits at the trailing edge of the Micro Tag.
		db := draftEl.Bounds()
		tt.ClickAt(ui.Point{X: db.X + db.W - 10, Y: db.Y + db.H/2})
		tt.Frame()
		if closed != 1 {
			t.Fatalf("Sidebar Trailing Tag OnClose = %d, want 1", closed)
		}
		if selected != 0 {
			t.Fatalf("trailing clicks leaked into row OnSelect (%d)", selected)
		}

		// Pressing on the row label body must honor mid-press IgnoreInput and activate normally otherwise.
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Row A")
		if !ok {
			t.Fatal("missing Row A")
		}
		bodyPt := ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2}
		tt.Press(bodyPt, 0)
		ignore.Set(true)
		ui.Flush()
		tt.Release(bodyPt)
		tt.Frame()
		if selected != 0 {
			t.Fatalf("mid-press IgnoreInput allowed Sidebar row selection (%d)", selected)
		}
		ignore.Set(false)
		tt.Frame()
		tt.ClickAt(bodyPt)
		tt.Frame()
		if selected != 1 {
			t.Fatalf("normal Sidebar row body click selected = %d, want 1", selected)
		}
	})

	t.Run("ActionRowTrailingCheckableTagAndRowClick", func(t *testing.T) {
		checked := ui.NewSignal(false)
		ignore := ui.NewSignal(false)
		rowClicks := 0
		var actEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(8)).IgnoreInput(ignore).Children(func() {
				sidebar.ActionRow("Filters", icons.ListFilter(), sidebar.ActionRowOptions{
					OnClick: func() { rowClicks++ },
					Trailing: func() {
						actEl = tag.CheckableTag(checked, "Active", tag.Options{Size: tag.Micro})
					},
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		if !actEl.Valid() {
			t.Fatal("missing ActionRow trailing CheckableTag")
		}
		tt.ClickAt(actEl.Bounds().Center())
		tt.Frame()
		if !checked.Peek() || rowClicks != 0 {
			t.Fatalf("ActionRow trailing click: checked=%v rowClicks=%d, want true/0", checked.Peek(), rowClicks)
		}

		row, ok := tt.AccessByRole(ui.RoleButton, "Filters")
		if !ok {
			t.Fatal("missing ActionRow button")
		}
		bodyPt := ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2}
		tt.Press(bodyPt, 0)
		ignore.Set(true)
		ui.Flush()
		tt.Release(bodyPt)
		tt.Frame()
		if rowClicks != 0 {
			t.Fatalf("mid-press IgnoreInput allowed ActionRow click (%d)", rowClicks)
		}
		ignore.Set(false)
		tt.Frame()
		tt.ClickAt(bodyPt)
		tt.Frame()
		if rowClicks != 1 {
			t.Fatalf("ActionRow body click = %d, want 1", rowClicks)
		}
	})

	t.Run("SelectableBranchDisclosureHonorsMidPressIgnoreInput", func(t *testing.T) {
		ignore := ui.NewSignal(false)
		toggles := 0
		nodes := []sidebar.SidebarNode{
			{
				ID: "sec", Label: "Section", Selectable: true, Expanded: false,
				Children: []sidebar.SidebarNode{{ID: "c1", Label: "Child"}},
			},
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Height(140)).IgnoreInput(ignore).Children(func() {
				sidebar.Sidebar(nil, nodes, sidebar.Options{
					OnToggle: func(_ string, _ bool) { toggles++ },
				}).Style(s.Width(260), s.Height(120))
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Section")
		if !ok {
			t.Fatal("missing Section branch")
		}
		// Disclosure box sits at the trailing edge of the row.
		chevronPt := ui.Point{X: row.Bounds.X + row.Bounds.W - 18, Y: row.Bounds.Y + row.Bounds.H/2}
		tt.Press(chevronPt, 0)
		ignore.Set(true)
		ui.Flush()
		tt.Release(chevronPt)
		tt.Frame()
		if toggles != 0 {
			t.Fatalf("mid-press IgnoreInput allowed selectable branch disclosure toggle (%d)", toggles)
		}
		ignore.Set(false)
		tt.Frame()
		tt.ClickAt(chevronPt)
		tt.Frame()
		if toggles != 1 {
			t.Fatalf("normal disclosure click toggles = %d, want 1", toggles)
		}
	})
}

func TestSidebarStandardModeFixedSelectableBranchPaintsFill(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			nodes := []sidebar.SidebarNode{
				{
					ID: "overview", Label: "Overview", Fixed: true, Selectable: true,
					Children: []sidebar.SidebarNode{{ID: "sub", Label: "Sub"}},
				},
				{ID: "plain", Label: "Plain"},
			}
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(s.Width(280), s.Height(180), s.Background(tok.Surface.Canvas)).Children(func() {
					sidebar.Sidebar(nil, nodes, sidebar.Options{
						SelectedID: prop.Str("overview"),
					}).Style(s.Width(260), s.Height(160))
				})
			}, testkit.WithoutTheme(), testkit.WithSize(280, 180), testkit.WithReduceMotion(true)).Tester
			tt.Frame()

			ov, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
			if !ok {
				t.Fatal("missing Overview branch")
			}
			plain, ok := tt.AccessByRole(ui.RoleTreeItem, "Plain")
			if !ok {
				t.Fatal("missing Plain leaf")
			}
			img := tt.Image()
			// Sample near the trailing empty area of both rows.
			ovPx := img.RGBAAt(int(ov.Bounds.X+ov.Bounds.W-12), int(ov.Bounds.Y+ov.Bounds.H/2))
			plainPx := img.RGBAAt(int(plain.Bounds.X+plain.Bounds.W-12), int(plain.Bounds.Y+plain.Bounds.H/2))
			if ovPx == plainPx {
				t.Fatalf("mode=%v Fixed+Selectable selected branch painted no background fill: ov=%v plain=%v", mode, ovPx, plainPx)
			}
		})
	}
}

func TestSidebarSelectionChangeSkipsUnchangedRowRepaint(t *testing.T) {
	open := []bool{true, true}
	nodes := makeLongSidebarNodes(2, 12, open)
	selected := ui.NewSignal("item-0-0")
	paints := map[string]int{}
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			SelectedID: selected.Get,
			Trailing: func(id string, row ui.Element) {
				row.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					paints[id]++
				})
			},
		}).Style(s.Width(260), s.Height(600))
	}, testkit.WithSize(300, 640), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()
	if paints["item-0-5"] == 0 || paints["item-0-10"] == 0 {
		t.Fatalf("expected initial paints for tracked rows: item-0-5=%d item-0-10=%d", paints["item-0-5"], paints["item-0-10"])
	}

	clear(paints)
	selected.Set("item-0-1")
	tt.Frame()
	if paints["item-0-5"] != 0 || paints["item-0-10"] != 0 {
		t.Fatalf("unchanged rows repainted on selection switch: item-0-5=%d item-0-10=%d", paints["item-0-5"], paints["item-0-10"])
	}

	clear(paints)
	g1, ok := tt.AccessByRole(ui.RoleTreeItem, "Group 1")
	if !ok {
		t.Fatal("missing Group 1")
	}
	if g1.Bounds.Y < 0 || g1.Bounds.Y+g1.Bounds.H > 600 {
		t.Fatalf("Group 1 outside clickable viewport [0, 600]: %+v", g1.Bounds)
	}
	tt.ClickAt(testkit.AccessCenter(g1))
	tt.Frame()
	if open[1] {
		t.Fatalf("clicking Group 1 did not collapse it (bounds=%+v)", g1.Bounds)
	}
	if paints["item-0-5"] != 0 {
		t.Fatalf("unchanged row item-0-5 repainted on unrelated branch collapse (%d)", paints["item-0-5"])
	}
}

func TestSessionHoverCardUsesCustomStatusLabelWithVisibleMark(t *testing.T) {
	st := ui.NewSignal(sidebar.SessionStatus{
		Tone:      session.Running,
		Semantics: session.DotFull,
		Label:     "Indexing workspace",
	})
	tt := testkit.New(t, func() {
		sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
			Title:  prop.Str("Build"),
			Status: st.Get,
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleText, "Indexing workspace"); !ok {
		t.Fatalf("DotFull hover card visible summary dropped custom Status.Label; access=%+v", tt.AccessAll())
	}

	// DotMinimal with QueuePaused=true shows the mark and must keep the custom label.
	st.Set(sidebar.SessionStatus{
		Tone:        session.Idle,
		Semantics:   session.DotMinimal,
		Label:       "Complete",
		QueuePaused: true,
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleText, "Complete · Queue paused"); !ok {
		t.Fatalf("DotMinimal+QueuePaused hover card visible summary dropped custom Status.Label; access=%+v", tt.AccessAll())
	}
}

func TestSidebarNonFiniteDimensionsAndPaddingFallback(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for _, bad := range []float32{nan, inf} {
		t.Run(fmt.Sprintf("%v", bad), func(t *testing.T) {
			var archSt sidebar.ArchivedSessionsState
			t.Cleanup(archSt.Close)
			var hdrRect, ftrRect, railRect ui.Rect
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Height(400)).Children(func() {
					hdr := sidebar.Header(sidebar.HeaderOptions{Height: bad, Padding: bad})
					hdr.DrawOver(func(_ *ui.Painter, _ ui.Rect) { hdrRect = hdr.Bounds() })

					sidebar.ActionRow("Act", icons.Plus(), sidebar.ActionRowOptions{Height: bad})

					ftr := sidebar.Footer(sidebar.FooterOptions{Height: bad, Padding: bad, HideTopDivider: true})
					ftr.DrawOver(func(_ *ui.Painter, _ ui.Rect) { ftrRect = ftr.Bounds() })

					rail := sidebar.NavRail([]sidebar.NavRailItem{{ID: "a", Label: "A", Icon: icons.Home()}}, sidebar.NavRailOptions{
						Width: bad, HeaderHeight: bad, FooterHeight: bad,
						TopHeader: func() { ui.Box().Style(s.Size(12, 12)) },
						Footer:    func() { ui.Box().Style(s.Size(12, 12)) },
					}).Style(s.Height(120))
					rail.DrawOver(func(_ *ui.Painter, _ ui.Rect) { railRect = rail.Bounds() })

					sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "n1", Label: "Node"}}, sidebar.Options{
						TreeGuides:     true,
						ContentPadding: [4]float32{bad, bad, bad, bad},
					}).Style(s.Width(240), s.Height(60))

					sidebar.ArchivedSessionsView(&archSt, []sidebar.ArchivedSession{
						{ID: "s1", Title: "Old", ProjectID: "p1", ProjectLabel: "Core"},
					}, sidebar.ArchivedSessionsOptions{MaxWidth: bad}).Style(s.Width(280), s.Height(80))
				})
			}, testkit.WithSize(360, 480), testkit.WithReduceMotion(true)).Tester
			tt.Frame()
			tt.Frame()

			if hdrRect.H != 36 {
				t.Fatalf("Header height = %v, want 36", hdrRect.H)
			}
			if ftrRect.H != 36 {
				t.Fatalf("Footer height = %v, want 36", ftrRect.H)
			}
			if railRect.W != 44 {
				t.Fatalf("NavRail width = %v, want 44", railRect.W)
			}
			act, ok := tt.AccessByRole(ui.RoleButton, "Act")
			if !ok || act.Bounds.H != 32 {
				t.Fatalf("ActionRow bounds = %+v, want H=32", act.Bounds)
			}
			node, ok := tt.AccessByRole(ui.RoleTreeItem, "Node")
			if !ok || math.IsNaN(float64(node.Bounds.X)) || node.Bounds.X < 10 {
				t.Fatalf("Sidebar TreeGuides node bounds poisoned: %+v", node.Bounds)
			}

			// Hover cards must fall back to sidebar defaults (352 / 576), not hovercard defaults (320 / 340).
			var scope hovercard.Scope
			var card ui.Reader[ui.Element]
			h2 := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					row := ui.ButtonBase().Style(s.Width(180), s.Height(32)).Label("Row")
					fields := make([]sidebar.SessionHoverField, 28)
					for i := range fields {
						fields[i] = sidebar.SessionHoverField{Label: fmt.Sprintf("F%d", i), Value: "V"}
					}
					card = sidebar.SessionHoverCard(row, sidebar.SessionHoverCardOptions{
						ID: "c", Scope: &scope, Width: bad, MaxHeight: bad, OpenDelay: -1,
						Title: prop.Str("Details"), Fields: func() []sidebar.SessionHoverField { return fields },
					})
				})
			}, testkit.WithSize(900, 800), testkit.WithReduceMotion(true)).Tester
			h2.Frame()
			row, _ := h2.AccessByRole(ui.RoleButton, "Row")
			h2.MoveTo(testkit.AccessCenter(row))
			h2.Advance(50 * time.Millisecond)
			h2.Frame()
			cb := card.Peek().Bounds()
			if cb.W != 352 || cb.H != 576 {
				t.Fatalf("SessionHoverCard bounds = (%.0f, %.0f), want (352, 576)", cb.W, cb.H)
			}
		})
	}
}

func TestSidebarSingularAncestorTransformDoesNotFalseDisable(t *testing.T) {
	clicks := 0
	tt := testkit.New(t, func() {
		// SkewX=45, SkewY=45 yields a singular ancestor transform (det == 0).
		ui.Column().Style(s.Width(240), s.Height(120), s.Pose(s.Transform{SkewX: 45, SkewY: 45})).Children(func() {
			sidebar.Sidebar(nil, []sidebar.SidebarNode{
				{ID: "a", Label: "Alpha"},
			}, sidebar.Options{
				OnSelect: func(string) { clicks++ },
			}).Style(s.Width(240), s.Height(80))
		})
	}, testkit.WithSize(280, 160), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	if err := tt.Focus("Alpha"); err != nil {
		t.Fatalf("focus Alpha: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("singular ancestor transform blocked enabled Sidebar activation: clicks=%d, want 1", clicks)
	}
}

func TestNavRailPressSnapshotRejectsShiftedAnonymousTarget(t *testing.T) {
	firstClicks, secondClicks := 0, 0
	items := []sidebar.NavRailItem{
		{ID: "", Label: "First", Icon: icons.Home(), OnClick: func() { firstClicks++ }},
		{ID: "", Label: "Second", Icon: icons.Settings(), OnClick: func() { secondClicks++ }},
	}
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.NavRail(func() []sidebar.NavRailItem { data.track(); return items }, sidebar.NavRailOptions{}).Style(s.Height(200))
	}, testkit.WithSize(100, 240), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "First")
	if !ok {
		t.Fatal("missing First rail button")
	}
	pt := testkit.AccessCenter(btn)
	tt.Press(pt, 0)
	// Delete the first anonymous item mid-press; Second shifts into index 0 and reuses the same key.
	items = items[1:]
	data.publish()
	tt.Frame()
	tt.Release(pt)
	tt.Frame()

	if firstClicks != 0 || secondClicks != 0 {
		t.Fatalf("stale press after anonymous item shift fired: first=%d second=%d, want 0/0", firstClicks, secondClicks)
	}
	// A fresh click now activates Second cleanly.
	tt.ClickAt(pt)
	tt.Frame()
	if secondClicks != 1 {
		t.Fatalf("fresh click on shifted item = %d, want 1", secondClicks)
	}
}

func TestSidebarEmptySelectedIDDoesNotSelectEmptyIDLeaf(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "", Label: "Unnamed"},
		{ID: "home", Label: "Home"},
	}
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{}).Style(s.Width(240), s.Height(140))
	}, testkit.WithSize(280, 180), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Unnamed")
	if !ok {
		t.Fatal("missing Unnamed row")
	}
	if row.Selected || row.Checked {
		t.Fatalf("empty-ID leaf selected when SelectedID is unset: %+v", row)
	}
}

func TestMenuHelpersSafeOutsideWindow(t *testing.T) {
	checkNoPanic := func(name string, fn func()) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s panicked outside window: %v", name, r)
				}
			}()
			fn()
		})
	}
	checkNoPanic("CommandLabel", func() {
		if got := sidebar.SessionActionRename.CommandLabel(); got == "" {
			t.Fatal("CommandLabel returned empty outside a window")
		}
	})
	checkNoPanic("SessionMenuItems", func() {
		if items := sidebar.SessionMenuItems(sidebar.SessionMenuOptions{ObjectID: "s1"}); len(items) == 0 {
			t.Fatal("SessionMenuItems returned empty outside a window")
		}
	})
	checkNoPanic("WorktreeMenuHeaderDetail", func() {
		if detail := sidebar.WorktreeMenuHeaderDetail(sidebar.WorktreeMenuOptions{ObjectID: "w1", BaseBranch: prop.Str("main")}); detail == "" {
			t.Fatal("WorktreeMenuHeaderDetail returned empty outside a window")
		}
	})
	checkNoPanic("WorktreeMenuItems", func() {
		if items := sidebar.WorktreeMenuItems(sidebar.WorktreeMenuOptions{ObjectID: "w1"}); len(items) == 0 {
			t.Fatal("WorktreeMenuItems returned empty outside a window")
		}
	})
}

func TestWorkspaceAttentionAndUnreadIgnoreDirectSessionsOnGitProjects(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-git", Label: "Repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "main", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s1", Title: "Clean", Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
			},
			// Direct sessions on a Git project (len(Worktrees) > 0) are never rendered by FilterProjects/WorkspaceTree.
			Sessions: []sidebar.WorkspaceSession{
				{ID: "ignored", Title: "Ignored", Status: sidebar.SessionStatus{Tone: session.Error, Unread: true}},
			},
		},
	}
	if got := sidebar.AttentionCount(projects); got != 0 {
		t.Fatalf("AttentionCount = %d, want 0", got)
	}
	if sidebar.HasUnreadSessions(projects) {
		t.Fatal("HasUnreadSessions = true, want false")
	}
}

func TestWorkspaceDragBlocksArrowKeysAndJumpShortcuts(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "Project A", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "Session 1"},
				{ID: "s2", Title: "Session 2"},
			},
		},
		{
			ID: "p2", Label: "Project B", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s3", Title: "Session 3"},
			},
		},
	}
	selected, toggled := 0, 0
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Jump:             sidebar.WorkspaceJumpOptions{Enabled: prop.True},
			OnSelectSession:  func(_, _, _ string) { selected++ },
			OnProjectToggle:  func(string, bool) { toggled++ },
			OnReorderProject: func(string, int) {},
		}).Style(s.Width(300), s.Height(240))
	}, testkit.WithSize(340, 280), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	p1, ok := tt.AccessByRole(ui.RoleTreeItem, "Project A")
	if !ok {
		t.Fatal("missing Project A")
	}
	start := testkit.AccessCenter(p1)
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X, Y: start.Y + 14})
	tt.Frame()

	// While dragging, Left/Down must not collapse Project A or move focus away.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if toggled != 0 || !projects[0].Expanded {
		t.Fatalf("Left arrow during drag collapsed project: toggled=%d expanded=%v", toggled, projects[0].Expanded)
	}

	// Alt+1 jump shortcut must be blocked while dragging, and holding Alt must not show jump keycaps.
	tt.Key(ui.Alt, ui.Key1)
	tt.HoldModifiers(ui.Alt)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if selected != 0 {
		t.Fatalf("Alt+1 during drag fired OnSelectSession (%d)", selected)
	}
	if tt.HasExactText("1") {
		t.Fatal("Alt hold during drag engaged jump keycap spotlight")
	}
	tt.HoldModifiers(0)
	tt.Release(ui.Point{X: start.X, Y: start.Y + 14})
	tt.Frame()
}

func TestNavRailDefaultLandmarkLabelFollowsLocale(t *testing.T) {
	tt := testkit.New(t, func() {
		sidebar.NavRail([]sidebar.NavRailItem{
			{ID: "home", Label: "Home", Icon: icons.Home()},
		}, sidebar.NavRailOptions{}).Style(s.Height(200))
	}, testkit.WithSize(100, 240), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	enRail, ok := tt.AccessByRole(ui.RoleNavigation, "")
	if !ok || enRail.Name == "" {
		t.Fatalf("missing default NavRail landmark in en: %+v", enRail)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	zhRail, ok := tt.AccessByRole(ui.RoleNavigation, "")
	if !ok || zhRail.Name == "" || zhRail.Name == enRail.Name {
		t.Fatalf("NavRail default landmark label did not localize on zh-Hans: en=%q zh=%q", enRail.Name, zhRail.Name)
	}
}

func TestSidebarTreeGuidesNestedFirstHeadingKeepsDivider(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{
			ID: "root", Label: "Root", Expanded: true,
			Children: []sidebar.SidebarNode{
				{ID: "h1", Label: "Subheading", Heading: true},
				{ID: "leaf", Label: "Leaf"},
			},
		},
	}
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			TreeGuides: true,
		}).Style(s.Width(260), s.Height(200))
	}, testkit.WithSize(300, 240), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	root, ok := tt.AccessByRole(ui.RoleTreeItem, "Root")
	if !ok {
		t.Fatal("missing Root")
	}
	sub, ok := tt.Find("Subheading")
	if !ok {
		t.Fatal("missing Subheading")
	}
	// With a preceding row and a divider rendered before Subheading, the vertical gap
	// between Root bottom and Subheading top includes the 18-DIP divider top margin + 1-DIP hairline + 8-DIP bottom margin (> 24 DIP).
	// Without the divider, Subheading starts directly after 18-DIP top margin (<= 20 DIP).
	gap := sub.Y - (root.Bounds.Y + root.Bounds.H)
	if gap < 24 {
		t.Fatalf("nested first Heading under TreeGuides lost its divider (gap=%.1f DIP, want >= 24)", gap)
	}
}

func TestWorkspaceSameFrameScrollOverwriteKeepsViewportPopulated(t *testing.T) {
	t.Run("ExternalScrollToZero", func(t *testing.T) {
		projects := makeScaleWorkspace(200)
		scroll := ui.NewScrollState()
		var st sidebar.WorkspaceState
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(&st, projects, sidebar.WorkspaceTreeOptions{
				ShowWorktrees: true,
				Scroll:        scroll,
			}).Style(s.Width(320), s.Height(300))
		}, testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Reveal last session, flush subscriptions, then overwrite scroll target back to 0 in the same frame.
		st.Reveal(sidebar.WorkspaceTarget{SessionID: "s199"})
		ui.Flush()
		scroll.ScrollTo(0, 0)
		tt.Frame()
		tt.Frame()

		if scroll.Y() != 0 {
			t.Fatalf("scroll.Y() = %g, want 0", scroll.Y())
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Project"); !ok {
			t.Fatalf("viewport left blank at Y=0 after same-frame ScrollTo(0, 0) overwrite; texts=%v", tt.Texts())
		}
	})

	t.Run("SecondRevealFirstRow", func(t *testing.T) {
		projects := makeScaleWorkspace(200)
		scroll := ui.NewScrollState()
		var st sidebar.WorkspaceState
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(&st, projects, sidebar.WorkspaceTreeOptions{
				ShowWorktrees: true,
				Scroll:        scroll,
			}).Style(s.Width(320), s.Height(300))
		}, testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		st.Reveal(sidebar.WorkspaceTarget{SessionID: "s199"})
		ui.Flush()
		st.Reveal(sidebar.WorkspaceTarget{ProjectID: "p0"})
		ui.Flush()
		tt.Frame()
		tt.Frame()

		if scroll.Y() != theme.SpaceTight {
			t.Fatalf("second same-frame Reveal to top row did not override pending bottom scroll: Y=%g, want %g", scroll.Y(), float32(theme.SpaceTight))
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Project"); !ok {
			t.Fatalf("Project missing after second Reveal to top row; texts=%v", tt.Texts())
		}
	})
}

func TestWorkspaceDirectActivateWorksAfterDragAndRightClick(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "Project A", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
				{ID: "s2", Title: "Beta", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
			},
		},
		{ID: "p2", Label: "Project B", Expanded: true},
	}
	selected := 0
	toggled := 0
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			OnSelectSession:  func(_, _, _ string) { selected++ },
			OnProjectToggle:  func(string, bool) { toggled++ },
			OnReorderSession: func(_, _, _ string, _ int) {},
			OnReorderProject: func(string, int) {},
		}).Style(s.Width(280), s.Height(220))
	}, testkit.WithSize(320, 260), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// 1. Hold Space on Alpha (so KeyRelease later calls e.activate -> OnClick directly,
	// matching AccessPress without passing through OnPointer/OnKey again), drag Alpha
	// past threshold and drop it, then release Space.
	alpha, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha · Idle")
	if !ok {
		t.Fatalf("missing Alpha; all=%+v", tt.AccessAll())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Alpha · Idle") {
		t.Fatal("failed to focus Alpha")
	}
	tt.KeyPress(0, ui.KeySpace)
	start := testkit.AccessCenter(alpha)
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X, Y: start.Y + 36})
	tt.Release(ui.Point{X: start.X, Y: start.Y + 36})
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if selected != 0 {
		t.Fatalf("drag unexpectedly fired OnSelectSession (%d)", selected)
	}
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if selected != 1 {
		t.Fatalf("direct activation after drag was swallowed: selected=%d, want 1", selected)
	}

	// 2. Right-click must not leave r.cancelled poisoned for direct activation.
	tt.KeyPress(0, ui.KeySpace)
	tt.RightClickAt(start)
	tt.Frame()
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if selected != 2 {
		t.Fatalf("direct activation after right-click was swallowed: selected=%d, want 2", selected)
	}

	// 3. Project row dragged then directly activated toggles expansion.
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("Project A") {
		t.Fatal("failed to focus Project A")
	}
	proj, _ := tt.AccessByRole(ui.RoleTreeItem, "Project A")
	pStart := testkit.AccessCenter(proj)
	tt.KeyPress(0, ui.KeySpace)
	tt.Press(pStart, 0)
	tt.MoveTo(ui.Point{X: pStart.X, Y: pStart.Y + 60})
	tt.Release(ui.Point{X: pStart.X, Y: pStart.Y + 60})
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if toggled != 1 {
		t.Fatalf("direct activation on project row after drag was swallowed: toggled=%d, want 1", toggled)
	}
}

func TestWorkspaceCancelMarkerSurvivesDirectActivateWhilePointerHeld(t *testing.T) {
	setup := func(t *testing.T) (*ui.Tester, *ui.Signal[bool], *int, ui.Point) {
		t.Helper()
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "Project A", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "s1", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
					{ID: "s2", Title: "Beta", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
				},
			},
		}
		disableReorder := ui.NewSignal(false)
		selected := 0
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				DisableReorder:   disableReorder.Get,
				OnSelectSession:  func(_, _, _ string) { selected++ },
				OnReorderSession: func(_, _, _ string, _ int) {},
			}).Style(s.Width(280), s.Height(220))
		}, testkit.WithSize(320, 260), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		alpha, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha · Idle")
		if !ok {
			t.Fatalf("missing Alpha; all=%+v", tt.AccessAll())
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
		if !tt.Focused("Alpha · Idle") {
			t.Fatal("failed to focus Alpha")
		}
		// Hold Space, lift a drag while staying inside Alpha's row bounds, then
		// cancel the drag via DisableReorder while the primary pointer is still down.
		tt.KeyPress(0, ui.KeySpace)
		pressPt := ui.Point{X: alpha.Bounds.X + alpha.Bounds.W/2, Y: alpha.Bounds.Y + 6}
		dragPt := ui.Point{X: pressPt.X, Y: pressPt.Y + 10}
		tt.Press(pressPt, 0)
		tt.MoveTo(dragPt)
		tt.Frame()
		disableReorder.Set(true)
		tt.Frame()
		return tt, disableReorder, &selected, dragPt
	}

	t.Run("SpaceThenPointerRelease", func(t *testing.T) {
		tt, _, selected, dragPt := setup(t)
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if *selected != 0 {
			t.Fatalf("Space release while cancelled pointer is held fired OnSelectSession (%d)", *selected)
		}
		tt.Release(dragPt)
		tt.Frame()
		if *selected != 0 {
			t.Fatalf("in-place pointer release after cancelled drag fired OnSelectSession (%d)", *selected)
		}
		// A subsequent normal click must work cleanly.
		tt.ClickAt(dragPt)
		tt.Frame()
		if *selected != 1 {
			t.Fatalf("subsequent click after cancelled drag = %d, want 1", *selected)
		}
	})

	t.Run("PointerThenSpaceRelease", func(t *testing.T) {
		tt, _, selected, dragPt := setup(t)
		tt.Release(dragPt)
		tt.Frame()
		if *selected != 0 {
			t.Fatalf("in-place pointer release after cancelled drag fired OnSelectSession (%d)", *selected)
		}
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if *selected != 1 {
			t.Fatalf("Space release after pointer release did not activate: selected=%d, want 1", *selected)
		}
	})
}

func TestWorkspaceVirtualCacheReleasesOldSourceOnSmallTree(t *testing.T) {
	for _, tc := range []struct {
		name string
		next func() []sidebar.WorkspaceProject
	}{
		{
			name: "small",
			next: func() []sidebar.WorkspaceProject {
				return []sidebar.WorkspaceProject{
					{
						ID: "small-p", Label: "Small", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{{ID: "small-s", Title: "One"}},
					},
				}
			},
		},
		{
			name: "empty",
			next: func() []sidebar.WorkspaceProject { return nil },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var projects []sidebar.WorkspaceProject
			var data hostChanges
			initLarge := func() weak.Pointer[sidebar.WorkspaceSession] {
				large := makeScaleWorkspace(200)
				projects = large
				return weak.Make(&large[0].Worktrees[0].Sessions[199])
			}
			oldRef := initLarge()
			tt := testkit.New(t, func() {
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					data.track()
					return projects
				}, sidebar.WorkspaceTreeOptions{
					ShowWorktrees: true,
				}).Style(s.Width(320), s.Height(300))
			}, testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			projects = tc.next()
			data.publish()
			tt.Frame()
			tt.Frame()

			for range 8 {
				runtime.GC()
				if oldRef.Value() == nil {
					break
				}
			}
			if oldRef.Value() != nil {
				t.Fatalf("switching from virtual tree to %s tree retained old source in cache", tc.name)
			}
		})
	}
}

func TestWorkspacePendingRevealSurvivesSourceRefreshAtZeroViewport(t *testing.T) {
	projects := makeScaleWorkspace(40)
	hidden := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	var st sidebar.WorkspaceState
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Style(s.Width(300), s.Height(200)).Children(func() {
			sidebar.WorkspaceTree(&st, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{
				ShowWorktrees: true,
				Scroll:        scroll,
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, testkit.WithSize(340, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// Target session around ~450 DIP (inside 600-DIP fallback, outside 200-DIP real viewport).
	st.Reveal(sidebar.WorkspaceTarget{SessionID: "s12"})
	tt.Frame()
	if scroll.Y() != 0 {
		t.Fatalf("expected 0 scroll under 600-DIP fallback, got %g", scroll.Y())
	}

	// Refresh source while viewport height is still 0.
	projects[0].Label = "Project Updated"
	data.publish()
	tt.Frame()

	// Real 200-DIP viewport height commits.
	hidden.Set(false)
	tt.Frame()
	tt.Frame()

	if scroll.Y() <= 0 {
		t.Fatalf("deferred reveal was dropped across source refresh at zero viewport: scroll.Y()=%g, want > 0", scroll.Y())
	}
}

func TestWorkspaceReduceMotionPolicySnapsInFlightRowOffsets(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "Project", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "One", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
				{ID: "s2", Title: "Two", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
				{ID: "s3", Title: "Three", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
			},
		},
	}
	policy := ui.NewSignal(motion.Policy{ReduceMotion: false})
	tt := testkit.New(t, func() {
		motion.Adopt(policy)
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			OnReorderSession: func(_, _, _ string, _ int) {},
		}).Style(s.Width(280), s.Height(220))
	}, testkit.WithSize(320, 260), testkit.WithReduceMotion(false)).Tester
	tt.SetLocale("en")
	tt.Frame()

	one, ok := tt.AccessByRole(ui.RoleTreeItem, "One · Idle")
	if !ok {
		t.Fatal("missing One")
	}
	twoBefore, ok := tt.AccessByRole(ui.RoleTreeItem, "Two · Idle")
	if !ok {
		t.Fatal("missing Two")
	}
	start := testkit.AccessCenter(one)
	tt.Press(start, 0)
	// Drag One past Two so Two begins springing upward toward One's slot.
	tt.MoveTo(ui.Point{X: start.X, Y: start.Y + 40})
	tt.Advance(32 * time.Millisecond)

	twoMid, _ := tt.AccessByRole(ui.RoleTreeItem, "Two · Idle")
	if twoMid.Bounds.Y >= twoBefore.Bounds.Y || twoMid.Bounds.Y <= one.Bounds.Y+1 {
		t.Fatalf("expected Two to be mid-spring between %.1f and %.1f, got %.1f", one.Bounds.Y, twoBefore.Bounds.Y, twoMid.Bounds.Y)
	}

	// Enable window ReduceMotion policy mid-spring; Two must immediately snap to its target without continuing to animate.
	policy.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	twoSnap, _ := tt.AccessByRole(ui.RoleTreeItem, "Two · Idle")
	tt.Advance(200 * time.Millisecond)
	twoLater, _ := tt.AccessByRole(ui.RoleTreeItem, "Two · Idle")
	if math.Abs(float64(twoSnap.Bounds.Y-twoLater.Bounds.Y)) > 0.5 {
		t.Fatalf("in-flight row offset kept animating after ReduceMotion policy enabled: snap=%.1f later=%.1f", twoSnap.Bounds.Y, twoLater.Bounds.Y)
	}
	tt.Release(ui.Point{X: start.X, Y: start.Y + 40})
	tt.Frame()
}

func TestWorktreeHoverCardDirtyDefaultSummary(t *testing.T) {
	clean := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
			Branch:      prop.Str("feat/test"),
			SyncSummary: prop.Str("Up to date"),
			Clean:       clean.Get,
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasExactText("Working tree") || !tt.HasExactText("Working tree clean") {
		t.Fatalf("clean default summary missing: %v", tt.Texts())
	}

	clean.Set(false)
	tt.Frame()
	if !tt.HasExactText("Working tree") {
		t.Fatalf("dirty default working-tree row vanished when ChangeSummary is empty: %v", tt.Texts())
	}
}

func TestWorkspaceDisableReorderRepaintsDropGlow(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "Project", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "One", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
				{ID: "s2", Title: "Two", Status: sidebar.SessionStatus{Tone: session.Idle, Label: "Idle"}},
			},
		},
	}
	disableReorder := ui.NewSignal(false)
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{
			DisableReorder: disableReorder.Get,
			OnReorderSession: func(_, _, id string, to int) {
				ss := projects[0].Sessions
				if id == "s1" && to == 1 {
					ss[0], ss[1] = ss[1], ss[0]
					data.refresh()
				}
			},
		}).Style(s.Width(280), s.Height(180))
	}, testkit.WithSize(320, 220), testkit.WithReduceMotion(false)).Tester
	tt.SetLocale("en")
	tt.Frame()

	one, ok := tt.AccessByRole(ui.RoleTreeItem, "One · Idle")
	if !ok {
		t.Fatal("missing One")
	}
	two, ok := tt.AccessByRole(ui.RoleTreeItem, "Two · Idle")
	if !ok {
		t.Fatal("missing Two")
	}
	start := testkit.AccessCenter(one)
	// Release at the exact target landing center so residual settle offset is ~0
	// while the 150ms drop-glow border is visibly active.
	dropPt := testkit.AccessCenter(two)
	tt.Press(start, 0)
	tt.MoveTo(dropPt)
	tt.Release(dropPt)
	tt.MoveTo(ui.Point{X: 310, Y: 210})
	// Advance two frames (~32ms < 150ms DropGlowHold) so commitDrag + finishDrag complete and glow paints.
	tt.Frame()
	tt.Frame()

	oneAfter, ok := tt.AccessByRole(ui.RoleTreeItem, "One · Idle")
	if !ok {
		t.Fatal("missing One after reorder")
	}
	// Capture pixels along the top edge of One while drop glow is active.
	glowShot := cloneRectPixels(tt.Image(), oneAfter.Bounds)

	// Disabling reorder cancels the drop glow and must repaint the row immediately.
	disableReorder.Set(true)
	tt.Frame()
	afterDisableShot := cloneRectPixels(tt.Image(), oneAfter.Bounds)

	// Wait past glow expiration and force a clean repaint via hover/unhover to observe true non-glow pixels.
	tt.Advance(300 * time.Millisecond)
	tt.MoveTo(testkit.AccessCenter(oneAfter))
	tt.MoveTo(ui.Point{X: 310, Y: 210})
	tt.Frame()
	settledShot := cloneRectPixels(tt.Image(), oneAfter.Bounds)

	if maxChannelDiff(glowShot, settledShot) < 12 {
		t.Fatalf("test did not observe drop glow border (max channel diff=%d)", maxChannelDiff(glowShot, settledShot))
	}
	if diff := maxChannelDiff(afterDisableShot, settledShot); diff != 0 {
		t.Fatalf("DisableReorder left stale drop-glow border pixels (max channel diff=%d)", diff)
	}
}
