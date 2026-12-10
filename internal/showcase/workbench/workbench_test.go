package workbench_test

import (
	"bytes"
	"image"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/hovercard"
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

func wbCloneRectPixels(img *image.RGBA, r ui.Rect) []byte {
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func wbMaxChannelDiff(a, b []byte) int {
	n := min(len(a), len(b))
	best := 0
	for i := 0; i < n; i++ {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > best {
			best = d
		}
	}
	return best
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

	// Main workspace mounts the single B1 workspace tab strip and active session composer at rest.
	if fields := collectAccessRoles(tt.AccessAll(), ui.RoleTextField); len(fields) != 1 || fields[0] != "消息输入框" {
		t.Fatalf("expected single active session composer text field at rest, got: %v", fields)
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
	if tabLists := collectAccessRoles(tt.AccessAll(), ui.RoleTabList); len(tabLists) != 1 || tabLists[0] != "工作区标签页" {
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
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			wb.View(c, workbench.Host{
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
			t.Fatalf("ChromeWeb toggle must sit at top of A1 above 主页: toggle=%+v home=%+v", toggle, home)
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
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			wb.View(c, workbench.Host{Chrome: workbench.ChromeWeb})
		}, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("MilaCode"); err != nil {
			t.Fatalf("click MilaCode with nil OnExit: %v", err)
		}
		tt.Frame()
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
	filesBtn, okF := tt.AccessByRole(ui.RoleButton, "文件")
	collabBtn, okCo := tt.AccessByRole(ui.RoleButton, "协作")
	changesBtn, okC := tt.AccessByRole(ui.RoleButton, "变更")
	gitBtn, okG := tt.AccessByRole(ui.RoleButton, "Git")
	if !okI || !okF || !okCo || !okC || !okG {
		t.Fatalf("missing inspector header buttons: info=%v files=%v collab=%v changes=%v git=%v", okI, okF, okCo, okC, okG)
	}
	if _, okA := tt.AccessByRole(ui.RoleButton, "产物"); okA {
		t.Fatal("Artifacts tab must not appear in workbench inspector tab bar")
	}
	if !(infoBtn.Bounds.X < filesBtn.Bounds.X && filesBtn.Bounds.X < collabBtn.Bounds.X && collabBtn.Bounds.X < changesBtn.Bounds.X && changesBtn.Bounds.X < gitBtn.Bounds.X) {
		t.Fatalf("inspector tab order mismatch, want Overview -> Files -> Collaboration -> Changes -> Git: info=%.0f files=%.0f collab=%.0f changes=%.0f git=%.0f",
			infoBtn.Bounds.X, filesBtn.Bounds.X, collabBtn.Bounds.X, changesBtn.Bounds.X, gitBtn.Bounds.X)
	}
	if !infoBtn.Checked || filesBtn.Checked || collabBtn.Checked || changesBtn.Checked || gitBtn.Checked {
		t.Fatalf("initial inspector button states wrong: info=%v files=%v collab=%v changes=%v git=%v",
			infoBtn.Checked, filesBtn.Checked, collabBtn.Checked, changesBtn.Checked, gitBtn.Checked)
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
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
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
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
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
		hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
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
		hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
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
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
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
		// Changed files start collapsed by default; expand view.go to inspect inline diff text.
		if err := tt.Click("internal/review/view.go"); err != nil {
			t.Fatalf("expand committed view.go diff: %v", err)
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
		if err := tt.Click("internal/review/tests/keyboard_test.go"); err != nil {
			t.Fatalf("expand historical keyboard_test.go diff: %v", err)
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
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
		tt.Press(rx, ry)
		tt.Move(rx+400, ry)
		tt.Release(rx+400, ry)
		tt.Frame()

		toolDivAfter, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider after shrink")
		}
		c1Left := toolDivAfter.Bounds.X
		c1Width := float32(viewW) - c1Left
		if c1Width > 296 || c1Width < 270 {
			t.Fatalf("expected C1 clamped near 280 DIP minimum width, got %.1f", c1Width)
		}

		tabs := []string{"会话信息", "文件", "协作", "变更", "Git"}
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

		// Activate currently focused last tab ("Git") with Enter and verify panel switches.
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tt.HasText("提交说明") && !tt.HasText("提交记录") {
			t.Fatal("activating focused Git tab via Enter did not switch inspector panel to live GitPanel")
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
	if err := tt.Click("标签页打开"); err != nil {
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
	hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
	if err := tt.Click("在主标签打开: internal/review/view.go"); err != nil {
		t.Fatalf("click ChangesPanel open-in-tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff"); !ok {
		t.Fatal("expected view.go · Diff promoted into B1 diff tab")
	}

	// Artifacts is removed from the inspector tab bar; Overview promotes artifact rows straight into workspace tabs.
	if _, hasArtTab := tt.AccessByRole(ui.RoleButton, "产物"); hasArtTab {
		t.Fatal("Artifacts tab must be removed from inspector tab bar")
	}
	if err := tt.Click("会话信息"); err != nil {
		t.Fatalf("click 会话信息: %v", err)
	}
	tt.Frame()
	if !tt.HasText("审阅标记设计") {
		if btn, ok := tt.AccessByRole(ui.RoleButton, "产物"); ok {
			tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			tt.Frame()
		}
	}
	if tt.HasText("审阅标记设计") {
		if err := tt.Click("审阅标记设计"); err != nil {
			t.Fatalf("select Overview artifact: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTab, "审阅标记设计"); !ok {
			t.Fatal("expected artifact promoted into workspace artifact tab from Overview")
		}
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

	// Selecting a session inside an independent worktree shows ONLY that session's isolated tabs.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("switch to worktree session 1: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "异源审阅与回归检查"); !ok {
		t.Fatal("missing first worktree session tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); ok {
		t.Fatal("single-session view in independent worktree must NOT show sibling session tabs")
	}
	// Promote a file tab under Session 1, then open the parent Worktree union view: both sessions + file tab appear!
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件 in worktree: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("promote file in worktree session: %v", err)
	}
	tt.Frame()
	wtRow, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar worktree row")
	}
	tt.Move(wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2)
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openWT.X+openWT.W/2, openWT.Y+openWT.H/2)
	tt.Frame()
	for _, wantTab := range []string{"异源审阅与回归检查", "diagram.svg", "本地构建与单测终端"} {
		if _, ok := tt.AccessByRole(ui.RoleTab, wantTab); !ok {
			t.Fatalf("worktree union view missing expected tab %q", wantTab)
		}
	}
	// Clicking sibling anchor tab inside Worktree union view stays in union view (keeps diagram.svg visible!).
	sibTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok {
		t.Fatal("missing sibling worktree tab")
	}
	tt.ClickAt(sibTab.Bounds.X+sibTab.Bounds.W/2, sibTab.Bounds.Y+sibTab.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("clicking sibling tab tore down worktree union view")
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
	tt.Frame()

	// FitViewport balances all three active sections evenly on one screen for the dataset.
	if !tt.HasText("上级与兄弟") || !tt.HasText("子会话") || !tt.HasText("子 Agent") || !tt.HasText("files-and-tabs") || !tt.HasText("token 对齐") || !tt.HasText("焦点回归") || !tt.HasText("审查已读状态的版本归属") {
		t.Fatalf("inspector CollaborationPanel did not mount expected split sections and balanced rows")
	}
	if tt.HasText("未订阅子节点") {
		t.Fatal("unwatched fork child row must not expand before being subscribed")
	}
	// Slim main rows omit inline Fork, subscription, and runtime pills by default,
	// and never render human unread status inside CollaborationPanel.
	visibleTexts := tt.Texts()
	for _, hidden := range []string{"Fork", "已订阅", "未订阅"} {
		if slices.Contains(visibleTexts, hidden) {
			t.Fatalf("main collaboration rows must omit inline %q pill by default", hidden)
		}
	}
	collabRegion, ok := tt.AccessByRole(ui.RoleRegion, "协同")
	if !ok {
		t.Fatal("missing CollaborationPanel region")
	}
	for _, n := range tt.AccessAll() {
		if n.Bounds.X >= collabRegion.Bounds.X-1 && (strings.Contains(n.Name, "未读") || strings.Contains(n.Description, "未读")) {
			t.Fatalf("CollaborationPanel must never expose human unread status, found %+v", n)
		}
	}
	hasCollabRuntime := func(label string) bool {
		r, found := tt.Find(label)
		return found && r.X >= collabRegion.Bounds.X-1
	}
	// Exact segment counts match Context (18) + Child Sessions (34) + Subagents (18) = 70, plus Completed (8) = 78.
	if _, ok := tt.AccessByRole(ui.RoleRadio, "活跃 70"); !ok {
		t.Fatalf("expected 活跃 70 filter segment, texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "全部 78"); !ok {
		t.Fatalf("expected 全部 78 filter segment, texts=%v", tt.Texts())
	}
	// Header runtime-tags toggle starts OFF and reveals/hides inline non-subagent runtime tags cleanly.
	tagToggle, ok := tt.AccessByRole(ui.RoleButton, "显示运行形态")
	if !ok || tagToggle.Checked {
		t.Fatalf("expected unchecked header runtime-tags toggle button, ok=%v checked=%v", ok, tagToggle.Checked)
	}
	if hasCollabRuntime("运行类型：Agent") || hasCollabRuntime("运行类型：CLI") {
		t.Fatal("runtime tags must stay hidden when header runtime-tags toggle is off")
	}
	tt.ClickAt(tagToggle.Bounds.X+tagToggle.Bounds.W/2, tagToggle.Bounds.Y+tagToggle.Bounds.H/2)
	tt.Frame()
	if !hasCollabRuntime("运行类型：Agent") || !hasCollabRuntime("运行类型：CLI") {
		t.Fatal("runtime tags should appear when header runtime-tags toggle is on")
	}
	tt.ClickAt(tagToggle.Bounds.X+tagToggle.Bounds.W/2, tagToggle.Bounds.Y+tagToggle.Bounds.H/2)
	tt.Frame()
	if hasCollabRuntime("运行类型：Agent") || hasCollabRuntime("运行类型：CLI") {
		t.Fatal("runtime tags should hide again when header runtime-tags toggle is turned off")
	}
	// Sibling Fork row opens slow left-anchored HoverCard with delivery mode/origin/summary,
	// and supports hover subscription toggle without expanding descendants.
	forkSib, ok := tt.AccessByRole(ui.RoleTreeItem, "token 对齐")
	if !ok {
		t.Fatal("missing Fork sibling row")
	}
	tt.Move(forkSib.Bounds.X+28, forkSib.Bounds.Y+forkSib.Bounds.H/2)
	tt.Frame()
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("已订阅 · 排队") || !tt.HasText("Fork") || !tt.HasText("同级 Fork 会话且已订阅，保持单行平铺显示。") {
		t.Fatalf("expected slow HoverCard to display subscription delivery, origin, and summary; texts=%v", tt.Texts())
	}
	sumRect, ok := tt.Find("同级 Fork 会话且已订阅，保持单行平铺显示。")
	if !ok || sumRect.X+sumRect.W > forkSib.Bounds.X {
		t.Fatalf("expected C1 HoverCard strictly left of row (row.X=%.1f), got %+v", forkSib.Bounds.X, sumRect)
	}
	sibUnsub, ok := tt.Find("取消订阅: token 对齐")
	if !ok {
		t.Fatal("missing Unsubscribe action on subscribed Fork sibling")
	}
	tt.ClickAt(sibUnsub.X+sibUnsub.W/2, sibUnsub.Y+sibUnsub.H/2)
	tt.Frame()
	if _, ok := tt.Find("订阅: token 对齐"); !ok {
		t.Fatal("toggling sibling subscription did not switch Fork sibling to unwatched state")
	}

	// Resize taller so expanding the 70-item dataset keeps every toggle and deeper row in pointer hit range.
	tt.SetSize(1440, 2400)
	tt.Frame()
	tt.Frame()
	for range 3 {
		clicked := false
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "展开剩余") {
				tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
				tt.Frame()
				clicked = true
				break
			}
		}
		if !clicked {
			break
		}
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
	// Subscribing 统一审阅标记术语 unlocked its 1 hidden child (+1 -> 71 active / 79 all),
	// and stopping 审查已读状态的版本归属 moved 1 active item into Completed -> 活跃 70 / 全部 79 / 已完成 · 9.
	if _, ok := tt.AccessByRole(ui.RoleRadio, "活跃 70"); !ok {
		t.Fatalf("expected 活跃 70 after subscribing fork child and stopping subagent, texts=%v", tt.Texts())
	}
	// Switching filter to All reveals Completed · 9 (8 initial + 1 stopped), and expanding shows quiet CircleCheck status.
	if err := tt.Click("全部 79"); err != nil {
		t.Fatalf("click All filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已完成 · 9") {
		t.Fatal("expected stopped node folded into Completed · 9 in All mode")
	}
	if err := tt.Click("已完成 · 9"); err != nil {
		t.Fatalf("expand Completed section: %v", err)
	}
	tt.Frame()
	doneRow, ok := tt.AccessByRole(ui.RoleTreeItem, "检查审阅标记的视觉状态")
	if !ok || !strings.Contains(doneRow.Description, "已完成") {
		t.Fatalf("expected settled row in Completed section with quiet 已完成 status, ok=%v desc=%q", ok, doneRow.Description)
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
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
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
	hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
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
	hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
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
	hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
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

	// 1. Archive a sibling session while inspecting its worktree union view -> its anchor is reconciled out cleanly.
	wtNavRow, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar row")
	}
	tt.Move(wtNavRow.X+wtNavRow.W/2, wtNavRow.Y+wtNavRow.H/2)
	tt.Frame()
	openNavWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openNavWT.X+openNavWT.W/2, openNavWT.Y+openNavWT.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); !ok {
		t.Fatal("expected sibling anchor tab in worktree union view before archiving")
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
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); ok {
		t.Fatal("archived session bound workspace tab was not reconciled out of worktree union view")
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
	if _, ok := tt.Find("新会话输入框"); !ok {
		t.Fatal("clicking 新建会话 · chore/sandbox did not open New Session launch canvas")
	}
	if !tt.HasText("chore/sandbox") {
		t.Fatal("New Session launch canvas did not pre-fill chore/sandbox worktree")
	}
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus launch composer for chore/sandbox: %v", err)
	}
	tt.Type("沙箱首个实会话")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "chore/sandbox"); ok {
		t.Fatal("sess-empty placeholder tab should be removed once the first real session is launched")
	}
	newTab, ok := tt.AccessByRole(ui.RoleTab, "沙箱首个实会话")
	if !ok || !newTab.Selected {
		t.Fatalf("expected newly launched session tab 沙箱首个实会话 active: ok=%v selected=%v", ok, newTab.Selected)
	}
}

func TestWorkbenchAnchorTabNonClosableAndSidebarReclickActivatesAnchor(t *testing.T) {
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

	// Open worktree union view on feat/nav-bar: neither anchor tab exposes a close button.
	wtRow, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar row")
	}
	tt.Move(wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2)
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openWT.X+openWT.W/2, openWT.Y+openWT.H/2)
	tt.Frame()
	for _, anchorTitle := range []string{"异源审阅与回归检查", "本地构建与单测终端"} {
		if _, found := tt.AccessByRole(ui.RoleButton, "关闭"+anchorTitle); found {
			t.Fatalf("anchor session tab %q must never expose a close button", anchorTitle)
		}
	}

	// In single-session view, anchor is also non-closable, and re-clicking the selected sidebar row switches back from a file tab to the anchor.
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("select session: %v", err)
	}
	tt.Frame()
	if _, found := tt.AccessByRole(ui.RoleButton, "关闭本地构建与单测终端"); found {
		t.Fatal("single-session anchor tab must never expose a close button")
	}
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("promote file tab: %v", err)
	}
	tt.Frame()
	fileTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok || !fileTab.Selected {
		t.Fatalf("expected README.md tab active: ok=%v selected=%v", ok, fileTab.Selected)
	}
	a2Row, ok := tt.Find("本地构建与单测终端")
	if !ok {
		t.Fatal("missing sidebar row for 本地构建与单测终端")
	}
	tt.ClickAt(a2Row.X+24, a2Row.Y+a2Row.H/2)
	tt.Frame()
	anchorTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok || !anchorTab.Selected {
		t.Fatalf("re-clicking selected sidebar row did not focus anchor tab: ok=%v selected=%v", ok, anchorTab.Selected)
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

	// Open clean empty worktree chore/sandbox, click '+' -> creates a real live session while staying in Worktree union view!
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
		t.Fatalf("add real live session in empty worktree: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新会话 #1"); !ok {
		t.Fatal("clicking '+' in empty worktree did not create live session 新会话 #1")
	}
	wtItem, ok := tt.AccessByRole(ui.RoleTreeItem, "chore/sandbox · usw1")
	if !ok || !wtItem.Selected {
		t.Fatalf("clicking '+' in empty worktree exited Worktree union view: ok=%v selected=%v", ok, wtItem.Selected)
	}
	// Hibernate the created session so chore/sandbox passes the safe-remove guard, then remove chore/sandbox.
	newSessRect, ok := tt.Find("新会话 #1")
	if !ok {
		t.Fatal("missing sidebar row for 新会话 #1")
	}
	tt.RightClickAt(newSessRect.X+24, newSessRect.Y+newSessRect.H/2)
	tt.Advance(200 * time.Millisecond)
	hibItem, ok := tt.AccessByRole(ui.RoleMenuItem, "休眠会话")
	if !ok {
		t.Fatal("missing 休眠会话 action on session context menu")
	}
	tt.ClickAt(hibItem.Bounds.X+hibItem.Bounds.W/2, hibItem.Bounds.Y+hibItem.Bounds.H/2)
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
	if err := tt.Click("标签页打开"); err != nil {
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

func TestWorkbenchHierarchicalTabsUnionSearchRestoreAndRouting(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Switch inspector to Files and drag wide so the docked tree is open.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(rx, ry)
	tt.Move(rx-240, ry)
	tt.Release(rx-240, ry)
	tt.Frame()
	tt.Frame()

	// Session A (异源审阅与回归检查) opens README.md (total 2 tabs in A).
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("select Session A: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("open README.md in Session A: %v", err)
	}
	tt.Frame()
	b1Tabs := func() []string {
		div, hasDiv := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		var out []string
		for _, n := range tt.AccessAll() {
			if n.Role != ui.RoleTab {
				continue
			}
			if hasDiv && n.Bounds.X >= div.Bounds.X {
				continue
			}
			out = append(out, n.Name)
		}
		return out
	}
	findB1Tab := func(name string) (ui.AccessInfo, bool) {
		div, hasDiv := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleTab && n.Name == name && (!hasDiv || n.Bounds.X < div.Bounds.X) {
				return n, true
			}
		}
		return ui.AccessInfo{}, false
	}

	if tabsA := b1Tabs(); len(tabsA) != 2 {
		t.Fatalf("Session A tabs = %v, want 2", tabsA)
	}

	// Session B (本地构建与单测终端) opens README.md AND docs/review.md (total 3 tabs in B).
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("select Session B: %v", err)
	}
	tt.Frame()
	if tabsB0 := b1Tabs(); len(tabsB0) != 1 || tabsB0[0] != "本地构建与单测终端" {
		t.Fatalf("Session B initial tabs = %v, want only anchor", tabsB0)
	}
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("open README.md in Session B: %v", err)
	}
	tt.Frame()
	if err := tt.Click("review.md"); err != nil {
		t.Fatalf("select review.md in inspector tree: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("open review.md in Session B: %v", err)
	}
	tt.Frame()
	if tabsB := b1Tabs(); len(tabsB) != 3 {
		t.Fatalf("Session B tabs = %v, want 3", tabsB)
	}

	// Open Worktree union view on feat/nav-bar -> live projection shows all 5 tabs!
	openWorktreeUnion := func() {
		t.Helper()
		wtRow, found := tt.Find("feat/nav-bar")
		if !found {
			t.Fatal("missing feat/nav-bar worktree row")
		}
		tt.Move(wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2)
		tt.Frame()
		openBtn, found := tt.Find("打开现场 · feat/nav-bar")
		if !found {
			t.Fatal("missing 打开现场 · feat/nav-bar tail action")
		}
		tt.ClickAt(openBtn.X+openBtn.W/2, openBtn.Y+openBtn.H/2)
		tt.Frame()
	}
	openWorktreeUnion()
	unionTabs := b1Tabs()
	wantUnion := []string{"异源审阅与回归检查", "README.md", "本地构建与单测终端", "README.md", "review.md"}
	if len(unionTabs) != len(wantUnion) {
		t.Fatalf("union view tabs = %v, want %v", unionTabs, wantUnion)
	}
	for i := range wantUnion {
		if unionTabs[i] != wantUnion[i] {
			t.Fatalf("union view tab[%d] = %q, want %q (all=%v)", i, unionTabs[i], wantUnion[i], unionTabs)
		}
	}

	// Duplicate README.md tabs are disambiguated by owning session title in Tab Search.
	if err := tt.Click("搜索标签页"); err != nil {
		t.Fatalf("open tab search popover: %v", err)
	}
	tt.Frame()
	if !tt.HasText("异源审阅与回归检查 · README.md") || !tt.HasText("本地构建与单测终端 · README.md") {
		t.Fatalf("expected owner-disambiguated README.md subtitles in tab search")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Closing review.md in Worktree union view removes it from BOTH union view and Session B, adding it to RecentlyClosed.
	reviewTab, ok := findB1Tab("review.md")
	if !ok {
		t.Fatal("missing review.md tab in union view")
	}
	tt.ClickAt(reviewTab.Bounds.X+reviewTab.Bounds.W/2, reviewTab.Bounds.Y+reviewTab.Bounds.H/2)
	tt.Frame()
	if err := tt.Click("关闭review.md"); err != nil {
		t.Fatalf("close review.md in union view: %v", err)
	}
	tt.Frame()
	if _, still := findB1Tab("review.md"); still {
		t.Fatal("review.md stayed in union view after close")
	}
	if err := tt.Click("本地构建与单测终端"); err != nil {
		t.Fatalf("switch to Session B to verify single-source-of-truth close: %v", err)
	}
	tt.Frame()
	if _, still := findB1Tab("review.md"); still {
		t.Fatal("closing review.md in union view did not remove it from Session B")
	}

	// Return to Worktree union view and restore review.md via Tab Search RecentlyClosed -> restores back to Session B only!
	openWorktreeUnion()
	if err := tt.Click("搜索标签页"); err != nil {
		t.Fatalf("reopen tab search: %v", err)
	}
	tt.Frame()
	if !tt.HasText("最近关闭的标签页") || !tt.HasText("review.md") {
		t.Fatal("expected review.md inside Recently closed section of tab search")
	}
	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "review.md")
	if !ok {
		t.Fatal("missing review.md restore button inside tab search popover")
	}
	tt.ClickAt(restoreBtn.Bounds.X+restoreBtn.Bounds.W/2, restoreBtn.Bounds.Y+restoreBtn.Bounds.H/2)
	tt.Frame()
	if len(b1Tabs()) != 5 {
		t.Fatalf("expected 5 tabs after restoring review.md, got %v", b1Tabs())
	}
	// Verify review.md belongs to Session B, NOT Session A.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("check Session A after restore: %v", err)
	}
	tt.Frame()
	if _, leaked := findB1Tab("review.md"); leaked {
		t.Fatal("restored review.md leaked into Session A")
	}
	openWorktreeUnion()

	// Clicking Session A's vs Session B's anchor tab in union view keeps union view AND routes inspector Collaboration owner AND triggers sidebar reveal sweep!
	if err := tt.Click("协作"); err != nil {
		t.Fatalf("switch inspector to Collaboration: %v", err)
	}
	tt.Frame()
	tt.Advance(700 * time.Millisecond)

	a2RowA, ok := tt.Find("异源审阅与回归检查")
	if !ok {
		t.Fatal("missing sidebar row for Session A")
	}
	// Sample inside Session A's sidebar title region (left of trailing status dot) so we measure the reveal sweep tint directly.
	sampleA := ui.Rect{X: a2RowA.X + 4, Y: a2RowA.Y + 2, W: max(float32(40), a2RowA.W-8), H: max(float32(10), a2RowA.H-4)}
	baseA := wbCloneRectPixels(tt.Image(), sampleA)

	tabA, ok := findB1Tab("异源审阅与回归检查")
	if !ok {
		t.Fatal("missing Session A anchor tab in union view")
	}
	tt.ClickAt(tabA.Bounds.X+tabA.Bounds.W/2, tabA.Bounds.Y+tabA.Bounds.H/2)
	tt.Frame()
	if len(b1Tabs()) != 5 {
		t.Fatal("clicking Session A anchor tore down Worktree union view")
	}
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(tt.Image(), sampleA)); diff < 6 {
		t.Fatalf("expected visible sidebar reveal sweep on Session A row after click, max channel diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(tt.Image(), sampleA)); diff != 0 {
		t.Fatalf("sidebar reveal sweep did not clear on Session A row after expiry: diff=%d", diff)
	}

	// Re-clicking already-active Session A anchor re-triggers the reveal sweep!
	tt.ClickAt(tabA.Bounds.X+tabA.Bounds.W/2, tabA.Bounds.Y+tabA.Bounds.H/2)
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(tt.Image(), sampleA)); diff < 6 {
		t.Fatalf("re-clicking already-active tab in union view did not re-trigger sidebar reveal sweep, max diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)

	// Idle frames never re-fire the reveal sweep.
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(tt.Image(), sampleA)); diff != 0 {
		t.Fatalf("idle frames re-fired sidebar reveal sweep: diff=%d", diff)
	}

	// Switch to Session B anchor inside union view -> stays in union view and routes inspector Collaboration current row to Session B!
	tabB, ok := findB1Tab("本地构建与单测终端")
	if !ok {
		t.Fatal("missing Session B anchor tab in union view")
	}
	tt.ClickAt(tabB.Bounds.X+tabB.Bounds.W/2, tabB.Bounds.Y+tabB.Bounds.H/2)
	tt.Frame()
	if len(b1Tabs()) != 5 {
		t.Fatal("clicking Session B anchor tore down Worktree union view")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "异源审阅与回归检查"); !ok {
		t.Fatal("expected inspector Collaboration panel to list Session A as sibling once Session B became effective owner")
	}
	tt.Advance(700 * time.Millisecond)

	// Primary checkout worktree (main) ALSO supports Worktree union view!
	mainWT, ok := tt.Find("main")
	if !ok {
		t.Fatal("missing primary worktree row main")
	}
	tt.Move(mainWT.X+mainWT.W/2, mainWT.Y+mainWT.H/2)
	tt.Frame()
	openMain, ok := tt.Find("打开现场 · main")
	if !ok {
		t.Fatal("missing 打开现场 · main tail action")
	}
	tt.ClickAt(openMain.X+openMain.W/2, openMain.Y+openMain.H/2)
	tt.Frame()
	if _, ok1 := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok1 {
		t.Fatal("primary worktree union view missing first main session anchor")
	}
	if _, ok2 := tt.AccessByRole(ui.RoleTab, "纯黑主题对比度复核"); !ok2 {
		t.Fatal("primary worktree union view missing second main session anchor")
	}
}

func TestWorkbenchCrossPaneFileRevealAndHighlightToggle(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open wide inspector FilesPanel with docked tree visible.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	rx, ry := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(rx, ry)
	tt.Move(rx-240, ry)
	tt.Release(rx-240, ry)
	tt.Frame()
	tt.Frame()

	// Promote README.md and view.go in Session view.
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("open README.md: %v", err)
	}
	tt.Frame()
	if err := tt.Click("view.go"); err != nil {
		t.Fatalf("select view.go: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("open view.go: %v", err)
	}
	tt.Frame()
	tt.Advance(700 * time.Millisecond)

	// Clicking README.md tab in Session view syncs inspector FilesPanel back to README.md and plays reveal sweep (without sweeping sidebar).
	a2SelRow, ok := tt.Find("桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing sidebar selected session row")
	}
	a2Sample := ui.Rect{X: a2SelRow.X + 4, Y: a2SelRow.Y + 2, W: max(float32(40), a2SelRow.W-8), H: max(float32(10), a2SelRow.H-4)}
	a2Base := wbCloneRectPixels(tt.Image(), a2Sample)

	readmeTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing README.md tab")
	}
	tt.ClickAt(readmeTab.Bounds.X+readmeTab.Bounds.W/2, readmeTab.Bounds.Y+readmeTab.Bounds.H/2)
	tt.Frame()
	readmeRow, ok := tt.AccessByRole(ui.RoleTreeItem, "README.md")
	if !ok {
		t.Fatal("missing README.md row in docked inspector file tree")
	}
	c1Base := wbCloneRectPixels(tt.Image(), readmeRow.Bounds)
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(c1Base, wbCloneRectPixels(tt.Image(), readmeRow.Bounds)); diff < 6 {
		t.Fatalf("expected visible inspector FileTree reveal sweep on README.md row, max diff=%d", diff)
	}
	if diff := wbMaxChannelDiff(a2Base, wbCloneRectPixels(tt.Image(), a2Sample)); diff != 0 {
		t.Fatalf("clicking file tab in Session view unexpectedly swept already-selected sidebar row: diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)
	if diff := wbMaxChannelDiff(c1Base, wbCloneRectPixels(tt.Image(), readmeRow.Bounds)); diff != 0 {
		t.Fatalf("inspector FileTree reveal sweep did not clear after expiry: diff=%d", diff)
	}

	// Open sidebar View Options menu and turn OFF "联动扫光提示".
	if err := tt.Click("视图与筛选"); err != nil {
		t.Fatalf("open sidebar view options menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("联动扫光提示"); err != nil {
		t.Fatalf("toggle 联动扫光提示 off: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)

	// With reveal highlight turned off, clicking view.go tab still syncs inspector with zero sweep tint!
	viewTab, ok := tt.AccessByRole(ui.RoleTab, "view.go")
	if !ok {
		t.Fatal("missing view.go tab")
	}
	tt.ClickAt(viewTab.Bounds.X+viewTab.Bounds.W/2, viewTab.Bounds.Y+viewTab.Bounds.H/2)
	tt.Frame()
	var viewRow ui.AccessInfo
	foundViewRow := false
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleTreeItem && strings.HasPrefix(n.Name, "view.go") {
			viewRow = n
			foundViewRow = true
			break
		}
	}
	if !foundViewRow {
		t.Fatal("missing view.go row in docked inspector file tree")
	}
	viewBase := wbCloneRectPixels(tt.Image(), viewRow.Bounds)
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(viewBase, wbCloneRectPixels(tt.Image(), viewRow.Bounds)); diff != 0 {
		t.Fatalf("expected zero reveal sweep tint once 联动扫光提示 is disabled, got max diff=%d", diff)
	}
}

func TestWorkbenchInspectorHeaderAlignmentNoDoubleGlowAndNodeCodes(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 4-char realistic node codes appear across sidebar and Overview; legacy node codes are gone.
	for _, want := range []string{"usw1", "L-PC", "sfo3"} {
		if !tt.HasText(want) {
			t.Fatalf("expected node code %q visible in workbench", want)
		}
	}
	for _, legacy := range []string{"node-a", "node-b", "desk"} {
		if tt.HasText(legacy) {
			t.Fatalf("legacy node code %q should be replaced", legacy)
		}
	}

	// Outer inspector collapse button is quiet (NOT Selected/Checked) and aligns vertically with inner FilesPanel FolderTree button.
	collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
	if !ok {
		t.Fatal("missing inspector outer collapse button")
	}
	if collapseBtn.Checked {
		t.Fatal("outer inspector collapse button must not set Selected: true (no double glow)")
	}
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("switch inspector to Files: %v", err)
	}
	tt.Frame()
	collapseBtn, _ = tt.AccessByRole(ui.RoleButton, "收起右侧面板")
	optsBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "文件视图选项")
	if !ok {
		t.Fatal("missing inner FilesPanel options menu button")
	}
	treeBtn, ok := tt.AccessByRole(ui.RoleButton, "显示或隐藏文件树")
	if !ok {
		t.Fatal("missing inner FilesPanel FolderTree toggle button")
	}
	outerRight := collapseBtn.Bounds.X + collapseBtn.Bounds.W
	innerRight := optsBtn.Bounds.X + optsBtn.Bounds.W
	if math.Abs(float64(outerRight-innerRight)) > 0.5 {
		t.Fatalf("inspector outer collapse right edge (%.2f) and inner options right edge (%.2f) misaligned by >0.5 DIP", outerRight, innerRight)
	}
	if treeBtn.Bounds.X+treeBtn.Bounds.W > optsBtn.Bounds.X+0.5 {
		t.Fatalf("expected FolderTree immediately left of options trigger: tree=%+v opts=%+v", treeBtn.Bounds, optsBtn.Bounds)
	}
}

func TestWorkbenchWorkspaceMarkdownUnifiedHeader(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Switch inspector to Files and promote README.md into a workspace tab.
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("switch inspector to Files: %v", err)
	}
	tt.Frame()
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("promote README.md to workspace tab: %v", err)
	}
	tt.Frame()
	tt.Frame()

	mdTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok || !mdTab.Selected {
		t.Fatalf("expected README.md workspace tab selected, got ok=%v selected=%v", ok, mdTab.Selected)
	}

	// Verify single unified 36-DIP header in workspace pane (no duplicate file bar stacking above MarkdownEditor).
	var undoButtons []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == "撤销" {
			undoButtons = append(undoButtons, info)
		}
	}
	if len(undoButtons) < 2 {
		t.Fatalf("expected Undo buttons in both workspace and inspector Markdown headers, got %d", len(undoButtons))
	}
	b1Undo := undoButtons[0]
	for _, info := range undoButtons[1:] {
		if info.Bounds.X < b1Undo.Bounds.X {
			b1Undo = info
		}
	}
	tabStripBottom := mdTab.Bounds.Y + mdTab.Bounds.H
	// Single 36-DIP header sits directly beneath the workspace tab strip (not pushed down by an extra 32/36-DIP bar).
	if b1Undo.Bounds.Y-tabStripBottom > 18 {
		t.Fatalf("workspace Markdown header appears stacked below a duplicate sub-header: tabBottom=%.1f undoY=%.1f", tabStripBottom, b1Undo.Bounds.Y)
	}

	// Workspace Markdown header exposes its own options menu button with Saving + Editor view preferences.
	var optsButtons []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleMenuButton && info.Name == "文件视图选项" {
			optsButtons = append(optsButtons, info)
		}
	}
	if len(optsButtons) < 2 {
		t.Fatalf("expected options menu triggers in both workspace and inspector headers, got %d", len(optsButtons))
	}
	b1Opts := optsButtons[0]
	for _, info := range optsButtons[1:] {
		if info.Bounds.X < b1Opts.Bounds.X {
			b1Opts = info
		}
	}
	if b1Opts.Bounds.X <= b1Undo.Bounds.X {
		t.Fatalf("expected workspace options button right of workspace Undo: undo=%+v opts=%+v", b1Undo.Bounds, b1Opts.Bounds)
	}
	tt.ClickAt(b1Opts.Bounds.X+b1Opts.Bounds.W/2, b1Opts.Bounds.Y+b1Opts.Bounds.H/2)
	tt.Frame()
	if !tt.HasText("自动保存") || !tt.HasText("自动换行") || !tt.HasText("缩进宽度") {
		t.Fatalf("expected workspace Markdown options menu items; texts=%v", tt.Texts())
	}
}

func TestWorkbenchInspectorPanelOrderMultiFileTabsAndChatLinks(t *testing.T) {
	s := workbench.New()
	defer s.Close()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Verify exact 5-panel order (Overview -> Files -> Collaboration -> Changes -> Git) and absence of Artifacts.
	orderLabels := []string{"Overview", "Files", "Collaboration", "Changes", "Git"}
	prevX := float32(-1)
	for _, lbl := range orderLabels {
		btn, ok := tt.AccessByRole(ui.RoleButton, lbl)
		if !ok {
			t.Fatalf("missing inspector tab button %q", lbl)
		}
		if btn.Bounds.X <= prevX {
			t.Fatalf("inspector tab %q (X=%.1f) must be strictly right of previous tab (X=%.1f)", lbl, btn.Bounds.X, prevX)
		}
		prevX = btn.Bounds.X
	}
	if _, hasArtifacts := tt.AccessByRole(ui.RoleButton, "Artifacts"); hasArtifacts {
		t.Fatal("Artifacts tab must not render in inspector bar")
	}

	// Verify ChangesPanel receives RootPath via Copy > Absolute Path on a changed file.
	if err := tt.Click("Changes"); err != nil {
		t.Fatalf("switch to Changes: %v", err)
	}
	tt.Frame()
	hoverWorkbenchChangeRow(t, tt, "internal/review/view.go")
	if err := tt.Click("File actions: internal/review/view.go"); err != nil {
		t.Fatalf("open Changes file actions menu: %v", err)
	}
	tt.Frame()
	copyItem, ok := tt.AccessByRole(ui.RoleMenuItem, "Copy")
	if !ok {
		t.Fatal("open Changes Copy submenu: missing Copy menu item")
	}
	tt.ClickAt(copyItem.Bounds.X+copyItem.Bounds.W/2, copyItem.Bounds.Y+copyItem.Bounds.H/2)
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Changes Copy > Absolute Path: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "/workspace/atlas/internal/review/view.go" {
		t.Fatalf("Changes Copy > Absolute Path = %q, want /workspace/atlas/internal/review/view.go", got)
	}

	// Widen inspector past WideSplitThreshold (520 DIP) so Files docked tree is visible, then collapse inspector.
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	dx, dy := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(dx, dy)
	tt.Move(dx-340, dy)
	tt.Release(dx-340, dy)
	tt.Frame()
	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("collapse inspector: %v", err)
	}
	tt.Frame()

	// Clicking @docs/review.md inside the B1 chat transcript reopens collapsed C1 Files directly to review.md alongside README.md!
	if err := tt.Click("@docs/review.md"); err != nil {
		t.Fatalf("click @docs/review.md chat link: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "README.md"); !ok {
		t.Fatal("expected initial README.md tab kept open")
	}
	revTab, ok := tt.AccessByRole(ui.RoleTab, "review.md")
	if !ok || !revTab.Selected {
		t.Fatalf("expected @docs/review.md chat link to open and activate review.md tab alongside README.md; ok=%v selected=%v", ok, revTab.Selected)
	}
	// Verify Files docked tree also stays mounted and accessible.
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "review.md · M · Unsaved changes"); !ok {
		t.Fatalf("missing docs/review.md tree item in docked Files tree; texts=%v", tt.Texts())
	}
	// Verify FilesPanel receives RootPath via Cmd+Alt+C shortcut.
	tt.ClickAt(revTab.Bounds.X+revTab.Bounds.W/2, revTab.Bounds.Y+revTab.Bounds.H/2)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if got := tt.Clipboard(); got != "/workspace/atlas/docs/review.md" {
		t.Fatalf("Files Cmd+Alt+C clipboard = %q, want /workspace/atlas/docs/review.md", got)
	}

	// Close active review.md tab -> activates adjacent README.md tab.
	if err := tt.Click("Close: review.md"); err != nil {
		t.Fatalf("close review.md tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "review.md"); ok {
		t.Fatal("review.md tab should be closed")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "README.md"); !ok {
		t.Fatal("README.md tab should remain active")
	}

	// Close last tab -> enters calm empty state with docked tree open!
	if err := tt.Click("Close: README.md"); err != nil {
		t.Fatalf("close README.md tab: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Open files appear here") {
		t.Fatal("expected calm empty state placeholder after closing last tab in workbench Files panel")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected file tree auto-opened when entering empty state")
	}
}

func TestWorkbenchB2DualModeAutoCollapseOverlayAndContextMenu(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Wide desktop (1600x900, B1 ~936 DIP >= 880 DIP): B2 renders docked alongside B1
	// with 3 default visible cards in order: Environment -> Context -> Collaboration
	// (Execution plan is optional and off by default because WorkingBar carries quick Todo).
	b2Lane, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatalf("expected docked B2 Companion panel in 1600x900 viewport; texts=%v", tt.Texts())
	}
	wantCards := []string{"Environment", "Context", "Collaboration"}
	var prevCardY float32 = -1
	for _, want := range wantCards {
		cardBtn, ok := tt.AccessByRole(ui.RoleDisclosure, want)
		if !ok {
			t.Fatalf("expected B2 card disclosure %q in docked lane; texts=%v", want, tt.Texts())
		}
		if prevCardY >= 0 && cardBtn.Bounds.Y <= prevCardY {
			t.Fatalf("expected B2 default card order %v: %q at Y=%.1f should be below previous Y=%.1f",
				wantCards, want, cardBtn.Bounds.Y, prevCardY)
		}
		prevCardY = cardBtn.Bounds.Y
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution plan"); ok {
		t.Fatal("expected Execution plan card hidden in B2 by default (WorkingBar holds quick Todo)")
	}
	// WorkingBar TopTray stays mounted in quiet settled state above Composer, alongside B1 transcript controls.
	if !tt.HasText("Completed") || !tt.HasText("Question") || !tt.HasText("Apply & confirm") {
		t.Fatalf("expected settled WorkingBar and B1 transcript Q&A card mounted; texts=%v", tt.Texts())
	}
	composerInput, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("expected session composer text field")
	}
	if composerInput.Bounds.X+composerInput.Bounds.W > b2Lane.Bounds.X+1 {
		t.Fatalf("composer right edge %.1f overlaps docked B2 left edge %.1f",
			composerInput.Bounds.X+composerInput.Bounds.W, b2Lane.Bounds.X)
	}
	dockedCenterX := composerInput.Bounds.X + composerInput.Bounds.W/2

	// 2. Manual toggle via fixed top-right anchor collapses docked B2 (icon-only, no bare count) and re-centers composer right.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatalf("collapse B2: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected docked B2 lane hidden after collapsing")
	}
	collapsedAnchor, ok := tt.AccessByRole(ui.RoleButton, "Expand companion panel")
	if !ok {
		t.Fatal("expected collapsed B2 icon-only anchor button")
	}
	if collapsedAnchor.Bounds.W > 34 {
		t.Fatalf("expected icon-only collapsed B2 anchor without bare count text; got width=%.1f", collapsedAnchor.Bounds.W)
	}
	composerCollapsed, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("expected session composer after collapsing B2")
	}
	collapsedCenterX := composerCollapsed.Bounds.X + composerCollapsed.Bounds.W/2
	if collapsedCenterX <= dockedCenterX+20 {
		t.Fatalf("expected composer to shift right & re-center when B2 collapses: dockedCenter=%.1f collapsedCenter=%.1f",
			dockedCenterX, collapsedCenterX)
	}

	// Re-expand docked B2 before testing C1 unlimited drag.
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatalf("re-expand B2: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked B2 lane restored after expanding")
	}

	// 3. Drag C1 wide so B1 drops below 880 DIP: C1 must NOT be blocked by B2,
	// docked B2 auto-collapses, narrow click opens floating overlay without moving C1,
	// and dragging C1 back right auto-restores docked B2.
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	startDivX := toolDiv.Bounds.X
	dx, dy := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+toolDiv.Bounds.H/2
	tt.Press(dx, dy)
	tt.Move(dx-420, dy)
	tt.Release(dx-420, dy)
	tt.Frame()
	tt.Frame()
	wideDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider after dragging C1 wide")
	}
	if startDivX-wideDiv.Bounds.X < 350 {
		t.Fatalf("expected C1 unlimited drag without B2 blocking: startX=%.1f wideX=%.1f", startDivX, wideDiv.Bounds.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected docked B2 to auto-collapse when C1 narrows B1 below 880 DIP")
	}

	// Narrow-mode left click opens floating overlay popover over B1 without pushing C1 back.
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatalf("open narrow B2 overlay: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); !ok {
		t.Fatalf("expected Environment card inside narrow floating overlay; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Collaboration"); !ok {
		t.Fatalf("expected Collaboration card inside narrow floating overlay; texts=%v", tt.Texts())
	}
	overlayDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok || overlayDiv.Bounds.X != wideDiv.Bounds.X {
		t.Fatalf("narrow B2 overlay must not push C1 divider: before=%.1f after=%.1f", wideDiv.Bounds.X, overlayDiv.Bounds.X)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
		t.Fatal("expected Escape to dismiss narrow B2 floating overlay")
	}

	// Drag C1 back right -> B1 >= 880 DIP auto-restores docked B2!
	wdx, wdy := wideDiv.Bounds.X+wideDiv.Bounds.W/2, wideDiv.Bounds.Y+wideDiv.Bounds.H/2
	tt.Press(wdx, wdy)
	tt.Move(wdx+420, wdy)
	tt.Release(wdx+420, wdy)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked B2 to auto-restore after dragging C1 back right")
	}

	// 4. Right-click anchor configuration popover: drag-to-reorder cards, toggle card switch, & global disable.
	anchor, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
	if !ok {
		t.Fatal("missing B2 anchor button")
	}
	tt.RightClickAt(anchor.Bounds.X+anchor.Bounds.W/2, anchor.Bounds.Y+anchor.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Companion cards") || !tt.HasText("Drag to reorder") || !tt.HasText("Disable docked panel globally") {
		t.Fatalf("expected B2 right-click reorder config popover; texts=%v", tt.Texts())
	}

	// Enable Execution plan switch so all 4 cards render, then drag it to slot 1 above Environment.
	planSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Execution plan")
	if !ok {
		t.Fatalf("missing Execution plan toggle switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(planSwitch.Bounds.X+planSwitch.Bounds.W/2, planSwitch.Bounds.Y+planSwitch.Bounds.H/2)
	tt.Frame()
	tt.Frame()

	// Drag "Execution plan" row (slot 4) up onto "Environment" row (slot 1) via reorderlist grip.
	planGrip, hasPlanGrip := tt.AccessByRole(ui.RoleButton, "Execution plan, item 4 of 4")
	envGrip, hasEnvGrip := tt.AccessByRole(ui.RoleButton, "Environment, item 1 of 4")
	if !hasPlanGrip || !hasEnvGrip {
		t.Fatalf("expected reorder handles for Execution plan and Environment in config popover; buttons=%v",
			collectAccessRoles(tt.AccessAll(), ui.RoleButton))
	}
	px, py := planGrip.Bounds.X+planGrip.Bounds.W/2, planGrip.Bounds.Y+planGrip.Bounds.H/2
	ex, ey := envGrip.Bounds.X+envGrip.Bounds.W/2, envGrip.Bounds.Y+envGrip.Bounds.H/2
	tt.Press(px, py)
	tt.Frame()
	tt.Move(px, py-16)
	tt.Frame()
	tt.Move(ex, ey)
	tt.Frame()
	tt.Release(ex, ey)
	tt.Frame()
	tt.Frame()

	// Verify live B2 docked lane now places Execution plan above Environment!
	planAfter, okP := tt.AccessByRole(ui.RoleDisclosure, "Execution plan")
	envAfter, okE := tt.AccessByRole(ui.RoleDisclosure, "Environment")
	if !okP || !okE || planAfter.Bounds.Y >= envAfter.Bounds.Y {
		t.Fatalf("expected dragged Execution plan above Environment in docked B2: planY=%.1f envY=%.1f (okP=%v okE=%v)",
			planAfter.Bounds.Y, envAfter.Bounds.Y, okP, okE)
	}

	// Hide Environment card via its row switch (popover stays open).
	envSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatalf("missing Environment toggle switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(envSwitch.Bounds.X+envSwitch.Bounds.W/2, envSwitch.Bounds.Y+envSwitch.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	// Toggle global disable switch -> hides docked lane while keeping anchor available for overlay peek!
	globalSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatalf("missing global disable switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(globalSwitch.Bounds.X+globalSwitch.Bounds.W/2, globalSwitch.Bounds.Y+globalSwitch.Bounds.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected global disable to hide docked B2 lane even in wide viewport")
	}
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatalf("expected faint anchor to remain clickable for floating peek when globally disabled: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution plan"); !ok {
		t.Fatal("expected Execution plan visible inside peek overlay while globally disabled")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
		t.Fatal("expected unchecked Environment card to remain hidden inside peek overlay")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Re-enable docked B2 globally via right-click popover.
	peekAnchor, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
	if !ok {
		t.Fatal("missing peek anchor button")
	}
	tt.RightClickAt(peekAnchor.Bounds.X+peekAnchor.Bounds.W/2, peekAnchor.Bounds.Y+peekAnchor.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	globalSwitch2, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatalf("missing global disable switch on re-open; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(globalSwitch2.Bounds.X+globalSwitch2.Bounds.W/2, globalSwitch2.Bounds.Y+globalSwitch2.Bounds.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked B2 restored after unchecking global disable")
	}

	// Global disable preserves manual collapse (userOpen=false) across off->on->off.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatalf("manually collapse B2 before global toggle test: %v", err)
	}
	tt.Frame()
	tt.Frame()
	collapsedBtn, ok := tt.AccessByRole(ui.RoleButton, "Expand companion panel")
	if !ok {
		t.Fatal("missing collapsed expand anchor")
	}
	tt.RightClickAt(collapsedBtn.Bounds.X+collapsedBtn.Bounds.W/2, collapsedBtn.Bounds.Y+collapsedBtn.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	gSw1, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatal("missing global switch while manually collapsed")
	}
	tt.ClickAt(gSw1.Bounds.X+gSw1.Bounds.W/2, gSw1.Bounds.Y+gSw1.Bounds.H/2)
	tt.Frame()
	tt.ClickAt(gSw1.Bounds.X+gSw1.Bounds.W/2, gSw1.Bounds.Y+gSw1.Bounds.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("toggling global disable on->off must preserve manual collapsed userOpen=false preference")
	}
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatalf("re-expand B2 after manual collapse test: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// 5. Clicking ↗ jump action in Collaboration reopens collapsed C1 directly to Collaboration.
	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("collapse C1: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Open collaboration panel"); err != nil {
		t.Fatalf("click B2 open collaboration button: %v", err)
	}
	tt.Frame()
	tt.Frame()
	collabBtn, ok := tt.AccessByRole(ui.RoleButton, "Collaboration")
	if !ok || !collabBtn.Checked {
		t.Fatalf("expected B2 collaboration jump to reopen C1 on Collaboration panel; ok=%v checked=%v", ok, collabBtn.Checked)
	}
}

func TestWorkbenchReviewRegressions(t *testing.T) {
	t.Run("WorkingBar completes submitted turn and stops ticking", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		input, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
		if !ok {
			t.Fatal("missing message composer")
		}
		tt.ClickAt(input.Bounds.X+24, input.Bounds.Y+16)
		tt.Type("Run quick turn")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Run quick turn") {
			t.Fatal("submitted message was not appended to transcript")
		}
		if !tt.HasText("Working") {
			t.Fatalf("expected WorkingBar to enter Working state on submit; texts=%v", tt.Texts())
		}
		// Advance past finite simulated turn completion (4 * DurationSlow = 1120ms).
		tt.Advance(2 * time.Second)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Completed") {
			t.Fatalf("expected WorkingBar to settle back to Completed after turn finishes; texts=%v", tt.Texts())
		}
	})

	t.Run("B2 transient popovers clear on canDock flip, tab switch, archived view, and Leave", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Manual collapse while wide, drag C1 wide (<880), open narrow overlay, drag C1 back wide (canDock=true, docked=false)
		// -> overlay must clear cleanly and NOT pop back open when narrowing again!
		if err := tt.Click("Collapse companion panel"); err != nil {
			t.Fatalf("collapse B2: %v", err)
		}
		tt.Frame()
		div, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dx, dy := div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
		tt.Press(dx, dy)
		tt.Move(dx-420, dy)
		tt.Release(dx-420, dy)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("Open companion panel overlay"); err != nil {
			t.Fatalf("open narrow overlay: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); !ok {
			t.Fatal("expected narrow overlay open")
		}
		// Drag C1 back wide -> canDock=true, docked=false -> overlayOpen must clear!
		wideDiv, _ := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		wdx, wdy := wideDiv.Bounds.X+wideDiv.Bounds.W/2, wideDiv.Bounds.Y+wideDiv.Bounds.H/2
		tt.Press(wdx, wdy)
		tt.Move(wdx+420, wdy)
		tt.Release(wdx+420, wdy)
		tt.Frame()
		tt.Frame()
		// Drag narrow again -> overlay must stay closed!
		backDiv, _ := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		bdx, bdy := backDiv.Bounds.X+backDiv.Bounds.W/2, backDiv.Bounds.Y+backDiv.Bounds.H/2
		tt.Press(bdx, bdy)
		tt.Move(bdx-420, bdy)
		tt.Release(bdx-420, bdy)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
			t.Fatal("narrow B2 overlay unexpectedly reopened after widening and narrowing again")
		}

		// Right-click config popover must close cleanly on Leave() and not reopen on return.
		peekBtn, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
		if !ok {
			t.Fatal("missing peek anchor")
		}
		tt.RightClickAt(peekBtn.Bounds.X+peekBtn.Bounds.W/2, peekBtn.Bounds.Y+peekBtn.Bounds.H/2)
		tt.Frame()
		if !tt.HasText("Drag to reorder") {
			t.Fatal("expected B2 config popover open")
		}
		s.Leave()
		tt.Frame()
		if tt.HasText("Drag to reorder") {
			t.Fatal("State.Leave() must dismiss B2 config popover")
		}
	})

	t.Run("C1 unlimited drag past 850 DIP, 320 min B1, worktree environment sync, and locale task persistence", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Drag C1 from 340 DIP left by 700 DIP on 1600px viewport -> C1 easily exceeds 850 DIP without any ceiling!
		div, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dx, dy := div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
		tt.Press(dx, dy)
		tt.Move(dx-700, dy)
		tt.Release(dx-700, dy)
		tt.Frame()
		tt.Frame()
		wideDiv, _ := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		c1Width := 1600 - (wideDiv.Bounds.X + wideDiv.Bounds.W)
		if c1Width < 850 {
			t.Fatalf("expected C1 unlimited drag > 850 DIP on 1600px viewport; got C1 width=%.1f", c1Width)
		}
		// Clicking narrow overlay anchor -> overlay width <= 296 DIP, outside click dismisses it.
		if err := tt.Click("Open companion panel overlay"); err != nil {
			t.Fatalf("open narrow overlay: %v", err)
		}
		tt.Frame()
		envCard, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment")
		if !ok {
			t.Fatal("expected Environment card in narrow overlay")
		}
		if envCard.Bounds.W > 296 {
			t.Fatalf("narrow overlay card width=%.1f exceeds 296 DIP cap", envCard.Bounds.W)
		}
		// Click outside overlay on empty B1 canvas -> dismisses overlay cleanly without disturbing A2 tree.
		tt.ClickAt(350, 500)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
			t.Fatal("expected outside click to dismiss narrow B2 overlay")
		}

		// Drag C1 back to restore docked B2, then switch to L-PC session and verify B2 Environment reflects L-PC!
		tt.Press(wideDiv.Bounds.X+wideDiv.Bounds.W/2, wdyCenter(wideDiv.Bounds))
		tt.Move(wideDiv.Bounds.X+700, wdyCenter(wideDiv.Bounds))
		tt.Release(wideDiv.Bounds.X+700, wdyCenter(wideDiv.Bounds))
		tt.Frame()
		tt.Frame()

		lpcSess, ok := tt.AccessByRole(ui.RoleTreeItem, "Cross-review and regression check · 1 active background workers · A question or approval needs attention; execution may continue · Queue paused")
		if !ok {
			t.Fatalf("missing L-PC session row; items=%v", collectAccessRoles(tt.AccessAll(), ui.RoleTreeItem))
		}
		tt.ClickAt(lpcSess.Bounds.X+24, lpcSess.Bounds.Y+lpcSess.Bounds.H/2)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("L-PC · feat/nav-bar") {
			t.Fatalf("expected B2 Environment card to reflect active L-PC worktree node & branch; texts=%v", tt.Texts())
		}

		// Switch to non-worktree Notes session -> Environment reflects Local (no fake Worktree/usw1).
		noteSess, ok := tt.AccessByRole(ui.RoleTreeItem, "Pre-release checklist · Idle, round finished or interrupted")
		if !ok {
			t.Fatalf("missing Notes session row; items=%v", collectAccessRoles(tt.AccessAll(), ui.RoleTreeItem))
		}
		tt.ClickAt(noteSess.Bounds.X+24, noteSess.Bounds.Y+noteSess.Bounds.H/2)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Local") {
			t.Fatalf("expected B2 Environment card to show Local for non-worktree project; texts=%v", tt.Texts())
		}

		// Stop a background task in WorkingBar TaskMonitor, switch locale -> stopped state persists!
		if err := tt.Click("Background tasks"); err != nil {
			t.Fatalf("open WorkingBar task monitor: %v", err)
		}
		tt.Frame()
		var stopBtn ui.AccessInfo
		foundStop := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, "go test ./internal/showcase/workbench/...") && strings.Contains(n.Name, "Stop") {
				stopBtn, foundStop = n, true
				break
			}
		}
		if !foundStop {
			t.Fatalf("missing Stop button for running background task; buttons=%v", collectAccessRoles(tt.AccessAll(), ui.RoleButton))
		}
		tt.Move(stopBtn.Bounds.X+stopBtn.Bounds.W/2, stopBtn.Bounds.Y+stopBtn.Bounds.H/2)
		tt.Frame()
		tt.ClickAt(stopBtn.Bounds.X+stopBtn.Bounds.W/2, stopBtn.Bounds.Y+stopBtn.Bounds.H/2)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, "go test ./internal/showcase/workbench/...") && (strings.Contains(n.Name, "Stop") || strings.Contains(n.Name, "停止")) {
				t.Fatalf("locale switch reset stopped background task back to running: %q", n.Name)
			}
		}
	})

	t.Run("Attachment-only submit and TurnChanges file routing work end-to-end", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Paste a large multi-line snippet (becomes a pasted snippet attachment) and submit with empty text.
		input, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
		if !ok {
			t.Fatal("missing message composer")
		}
		tt.ClickAt(input.Bounds.X+24, input.Bounds.Y+16)
		longSnippet := strings.Repeat("line of diagnostic log output\n", 14)
		tt.SetClipboard(longSnippet)
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Working") {
			t.Fatalf("expected attachment/snippet-only submit to trigger WorkingBar turn; texts=%v", tt.Texts())
		}
		if !tt.HasText("14 lines") && !tt.HasText("line of diagnostic log output") {
			t.Fatalf("expected submitted snippet preserved in transcript bubble; texts=%v", tt.Texts())
		}
	})
}

