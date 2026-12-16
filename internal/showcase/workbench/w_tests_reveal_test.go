package workbench_test

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func wbCloneRectPixels(t *testing.T, img *image.RGBA, r ui.Rect) []byte {
	t.Helper()
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		t.Fatalf("empty pixel sample: target=%+v image=%v", r, img.Bounds())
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

func TestWorkbenchHierarchicalTabsUnionSearchRestoreAndRouting(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
	dragWorkbenchDivider(tt, toolDiv.Bounds, -240)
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
		tt.MoveTo(wtRow.Center())
		tt.Frame()
		openBtn, found := tt.Find("打开现场 · feat/nav-bar")
		if !found {
			t.Fatal("missing 打开现场 · feat/nav-bar tail action")
		}
		tt.ClickAt(openBtn.Center())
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
	tt.ClickAt(reviewTab.Bounds.Center())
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
	tt.ClickAt(restoreBtn.Bounds.Center())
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

	firstRow, ok := tt.Find("异源审阅与回归检查")
	if !ok {
		t.Fatal("missing sidebar row for Session A")
	}
	// Sample inside Session A's sidebar title region (left of trailing status dot) so we measure the reveal sweep tint directly.
	sampleA := ui.Rect{X: firstRow.X + 4, Y: firstRow.Y + 2, W: max(float32(40), firstRow.W-8), H: max(float32(10), firstRow.H-4)}
	baseA := wbCloneRectPixels(t, tt.Image(), sampleA)

	tabA, ok := findB1Tab("异源审阅与回归检查")
	if !ok {
		t.Fatal("missing Session A anchor tab in union view")
	}
	tt.ClickAt(tabA.Bounds.Center())
	tt.Frame()
	if len(b1Tabs()) != 5 {
		t.Fatal("clicking Session A anchor tore down Worktree union view")
	}
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(t, tt.Image(), sampleA)); diff < 6 {
		t.Fatalf("expected visible sidebar reveal sweep on Session A row after click, max channel diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(t, tt.Image(), sampleA)); diff != 0 {
		t.Fatalf("sidebar reveal sweep did not clear on Session A row after expiry: diff=%d", diff)
	}

	// Re-clicking already-active Session A anchor re-triggers the reveal sweep!
	tt.ClickAt(tabA.Bounds.Center())
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(t, tt.Image(), sampleA)); diff < 6 {
		t.Fatalf("re-clicking already-active tab in union view did not re-trigger sidebar reveal sweep, max diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)

	// Idle frames never re-fire the reveal sweep.
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(baseA, wbCloneRectPixels(t, tt.Image(), sampleA)); diff != 0 {
		t.Fatalf("idle frames re-fired sidebar reveal sweep: diff=%d", diff)
	}

	// Switch to Session B anchor inside union view -> stays in union view and routes inspector Collaboration current row to Session B!
	tabB, ok := findB1Tab("本地构建与单测终端")
	if !ok {
		t.Fatal("missing Session B anchor tab in union view")
	}
	tt.ClickAt(tabB.Bounds.Center())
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
	tt.MoveTo(mainWT.Center())
	tt.Frame()
	openMain, ok := tt.Find("打开现场 · main")
	if !ok {
		t.Fatal("missing 打开现场 · main tail action")
	}
	tt.ClickAt(openMain.Center())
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
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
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
	dragWorkbenchDivider(tt, toolDiv.Bounds, -240)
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
	selectedRow, ok := tt.Find("桌面壳层与侧栏装配")
	if !ok {
		t.Fatal("missing sidebar selected session row")
	}
	sidebarSample := ui.Rect{X: selectedRow.X + 4, Y: selectedRow.Y + 2, W: max(float32(40), selectedRow.W-8), H: max(float32(10), selectedRow.H-4)}
	sidebarBase := wbCloneRectPixels(t, tt.Image(), sidebarSample)

	readmeTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing README.md tab")
	}
	tt.ClickAt(readmeTab.Bounds.Center())
	tt.Frame()
	readmeRow, ok := tt.AccessByRole(ui.RoleTreeItem, "README.md")
	if !ok {
		t.Fatal("missing README.md row in docked inspector file tree")
	}
	inspectorBase := wbCloneRectPixels(t, tt.Image(), readmeRow.Bounds)
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(inspectorBase, wbCloneRectPixels(t, tt.Image(), readmeRow.Bounds)); diff < 6 {
		t.Fatalf("expected visible inspector FileTree reveal sweep on README.md row, max diff=%d", diff)
	}
	if diff := wbMaxChannelDiff(sidebarBase, wbCloneRectPixels(t, tt.Image(), sidebarSample)); diff != 0 {
		t.Fatalf("clicking file tab in Session view unexpectedly swept already-selected sidebar row: diff=%d", diff)
	}
	tt.Advance(400 * time.Millisecond)
	if diff := wbMaxChannelDiff(inspectorBase, wbCloneRectPixels(t, tt.Image(), readmeRow.Bounds)); diff != 0 {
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
	tt.ClickAt(viewTab.Bounds.Center())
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
	viewBase := wbCloneRectPixels(t, tt.Image(), viewRow.Bounds)
	tt.Advance(260 * time.Millisecond)
	if diff := wbMaxChannelDiff(viewBase, wbCloneRectPixels(t, tt.Image(), viewRow.Bounds)); diff != 0 {
		t.Fatalf("expected zero reveal sweep tint once 联动扫光提示 is disabled, got max diff=%d", diff)
	}
}
