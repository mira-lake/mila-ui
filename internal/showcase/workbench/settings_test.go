package workbench_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchHomeButtonExitsArchivedAndProjects(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Open Archived view from sidebar footer, then click rail Home -> must return to workspace session.
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("open archived: %v", err)
	}
	tt.Frame()
	if !tt.HasText("关闭已归档") {
		t.Fatalf("expected archived view to mount; texts=%v", tt.Texts())
	}
	if err := tt.Click("主页"); err != nil {
		t.Fatalf("click Home from archived: %v", err)
	}
	tt.Frame()
	if tt.HasText("关闭已归档") {
		t.Fatal("clicking rail Home must exit Archived view")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "消息输入框"); !ok {
		t.Fatal("expected active session composer after returning Home from Archived")
	}

	// 2. Open Project Management (hover reveal on Projects header), then click rail Home -> must return to workspace session.
	if rect, ok := tt.Find("项目"); ok {
		tt.MoveTo(ui.Point{X: rect.X + 4, Y: rect.Y + 4})
		tt.Frame()
	}
	if err := tt.Click("管理项目"); err != nil {
		t.Fatalf("open project manager: %v", err)
	}
	tt.Frame()
	if !tt.HasText("项目管理") {
		t.Fatalf("expected project manager to mount; texts=%v", tt.Texts())
	}
	if err := tt.Click("主页"); err != nil {
		t.Fatalf("click Home from project manager: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "消息输入框"); !ok {
		t.Fatal("clicking rail Home must exit Project Management back to workspace session")
	}
}

