package sidebar_test

import (
	"slices"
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
	for _, label := range []string{"Merge into base", "Sync with base", "Hold to remove"} {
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
	remRun, okRR := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove")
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
	remClean, okRC := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove")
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
	for _, forbidden := range []string{"Merge into base", "Rename branch", "Hold to remove"} {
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
		theme.Adopt(c, app)
		ui.Box(c).Fill().Padding(16).Children(func() {
			row := ui.Row(c).Width(260).Height(32).OnClick(func() { selected = true }).Label("feat/nav")
			row.Children(func() {
				ui.Text(c, "feat/nav").SingleLine()
			})
			sidebar.WorktreeActionMenu(c, &state, sidebar.WorktreeMenuOptions{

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
	if !state.ContextOpen || !tt.HasText("打开 Worktree Workspace") || !tt.HasText("git diff") {
		t.Fatalf("Chinese context menu failed to open cleanly: contextOpen=%v", state.ContextOpen)
	}
	openItem, okOpen := tt.AccessByRole(ui.RoleMenuItem, "打开 Worktree Workspace")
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

func TestWorktreeActionMenuFullCommandLeadingViewportShiftAndStickyHeader(t *testing.T) {
	for _, tc := range []struct {
		locale      string
		removeLabel string
	}{
		{"en", "Hold to remove"},
		{"zh-Hans", "长按移除"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state menu.ActionMenuState
			opts := sidebar.WorktreeMenuOptions{
				ObjectID:    "wt-shift",
				Branch:      "feat/session-nav",
				BaseBranch:  "main",
				Behind:      1,
				HasRemote:   true,
				HasUpstream: true,
				ExternalApps: []sidebar.WorktreeExternalApp{
					{ID: "files", Label: "File Manager", Icon: icons.FolderOpen()},
				},
				OnAction: func(string, sidebar.WorktreeMenuActionID) {},
			}
			// Trigger sits vertically near the middle of a 1440x900 viewport.
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(420, 0, 0, 560).AlignItems(ui.Start).Children(func() {
					sidebar.WorktreeActionMenu(c, &state, opts, ui.Element{})
				})
			}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)

			trig, ok := tt.AccessByRole(ui.RoleMenuButton, "")
			if !ok {
				trig, ok = tt.AccessByRole(ui.RoleMenuButton, "Worktree actions · feat/session-nav")
				if !ok {
					trig, ok = tt.AccessByRole(ui.RoleMenuButton, "Worktree 操作 · feat/session-nav")
				}
			}
			if !ok {
				t.Fatal("missing worktree menu trigger")
			}
			tt.ClickAt(trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2)
			tt.Frame()
			tt.Frame()

			// 1. Full git command sits first, stays untruncated, and never collides with trailing description.
			cmdBox, okCmd := tt.Find("git worktree remove")
			remItem, okR := tt.AccessByRole(ui.RoleMenuItem, tc.removeLabel)
			if !okCmd || !okR {
				t.Fatalf("missing full command or remove item: cmd=%v item=%v", okCmd, okR)
			}
			if !slices.Contains(tt.Texts(), "git worktree remove") || cmdBox.W < 120 {
				t.Fatalf("git worktree remove was abbreviated or compressed: cmd=%+v texts=%v", cmdBox, tt.Texts())
			}
			if cmdBox.X < remItem.Bounds.X || cmdBox.X+cmdBox.W >= remItem.Bounds.X+remItem.Bounds.W-24 {
				t.Fatalf("git command box out of row bounds: cmd=%+v row=%+v", cmdBox, remItem.Bounds)
			}
			// Verify an unbroken background gutter (>= 8 DIP) separates the full command
			// from the trailing label, and that label ink renders to its right.
			img := tt.Image()
			bg := img.RGBAAt(int(remItem.Bounds.X+2), int(remItem.Bounds.Y+2))
			gapStart := int(cmdBox.X + cmdBox.W + 1)
			gapEnd := gapStart + 8
			for y := int(cmdBox.Y); y < int(cmdBox.Y+cmdBox.H); y++ {
				for x := gapStart; x < gapEnd; x++ {
					if img.RGBAAt(x, y) != bg {
						t.Fatalf("git command collided with trailing label at (%d,%d): cmd=%+v row=%+v", x, y, cmdBox, remItem.Bounds)
					}
				}
			}
			labelInk := 0
			for y := int(remItem.Bounds.Y + 4); y < int(remItem.Bounds.Y+remItem.Bounds.H-4); y++ {
				for x := gapEnd; x < int(remItem.Bounds.X+remItem.Bounds.W-4); x++ {
					if img.RGBAAt(x, y) != bg {
						labelInk++
					}
				}
			}
			if labelInk == 0 {
				t.Fatalf("missing trailing remove label ink to the right of command: cmd=%+v row=%+v", cmdBox, remItem.Bounds)
			}

			// 2. Under 1440x900, the tall popup shifts vertically into the viewport so bottom items fit without clipping.
			panel, okP := tt.AccessByRole(ui.RoleMenu, "")
			if !okP {
				t.Fatal("missing open worktree menu panel")
			}
			if cmdBox.X+cmdBox.W > panel.Bounds.X+panel.Bounds.W-6 {
				t.Fatalf("git command extended past panel right edge: cmd=%+v panel=%+v", cmdBox, panel.Bounds)
			}
			if panel.Bounds.Y < 11.5 || panel.Bounds.Y+panel.Bounds.H > 888.5 {
				t.Fatalf("shifted popup escaped 900px viewport margins: panel=%+v", panel.Bounds)
			}
			if remItem.Bounds.Y+remItem.Bounds.H > panel.Bounds.Y+panel.Bounds.H {
				t.Fatalf("remove item clipped in 900px viewport: panel=%+v item=%+v", panel.Bounds, remItem.Bounds)
			}
		})
	}

	// 2b. Narrow 360-DIP viewport with ExternalApps still keeps the full "git worktree remove"
	//     command completely visible inside the root menu panel without right-edge clipping.
	t.Run("narrow-360-with-external-apps", func(t *testing.T) {
		var state menu.ActionMenuState
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Box(c).Fill().Padding(16).Children(func() {
				sidebar.WorktreeActionMenu(c, &state, sidebar.WorktreeMenuOptions{
					ObjectID:    "wt-narrow",
					Branch:      "feat/session-nav",
					BaseBranch:  "main",
					HasRemote:   true,
					HasUpstream: true,
					ExternalApps: []sidebar.WorktreeExternalApp{
						{ID: "files", Label: "File Manager", Icon: icons.FolderOpen()},
					},
					OnAction: func(string, sidebar.WorktreeMenuActionID) {},
				}, ui.Element{})
			})
		}, 360, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		state.Open = true
		tt.Frame()
		tt.Frame()

		panel, okP := tt.AccessByRole(ui.RoleMenu, "Worktree actions · feat/session-nav")
		cmdBox, okCmd := tt.Find("git worktree remove")
		if !okP || !okCmd {
			t.Fatalf("missing narrow panel or command: panel=%v cmd=%v", okP, okCmd)
		}
		if !slices.Contains(tt.Texts(), "git worktree remove") || cmdBox.W < 120 {
			t.Fatalf("narrow viewport truncated git worktree remove: cmd=%+v", cmdBox)
		}
		if cmdBox.X < panel.Bounds.X+6 || cmdBox.X+cmdBox.W > panel.Bounds.X+panel.Bounds.W-6 {
			t.Fatalf("git worktree remove clipped by narrow panel bounds: cmd=%+v panel=%+v", cmdBox, panel.Bounds)
		}
		img := tt.Image()
		bg := img.RGBAAt(int(panel.Bounds.X+10), int(cmdBox.Y-2))
		tailInk := 0
		for y := int(cmdBox.Y); y < int(cmdBox.Y+cmdBox.H); y++ {
			for x := int(cmdBox.X + cmdBox.W - 8); x < int(cmdBox.X+cmdBox.W); x++ {
				if img.RGBAAt(x, y) != bg {
					tailInk++
				}
			}
		}
		if tailInk == 0 {
			t.Fatalf("last glyph of git worktree remove had no rendered ink inside panel: cmd=%+v panel=%+v", cmdBox, panel.Bounds)
		}
	})

	// 3. When height truly requires internal scrolling, the header stays pinned at the top while items scroll.
	var state menu.ActionMenuState
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Padding(16).Children(func() {
			sidebar.WorktreeActionMenu(c, &state, sidebar.WorktreeMenuOptions{
				ObjectID:    "wt-scroll",
				Branch:      "feat/session-nav",
				BaseBranch:  "main",
				HasRemote:   true,
				HasUpstream: true,
				MaxHeight:   240,
				OnAction:    func(string, sidebar.WorktreeMenuActionID) {},
			}, ui.Element{})
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	state.Open = true
	tt.Frame()
	tt.Frame()

	headerBefore, okH := tt.Find("feat/session-nav")
	firstBefore, okF := tt.Find("Open worktree workspace")
	if !okH || !okF {
		t.Fatalf("missing header or first item before scroll: header=%v first=%v", okH, okF)
	}
	panel, okP := tt.AccessByRole(ui.RoleMenu, "Worktree actions · feat/session-nav")
	if !okP {
		t.Fatal("missing scrolling worktree menu panel")
	}
	tt.Scroll(panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+panel.Bounds.H-20, 0, 120)
	tt.Frame()

	headerAfter, okHA := tt.Find("feat/session-nav")
	if !okHA {
		t.Fatal("menu header disappeared after scrolling")
	}
	if diff := headerAfter.Y - headerBefore.Y; diff < -0.5 || diff > 0.5 {
		t.Fatalf("menu header scrolled away instead of staying pinned: before=%.1f after=%.1f", headerBefore.Y, headerAfter.Y)
	}
	if firstAfter, okFA := tt.Find("Open worktree workspace"); okFA && firstAfter.Y >= firstBefore.Y-1 {
		t.Fatalf("menu body did not scroll beneath pinned header: before=%.1f after=%.1f", firstBefore.Y, firstAfter.Y)
	}
}
