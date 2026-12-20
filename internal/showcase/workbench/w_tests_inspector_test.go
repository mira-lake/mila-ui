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

func TestWorkbenchInspectorTracksWorkspace(t *testing.T) {
	s := workbench.New()
	defer s.Close()
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1400, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		tt.Frame()
	}
	copyValue := func(label, want string) {
		t.Helper()
		tt.SetClipboard("")
		if err := tt.Hover(label); err != nil {
			t.Fatal(err)
		}
		click(label)
		if got := tt.Clipboard(); got != want {
			t.Errorf("%s copied %q, want %q", label, got, want)
		}
	}
	copyValue("Copy directory", "~/workspaces/studio-app")
	copyValue("Copy branch", "main")
	click("Cross-review and regression check")
	copyValue("Copy directory", "~/worktrees/studio-app/nav-bar")
	copyValue("Copy branch", "feat/nav-bar")
	click("Git")
	copyValue("Branch", "feat/nav-bar")
	click("Component guide and example sync")
	copyValue("Branch", "main")
	click("Overview")
	copyValue("Copy directory", "~/workspaces/docs-site")
	copyValue("Copy branch", "main")
	click("Pre-release checklist")
	copyValue("Copy directory", "~\\notes\\daily")
	if _, ok := tt.Find("Copy branch"); ok {
		t.Fatal("a folder project kept the previous worktree branch")
	}
	for _, tab := range []string{"Changes", "Git"} {
		click(tab)
		if !tt.HasText("No Git repository for this folder") {
			t.Fatalf("%s did not explain the missing repository", tab)
		}
	}
	click("Cross-review and regression check")
	copyValue("Branch", "feat/nav-bar")
}

