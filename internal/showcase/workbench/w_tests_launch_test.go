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

func TestWorkbenchNewSessionHoneycombPreviewAndChatLaunch(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.AdoptAppearance(app)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
		t.Fatal("unexpected CLI kind dropdown beside the integrated menu button")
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

	// Cross-node drift notice appears on studio-app (node-west +2 ahead of remote).
	if !tt.HasText("跨节点版本差：node-west 领先远端 2 个提交") {
		t.Fatalf("expected cross-node drift notice on studio-app; texts=%v", tt.Texts())
	}

	// 2. Temporary exit choreography switcher and preview controls are removed;
	// New Session header remains clean with Close only.
	if tt.HasText("预览退场") || tt.HasText("涟漪退潮") || tt.HasText("重播新建页") {
		t.Fatalf("temporary exit choreography controls must be removed from New Session header; texts=%v", tt.Texts())
	}

	// 3. Switch project to synced docs-site on node-west -> zero drift warning & zero auto-clone caption.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	if tt.HasText("跨节点版本差") || tt.HasText("首次在") {
		t.Fatalf("synced materialized docs-site on node-west should show zero notice noise; texts=%v", tt.Texts())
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
		t.Fatal("single-node project exposed a server picker")
	}
	if !tt.HasText("workstation-a · 单节点") {
		t.Fatalf("missing locked single-node chip workstation-a · 单节点; texts=%v", tt.Texts())
	}

	// 6. Switch back to studio-app on node-west, pick "+ 从分支新建 Worktree…", verify resting auto-value ("随机")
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

	// Key and Advance each end with a 16 ms frame. Include those frames in
	// the sampling times so the second measurement precedes the handoff.
	const frame = 16 * time.Millisecond
	// Mid-transition (~120ms): incoming real workspace tab bar and single active composer are already mounted
	// while the outgoing launch surface dissolves away inertly.
	tt.Advance(120*time.Millisecond - 2*frame)
	sendCount := countButtonsNamed(tt.AccessAll(), "发送") + countButtonsNamed(tt.AccessAll(), "停止")
	if sendCount != 1 {
		t.Fatalf("expected exactly 1 accessible composer primary action button during dissolve transition, got %d", sendCount)
	}
	if midTab, ok := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证"); !ok || !midTab.Selected {
		t.Fatalf("real workspace tab not already mounted mid-dissolve: ok=%v selected=%v", ok, midTab.Selected)
	}

	// Pre-handoff (~315ms, after 90% session vertical settle): record exact real tab & composer bounds.
	tt.Advance(195*time.Millisecond - frame)
	tabPre, okTabPre := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证")
	compPre, okCompPre := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okTabPre || !okCompPre || tabPre.Bounds.Empty() || compPre.Bounds.Empty() {
		t.Fatalf("missing real workspace tab or composer before handoff: tab=%v comp=%v", okTabPre, okCompPre)
	}

	// After 340ms exit completes, hands off to the exact same workspace tab strip with zero pixel jump.
	tt.Advance(135*time.Millisecond - frame)
	if _, ok := tt.Find("新会话输入框"); ok {
		t.Fatal("launch canvas did not hand off after transition completed")
	}
	if !tt.HasText("sa-launch-flow") {
		t.Fatalf("newly created worktree sa-launch-flow missing from sidebar; texts=%v", tt.Texts())
	}
	if tt.HasText("17:12") || tt.HasText("17:28") || !tt.HasText("模拟回复") {
		t.Fatal("new session must start with its own reply and no sample turns")
	}
	tabPost, ok := tt.AccessByRole(ui.RoleTab, "蜂巢新会话新建分支验证")
	if !ok || !tabPost.Selected || tabPost.Bounds.Empty() {
		t.Fatalf("launched chat session tab not active after handoff: ok=%v selected=%v", ok, tabPost.Selected)
	}
	compPost, okCompPost := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okCompPost || compPost.Bounds.Empty() {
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

func TestWorkbenchB1NewTabLauncherShellAndNewSessionEquivalence(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
	// There are two 新建会话 buttons (sidebar + New Tab card); verify the launcher card specifically.
	var launcherSessBounds ui.Rect
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "新建会话" && n.Bounds.X > 300 {
			launcherSessBounds = n.Bounds
			break
		}
	}
	if launcherSessBounds.W <= 0 || launcherSessBounds.H < 60 {
		t.Fatalf("New Tab 新建会话 card invalid bounds: %+v (first=%+v)", launcherSessBounds, newSessBtn.Bounds)
	}

	// 2. Clicking Shell 终端 transforms the tab in-place into a live worktree Shell and increments ActiveShells.
	tt.ClickAt(shellBtn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "Shell · main"); !ok {
		t.Fatal("expected New Tab transformed in-place into Shell · main")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · node-west · 1 个活跃终端"); !ok {
		t.Fatalf("expected studio-app main worktree active shells incremented to 1; access=%v", tt.Texts())
	}
	// The inspector remains active and bound to the current session while using the Shell tab.
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected inspector to remain active on Shell tab")
	}

	// Closing the Shell tab decrements ActiveShells back to 0.
	if err := tt.Click("关闭Shell · main"); err != nil {
		t.Fatalf("close Shell · main tab: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · node-west"); !ok {
		t.Fatal("expected studio-app main worktree active shells decremented back to 0 after closing Shell tab")
	}

	// 3. Opening a second New Tab and clicking 新建会话 discards the empty tab and enters New Session (with inspector empty).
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
		t.Fatal("missing New Tab 新建会话 card on 新标签 2")
	}
	tt.ClickAt(cardSessBounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadio, "对话"); !ok {
		t.Fatal("expected New Tab 新建会话 action to open the unified New Session launch surface")
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "会话信息"); found {
		t.Fatal("entering New Session from New Tab must clear stale inspector tabs")
	}
	// Closing New Session returns cleanly to the anchor session without leaving stale 新标签 2 open.
	var closedLaunch bool
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "关闭" && n.Bounds.Y >= 34 {
			tt.ClickAt(n.Bounds.Center())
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
