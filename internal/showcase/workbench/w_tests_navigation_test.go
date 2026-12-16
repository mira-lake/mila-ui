package workbench_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchQuotaCardsShowLocalizedResetTimes(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()
	tt := workbench.NewWorkbenchTester(t, func() {
		wb.View(workbench.Host{})
	}, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, tc := range []struct{ locale, pool, shortReset, weeklyReset string }{
		{"zh-Hans", "Codex", "3h 后重置", "周日重置"},
		{"zh-Hans", "Claude", "1.5h 后重置", "周三重置"},
		{"zh-Hans", "Gemini", "4h 后重置", "周一重置"},
		{"en", "Codex", "Resets in 3h", "Resets Sun"},
		{"en", "Claude", "Resets in 1.5h", "Resets Wed"},
		{"en", "Gemini", "Resets in 4h", "Resets Mon"},
	} {
		tt.SetLocale(tc.locale)
		if err := tt.Click(tc.pool); err != nil {
			t.Fatal(err)
		}
		for _, note := range []string{tc.shortReset, tc.weeklyReset} {
			if bounds, ok := tt.Find(note); !ok || bounds.Empty() {
				t.Errorf("%s %s card missing visible reset time %q", tc.locale, tc.pool, note)
			}
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestWorkbenchAttentionBellUsesNumericCountWithoutInboxPopover(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		wb.View(workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	bell, ok := tt.AccessByRole(ui.RoleButton, "待关注")
	if !ok {
		t.Fatal("missing attention BellButton in navigation header")
	}
	if bell.Bounds.W != theme.ControlHeightSmall || bell.Bounds.H != theme.ControlHeightSmall {
		t.Fatalf("attention bell bounds = %.0fx%.0f, want 28x28", bell.Bounds.W, bell.Bounds.H)
	}
	if bell.Checked {
		t.Fatal("attention bell should start unselected")
	}

	// Clicking toggles attention-only filter cleanly without mounting an inbox popover.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("click attention bell: %v", err)
	}
	tt.Frame()
	bell, ok = tt.AccessByRole(ui.RoleButton, "待关注")
	if !ok || !bell.Checked {
		t.Fatalf("attention bell should report active Checked state after click, got %+v", bell)
	}
	if _, popup := tt.AccessByRole(ui.RolePopup, "通知"); popup {
		t.Fatal("workbench attention bell must not mount a notification inbox popover")
	}
}

func TestWorkbenchArchivedEntryOpensViewAndRestoresToSidebar(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	archBtn, ok := tt.AccessByRole(ui.RoleButton, "已归档")
	if !ok {
		t.Fatal("missing bottom Archived entry in navigation sidebar")
	}
	if archBtn.Checked {
		t.Fatal("Archived entry should start inactive")
	}

	// Open archived sessions tree table view as a clean full-pane surface with NO stale session tab bar above it.
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("click Archived row: %v", err)
	}
	tt.Frame()
	if !tt.HasText("命令面板焦点回退排查") {
		t.Fatal("archived view did not render seeded archived session")
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 0 {
		t.Fatalf("full-pane Archived view must not mount a stale session tab bar above it, got tabLists=%v", tabLists)
	}

	// Restoring the newest archived session via UndoButton moves it right back into the workspace tree.
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("click restore in archived view: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	tt.Frame()

	// Closing archived view returns cleanly to the workspace tab bar while the restored session stays visible in the sidebar.
	if err := tt.Click("关闭已归档"); err != nil {
		t.Fatalf("click close archived view: %v", err)
	}
	tt.Frame()
	if !tt.HasText("命令面板焦点回退排查") {
		t.Fatal("restored archived session did not appear in workspace tree")
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 1 || tabLists[0] != "Workspace 标签页" {
		t.Fatalf("closing full-pane Archived view did not restore workspace tab bar, got tabLists=%v", tabLists)
	}

	// Opening New Session then clicking Archived closes New Session and renders clean full-pane Archived view.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session before switching to archived: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); !ok {
		t.Fatal("expected New Session composer mounted")
	}
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("switch from New Session to Archived: %v", err)
	}
	tt.Frame()
	if _, stillNew := tt.Find("新会话输入框"); stillNew {
		t.Fatal("opening Archived did not close New Session")
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 0 {
		t.Fatalf("full-pane Archived view mounted unexpected tab list: %v", tabLists)
	}
}

func TestWorkbenchSessionArchiveUndoSurvivesClickingOtherSession(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900)
	tt.SetLocale("zh-Hans")

	row, ok := tt.Find("纯黑主题对比度复核")
	if !ok {
		t.Fatal("missing target session row")
	}
	tt.MoveTo(ui.Point{X: row.X + 40, Y: row.Y + row.H/2})
	tt.Frame()
	if err := tt.Click("归档 · 纯黑主题对比度复核"); err != nil {
		t.Fatalf("click archive UndoButton: %v", err)
	}
	tt.Frame()

	// Clicking another session mid-countdown must not unmount or cancel the active undo reservoir.
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("click another session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("撤销 · 纯黑主题对比度复核"); !ok {
		t.Fatal("archive UndoButton was canceled when clicking another session")
	}

	// Let the 2.5s window + 600ms success feedback complete and prune into the archived view.
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.HasText("纯黑主题对比度复核") {
		t.Fatal("archived session did not leave navigation sidebar after UndoButton settled")
	}
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("open archived view: %v", err)
	}
	tt.Frame()
	if !tt.HasText("纯黑主题对比度复核") {
		t.Fatal("archived session did not appear in ArchivedSessionsView")
	}
}

func TestWorkbenchPlatformChromeStyles(t *testing.T) {
	t.Run("ChromeWindows centers rail toggle and wires caption controls", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		exited := 0
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			wb.View(workbench.Host{
				Chrome: workbench.ChromeWindows,
				OnExit: func() { exited++ },
			})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
		if !ok || navDiv.Bounds.Y != 34 {
			t.Fatalf("ChromeWindows divider Y = %v, want 34", navDiv.Bounds.Y)
		}
		toggle, ok := tt.AccessByRole(ui.RoleButton, "收起侧边栏")
		if !ok {
			t.Fatal("missing sidebar toggle")
		}
		if math.Abs(float64(toggle.Bounds.X+toggle.Bounds.W/2-22)) > 1.5 {
			t.Fatalf("ChromeWindows toggle center X = %.1f, want ~22", toggle.Bounds.X+toggle.Bounds.W/2)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "返回展厅"); ok {
			t.Fatal("ChromeWindows must not render 返回展厅 button")
		}
		if err := tt.Click("MilaCode"); err != nil {
			t.Fatalf("click MilaCode brand logo in ChromeWindows: %v", err)
		}
		tt.Frame()
		if exited != 1 {
			t.Fatalf("MilaCode OnExit = %d, want 1", exited)
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("click Windows Close: %v", err)
		}
		tt.Frame()
		if exited != 2 {
			t.Fatalf("OnExit after Close = %d, want 2", exited)
		}
	})

	for _, inset := range []float32{0, 76} {
		name := "ChromeMac zero inset"
		if inset > 0 {
			name = "ChromeMac positive inset"
		}
		t.Run(name, func(t *testing.T) {
			wb := workbench.New()
			defer wb.Close()
			exited := 0
			tt := workbench.NewWorkbenchTester(t, func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceDark))
				wb.View(workbench.Host{
					Chrome: workbench.ChromeMac,
					OnExit: func() { exited++ },
				})
			}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("zh-Hans")
			if inset > 0 {
				tt.SetTitleBar(ui.TitleBar{Height: 34, Left: inset})
			}
			tt.Frame()

			navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
			if !ok || navDiv.Bounds.Y != 34 {
				t.Fatalf("ChromeMac divider Y = %v, want 34", navDiv.Bounds.Y)
			}
			for _, winBtn := range []string{"最小化", "最大化", "关闭"} {
				if _, found := tt.AccessByRole(ui.RoleButton, winBtn); found {
					t.Fatalf("ChromeMac must not render Windows button %q", winBtn)
				}
			}
			toggle, ok := tt.AccessByRole(ui.RoleButton, "收起侧边栏")
			if !ok {
				t.Fatal("ChromeMac missing sidebar toggle")
			}
			if inset > 0 && toggle.Bounds.X < inset {
				t.Fatalf("ChromeMac sidebar toggle X=%.1f overlapped traffic-light inset %.1f", toggle.Bounds.X, inset)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "返回展厅"); ok {
				t.Fatal("ChromeMac must not render 返回展厅 in TitleBar")
			}
			if err := tt.Click("MilaCode"); err != nil {
				t.Fatalf("ChromeMac click MilaCode brand button: %v", err)
			}
			tt.Frame()
			if exited != 1 {
				t.Fatalf("ChromeMac OnExit = %d, want 1", exited)
			}
		})
	}

	t.Run("ChromeWeb omits TitleBar, places toggle in navigation rail and uses MilaCode brand exit", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		exited := 0
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			wb.View(workbench.Host{
				Chrome: workbench.ChromeWeb,
				OnExit: func() { exited++ },
			})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		navDiv, okNav := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
		toolDiv, okTool := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !okNav || !okTool || navDiv.Bounds.Y != 0 || navDiv.Bounds.H != 900 || toolDiv.Bounds.Y != 0 || toolDiv.Bounds.H != 900 {
			t.Fatalf("ChromeWeb dividers must start at Y=0 full height: nav=%+v tool=%+v", navDiv, toolDiv)
		}
		for _, winBtn := range []string{"最小化", "最大化", "关闭", "返回展厅"} {
			if _, found := tt.AccessByRole(ui.RoleButton, winBtn); found {
				t.Fatalf("ChromeWeb must not render button %q", winBtn)
			}
		}
		toggle, okT := tt.AccessByRole(ui.RoleButton, "收起侧边栏")
		home, okH := tt.AccessByRole(ui.RoleButton, "主页")
		if !okT || !okH || toggle.Bounds.X+toggle.Bounds.W > 44 || toggle.Bounds.Y >= home.Bounds.Y {
			t.Fatalf("ChromeWeb toggle must sit at top of rail above 主页: toggle=%+v home=%+v", toggle, home)
		}
		brandBtn, okB := tt.AccessByRole(ui.RoleButton, "MilaCode")
		if !okB || brandBtn.Bounds.Y >= 36 || brandBtn.Bounds.X < 44 {
			t.Fatalf("ChromeWeb MilaCode must sit inside 36-DIP sidebar top row: ok=%v bounds=%+v", okB, brandBtn.Bounds)
		}
		if err := tt.Click("MilaCode"); err != nil {
			t.Fatalf("ChromeWeb click MilaCode: %v", err)
		}
		tt.Frame()
		if exited != 1 {
			t.Fatalf("ChromeWeb OnExit = %d, want 1", exited)
		}
		// Collapsing sidebar hides MilaCode cleanly with NO fallback return button.
		if err := tt.Click("收起侧边栏"); err != nil {
			t.Fatalf("collapse sidebar: %v", err)
		}
		tt.Frame()
		for _, label := range []string{"MilaCode", "返回展厅", "Back to gallery"} {
			if _, found := tt.AccessByRole(ui.RoleButton, label); found {
				t.Fatalf("unexpected fallback exit button %q when sidebar is collapsed", label)
			}
		}
	})

	t.Run("MilaCode button is a safe no-op when Host.OnExit is nil", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			wb.View(workbench.Host{Chrome: workbench.ChromeWeb})
		}, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("MilaCode"); err != nil {
			t.Fatalf("click MilaCode with nil OnExit: %v", err)
		}
		tt.Frame()
	})
}