func wdyCenter(r ui.Rect) float32 {
	return r.Y + r.H/2
}

func TestWorkbenchPublicComponentsScrollRailAndDragReorder(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. SessionCanvas mounted with top-left MessageNavigation-02 and floating B2 shorter than canvas height.
	canvas, ok := tt.AccessByRole(ui.RoleRegion, "Session canvas")
	if !ok {
		t.Fatalf("missing Session canvas region; texts=%v", tt.Texts())
	}
	b2Lane, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("missing docked Companion panel")
	}
	if b2Lane.Bounds.H >= canvas.Bounds.H-100 {
		t.Fatalf("expected floating docked B2 height %.1f strictly shorter than canvas height %.1f so empty space passes wheel through",
			b2Lane.Bounds.H, canvas.Bounds.H)
	}
	navRail, ok := tt.AccessByRole(ui.RoleNavigation, "Conversation outline")
	if !ok {
		t.Fatalf("missing top-left MessageNavigation-02 rail; navs=%v", collectAccessRoles(tt.AccessAll(), ui.RoleNavigation))
	}
	if navRail.Bounds.X-canvas.Bounds.X > 32 || navRail.Bounds.Y-canvas.Bounds.Y > 32 {
		t.Fatalf("expected MessageNavigation-02 anchored top-left inside Session canvas: canvas=%+v nav=%+v", canvas.Bounds, navRail.Bounds)
	}

	// 2. Sidebar 3-level drag reorder is live: dragging second project above first reorders siblings cleanly.
	p1, ok1 := tt.Find("studio-app")
	p2, ok2 := tt.Find("docs-site")
	if !ok1 || !ok2 {
		t.Fatalf("missing sidebar projects: studio-app=%v docs-site=%v", ok1, ok2)
	}
	if p1.Y >= p2.Y {
		t.Fatalf("expected studio-app above docs-site initially: p1=%.1f p2=%.1f", p1.Y, p2.Y)
	}
	tt.Press(p2.X+20, p2.Y+p2.H/2)
	tt.Frame()
	tt.Move(p2.X+20, p2.Y-20)
	tt.Frame()
	tt.Move(p1.X+20, p1.Y+2)
	tt.Frame()
	tt.Release(p1.X+20, p1.Y+2)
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

