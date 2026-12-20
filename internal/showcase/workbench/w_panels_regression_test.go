package workbench

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestPinnedDiffNeverFallsBackToAnotherCommit(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	p := s.panels()
	const path = "internal/review/view.go"
	original := p.worktree.commits("en")
	step(func() {
		p.commitChanges("en", "Update the view")
		p.changesScope = threadpanel.ChangeScopeCommit
		s.openDiffInB1Tab("en", path)
	})
	pinned := p.git.SelectedSHA
	const missing = "No diff available for this file"
	if _, ok := tt.AccessByRole(ui.RoleTab, "view.go · Diff ("+pinned[:7]+")"); !ok || tt.HasText(missing) {
		t.Fatal("new commit diff did not open")
	}
	// The previous head also changed this path. Refreshing history must
	// not show that file under the missing revision's title.
	step(func() {
		p.worktree.gitCommits = original
		p.selectHead()
		p.changesChanged()
	})
	if _, ok := p.findChangeFileForScope("en", threadpanel.ChangeScopeCommit, p.git.SelectedSHA, path); !ok {
		t.Fatal("expected the same file in the remaining commit")
	}
	if !tt.HasText(missing) {
		t.Fatal("pinned diff displayed a different commit")
	}
}

func TestWorkbenchCommitScopeRevertBlockedAndDiscardTargetRevalidated(t *testing.T) {
	p := testCheckoutPanels(t)

	target := p.changeFiles()[0]
	targetPath := target.Path
	initialCount := len(p.changeFiles())

	// Discard in commit scope must leave uncommitted files intact.
	p.changesScope = threadpanel.ChangeScopeCommit
	p.discardFileMatching(targetPath, target.Revision, target.Staged)
	if len(p.changeFiles()) != initialCount {
		t.Fatalf("commit-scope discard mutated changeFiles: len=%d, want %d", len(p.changeFiles()), initialCount)
	}

	var ask func(string)
	var notifications int
	tt := newWorkbenchTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			ask = p.discardFileDialog("en", func() bool { return true }, func() { notifications++ })
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Opening discard dialog while in commit scope must be rejected.
	ask(targetPath)
	tt.Frame()
	if tt.HasText("Discard file changes?") {
		t.Fatal("discard dialog opened in commit scope")
	}

	// Switch to uncommitted scope, open dialog, then mutate scope before confirm -> cancel cleanly.
	p.changesScope = threadpanel.ChangeScopeUncommitted
	ask(targetPath)
	tt.Frame()
	if !tt.HasText("Discard file changes?") {
		t.Fatal("discard dialog did not open in uncommitted scope")
	}
	p.changesScope = threadpanel.ChangeScopeCommit
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 0 || len(p.changeFiles()) != initialCount {
		t.Fatalf("scope mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles()))
	}

	// Open dialog in uncommitted scope, then flip staged side before confirm -> cancel cleanly.
	p.changesScope = threadpanel.ChangeScopeUncommitted
	ask(targetPath)
	tt.Frame()
	p.setFileStaged(targetPath, !p.changeFiles()[0].Staged)
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 0 || len(p.changeFiles()) != initialCount {
		t.Fatalf("staged-side mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles()))
	}

	// Open dialog in uncommitted scope, then bump file revision before confirm -> cancel cleanly.
	ask(targetPath)
	tt.Frame()
	p.changeFiles()[0].Revision = "rev-mutated"
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 0 || len(p.changeFiles()) != initialCount {
		t.Fatalf("revision mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles()))
	}

	// Matching scope, path, revision, staged side, and version confirms cleanly.
	ask(targetPath)
	tt.Frame()
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 1 || len(p.changeFiles()) != initialCount-1 {
		t.Fatalf("matching confirm failed: notifications=%d len=%d", notifications, len(p.changeFiles()))
	}
}

func TestInspectorDraftBlocksIndividualDiscard(t *testing.T) {
	p := testCheckoutPanels(t)
	f := p.changeFiles()[0]
	p.openFile(f.Path)
	var ask func(string)
	tt := newWorkbenchTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			ask = p.discardFileDialog("en", func() bool { return true }, func() { t.Fatal("discarded a draft") })
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	ask(f.Path)
	tt.Frame()
	p.editInspectorFile(f.Path, func() string { return "pending" })
	p.openFile("README.md")
	tt.Frame()
	confirm, ok := tt.AccessByRole(ui.RoleButton, "Discard changes")
	if !ok || !confirm.Disabled || !tt.HasText(p.draftBlockReason("en", f.Path)) {
		t.Fatal("the open dialog did not explain why the file is protected")
	}
	if p.discardFileMatching(f.Path, f.Revision, f.Staged) || p.files[f.Path].content != f.NewText {
		t.Fatal("a late discard replaced a file with an inactive draft")
	}
	p.closeFile(f.Path)
	tt.Frame()
	if confirm, ok := tt.AccessByRole(ui.RoleButton, "Discard changes"); !ok || confirm.Disabled {
		t.Fatal("closing the draft did not release the file")
	}
}

func TestInspectorAndWorktreeActionsShareStatus(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	_, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	selectSession := func(id string) {
		step(func() {
			s.nav.selectID(id)
			s.workspaceChanged()
		})
	}
	first := s.panels()
	first.git.CommitMessage = "unfinished"
	selectSession("wb-sess-review")
	p := s.panels()
	meta := s.nav.worktreeMeta[navParentKey{"wb-proj-ui", "wb-wt-ui-nav"}]
	check := func() {
		t.Helper()
		info, git := p.overviewData("en"), p.gitData("en")
		if p.worktree != meta || info.Ahead != meta.ahead || info.Behind != meta.behind ||
			git.Ahead != meta.ahead || git.Behind != meta.behind || git.ChangedCount != len(meta.changes) ||
			len(p.changesData("en").Files) != len(meta.changes) {
			t.Errorf("overview %d/%d, Git %d/%d (%d files), worktree %d/%d (%d files)", info.Ahead, info.Behind, git.Ahead, git.Behind, git.ChangedCount, meta.ahead, meta.behind, len(meta.changes))
		}
	}
	check()
	before := meta.ahead
	step(func() { p.commitChanges("en", "Update") })
	check()
	if meta.ahead != before+1 {
		t.Error("commit did not advance the active worktree")
	}
	firstSHA := p.worktree.commits("en")[0].ShortSHA
	step(func() { p.commitChanges("en", "Remaining files") })
	check()
	if p.worktree.commits("en")[0].ShortSHA == firstSHA {
		t.Error("successive commits produced indistinguishable diff titles")
	}
	step(func() {
		s.handleWorktreeAction(navParentKey{"wb-proj-ui", "wb-wt-ui-nav"}, sidebar.WorktreeActionPush)
	})
	check()
	if p.gitData("en").Ahead != 0 {
		t.Fatal("worktree push left pending commits")
	}
	selectSession("wb-sess-shell")
	if s.panels() != first || first.git.CommitMessage != "unfinished" || first.gitData("en").Ahead != s.nav.worktreeMeta[navParentKey{"wb-proj-ui", "wb-wt-ui-main"}].ahead {
		t.Fatal("switching worktrees replaced the original Git state")
	}
	selectSession("wb-sess-plan")
	if git := s.panels().gitData("en"); git.Branch != "" || git.ShowCommitBox || len(git.Commits) > 0 {
		t.Fatal("folder project showed repository actions or history")
	}
	s.panels().changesScope = threadpanel.ChangeScopeCommit
	if len(s.panels().changesData("en").Files) != 0 {
		t.Fatal("folder project showed changes from a sample commit")
	}
}

func TestInspectorPublishesUntrackedBranch(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	step(func() {
		s.nav.selectID("wb-sess-clip")
		s.showInspectorPanel(c1PanelGit)
	})
	meta := s.nav.worktreeMeta[navParentKey{"wb-proj-ui", "wb-wt-ui-scroll"}]
	if !meta.hasRemote || meta.hasUpstream || meta.ahead == 0 {
		t.Fatal("expected an unpublished branch with local commits")
	}
	if err := tt.Click("Publish branch"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !meta.hasUpstream || meta.ahead != 0 || tt.HasText("Publish branch") {
		t.Fatal("publishing did not update both the worktree and Git panel")
	}
	branch, ok := tt.Find("fix/scroll-clip")
	if !ok {
		t.Fatal("missing sidebar worktree")
	}
	tt.RightClickAt(branch.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Push branch"); !ok || tt.HasText("Publish branch") {
		t.Fatal("worktree menu still offers to publish the tracked branch")
	}
}

func TestSidebarCommitBelongsToItsWorktree(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	first := s.panels()
	branch, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing sibling worktree")
	}
	tt.RightClickAt(branch.Center())
	tt.Frame()
	if err := tt.Click("Commit changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if first != s.panels() || len(first.changeFiles()) != 4 {
		t.Fatal("sidebar commit affected the foreground worktree")
	}
	step(func() {
		s.nav.selectID("wb-sess-review")
		s.workspaceChanged()
	})
	git := s.panels().gitData("en")
	if git.Ahead != 4 || git.ChangedCount != 0 || len(git.Commits) == 0 || len(git.Commits[0].Files) != 4 {
		t.Fatalf("sidebar commit missing from history, ahead=%d changed=%d commits=%d", git.Ahead, git.ChangedCount, len(git.Commits))
	}
}

func TestInspectorDiscardCannotCrossWorktrees(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "zh-Hans")
	const path = "internal/review/view.go"
	step(func() { s.openChangeInC1Changes(path); s.workspaceChanged() })
	first := s.panels()
	row, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatal("missing changed file")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Center().Y})
	tt.Frame()
	for _, label := range []string{"文件操作: " + path, "还原文件"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	confirm, ok := tt.AccessByRole(ui.RoleButton, "放弃改动")
	if !ok {
		t.Fatal("missing discard confirmation")
	}
	tt.Press(confirm.Bounds.Center(), 0)
	step(func() {
		s.nav.selectID("wb-sess-review")
		s.workspaceChanged()
	})
	tt.Release(confirm.Bounds.Center())
	tt.Frame()
	if first == s.panels() || tt.HasText("放弃文件改动？") || len(first.changeFiles()) != 4 || len(s.panels().changeFiles()) != 4 {
		t.Fatal("pending discard survived the switch or changed a file")
	}
}

func TestWorkbenchFileTabTracksProjectKindChange(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	_, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	const path = "internal/review/view.go"
	step(func() { s.openFileInB1Tab("en", path) })
	tab := s.findB1Tab(s.b1.lastRenderedActiveTabID)
	if tab == nil || tab.record == nil || tab.record != s.panels().files[path] {
		t.Fatal("file tab did not open in the selected worktree")
	}
	original := tab.record
	step(func() {
		s.ensureProjectsInit("en")
		rec, _ := findProjectRecord(s.projectRecords, "wb-proj-ui")
		rec.Kind = projectKindFolder
		s.syncSavedProject("en", *rec)
		s.workspaceChanged()
	})
	if tab.record == original || tab.record != s.panels().files[path] {
		t.Fatal("file tab still points at a removed worktree")
	}
}

func TestWorkbenchRetiresRemovedCheckout(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	first := s.panels()
	step(func() {
		s.nav.selectID("wb-sess-review")
		s.workspaceChanged()
	})
	second := s.panels()
	step(func() { s.openProjectsManager("en") })
	step(func() { s.syncRemovedProject("wb-proj-ui"); s.workspaceChanged() })
	if first == second || len(s.checkouts) != 0 || s.panels() == second {
		t.Fatal("removing a project kept the inspector of a deleted checkout")
	}
	step(func() { s.leaveProjectsManager(); s.workspaceChanged() })
	if s.panels() == first || s.panels() == second {
		t.Fatal("fallback selected a removed checkout")
	}
	step(s.Close)
	tt.Frame()
	if s.activePanels != nil || len(s.checkouts) != 0 {
		t.Fatal("workbench close retained a checkout")
	}
}

func TestInspectorEmptyWorkspace(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	step(func() { s.openProjectsManager("en") })
	step(func() {
		for _, id := range []string{"wb-proj-ui", "wb-proj-code", "wb-proj-notes"} {
			s.syncRemovedProject(id)
		}
		s.leaveProjectsManager()
		s.showInspectorPanel(c1PanelFiles)
	})
	p := s.panels()
	if !tt.HasText("No project selected") || tt.HasText("README.md") || len(p.filePaths()) != 0 {
		t.Error("empty workspace exposed project files")
	}
	if g := p.gitData("en"); len(g.Commits)+len(g.MenuActions)+len(g.CommitFiles) != 0 || g.ShowCommitBox {
		t.Error("empty workspace exposed repository actions or history")
	}
	for _, scope := range []threadpanel.ChangeScope{threadpanel.ChangeScopeUncommitted, threadpanel.ChangeScopeCommit} {
		p.changesScope = scope
		if len(p.changesData("en").Files) != 0 {
			t.Errorf("empty workspace exposed %s changes", scope)
		}
	}

	rec := projectRecord{
		ID: "new-project", Name: "demo", Kind: projectKindGit, Scope: projectScopeGlobal,
		Nodes: []projectNodeBinding{{NodeID: "node-west", Path: "~/workspaces/demo", DefaultBranch: "trunk", Materialized: true}},
	}
	step(func() {
		s.projectRecords = []projectRecord{rec}
		s.syncSavedProject("en", rec)
		s.nav.selectWorktree(navParentKey{rec.ID, rec.ID + "-wt-main"})
		s.workspaceChanged()
	})
	if !tt.HasText("README.md") || tt.HasText("No project selected") || s.panels() == p {
		t.Fatal("a new checkout did not replace the empty inspector")
	}
	next := s.panels()
	git, info := next.gitData("en"), next.overviewData("en")
	if git.BaseBranch != "trunk" || next.changesData("en").BaseLabel != "trunk" || next.worktree.baseRef != "trunk" ||
		len(git.BaseOptions) != 1 || git.BaseOptions[0].ID != "trunk" || len(info.BaseOptions) != 1 || info.BaseOptions[0].ID != "trunk" {
		t.Fatalf("local checkout uses unrelated comparison branches: %q, %v, %v", git.BaseBranch, git.BaseOptions, info.BaseOptions)
	}
}

func TestInspectorReleaseAfterClose(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	step(func() {
		s.nav.selectID("wb-sess-clip")
		s.showInspectorPanel(c1PanelGit)
	})
	publish, ok := tt.AccessByRole(ui.RoleButton, "Publish branch")
	if !ok {
		t.Fatal("missing publish button")
	}
	meta := s.panels().worktree
	ahead := meta.ahead
	tt.Press(publish.Bounds.Center(), 0)
	s.Close()
	tt.Release(publish.Bounds.Center())
	tt.Frame()
	if meta.hasUpstream || meta.ahead != ahead || s.activePanels != nil || tt.HasText("Publish branch") {
		t.Fatal("a closed workbench retained an actionable Git panel")
	}
}

func TestInspectorFilesFollowCheckoutAndKeepDrafts(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	const file = "internal/review/view.go"
	open := func() {
		step(func() { s.openFileInC1Files(file) })
		clickWorkspaceFileEditor(t, tt, file)
	}
	selectSession := func(id string) {
		step(func() {
			s.nav.selectID(id)
			s.workspaceChanged()
		})
	}
	open()
	initial := s.panels().files[file].content
	tt.Type("draft")
	draft := s.panels().filesPanel.Code.Buffer.String()
	if draft == initial {
		t.Fatal("edit did not reach the active document")
	}
	selectSession("wb-sess-contrast")
	if s.panels().filesPanel.Code.Buffer.String() != draft {
		t.Fatal("swapping sessions in the same worktree lost the draft")
	}
	selectSession("wb-sess-review")
	open()
	if s.panels().filesPanel.Code.Buffer.String() != initial {
		t.Fatal("a different worktree inherited the draft")
	}
	step(func() { s.panels().saveFile(file, "package other\n") })
	selectSession("wb-sess-shell")
	if s.panels().files[file].content != initial || s.panels().filesPanel.Code.Buffer.String() != draft {
		t.Fatal("switching back lost the draft or imported another worktree's save")
	}
}

func TestWorkbenchJumpFromHistoricalCommitToUncommittedRefreshesData(t *testing.T) {
	s := New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := newWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(Host{Chrome: ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Enter historical commit diff scope in C1 Changes.
	p := s.panels()
	p.git.SelectedSHA = p.worktree.commits("en")[0].SHA
	p.changesScope = threadpanel.ChangeScopeCommit
	p.changesChanged()
	s.c1Panel = c1PanelChanges
	s.setToolClosed(false)
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	if p.changesScope != threadpanel.ChangeScopeCommit {
		t.Fatalf("expected commit scope, got %v", p.changesScope)
	}
	if !tt.HasText("Selected commit") {
		t.Fatalf("expected Selected commit scope indicator in C1 Changes; texts=%v", tt.Texts())
	}

	// Jump back to uncommitted changes via openChangeInC1Changes without mutating changeFiles.
	s.openChangeInC1Changes("internal/review/state/store.go")
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	if p.changesScope != threadpanel.ChangeScopeUncommitted {
		t.Fatalf("expected uncommitted scope after jump, got %v", p.changesScope)
	}
	if !tt.HasText("main → worktree") {
		t.Fatalf("C1 Changes kept stale commit scope after jump; texts=%v", tt.Texts())
	}
	if !tt.HasText("internal/review/state/store.go") {
		t.Fatalf("C1 Changes did not refresh uncommitted file list after jump")
	}
}

func TestWorkbenchC1FilesPrefsTogglePropagatesToB1(t *testing.T) {
	s := New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := newWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		s.View(Host{Chrome: ChromeWindows})
	}, 1520, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Open code file in C1 Files and promote it into a B1 FileView tab.
	s.openFileInC1Files("internal/review/view.go")
	s.openFileInB1Tab("en", "internal/review/view.go")
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	projected, _, activeID := s.syncB1View("en")
	var b1View *threadpanel.FileViewState
	if activeTab, idx := findProjectedTab(projected, activeID); idx >= 0 {
		b1View = &activeTab.fileView
	}
	if b1View == nil {
		t.Fatal("missing active B1 FileViewState for internal/review/view.go")
	}
	wrapBefore := b1View.Code.SoftWrap

	// Open C1 Files options menu and toggle Word wrap (mutates shared FilesPrefs in place).
	var c1Opts ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleMenuButton && strings.Contains(a.Name, "File view options") && a.Bounds.X > 900 {
			c1Opts = a
			break
		}
	}
	if c1Opts.Bounds.W == 0 {
		t.Fatal("missing C1 Files options button")
	}
	tt.ClickAt(c1Opts.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Word wrap"); err != nil {
		t.Fatalf("toggle Word wrap in C1 Files options: %v", err)
	}
	tt.Frame()
	tt.Frame()

	if b1View.Code.SoftWrap == wrapBefore {
		t.Fatalf("C1 Word wrap toggle did not propagate to B1 FileView: SoftWrap=%v (unchanged)", b1View.Code.SoftWrap)
	}

	// Toggle Auto save in C1 Files options and verify workspaceChanged fires for B1.
	revBefore := s.workspaceRevision.Peek()
	if !tt.HasText("Auto save") {
		tt.ClickAt(c1Opts.Bounds.Center())
		tt.Frame()
	}
	if err := tt.Click("Auto save"); err != nil {
		t.Fatalf("toggle Auto save in C1 Files options: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if s.workspaceRevision.Peek() == revBefore {
		t.Fatal("C1 Auto-save toggle did not trigger workspaceChanged for B1")
	}
}
