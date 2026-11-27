package sidebar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSidebarScrollClipsInsideRoundedBorder(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "proj-a", Label: "studio-app", Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "s1", Label: "Session 1"},
			{ID: "s2", Label: "Session 2"},
			{ID: "s3", Label: "Session 3"},
			{ID: "s4", Label: "Session 4"},
			{ID: "s5", Label: "Session 5"},
			{ID: "s6", Label: "Session 6"},
			{ID: "s7", Label: "Session 7"},
		}},
		{ID: "proj-b", Label: "docs-site", Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "s8", Label: "Session 8"},
		}},
	}
	var scroll ui.ScrollState
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(c.Theme().Surface).Padding(24).Children(func() {
			sidebar.Sidebar(c, nodes, sidebar.Options{
				Label:            "Projects",
				SelectedID:       "s1",
				TreeGuides:       true,
				HideDisclosure:   true,
				NeutralSelection: true,
				GuideRowHeight:   34,
				ContentPadding:   [4]float32{18, 16, 18, 16},
				Scroll:           &scroll,
			}).Width(300).Height(220).Background(c.Theme().Background).Radius(14).Border(1, c.Theme().Border)
		})
	}, 360, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Scroll(160, 140, 0, 32)
	tt.Frame()
	if scroll.Y <= 0 {
		t.Fatalf("sidebar did not scroll: scrollY=%g", scroll.Y)
	}
	img := tt.Image()
	bg := img.RGBAAt(4, 4)
	for _, pt := range [][2]int{{25, 25}, {322, 25}, {25, 242}, {322, 242}} {
		if got := img.RGBAAt(pt[0], pt[1]); got != bg {
			t.Fatalf("scrolled sidebar leaked past rounded corner (%d,%d): got=%v want=%v", pt[0], pt[1], got, bg)
		}
	}
	for y := 0; y < 23; y++ {
		for x := 24; x < 324; x++ {
			if got := img.RGBAAt(x, y); got != bg {
				t.Fatalf("scrolled sidebar leaked above border (%d,%d): got=%v want=%v", x, y, got, bg)
			}
		}
	}
}

func sampleWorkspaceProjects() []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "proj-git", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-main", Title: "Main audit", ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/nav", Primary: false, Expanded: false, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-agent", Title: "Routing pass", ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 3, Status: status.SessionStatusOptions{Tone: status.SessionRunning, QueuePaused: true}},
						{ID: "s-cli", Title: "CLI diag", ProviderIcon: brands.Claude(), Runtime: status.RuntimeCLI, Status: status.SessionStatusOptions{Tone: status.SessionHibernated}},
					},
				},
			},
		},
		{
			ID: "proj-chat", Label: "General Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-note", Title: "Quick memo", ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			},
		},
	}
}