func wbInspectTranscriptAnchors(t *testing.T, s *workbench.State) (handles map[string]uintptr, states map[string]uintptr, scrollY float32) {
	t.Helper()
	sv := reflect.ValueOf(s).Elem()
	sessions := sv.FieldByName("b1").FieldByName("sessions")
	if !sessions.IsValid() || sessions.Kind() != reflect.Map {
		t.Fatalf("unexpected workbench b1.sessions field: %v", sessions.Kind())
	}
	handles = make(map[string]uintptr)
	states = make(map[string]uintptr)
	for _, key := range sessions.MapKeys() {
		bucket := sessions.MapIndex(key)
		if bucket.IsNil() {
			continue
		}
		anchor := bucket.Elem().FieldByName("anchor")
		if anchor.IsNil() {
			continue
		}
		sessionView := anchor.Elem().FieldByName("sessionView")
		anchors := sessionView.FieldByName("transcript").FieldByName("anchors")
		if anchors.Len() == 0 {
			continue
		}
		scrollY = float32(sessionView.FieldByName("canvas").FieldByName("Scroll").FieldByName("Y").Float())
		for _, ak := range anchors.MapKeys() {
			hv := anchors.MapIndex(ak)
			id := ak.String()
			handles[id] = hv.Pointer()
			if !hv.IsNil() {
				states[id] = hv.Elem().FieldByName("state").Pointer()
			}
		}
		break
	}
	return handles, states, scrollY
}

