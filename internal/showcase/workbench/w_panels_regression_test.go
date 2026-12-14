package workbench

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestWorkbenchCommitScopeRevertBlockedAndDiscardTargetRevalidated(t *testing.T) {
	p := new(c1PanelsState)
	p.init()
	defer p.close()

	targetPath := p.changeFiles[0].Path
	initialCount := len(p.changeFiles)

	// Direct discardFile in commit scope must never mutate uncommitted changeFiles.
	p.changesScope = threadpanel.ChangeScopeCommit
	p.discardFile(targetPath)
	if len(p.changeFiles) != initialCount {
		t.Fatalf("commit-scope discard mutated changeFiles: len=%d, want %d", len(p.changeFiles), initialCount)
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
	if notifications != 0 || len(p.changeFiles) != initialCount {
		t.Fatalf("scope mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles))
	}

	// Open dialog in uncommitted scope, then flip staged side before confirm -> cancel cleanly.
	p.changesScope = threadpanel.ChangeScopeUncommitted
	ask(targetPath)
	tt.Frame()
	p.setFileStaged(targetPath, !p.changeFiles[0].Staged)
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 0 || len(p.changeFiles) != initialCount {
		t.Fatalf("staged-side mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles))
	}

	// Open dialog in uncommitted scope, then bump file revision before confirm -> cancel cleanly.
	ask(targetPath)
	tt.Frame()
	p.changeFiles[0].Revision = "rev-mutated"
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 0 || len(p.changeFiles) != initialCount {
		t.Fatalf("revision mismatch confirm mutated uncommitted files: notifications=%d len=%d", notifications, len(p.changeFiles))
	}

	// Matching scope, path, revision, staged side, and version confirms cleanly.
	ask(targetPath)
	tt.Frame()
	if err := tt.Click("Discard changes"); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	tt.Frame()
	if notifications != 1 || len(p.changeFiles) != initialCount-1 {
		t.Fatalf("matching confirm failed: notifications=%d len=%d", notifications, len(p.changeFiles))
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
	s.c1.init()
	s.c1.selectedCommitSHA = s.c1.commits("en")[0].SHA
	s.c1.changesScope = threadpanel.ChangeScopeCommit
	s.c1.changesChanged()
	s.c1Panel = c1PanelChanges
	s.setToolClosed(false)
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	if s.c1.changesScope != threadpanel.ChangeScopeCommit {
		t.Fatalf("expected commit scope, got %v", s.c1.changesScope)
	}
	if !tt.HasText("Selected commit") {
		t.Fatalf("expected Selected commit scope indicator in C1 Changes; texts=%v", tt.Texts())
	}

	// Jump back to uncommitted changes via openChangeInC1Changes without mutating changeFiles.
	s.openChangeInC1Changes("internal/review/state/store.go")
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	if s.c1.changesScope != threadpanel.ChangeScopeUncommitted {
		t.Fatalf("expected uncommitted scope after jump, got %v", s.c1.changesScope)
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
