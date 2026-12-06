package workbench_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func collectAccessRoles(nodes []ui.AccessInfo, role ui.Role) []string {
	var labels []string
	for _, n := range nodes {
		if n.Role == role {
			labels = append(labels, n.Name)
		}
	}
	return labels
}

func countButtonsNamed(nodes []ui.AccessInfo, name string) int {
	n := 0
	for _, node := range nodes {
		if node.Role == ui.RoleButton && node.Name == name {
			n++
		}
	}
	return n
}

func TestWorkbenchShellAndNavigationInteractions(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	if wb.DragCollapse() {
		t.Fatal("DragCollapse must default to false")
	}

	mode := theme.AppearanceDark
	minimized := 0
	maximized := false
	maxToggles := 0
	exited := 0
	host := workbench.Host{
		OnMinimize:       func() { minimized++ },
		OnToggleMaximize: func() { maxToggles++; maximized = !maximized },
		IsMaximized:      func() bool { return maximized },
		OnExit:           func() { exited++ },
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		wb.View(c, host)
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Render cleanly across Light, Dark, and OLED appearances.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		tt.Frame()
	}

	// Main workspace mounts the single B1 workspace tab strip at rest (no composer text field yet).
	if fields := collectAccessRoles(tt.AccessAll(), ui.RoleTextField); len(fields) > 0 {
		t.Fatalf("unexpected text fields mounted at rest: %v", fields)
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 1 || tabLists[0] != "工作区标签页" {
		t.Fatalf("expected single B1 workspace tab list at rest, got: %v", tabLists)
	}

	// Navigation rail exposes global destinations, usage entry, and live quota pool rail.
	for _, label := range []string{"收起侧边栏", "主页", "任务", "自动化", "扩展", "用量", "设置"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
			t.Fatalf("missing rail button %q", label)
		}
	}
	// Usage button sits beneath the quota pools and above the bottom footer divider,
	// while Settings (A1) and Archived (A2) align vertically on the same footer midline.
	geminiRect, okG := tt.Find("Gemini")
	usageBtn, okU := tt.AccessByRole(ui.RoleButton, "用量")
	settingsBtn, okS := tt.AccessByRole(ui.RoleButton, "设置")
	archivedBtn, okA := tt.AccessByRole(ui.RoleButton, "已归档")
	footerSep, okSep := tt.AccessByRole(ui.RoleSeparator, "")
	if !okG || !okU || !okS || !okA || !okSep {
		t.Fatalf("missing footer geometry nodes: gemini=%v usage=%v settings=%v archived=%v sep=%v", okG, okU, okS, okA, okSep)
	}
	if usageBtn.Bounds.Y < geminiRect.Y+geminiRect.H || usageBtn.Bounds.Y+usageBtn.Bounds.H > footerSep.Bounds.Y {
		t.Fatalf("usage button not placed between quota pools and bottom divider: gemini=%+v usage=%+v sep=%+v", geminiRect, usageBtn.Bounds, footerSep.Bounds)
	}
	settingsMidY := settingsBtn.Bounds.Y + settingsBtn.Bounds.H/2
	archivedMidY := archivedBtn.Bounds.Y + archivedBtn.Bounds.H/2
	if math.Abs(float64(settingsMidY-archivedMidY)) > 0.5 {
		t.Fatalf("A1 settings and A2 archived footer vertical centers misaligned: settings=%.1f archived=%.1f", settingsMidY, archivedMidY)
	}
	// Verify the A1 and A2 bottom horizontal dividers paint on the exact same pixel row.
	img := tt.Image()
	sepY := int(footerSep.Bounds.Y)
	if a1Px, a2Px := img.RGBAAt(25, sepY), img.RGBAAt(120, sepY); a1Px != a2Px {
		t.Fatalf("A1 and A2 bottom divider pixels differ at y=%d: a1=%v a2=%v", sepY, a1Px, a2Px)
	}
	if err := tt.Click("用量"); err != nil {
		t.Fatalf("click usage rail button: %v", err)
	}
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "用量"); !ok || !btn.Checked {
		t.Fatalf("clicking 用量 did not select usage rail button: %+v", btn)
	}
	if err := tt.Click("主页"); err != nil {
		t.Fatalf("restore home rail selection: %v", err)
	}
	tt.Frame()
	if !tt.HasText("工作台") || !tt.HasText("新会话") || !tt.HasText("项目") {
		t.Fatal("navigation sidebar missing expected header or section labels")
	}
	// Search trigger must appear exactly once (in the sidebar header, opening CommandPalette).
	if got := countButtonsNamed(tt.AccessAll(), "搜索"); got != 1 {
		t.Fatalf("search button count = %d, want 1", got)
	}
	if got := countButtonsNamed(tt.AccessAll(), "快速搜索"); got != 0 {
		t.Fatalf("unexpected duplicate inline search button count = %d", got)
	}

	// Clicking the rail sidebar toggle collapses navigation; clicking 主页 reopens it.
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("click collapse sidebar: %v", err)
	}
	tt.Frame()
	if _, stillVisible := tt.Find("左侧栏"); stillVisible {
		t.Fatal("rail collapse toggle did not hide navigation sidebar")
	}
	if err := tt.Click("主页"); err != nil {
		t.Fatalf("click home to reopen navigation sidebar: %v", err)
	}
	tt.Frame()
	if r, ok := tt.Find("左侧栏"); !ok || r.W <= 0 {
		t.Fatalf("clicking 主页 did not reopen navigation sidebar: ok=%v bounds=%+v", ok, r)
	}

	// Clicking the header Attention bell switches list to Priority mode and filters to sessions needing attention.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("click attention bell: %v", err)
	}
	tt.Frame()
	if !tt.HasText("待关注 · 3") {
		t.Fatal("activating attention bell did not switch section title to 待关注 · 3")
	}
	if tt.HasText("本地构建与单测终端") {
		t.Fatal("hibernated session remained visible under AttentionOnly")
	}
	if !tt.HasText("终端会话流重连排查") || !tt.HasText("异源审阅与回归检查") {
		t.Fatal("urgent sessions missing under AttentionOnly")
	}
	// Toggling bell off restores Projects view.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("toggle off attention bell: %v", err)
	}
	tt.Frame()
	if !tt.HasText("项目") || !tt.HasText("本地构建与单测终端") {
		t.Fatal("toggling attention bell off did not restore full project tree")
	}

	// Clicking the sidebar search button opens global CommandPalette with bottom category tabs; switching scope filters results, and Escape restores opener focus.
	if err := tt.Click("搜索"); err != nil {
		t.Fatalf("click search button: %v", err)
	}
	tt.Frame()
	if !tt.Focused("搜索工作台") {
		t.Fatal("CommandPalette search editor did not receive focus")
	}
	for _, scopeLabel := range []string{"全部", "会话", "操作", "Worktree"} {
		if _, ok := tt.AccessByRole(ui.RoleTab, scopeLabel); !ok {
			t.Fatalf("missing CommandPalette bottom scope tab %q", scopeLabel)
		}
	}
	sessTab, ok := tt.AccessByRole(ui.RoleTab, "会话")
	if !ok {
		t.Fatal("missing 会话 scope tab")
	}
	tt.ClickAt(sessTab.Bounds.X+sessTab.Bounds.W/2, sessTab.Bounds.Y+sessTab.Bounds.H/2)
	tt.Frame()
	if tt.HasText("切换右侧面板") || !tt.HasText("滚动裁剪与虚拟化边界") {
		t.Fatal("Sessions scope tab did not filter out actions or surface sessions")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.Focused("搜索") {
		t.Fatal("Escape closing CommandPalette did not restore focus to search button")
	}

	// Ctrl+K also opens CommandPalette and choosing a session jumps to it.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.Focused("搜索工作台") {
		t.Fatal("Ctrl+K did not open and focus CommandPalette")
	}
	tt.Type("滚动裁剪")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if tt.Focused("搜索工作台") {
		t.Fatal("Enter did not confirm and dismiss CommandPalette")
	}
	if !tt.HasText("滚动裁剪与虚拟化边界") {
		t.Fatal("choosing session from CommandPalette did not expand and reveal it in navigation sidebar")
	}

	// Clicking "新会话" inserts and reveals a new session row.
	if err := tt.Click("新会话"); err != nil {
		t.Fatalf("click new session: %v", err)
	}
	tt.Frame()
	if !tt.HasText("新会话 #1") {
		t.Fatal("clicking 新会话 did not create 新会话 #1")
	}

	// Ctrl+N while AttentionOnly is active exits Priority mode so the new session stays visible.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("re-enable attention bell: %v", err)
	}
	tt.Frame()
	if !tt.HasText("待关注 · 3") {
		t.Fatal("attention bell did not re-activate before Ctrl+N test")
	}
	tt.Key(ui.Ctrl, ui.KeyN)
	tt.Frame()
	if !tt.HasText("项目") || !tt.HasText("新会话 #2") {
		t.Fatal("Ctrl+N while in Priority mode did not exit AttentionOnly and reveal 新会话 #2")
	}

	// Right-clicking a worktree row exposes real CopyPath clipboard action and disables unmounted-panel actions.
	wtBox, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing seeded worktree row feat/nav-bar")
	}
	tt.RightClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
	tt.Advance(200 * time.Millisecond)
	diffItem, ok := tt.AccessByRole(ui.RoleMenuItem, "查看 Diff")
	if !ok || !diffItem.Disabled {
		t.Fatalf("unmounted-panel worktree action 查看 Diff: ok=%v disabled=%v, want (true, true)", ok, diffItem.Disabled)
	}
	copyItem, ok := tt.AccessByRole(ui.RoleMenuItem, "复制路径")
	if !ok || copyItem.Disabled {
		t.Fatalf("worktree CopyPath action: ok=%v disabled=%v, want (true, false)", ok, copyItem.Disabled)
	}
	tt.ClickAt(copyItem.Bounds.X+copyItem.Bounds.W/2, copyItem.Bounds.Y+copyItem.Bounds.H/2)
	tt.Frame()
	if got := tt.Clipboard(); got != "~/worktrees/studio-app/nav-bar" {
		t.Fatalf("CopyPath clipboard = %q, want ~/worktrees/studio-app/nav-bar", got)
	}

	// Right-clicking a session row opens the shared SessionActionMenu.
	sessBox, ok := tt.Find("桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing seeded session row")
	}
	tt.RightClickAt(sessBox.X+sessBox.W/2, sessBox.Y+sessBox.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("分支续做") || !tt.HasText("长按删除") {
		t.Fatal("right-clicking session row did not open SessionActionMenu")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Opening pool A then quickly opening pool B within 650ms settles both refreshes.
	openA, ok := tt.Find("Codex")
	if !ok {
		t.Fatal("missing Codex quota pool in navigation rail")
	}
	tt.ClickAt(openA.X+openA.W/2, openA.Y+openA.H/2)
	tt.Advance(150 * time.Millisecond)
	openB, ok := tt.Find("Claude")
	if !ok {
		t.Fatal("missing Claude quota pool in navigation rail")
	}
	tt.ClickAt(openB.X+openB.W/2, openB.Y+openB.H/2)
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("刚刚刷新") {
		t.Fatal("Claude pool did not settle refresh timestamp")
	}
	tt.ClickAt(openA.X+openA.W/2, openA.Y+openA.H/2)
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("刚刚刷新") {
		t.Fatal("OpenAI pool lost its settled refresh after concurrent Claude open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Standard top-right window controls reflect real host state.
	if err := tt.Click("最小化"); err != nil {
		t.Fatalf("click minimize: %v", err)
	}
	tt.Frame()
	if minimized != 1 {
		t.Fatalf("OnMinimize count = %d, want 1", minimized)
	}
	if err := tt.Click("最大化"); err != nil {
		t.Fatalf("click maximize: %v", err)
	}
	tt.Frame()
	if maxToggles != 1 || !maximized {
		t.Fatalf("maximize state = (%d, %v), want (1, true)", maxToggles, maximized)
	}
	if _, ok := tt.Find("还原"); !ok {
		t.Fatal("maximized host did not switch button label to 还原")
	}
	if err := tt.Click("还原"); err != nil {
		t.Fatalf("click restore: %v", err)
	}
	tt.Frame()
	if maxToggles != 2 || maximized {
		t.Fatalf("restore state = (%d, %v), want (2, false)", maxToggles, maximized)
	}

	// Shortcuts toggle navigation and tool pane visibility.
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Frame()
	if _, stillVisible := tt.Find("左侧栏"); stillVisible {
		t.Fatal("Ctrl+B did not hide navigation sidebar")
	}
	tt.Key(ui.Ctrl, ui.KeyJ)
	tt.Frame()
	if _, stillVisible := tt.Find("右侧面板"); stillVisible {
		t.Fatal("Ctrl+J did not hide tool panel")
	}
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Key(ui.Ctrl, ui.KeyJ)
	tt.Frame()
	if r, ok := tt.Find("左侧栏"); !ok || r.W <= 0 {
		t.Fatalf("Ctrl+B did not restore navigation sidebar: ok=%v bounds=%+v", ok, r)
	}
	if r, ok := tt.Find("右侧面板"); !ok || r.W <= 0 {
		t.Fatalf("Ctrl+J did not restore tool panel: ok=%v bounds=%+v", ok, r)
	}

	// DragCollapse setting can be enabled on State.
	wb.SetDragCollapse(true)
	if !wb.DragCollapse() {
		t.Fatal("SetDragCollapse(true) did not stick")
	}

	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close: %v", err)
	}
	tt.Frame()
	if exited != 1 {
		t.Fatalf("OnExit count = %d, want 1", exited)
	}

	wb.Leave()
	wb.Close()
	wb.Close()
	tt.Frame()
}

func TestWorkbenchShellDisablesUnavailableWindowControls(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	exited := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		wb.View(c, workbench.Host{
			OnExit: func() { exited++ },
		})
	}, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	for _, label := range []string{"Minimize", "Maximize"} {
		node, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing disabled caption button %q", label)
		}
		if !node.Disabled {
			t.Fatalf("caption button %q should be disabled when host callback is nil", label)
		}
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tt.Frame()
	if exited != 1 {
		t.Fatalf("Close callback count = %d, want 1", exited)
	}
}

func TestWorkbenchAttentionBellUsesNumericCountWithoutInboxPopover(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		wb.View(c, workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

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

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		wb.View(c, workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	archBtn, ok := tt.AccessByRole(ui.RoleButton, "已归档")
	if !ok {
		t.Fatal("missing bottom Archived entry in navigation sidebar")
	}
	if archBtn.Checked {
		t.Fatal("Archived entry should start inactive")
	}

	// Open archived sessions tree table view in the main workspace.
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("click Archived row: %v", err)
	}
	tt.Frame()
	if !tt.HasText("命令面板焦点回退排查") {
		t.Fatal("archived view did not render seeded archived session")
	}

	// Restoring the newest archived session via UndoButton moves it right back into the workspace tree.
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("click restore in archived view: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	tt.Frame()

	// Closing archived view returns cleanly while the restored session stays visible in the sidebar.
	if err := tt.Click("关闭已归档"); err != nil {
		t.Fatalf("click close archived view: %v", err)
	}
	tt.Frame()
	if !tt.HasText("命令面板焦点回退排查") {
		t.Fatal("restored archived session did not appear in workspace tree")
	}
}

func TestWorkbenchSessionArchiveUndoSurvivesClickingOtherSession(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		wb.View(c, workbench.Host{})
	}, 1440, 900)

	row, ok := tt.Find("纯黑主题对比度复核")
	if !ok {
		t.Fatal("missing target session row")
	}
	tt.Move(row.X+40, row.Y+row.H/2)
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
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			wb.View(c, workbench.Host{
				Chrome: workbench.ChromeWindows,
				OnExit: func() { exited++ },
			})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
		if !ok || navDiv.Bounds.Y != 34 {
			t.Fatalf("ChromeWindows divider Y = %v, want 34", navDiv.Bounds.Y)
		}
		toggle, ok := tt.AccessByRole(ui.RoleButton, "收起侧边栏")
		if !ok {
			t.Fatal("missing sidebar toggle")
		}
		if math.Abs(float64(toggle.Bounds.X+toggle.Bounds.W/2-26)) > 1.5 {
			t.Fatalf("ChromeWindows toggle center X = %.1f, want ~26", toggle.Bounds.X+toggle.Bounds.W/2)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "返回展厅"); ok {
			t.Fatal("ChromeWindows should use Close caption button rather than duplicate 返回展厅")
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("click Windows Close: %v", err)
		}
		tt.Frame()
		if exited != 1 {
			t.Fatalf("OnExit = %d, want 1", exited)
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
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				wb.View(c, workbench.Host{
					Chrome: workbench.ChromeMac,
					OnExit: func() { exited++ },
				})
			}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("zh-Hans")
			if inset > 0 {
				tt.SetTitleBar(ui.TitleBar{Height: 34, Left: inset})
			}
			tt.Frame()

			navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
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
			if err := tt.Click("返回展厅"); err != nil {
				t.Fatalf("ChromeMac click 返回展厅: %v", err)
			}
			tt.Frame()
			if exited != 1 {
				t.Fatalf("ChromeMac OnExit = %d, want 1", exited)
			}
		})
	}

	t.Run("ChromeWeb omits TitleBar, places toggle in A1 and exit in B1 header", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		exited := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			wb.View(c, workbench.Host{
				Chrome: workbench.ChromeWeb,
				OnExit: func() { exited++ },
			})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		navDiv, okNav := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
		toolDiv, okTool := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !okNav || !okTool || navDiv.Bounds.Y != 0 || navDiv.Bounds.H != 900 || toolDiv.Bounds.Y != 0 || toolDiv.Bounds.H != 900 {
			t.Fatalf("ChromeWeb dividers must start at Y=0 full height: nav=%+v tool=%+v", navDiv, toolDiv)
		}
		for _, winBtn := range []string{"最小化", "最大化", "关闭"} {
			if _, found := tt.AccessByRole(ui.RoleButton, winBtn); found {
				t.Fatalf("ChromeWeb must not render Windows button %q", winBtn)
			}
		}
		toggle, okT := tt.AccessByRole(ui.RoleButton, "收起侧边栏")
		home, okH := tt.AccessByRole(ui.RoleButton, "主页")
		if !okT || !okH || toggle.Bounds.X+toggle.Bounds.W > 52 || toggle.Bounds.Y >= home.Bounds.Y {
			t.Fatalf("ChromeWeb toggle must sit at top of A1 above 主页: toggle=%+v home=%+v", toggle, home)
		}
		exitBtn, okE := tt.AccessByRole(ui.RoleButton, "返回展厅")
		if !okE || exitBtn.Bounds.Y >= 36 {
			t.Fatalf("ChromeWeb 返回展厅 must sit inside 36-DIP B1 header: ok=%v bounds=%+v", okE, exitBtn.Bounds)
		}
		if err := tt.Click("返回展厅"); err != nil {
			t.Fatalf("ChromeWeb click 返回展厅: %v", err)
		}
		tt.Frame()
		if exited != 1 {
			t.Fatalf("ChromeWeb OnExit = %d, want 1", exited)
		}
	})
}