func TestWorkbenchSettingsThreePaneLayoutAndDraggablePreview(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	mode := ui.NewSignal(theme.AppearanceDark)
	appearanceCalled := 0
	var appearanceWidth float32
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(mode)
		wb.View(workbench.Host{
			RenderAppearance: func(width func() float32) {
				appearanceCalled++
				ui.Watch(width, func(next, _ float32) { appearanceWidth = next })
				ui.Text("宿主外观面板已挂载")
			},
		})
	}, 1920, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Record initial inspector bounds before entering Settings.
	inspectorBefore, ok := tt.Find("右侧面板")
	if !ok || inspectorBefore.W < 280 {
		t.Fatalf("expected inspector panel open before Settings: ok=%v bounds=%+v", ok, inspectorBefore)
	}

	// Open Settings -> workspace sidebar/inspector hide; Settings three-pane shell mounts.
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click Settings rail button: %v", err)
	}
	tt.Frame()
	tt.Frame()

	if _, ok := tt.Find("右侧面板"); ok {
		t.Fatal("workspace inspector panel must be hidden while Settings is open")
	}
	if _, ok := tt.Find("左侧栏"); ok {
		t.Fatal("workspace sidebar must be hidden while Settings is open")
	}

	navRect, okNav := tt.Find("设置导航")
	centerRect, okB := tt.Find("设置中心")
	stageRect, okC := tt.Find("实时演示面板")
	if !okNav || !okB || !okC {
		t.Fatalf("expected Settings three-pane shell to mount: nav=%v center=%v stage=%v", okNav, okB, okC)
	}
	if stageRect.W < 340 {
		t.Fatalf("expected right live stage pane >= 340 DIP, got %+v", stageRect)
	}
	if _, okDiv := tt.AccessByRole(ui.RoleSplitter, "工具分隔条"); !okDiv {
		t.Fatal("expected draggable stage splitter in Settings shell")
	}

	// Verify B reading column is horizontally centered inside centerRect at 1920x1080.
	secRect, okSec := tt.Find("Worktree 与层级")
	if !okSec {
		t.Fatal("missing Worktree section heading inside B")
	}
	leftMargin := secRect.X - centerRect.X
	if leftMargin < 100 {
		t.Fatalf("expected B reading column centered inside 1920-wide center pane (leftMargin=%.1f center=%+v sec=%+v)", leftMargin, centerRect, secRect)
	}
	_ = navRect

	// Render cleanly across Moon Light, Moon Dark, and Pure Black OLED.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
	}

	// Collapse C stage via header button -> C hides uniformly across pages and expand button appears in B.
	if err := tt.Click("收起右侧面板"); err != nil {
		t.Fatalf("collapse C stage: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("实时演示面板"); ok {
		t.Fatal("expected C stage pane hidden after clicking collapse")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "展开右侧面板"); !ok {
		t.Fatal("expected expand preview panel button in B when C is collapsed")
	}
	// Switching tabs while user collapsed C must keep C uniformly closed.
	if err := tt.Click("对话与输入"); err != nil {
		t.Fatalf("switch to Conversation while C closed: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("实时演示面板"); ok {
		t.Fatal("C must stay closed across tab changes once user collapsed it")
	}
	if err := tt.Click("展开右侧面板"); err != nil {
		t.Fatalf("expand C stage: %v", err)
	}
	tt.Frame()
	tt.Frame()
	// Now C is open -> stays open with empty body on Conversation & Input, zero B horizontal jump!
	stageConv, okStageConv := tt.Find("实时演示面板")
	centerConv, okCenterConv := tt.Find("设置中心")
	if !okStageConv || !okCenterConv {
		t.Fatalf("expected stable C and B panes on Conversation & Input: stage=%v center=%v", okStageConv, okCenterConv)
	}
	if math.Abs(float64(stageConv.W-stageRect.W)) > 0.5 || math.Abs(float64(centerConv.W-centerRect.W)) > 0.5 {
		t.Fatalf("switching to Conversation & Input must not jump B or C geometry: before B=%+v C=%+v after B=%+v C=%+v", centerRect, stageRect, centerConv, stageConv)
	}
	if tt.HasText("重播演示") || tt.HasText("悬停左侧项切换演示") {
		t.Fatal("empty C pane on Conversation & Input must not render Sidebar stage content")
	}
	if !tt.HasText("实时演示 · 顶部宽舞台（WorkingBar + 输入框 + 环境条）") {
		t.Fatalf("expected wide Top Stage on Conversation & Input tab; texts=%v", tt.Texts())
	}

	// Switch to Appearance & Display -> invokes host RenderAppearance callback; C stays mounted empty at same width.
	if err := tt.Click("外观与显示"); err != nil {
		t.Fatalf("switch to Appearance & Display: %v", err)
	}
	tt.Frame()
	if appearanceCalled == 0 || !tt.HasText("宿主外观面板已挂载") {
		t.Fatalf("expected Host.RenderAppearance to render, calls=%d", appearanceCalled)
	}
	if stageApp, ok := tt.Find("实时演示面板"); !ok || math.Abs(float64(stageApp.W-stageRect.W)) > 0.5 {
		t.Fatalf("C pane must stay open empty at identical width on Appearance page: ok=%v rect=%+v", ok, stageApp)
	}
	checkAppearance := func() {
		t.Helper()
		tt.Frame()
		tt.Frame()
		center, ok := tt.Find("设置中心")
		if !ok || appearanceCalled != 1 || math.Abs(float64(appearanceWidth-(center.W-64))) > 0.5 {
			t.Errorf("appearance width=%v mounts=%d center=%+v", appearanceWidth, appearanceCalled, center)
		}
	}
	checkAppearance()
	tt.Resize(980, 900)
	checkAppearance()
	tt.Resize(1920, 1080)
	checkAppearance()
	for _, label := range []string{"收起右侧面板", "展开右侧面板"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		checkAppearance()
	}

	// Switch to Keybindings -> centered full table inside stable B; C stays mounted empty at same width.
	if err := tt.Click("快捷键"); err != nil {
		t.Fatalf("switch to Keybindings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("展开 / 收起左侧栏") || !tt.HasText("打开设置中心") {
		t.Fatalf("expected workbench shortcuts in Keybindings page; texts=%v", tt.Texts())
	}
	kbGroup, okKB := tt.Find("工作台壳层")
	centerKB, okKBPane := tt.Find("设置中心")
	if !okKB || !okKBPane {
		t.Fatalf("expected Keybindings group and center pane to render: okKB=%v okKBPane=%v", okKB, okKBPane)
	}
	if math.Abs(float64(centerKB.W-centerRect.W)) > 0.5 {
		t.Fatalf("center width must stay stable on Keybindings page: before=%.1f after=%.1f", centerRect.W, centerKB.W)
	}
	leftGap := kbGroup.X - centerKB.X
	if leftGap < 100 {
		t.Fatalf("expected Keybindings centered in wide center pane, got leftGap=%.1f", leftGap)
	}

	// Switch back to Interface -> Sidebar & Worktree -> right preview pane populates again with zero jump.
	if err := tt.Click("界面与交互"); err != nil {
		t.Fatalf("switch back to Interface: %v", err)
	}
	tt.Frame()
	if err := tt.Click("侧栏与 Worktree"); err != nil {
		t.Fatalf("switch back to Sidebar & Worktree: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("实时演示") {
		t.Fatal("expected preview heading to reappear when returning to Sidebar & Worktree")
	}

	// Return Home -> workspace sidebar and inspector must restore with exact untouched width.
	if err := tt.Click("返回工作台"); err != nil {
		t.Fatalf("click Back to workbench: %v", err)
	}
	tt.Frame()
	tt.Frame()
	inspectorAfter, ok := tt.Find("右侧面板")
	if !ok || math.Abs(float64(inspectorAfter.W-inspectorBefore.W)) > 0.5 {
		t.Fatalf("expected inspector restored with identical width %.1f, got ok=%v bounds=%+v", inspectorBefore.W, ok, inspectorAfter)
	}
}

func TestWorkbenchSettingsLiveSyncPresetsAndMicroDemoIdleSettle(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open Settings via Ctrl+, shortcut.
	tt.Key(ui.Ctrl, ui.KeyComma)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("界面与交互") {
		t.Fatalf("expected Ctrl+, to open Settings; texts=%v", tt.Texts())
	}

	// Scroll the centered B controls column down to reach DragCollapse while C stays fixed.
	stageBefore, okStage := tt.Find("实时演示面板")
	if !okStage {
		t.Fatal("expected right C stage pane before scrolling controls")
	}
	centerRect, okCenter := tt.Find("设置中心")
	if !okCenter {
		t.Fatal("expected center settings pane")
	}
	tt.Scroll(centerRect.Center(), 0, 480)
	tt.Frame()
	tt.Frame()
	stageAfter, okStageAfter := tt.Find("实时演示面板")
	if !okStageAfter || stageAfter.Y != stageBefore.Y {
		t.Fatalf("right C stage pane must stay anchored while B scrolls: before=%+v after=%+v", stageBefore, stageAfter)
	}

	// Toggle drag-collapse switch -> live mutates wb.DragCollapse().
	if wb.DragCollapse() {
		t.Fatal("DragCollapse should start false")
	}
	dragSw, ok := tt.AccessByRole(ui.RoleSwitch, "边缘拖拉折叠侧栏")
	if !ok {
		t.Fatal("missing DragCollapse RoleSwitch")
	}
	tt.ClickAt(dragSw.Bounds.Center())
	tt.Frame()
	if !wb.DragCollapse() {
		t.Fatal("expected DragCollapse to become true immediately after toggling in Settings")
	}

	// Trigger micro-demo playback from C header and verify zero idle frames after 2.6s.
	if err := tt.Click("重播演示"); err != nil {
		t.Fatalf("click Replay demo: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if workbench.WorkbenchPending(tt) {
		t.Fatal("settings micro-demo must settle cleanly without pending frames, animations, or timers after duration")
	}

	// Apply Minimal preset: verify Minimal-exclusive setting (HideWorktrees ->
	// Show Worktree hierarchy switch becomes unchecked) actually took effect,
	// then Reset defaults restores both Worktrees and DragCollapse.
	if err := tt.Click("全局极简"); err != nil {
		t.Fatalf("click Minimal preset: %v", err)
	}
	tt.Frame()
	if !tt.HasText("恢复默认") {
		t.Fatal("expected Reset defaults action after applying Minimal preset")
	}
	wtSw, okWT := tt.AccessByRole(ui.RoleSwitch, "显示 Worktree 层级")
	if !okWT || wtSw.Checked {
		t.Fatalf("expected Minimal preset to turn off Show Worktree hierarchy: ok=%v checked=%v", okWT, wtSw.Checked)
	}
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatalf("click Reset defaults: %v", err)
	}
	tt.Frame()
	if wb.DragCollapse() {
		t.Fatal("expected Reset defaults to restore DragCollapse to false")
	}
	wtSwAfter, okWTAfter := tt.AccessByRole(ui.RoleSwitch, "显示 Worktree 层级")
	if !okWTAfter || !wtSwAfter.Checked {
		t.Fatalf("expected Reset defaults to restore Show Worktree hierarchy: ok=%v checked=%v", okWTAfter, wtSwAfter.Checked)
	}
}

func TestWorkbenchSettingsKeybindingsLiveDispatchAndScope(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Open Settings via default Ctrl+, and verify workspace-scoped Ctrl+Shift+H
	// (open archived) does NOT fire while inside Settings.
	tt.Key(ui.Ctrl, ui.KeyComma)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("界面与交互") {
		t.Fatal("expected Ctrl+, to open Settings")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyH)
	tt.Frame()
	if tt.HasText("关闭已归档") {
		t.Fatal("workspace-scoped shortcut must not trigger while Settings is open")
	}

	// Switch to Keybindings and rebind "展开 / 收起左侧栏" from Ctrl+B to Ctrl+Shift+B.
	if err := tt.Click("快捷键"); err != nil {
		t.Fatalf("open Keybindings page: %v", err)
	}
	tt.Frame()
	rec, ok := tt.AccessByRole(ui.RoleButton, "展开 / 收起左侧栏: Control + B")
	if !ok {
		t.Fatalf("missing recorder button for toggle sidebar; texts=%v", tt.Texts())
	}
	tt.ClickAt(rec.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	tt.Frame()
	tt.Frame()

	// Verify Keybindings JSON modal opens and Escape closes it cleanly, then exit
	// Settings via Ctrl+N (an alternate exit path) after switching to Interface
	// and verify transient micro-demo timers are dismissed on exit.
	if err := tt.Click("查看自定义快捷键 JSON"); err != nil {
		t.Fatalf("open keybindings JSON preview: %v", err)
	}
	tt.Frame()
	if !tt.HasText("复制 JSON") && !tt.HasText("keybindings.json") {
		t.Fatalf("expected keybindings JSON dialog to open; texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("复制 JSON") || tt.HasText("keybindings.json") {
		t.Fatal("Escape should close Keybindings JSON dialog")
	}
	if err := tt.Click("界面与交互"); err != nil {
		t.Fatalf("switch to Interface: %v", err)
	}
	tt.Frame()
	if err := tt.Click("重播演示"); err != nil {
		t.Fatalf("start micro-demo: %v", err)
	}
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyN)
	tt.Frame()
	tt.Frame()
	// Returning to Settings must not resume the canceled micro-demo timer.
	tt.Key(ui.Ctrl, ui.KeyComma)
	tt.Frame()
	tt.Frame()
	if tt.HasText("演示中") {
		t.Fatal("leaving Settings via Ctrl+N must dismiss transient micro-demo state")
	}

	// Return to workspace: old Ctrl+B must no longer toggle sidebar, while rebound
	// Ctrl+Shift+B collapses it, and workspace-scoped Ctrl+Shift+H opens Archived.
	if err := tt.Click("返回工作台"); err != nil {
		t.Fatalf("return to workbench: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("左侧栏"); !ok {
		t.Fatal("expected workspace sidebar open initially")
	}
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Frame()
	if _, ok := tt.Find("左侧栏"); !ok {
		t.Fatal("old Ctrl+B binding still toggled sidebar after rebinding to Ctrl+Shift+B")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyB)
	tt.Frame()
	if _, ok := tt.Find("左侧栏"); ok {
		t.Fatal("rebound Ctrl+Shift+B did not collapse workspace sidebar")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyH)
	tt.Frame()
	if !tt.HasText("关闭已归档") {
		t.Fatal("workspace-scoped Ctrl+Shift+H did not open Archived in workspace")
	}
}

func TestWorkbenchSettingsDefaultCachePolicyAppliesOnlyToNewSessions(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Existing session starts with cache policy Off (primary toggle offers "开启自动压缩").
	if _, ok := tt.AccessByRole(ui.RoleButton, "开启自动压缩"); !ok {
		t.Fatalf("expected existing session cache policy initially Off; texts=%v", tt.Texts())
	}

	// Open Settings -> Interface -> Conversation & Input -> set default cache policy to "自动压缩".
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open Settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("对话与输入"); err != nil {
		t.Fatalf("open Conversation & Input tab: %v", err)
	}
	tt.Frame()
	centerRect, okCenter := tt.Find("设置中心")
	if !okCenter {
		t.Fatal("missing Settings center pane")
	}
	tt.Wheel(ui.Point{X: centerRect.X + centerRect.W/2, Y: centerRect.Y + centerRect.H - 80}, 0, 240, false, 0)
	tt.Frame()
	if err := tt.Click("自动压缩"); err != nil {
		t.Fatalf("select Auto compact default cache policy: %v", err)
	}
	tt.Frame()

	// Return to existing session: its policy must remain Off (not retroactively mutated).
	if err := tt.Click("返回工作台"); err != nil {
		t.Fatalf("return to workbench: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "开启自动压缩"); !ok {
		t.Fatal("changing default cache policy retroactively mutated existing session")
	}

	// Launch a brand-new session: it must inherit Auto compact (toggle now offers "关闭自动压缩").
	tt.Key(ui.Ctrl, ui.KeyN)
	tt.Frame()
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "新会话输入框")
	if !ok {
		t.Fatalf("missing New Session composer field; texts=%v", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 20})
	tt.Type("verify new session cache policy")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭缓存策略"); !ok {
		t.Fatalf("newly created session did not inherit Auto compact default cache policy; texts=%v", tt.Texts())
	}
}

func TestWorkbenchSettingsSwitchMultiFrameDragAndCompanionPresetConsistency(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 1920, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open Settings: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// Multi-frame pointer drag on an inverted switch (Show Worktree hierarchy: ON -> OFF).
	wtSw, ok := tt.AccessByRole(ui.RoleSwitch, "显示 Worktree 层级")
	if !ok || !wtSw.Checked {
		t.Fatalf("expected Show Worktree hierarchy ON initially: ok=%v checked=%v", ok, wtSw.Checked)
	}
	y := wtSw.Bounds.Y + wtSw.Bounds.H/2
	xStart := wtSw.Bounds.X + wtSw.Bounds.W - 4
	tt.Press(ui.Point{X: xStart, Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: xStart - 10, Y: y})
	tt.Frame()
	tt.MoveTo(ui.Point{X: wtSw.Bounds.X + 2, Y: y})
	tt.Frame()
	tt.Release(ui.Point{X: wtSw.Bounds.X + 2, Y: y})
	tt.Frame()
	wtAfter, _ := tt.AccessByRole(ui.RoleSwitch, "显示 Worktree 层级")
	if wtAfter.Checked {
		t.Fatal("multi-frame drag on derived switch was canceled instead of toggling OFF")
	}
	// Reset defaults before testing Companion card preset consistency.
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatalf("reset defaults: %v", err)
	}
	tt.Frame()

	// Switch to Companion Panel: toggling Execution Plan ON alone must surface
	// Customized + Reset defaults, and Reset defaults restores it OFF.
	if err := tt.Click("辅助面板"); err != nil {
		t.Fatalf("open Companion Panel tab: %v", err)
	}
	tt.Frame()
	planSw, ok := tt.AccessByRole(ui.RoleSwitch, "执行计划")
	if !ok || planSw.Checked {
		t.Fatalf("expected Execution Plan OFF by default: ok=%v checked=%v", ok, planSw.Checked)
	}
	tt.ClickAt(planSw.Bounds.Center())
	tt.Frame()
	if !tt.HasText("已自定义") || !tt.HasText("恢复默认") {
		t.Fatalf("toggling Execution Plan ON alone must surface Customized + Reset defaults; texts=%v", tt.Texts())
	}
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatalf("reset defaults after enabling Execution Plan: %v", err)
	}
	tt.Frame()
	planAfter, _ := tt.AccessByRole(ui.RoleSwitch, "执行计划")
	if planAfter.Checked || tt.HasText("恢复默认") {
		t.Fatalf("Reset defaults did not restore Execution Plan OFF: checked=%v", planAfter.Checked)
	}

	// Toggling Environment OFF alone must also surface Reset defaults and restore ON.
	envSw, ok := tt.AccessByRole(ui.RoleSwitch, "执行环境")
	if !ok || !envSw.Checked {
		t.Fatalf("expected Environment ON by default: ok=%v checked=%v", ok, envSw.Checked)
	}
	tt.ClickAt(envSw.Bounds.Center())
	tt.Frame()
	if !tt.HasText("已自定义") || !tt.HasText("恢复默认") {
		t.Fatalf("toggling Environment OFF alone must surface Customized + Reset defaults; texts=%v", tt.Texts())
	}
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatalf("reset defaults after hiding Environment: %v", err)
	}
	tt.Frame()
	envAfter, _ := tt.AccessByRole(ui.RoleSwitch, "执行环境")
	if !envAfter.Checked {
		t.Fatal("Reset defaults did not restore Environment ON")
	}
}

func TestWorkbenchSettingsNarrowFoldsSideStageToPinnedStage(t *testing.T) {
	wb := workbench.New()
	t.Cleanup(wb.Close)

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{})
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// At 960 DIP total width (< 1040 breakpoint), C pane hides and Sidebar & Worktree
	// folds cleanly into top PinnedStage inside B.
	if _, ok := tt.Find("实时演示面板"); ok {
		t.Fatal("expected right C pane hidden on narrow 960-DIP viewport")
	}
	if !tt.HasText("实时演示 · 侧栏与 Worktree") {
		t.Fatalf("expected narrow viewport to fold Side Stage into PinnedStage; texts=%v", tt.Texts())
	}
}
