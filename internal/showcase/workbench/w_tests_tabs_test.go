package workbench_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchB1ScopedTabsAndC1TabPromotion(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Main checkout starts on wb-sess-shell with an isolated session-scoped workspace tab bar.
	if _, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok {
		t.Fatal("missing primary session tab in workspace")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "纯黑主题对比度复核"); ok {
		t.Fatal("main checkout sibling session should NOT share workspace tab bar")
	}

	// Add a new tab via '+' and verify MountActiveOnly mounts only the active tab region.
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("click add workspace tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 1"); !ok {
		t.Fatal("expected new local workspace tab after clicking '+'")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "新标签 1"); !ok {
		t.Fatal("expected active new tab region mounted")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "桌面壳层与侧栏装配"); ok {
		t.Fatal("inactive workspace tab region should remain unmounted under MountActiveOnly")
	}

	// Switch files inside live inspector FilesPanel (via narrow overlay drawer) and promote a file tab via [↗].
	if err := tt.Click("文件"); err != nil {
		t.Fatalf("click 文件: %v", err)
	}
	tt.Frame()
	if err := tt.Click("显示或隐藏文件树"); err != nil {
		t.Fatalf("open inspector FilesPanel drawer: %v", err)
	}
	tt.Frame()
	if err := tt.Click("diagram.svg"); err != nil {
		t.Fatalf("switch inspector FilesPanel to diagram.svg: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Three-pane desktop workbench flow") {
		t.Fatal("expected switching inspector FilesPanel to diagram.svg to display its image caption")
	}
	if err := tt.Click("标签页打开"); err != nil {
		t.Fatalf("click FilesPanel open-in-tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("expected diagram.svg promoted into workspace file tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "新标签 1"); ok {
		t.Fatal("previous workspace tab region should unmount when diagram.svg tab becomes active")
	}

	// Open a diff tab from inspector ChangesPanel via [↗] (OnOpenFileInTab).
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
		t.Fatal("expected view.go · Diff promoted into workspace diff tab")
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
			tt.ClickAt(btn.Bounds.Center())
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
		t.Fatalf("close local workspace tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新标签 1"); ok {
		t.Fatal("closed tab should be removed from workspace")
	}

	// Switching to sibling session on main checkout isolates its workspace tab strip.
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
	tt.MoveTo(wtRow.Center())
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openWT.Center())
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
	tt.ClickAt(sibTab.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("clicking sibling tab tore down worktree union view")
	}
}

func TestWorkbenchB1DiffTabScopeAndCommitIsolation(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Widen inspector so GitPanel shows the commit box and commit detail side-by-side.
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	dragWorkbenchDivider(tt, toolDiv.Bounds, -420)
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
		t.Fatal("missing uncommitted workspace tab view.go · Diff")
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

	// The first view.go tab retains its original diff (PreserveLayout, +88/−20).
	tabViewA, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff (b74e91a)")
	if !ok {
		t.Fatal("lost view.go · Diff (b74e91a) tab")
	}
	tt.ClickAt(tabViewA.Bounds.Center())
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
	tt.ClickAt(tabViewA.Bounds.Center())
	tt.Frame()
	if tt.HasText("该文件当前没有可展示的 Diff") || !hasAccessSubstr("PreserveLayout") {
		t.Fatal("Commit A view.go diff tab lost its content after selecting unrelated commit c31d7f2")
	}
}

func TestWorkbenchB1SessionTabReconciliationAndEmptyPlaceholder(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Archive a sibling session while inspecting its worktree union view -> its anchor is reconciled out cleanly.
	wtNavRow, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar row")
	}
	tt.MoveTo(wtNavRow.Center())
	tt.Frame()
	openNavWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openNavWT.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端"); !ok {
		t.Fatal("expected sibling anchor tab in worktree union view before archiving")
	}
	sessRow, ok := tt.Find("本地构建与单测终端")
	if !ok {
		t.Fatal("missing sidebar row for 本地构建与单测终端")
	}
	tt.RightClickAt(ui.Point{X: sessRow.X + 24, Y: sessRow.Y + sessRow.H/2})
	tt.Advance(200 * time.Millisecond)
	archItem, ok := tt.AccessByRole(ui.RoleMenuItem, "归档")
	if !ok {
		t.Fatal("missing 归档 menu item on session context menu")
	}
	tt.ClickAt(archItem.Bounds.Center())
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
	tt.MoveTo(wtRow.Center())
	tt.Frame()
	openWTBtn, ok := tt.Find("打开现场 · chore/sandbox")
	if !ok {
		t.Fatal("missing 打开现场 · chore/sandbox tail action")
	}
	tt.ClickAt(openWTBtn.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "chore/sandbox"); !ok {
		t.Fatal("expected empty worktree placeholder tab chore/sandbox")
	}
	tt.MoveTo(wtRow.Center())
	tt.Frame()
	newBtn, ok := tt.Find("新建会话 · chore/sandbox")
	if !ok {
		t.Fatal("missing 新建会话 · chore/sandbox tail action")
	}
	tt.ClickAt(newBtn.Center())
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
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open worktree union view on feat/nav-bar: neither anchor tab exposes a close button.
	wtRow, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar row")
	}
	tt.MoveTo(wtRow.Center())
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · feat/nav-bar")
	if !ok {
		t.Fatal("missing 打开现场 · feat/nav-bar tail action")
	}
	tt.ClickAt(openWT.Center())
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
	sidebarRow, ok := tt.Find("本地构建与单测终端")
	if !ok {
		t.Fatal("missing sidebar row for 本地构建与单测终端")
	}
	tt.ClickAt(ui.Point{X: sidebarRow.X + 24, Y: sidebarRow.Y + sidebarRow.H/2})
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
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Seed a workspace scope for an isolated session, add a local tab, then permanently delete it via context menu.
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
		t.Fatal("missing sidebar row 纯黑主题对比度复核")
	}
	tt.RightClickAt(ui.Point{X: sessRect.X + 24, Y: sessRect.Y + sessRect.H/2})
	tt.Advance(200 * time.Millisecond)
	delItem, ok := tt.AccessByRole(ui.RoleMenuItem, "长按删除")
	if !ok {
		t.Fatal("missing 长按删除 action in session context menu")
	}
	deletePoint := delItem.Bounds.Center()
	tt.MoveTo(deletePoint)
	tt.Press(deletePoint, 0)
	tt.Advance(700 * time.Millisecond)
	tt.Release(deletePoint)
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
	tt.MoveTo(wtRect.Center())
	tt.Frame()
	openWT, ok := tt.Find("打开现场 · chore/sandbox")
	if !ok {
		t.Fatal("missing 打开现场 · chore/sandbox tail action")
	}
	tt.ClickAt(openWT.Center())
	tt.Frame()
	if err := tt.Click("新增标签页"); err != nil {
		t.Fatalf("add real live session in empty worktree: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "新会话 #1"); !ok {
		t.Fatal("clicking '+' in empty worktree did not create live session 新会话 #1")
	}
	wtItem, ok := tt.AccessByRole(ui.RoleTreeItem, "chore/sandbox · node-west")
	if !ok || !wtItem.Selected {
		t.Fatalf("clicking '+' in empty worktree exited Worktree union view: ok=%v selected=%v", ok, wtItem.Selected)
	}
	// Hibernate the created session so chore/sandbox passes the safe-remove guard, then remove chore/sandbox.
	newSessRect, ok := tt.Find("新会话 #1")
	if !ok {
		t.Fatal("missing sidebar row for 新会话 #1")
	}
	tt.RightClickAt(ui.Point{X: newSessRect.X + 24, Y: newSessRect.Y + newSessRect.H/2})
	tt.Advance(200 * time.Millisecond)
	hibItem, ok := tt.AccessByRole(ui.RoleMenuItem, "休眠会话")
	if !ok {
		t.Fatal("missing 休眠会话 action on session context menu")
	}
	tt.ClickAt(hibItem.Bounds.Center())
	tt.Frame()
	wtRect, ok = tt.Find("chore/sandbox")
	if !ok {
		t.Fatal("missing chore/sandbox row before removal")
	}
	tt.RightClickAt(wtRect.Center())
	tt.Advance(200 * time.Millisecond)
	remItem, ok := tt.AccessByRole(ui.RoleMenuItem, "长按移除")
	if !ok {
		t.Fatal("missing 长按移除 action in worktree context menu")
	}
	removePoint := remItem.Bounds.Center()
	tt.MoveTo(removePoint)
	tt.Press(removePoint, 0)
	tt.Advance(700 * time.Millisecond)
	tt.Release(removePoint)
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
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Promote diagram.svg into a workspace image tab.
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
		t.Fatalf("promote diagram.svg into workspace tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok {
		t.Fatal("expected diagram.svg workspace tab")
	}

	// Open the imageViewer lightbox by clicking the thumbnail button.
	thumbBtn, ok := tt.AccessByRole(ui.RoleButton, "放大查看：diagram.svg")
	if !ok {
		t.Fatal("missing imageViewer thumbnail button for diagram.svg")
	}
	tt.ClickAt(thumbBtn.Bounds.Center())
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); !open {
		t.Fatal("expected diagram.svg lightbox dialog to open")
	}

	// Returning to this tab after Escape must keep the lightbox closed.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("Escape did not dismiss diagram.svg lightbox")
	}
	sessTab, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing session workspace tab")
	}
	tt.ClickAt(sessTab.Bounds.Center())
	tt.Frame()
	imgTab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg")
	if !ok {
		t.Fatal("missing diagram.svg tab when switching back")
	}
	tt.ClickAt(imgTab.Bounds.Center())
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox dialog auto-reopened when returning to image tab")
	}
}
