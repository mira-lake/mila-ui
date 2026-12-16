package workbench_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchCollaborationPanelAndOverviewBridge(t *testing.T) {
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

	// Overview's Collaboration section drill-down jumps directly into inspector CollaborationPanel.
	if err := tt.Click("打开协作"); err != nil {
		t.Fatalf("click Overview collaboration bridge: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// FitViewport balances all three active sections evenly on one screen for the dataset.
	if !tt.HasText("上级与兄弟") || !tt.HasText("子会话") || !tt.HasText("子 Agent") || !tt.HasText("files-and-tabs") || !tt.HasText("Token 对齐") || !tt.HasText("焦点回归") || !tt.HasText("审查已读状态的版本归属") {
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
	tt.ClickAt(tagToggle.Bounds.Center())
	tt.Frame()
	if !hasCollabRuntime("运行类型：Agent") || !hasCollabRuntime("运行类型：CLI") {
		t.Fatal("runtime tags should appear when header runtime-tags toggle is on")
	}
	tt.ClickAt(tagToggle.Bounds.Center())
	tt.Frame()
	if hasCollabRuntime("运行类型：Agent") || hasCollabRuntime("运行类型：CLI") {
		t.Fatal("runtime tags should hide again when header runtime-tags toggle is turned off")
	}
	// Sibling Fork row opens slow left-anchored HoverCard with delivery mode/origin/summary,
	// and supports hover subscription toggle without expanding descendants.
	forkSib, ok := tt.AccessByRole(ui.RoleTreeItem, "Token 对齐")
	if !ok {
		t.Fatal("missing Fork sibling row")
	}
	tt.MoveTo(ui.Point{X: forkSib.Bounds.X + 28, Y: forkSib.Bounds.Y + forkSib.Bounds.H/2})
	tt.Frame()
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("已订阅 · 排队") || !tt.HasText("Fork") || !tt.HasText("同级 Fork 会话且已订阅，保持单行平铺显示。") {
		t.Fatalf("expected slow HoverCard to display subscription delivery, origin, and summary; texts=%v", tt.Texts())
	}
	sumRect, ok := tt.Find("同级 Fork 会话且已订阅，保持单行平铺显示。")
	if !ok || sumRect.X+sumRect.W > forkSib.Bounds.X {
		t.Fatalf("expected inspector HoverCard strictly left of row (row.X=%.1f), got %+v", forkSib.Bounds.X, sumRect)
	}
	sibUnsub, ok := tt.Find("取消订阅: Token 对齐")
	if !ok {
		t.Fatal("missing Unsubscribe action on subscribed Fork sibling")
	}
	tt.ClickAt(sibUnsub.Center())
	tt.Frame()
	if _, ok := tt.Find("订阅: Token 对齐"); !ok {
		t.Fatal("toggling sibling subscription did not switch Fork sibling to unwatched state")
	}

	// Resize taller so expanding the 70-item dataset keeps every toggle and deeper row in pointer hit range.
	tt.Resize(1440, 2400)
	tt.Frame()
	tt.Frame()
	for range 3 {
		clicked := false
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "展开剩余") {
				tt.ClickAt(info.Bounds.Center())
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
	tt.MoveTo(ui.Point{X: forkRow.Bounds.X + 24, Y: forkRow.Bounds.Y + forkRow.Bounds.H/2})
	tt.Frame()
	subRect, ok := tt.Find("订阅: 统一审阅标记术语")
	if !ok {
		t.Fatal("missing Subscribe button on unwatched fork child")
	}
	tt.ClickAt(subRect.Center())
	tt.Frame()
	if _, ok := tt.Find("取消订阅: 统一审阅标记术语"); !ok {
		t.Fatal("toggling subscription did not switch fork row to subscribed state")
	}

	// Clicking a subagent row opens it as a tab inside the active workspace tab strip.
	if err := tt.Click("检查键盘与焦点顺序"); err != nil {
		t.Fatalf("click subagent row: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "检查键盘与焦点顺序"); !ok {
		t.Fatal("clicking subagent did not open a workspace tab")
	}

	// Hovering a stoppable subscribed worker reveals Hold-to-stop; quick click does nothing and 600ms hold stops only that node.
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "审查已读状态的版本归属")
	if !ok {
		t.Fatal("missing subscribed Layer-3 subagent tree item")
	}
	tt.MoveTo(row.Bounds.Center())
	tt.Frame()
	stopRect, ok := tt.Find("长按停止: 审查已读状态的版本归属")
	if !ok {
		t.Fatal("missing Hold to stop button for hovered stoppable subagent")
	}
	stopPoint := stopRect.Center()
	tt.ClickAt(stopPoint)
	tt.Frame()
	if !tt.HasText("审查已读状态的版本归属") {
		t.Fatal("quick click on Hold to stop must not stop the worker")
	}
	tt.Press(stopPoint, 0)
	tt.Advance(600 * time.Millisecond)
	tt.Release(stopPoint)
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

	// In an independent worktree, clicking a sibling row activates that existing sibling tab in workspace.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("switch to independent worktree session: %v", err)
	}
	tt.Frame()
	sibRow, ok := tt.AccessByRole(ui.RoleTreeItem, "本地构建与单测终端")
	if !ok {
		t.Fatal("missing sibling row in worktree CollaborationPanel")
	}
	tt.ClickAt(sibRow.Bounds.Center())
	tt.Frame()
	sibTab, ok := tt.AccessByRole(ui.RoleTab, "本地构建与单测终端")
	if !ok || !sibTab.Selected {
		t.Fatalf("clicking sibling in CollaborationPanel did not activate shared workspace tab: ok=%v selected=%v", ok, sibTab.Selected)
	}
}

func TestWorkbenchWorkspaceMarkdownUnifiedHeader(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
	tt.ClickAt(b1Opts.Bounds.Center())
	tt.Frame()
	if !tt.HasText("自动保存") || !tt.HasText("自动换行") || !tt.HasText("缩进宽度") {
		t.Fatalf("expected workspace Markdown options menu items; texts=%v", tt.Texts())
	}
}

func TestWorkbenchInspectorPanelOrderMultiFileTabsAndChatLinks(t *testing.T) {
	s := workbench.New()
	defer s.Close()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.AdoptAppearance(app)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
	tt.ClickAt(copyItem.Bounds.Center())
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
	dragWorkbenchDivider(tt, toolDiv.Bounds, -340)
	tt.Frame()
	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("collapse inspector: %v", err)
	}
	tt.Frame()

	// Clicking @docs/review.md inside the chat transcript reopens collapsed inspector Files directly to review.md alongside README.md!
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
	tt.ClickAt(revTab.Bounds.Center())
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
	if tab, ok := tt.AccessByRole(ui.RoleTab, "README.md"); !ok || !tab.Selected {
		t.Fatalf("closing review.md did not activate README.md: present=%v selected=%v", ok, tab.Selected)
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

func TestWorkbenchSharedPanelPrefsPersistence(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
			t.Fatalf("missing inspector header tab button %q", name)
		}
		tt.ClickAt(target.Bounds.Center())
		tt.Frame()
	}

	// 1. CollaborationPrefs persists filter and ShowRuntimeTags across inspector tab switches.
	clickC1Tab("Collaboration")
	allRadio, ok := tt.AccessByRole(ui.RoleRadio, "All 78")
	if !ok {
		t.Fatalf("missing All 78 segment, texts=%v", tt.Texts())
	}
	tt.ClickAt(allRadio.Bounds.Center())
	tt.Frame()
	tagToggle, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing Show runtime tags toggle")
	}
	tt.ClickAt(tagToggle.Bounds.Center())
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

	// 3. FilesPrefs is shared between inspector FilesPanel and promoted workspace FileView tabs.
	clickC1Tab("Files")
	if err := tt.Click("File view options"); err != nil {
		t.Fatalf("open inspector Files view options: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Auto save"); err != nil {
		t.Fatalf("toggle Auto save in inspector Files: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	if err := tt.Click("Open in Tab"); err != nil {
		t.Fatalf("promote active file to workspace tab: %v", err)
	}
	tt.Frame()
	toolRect, ok := tt.Find("Tool Panel")
	if !ok {
		t.Fatal("missing Tool Panel bounds")
	}
	// Both inspector FilesPanel and workspace FileView expose "File view options"; click the one inside workspace (strictly left of Tool Panel).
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
		t.Fatalf("missing workspace FileView options button left of Tool Panel (x=%.1f)", toolRect.X)
	}
	tt.ClickAt(b1OptsBtn.Bounds.Center())
	tt.Frame()
	if item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Auto save"); !ok || !item.Checked {
		t.Fatalf("expected workspace FileView to share AutoSave=true from inspector FilesPanel: ok=%v checked=%v", ok, item.Checked)
	}
}