func TestWorkspaceTreeConservationAndShowWorktreesSwitch(t *testing.T) {
	projects := sampleWorkspaceProjects()
	// Add a 0-session empty worktree to verify it remains rendered without a chevron.
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-empty", Branch: "feat/empty", Expanded: false,
	})
	showWorktrees := true
	runtimeMode := sidebar.RuntimeTagHover
	selectedID := "s-main"
	var selectedWt, selectedSess string

	tt := ui.NewTesterWith(func(c *ui.Context) {
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:            "Workspace",
			SelectedID:       selectedID,
			ShowWorktrees:    showWorktrees,
			RuntimeTagMode:   runtimeMode,
			AnimateChanges:   true,
			OnSelectWorktree: func(_, wtID string) { selectedWt = wtID; selectedID = wtID },
			OnSelectSession:  func(_, _, sID string) { selectedSess = sID; selectedID = sID },
		}).Width(340).Height(420)
	}, 360, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Empty worktree stays visible even with 0 sessions.
	if !tt.HasText("feat/empty") {
		t.Fatal("empty 0-session worktree was omitted")
	}

	// Default RuntimeTagHover hides runtime tags at rest and reveals them on hover.
	if tt.HasText("Agent") {
		t.Fatal("RuntimeTagHover unexpectedly showed Agent tag at rest")
	}
	mainSessBox, ok := tt.Find("Main audit")
	if !ok {
		t.Fatal("missing Main audit row")
	}
	tt.Move(mainSessBox.X+mainSessBox.W/2, mainSessBox.Y+mainSessBox.H/2)
	if !tt.HasText("Agent") {
		t.Fatal("RuntimeTagHover did not reveal Agent tag on hover")
	}
	tt.Move(0, 0)
	if tt.HasText("Agent") {
		t.Fatal("RuntimeTagHover did not hide Agent tag after pointer left")
	}

	// RuntimeTagAlways displays runtime tags continuously; RuntimeTagHidden suppresses even on hover.
	runtimeMode = sidebar.RuntimeTagAlways
	tt.Frame()
	if !tt.HasText("Agent") {
		t.Fatal("RuntimeTagAlways did not show Agent tag at rest")
	}
	runtimeMode = sidebar.RuntimeTagHidden
	tt.Frame()
	tt.Move(mainSessBox.X+mainSessBox.W/2, mainSessBox.Y+mainSessBox.H/2)
	if tt.HasText("Agent") {
		t.Fatal("RuntimeTagHidden unexpectedly revealed Agent tag on hover")
	}
	tt.Move(0, 0)
	runtimeMode = sidebar.RuntimeTagHover
	tt.Frame()

	// Collapsed feat/nav exposes conservation summary in its tree-item accessible name
	// and renders badges left-to-right: [shell] < [workers] < [running].
	collapsedLabel := "feat/nav · 1 active shells · 3 active background workers · 1 running sessions"
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, collapsedLabel); !ok {
		t.Fatalf("missing collapsed worktree item with conservation label %q", collapsedLabel)
	}
	shellBox, okS := tt.Find("1 active shells")
	workerBox, okW := tt.Find("3 active background workers")
	runBox, okR := tt.Find("1 running sessions")
	if !okS || !okW || !okR {
		t.Fatalf("missing collapsed worktree badge bounds: shell=%v worker=%v run=%v", okS, okW, okR)
	}
	if !(shellBox.X < workerBox.X && workerBox.X < runBox.X) {
		t.Fatalf("collapsed badge order wrong: shell=%.1f worker=%.1f run=%.1f", shellBox.X, workerBox.X, runBox.X)
	}

	// Single click anywhere on feat/nav row expands it directly (matching project header ergonomics)
	// without firing OnSelectWorktree.
	wtText, ok := tt.Find("feat/nav")
	if !ok {
		t.Fatal("missing feat/nav row")
	}
	tt.ClickAt(wtText.X+wtText.W/2, wtText.Y+wtText.H/2)
	tt.Frame()
	if !projects[0].Worktrees[1].Expanded || selectedWt != "" {
		t.Fatalf("single click on worktree failed direct fold: expanded=%v selectedWt=%q", projects[0].Worktrees[1].Expanded, selectedWt)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · 1 active shells"); !ok {
		t.Fatal("expanded worktree did not drop running/worker summary while keeping active shells")
	}
	if _, ok := tt.Find("1 running sessions"); ok {
		t.Fatal("expanded worktree duplicated running count badge")
	}
	if _, ok := tt.Find("1 active shells"); !ok {
		t.Fatal("expanded worktree lost active shell count badge")
	}
	if !tt.HasText("Routing pass") || !tt.HasText("Quick memo") {
		t.Fatal("expanded worktree child or non-git direct session missing")
	}

	// Double clicking empty worktree opens its workspace via OnSelectWorktree.
	emptyBox, ok := tt.Find("feat/empty")
	if !ok {
		t.Fatal("missing feat/empty row")
	}
	tt.Advance(600 * time.Millisecond)
	tt.ClickAt(emptyBox.X+emptyBox.W/2, emptyBox.Y+emptyBox.H/2)
	tt.Advance(50 * time.Millisecond)
	tt.ClickAt(emptyBox.X+emptyBox.W/2, emptyBox.Y+emptyBox.H/2)
	if selectedWt != "wt-empty" {
		t.Fatalf("double-clicking empty worktree did not open workspace: selectedWt=%q", selectedWt)
	}

	// Switching ShowWorktrees=false flattens Git projects to 2 levels and shows
	// worktree icon badge ONLY on standalone (non-primary) worktree sessions.
	showWorktrees = false
	tt.Frame()
	if _, ok := tt.Find("feat/nav"); ok {
		t.Fatal("worktree container remained visible when ShowWorktrees=false")
	}
	if _, ok := tt.Find("Worktree: feat/nav"); !ok {
		t.Fatal("standalone worktree session lost its compact worktree badge in flat mode")
	}
	if _, ok := tt.Find("Worktree: main"); ok {
		t.Fatal("primary main session unexpectedly showed standalone worktree badge")
	}
	if !tt.HasText("Main audit") || !tt.HasText("Routing pass") || !tt.HasText("Quick memo") {
		t.Fatal("flattening dropped sessions")
	}

	// Clicking a session row invokes OnSelectSession.
	if err := tt.Click("Routing pass"); err != nil {
		t.Fatal(err)
	}
	if selectedSess != "s-agent" {
		t.Fatalf("selected session = %q, want s-agent", selectedSess)
	}
}

func TestWorkspaceTreeDynamicCreateBatchRemoveAndAppearances(t *testing.T) {
	projects := sampleWorkspaceProjects()
	projects[0].Worktrees[1].Expanded = true
	var revealID string
	var revealSeq uint64
	var scroll ui.ScrollState
	mode := theme.AppearanceDark

	tt := ui.NewTester(func(c *ui.Context) {
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		c.SetTheme(appearance.Theme)
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:          "Workspace",
			SelectedID:     "s-agent",
			ShowWorktrees:  true,
			AnimateChanges: true,
			Scroll:         &scroll,
			RevealID:       revealID,
			RevealSeq:      revealSeq,
		}).Width(340).Height(380)
	}, 360, 400)
	tt.Advance(300 * time.Millisecond)

	// 1. Atomic worktree + session creation settles cleanly without stuck motion.
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-new", Branch: "feat/atomic", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-atomic", Title: "Atomic session", ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
		},
	})
	revealID, revealSeq = "s-atomic", 1
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("feat/atomic") || !tt.HasText("Atomic session") {
		t.Fatal("atomic worktree + session did not render")
	}

	// 2. Batch concurrent creation (new worktree with 2 sessions + 1 in main).
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-batch", Branch: "feat/batch", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-b1", Title: "Batch worker 1", ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			{ID: "s-b2", Title: "Batch worker 2", ProviderIcon: brands.Claude(), Runtime: status.RuntimeCLI, Status: status.SessionStatusOptions{Tone: status.SessionHibernated}},
		},
	})
	projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions, sidebar.WorkspaceSession{
		ID: "s-b3", Title: "Main batch", ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle},
	})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("feat/batch") || !tt.HasText("Main batch") {
		t.Fatal("batch created rows missing")
	}

	// 3. Remove an entire worktree cleanly.
	projects[0].Worktrees = projects[0].Worktrees[:len(projects[0].Worktrees)-1]
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("feat/batch") {
		t.Fatal("removed worktree lingered in tree")
	}

	// 4. Verify all three appearances and RTL build cleanly.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
	}
}
