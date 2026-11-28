package sidebar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorktreeActionMenuUpstreamDirtyRunningAndPrimaryGuards(t *testing.T) {
	var state menu.ActionMenuState
	opts := sidebar.WorktreeMenuOptions{
		ObjectID:   "wt-feat",
		Branch:     "feat/session-nav",
		BaseBranch: "main",
		Ahead:      2,
		HasRemote:  true,
	}
	var gotObj string
	var gotAction sidebar.WorktreeMenuActionID
	var gotExt string
	opts.OnAction = func(id string, action sidebar.WorktreeMenuActionID) {
		gotObj, gotAction = id, action
	}
	opts.OnOpenExternal = func(id, appID string) {
		gotObj, gotExt = id, appID
	}
	opts.ExternalApps = []sidebar.WorktreeExternalApp{
		{ID: "files", Label: "File Manager", Icon: icons.FolderOpen()},
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(16).Children(func() {
			sidebar.WorktreeActionMenu(c, &state, opts, ui.Element{})
		})
	}, 560, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	openMenu := func() {
		state.Open = false
		tt.Frame()
		trig, ok := tt.Find("Worktree actions · " + opts.Branch)
		if !ok {
			t.Fatalf("missing worktree menu trigger for %q", opts.Branch)
		}
		tt.ClickAt(trig.X+trig.W/2, trig.Y+trig.H/2)
		tt.Frame()
	}

	// 1. No upstream yet -> Publish branch (git push -u) shown, PR disabled with upstream reason.
	openMenu()
	if !tt.HasText("No upstream") {
		t.Fatal("header detail missing No upstream indicator")
	}
	if !tt.HasText("Publish branch") || !tt.HasText("git push -u") {
		t.Fatal("missing Publish branch / git push -u when HasUpstream=false")
	}
	prItem, okPR := tt.AccessByRole(ui.RoleMenuItem, "Create / view PR")
	if !okPR || !prItem.Disabled {
		t.Fatalf("PR item should be disabled without upstream: ok=%v disabled=%v", okPR, prItem.Disabled)
	}
	if !tt.HasText("Publish branch first to configure upstream") {
		t.Fatal("PR item missing upstream guard reason")
	}
	pubItem, okPub := tt.AccessByRole(ui.RoleMenuItem, "Publish branch")
	if !okPub || pubItem.Disabled {
		t.Fatalf("Publish branch should be enabled: ok=%v disabled=%v", okPub, pubItem.Disabled)
	}
	tt.ClickAt(pubItem.Bounds.X+pubItem.Bounds.W/2, pubItem.Bounds.Y+pubItem.Bounds.H/2)
	tt.Frame()
	if gotObj != "wt-feat" || gotAction != sidebar.WorktreeActionPublishBranch {
		t.Fatalf("publish click = (%q, %q), want (wt-feat, publish-branch)", gotObj, gotAction)
	}

	// 2. Dirty working tree -> Commit changes appears, Merge/Sync/Remove disabled with dirty reasons, Ask AI stays enabled!
	opts.HasUpstream = true
	opts.DirtyFiles = 3
	openMenu()
	if !tt.HasText("Commit changes") || !tt.HasText("git commit") {
		t.Fatal("dirty worktree missing Commit changes item")
	}
	if !tt.HasText("Push branch") || tt.HasText("Publish branch") {
		t.Fatal("published worktree should show Push branch instead of Publish branch")
	}
	for _, label := range []string{"Merge into base", "Sync with base", "Hold to remove worktree"} {
		info, ok := tt.AccessByRole(ui.RoleMenuItem, label)
		if !ok || !info.Disabled {
			t.Fatalf("dirty worktree should disable %q: ok=%v disabled=%v", label, ok, info.Disabled)
		}
	}
	askItem, okAI := tt.AccessByRole(ui.RoleMenuItem, "Ask AI to wrap up / resolve")
	if !okAI || askItem.Disabled {
		t.Fatalf("Ask AI wrap-up must stay enabled on dirty worktree: ok=%v disabled=%v", okAI, askItem.Disabled)
	}
	tt.ClickAt(askItem.Bounds.X+askItem.Bounds.W/2, askItem.Bounds.Y+askItem.Bounds.H/2)
	tt.Frame()
	if gotAction != sidebar.WorktreeActionAskAI {
		t.Fatalf("Ask AI click = %q, want ask-ai", gotAction)
	}

	// 3. Running sessions guard takes precedence over unmerged commits; Locked takes precedence over running.
	opts.DirtyFiles = 0
	opts.UnmergedCommits = 2
	opts.RunningSessions = 1
	openMenu()
	remRun, okRR := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove worktree")
	if !okRR || !remRun.Disabled || !tt.HasText("1 active session(s) running; stop them first") {
		t.Fatalf("running session guard missing: ok=%v disabled=%v", okRR, remRun.Disabled)
	}
	opts.Locked = true
	tt.Frame()
	if !tt.HasText("Worktree is locked; unlock before removing") {
		t.Fatal("locked worktree guard should take highest priority")
	}

	// 4. Clean, merged, idle, unlocked standalone worktree -> continuous 600ms hold confirms removal!
	opts.Locked = false
	opts.RunningSessions = 0
	opts.UnmergedCommits = 0
	gotAction = ""
	openMenu()
	remClean, okRC := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove worktree")
	if !okRC || remClean.Disabled {
		t.Fatalf("clean worktree remove should be enabled: ok=%v disabled=%v", okRC, remClean.Disabled)
	}
	cx, cy := remClean.Bounds.X+remClean.Bounds.W/2, remClean.Bounds.Y+remClean.Bounds.H/2
	tt.Move(cx, cy)
	tt.Press(cx, cy)
	tt.Advance(300 * time.Millisecond)
	if gotAction != "" {
		t.Fatalf("remove fired early at 300ms: %q", gotAction)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Release(cx, cy)
	if gotObj != "wt-feat" || gotAction != sidebar.WorktreeActionRemove {
		t.Fatalf("600ms hold remove = (%q, %q), want (wt-feat, remove)", gotObj, gotAction)
	}

	// 5. Primary checkout (main) omits Merge, Rename, and Remove completely.
	opts.Primary = true
	opts.Branch = "main"
	opts.BaseBranch = "origin/main"
	openMenu()
	for _, forbidden := range []string{"Merge into base", "Rename branch", "Hold to remove worktree"} {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, forbidden); ok {
			t.Fatalf("primary worktree unexpectedly exposed %q", forbidden)
		}
	}
	if !tt.HasText("Primary") {
		t.Fatal("primary worktree header missing Primary summary")
	}
	_ = gotExt
}