func TestWorkbenchC1FixedButtonsAndUnlockedWideDrag(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		wb.View(workbench.Host{
			Chrome: workbench.ChromeWindows,
		})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Default inspector panel renders live threadpanel.Overview with active text+icon button and inactive icon-only sibling buttons.
	if !tt.HasText("studio-app") || !tt.HasText("node-west") || !tt.HasText("main") {
		t.Fatal("default inspector panel did not render live threadpanel.Overview")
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
	dragWorkbenchDivider(tt, toolDiv.Bounds, -460)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "文件目录树"); !ok {
		t.Fatal("dragging inspector wide did not unlock past old cap and show docked file tree")
	}

	// Switching to ChangesPanel while inspector is wide renders live DiffViewer side-by-side without narrow drill-down!
	if err := tt.Click("变更"); err != nil {
		t.Fatalf("click 变更 in wide mode: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "折叠或展开文件列表"); !ok {
		t.Fatal("wide ChangesPanel did not enter side-by-side mode with collapsible file tree toggle")
	}
	if viewed, ok := tt.AccessByRole(ui.RoleToggleButton, "标记为已审阅: internal/review/view.go"); !ok || viewed.Offscreen || viewed.Disabled || viewed.Checked {
		t.Fatalf("wide changes panel missing an available unchecked review toggle: found=%v toggle=%+v", ok, viewed)
	}

	// Collapse and reopen inspector cleanly via workspace recovery button.
	if err := tt.Click("收起右侧面板"); err != nil {
		t.Fatalf("collapse inspector: %v", err)
	}
	tt.Frame()
	if err := tt.Click("展开右侧面板"); err != nil {
		t.Fatalf("reopen inspector: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "折叠或展开文件列表"); !ok {
		t.Fatal("reopening inspector lost wide ChangesPanel state")
	}

	// In wide GitPanel, clicking an enabled menu action ("拉取更新") updates live Behind count,
	// and clicking a commit file opens ChangesPanel in Commit scope (non-staging) with that commit's files.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Git"); err != nil {
		t.Fatalf("switch back to Git: %v", err)
	}
	tt.Frame()
	if !tt.HasText("领先 3、落后 1") {
		t.Fatal("Git panel did not open the selected branch with pending remote changes")
	}
	if err := tt.Click("更多 Git 操作"); err != nil {
		t.Fatalf("open Git overflow menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("拉取更新"); err != nil {
		t.Fatalf("click 拉取更新 menu action: %v", err)
	}
	tt.Frame()
	if !tt.HasText("领先 3、落后 0") {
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
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.AdoptAppearance(app)
			wb.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, viewW, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Hovering an unselected inspector tab (ExpandingIconButton) widens it while keeping collapse button inside bounds.
		changesRest, ok := tt.AccessByRole(ui.RoleButton, "变更")
		if !ok {
			t.Fatal("missing unselected 变更 tab")
		}
		tt.MoveTo(changesRest.Bounds.Center())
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
		if !ok || collapseBtn.Bounds.Empty() {
			t.Fatal("missing visible trailing collapse button")
		}
		// Accessibility bounds are clipped to the visible portion of the button.
		rect, found := tt.Find("收起右侧面板")
		if !found || rect.Empty() || rect.X+rect.W > float32(viewW)+0.5 {
			t.Fatalf("hovered tab pushed collapse button off-screen: rect=%+v width=%d", rect, viewW)
		}

		// Drag inspector wide to verify Git stage progression + OnOpenCommitDiff side-by-side.
		if err := tt.Click("异源审阅与回归检查"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dragWorkbenchDivider(tt, toolDiv.Bounds, -460)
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
		if _, ok := tt.AccessByRole(ui.RoleButton, "推送到远端 (5)"); !ok {
			t.Fatal("expected Push stage primary action 推送到远端 (5)")
		}
		if tt.HasText("AI 生成") {
			t.Fatal("commit box should hide once all uncommitted files are committed")
		}

		// Stage 2: Push -> transitions to Behind (pull) stage.
		if err := tt.Click("推送到远端 (5)"); err != nil {
			t.Fatalf("click push: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "拉取并同步 (1)"); !ok {
			t.Fatal("expected Pull stage primary action 拉取并同步 (1)")
		}

		// Stage 3: Pull -> transitions to Even (synced) stage with no primary CTA.
		if err := tt.Click("拉取并同步 (1)"); err != nil {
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

		tt := workbench.NewWorkbenchTester(t, func() {
			theme.AdoptAppearance(app)
			wb.View(workbench.Host{Chrome: workbench.ChromeWindows})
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

		tt := workbench.NewWorkbenchTester(t, func() {
			theme.AdoptAppearance(app)
			wb.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Drag inspector wide, switch to Git, commit the initially staged internal/review/view.go
		// whose distinctive body uses store.SetRevision(path, rev).
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dragWorkbenchDivider(tt, toolDiv.Bounds, -460)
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
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.AdoptAppearance(app)
			wb.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, viewW, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// Drag Tool divider far right to clamp inspector to its 280 DIP minimum width.
		toolDiv, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dragWorkbenchDivider(tt, toolDiv.Bounds, 400)
		tt.Frame()

		toolDivAfter, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
		if !ok {
			t.Fatal("missing Tool divider after shrink")
		}
		c1Left := toolDivAfter.Bounds.X
		c1Width := float32(viewW) - c1Left
		if c1Width > 296 || c1Width < 270 {
			t.Fatalf("expected inspector clamped near 280 DIP minimum width, got %.1f", c1Width)
		}

		tabs := []string{"会话信息", "文件", "协作", "变更", "Git"}
		checkHeaderGeometry := func(ctx string) {
			t.Helper()
			collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
			if !ok || collapseBtn.Bounds.Empty() {
				t.Fatalf("%s: missing visible collapse button", ctx)
			}
			rect, found := tt.Find("收起右侧面板")
			if !found || collapseBtn.Bounds.W < 20 || rect.X < c1Left || rect.X+rect.W > float32(viewW)+0.5 {
				t.Fatalf("%s: collapse button out of bounds: %+v (c1Left=%.1f viewW=%d)", ctx, rect, c1Left, viewW)
			}
			for _, name := range tabs {
				btn, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok || btn.Bounds.Empty() {
					t.Fatalf("%s: missing visible tab %q", ctx, name)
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

		// Focus first tab and Tab across each inspector switch verifying expansion & bounds stay clean.
		firstBtn, _ := tt.AccessByRole(ui.RoleButton, "会话信息")
		tt.ClickAt(firstBtn.Bounds.Center())
		tt.Frame()
		for _, name := range tabs[1:] {
			tt.Key(0, ui.KeyTab)
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			btn, ok := tt.AccessByRole(ui.RoleButton, name)
			if !ok || !btn.Focused {
				t.Fatalf("expected Tab to focus inspector tab %q, got ok=%v focused=%v", name, ok, btn.Focused)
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

		// Tab once more lands on the trailing collapse button.
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("收起右侧面板") {
			t.Fatal("Tab after Git did not focus the collapse button")
		}
		if err := tt.Click("收起右侧面板"); err != nil {
			t.Fatalf("click collapse button at 280 DIP: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "展开右侧面板"); !ok {
			t.Fatal("collapse button failed to collapse inspector at 280 DIP")
		}
	})
}

func TestWorkbenchInspectorHeaderAlignmentNoDoubleGlowAndNodeCodes(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 4-char realistic node codes appear across sidebar and Overview; legacy node codes are gone.
	for _, want := range []string{"node-west", "workstation-a", "node-east"} {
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
	collapseBtn, ok = tt.AccessByRole(ui.RoleButton, "收起右侧面板")
	if !ok || collapseBtn.Bounds.Empty() {
		t.Fatal("missing inspector collapse button after opening Files")
	}
	optsBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "文件视图选项")
	if !ok || optsBtn.Bounds.Empty() {
		t.Fatal("missing inner FilesPanel options menu button")
	}
	treeBtn, ok := tt.AccessByRole(ui.RoleButton, "显示或隐藏文件树")
	if !ok || treeBtn.Bounds.Empty() {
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

func hoverWorkbenchChangeRow(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	rowBtn, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatalf("missing change row button %q", path)
	}
	tt.MoveTo(ui.Point{X: rowBtn.Bounds.X + min(float32(40), rowBtn.Bounds.W/2), Y: rowBtn.Bounds.Y + rowBtn.Bounds.H/2})
	tt.Frame()
}

func TestWorkbenchC1EmptyOnNonSessionSurfaces(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Baseline active session surface shows inspector tabs and collapse button.
	collapseBefore, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
	if !ok {
		t.Fatal("missing inspector collapse button in active session")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected inspector 会话信息 tab in active session")
	}
	if _, ok := tt.Find("复制分支名"); !ok {
		t.Fatal("expected the branch copy action inside inspector Overview")
	}

	assertEmptyC1 := func(surfaceName string) {
		t.Helper()
		collapseNow, ok := tt.AccessByRole(ui.RoleButton, "收起右侧面板")
		if !ok {
			t.Fatalf("%s: inspector pane must stay open with its collapse button visible", surfaceName)
		}
		if collapseNow.Bounds.X != collapseBefore.Bounds.X {
			t.Fatalf("%s: inspector collapse button shifted X=%.1f, want %.1f", surfaceName, collapseNow.Bounds.X, collapseBefore.Bounds.X)
		}
		for _, staleTab := range []string{"会话信息", "文件", "协作", "变更", "Git"} {
			if _, found := tt.AccessByRole(ui.RoleButton, staleTab); found {
				t.Fatalf("%s: stale inspector tab %q leaked onto non-session surface", surfaceName, staleTab)
			}
		}
		if _, ok := tt.Find("复制分支名"); ok || tt.HasText("提交记录") {
			t.Fatalf("%s: stale previous-session data leaked into inspector", surfaceName)
		}
	}

	// 1. New Session surface keeps inspector open yet completely empty.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open 新建会话: %v", err)
	}
	tt.Frame()
	assertEmptyC1("new-session")

	// Closing New Session returns to active session and restores inspector immediately.
	clickLaunchClose := func() {
		t.Helper()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && n.Name == "关闭" && n.Bounds.Y >= 34 {
				tt.ClickAt(n.Bounds.Center())
				tt.Frame()
				return
			}
		}
		t.Fatal("missing New Session close button")
	}
	clickLaunchClose()
	if _, ok := tt.AccessByRole(ui.RoleButton, "会话信息"); !ok {
		t.Fatal("expected inspector tabs restored after leaving 新建会话")
	}

	// 2. Projects manager keeps inspector open yet completely empty.
	projHeader, ok := tt.Find("项目")
	if !ok {
		t.Fatal("missing 项目 header")
	}
	tt.MoveTo(projHeader.Center())
	tt.Frame()
	if err := tt.Click("管理项目"); err != nil {
		t.Fatalf("open 管理项目: %v", err)
	}
	tt.Frame()
	assertEmptyC1("projects")

	// 3. Archived sessions keeps inspector open yet completely empty.
	if err := tt.Click("已归档"); err != nil {
		t.Fatalf("open 已归档: %v", err)
	}
	tt.Frame()
	assertEmptyC1("archived")
}