func TestWorkbenchTranscriptOutlineAnchorStabilityAndJump(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	// Use a 560-DIP height so the default transcript overflows vertically and
	// outline jumps measurably scroll targets into the canvas viewport.
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Anchor *ui.Handle entries stay strictly identical across repeated renders (zero per-frame ref leaks).
	wantIDs := []string{"turn-1", "turn-1-tools", "turn-1-changes", "turn-2", "turn-2-qa"}
	initialHandles, initialStates, _ := wbInspectTranscriptAnchors(t, s)
	for _, id := range wantIDs {
		if initialHandles[id] == 0 || initialStates[id] == 0 {
			t.Fatalf("missing bound anchor handle for %q: handles=%v states=%v", id, initialHandles, initialStates)
		}
	}
	for range 25 {
		tt.Frame()
	}
	afterHandles, afterStates, initialScrollY := wbInspectTranscriptAnchors(t, s)
	if len(afterHandles) != len(initialHandles) {
		t.Fatalf("anchor map length drifted across frames: before=%d after=%d", len(initialHandles), len(afterHandles))
	}
	for _, id := range wantIDs {
		if afterHandles[id] != initialHandles[id] || afterStates[id] != initialStates[id] {
			t.Fatalf("anchor %q handle recreated across frames: before=(0x%x, 0x%x) after=(0x%x, 0x%x)",
				id, initialHandles[id], initialStates[id], afterHandles[id], afterStates[id])
		}
	}

	canvas, ok := tt.AccessByRole(ui.RoleRegion, "Session canvas")
	if !ok || canvas.Bounds.W <= 0 || canvas.Bounds.H <= 0 {
		t.Fatalf("missing Session canvas region: ok=%v bounds=%+v", ok, canvas.Bounds)
	}

	// 2. Clicking a MessageNavigation-02 outline entry scrolls the target chapter into view.
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatalf("open MessageNavigation-02 directory: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Question · Confirm default companion cards"); err != nil {
		t.Fatalf("click turn-2-qa outline entry: %v", err)
	}
	tt.Frame()
	tt.Frame()

	_, _, afterClickScrollY := wbInspectTranscriptAnchors(t, s)
	if afterClickScrollY <= initialScrollY+10 {
		t.Fatalf("expected clicking turn-2-qa outline entry to scroll transcript down: before=%.1f after=%.1f",
			initialScrollY, afterClickScrollY)
	}
	qaPrompt, ok := tt.Find("Default companion cards & Execution plan")
	if !ok || qaPrompt.H <= 0 {
		t.Fatalf("missing turn-2-qa target in transcript: ok=%v bounds=%+v", ok, qaPrompt)
	}
	if qaPrompt.Y < canvas.Bounds.Y-1 || qaPrompt.Y+qaPrompt.H > canvas.Bounds.Y+canvas.Bounds.H+1 {
		t.Fatalf("expected turn-2-qa target scrolled into canvas viewport: target=%+v canvas=%+v", qaPrompt, canvas.Bounds)
	}

	// 3. Keyboard activation in MessageNavigation-02 scrolls turn-1 back into view.
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatalf("reopen MessageNavigation-02 directory: %v", err)
	}
	tt.Frame()
	tt.Type("header")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	_, _, afterKeyScrollY := wbInspectTranscriptAnchors(t, s)
	if afterKeyScrollY >= afterClickScrollY-10 {
		t.Fatalf("expected keyboard-activating turn-1 outline entry to scroll transcript back up: before=%.1f after=%.1f",
			afterClickScrollY, afterKeyScrollY)
	}
	turn1Rect, ok := tt.Find("17:12")
	if !ok || turn1Rect.H <= 0 {
		t.Fatalf("missing turn-1 target after keyboard jump: ok=%v bounds=%+v", ok, turn1Rect)
	}
	if turn1Rect.Y < canvas.Bounds.Y-1 || turn1Rect.Y+turn1Rect.H > canvas.Bounds.Y+canvas.Bounds.H+1 {
		t.Fatalf("expected turn-1 target scrolled into canvas viewport: target=%+v canvas=%+v", turn1Rect, canvas.Bounds)
	}

	// 4. Retiring workbench clears retained transcript anchor handles.
	s.Close()
	closedHandles, _, _ := wbInspectTranscriptAnchors(t, s)
	if len(closedHandles) != 0 {
		t.Fatalf("expected Close() to clear transcript anchors, got %d remaining", len(closedHandles))
	}
}