func TestWorktreeActionMenuContextTargetAndLocalesAppearances(t *testing.T) {
	var state menu.ActionMenuState
	selected := false
	var gotAction sidebar.WorktreeMenuActionID
	mode := theme.AppearanceDark

	tt := ui.NewTesterWith(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		c.SetTheme(app.Theme)
		ui.Box(c).Fill().Padding(16).Children(func() {
			row := ui.Row(c).Width(260).Height(32).OnClick(func() { selected = true }).Label("feat/nav")
			row.Children(func() {
				ui.Text(c, "feat/nav").SingleLine()
			})
			sidebar.WorktreeActionMenu(c, &state, sidebar.WorktreeMenuOptions{
				Appearance:  app,
				ObjectID:    "wt-ctx",
				Branch:      "feat/nav",
				BaseBranch:  "main",
				HasRemote:   true,
				HasUpstream: true,
				ContextOnly: true,
				OnAction:    func(_ string, a sidebar.WorktreeMenuActionID) { gotAction = a },
			}, row)
		})
	}, 480, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	// Right-clicking the worktree row opens the context menu without selecting the row.
	rowBox, ok := tt.Find("feat/nav")
	if !ok {
		t.Fatal("missing feat/nav row")
	}
	tt.RightClickAt(rowBox.X+rowBox.W/2, rowBox.Y+rowBox.H/2)
	tt.Frame()
	if selected {
		t.Fatal("right-clicking worktree row unexpectedly selected it")
	}
	if !state.ContextOpen || !tt.HasText("打开工作树现场") || !tt.HasText("git diff") {
		t.Fatalf("Chinese context menu failed to open cleanly: contextOpen=%v", state.ContextOpen)
	}
	openItem, okOpen := tt.AccessByRole(ui.RoleMenuItem, "打开工作树现场")
	if !okOpen {
		t.Fatal("missing Open worktree workspace item")
	}
	tt.ClickAt(openItem.Bounds.X+openItem.Bounds.W/2, openItem.Bounds.Y+openItem.Bounds.H/2)
	tt.Frame()
	if gotAction != sidebar.WorktreeActionOpenWorkspace {
		t.Fatalf("context menu click = %q, want open-workspace", gotAction)
	}

	// Verify all three appearances and RTL open cleanly.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		state.ContextOpen = true
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
	}
}