func TestWorkbenchC1FixedButtonsAndUnlockedWideDrag(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		wb.View(c, workbench.Host{
			Chrome: workbench.ChromeWindows,
		})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Default C1 panel renders live threadpanel.Overview with active text+icon button and inactive icon-only sibling buttons.
	if !tt.HasText("atlas-workspace") || !tt.HasText("feature/review-markers") {
		t.Fatal("default C1 panel did not render live threadpanel.Overview")
	}
	infoBtn, okI := tt.AccessByRole(ui.RoleButton, "会话信息")
	gitBtn, okG := tt.AccessByRole(ui.RoleButton, "Git")
	changesBtn, okC := tt.AccessByRole(ui.RoleButton, "变更")
	artifactsBtn, okA := tt.AccessByRole(ui.RoleButton, "产物")
	filesBtn, okF := tt.AccessByRole(ui.RoleButton, "文件")
	if !okI || !okG || !okC || !okA || !okF {
		t.Fatalf("missing C1 header buttons: info=%v git=%v changes=%v artifacts=%v files=%v", okI, okG, okC, okA, okF)
	}
	if !infoBtn.Checked || gitBtn.Checked || changesBtn.Checked || artifactsBtn.Checked || filesBtn.Checked {
		t.Fatalf("initial C1 button states wrong: info=%v git=%v changes=%v artifacts=%v files=%v",
			infoBtn.Checked, gitBtn.Checked, changesBtn.Checked, artifactsBtn.Checked, filesBtn.Checked)
	}
	if infoBtn.Bounds.W <= filesBtn.Bounds.W {
		t.Fatalf("active button should be wider (icon+text) than inactive icon-only button: info=%.0f files=%.0f", infoBtn.Bounds.W, filesBtn.Bounds.W)
	}

	// Clicking ↗ drill-down on Overview Commits jumps straight into live GitPanel.
	if err := tt.Click("打开提交"); err != nil {
		t.Fatalf("click overview Git drill-down: %v", err)
	}
	tt.Frame()
	if !tt.HasText("提交说明") && !tt.HasText("提交记录") {
		t.Fatal("Overview Git drill-down did not switch to GitPanel")
	}

	// Clicking GitPanel's changes bridge row jumps straight into live ChangesPanel.
	if err := tt.Click("变更文件（4）"); err != nil {
		t.Fatalf("click GitPanel changes bridge: %v", err)
	}
	tt.Frame()
	if !tt.HasText("0/4") || !tt.HasText("view.go") {
		t.Fatal("GitPanel changes bridge did not switch to ChangesPanel")
	}

	// Switch to ArtifactsPanel and verify live multi-version artifact list.
	if err := tt.Click("产物"); err != nil {
		t.Fatalf("click 产物: %v", err)
	}
	tt.Frame()
	if !tt.HasText("审阅标记设计") || !tt.HasText("回归验证记录") {
		t.Fatal("ArtifactsPanel did not mount sample deliverables")
	}

	// Switch to live FilesPanel, then drag Tool divider past 520 DIP -> enters wide 2-column layout with docked right tree.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if !tt.HasText("README.md") {
		t.Fatal("narrow FilesPanel did not render default document")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "文件目录树"); ok {
		t.Fatal("narrow FilesPanel should keep overlay directory tree closed by default")
	}
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(rx, ry)
	tt.Move(rx-460, ry)
	tt.Release(rx-460, ry)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "文件目录树"); !ok {
		t.Fatal("dragging C1 wide did not unlock past old cap and show docked file tree")
	}

	// Switching to ChangesPanel while C1 is wide renders live DiffViewer side-by-side without narrow drill-down!
	if err := tt.Click("变更"); err != nil {
		t.Fatalf("click 变更 in wide mode: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "折叠或展开文件列表"); !ok {
		t.Fatal("wide ChangesPanel did not enter side-by-side mode with collapsible file tree toggle")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "标记为已审阅: internal/review/view.go"); !ok {
		t.Fatal("wide ChangesPanel did not render sticky file header with Viewed button")
	}

	// Collapse and reopen C1 cleanly via B1 recovery button.
	if err := tt.Click("收起右侧面板"); err != nil {
		t.Fatalf("collapse C1: %v", err)
	}
	tt.Frame()
	if err := tt.Click("展开右侧面板"); err != nil {
		t.Fatalf("reopen C1: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "折叠或展开文件列表"); !ok {
		t.Fatal("reopening C1 lost wide ChangesPanel state")
	}

	// In wide GitPanel, clicking an enabled menu action ("拉取更新") updates live Behind count,
	// and clicking a commit file opens ChangesPanel in Commit scope (non-staging) with that commit's files.
	if err := tt.Click("Git"); err != nil {
		t.Fatalf("switch back to Git: %v", err)
	}
	tt.Frame()
	if err := tt.Click("更多 Git 操作"); err != nil {
		t.Fatalf("open Git overflow menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("拉取更新"); err != nil {
		t.Fatalf("click 拉取更新 menu action: %v", err)
	}
	tt.Frame()
	if !tt.HasText("领先 7、落后 0") {
		t.Fatal("Git menu action 拉取更新 did not update live Behind count to 0")
	}

	// Click a file inside the selected commit's details -> switches to Commit scope (AllowStaging=false).
	if !tt.HasText("internal/review") {
		t.Fatal("commit detail missing relative directory context")
	}
	if err := tt.Click("view.go"); err != nil {
		t.Fatalf("click commit detail file: %v", err)
	}
	tt.Frame()
	if !tt.HasText("选中提交") {
		t.Fatal("opening commit detail file did not switch ChangesPanel to Commit scope")
	}
	if tt.HasText("已暂存") {
		t.Fatal("Commit scope must not show Staged/Unstaged working-tree groups")
	}
}

func TestWorkbenchC1HoverExpandTabsGitStagesAndDiscardDialog(t *testing.T) {
	t.Run("hover-expand-tabs-and-git-stage-progression", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

		const viewW = 1600
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			wb.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, viewW, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Hovering an unselected C1 tab (ExpandingIconButton) widens it while keeping collapse button inside bounds.
		changesRest, ok := tt.AccessByRole(ui.RoleButton, "变更")
		if !ok {
			t.Fatal("missing unselected 变更 tab")
		}
		tt.Move(changesRest.Bounds.X+changesRest.Bounds.W/2, changesRest.Bounds.Y+changesRest.Bounds.H/2)
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		changesHover, ok := tt.AccessByRole(ui.RoleButton, "变更")
		if !ok {
			t.Fatal("missing hovered 变更 tab")
		}
		if changesHover.Bounds.W <= changesRest.Bounds.W {
			t.Fatalf("ExpandingIconButton did not widen on hover: rest=%.1f hover=%.1f", changesRest.Bounds.W, changesHover.Bounds.W)
		}
		collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
		if !ok {
			t.Fatal("missing trailing C1 collapse button")
		}
		if collapseBtn.Bounds.X+collapseBtn.Bounds.W > float32(viewW)+0.5 {
			t.Fatalf("hovered C1 tab pushed collapse button off-screen: right=%.1f > %d",
				collapseBtn.Bounds.X+collapseBtn.Bounds.W, viewW)
		}

		// Drag C1 wide to verify Git stage progression + OnOpenCommitDiff side-by-side.
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
		tt.Press(rx, ry)
		tt.Move(rx-460, ry)
		tt.Release(rx-460, ry)
		tt.Frame()

		if err := tt.Click("Git"); err != nil {
			t.Fatalf("switch to Git: %v", err)
		}
		tt.Frame()

		// Stage 1: AI Generate -> commit staged file (view.go) -> 3 remaining.
		if err := tt.Click("AI 生成"); err != nil {
			t.Fatalf("click AI 生成 (1): %v", err)
		}
		tt.Frame()
		if err := tt.Click("保存并提交"); err != nil {
			t.Fatalf("commit staged file: %v", err)
		}
		tt.Frame()
		if !tt.HasText("变更文件（3）") {
			t.Fatal("expected 3 remaining uncommitted files after committing staged view.go")
		}

		// Commit remaining 3 files -> transitions to Ahead (push) stage.
		if err := tt.Click("AI 生成"); err != nil {
			t.Fatalf("click AI 生成 (2): %v", err)
		}
		tt.Frame()
		if err := tt.Click("保存并提交"); err != nil {
			t.Fatalf("commit remaining files: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "推送到远端 (9)"); !ok {
			t.Fatal("expected Push stage primary action 推送到远端 (9)")
		}
		if tt.HasText("AI 生成") {
			t.Fatal("commit box should hide once all uncommitted files are committed")
		}

		// Stage 2: Push -> transitions to Behind (pull) stage.
		if err := tt.Click("推送到远端 (9)"); err != nil {
			t.Fatalf("click push: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "拉取并同步 (2)"); !ok {
			t.Fatal("expected Pull stage primary action 拉取并同步 (2)")
		}

		// Stage 3: Pull -> transitions to Even (synced) stage with no primary CTA.
		if err := tt.Click("拉取并同步 (2)"); err != nil {
			t.Fatalf("click pull: %v", err)
		}
		tt.Frame()
		if !tt.HasText("与 main 齐平") {
			t.Fatal("expected even sync text 与 main 齐平 after pull")
		}

		// OnOpenCommitDiff jumps directly to ChangesPanel in Commit scope.
		if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
			t.Fatalf("click OnOpenCommitDiff: %v", err)
		}
		tt.Frame()
		if !tt.HasText("选中提交") {
			t.Fatal("OnOpenCommitDiff did not switch ChangesPanel to Commit scope")
		}
	})

	t.Run("changes-single-file-discard-alert-dialog", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			wb.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		if err := tt.Click("变更"); err != nil {
			t.Fatalf("switch to 变更: %v", err)
		}
		tt.Frame()
		if !tt.HasText("0/4") {
			t.Fatal("expected 4 initial changed files")
		}

		// Open file menu -> Revert -> Cancel retains file.
		if err := tt.Click("文件操作: internal/review/view.go"); err != nil {
			t.Fatalf("open file menu: %v", err)
		}
		tt.Frame()
		if err := tt.Click("还原文件"); err != nil {
			t.Fatalf("click 还原文件: %v", err)
		}
		tt.Frame()
		if !tt.HasText("放弃文件改动？") {
			t.Fatal("expected AlertDialog 放弃文件改动？ to open")
		}
		if err := tt.Click("取消"); err != nil {
			t.Fatalf("cancel discard dialog: %v", err)
		}
		tt.Frame()
		if tt.HasText("放弃文件改动？") || !tt.HasText("0/4") {
			t.Fatal("canceling discard dialog should dismiss it without removing the file")
		}

		// Reopen file menu -> Revert -> Confirm removes file.
		if err := tt.Click("文件操作: internal/review/view.go"); err != nil {
			t.Fatalf("reopen file menu: %v", err)
		}
		tt.Frame()
		if err := tt.Click("还原文件"); err != nil {
			t.Fatalf("reclick 还原文件: %v", err)
		}
		tt.Frame()
		if err := tt.Click("放弃改动"); err != nil {
			t.Fatalf("confirm discard dialog: %v", err)
		}
		tt.Frame()
		if tt.HasText("放弃文件改动？") || !tt.HasText("0/3") {
			t.Fatal("confirming discard dialog should dismiss it and leave 3 files")
		}
	})

	t.Run("committed-file-preserves-actual-text-in-commit-scope", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			wb.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Drag C1 wide, switch to Git, commit the initially staged internal/review/view.go
		// whose distinctive body uses store.SetRevision(path, rev).
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
		tt.Press(rx, ry)
		tt.Move(rx-460, ry)
		tt.Release(rx-460, ry)
		tt.Frame()

		if err := tt.Click("Git"); err != nil {
			t.Fatalf("switch to Git: %v", err)
		}
		tt.Frame()
		if err := tt.Click("AI 生成"); err != nil {
			t.Fatalf("click AI 生成: %v", err)
		}
		tt.Frame()
		if err := tt.Click("保存并提交"); err != nil {
			t.Fatalf("commit staged view.go: %v", err)
		}
		tt.Frame()
		if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
			t.Fatalf("open committed diff in Changes: %v", err)
		}
		tt.Frame()

		hasLine := func(substr string) bool {
			for _, n := range tt.AccessAll() {
				if strings.Contains(n.Name, substr) || strings.Contains(n.Value, substr) {
					return true
				}
			}
			return false
		}
		if !hasLine("store.SetRevision(path, rev)") {
			t.Fatal("commit-scope ChangesPanel did not render actual committed OldText/NewText for view.go")
		}
		if hasLine("historical commit diff") {
			t.Fatal("commit-scope ChangesPanel wrongly fell back to placeholder preview text")
		}

		// Seeded historical commit lacking OldText/NewText still uses fallback preview text.
		if err := tt.Click("Git"); err != nil {
			t.Fatalf("switch back to Git: %v", err)
		}
		tt.Frame()
		if err := tt.Click("为已读标记增加键盘操作"); err != nil {
			t.Fatalf("select historical commit: %v", err)
		}
		tt.Frame()
		if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
			t.Fatalf("open historical commit diff: %v", err)
		}
		tt.Frame()
		if !hasLine("Snapshot at commit c31d7f2") {
			t.Fatal("historical commit without stored text did not render fallback preview text")
		}
	})

	t.Run("min-width-280-c1-tabs-clipping-and-keyboard-focus", func(t *testing.T) {
		wb := workbench.New()
		defer wb.Close()
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

		const viewW = 1400
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			wb.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, viewW, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Drag Tool divider far right to clamp C1 to its 280 DIP minimum width.
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
		tt.Press(rx, ry)
		tt.Move(rx+400, ry)
		tt.Release(rx+400, ry)
		tt.Frame()

		toolDivAfter, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider after shrink")
		}
		c1Left := toolDivAfter.Bounds.X
		c1Width := float32(viewW) - c1Left
		if c1Width > 296 || c1Width < 270 {
			t.Fatalf("expected C1 clamped near 280 DIP minimum width, got %.1f", c1Width)
		}

		tabs := []string{"会话信息", "协作", "Git", "变更", "产物", "文件"}
		checkHeaderGeometry := func(ctx string) {
			t.Helper()
			collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
			if !ok {
				t.Fatalf("%s: missing collapse button", ctx)
			}
			if collapseBtn.Bounds.W < 20 || collapseBtn.Bounds.X < c1Left || collapseBtn.Bounds.X+collapseBtn.Bounds.W > float32(viewW)+0.5 {
				t.Fatalf("%s: collapse button out of bounds: %+v (c1Left=%.1f viewW=%d)", ctx, collapseBtn.Bounds, c1Left, viewW)
			}
			for _, name := range tabs {
				btn, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok {
					t.Fatalf("%s: missing tab %q", ctx, name)
				}
				if btn.Bounds.X < c1Left-0.5 {
					t.Fatalf("%s: tab %q left edge %.1f < c1Left %.1f", ctx, name, btn.Bounds.X, c1Left)
				}
				if btn.Bounds.X+btn.Bounds.W > collapseBtn.Bounds.X+0.5 {
					t.Fatalf("%s: tab %q right edge %.1f overlaps collapse %.1f",
						ctx, name, btn.Bounds.X+btn.Bounds.W, collapseBtn.Bounds.X)
				}
			}
		}

		checkHeaderGeometry("at-rest")

		// Measure resting widths of unselected tabs before keyboard traversal.
		restWidths := make(map[string]float32, len(tabs))
		for _, name := range tabs {
			btn, _ := tt.AccessByRole(ui.RoleButton, name)
			restWidths[name] = btn.Bounds.W
		}

		// Focus first tab and Tab across each C1 switch verifying expansion & bounds stay clean.
		firstBtn, _ := tt.AccessByRole(ui.RoleButton, "会话信息")
		tt.ClickAt(firstBtn.Bounds.X+firstBtn.Bounds.W/2, firstBtn.Bounds.Y+firstBtn.Bounds.H/2)
		tt.Frame()
		for _, name := range tabs[1:] {
			tt.Key(0, ui.KeyTab)
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			btn, ok := tt.AccessByRole(ui.RoleButton, name)
			if !ok || !btn.Focused {
				t.Fatalf("expected Tab to focus C1 tab %q, got ok=%v focused=%v", name, ok, btn.Focused)
			}
			if btn.Bounds.W <= restWidths[name] {
				t.Fatalf("focused unselected tab %q did not expand at 280 DIP: rest=%.1f focused=%.1f",
					name, restWidths[name], btn.Bounds.W)
			}
			checkHeaderGeometry("focus-" + name)
		}

		// Activate currently focused tab ("文件") with Enter and verify panel switches.
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tt.HasText("README.md") {
			t.Fatal("activating focused 文件 tab via Enter did not switch C1 panel to live FilesPanel")
		}

		// Tab once more lands on trailing collapse button and collapses C1 cleanly.
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if err := tt.Click("收起右侧面板"); err != nil {
			t.Fatalf("click collapse button at 280 DIP: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "展开右侧面板"); !ok {
			t.Fatal("collapse button failed to collapse C1 at 280 DIP")
		}
	})
}