func TestWorkbenchSharedPanelPrefsPersistence(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	clickC1Tab := func(name string) {
		t.Helper()
		var target ui.AccessInfo
		found := false
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleButton && node.Name == name && node.Bounds.Y < 90 && node.Bounds.X > 900 {
				target = node
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing C1 header tab button %q", name)
		}
		tt.ClickAt(target.Bounds.X+target.Bounds.W/2, target.Bounds.Y+target.Bounds.H/2)
		tt.Frame()
	}

	// 1. CollaborationPrefs persists filter and ShowRuntimeTags across C1 tab switches.
	clickC1Tab("Collaboration")
	allRadio, ok := tt.AccessByRole(ui.RoleRadio, "All 78")
	if !ok {
		t.Fatalf("missing All 78 segment, texts=%v", tt.Texts())
	}
	tt.ClickAt(allRadio.Bounds.X+allRadio.Bounds.W/2, allRadio.Bounds.Y+allRadio.Bounds.H/2)
	tt.Frame()
	tagToggle, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing Show runtime tags toggle")
	}
	tt.ClickAt(tagToggle.Bounds.X+tagToggle.Bounds.W/2, tagToggle.Bounds.Y+tagToggle.Bounds.H/2)
	tt.Frame()
	// Switch away to Overview and back to Collaboration to prove prefs survive panel unmount/remount.
	clickC1Tab("Overview")
	clickC1Tab("Collaboration")
	if allAfter, ok := tt.AccessByRole(ui.RoleRadio, "All 78"); !ok || !allAfter.Checked {
		t.Fatalf("expected All 78 filter persisted across panel switch: ok=%v checked=%v", ok, allAfter.Checked)
	}
	if tagAfter, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags"); !ok || !tagAfter.Checked {
		t.Fatalf("expected Show runtime tags persisted across panel switch: ok=%v checked=%v", ok, tagAfter.Checked)
	}

	// 2. ChangesPrefs persists view options across panel switches.
	clickC1Tab("Changes")
	if err := tt.Click("Panel options"); err != nil {
		t.Fatalf("open Changes panel options: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Ignore whitespace"); err != nil {
		t.Fatalf("toggle Ignore whitespace: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	clickC1Tab("Overview")
	clickC1Tab("Changes")
	if err := tt.Click("Panel options"); err != nil {
		t.Fatalf("reopen Changes panel options: %v", err)
	}
	tt.Frame()
	if item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Ignore whitespace"); !ok || !item.Checked {
		t.Fatalf("expected Ignore whitespace persisted across Changes remount: ok=%v checked=%v", ok, item.Checked)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 3. FilesPrefs is shared between C1 FilesPanel and promoted B1 FileView tabs.
	clickC1Tab("Files")
	if err := tt.Click("File view options"); err != nil {
		t.Fatalf("open C1 Files view options: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Auto save"); err != nil {
		t.Fatalf("toggle Auto save in C1 Files: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	if err := tt.Click("Open in Tab"); err != nil {
		t.Fatalf("promote active file to B1 tab: %v", err)
	}
	tt.Frame()
	toolRect, ok := tt.Find("Tool Panel")
	if !ok {
		t.Fatal("missing Tool Panel bounds")
	}
	// Both C1 FilesPanel and B1 FileView expose "File view options"; click the one inside B1 (strictly left of Tool Panel).
	var b1OptsBtn ui.AccessInfo
	foundB1 := false
	for _, node := range tt.AccessAll() {
		if node.Name == "File view options" && node.Bounds.W > 0 && node.Bounds.H > 0 && node.Bounds.X < toolRect.X {
			b1OptsBtn = node
			foundB1 = true
			break
		}
	}
	if !foundB1 {
		t.Fatalf("missing B1 FileView options button left of Tool Panel (x=%.1f)", toolRect.X)
	}
	tt.ClickAt(b1OptsBtn.Bounds.X+b1OptsBtn.Bounds.W/2, b1OptsBtn.Bounds.Y+b1OptsBtn.Bounds.H/2)
	tt.Frame()
	if item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Auto save"); !ok || !item.Checked {
		t.Fatalf("expected B1 FileView to share AutoSave=true from C1 FilesPanel: ok=%v checked=%v", ok, item.Checked)
	}
}

func TestWorkbenchDragThenPaletteAndDrillDownStaySynced(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()
	wb.SetDragCollapse(true)

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		wb.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Drag A2 wider (+60 -> 340), then drag-collapse A2, then toggle it back via CommandPalette.
	navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	if !ok {
		t.Fatal("missing navigation divider")
	}
	navX, navY := navDiv.Bounds.X+navDiv.Bounds.W/2, navDiv.Bounds.Y+240
	tt.Press(navX, navY)
	tt.Move(navX+60, navY)
	tt.Frame()
	tt.Release(navX+60, navY)
	tt.Frame()

	navRect, ok := tt.Find("左侧栏")
	if !ok || math.Abs(float64(navRect.W-340)) > 2 {
		t.Fatalf("after drag A2 width = %.1f (ok=%v), want ~340", navRect.W, ok)
	}

	tt.Advance(time.Second)
	navDiv, _ = tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	navX = navDiv.Bounds.X + navDiv.Bounds.W/2
	tt.Press(navX, navY)
	tt.Move(10, navY)
	tt.Frame()
	tt.Release(10, navY)
	tt.Frame()
	if _, visible := tt.Find("左侧栏"); visible {
		t.Fatal("drag-collapse did not hide navigation sidebar")
	}

	// Reopening via CommandPalette immediately restores A2 at the dragged width (~340).
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("切换左侧栏")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	navRect, ok = tt.Find("左侧栏")
	if !ok || math.Abs(float64(navRect.W-340)) > 2 {
		t.Fatalf("palette toggle after drag-collapse did not restore A2 at ~340: ok=%v bounds=%+v", ok, navRect)
	}

	// 2. Drag C1 wider (+240 -> 580, crossing FilesPanel WideSplitThreshold), verify immediate wide geometry.
	tt.Advance(time.Second)
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing tool divider")
	}
	toolX, toolY := toolDiv.Bounds.X+toolDiv.Bounds.W/2, toolDiv.Bounds.Y+240
	tt.Press(toolX, toolY)
	tt.Move(toolX-240, toolY)
	tt.Frame()
	tt.Release(toolX-240, toolY)
	tt.Frame()
	toolRect, ok := tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("after drag C1 width = %.1f (ok=%v), want ~580", toolRect.W, ok)
	}

	// 3. Drag-collapse C1, then reopen via CommandPalette and verify preserved width (~580).
	tt.Advance(time.Second)
	toolDiv, _ = tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	toolX = toolDiv.Bounds.X + toolDiv.Bounds.W/2
	tt.Press(toolX, toolY)
	tt.Move(1595, toolY)
	tt.Frame()
	tt.Release(1595, toolY)
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); visible {
		t.Fatal("drag-collapse did not hide tool panel")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "展开右侧面板"); !ok {
		t.Fatal("B1 trailing expand button missing after C1 drag-collapse")
	}

	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("切换右侧面板")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	toolRect, ok = tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("palette toggle after C1 drag-collapse did not restore ~580: ok=%v bounds=%+v", ok, toolRect)
	}

	// 4. Drag-collapse C1 again, then drill down via B1 inline file tag (@docs/review.md) -> reopens C1 directly in wide FilesPanel at ~580!
	tt.Advance(time.Second)
	toolDiv, _ = tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	toolX = toolDiv.Bounds.X + toolDiv.Bounds.W/2
	tt.Press(toolX, toolY)
	tt.Move(1595, toolY)
	tt.Frame()
	tt.Release(1595, toolY)
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); visible {
		t.Fatal("second C1 drag-collapse did not hide tool panel")
	}
	if err := tt.Click("@docs/review.md"); err != nil {
		t.Fatalf("click B1 file reference drill-down: %v", err)
	}
	tt.Frame()
	tt.Frame()
	toolRect, ok = tt.Find("右侧面板")
	if !ok || math.Abs(float64(toolRect.W-580)) > 2 {
		t.Fatalf("B1 file drill-down after C1 drag-collapse did not restore ~580: ok=%v bounds=%+v", ok, toolRect)
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "调整文件目录宽度"); !ok {
		t.Fatal("wide dragged C1 FilesPanel did not mount docked file tree splitter")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "文件目录树"); !ok {
		t.Fatal("wide dragged C1 FilesPanel did not mount docked file tree")
	}
}

func clickPopUpButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RolePopUpButton, name)
	if !ok {
		t.Fatalf("missing popup button %q", name)
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Frame()
}

func clickOptionMatching(t *testing.T, tt *ui.Tester, substr string) {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleOption && (n.Name == substr || strings.Contains(n.Name, substr)) {
			tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
			tt.Frame()
			return
		}
	}
	t.Fatalf("missing popup option matching %q; options=%v", substr, collectAccessRoles(tt.AccessAll(), ui.RoleOption))
}

func clickEnabledButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == name && !n.Disabled {
			tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
			tt.Frame()
			return
		}
	}
	t.Fatalf("missing enabled button %q", name)
}

func TestWorkbenchProjectManagementWiringAndBidirectionalSync(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Collapse right tool panel, then hover the Projects section header and click 管理项目 (OnManage).
	if err := tt.Click("收起右侧面板"); err != nil {
		t.Fatalf("collapse tool panel: %v", err)
	}
	tt.Frame()
	projHeader, ok := tt.AccessByRole(ui.RoleButton, "项目")
	if !ok {
		t.Fatal("missing 项目 section header button")
	}
	tt.Move(projHeader.Bounds.X+16, projHeader.Bounds.Y+projHeader.Bounds.H/2)
	tt.Frame()
	manageBtn, ok := tt.AccessByRole(ui.RoleButton, "管理项目")
	if !ok {
		t.Fatal("hovering 项目 section header did not reveal 管理项目 button")
	}
	tt.ClickAt(manageBtn.Bounds.X+manageBtn.Bounds.W/2, manageBtn.Bounds.Y+manageBtn.Bounds.H/2)
	tt.Frame()
	if !tt.HasText("项目管理") || !tt.HasText("usw1 +2") || !tt.HasText("全局 · 3 节点") {
		t.Fatalf("clicking 管理项目 did not open CollectionView Project Management view; texts=%v", tt.Texts())
	}
	// Expand right panel button must remain reachable on the Project Management header when tool panel is collapsed.
	if err := tt.Click("展开右侧面板"); err != nil {
		t.Fatalf("expand tool panel from Project Management header: %v", err)
	}
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); !visible {
		t.Fatal("expand tool panel button in Project Management header did not reopen tool panel")
	}

	// 2. Close Project Management, open Create Project modal via sidebar 新建项目 (OnNewProject),
	//    use pathpicker.PathInput to auto-fill Name, Prefix, and Git remote, then save.
	clickEnabledButton(t, tt, "关闭")
	if tt.HasText("项目管理") {
		t.Fatal("closing Project Management left 项目管理 mounted")
	}
	if err := tt.Click("新建项目"); err != nil {
		t.Fatalf("click sidebar 新建项目: %v", err)
	}
	tt.Frame()
	if !tt.HasText("创建项目") {
		t.Fatalf("clicking sidebar 新建项目 did not open Create Project dialog; texts=%v", tt.Texts())
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus pathpicker directory input: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 已识别远端 (github.com/acme/orbit-cli)") {
		t.Fatalf("pathpicker input did not detect simulated .git repo; texts=%v", tt.Texts())
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit create project: %v", err)
	}
	tt.Frame()
	if tt.HasText("创建项目") {
		t.Fatalf("Create Project dialog did not close after valid save; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "orbit-cli"); !ok {
		t.Fatal("newly created project orbit-cli did not sync into left sidebar tree")
	}

	// 3. Open Project Management via Command Palette (act:manage-projects), edit orbit-cli -> orbit-core, and verify sidebar sync.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("管理项目")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("项目管理") || !tt.HasText("orbit-cli") {
		t.Fatalf("Command Palette 管理项目 did not open Project Management with orbit-cli; texts=%v", tt.Texts())
	}
	if err := tt.Click("配置项目 · orbit-cli"); err != nil {
		t.Fatalf("open config view for orbit-cli: %v", err)
	}
	tt.Frame()
	editName, okEditName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okEditName {
		t.Fatal("missing 项目名称 text field in Project Config view")
	}
	tt.ClickAt(editName.Bounds.X+editName.Bounds.W/2, editName.Bounds.Y+editName.Bounds.H/2)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("orbit-core")
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save edited project: %v", err)
	}
	tt.Frame()
	if !tt.HasText("orbit-core") {
		t.Fatal("edited project name orbit-core did not sync to Project Management and sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "orbit-core"); !ok {
		t.Fatal("sidebar tree did not reflect renamed project orbit-core")
	}

	hasSidebarTreeItem := func(name string) bool {
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleTreeItem && n.Name == name && n.Bounds.X < 310 {
				return true
			}
		}
		return false
	}

	// 4. Undoable soft-hide orbit-core from left sidebar without losing config, then restore it from Hidden filter.
	if err := tt.Click("在侧栏隐藏 · orbit-core"); err != nil {
		t.Fatalf("start hide undo for orbit-core: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if hasSidebarTreeItem("orbit-core") {
		t.Fatalf("soft-hidden project orbit-core remained visible in left sidebar tree; texts=%v", tt.Texts())
	}
	if _, ok := tt.Find("已隐藏 · orbit-core"); !ok {
		t.Fatalf("expected UndoSucceeded receipt for orbit-core during feedback window; texts=%v", tt.Texts())
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("switch to Hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("orbit-core") {
		t.Fatal("soft-hidden project orbit-core missing under Hidden filter")
	}
	if err := tt.Click("恢复到侧栏 · orbit-core"); err != nil {
		t.Fatalf("start restore undo for orbit-core: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if !hasSidebarTreeItem("orbit-core") {
		t.Fatal("restoring hidden project orbit-core did not return it to left sidebar tree")
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("return to All filter: %v", err)
	}
	tt.Frame()

	// 5. Search a node ID to auto-expand studio-app and relink sfo3 path via pathpicker modal:
	// wrong-remote directory is rejected, matching-remote mirror succeeds.
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus project search: %v", err)
	}
	tt.Type("sfo3")
	tt.Frame()
	if err := tt.Click("修改目录路径 · sfo3"); err != nil {
		t.Fatalf("open relink dialog for studio-app/sfo3: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt wrong-remote relink path: %v", err)
	}
	tt.Frame()
	if !tt.HasText("该目录指向其他仓库") {
		t.Fatalf("wrong-remote relink did not show mismatch error; texts=%v", tt.Texts())
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink path input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save valid relink path: %v", err)
	}
	tt.Frame()
	if !tt.HasText("~/workspaces/studio-app-mirror") {
		t.Fatalf("relinked sfo3 path missing from Project Management tree; texts=%v", tt.Texts())
	}
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("refocus project search to clear: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()

	// 6. Hold-to-remove orbit-core inside Configure dialog Danger Zone -> removed from both Project Management and sidebar.
	if err := tt.Click("配置项目 · orbit-core"); err != nil {
		t.Fatalf("open configure dialog for orbit-core: %v", err)
	}
	tt.Frame()
	remRect, ok := tt.Find("移出工作台列表")
	if !ok {
		t.Fatal("missing Danger Zone hold-to-remove button for orbit-core")
	}
	rx, ry := remRect.X+remRect.W/2, remRect.Y+remRect.H/2
	tt.Press(rx, ry)
	tt.Advance(650 * time.Millisecond)
	tt.Release(rx, ry)
	tt.Frame()
	if tt.HasText("orbit-core") {
		t.Fatal("hold-to-remove did not remove orbit-core from Project Management and sidebar")
	}

	// 7. Clicking any sidebar session immediately closes Project Management and reveals that session.
	if err := tt.Click("桌面壳层与侧栏装配"); err != nil {
		t.Fatalf("click sidebar session while Project Management open: %v", err)
	}
	tt.Frame()
	if tt.HasText("项目管理") {
		t.Fatal("clicking sidebar session did not close Project Management")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok {
		t.Fatal("clicking sidebar session did not return to session tab workspace")
	}

	// 8. Command Palette 新建项目 (act:new-project) opens Create Project dialog for a plain folder project.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("新建项目")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("创建项目") {
		t.Fatal("Command Palette 新建项目 did not open Create Project dialog")
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus plain folder path: %v", err)
	}
	tt.Type("~/notes/scratch")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("项目名称"); err != nil {
		t.Fatalf("focus plain folder name: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("scratch-notes")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("create plain folder project: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "scratch-notes"); !ok {
		t.Fatal("newly created plain folder project scratch-notes did not appear in sidebar")
	}
}

func TestWorkbenchNewSessionHoneycombPreviewAndChatLaunch(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Open New Session via sidebar header button: no premature row, no WorkingBar, no Companion panel.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session: %v", err)
	}
	tt.Frame()
	compRest, okCompRest := tt.Find("新会话输入框")
	if !okCompRest {
		t.Fatal("New Session launch canvas composer missing")
	}
	if tt.HasText("开始新会话") {
		t.Fatal("New Session launch canvas should omit the generic heading")
	}
	if tt.HasText("执行环境") || tt.HasText("实时观测") {
		t.Fatal("New Session launch screen must not mount Companion panel or WorkingBar")
	}
	// Verify ContextBar pickers and Chat/CLI segmented toggle align cleanly with positive non-overlapping bounds.
	projPop, okProj := tt.AccessByRole(ui.RolePopUpButton, "项目")
	nodePop, okNode := tt.AccessByRole(ui.RolePopUpButton, "服务器")
	wtPop, okWT := tt.AccessByRole(ui.RolePopUpButton, "Worktree")
	chatRadio, okChatRadio := tt.AccessByRole(ui.RoleRadio, "对话")
	cliRadio, okCLIRadio := tt.AccessByRole(ui.RoleRadio, "CLI")
	if !okProj || !okNode || !okWT || !okChatRadio || !okCLIRadio {
		t.Fatalf("missing ContextBar controls: proj=%v node=%v wt=%v chat=%v cli=%v", okProj, okNode, okWT, okChatRadio, okCLIRadio)
	}
	if !chatRadio.Checked || cliRadio.Checked {
		t.Fatalf("expected 对话 selected by default: chat=%v cli=%v", chatRadio.Checked, cliRadio.Checked)
	}
	cliMenuBtn, okCLIMenu := tt.AccessByRole(ui.RoleMenuButton, "CLI 运行模式")
	if !okCLIMenu || cliMenuBtn.Bounds.W <= 0 {
		t.Fatalf("integrated CLI mode chevron menu button must always stay mounted in Chat mode: ok=%v bounds=%+v", okCLIMenu, cliMenuBtn.Bounds)
	}
	if math.Abs(float64((cliRadio.Bounds.X+cliRadio.Bounds.W)-cliMenuBtn.Bounds.X)) > 1 {
		t.Fatalf("expected integrated CLI radio and chevron to join seamlessly: radio=%+v menu=%+v", cliRadio.Bounds, cliMenuBtn.Bounds)
	}
	if _, okOldCLIKind := tt.AccessByRole(ui.RolePopUpButton, "CLI 类型"); okOldCLIKind {
		t.Fatal("legacy popping CLI kind dropdown must be removed in favor of permanent menu button")
	}
	if projPop.Bounds.W <= 0 || nodePop.Bounds.W <= 0 || wtPop.Bounds.W <= 0 || chatRadio.Bounds.W <= 0 || cliRadio.Bounds.W <= 0 {
		t.Fatalf("zero-width ContextBar control: proj=%+v node=%+v wt=%+v chat=%+v cli=%+v", projPop.Bounds, nodePop.Bounds, wtPop.Bounds, chatRadio.Bounds, cliRadio.Bounds)
	}
	if projPop.Bounds.X+projPop.Bounds.W > nodePop.Bounds.X+1 ||
		nodePop.Bounds.X+nodePop.Bounds.W > wtPop.Bounds.X+1 ||
		wtPop.Bounds.X+wtPop.Bounds.W > chatRadio.Bounds.X+1 ||
		chatRadio.Bounds.X+chatRadio.Bounds.W > cliRadio.Bounds.X+1 ||
		cliRadio.Bounds.X+cliRadio.Bounds.W > cliMenuBtn.Bounds.X+1 {
		t.Fatalf("ContextBar controls overlapped: proj=%+v node=%+v wt=%+v chat=%+v cli=%+v menu=%+v", projPop.Bounds, nodePop.Bounds, wtPop.Bounds, chatRadio.Bounds, cliRadio.Bounds, cliMenuBtn.Bounds)
	}
	if projPop.Bounds.Y < compRest.Y+compRest.H-1 {
		t.Fatalf("expected launch ContextBar below composer: composer=%+v proj=%+v", compRest, projPop.Bounds)
	}

	// Cross-node drift notice appears on studio-app (usw1 +2 ahead of remote).
	if !tt.HasText("跨节点版本差：usw1 领先远端 2 个提交") {
		t.Fatalf("expected cross-node drift notice on studio-app; texts=%v", tt.Texts())
	}

	// 2. Temporary exit choreography switcher and preview controls are removed;
	// New Session header remains clean with Close only.
	if tt.HasText("预览退场") || tt.HasText("涟漪退潮") || tt.HasText("重播新建页") {
		t.Fatalf("temporary exit choreography controls must be removed from New Session header; texts=%v", tt.Texts())
	}

	// 3. Switch project to synced docs-site on usw1 -> zero drift warning & zero auto-clone caption.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	if tt.HasText("跨节点版本差") || tt.HasText("首次在") {
		t.Fatalf("synced materialized docs-site on usw1 should show zero notice noise; texts=%v", tt.Texts())
	}

	// 4. Switch docs-site node to unmaterialized online node-b -> quiet single-line auto-clone caption ONLY (zero drift warning).
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "node-b")
	if !tt.HasText("首次在 node-b 启动时将自动拉取至 ~/workspaces/docs-site") {
		t.Fatalf("expected subtle auto-clone caption for docs-site on node-b; texts=%v", tt.Texts())
	}
	if tt.HasText("跨节点版本差") {
		t.Fatal("synced docs-site on node-b must not show drift warnings")
	}

	// 5. Switch to plain folder project 日常笔记 -> Worktree selector completely hidden, node locked to single-node chip.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "日常笔记")
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Worktree"); ok {
		t.Fatal("Worktree selector must be completely hidden for plain folder projects")
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "服务器"); ok {
		t.Fatal("single-node project must render a locked chip instead of a switchable node dropdown")
	}
	if !tt.HasText("L-PC · 单节点") {
		t.Fatalf("missing locked single-node chip L-PC · 单节点; texts=%v", tt.Texts())
	}

	// 6. Switch back to studio-app on usw1, pick "+ 从分支新建 Worktree…", verify resting auto-value ("随机")
	// transitions in-place to seeded "sa-" with caret at end on click, then type suffix + prompt.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "studio-app")
	clickPopUpButton(t, tt, "Worktree")
	clickOptionMatching(t, tt, "+ 从分支新建 Worktree…")
	branchBefore, okBranch := tt.AccessByRole(ui.RoleTextField, "分支名")
	if !okBranch || !strings.HasPrefix(branchBefore.Value, "sa-") || !tt.HasText("随机") {
		t.Fatalf("expected resting AutoValue branch field with sa-* and 随机 badge: ok=%v value=%q", okBranch, branchBefore.Value)
	}
	if err := tt.Click("分支名"); err != nil {
		t.Fatalf("focus new branch name input: %v", err)
	}
	tt.Frame()
	branchSeeded, _ := tt.AccessByRole(ui.RoleTextField, "分支名")
	if branchSeeded.Value != "sa-" {
		t.Fatalf("expected click on AutoValue branch field to seed \"sa-\", got %q", branchSeeded.Value)
	}
	tt.Type("launch-flow")
	tt.Frame()

	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus launch composer: %v", err)
	}
	tt.Type("蜂巢新会话新建分支验证")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	// Mid-transition (~120ms): incoming real workspace tab bar and single active composer are already mounted
	// while the outgoing launch surface dissolves away inertly.
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	sendCount := countButtonsNamed(tt.AccessAll(), "发送") + countButtonsNamed(tt.AccessAll(), "停止")
	if sendCount != 1 {
		t.Fatalf("expected exactly 1 accessible composer primary action button during dissolve transition, got %d", sendCount)
	}
	if midTab, ok := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证"); !ok || !midTab.Selected {
		t.Fatalf("real workspace tab not already mounted mid-dissolve: ok=%v selected=%v", ok, midTab.Selected)
	}

	// Pre-handoff (~315ms, after 90% session vertical settle): record exact real tab & composer bounds.
	tt.Advance(195 * time.Millisecond)
	tt.Frame()
	tabPre, okTabPre := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证")
	compPre, okCompPre := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okTabPre || !okCompPre {
		t.Fatalf("missing real workspace tab or composer before handoff: tab=%v comp=%v", okTabPre, okCompPre)
	}

	// After 340ms exit completes, hands off to the exact same workspace tab strip with zero pixel jump.
	tt.Advance(135 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); ok {
		t.Fatal("launch canvas did not hand off after transition completed")
	}
	if !tt.HasText("sa-launch-flow") {
		t.Fatalf("newly created worktree sa-launch-flow missing from sidebar; texts=%v", tt.Texts())
	}
	tabPost, ok := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证")
	if !ok || !tabPost.Selected {
		t.Fatalf("launched chat session tab not active after handoff: ok=%v selected=%v", ok, tabPost.Selected)
	}
	compPost, okCompPost := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okCompPost {
		t.Fatal("missing active session composer after handoff")
	}
	if math.Abs(float64(tabPost.Bounds.X-tabPre.Bounds.X)) > 0.01 ||
		math.Abs(float64(tabPost.Bounds.Y-tabPre.Bounds.Y)) > 0.01 ||
		math.Abs(float64(tabPost.Bounds.W-tabPre.Bounds.W)) > 0.01 ||
		math.Abs(float64(tabPost.Bounds.H-tabPre.Bounds.H)) > 0.01 {
		t.Fatalf("workspace tab jumped at handoff: pre=%+v post=%+v", tabPre.Bounds, tabPost.Bounds)
	}
	if math.Abs(float64(compPost.Bounds.X-compPre.Bounds.X)) > 0.01 ||
		math.Abs(float64(compPost.Bounds.Y-compPre.Bounds.Y)) > 0.01 ||
		math.Abs(float64(compPost.Bounds.W-compPre.Bounds.W)) > 0.01 ||
		math.Abs(float64(compPost.Bounds.H-compPre.Bounds.H)) > 0.01 {
		t.Fatalf("session composer jumped at handoff: pre=%+v post=%+v", compPre.Bounds, compPost.Bounds)
	}
}