func TestWorkbenchPublicComponentsScrollRailAndDragReorder(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceBlack))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// The outline sits at the top left and the floating companion leaves space to scroll.
	canvas, ok := tt.AccessByRole(ui.RoleRegion, "Session canvas")
	if !ok {
		t.Fatalf("missing Session canvas region; texts=%v", tt.Texts())
	}
	b2Lane, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("missing docked Companion panel")
	}
	if b2Lane.Bounds.H >= canvas.Bounds.H-100 {
		t.Fatalf("expected floating docked companion height %.1f strictly shorter than canvas height %.1f so empty space passes wheel through",
			b2Lane.Bounds.H, canvas.Bounds.H)
	}
	navRail, ok := tt.AccessByRole(ui.RoleNavigation, "Conversation outline")
	if !ok {
		t.Fatalf("missing top-left conversation outline rail; navs=%v", collectAccessRoles(tt.AccessAll(), ui.RoleNavigation))
	}
	if navRail.Bounds.X-canvas.Bounds.X > 32 || navRail.Bounds.Y-canvas.Bounds.Y > 32 {
		t.Fatalf("expected conversation outline anchored top-left inside Session canvas: canvas=%+v nav=%+v", canvas.Bounds, navRail.Bounds)
	}

	// Drag the second project above its sibling in the sidebar.
	p1, ok1 := tt.Find("studio-app")
	p2, ok2 := tt.Find("docs-site")
	if !ok1 || !ok2 {
		t.Fatalf("missing sidebar projects: studio-app=%v docs-site=%v", ok1, ok2)
	}
	if p1.Y >= p2.Y {
		t.Fatalf("expected studio-app above docs-site initially: p1=%.1f p2=%.1f", p1.Y, p2.Y)
	}
	tt.Press(ui.Point{X: p2.X + 20, Y: p2.Y + p2.H/2}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: p2.X + 20, Y: p2.Y - 20})
	tt.Frame()
	tt.MoveTo(ui.Point{X: p1.X + 20, Y: p1.Y + 2})
	tt.Frame()
	tt.Release(ui.Point{X: p1.X + 20, Y: p1.Y + 2})
	tt.Frame()
	tt.Frame()
	p1After, ok1After := tt.Find("studio-app")
	p2After, ok2After := tt.Find("docs-site")
	if !ok1After || !ok2After || p1After.W <= 0 || p1After.H <= 0 || p2After.W <= 0 || p2After.H <= 0 {
		t.Fatalf("expected both sidebar projects present with non-zero bounds after reorder: studio-app=(%v, %+v) docs-site=(%v, %+v)",
			ok1After, p1After, ok2After, p2After)
	}
	if p2After.Y >= p1After.Y {
		t.Fatalf("expected dragging docs-site above studio-app to reorder projects: docs=%.1f studio=%.1f", p2After.Y, p1After.Y)
	}
}

