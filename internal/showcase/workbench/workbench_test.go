package workbench_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func collectAccessRoles(nodes []ui.AccessInfo, role ui.AccessRole) []string {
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

// Send separate pointer events so the divider can capture and resize before release.
func dragWorkbenchDivider(tt *ui.Tester, divider ui.Rect, dx float32) {
	p := divider.Center()
	tt.Press(p, 0)
	p.X += dx
	tt.MoveTo(p)
	tt.Release(p)
}

func TestWorkbenchShellAndNavigationInteractions(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	if wb.DragCollapse() {
		t.Fatal("DragCollapse must default to false")
	}

	mode := ui.NewSignal(theme.AppearanceDark)
	minimized := 0
	maximized := ui.NewSignal(false)
	maxToggles := 0
	exited := 0
	host := workbench.Host{
		OnMinimize: func() { minimized++ },
		OnToggleMaximize: func() {
			maxToggles++
			maximized.Set(!maximized.Peek())
		},
		IsMaximized: maximized.Get,
		OnExit:      func() { exited++ },
	}

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(mode)
		wb.View(host)
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Render cleanly across Light, Dark, and OLED appearances.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
	}

	// Main workspace mounts the single workspace tab strip and active session composer at rest.
	if fields := collectAccessRoles(tt.AccessAll(), ui.RoleTextField); len(fields) != 1 || fields[0] != "消息输入框" {
		t.Fatalf("expected single active session composer text field at rest, got: %v", fields)
	}
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 1 || tabLists[0] != "Workspace 标签页" {
		t.Fatalf("expected single workspace tab list at rest, got: %v", tabLists)
	}

	// Navigation rail exposes global destinations, usage entry, and live quota pool rail.
	for _, label := range []string{"收起侧边栏", "主页", "任务", "自动化", "扩展", "用量", "设置"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
			t.Fatalf("missing rail button %q", label)
		}
	}
	// Usage button sits beneath the quota pools and above the bottom footer divider,
	// while Settings and Archived align vertically on the same footer midline.
	lastPool, poolFound := tt.Find("Gemini")
	usageBtn, okU := tt.AccessByRole(ui.RoleButton, "用量")
	settingsBtn, okS := tt.AccessByRole(ui.RoleButton, "设置")
	archivedBtn, okA := tt.AccessByRole(ui.RoleButton, "已归档")
	footerSep, okSep := tt.AccessByRole(ui.RoleSeparator, "")
	if !poolFound || !okU || !okS || !okA || !okSep {
		t.Fatalf("missing footer geometry nodes: lastPool=%v usage=%v settings=%v archived=%v sep=%v", poolFound, okU, okS, okA, okSep)
	}
	if usageBtn.Bounds.Y < lastPool.Y+lastPool.H || usageBtn.Bounds.Y+usageBtn.Bounds.H > footerSep.Bounds.Y {
		t.Fatalf("usage button not placed between quota pools and bottom divider: lastPool=%+v usage=%+v sep=%+v", lastPool, usageBtn.Bounds, footerSep.Bounds)
	}
	settingsMidY := settingsBtn.Bounds.Y + settingsBtn.Bounds.H/2
	archivedMidY := archivedBtn.Bounds.Y + archivedBtn.Bounds.H/2
	if math.Abs(float64(settingsMidY-archivedMidY)) > 0.5 {
		t.Fatalf("rail settings and sidebar archived footer vertical centers misaligned: settings=%.1f archived=%.1f", settingsMidY, archivedMidY)
	}
	// Verify the rail and sidebar bottom horizontal dividers paint on the exact same pixel row.
	img := tt.Image()
	sepY := int(footerSep.Bounds.Y)
	if railPx, sidebarPx := img.RGBAAt(25, sepY), img.RGBAAt(120, sepY); railPx != sidebarPx {
		t.Fatalf("rail and sidebar bottom divider pixels differ at y=%d: rail=%v sidebar=%v", sepY, railPx, sidebarPx)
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
	if !tt.HasText("MilaCode") || !tt.HasText("Bot") || !tt.HasText("Bot 1") || !tt.HasText("项目") {
		t.Fatal("navigation sidebar missing expected brand logo, bot section, or project section labels")
	}
	if tt.HasText("新会话") {
		t.Fatal("duplicate standalone 新会话 row should be removed")
	}
	// Collapsing Bot and Projects hides their rows and shows persistent counts; clicking again restores them.
	if err := tt.Click("Bot"); err != nil {
		t.Fatalf("collapse Bot section: %v", err)
	}
	tt.Frame()
	if tt.HasText("Bot 1") {
		t.Fatal("collapsing Bot section did not hide Bot placeholder rows")
	}
	if err := tt.Click("Bot"); err != nil {
		t.Fatalf("expand Bot section: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Bot 1") {
		t.Fatal("re-expanding Bot section did not restore Bot 1")
	}
	if err := tt.Click("项目"); err != nil {
		t.Fatalf("collapse Projects section: %v", err)
	}
	tt.Frame()
	if _, stillOpen := tt.AccessByRole(ui.RoleTreeItem, "studio-app"); stillOpen {
		t.Fatal("collapsing Projects section did not hide project tree rows")
	}
	if err := tt.Click("项目"); err != nil {
		t.Fatalf("expand Projects section: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "studio-app"); !ok {
		t.Fatal("re-expanding Projects section did not restore studio-app tree row")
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
	tt.ClickAt(sessTab.Bounds.Center())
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

	// Clicking the project section bar's "新建会话" button opens the honeycomb New Session launch canvas without inserting any premature empty row.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("click new session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); !ok {
		t.Fatal("clicking 新建会话 did not open New Session launch canvas")
	}
	if tt.HasText("新会话 #1") {
		t.Fatal("opening New Session must not insert a premature empty session row")
	}

	// Ctrl+N while AttentionOnly is active exits Priority mode so the sidebar stays visible and opens New Session without inserting any row until submit.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("re-enable attention bell: %v", err)
	}
	tt.Frame()
	if !tt.HasText("待关注 · 3") {
		t.Fatal("attention bell did not re-activate before Ctrl+N test")
	}
	tt.Key(ui.Ctrl, ui.KeyN)
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); !tt.HasText("项目") || !ok {
		t.Fatal("Ctrl+N while in Priority mode did not exit AttentionOnly and open New Session launch canvas")
	}
	if tt.HasText("新会话 #1") || tt.HasText("新会话 #2") {
		t.Fatal("Ctrl+N must not insert a premature session row before submission")
	}
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus launch composer: %v", err)
	}
	tt.Type("验证新会话首轮提交")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("验证新会话首轮提交") {
		t.Fatal("submitting from New Session launch canvas did not create the real session row")
	}
	if _, ok := tt.Find("新会话输入框"); ok {
		t.Fatal("New Session launch canvas did not hand off to the active session after submit")
	}

	// The demo exposes the worktree actions while retaining checkout guards.
	wtBox, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing seeded worktree row feat/nav-bar")
	}
	tt.RightClickAt(wtBox.Center())
	tt.Advance(200 * time.Millisecond)
	for _, label := range []string{"查看 Diff", "打开终端", "PR #142", "交给 AI 收口 / 处理冲突", "重命名分支"} {
		if item, ok := tt.AccessByRole(ui.RoleMenuItem, label); !ok || item.Disabled {
			t.Fatalf("expected enabled action %q on feat/nav-bar, found=%v disabled=%v", label, ok, item.Disabled)
		}
	}
	if item, ok := tt.AccessByRole(ui.RoleMenuItem, "长按移除"); !ok || !item.Disabled {
		t.Fatal("active checkout should still be protected")
	}
	copyItem, ok := tt.AccessByRole(ui.RoleMenuItem, "复制路径")
	if !ok || copyItem.Disabled {
		t.Fatalf("worktree CopyPath action: ok=%v disabled=%v, want (true, false)", ok, copyItem.Disabled)
	}
	tt.ClickAt(copyItem.Bounds.Center())
	tt.Frame()
	if got := tt.Clipboard(); got != "~/worktrees/studio-app/nav-bar" {
		t.Fatalf("CopyPath clipboard = %q, want ~/worktrees/studio-app/nav-bar", got)
	}

	// Right-clicking a session row opens the shared SessionActionMenu.
	sessBox, ok := tt.Find("桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing seeded session row")
	}
	tt.RightClickAt(sessBox.Center())
	tt.Advance(200 * time.Millisecond)
	for _, label := range []string{"会话标记", "Pin 会话", "重命名", "移到项目", "切换工作目录", "附加目录", "Fork 会话", "会话原生偏好", "原生队列", "导出会话", "接回会话", "释放运行资源", "归档会话", "长按删除", "会话详情"} {
		if item, ok := tt.AccessByRole(ui.RoleMenuItem, label); !ok || item.Disabled {
			t.Fatalf("missing enabled session command %q", label)
		}
	}
	if !tt.HasText("Codex · studio-app") {
		t.Fatal("missing provider and project in the session menu header")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Opening pool A then quickly opening pool B within 650ms settles both refreshes.
	openA, ok := tt.Find("Codex")
	if !ok {
		t.Fatal("missing first quota pool in navigation rail")
	}
	tt.ClickAt(openA.Center())
	tt.Advance(150 * time.Millisecond)
	openB, ok := tt.Find("Claude")
	if !ok {
		t.Fatal("missing second quota pool in navigation rail")
	}
	tt.ClickAt(openB.Center())
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("刚刚刷新") {
		t.Fatal("second pool did not settle refresh timestamp")
	}
	tt.ClickAt(openA.Center())
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("刚刚刷新") {
		t.Fatal("first pool lost its settled refresh after opening the second pool")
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
	if maxToggles != 1 || !maximized.Peek() {
		t.Fatalf("maximize state = (%d, %v), want (1, true)", maxToggles, maximized.Peek())
	}
	if _, ok := tt.Find("还原"); !ok {
		t.Fatal("maximized host did not switch button label to 还原")
	}
	if err := tt.Click("还原"); err != nil {
		t.Fatalf("click restore: %v", err)
	}
	tt.Frame()
	if maxToggles != 2 || maximized.Peek() {
		t.Fatalf("restore state = (%d, %v), want (2, false)", maxToggles, maximized.Peek())
	}

	// A second button can take capture on a different caption button.
	// Releasing the primary there must not dispatch either action.
	minBtn, minOK := tt.AccessByRole(ui.RoleButton, "最小化")
	maxBtn, maxOK := tt.AccessByRole(ui.RoleButton, "最大化")
	if !minOK || !maxOK || minBtn.Bounds.Empty() || maxBtn.Bounds.Empty() {
		t.Fatal("missing caption buttons after restore")
	}
	for _, button := range []int{1, 2} {
		from, to := minBtn.Bounds.Center(), maxBtn.Bounds.Center()
		tt.Press(from, 0)
		tt.PressButton(to, button, 1)
		tt.Release(to)
		tt.ReleaseButton(to, button)
		if minimized != 1 || maxToggles != 2 || maximized.Peek() || exited != 0 {
			t.Errorf("caption capture stolen by button %d: minimized=%d toggles=%d maximized=%v exited=%d",
				button, minimized, maxToggles, maximized.Peek(), exited)
		}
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
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{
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
		if !node.Disabled || node.Bounds.Empty() {
			t.Fatalf("expected visible disabled caption button %q with no host callback: %+v", label, node)
		}
		tt.ClickAt(node.Bounds.Center())
		if exited != 0 {
			t.Fatalf("disabled caption button %q invoked Close", label)
		}
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tt.Frame()
	if exited != 1 {
		t.Fatalf("Close callback count = %d, want 1", exited)
	}
	wb.Close()
	tt.Frame()
	if workbench.WorkbenchPending(tt) {
		t.Fatalf("caption window still active after Close: frame=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func clickPopUpButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RolePopUpButton, name)
	if !ok {
		t.Fatalf("missing popup button %q", name)
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
}

func clickOptionMatching(t *testing.T, tt *ui.Tester, substr string) {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleListItem && n.Selectable && !n.Disabled && !n.Bounds.Empty() && strings.Contains(n.Name, substr) {
			tt.ClickAt(n.Bounds.Center())
			tt.Frame()
			return
		}
	}
	t.Fatalf("missing popup option matching %q; options=%v", substr, collectAccessRoles(tt.AccessAll(), ui.RoleListItem))
}

func clickEnabledButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == name && !n.Disabled && !n.Bounds.Empty() {
			tt.ClickAt(n.Bounds.Center())
			tt.Frame()
			return
		}
	}
	t.Fatalf("missing enabled button %q", name)
}

func TestWorkbenchNewSessionCLIModeEmptyEnterAndFullBleedViewport(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	mode := ui.NewSignal(theme.AppearanceLight)
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(mode)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open New Session from Project tail '+' on docs-site.
	projRow, ok := tt.Find("docs-site")
	if !ok {
		t.Fatal("missing docs-site project row in sidebar")
	}
	tt.MoveTo(projRow.Center())
	tt.Frame()
	projTail, ok := tt.Find("新建会话 · docs-site")
	if !ok {
		t.Fatal("missing project tail action 新建会话 · docs-site")
	}
	tt.ClickAt(projTail.Center())
	tt.Frame()

	// Verify distinct rendered pixels across Light, Dark, and Pure Black OLED on resting Honeycomb Launch Stage.
	launchSnaps := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		launchSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(launchSnaps[theme.AppearanceLight], launchSnaps[theme.AppearanceDark]) ||
		bytes.Equal(launchSnaps[theme.AppearanceDark], launchSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct pixels across Light, Dark, and OLED Black on Honeycomb launch canvas")
	}
	mode.Set(theme.AppearanceDark)
	tt.Frame()

	// In Chat mode with empty draft, Send button starts disabled.
	chatSend, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || !chatSend.Disabled {
		t.Fatalf("expected disabled Send button in Chat launch mode with empty draft: ok=%v disabled=%v", ok, chatSend.Disabled)
	}

	// Switch launch mode toggle to CLI: integrated chevron menu stays at exact same X (zero layout jump) while Composer model picker remains visible.
	chatBefore, okChatBefore := tt.AccessByRole(ui.RoleRadio, "对话")
	cliMenuBefore, okMenuBefore := tt.AccessByRole(ui.RoleMenuButton, "CLI 运行模式")
	cliToggle, ok := tt.AccessByRole(ui.RoleRadio, "CLI")
	if !ok || !okChatBefore || !okMenuBefore {
		t.Fatalf("missing [对话|CLI ▾] controls: cli=%v chat=%v menu=%v", ok, okChatBefore, okMenuBefore)
	}
	tt.ClickAt(cliToggle.Bounds.Center())
	tt.Frame()

	chatAfter, okChatAfter := tt.AccessByRole(ui.RoleRadio, "对话")
	cliMenuAfter, okMenuAfter := tt.AccessByRole(ui.RoleMenuButton, "CLI 运行模式")
	if !okChatAfter || !okMenuAfter {
		t.Fatalf("missing [对话|CLI]▾ controls after switching to CLI: chat=%v menu=%v", okChatAfter, okMenuAfter)
	}
	if math.Abs(float64(chatAfter.Bounds.X-chatBefore.Bounds.X)) > 0.5 ||
		math.Abs(float64(cliMenuAfter.Bounds.X-cliMenuBefore.Bounds.X)) > 0.5 {
		t.Fatalf("[对话|CLI]▾ jumped horizontally on toggle: chat %.1f->%.1f menu %.1f->%.1f",
			chatBefore.Bounds.X, chatAfter.Bounds.X, cliMenuBefore.Bounds.X, cliMenuAfter.Bounds.X)
	}
	if !tt.HasText("GPT-6.2 Sol") {
		t.Fatal("Agent CLI launch mode must keep composer provider/model selector visible")
	}
	cliSend, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || cliSend.Disabled {
		t.Fatalf("expected enabled Send button in CLI launch mode with empty draft (AllowEmptySubmit): ok=%v disabled=%v", ok, cliSend.Disabled)
	}

	// Submitting an empty command uses the selected provider and model.
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus CLI launch composer: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	if _, ok := tt.Find("新会话输入框"); ok {
		t.Fatal("empty Enter in CLI launch mode did not transition into CLI viewport")
	}
	cliTab, ok := tt.AccessByRole(ui.RoleTab, "Codex CLI · node-west")
	if !ok || !cliTab.Selected {
		t.Fatalf("expected active CLI session tab for the selected provider: ok=%v selected=%v", ok, cliTab.Selected)
	}
	if !tt.HasText("MilaCode CLI · Codex CLI (codex)") || !tt.HasText("GPT-6.2 Sol") || !tt.HasText("~/workspaces/docs-site") {
		t.Fatalf("full-bleed Agent CLI viewport missing expected banner, model metadata, or directory; texts=%v", tt.Texts())
	}
	if _, hasChatComposer := tt.AccessByRole(ui.RoleTextField, "消息输入框"); hasChatComposer {
		t.Fatal("full-bleed CLI viewport must not render a bottom chat composer")
	}
	if tt.HasText("输入指令，或按 @ 引用文件、/ 调用命令…") {
		t.Fatal("full-bleed CLI viewport must not render chat placeholder")
	}

	// Interactive inline terminal command input appends output cleanly.
	if err := tt.Click("终端指令"); err != nil {
		t.Fatalf("focus CLI terminal input: %v", err)
	}
	tt.Type("pwd")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("$ pwd") {
		t.Fatalf("CLI terminal input did not echo submitted command; texts=%v", tt.Texts())
	}

	// Verify CLI viewport also renders cleanly across Light, Dark, and Pure Black OLED.
	cliSnaps := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		cliSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(cliSnaps[theme.AppearanceLight], cliSnaps[theme.AppearanceDark]) ||
		bytes.Equal(cliSnaps[theme.AppearanceDark], cliSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct pixels across Light, Dark, and OLED Black on full-bleed CLI viewport")
	}

	// Switching providers before the first launch on node-b materializes the project,
	// carries the chosen model, and echoes the initial command.
	mode.Set(theme.AppearanceDark)
	tt.Frame()
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("reopen New Session for model-driven Agent CLI launch: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "node-b")
	if err := tt.Click("GPT-6.2 Sol"); err != nil {
		t.Fatalf("open composer execution picker in Agent CLI mode: %v", err)
	}
	tt.Frame()
	var providerRect ui.Rect
	foundProvider := false
	for _, n := range tt.AccessAll() {
		if n.Name == "Claude" && n.Bounds.X > 100 {
			providerRect = n.Bounds
			foundProvider = true
			break
		}
	}
	if !foundProvider {
		t.Fatal("missing second provider button in the execution picker")
	}
	tt.ClickAt(providerRect.Center())
	tt.Frame()
	clickOptionMatching(t, tt, "Claude Opus 5.5")
	// Dismiss the execution picker popover before typing into the launch prompt.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus CLI composer for initial command: %v", err)
	}
	tt.Type("git status")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	cmdTab, ok := tt.AccessByRole(ui.RoleTab, "git status")
	if !ok || !cmdTab.Selected {
		t.Fatalf("expected active CLI session tab titled from initial command: ok=%v selected=%v", ok, cmdTab.Selected)
	}
	if !tt.HasText("MilaCode CLI · Claude Code (claude)") || !tt.HasText("Opus 5.5") || !tt.HasText("$ git status") || !tt.HasText("node-b") {
		t.Fatalf("CLI viewport missing provider banner, model label, node-b badge, or echoed initial command; texts=%v", tt.Texts())
	}

	// Reopening New Session on docs-site now shows node-b as materialized (zero auto-clone caption when node-b is selected).
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("reopen New Session to verify node-b materialization: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "node-b")
	if tt.HasText("首次在 node-b 启动时将自动拉取") {
		t.Fatal("materialized node-b should no longer show first-launch auto-clone caption")
	}

	// Switching CLI mode via integrated chevron menu from Chat mode directly activates CLI/Shell, updates label, and keeps constant width (zero jump).
	if err := tt.Click("对话"); err != nil {
		t.Fatalf("switch back to Chat before testing chevron direct CLI switch: %v", err)
	}
	tt.Frame()
	groupBeforeRename, _ := tt.AccessByRole(ui.RoleRadioGroup, "启动方式")
	cliMenuTrigger, ok := tt.AccessByRole(ui.RoleMenuButton, "CLI 运行模式")
	if !ok {
		t.Fatal("missing integrated CLI 运行模式 menu button")
	}
	tt.ClickAt(cliMenuTrigger.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Shell"); err != nil {
		t.Fatalf("select Shell from CLI mode menu: %v", err)
	}
	tt.Frame()
	groupAfterRename, _ := tt.AccessByRole(ui.RoleRadioGroup, "启动方式")
	if math.Abs(float64(groupAfterRename.Bounds.W-groupBeforeRename.Bounds.W)) > 0.5 ||
		math.Abs(float64(groupAfterRename.Bounds.X-groupBeforeRename.Bounds.X)) > 0.5 {
		t.Fatalf("integrated segmented drifted on label rename: before=%+v after=%+v", groupBeforeRename.Bounds, groupAfterRename.Bounds)
	}
	if shellRadio, ok := tt.AccessByRole(ui.RoleRadio, "Shell"); !ok || !shellRadio.Checked {
		t.Fatalf("expected segmented CLI option to display checked Shell label: ok=%v checked=%v", ok, shellRadio.Checked)
	}
	if tt.HasText("Opus 5.5") || tt.HasText("GPT-6.2 Sol") {
		t.Fatal("Plain shell CLI launch mode must hide composer model selector")
	}
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus plain shell launch composer: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	shellTab, ok := tt.AccessByRole(ui.RoleTab, "纯终端 Shell · node-b")
	if !ok || !shellTab.Selected {
		t.Fatalf("expected active plain shell tab 纯终端 Shell · node-b: ok=%v selected=%v", ok, shellTab.Selected)
	}
	if !tt.HasText("MilaCode CLI · 纯终端 Shell (zsh)") {
		t.Fatalf("plain shell viewport missing expected zsh banner; texts=%v", tt.Texts())
	}
	if tt.HasText("Opus 5.5") || tt.HasText("model:") {
		t.Fatalf("plain shell viewport must not display AI model metadata; texts=%v", tt.Texts())
	}
}

func TestWorkbenchDefaultA2WidthAnd1440B1CompanionDocking(t *testing.T) {
	s := workbench.New()
	defer s.Close()
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Default sidebar starts at 280 DIP (Navigation divider centered around 44 + 280 = 324 DIP).
	navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
	if !ok {
		t.Fatal("missing Navigation divider")
	}
	navCenter := navDiv.Bounds.X + navDiv.Bounds.W/2
	if navCenter < 322 || navCenter > 326 {
		t.Fatalf("Navigation divider center = %.1f, want ~324 (44 rail + 280 sidebar)", navCenter)
	}

	// With both side panes open, the workspace has about 776 DIP. Below
	// 880 DIP the companion uses an overlay to leave room for the composer.
	if _, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); docked {
		t.Fatal("expected companion panel to stay undocked at 1440x900 when sidebar and inspector are both open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay"); !ok {
		t.Fatal("expected narrow-mode companion overlay toggle at 1440x900")
	}
	composerInput, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("missing Message composer")
	}
	if composerInput.Bounds.W < 640 {
		t.Fatalf("expected spacious composer at 1440x900 with companion undocked, got width=%.1f", composerInput.Bounds.W)
	}

	// Closing the inspector restores enough space for the companion to dock.
	tt.Key(ui.Ctrl, ui.KeyJ)
	tt.Frame()
	tt.Frame()
	if _, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !docked {
		t.Fatal("expected companion panel to auto-dock once inspector collapses at 1440x900")
	}
}