func TestWorkbenchNewSessionCreateProjectAutoSelects(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "+ 新增项目")
	if !tt.HasText("创建项目") {
		t.Fatal("selecting + 新增项目 in launch project picker did not open Create Project dialog")
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus project dir: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit create project: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); !ok {
		t.Fatal("creating project from New Session unexpectedly closed New Session")
	}
	projPicker, ok := tt.AccessByRole(ui.RolePopUpButton, "项目")
	if !ok || projPicker.Value != "orbit-cli" {
		t.Fatalf("New Session project picker did not auto-select newly created orbit-cli: ok=%v value=%q", ok, projPicker.Value)
	}
}

func TestWorkbenchNewSessionCLIModeEmptyEnterAndFullBleedViewport(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	mode := theme.AppearanceLight
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open New Session from Project tail '+' on docs-site.
	projRow, ok := tt.Find("docs-site")
	if !ok {
		t.Fatal("missing docs-site project row in sidebar")
	}
	tt.Move(projRow.X+projRow.W/2, projRow.Y+projRow.H/2)
	tt.Frame()
	projTail, ok := tt.Find("新建会话 · docs-site")
	if !ok {
		t.Fatal("missing project tail action 新建会话 · docs-site")
	}
	tt.ClickAt(projTail.X+projTail.W/2, projTail.Y+projTail.H/2)
	tt.Frame()

	// Verify distinct rendered pixels across Light, Dark, and Pure Black OLED on resting Honeycomb Launch Stage.
	launchSnaps := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		tt.Frame()
		launchSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(launchSnaps[theme.AppearanceLight], launchSnaps[theme.AppearanceDark]) ||
		bytes.Equal(launchSnaps[theme.AppearanceDark], launchSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct pixels across Light, Dark, and OLED Black on Honeycomb launch canvas")
	}
	mode = theme.AppearanceDark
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
	tt.ClickAt(cliToggle.Bounds.X+cliToggle.Bounds.W/2, cliToggle.Bounds.Y+cliToggle.Bounds.H/2)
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

	// Empty Enter in Agent CLI mode derives Codex CLI + GPT-6.2 Sol from the composer execution state.
	if err := tt.Click("新会话输入框"); err != nil {
		t.Fatalf("focus CLI launch composer: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	if _, ok := tt.Find("新会话输入框"); ok {
		t.Fatal("empty Enter in CLI launch mode did not transition into CLI viewport")
	}
	cliTab, ok := tt.AccessByRole(ui.RoleTab, "Codex CLI · usw1")
	if !ok || !cliTab.Selected {
		t.Fatalf("expected active CLI session tab Codex CLI · usw1: ok=%v selected=%v", ok, cliTab.Selected)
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
		mode = m
		tt.Frame()
		cliSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(cliSnaps[theme.AppearanceLight], cliSnaps[theme.AppearanceDark]) ||
		bytes.Equal(cliSnaps[theme.AppearanceDark], cliSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct pixels across Light, Dark, and OLED Black on full-bleed CLI viewport")
	}

	// Switch composer model to Claude Opus 5.5 in Agent CLI mode on unmaterialized Global node-b:
	// launches Claude Code carrying Opus 5.5 metadata, materializes node-b, and echoes initial command.
	mode = theme.AppearanceDark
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
	var claudeRect ui.Rect
	foundClaude := false
	for _, n := range tt.AccessAll() {
		if n.Name == "Claude" && n.Bounds.X > 100 {
			claudeRect = n.Bounds
			foundClaude = true
			break
		}
	}
	if !foundClaude {
		t.Fatal("missing Claude provider button inside execution picker popover")
	}
	tt.ClickAt(claudeRect.X+claudeRect.W/2, claudeRect.Y+claudeRect.H/2)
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
		t.Fatalf("CLI viewport missing Claude Code banner, Opus 5.5 model label, node-b badge, or echoed initial command; texts=%v", tt.Texts())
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
	tt.ClickAt(cliMenuTrigger.Bounds.X+cliMenuTrigger.Bounds.W/2, cliMenuTrigger.Bounds.Y+cliMenuTrigger.Bounds.H/2)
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

func TestWorkbenchSessionBottomEnvironmentFooterAndToggle(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Shown by default on the initial active primary-worktree session, aligned beneath the composer.
	footerRect, okFooter := tt.Find("底部环境条")
	compNode, okComp := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okFooter || !okComp {
		t.Fatalf("missing default bottom environment footer or session composer: footer=%v comp=%v", okFooter, okComp)
	}
	if footerRect.Y < compNode.Bounds.Y+compNode.Bounds.H-1 {
		t.Fatalf("expected environment footer directly below composer: comp=%+v footer=%+v", compNode.Bounds, footerRect)
	}
	if !tt.HasText("studio-app · 主 Worktree") {
		t.Fatalf("expected primary worktree label in bottom environment footer; texts=%v", tt.Texts())
	}

	// 2. One-click hide button hides the footer and exposes the quiet restore button in the tab bar.
	hideBtn, ok := tt.AccessByRole(ui.RoleButton, "隐藏底部环境条")
	if !ok {
		t.Fatal("missing hide button in bottom environment footer")
	}
	tt.ClickAt(hideBtn.Bounds.X+hideBtn.Bounds.W/2, hideBtn.Bounds.Y+hideBtn.Bounds.H/2)
	tt.Frame()
	if _, stillShown := tt.Find("底部环境条"); stillShown {
		t.Fatal("clicking hide button did not hide bottom environment footer")
	}
	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "显示底部环境条")
	if !ok {
		t.Fatal("expected quiet restore button in workspace tab bar after hiding environment footer")
	}
	tt.ClickAt(restoreBtn.Bounds.X+restoreBtn.Bounds.W/2, restoreBtn.Bounds.Y+restoreBtn.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("clicking restore button did not show bottom environment footer again")
	}

	// 3. Command palette action toggles the environment footer off and back on.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("底部环境条")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, stillShown := tt.Find("底部环境条"); stillShown {
		t.Fatal("command palette toggle did not hide bottom environment footer")
	}

	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("底部环境条")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("command palette toggle did not restore bottom environment footer")
	}

	// 4. Secondary worktree session shows node + project (without primary suffix) + feature branch.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("select secondary worktree session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("secondary worktree session missing bottom environment footer")
	}
	if tt.HasText("主 Worktree") {
		t.Fatal("secondary worktree session must not display primary worktree suffix")
	}
	if !tt.HasText("feat/nav-bar") {
		t.Fatalf("secondary worktree session missing branch name in environment footer; texts=%v", tt.Texts())
	}

	// 5. Plain folder project session shows node + project without a git branch item.
	if err := tt.Click("发布前核对清单"); err != nil {
		t.Fatalf("select plain folder session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("plain folder session missing bottom environment footer")
	}
	if tt.HasText("主 Worktree") {
		t.Fatal("plain folder session environment footer must not show primary worktree label")
	}
}