func TestWorkbenchB1ScopedTabsAndC1TabPromotion(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Main checkout starts on wb-sess-shell with an isolated session-scoped B1 tab bar.
	if _, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok {
		t.Fatal("missing primary session tab in B1")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "纯黑主题对比度复核"); ok {
		t.Fatal("main checkout sibling session should NOT share B1 tab bar")
	}

	// Add a new tab via '+' and verify MountActiveOnly mounts only the active tab region.
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("click add B1 tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 1"); !ok {
		t.Fatal("expected new local B1 tab after clicking '+'")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "新标签 1"); !ok {
		t.Fatal("expected active new tab region mounted")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "桌面壳层与侧栏装配"); ok {
		t.Fatal("inactive B1 tab region should remain unmounted under MountActiveOnly")
	}

	// Switch files inside live C1 FilesPanel (via narrow overlay drawer) and promote a file tab via [↗].
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if err := tt.Click("显示或隐藏文件树"); err != nil {
		t.Fatalf("open C1 FilesPanel drawer: %v", err)
	}
	tt.Frame()
	if err := tt.Click("diagram.svg"); err != nil {
		t.Fatalf("switch C1 FilesPanel to diagram.svg: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Three-pane desktop workbench flow") {
		t.Fatal("expected switching C1 FilesPanel to diagram.svg to display its image caption")
	}
	if err := tt.Click("在主标签打开"); err != nil {
		t.Fatalf("click FilesPanel open-in-tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("expected diagram.svg promoted into B1 file tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "新标签 1"); ok {
		t.Fatal("previous B1 tab region should unmount when diagram.svg tab becomes active")
	}

	// Open a diff tab from C1 ChangesPanel via [↗] (OnOpenFileInTab).
	if err := tt.Click("变更"); err != nil {
		t.Fatalf("click 变更: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开: internal/review/view.go"); err != nil {
		t.Fatalf("click ChangesPanel open-in-tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff"); !ok {
		t.Fatal("expected view.go · Diff promoted into B1 diff tab")
	}

	// Open an artifact tab from C1 ArtifactsPanel via OnOpenInWorkspace.
	if err := tt.Click("产物"); err != nil {
		t.Fatalf("click 产物: %v", err)
	}
	tt.Frame()
	openArtBtn, ok := tt.AccessByRole(ui.RoleButton, "在主标签打开")
	if !ok {
		// In narrow C1, drill into the artifact detail via select + Enter.
		if err := tt.Click("审阅标记设计"); err != nil {
			t.Fatalf("select artifact: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		openArtBtn, ok = tt.AccessByRole(ui.RoleButton, "在主标签打开")
	}
	if !ok {
		t.Fatal("missing ArtifactsPanel open-in-workspace button")
	}
	tt.ClickAt(openArtBtn.Bounds.X+openArtBtn.Bounds.W/2, openArtBtn.Bounds.Y+openArtBtn.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "审阅标记设计"); !ok {
		t.Fatal("expected artifact promoted into B1 artifact tab")
	}

	// Close the local '新标签 1' tab via its close button.
	if err := tt.Click("关闭新标签 1"); err != nil {
		t.Fatalf("close local B1 tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 1"); ok {
		t.Fatal("closed tab should be removed from B1")
	}

	// Switching to sibling session on main checkout isolates its B1 tab strip.
	if err := tt.Click("纯黑主题对比度复核"); err != nil {
		t.Fatalf("switch to main sibling session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "纯黑主题对比度复核"); !ok {
		t.Fatal("expected isolated tab for wb-sess-contrast")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); ok {
		t.Fatal("main checkout session tabs leaked across sibling sessions")
	}

	// Switching to an independent worktree shares ONE B1 tab strip across all sibling sessions.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("switch to worktree session 1: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "异源审阅与回归检查"); !ok {
		t.Fatal("missing first worktree session tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); !ok {
		t.Fatal("independent worktree should seed and share sibling session tabs in one B1 bar")
	}
	// Open a file tab inside the worktree scope and verify switching to its sibling keeps the shared file tab!
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件 in worktree: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开"); err != nil {
		t.Fatalf("promote file in worktree: %v", err)
	}
	tt.Frame()
	sibTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok {
		t.Fatal("missing sibling worktree tab")
	}
	tt.ClickAt(sibTab.Bounds.X+sibTab.Bounds.W/2, sibTab.Bounds.Y+sibTab.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("shared worktree file tab disappeared when switching sibling sessions")
	}
}

func TestWorkbenchCollaborationPanelAndOverviewBridge(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Overview's Collaboration section drill-down jumps directly into C1 CollaborationPanel.
	if err := tt.Click("打开协作"); err != nil {
		t.Fatalf("click Overview collaboration bridge: %v", err)
	}
	tt.Frame()

	if !tt.HasText("子会话") || !tt.HasText("子 Agent") || !tt.HasText("files-and-tabs") || !tt.HasText("审查已读状态的版本归属") || !tt.HasText("统一审阅标记术语") || !tt.HasText("Fork") || !tt.HasText("接续") {
		t.Fatalf("C1 CollaborationPanel did not mount expected split sections and lineage rows")
	}
	if tt.HasText("未订阅子节点") {
		t.Fatal("unwatched fork child row must not expand before being subscribed")
	}

	// Hovering the unwatched fork session reveals Subscribe; toggling updates subscription live.
	forkRow, ok := tt.AccessByRole(ui.RoleTreeItem, "统一审阅标记术语")
	if !ok {
		t.Fatal("missing unwatched fork row")
	}
	tt.Move(forkRow.Bounds.X+24, forkRow.Bounds.Y+forkRow.Bounds.H/2)
	tt.Frame()
	subRect, ok := tt.Find("订阅: 统一审阅标记术语")
	if !ok {
		t.Fatal("missing Subscribe button on unwatched fork child")
	}
	tt.ClickAt(subRect.X+subRect.W/2, subRect.Y+subRect.H/2)
	tt.Frame()
	if _, ok := tt.Find("取消订阅: 统一审阅标记术语"); !ok {
		t.Fatal("toggling subscription did not switch fork row to subscribed state")
	}

	// Clicking a subagent row opens it as a tab inside the active B1 workspace tab strip.
	if err := tt.Click("检查键盘与焦点顺序"); err != nil {
		t.Fatalf("click subagent row: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "检查键盘与焦点顺序"); !ok {
		t.Fatal("clicking subagent did not open a B1 workspace tab")
	}

	// Hovering a stoppable subscribed worker reveals Hold-to-stop; quick click does nothing and 600ms hold stops only that node.
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "审查已读状态的版本归属")
	if !ok {
		t.Fatal("missing subscribed Layer-3 subagent tree item")
	}
	tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	tt.Frame()
	stopRect, ok := tt.Find("长按停止: 审查已读状态的版本归属")
	if !ok {
		t.Fatal("missing Hold to stop button for hovered stoppable subagent")
	}
	sx, sy := stopRect.X+stopRect.W/2, stopRect.Y+stopRect.H/2
	tt.ClickAt(sx, sy)
	tt.Frame()
	if !tt.HasText("审查已读状态的版本归属") {
		t.Fatal("quick click on Hold to stop must not stop the worker")
	}
	tt.Press(sx, sy)
	tt.Advance(600 * time.Millisecond)
	tt.Release(sx, sy)
	tt.Frame()
	if tt.HasText("审查已读状态的版本归属") {
		t.Fatal("stopped subagent should leave Active view")
	}
	if !tt.HasText("files-and-tabs") {
		t.Fatal("stopping a child subagent must not stop its sibling or parent worktree")
	}
	// Switching filter to All reveals Completed · 3 (2 initial + 1 stopped).
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("click All filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已完成 · 3") {
		t.Fatal("expected stopped node folded into Completed · 3 in All mode")
	}

	// In an independent worktree, clicking a sibling row activates that existing sibling tab in B1.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("switch to independent worktree session: %v", err)
	}
	tt.Frame()
	sibRow, ok := tt.AccessByRole(ui.RoleTreeItem, "本地构建与单测终端")
	if !ok {
		t.Fatal("missing sibling row in worktree CollaborationPanel")
	}
	tt.ClickAt(sibRow.Bounds.X+sibRow.Bounds.W/2, sibRow.Bounds.Y+sibRow.Bounds.H/2)
	tt.Frame()
	sibTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok || !sibTab.Selected {
		t.Fatalf("clicking sibling in CollaborationPanel did not activate shared B1 tab: ok=%v selected=%v", ok, sibTab.Selected)
	}
}

func TestWorkbenchB1DiffTabScopeAndCommitIsolation(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Widen C1 so GitPanel shows the commit box and commit detail side-by-side.
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(rx, ry)
	tt.Move(rx-420, ry)
	tt.Release(rx-420, ry)
	tt.Frame()

	// 1. Promote internal/review/view.go from Uncommitted scope.
	if err := tt.Click("变更"); err != nil {
		t.Fatalf("click 变更: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开: internal/review/view.go"); err != nil {
		t.Fatalf("promote uncommitted view.go: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff"); !ok {
		t.Fatal("missing uncommitted B1 tab view.go · Diff")
	}

	// 2. Open Commit A (b74e91a) in ChangesPanel via Git tab and promote view.go + store.go.
	if err := tt.Click("Git"); err != nil {
		t.Fatalf("click Git: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在布局切换后保留文件审阅状态"); err != nil {
		t.Fatalf("select commit b74e91a: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
		t.Fatalf("open commit b74e91a diff: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开: internal/review/view.go"); err != nil {
		t.Fatalf("promote commit b74e91a view.go: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff"); !ok {
		t.Fatal("uncommitted tab view.go · Diff should remain distinct from commit diff tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff (b74e91a)"); !ok {
		t.Fatal("expected distinct commit diff tab view.go · Diff (b74e91a)")
	}
	hasAccessSubstr := func(sub string) bool {
		for _, n := range tt.AccessAll() {
			if strings.Contains(n.Name, sub) || strings.Contains(n.Value, sub) || strings.Contains(n.Description, sub) {
				return true
			}
		}
		return false
	}
	if !tt.HasText("+88") || !tt.HasText("−20") || !hasAccessSubstr("PreserveLayout") {
		t.Fatalf("expected commit b74e91a diff stats (+88/−20) and PreserveLayout for view.go")
	}

	// 3. Create Commit B (e900000) containing staged internal/review/view.go and switch global scope to it.
	if err := tt.Click("Git"); err != nil {
		t.Fatalf("click Git for commit B: %v", err)
	}
	tt.Frame()
	if err := tt.Click("AI 生成"); err != nil {
		t.Fatalf("click AI 生成: %v", err)
	}
	tt.Frame()
	if err := tt.Click("保存并提交"); err != nil {
		t.Fatalf("commit staged view.go as Commit B: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
		t.Fatalf("open Commit B diff in Changes: %v", err)
	}
	tt.Frame()

	// Commit A's view.go tab must retain Commit A's diff content (PreserveLayout, +88/−20) instead of Commit B.
	tabViewA, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff (b74e91a)")
	if !ok {
		t.Fatal("lost view.go · Diff (b74e91a) tab")
	}
	tt.ClickAt(tabViewA.Bounds.X+tabViewA.Bounds.W/2, tabViewA.Bounds.Y+tabViewA.Bounds.H/2)
	tt.Frame()
	if tt.HasText("该文件当前没有可展示的 Diff") || !tt.HasText("+88") || !tt.HasText("−20") || !hasAccessSubstr("PreserveLayout") {
		t.Fatal("Commit A view.go diff tab mutated when global selectedCommitSHA switched to Commit B")
	}

	// Promoting internal/review/view.go from Commit B opens a distinct second commit diff tab.
	if err := tt.Click("在主标签打开: internal/review/view.go"); err != nil {
		t.Fatalf("promote Commit B view.go: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff (e900000)"); !ok {
		t.Fatal("expected distinct second commit diff tab view.go · Diff (e900000)")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff (b74e91a)"); !ok {
		t.Fatal("promoting Commit B overwrote Commit A diff tab")
	}
	if !hasAccessSubstr("store.SetRevision(path, rev)") {
		t.Fatal("expected Commit B view.go diff tab to render Commit B content")
	}

	// Switching to a third commit lacking view.go (c31d7f2) still keeps Commit A's tab intact.
	if err := tt.Click("Git"); err != nil {
		t.Fatalf("click Git for commit C: %v", err)
	}
	tt.Frame()
	if err := tt.Click("为已读标记增加键盘操作"); err != nil {
		t.Fatalf("select commit c31d7f2: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在变更面板查看完整 Diff"); err != nil {
		t.Fatalf("open commit c31d7f2 diff: %v", err)
	}
	tt.Frame()
	tabViewA, _ = tt.AccessByRole(ui.RoleTab, "view.go · Diff (b74e91a)")
	tt.ClickAt(tabViewA.Bounds.X+tabViewA.Bounds.W/2, tabViewA.Bounds.Y+tabViewA.Bounds.H/2)
	tt.Frame()
	if tt.HasText("该文件当前没有可展示的 Diff") || !hasAccessSubstr("PreserveLayout") {
		t.Fatal("Commit A view.go diff tab lost its content after selecting unrelated commit c31d7f2")
	}
}

func TestWorkbenchB1SessionTabReconciliationAndEmptyPlaceholder(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Archive a sibling session in a shared worktree -> its bound B1 tab is removed and active tab stays valid.
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("select sibling session in shared worktree: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); !ok {
		t.Fatal("expected sibling B1 tab before archiving")
	}
	sessRow, ok := tt.Find("本地构建与单测终端")
	if !ok {
		t.Fatal("missing A2 row for 本地构建与单测终端")
	}
	tt.RightClickAt(sessRow.X+24, sessRow.Y+sessRow.H/2)
	tt.Advance(200 * time.Millisecond)
	archItem, ok := tt.AccessByRole(ui.RoleMenuItem, "归档")
	if !ok {
		t.Fatal("missing 归档 menu item on session context menu")
	}
	tt.ClickAt(archItem.Bounds.X+archItem.Bounds.W/2, archItem.Bounds.Y+archItem.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	// Return to the surviving session in the shared worktree and confirm the archived tab was reconciled out.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("select surviving shared worktree session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); ok {
		t.Fatal("archived session bound B1 tab was not reconciled out of shared worktree")
	}
	survTab, ok := tt.AccessByRole(ui.RoleTab, "异源审阅与回归检查")
	if !ok || !survTab.Selected {
		t.Fatalf("expected surviving sibling tab active: ok=%v selected=%v", ok, survTab.Selected)
	}

	// 2. Empty worktree starts with sess-empty placeholder; creating first real session removes it cleanly.
	wtRow, ok := tt.Find("chore/sandbox")
	if !ok {
		t.Fatal("missing empty worktree chore/sandbox")
	}
	tt.Move(wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2)
	tt.Frame()
	openWTBtn, ok := tt.Find("打开现场 · chore/sandbox")
	if !ok {
		t.Fatal("missing 打开现场 · chore/sandbox tail action")
	}
	tt.ClickAt(openWTBtn.X+openWTBtn.W/2, openWTBtn.Y+openWTBtn.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "chore/sandbox"); !ok {
		t.Fatal("expected empty worktree placeholder tab chore/sandbox")
	}
	tt.Move(wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2)
	tt.Frame()
	newBtn, ok := tt.Find("新建会话 · chore/sandbox")
	if !ok {
		t.Fatal("missing 新建会话 · chore/sandbox tail action")
	}
	tt.ClickAt(newBtn.X+newBtn.W/2, newBtn.Y+newBtn.H/2)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "chore/sandbox"); ok {
		t.Fatal("sess-empty placeholder tab should be removed once the first real session is created")
	}
	newTab, ok := tt.AccessByRole(ui.RoleTab, "新会话 #1")
	if !ok || !newTab.Selected {
		t.Fatalf("expected newly created session tab 新会话 #1 active: ok=%v selected=%v", ok, newTab.Selected)
	}
}

func TestWorkbenchB1ReopenClosedSessionTabByClickingSelectedA2Row(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Select the second (closable) sibling in shared worktree feat/nav-bar.
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("select sibling session: %v", err)
	}
	tt.Frame()
	// Open a file tab at the tail so closing index 1 falls back to the file tab (leaving A2 on that session).
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开"); err != nil {
		t.Fatalf("promote file tab: %v", err)
	}
	tt.Frame()
	sibTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok {
		t.Fatal("missing 本地构建与单测终端 tab")
	}
	tt.ClickAt(sibTab.Bounds.X+sibTab.Bounds.W/2, sibTab.Bounds.Y+sibTab.Bounds.H/2)
	tt.Frame()

	if err := tt.Click("关闭本地构建与单测终端"); err != nil {
		t.Fatalf("close active bound session tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); ok {
		t.Fatal("expected 本地构建与单测终端 tab closed")
	}

	// Clicking the already-selected A2 row must re-add and activate its bound B1 session tab.
	a2Row, ok := tt.AccessByRole(ui.RoleTreeItem, "本地构建与单测终端")
	if !ok {
		// Fall back to visual text rect in A2 sidebar.
		rect, found := tt.Find("本地构建与单测终端")
		if !found {
			t.Fatal("missing A2 row for 本地构建与单测终端")
		}
		tt.ClickAt(rect.X+24, rect.Y+rect.H/2)
	} else {
		tt.ClickAt(a2Row.Bounds.X+24, a2Row.Bounds.Y+a2Row.Bounds.H/2)
	}
	tt.Frame()
	reopened, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok || !reopened.Selected {
		t.Fatalf("clicking already-selected A2 row did not reopen and activate B1 tab: ok=%v selected=%v", ok, reopened.Selected)
	}
}

func TestWorkbenchB1RetireScopesOnPermanentDeletion(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Seed a B1 scope for an isolated session, add a local tab, then permanently delete it via context menu.
	if err := tt.Click("纯黑主题对比度复核"); err != nil {
		t.Fatalf("select 纯黑主题对比度复核: %v", err)
	}
	tt.Frame()
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("add local tab on session scope: %v", err)
	}
	tt.Frame()
	sessRect, ok := tt.Find("纯黑主题对比度复核")
	if !ok {
		t.Fatal("missing A2 row 纯黑主题对比度复核")
	}
	tt.RightClickAt(sessRect.X+24, sessRect.Y+sessRect.H/2)
	tt.Advance(200 * time.Millisecond)
	delItem, ok := tt.AccessByRole(ui.RoleMenuItem, "长按删除")
	if !ok {
		t.Fatal("missing 长按删除 action in session context menu")
	}
	dx, dy := delItem.Bounds.X+delItem.Bounds.W/2, delItem.Bounds.Y+delItem.Bounds.H/2
	tt.Move(dx, dy)
	tt.Press(dx, dy)
	tt.Advance(700 * time.Millisecond)
	tt.Release(dx, dy)
	tt.Frame()
	tt.Frame()
	if tt.HasText("纯黑主题对比度复核") {
		t.Fatal("permanently deleted session still visible")
	}

	// Seed a B1 scope for clean empty worktree chore/sandbox, add a local tab, then permanently remove the worktree.
	wtRect, ok := tt.Find("chore/sandbox")
	if !ok {
		t.Fatal("missing chore/sandbox row")
	}
	tt.Move(wtRect.X+wtRect.W/2, wtRect.Y+wtRect.H/2)
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · chore/sandbox")
	if !ok {
		t.Fatal("missing 打开现场 · chore/sandbox tail action")
	}
	tt.ClickAt(openWT.X+openWT.W/2, openWT.Y+openWT.H/2)
	tt.Frame()
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("add local tab on worktree scope: %v", err)
	}
	tt.Frame()
	wtRect, ok = tt.Find("chore/sandbox")
	if !ok {
		t.Fatal("missing chore/sandbox row before removal")
	}
	tt.RightClickAt(wtRect.X+wtRect.W/2, wtRect.Y+wtRect.H/2)
	tt.Advance(200 * time.Millisecond)
	remItem, ok := tt.AccessByRole(ui.RoleMenuItem, "长按移除")
	if !ok {
		t.Fatal("missing 长按移除 action in worktree context menu")
	}
	rx, ry := remItem.Bounds.X+remItem.Bounds.W/2, remItem.Bounds.Y+remItem.Bounds.H/2
	tt.Move(rx, ry)
	tt.Press(rx, ry)
	tt.Advance(700 * time.Millisecond)
	tt.Release(rx, ry)
	tt.Frame()
	tt.Frame()
	if tt.HasText("chore/sandbox") {
		t.Fatal("removed worktree chore/sandbox still visible")
	}

	// Remaining sessions stay healthy when re-visited.
	if err := tt.Click("桌面壳层与侧栏装配"); err != nil {
		t.Fatalf("revisit surviving session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok {
		t.Fatal("surviving session tab did not render cleanly after scope retirements")
	}
}

func TestWorkbenchB1ImageTabSwitchClosesLightbox(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Promote diagram.svg into a B1 image tab.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if err := tt.Click("显示或隐藏文件树"); err == nil {
		tt.Frame()
	}
	if err := tt.Click("diagram.svg"); err != nil {
		t.Fatalf("select diagram.svg in FilesPanel: %v", err)
	}
	tt.Frame()
	if err := tt.Click("在主标签打开"); err != nil {
		t.Fatalf("promote diagram.svg into B1 tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("expected diagram.svg B1 tab")
	}

	// Open the imageViewer lightbox by clicking the thumbnail button.
	thumbBtn, ok := tt.AccessByRole(ui.RoleButton, "放大查看：diagram.svg")
	if !ok {
		t.Fatal("missing imageViewer thumbnail button for diagram.svg")
	}
	tt.ClickAt(thumbBtn.Bounds.X+thumbBtn.Bounds.W/2, thumbBtn.Bounds.Y+thumbBtn.Bounds.H/2)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); !open {
		t.Fatal("expected diagram.svg lightbox dialog to open")
	}

	// Dismissing the lightbox and switching away/back keeps it closed (same-scope programmatic,
	// between-frame tab switch, and cross-scope transitions while open are covered by
	// TestSetActiveB1TabClosesImageViewerLightbox in package workbench).
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("Escape did not dismiss diagram.svg lightbox")
	}
	sessTab, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing session B1 tab")
	}
	tt.ClickAt(sessTab.Bounds.X+sessTab.Bounds.W/2, sessTab.Bounds.Y+sessTab.Bounds.H/2)
	tt.Frame()
	imgTab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg")
	if !ok {
		t.Fatal("missing diagram.svg tab when switching back")
	}
	tt.ClickAt(imgTab.Bounds.X+imgTab.Bounds.W/2, imgTab.Bounds.Y+imgTab.Bounds.H/2)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox dialog auto-reopened when returning to image tab")
	}
}