func TestWorkbenchDragThenPaletteAndDrillDownStaySynced(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()
	wb.SetDragCollapse(true)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Drag sidebar wider (+60 -> 340), then drag-collapse sidebar, then toggle it back via CommandPalette.
	navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	if !ok {
		t.Fatal("missing navigation divider")
	}
	navX, navY := navDiv.Bounds.X+navDiv.Bounds.W/2, navDiv.Bounds.Y+240
	tt.Press(ui.Point{X: navX, Y: navY}, 0)
	tt.MoveTo(ui.Point{X: navX + 60, Y: navY})
	tt.Frame()
	tt.Release(ui.Point{X: navX + 60, Y: navY})
	tt.Frame()

	navRect, ok := tt.Find("左侧栏")
	if !ok || math.Abs(float64(navRect.W-340)) > 2 {
		t.Fatalf("after drag sidebar width = %.1f (ok=%v), want ~340", navRect.W, ok)
	}

	tt.Advance(time.Second)
	navDiv, _ = tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	navX = navDiv.Bounds.X + navDiv.Bounds.W/2
	tt.Press(ui.Point{X: navX, Y: navY}, 0)
	tt.MoveTo(ui.Point{X: 10, Y: navY})
	tt.Frame()
	tt.Release(ui.Point{X: 10, Y: navY})
	tt.Frame()
	if _, visible := tt.Find("左侧栏"); visible {
		t.Fatal("drag-collapse did not hide navigation sidebar")
	}

	// Reopening via CommandPalette immediately restores sidebar at the dragged width (~340).
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("切换左侧栏")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	navRect, ok = tt.Find("左侧栏")
	if !ok || math.Abs(float64(navRect.W-340)) > 2 {
		t.Fatalf("palette toggle after drag-collapse did not restore sidebar at ~340: ok=%v bounds=%+v", ok, navRect)
	}

	// 2. Drag inspector wider (+240 -> 580, crossing FilesPanel WideSplitThreshold), verify immediate wide geometry.
	tt.Advance(time.Second)
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing tool divider")
	}
	toolX, toolY := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+240
	tt.Press(ui.Point{X: toolX, Y: toolY}, 0)
	tt.MoveTo(ui.Point{X: toolX - 240, Y: toolY})
	tt.Frame()
	tt.Release(ui.Point{X: toolX - 240, Y: toolY})
	tt.Frame()
	toolRect, ok := tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("after drag inspector width = %.1f (ok=%v), want ~580", toolRect.W, ok)
	}

	// 3. Drag-collapse inspector, then reopen via CommandPalette and verify preserved width (~580).
	tt.Advance(time.Second)
	toolDiv, _ = tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	toolX = toolDiv.Bounds.X + toolDiv.Bounds.W/2
	tt.Press(ui.Point{X: toolX, Y: toolY}, 0)
	tt.MoveTo(ui.Point{X: 1595, Y: toolY})
	tt.Frame()
	tt.Release(ui.Point{X: 1595, Y: toolY})
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); visible {
		t.Fatal("drag-collapse did not hide tool panel")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "展开右侧面板"); !ok {
		t.Fatal("workspace trailing expand button missing after inspector drag-collapse")
	}

	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("切换右侧面板")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	toolRect, ok = tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("palette toggle after inspector drag-collapse did not restore ~580: ok=%v bounds=%+v", ok, toolRect)
	}

	// 4. Drag-collapse inspector again, then drill down via workspace inline file tag (@docs/review.md) -> reopens inspector directly in wide FilesPanel at ~580!
	tt.Advance(time.Second)
	toolDiv, _ = tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	toolX = toolDiv.Bounds.X + toolDiv.Bounds.W/2
	tt.Press(ui.Point{X: toolX, Y: toolY}, 0)
	tt.MoveTo(ui.Point{X: 1595, Y: toolY})
	tt.Frame()
	tt.Release(ui.Point{X: 1595, Y: toolY})
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); visible {
		t.Fatal("second inspector drag-collapse did not hide tool panel")
	}
	if err := tt.Click("@docs/review.md"); err != nil {
		t.Fatalf("click workspace file reference drill-down: %v", err)
	}
	tt.Frame()
	tt.Frame()
	toolRect, ok = tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("workspace file drill-down after inspector drag-collapse did not restore ~580: ok=%v bounds=%+v", ok, toolRect)
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "调整文件目录宽度"); !ok {
		t.Fatal("wide dragged inspector FilesPanel did not mount docked file tree splitter")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "文件目录树"); !ok {
		t.Fatal("wide dragged inspector FilesPanel did not mount docked file tree")
	}
}