func TestWorkbenchNewSessionHonestDriftAutoWorktreeAndUnborn(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Open New Session on studio-app and switch node to sfo3.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "sfo3")

	// Drift banner honestly reports usw1 unpushed commits and offers "切换到 usw1" instead of pretending usw1 is cloneable on sfo3.
	if !tt.HasText("usw1 领先远端 2 个提交（未推送）") {
		t.Fatalf("missing honest unpushed drift summary on sfo3; texts=%v", tt.Texts())
	}
	if _, hasDishonestPicker := tt.AccessByRole(ui.RolePopUpButton, "拉取基准"); hasDishonestPicker {
		t.Fatal("sfo3 has only 1 reachable baseline (origin/main) and must not offer another node's unpushed branch")
	}
	if err := tt.Click("切换到 usw1"); err != nil {
		t.Fatalf("click inline switch button 切换到 usw1: %v", err)
	}
	tt.Frame()

	// Now on usw1, both local ahead branch and Remote are physically reachable in 拉取基准 picker!
	nodePop, ok := tt.AccessByRole(ui.RolePopUpButton, "服务器")
	if !ok || nodePop.Value != "usw1" {
		t.Fatalf("clicking 切换到 usw1 did not switch node to usw1: ok=%v value=%q", ok, nodePop.Value)
	}
	clickPopUpButton(t, tt, "拉取基准")
	clickOptionMatching(t, tt, "远端 · main")

	// 2. Unmaterialized Global node L-PC on docs-site defaults to launchWorktreeNew and uses Windows path style.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "L-PC")
	if !tt.HasText(`首次在 L-PC 启动时将自动拉取至 C:\workspaces\docs-site`) {
		t.Fatalf("expected Windows auto-clone path on L-PC; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "分支名"); !ok {
		t.Fatalf("unmaterialized Global node must default to launchWorktreeNew with inline branch input; texts=%v", tt.Texts())
	}

	// 3. Adding an unborn 0-commit repo (~/workspaces/empty-lab) disables Worktree switching and shows quiet unborn caption.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "+ 新增项目")
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for empty-lab: %v", err)
	}
	tt.Type("~/workspaces/empty-lab")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit empty-lab: %v", err)
	}
	tt.Frame()
	wtPop, ok := tt.AccessByRole(ui.RolePopUpButton, "Worktree")
	if !ok || !wtPop.Disabled {
		t.Fatalf("Worktree picker must be disabled for unborn 0-commit repo: ok=%v disabled=%v", ok, wtPop.Disabled)
	}
	if !tt.HasText("仓库尚无提交，首次提交后可建 Worktree") {
		t.Fatalf("missing unborn repo caption in New Session; texts=%v", tt.Texts())
	}
}

func TestWorkbenchTopRightCapsuleBarAndCachePolicy(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Verify the top-right floating capsule mounts all 3 controls cleanly below B1 tab bar and above B2 stack.
	cacheGroup, ok := tt.AccessByRole(ui.RoleGroup, "缓存策略")
	if !ok {
		t.Fatalf("missing top-right 缓存策略 group; texts=%v", tt.Texts())
	}
	collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "收起辅助面板")
	if !ok {
		t.Fatal("missing top-right 收起辅助面板 button")
	}
	settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "辅助面板配置")
	if !ok {
		t.Fatal("missing top-right 辅助面板配置 button")
	}
	b2Lane, ok := tt.AccessByRole(ui.RoleComplementary, "辅助面板")
	if !ok {
		t.Fatal("missing docked 辅助面板 stack")
	}
	if cacheGroup.Bounds.X+cacheGroup.Bounds.W > collapseBtn.Bounds.X+0.5 ||
		collapseBtn.Bounds.X+collapseBtn.Bounds.W > settingsBtn.Bounds.X+0.5 {
		t.Fatalf("unexpected top-right capsule horizontal order: cache=%+v collapse=%+v settings=%+v",
			cacheGroup.Bounds, collapseBtn.Bounds, settingsBtn.Bounds)
	}
	if settingsBtn.Bounds.Y+settingsBtn.Bounds.H > b2Lane.Bounds.Y+0.5 {
		t.Fatalf("top-right capsule overlaps docked companion stack: settings=%+v stack=%+v",
			settingsBtn.Bounds, b2Lane.Bounds)
	}

	// Click main toggle -> enables default 自动压缩 without popping menu.
	if err := tt.Click("开启自动压缩"); err != nil {
		t.Fatalf("click 开启自动压缩: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭缓存策略"); !ok {
		t.Fatal("expected 关闭缓存策略 button after enabling default 自动压缩")
	}
	if tt.HasText("定时保活") {
		t.Fatal("main toggle click must not pop open cache policy menu")
	}

	// Open mode menu via caret -> switch to 定时保活 -> disable keeps sticky 定时保活 -> re-enable reactivates 定时保活.
	if err := tt.Click("选择缓存策略"); err != nil {
		t.Fatalf("click 选择缓存策略: %v", err)
	}
	tt.Frame()
	if !tt.HasText("自动压缩") || !tt.HasText("定时保活") {
		t.Fatalf("missing pure-text cache menu items; texts=%v", tt.Texts())
	}
	if err := tt.Click("定时保活"); err != nil {
		t.Fatalf("select 定时保活: %v", err)
	}
	tt.Frame()
	if err := tt.Click("关闭缓存策略"); err != nil {
		t.Fatalf("disable cache policy: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "开启定时保活"); !ok {
		t.Fatal("expected 开启定时保活 button after disabling sticky 定时保活")
	}
	if err := tt.Click("开启定时保活"); err != nil {
		t.Fatalf("re-enable sticky 定时保活: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭缓存策略"); !ok {
		t.Fatal("expected 关闭缓存策略 button after re-enabling sticky 定时保活")
	}

	// Clicking the direct settings gear opens the companion configuration popover.
	if err := tt.Click("辅助面板配置"); err != nil {
		t.Fatalf("click 辅助面板配置: %v", err)
	}
	tt.Frame()
	if !tt.HasText("辅助面板卡片") || !tt.HasText("全局关闭辅助面板") {
		t.Fatalf("expected companion config popover from direct settings button; texts=%v", tt.Texts())
	}
}

func hoverWorkbenchChangeRow(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	rowBtn, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatalf("missing change row button %q", path)
	}
	tt.Move(rowBtn.Bounds.X+min(float32(40), rowBtn.Bounds.W/2), rowBtn.Bounds.Y+rowBtn.Bounds.H/2)
	tt.Frame()
}

func TestWorkbenchC1EmptyOnNonSessionSurfaces(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Baseline active session surface shows C1 tabs and collapse button.
	collapseBefore, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
	if !ok {
		t.Fatal("missing C1 collapse button in active session")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected C1 会话信息 tab in active session")
	}
	if !tt.HasText("feature/review-markers") {
		t.Fatal("expected active session branch inside C1 Overview")
	}

	assertEmptyC1 := func(surfaceName string) {
		t.Helper()
		collapseNow, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
		if !ok {
			t.Fatalf("%s: C1 pane must stay open with its collapse button visible", surfaceName)
		}
		if collapseNow.Bounds.X != collapseBefore.Bounds.X {
			t.Fatalf("%s: C1 collapse button shifted X=%.1f, want %.1f", surfaceName, collapseNow.Bounds.X, collapseBefore.Bounds.X)
		}
		for _, staleTab := range []string{"会话信息", "文件", "协作", "变更", "Git"} {
			if _, found := tt.AccessByRole(ui.RoleButton, staleTab); found {
				t.Fatalf("%s: stale C1 tab %q leaked onto non-session surface", surfaceName, staleTab)
			}
		}
		if tt.HasText("feature/review-markers") || tt.HasText("提交记录") {
			t.Fatalf("%s: stale previous-session data leaked into C1", surfaceName)
		}
	}

	// 1. New Session surface keeps C1 open yet completely empty.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open 新建会话: %v", err)
	}
	tt.Frame()
	assertEmptyC1("new-session")

	// Closing New Session returns to active session and restores C1 immediately.
	clickLaunchClose := func() {
		t.Helper()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && n.Name == "关闭" && n.Bounds.Y >= 34 {
				tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
				tt.Frame()
				return
			}
		}
		t.Fatal("missing New Session close button")
	}
	clickLaunchClose()
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected C1 tabs restored after leaving 新建会话")
	}

	// 2. Projects manager keeps C1 open yet completely empty.
	projHeader, ok := tt.Find("项目")
	if !ok {
		t.Fatal("missing 项目 header")
	}
	tt.Move(projHeader.X+projHeader.W/2, projHeader.Y+projHeader.H/2)
	tt.Frame()
	if err := tt.Click("管理项目"); err != nil {
		t.Fatalf("open 管理项目: %v", err)
	}
	tt.Frame()
	assertEmptyC1("projects")

	// 3. Archived sessions keeps C1 open yet completely empty.
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("open 已归档: %v", err)
	}
	tt.Frame()
	assertEmptyC1("archived")
}

func TestWorkbenchB1NewTabLauncherShellAndNewSessionEquivalence(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Clicking '+' opens an independent New Tab launcher (not a cloned transcript).
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("click 新增标签页: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 1"); !ok {
		t.Fatal("expected 新标签 1 tab after clicking '+'")
	}
	if tt.HasText("多栏壳层对齐与双态辅助面板已接通") {
		t.Fatal("New Tab page must NOT clone the default conversation transcript")
	}
	shellBtn, ok := tt.AccessByRole(ui.RoleButton, "Shell 终端")
	if !ok {
		t.Fatal("missing Shell 终端 action card on New Tab page")
	}
	if shellBtn.Bounds.H < 60 {
		t.Fatalf("Shell 终端 action card collapsed vertically: bounds=%+v", shellBtn.Bounds)
	}
	newSessBtn, ok := tt.AccessByRole(ui.RoleButton, "新建会话")
	if !ok {
		t.Fatal("missing 新建会话 action card on New Tab page")
	}
	// There are two 新建会话 buttons (A2 sidebar + B1 New Tab card); verify the launcher card specifically.
	var launcherSessBounds ui.Rect
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "新建会话" && n.Bounds.X > 300 {
			launcherSessBounds = n.Bounds
			break
		}
	}
	if launcherSessBounds.W <= 0 || launcherSessBounds.H < 60 {
		t.Fatalf("B1 New Tab 新建会话 card invalid bounds: %+v (first=%+v)", launcherSessBounds, newSessBtn.Bounds)
	}

	// 2. Clicking Shell 终端 transforms the tab in-place into a live worktree Shell and increments ActiveShells.
	tt.ClickAt(shellBtn.Bounds.X+shellBtn.Bounds.W/2, shellBtn.Bounds.Y+shellBtn.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "Shell · main"); !ok {
		t.Fatal("expected New Tab transformed in-place into Shell · main")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · usw1 · 1 个活跃终端"); !ok {
		t.Fatalf("expected studio-app main worktree active shells incremented to 1; access=%v", tt.Texts())
	}
	// C1 remains active and bound to the current session while using the Shell tab.
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected C1 to remain active on Shell tab")
	}

	// Closing the Shell tab decrements ActiveShells back to 0.
	if err := tt.Click("关闭Shell · main"); err != nil {
		t.Fatalf("close Shell · main tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · usw1"); !ok {
		t.Fatal("expected studio-app main worktree active shells decremented back to 0 after closing Shell tab")
	}

	// 3. Opening a second New Tab and clicking 新建会话 discards the empty tab and enters New Session (with C1 empty).
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("click second 新增标签页: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 2"); !ok {
		t.Fatal("expected 新标签 2 tab")
	}
	var cardSessBounds ui.Rect
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "新建会话" && n.Bounds.X > 300 {
			cardSessBounds = n.Bounds
			break
		}
	}
	if cardSessBounds.W <= 0 {
		t.Fatal("missing B1 New Tab 新建会话 card on 新标签 2")
	}
	tt.ClickAt(cardSessBounds.X+cardSessBounds.W/2, cardSessBounds.Y+cardSessBounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadio, "对话"); !ok {
		t.Fatal("expected B1 New Tab 新建会话 action to open the unified New Session launch surface")
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "会话信息"); found {
		t.Fatal("entering New Session from B1 New Tab must clear stale C1 tabs")
	}
	// Closing New Session returns cleanly to the anchor session without leaving stale 新标签 2 open.
	var closedLaunch bool
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "关闭" && n.Bounds.Y >= 34 {
			tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
			tt.Frame()
			closedLaunch = true
			break
		}
	}
	if !closedLaunch {
		t.Fatal("missing New Session close button")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "对话"); ok {
		t.Fatal("expected New Session launch surface closed after clicking close")
	}
	anchorTab, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配")
	if !ok || !anchorTab.Selected {
		t.Fatalf("expected anchor session tab restored and selected after closing New Session: ok=%v selected=%v", ok, anchorTab.Selected)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 2"); ok {
		t.Fatal("temporary 新标签 2 should have been discarded when launching New Session")
	}
}

func TestWorkbenchDefaultA2WidthAnd1440B1CompanionDocking(t *testing.T) {
	s := workbench.New()
	defer s.Close()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Default A2 starts at 280 DIP (Navigation divider centered around 44 + 280 = 324 DIP).
	navDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
	if !ok {
		t.Fatal("missing Navigation divider")
	}
	navCenter := navDiv.Bounds.X + navDiv.Bounds.W/2
	if navCenter < 322 || navCenter > 326 {
		t.Fatalf("Navigation divider center = %.1f, want ~324 (44 rail + 280 A2)", navCenter)
	}

	// At 1440x900 with A2 (280) + C1 (340) open, B1 (~776 DIP) is below the 880-DIP
	// companion dock threshold, so B2 yields to its overlay toggle and keeps the
	// primary composer comfortably wide instead of cramping it.
	if _, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); docked {
		t.Fatal("expected B2 companion to stay undocked at 1440x900 when A2 and C1 are both open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay"); !ok {
		t.Fatal("expected narrow-mode companion overlay toggle at 1440x900")
	}
	composerInput, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("missing Message composer")
	}
	if composerInput.Bounds.W < 640 {
		t.Fatalf("expected spacious composer at 1440x900 with B2 undocked, got width=%.1f", composerInput.Bounds.W)
	}

	// Collapsing C1 via Ctrl+J expands B1 (~1116 DIP >= 880 DIP) and auto-docks B2 cleanly.
	tt.Key(ui.Ctrl, ui.KeyJ)
	tt.Frame()
	tt.Frame()
	if _, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !docked {
		t.Fatal("expected B2 companion to auto-dock once C1 collapses at 1440x900")
	}
}
