package workbench_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchB2DualModeAutoCollapseOverlayAndContextMenu(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Wide desktop (1600x900, workspace ~936 DIP >= 880 DIP): companion renders docked alongside workspace
	// with 3 default visible cards in order: Environment -> Context -> Collaboration
	// (Execution plan is optional and off by default because WorkingBar carries quick Todo).
	b2Lane, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatalf("expected docked companion panel in 1600x900 viewport; texts=%v", tt.Texts())
	}
	wantCards := []string{"Environment", "Context", "Collaboration"}
	var prevCardY float32 = -1
	for _, want := range wantCards {
		cardBtn, ok := tt.AccessByRole(ui.RoleDisclosure, want)
		if !ok {
			t.Fatalf("expected companion card disclosure %q in docked lane; texts=%v", want, tt.Texts())
		}
		if prevCardY >= 0 && cardBtn.Bounds.Y <= prevCardY {
			t.Fatalf("expected companion default card order %v: %q at Y=%.1f should be below previous Y=%.1f",
				wantCards, want, cardBtn.Bounds.Y, prevCardY)
		}
		prevCardY = cardBtn.Bounds.Y
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution plan"); ok {
		t.Fatal("expected Execution plan card hidden in companion by default (WorkingBar holds quick Todo)")
	}
	// WorkingBar TopTray stays mounted in quiet settled state above Composer, alongside transcript controls.
	if !tt.HasText("Completed") || !tt.HasText("Question") || !tt.HasText("Apply & confirm") {
		t.Fatalf("expected settled WorkingBar and transcript Q&A card mounted; texts=%v", tt.Texts())
	}
	composerInput, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("expected session composer text field")
	}
	if composerInput.Bounds.X+composerInput.Bounds.W > b2Lane.Bounds.X+1 {
		t.Fatalf("composer right edge %.1f overlaps docked companion left edge %.1f",
			composerInput.Bounds.X+composerInput.Bounds.W, b2Lane.Bounds.X)
	}
	dockedCenterX := composerInput.Bounds.X + composerInput.Bounds.W/2

	// 2. Manual toggle via fixed top-right anchor collapses docked companion (icon-only, no bare count) and re-centers composer right.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatalf("collapse companion: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected docked companion lane hidden after collapsing")
	}
	collapsedAnchor, ok := tt.AccessByRole(ui.RoleButton, "Expand companion panel")
	if !ok {
		t.Fatal("expected collapsed companion icon-only anchor button")
	}
	if collapsedAnchor.Bounds.W > 34 {
		t.Fatalf("expected icon-only collapsed companion anchor without bare count text; got width=%.1f", collapsedAnchor.Bounds.W)
	}
	composerCollapsed, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("expected session composer after collapsing companion")
	}
	collapsedCenterX := composerCollapsed.Bounds.X + composerCollapsed.Bounds.W/2
	if collapsedCenterX <= dockedCenterX+20 {
		t.Fatalf("expected composer to shift right & re-center when companion collapses: dockedCenter=%.1f collapsedCenter=%.1f",
			dockedCenterX, collapsedCenterX)
	}

	// Re-expand docked companion before testing inspector unlimited drag.
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatalf("re-expand companion: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked companion lane restored after expanding")
	}

	// 3. Drag inspector wide so workspace drops below 880 DIP: inspector must NOT be blocked by companion,
	// docked companion auto-collapses, narrow click opens floating overlay without moving inspector,
	// and dragging inspector back right auto-restores docked companion.
	toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider")
	}
	startDivX := toolDiv.Bounds.X
	dragWorkbenchDivider(tt, toolDiv.Bounds, -420)
	tt.Frame()
	tt.Frame()
	wideDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
	if !ok {
		t.Fatal("missing Tool divider after dragging inspector wide")
	}
	if startDivX-wideDiv.Bounds.X < 350 {
		t.Fatalf("expected inspector unlimited drag without companion blocking: startX=%.1f wideX=%.1f", startDivX, wideDiv.Bounds.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected docked companion to auto-collapse when inspector narrows workspace below 880 DIP")
	}

	// Narrow-mode left click opens floating overlay popover over workspace without pushing inspector back.
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatalf("open narrow companion overlay: %v", err)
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
		t.Fatalf("narrow companion overlay must not push inspector divider: before=%.1f after=%.1f", wideDiv.Bounds.X, overlayDiv.Bounds.X)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
		t.Fatal("expected Escape to dismiss narrow companion floating overlay")
	}

	// Drag inspector back right -> workspace >= 880 DIP auto-restores docked companion!
	dragWorkbenchDivider(tt, wideDiv.Bounds, 420)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked companion to auto-restore after dragging inspector back right")
	}

	// 4. Right-click anchor configuration popover: drag-to-reorder cards, toggle card switch, & global disable.
	anchor, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
	if !ok {
		t.Fatal("missing companion anchor button")
	}
	tt.RightClickAt(anchor.Bounds.Center())
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Companion cards") || !tt.HasText("Drag to reorder") || !tt.HasText("Disable docked panel globally") {
		t.Fatalf("expected companion right-click reorder config popover; texts=%v", tt.Texts())
	}

	// Enable Execution plan switch so all 4 cards render, then drag it to slot 1 above Environment.
	planSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Execution plan")
	if !ok {
		t.Fatalf("missing Execution plan toggle switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(planSwitch.Bounds.Center())
	tt.Frame()
	tt.Frame()

	// Drag "Execution plan" row (slot 4) up onto "Environment" row (slot 1) via reorderlist grip.
	planGrip, hasPlanGrip := tt.AccessByRole(ui.RoleButton, "Execution plan, item 4 of 4")
	envGrip, hasEnvGrip := tt.AccessByRole(ui.RoleButton, "Environment, item 1 of 4")
	if !hasPlanGrip || !hasEnvGrip {
		t.Fatalf("expected reorder handles for Execution plan and Environment in config popover; buttons=%v",
			collectAccessRoles(tt.AccessAll(), ui.RoleButton))
	}
	start := planGrip.Bounds.Center()
	end := envGrip.Bounds.Center()
	tt.Press(start, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: start.X, Y: start.Y - 16})
	tt.Frame()
	tt.MoveTo(end)
	tt.Frame()
	tt.Release(end)
	tt.Frame()
	tt.Frame()

	// Verify live docked companion panel now places Execution plan above Environment!
	planAfter, okP := tt.AccessByRole(ui.RoleDisclosure, "Execution plan")
	envAfter, okE := tt.AccessByRole(ui.RoleDisclosure, "Environment")
	if !okP || !okE || planAfter.Bounds.Y >= envAfter.Bounds.Y {
		t.Fatalf("expected dragged Execution plan above Environment in docked companion: planY=%.1f envY=%.1f (okP=%v okE=%v)",
			planAfter.Bounds.Y, envAfter.Bounds.Y, okP, okE)
	}

	// Hide Environment card via its row switch (popover stays open).
	envSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatalf("missing Environment toggle switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(envSwitch.Bounds.Center())
	tt.Frame()
	tt.Frame()
	// Toggle global disable switch -> hides docked lane while keeping anchor available for overlay peek!
	globalSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatalf("missing global disable switch; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(globalSwitch.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("expected global disable to hide docked companion lane even in wide viewport")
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

	// Re-enable docked companion globally via right-click popover.
	peekAnchor, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
	if !ok {
		t.Fatal("missing peek anchor button")
	}
	tt.RightClickAt(peekAnchor.Bounds.Center())
	tt.Frame()
	tt.Frame()
	globalSwitch2, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatalf("missing global disable switch on re-open; switches=%v", collectAccessRoles(tt.AccessAll(), ui.RoleSwitch))
	}
	tt.ClickAt(globalSwitch2.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked companion restored after unchecking global disable")
	}

	// Global disable preserves manual collapse (userOpen=false) across off->on->off.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatalf("manually collapse companion before global toggle test: %v", err)
	}
	tt.Frame()
	tt.Frame()
	collapsedBtn, ok := tt.AccessByRole(ui.RoleButton, "Expand companion panel")
	if !ok {
		t.Fatal("missing collapsed expand anchor")
	}
	tt.RightClickAt(collapsedBtn.Bounds.Center())
	tt.Frame()
	tt.Frame()
	gSw1, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatal("missing global switch while manually collapsed")
	}
	tt.ClickAt(gSw1.Bounds.Center())
	tt.Frame()
	tt.ClickAt(gSw1.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("toggling global disable on->off must preserve manual collapsed userOpen=false preference")
	}
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatalf("re-expand companion after manual collapse test: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// 5. Clicking ↗ jump action in Collaboration reopens collapsed inspector directly to Collaboration.
	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("collapse inspector: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Open collaboration panel"); err != nil {
		t.Fatalf("click companion open collaboration button: %v", err)
	}
	tt.Frame()
	tt.Frame()
	collabBtn, ok := tt.AccessByRole(ui.RoleButton, "Collaboration")
	if !ok || !collabBtn.Checked {
		t.Fatalf("expected companion collaboration jump to reopen inspector on Collaboration panel; ok=%v checked=%v", ok, collabBtn.Checked)
	}
}

func TestWorkbenchTopRightCapsuleBarAndCachePolicy(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Verify the top-right floating capsule mounts all 3 controls cleanly below workspace tab bar and above companion stack.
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
