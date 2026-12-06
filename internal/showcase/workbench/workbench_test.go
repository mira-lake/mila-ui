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

	// Main workspace and tool pane stay empty at this stage (no composer text field or tab strip mounted at rest).
	if fields := collectAccessRoles(tt.AccessAll(), ui.RoleTextField); len(fields) > 0 {
		t.Fatalf("unexpected text fields mounted at rest: %v", fields)
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) > 0 {
		t.Fatalf("unexpected tab lists mounted at rest: %v", tabLists)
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

	// Switch to Files empty shell, then drag Tool divider past 650 DIP (unlocked from old 560 cap) -> enters two-column shell.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if !tt.HasText("文件（空壳）") {
		t.Fatal("narrow Files shell did not render")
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
	if !tt.HasText("文件正文区（空壳）") || !tt.HasText("目录树（空壳）") {
		t.Fatal("dragging C1 wide did not unlock past old cap and show two-column file shell")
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

		tabs := []string{"会话信息", "Git", "变更", "产物", "文件"}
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
		if !tt.HasText("文件（空壳）") {
			t.Fatal("activating focused 文件 tab via Enter did not switch C1 panel")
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
