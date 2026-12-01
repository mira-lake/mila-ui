package sidebar_test

import (
	"bytes"
	"fmt"
	"testing"
	"testing/fstest"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func TestWorkspaceTreeAlignedAxisSlot3AndDualSpotlights(t *testing.T) {
	projects := sampleWorkspaceProjects()
	projects[0].Worktrees[1].Expanded = true
	hideWorkers := false
	monoBadges := false
	jump := sidebar.WorkspaceJumpOptions{Enabled: true, ForceActive: false}
	wtPeek := sidebar.WorkspaceWorktreePeekOptions{Enabled: true, ForceActive: false}
	selectedID := "s-main"
	var jumpedID string

	tt := ui.NewTesterWith(func(c *ui.Context) {
		var badgeTint theme.Tint
		if monoBadges {
			badgeTint = theme.TintPercent(0)
		}
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:            "Workspace",
			SelectedID:       selectedID,
			ShowWorktrees:    true,
			RuntimeTagMode:   sidebar.RuntimeTagHover,
			HideWorkerBadges: hideWorkers,
			BadgeTint:        badgeTint,
			Jump:             jump,
			WorktreePeek:     wtPeek,
			OnSelectSession: func(_, _, sID string) {
				jumpedID = sID
				selectedID = sID
			},
		}).Width(340).Height(420)
	}, 360, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// 1. Non-Git session ("Quick memo") aligns to the exact same vertical X axis
	// as Git worktree sessions ("Main audit", "Routing pass") when ShowWorktrees=true.
	gitSess, okG := tt.Find("Main audit")
	nonGitSess, okN := tt.Find("Quick memo")
	if !okG || !okN || gitSess.X != nonGitSess.X {
		t.Fatalf("non-Git session misaligned from Git session axis: git=%.1f nonGit=%.1f", gitSess.X, nonGitSess.X)
	}

	// 2. Slot 3 vertical alignment: hovering Routing pass (3 workers) vs CLI diag
	// (0 workers) keeps [• 3] intact and locks Slot 3 right edge within 1 DIP.
	routingBox, _ := tt.Find("Routing pass")
	cliBox, _ := tt.Find("CLI diag")
	tt.Move(routingBox.X+routingBox.W/2, routingBox.Y+routingBox.H/2)
	routingAgent, okRA := tt.Find("Runtime: Agent")
	if !okRA {
		t.Fatal("hovering Routing pass did not reveal Agent tag")
	}
	if _, okW := tt.Find("3 active background workers"); !okW {
		t.Fatal("hovering Routing pass unexpectedly hid purple worker badge")
	}
	tt.Move(cliBox.X+cliBox.W/2, cliBox.Y+cliBox.H/2)
	cliTagHover, okCH := tt.Find("Runtime: CLI")
	if !okCH {
		t.Fatal("hovering CLI diag did not reveal CLI tag")
	}
	if diff := (routingAgent.X + routingAgent.W) - (cliTagHover.X + cliTagHover.W); diff < -1 || diff > 1 {
		t.Fatalf("Slot 3 right edge drifted across rows with/without workers: routingRight=%.1f cliRight=%.1f",
			routingAgent.X+routingAgent.W, cliTagHover.X+cliTagHover.W)
	}

	// 3. Disabling worker badges removes [• 3] and collapses Slot 2 spacer so CLI shifts right snugly.
	hideWorkers = true
	tt.Frame()
	if _, okW := tt.Find("3 active background workers"); okW {
		t.Fatal("HideWorkerBadges=true did not hide purple worker badge")
	}
	cliTagNoWorkerSlot, okCN := tt.Find("Runtime: CLI")
	if !okCN || cliTagNoWorkerSlot.X <= cliTagHover.X+20 {
		t.Fatalf("HideWorkerBadges=true did not collapse Slot 2 spacer: before=%.1f after=%.1f", cliTagHover.X, cliTagNoWorkerSlot.X)
	}

	// 4. Shortcut A (Jump spotlight): shows right-edge vertically centered 1..4 keycaps,
	// NEVER reveals Agent/CLI runtime tags, keeps [• 3] mounted at identical bounds
	// (dimmed monochrome gray, zero layout shift), and supports both spotlight Alt+2
	// and blind 0ms Alt+1 jumps.
	hideWorkers = false
	tt.Move(0, 0)
	tt.Frame()
	workerRestBox, okWR := tt.Find("3 active background workers")
	if !okWR {
		t.Fatal("missing resting worker badge")
	}
	restPix := append([]byte(nil), tt.Image().Pix...)

	jump.ForceActive = true
	tt.Frame()
	if _, okA := tt.Find("Runtime: Agent"); okA {
		t.Fatal("Jump spotlight unexpectedly revealed Agent runtime tag")
	}
	if _, okC := tt.Find("Runtime: CLI"); okC {
		t.Fatal("Jump spotlight unexpectedly revealed CLI runtime tag")
	}
	workerJumpBox, okWJ := tt.Find("3 active background workers")
	if !okWJ || workerJumpBox != workerRestBox {
		t.Fatalf("Jump spotlight removed or shifted worker badge: rest=%+v jump=%+v", workerRestBox, workerJumpBox)
	}
	if !tt.HasText("1") || !tt.HasText("2") || !tt.HasText("4") {
		t.Fatal("Jump spotlight missing session 1..4 keycaps")
	}
	cap2, okCap2 := tt.Find("2")
	if !okCap2 {
		t.Fatal("missing jump keycap 2")
	}
	rowMid := routingBox.Y + routingBox.H/2
	capMid := cap2.Y + cap2.H/2
	if dy := capMid - rowMid; dy < -1.5 || dy > 1.5 {
		t.Fatalf("Slot 1 jump keycap vertically misaligned with session row: rowMid=%.1f capMid=%.1f", rowMid, capMid)
	}
	tt.Key(ui.Alt, ui.Key2)
	if jumpedID != "s-agent" {
		t.Fatalf("Alt+2 jump target = %q, want s-agent", jumpedID)
	}
	jump.ForceActive = false
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	if jumpedID != "s-main" {
		t.Fatalf("blind 0ms Alt+1 jump target = %q, want s-main", jumpedID)
	}

	// 5. Shortcut B (Worktree summary perspective): surfaces folded [• 3][● 1] on
	// expanded feat/nav worktree, NEVER adds rollups to project rows, NEVER shows
	// 1..4 keycaps or Agent/CLI tags, and visually dims session rows into the backdrop.
	wtPeek.ForceActive = true
	tt.Frame()
	if _, okR := tt.Find("1 running sessions"); !okR {
		t.Fatal("Worktree perspective did not surface folded running rollup on expanded feat/nav")
	}
	if _, okA := tt.Find("Runtime: Agent"); okA {
		t.Fatal("Worktree perspective unexpectedly revealed Agent runtime tag")
	}
	if _, okCap := tt.Find("2"); okCap {
		t.Fatal("Worktree perspective unexpectedly revealed jump keycaps")
	}
	if string(tt.Image().Pix) == string(restPix) {
		t.Fatal("Worktree perspective produced no visual spotlight change")
	}
	wtPeek.ForceActive = false
	monoBadges = true
	tt.Frame()
	if string(tt.Image().Pix) == string(restPix) {
		t.Fatal("MonochromeBadges=true rendered identically to tinted badges")
	}
}

func TestWorkspaceTreeIndependentStatusDotSettings(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-run", Title: "Active run", Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning, Unread: true},
						},
						{
							ID: "s-hib", Title: "Hibernated", Runtime: status.RuntimeCLI,
							Status: status.SessionStatusOptions{Tone: status.SessionHibernated},
						},
					},
				},
			},
		},
	}
	sem := status.SessionDotFull
	sat := status.SessionDotStandard
	hibText := ""
	tt := ui.NewTesterWith(func(c *ui.Context) {
		hibText = status.SessionStatusText(c, status.SessionHibernated)
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:               "Nav",
			ShowWorktrees:       true,
			StatusDotSemantics:  sem,
			StatusDotSaturation: sat,
			ReduceMotion:        true,
		}).Width(320).Height(220)
	}, 360, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	basePix := append([]byte(nil), tt.Image().Pix...)

	sem = status.SessionDotFocused
	tt.Frame()
	focusedPix := append([]byte(nil), tt.Image().Pix...)
	if string(focusedPix) == string(basePix) {
		t.Fatal("StatusDotSemantics=SessionDotFocused produced no visual change on hibernated row")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Hibernated · "+hibText); !ok {
		t.Fatalf("focused semantics altered hibernated accessible label (want %q)", "Hibernated · "+hibText)
	}

	sat = status.SessionDotSoft
	tt.Frame()
	softPix := append([]byte(nil), tt.Image().Pix...)
	if string(softPix) == string(focusedPix) {
		t.Fatal("StatusDotSaturation=SessionDotSoft produced no visual change")
	}

	sat = status.SessionDotMonochrome
	tt.Frame()
	monoPix := append([]byte(nil), tt.Image().Pix...)
	if string(monoPix) == string(softPix) {
		t.Fatal("StatusDotSaturation=SessionDotMonochrome produced no visual change")
	}
}

func TestWorkspaceTreeOfflineDotBareHoverAndDoubleClickGuard(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "feat/guard", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-off", Title: "Released paused", Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionOffline, QueuePaused: true},
						},
						{
							ID: "s-err", Title: "Failed build", Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionError},
						},
					},
				},
			},
		},
	}
	openedWT := ""
	tt := ui.NewTesterWith(func(c *ui.Context) {
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:            "Nav",
			ShowWorktrees:    true,
			ReduceMotion:     true,
			OnSelectWorktree: func(_, wtID string) { openedWT = wtID },
		}).Width(320).Height(220)
	}, 360, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Offline session still renders its hollow status mark + pause bars and exposes paused status in row label.
	if _, ok := tt.Find("Confirmed released or not started · Queue paused"); !ok {
		t.Fatal("SessionOffline + QueuePaused did not mount status dot")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Released paused · Confirmed released or not started · Queue paused"); !ok {
		t.Fatal("session row accessible label missing QueuePaused description")
	}

	// Without OnSessionTail, hovering a session row keeps its error dot visible.
	errRow, ok := tt.Find("Failed build")
	if !ok {
		t.Fatal("missing error session row")
	}
	tt.Move(errRow.X+errRow.W/2, errRow.Y+errRow.H/2)
	tt.Frame()
	if _, ok := tt.Find("Known execution error"); !ok {
		t.Fatal("bare WorkspaceTree lost status dot on hover when OnSessionTail is nil")
	}
	tt.Move(0, 0)

	// Normal double-click on expanded worktree opens it AND keeps it expanded.
	wtRow, ok := tt.Find("feat/guard")
	if !ok {
		t.Fatal("missing feat/guard worktree row")
	}
	wx, wy := wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2
	tt.ClickAt(wx, wy)
	tt.Frame()
	if projects[0].Worktrees[0].Expanded {
		t.Fatal("single click did not fold worktree")
	}
	tt.ClickAt(wx, wy) // second click triggers DoubleClicked
	tt.Frame()
	if openedWT != "w1" || !projects[0].Worktrees[0].Expanded {
		t.Fatalf("double-click did not open worktree while restoring fold state: opened=%q expanded=%v",
			openedWT, projects[0].Worktrees[0].Expanded)
	}
}

func TestWorkspaceTreeIdleZeroRebuildAndOffscreenRunningSilent(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 0, 40)
	for i := range 40 {
		tone := status.SessionIdle
		if i >= 35 {
			tone = status.SessionRunning // strictly below the 220px scroll viewport
		}
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:      fmt.Sprintf("s-%02d", i),
			Title:   fmt.Sprintf("Session %02d", i),
			Runtime: status.RuntimeAgent,
			Status:  status.SessionStatusOptions{Tone: tone},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{ID: "p1", Label: "big-repo", Expanded: true, Worktrees: []sidebar.WorkspaceWorktree{
			{ID: "w1", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
		}},
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:         "Nav",
			ShowWorktrees: true,
		}).Width(320).Height(220)
	}, 360, 240)
	tt.Frame()
	settled := builds
	tt.Advance(2 * time.Second)
	if builds != settled {
		t.Fatalf("idle WorkspaceTree rebuilt %d times over 2s with only offscreen running rows", builds-settled)
	}
}

func TestHiddenWorkspaceDoesNotCaptureJump(t *testing.T) {
	projects := sampleWorkspaceProjects()
	hidden := false
	jumps := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Hidden(hidden).Children(func() {
			sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{Jump: sidebar.WorkspaceJumpOptions{Enabled: true, ForceActive: true}, OnSelectSession: func(_, _, _ string) { jumps++ }}).Width(340).Height(420)
		})
	}, 360, 440)
	tt.Key(ui.Alt, ui.Key1)
	if jumps != 1 {
		t.Fatal("visible shortcut was unavailable")
	}
	hidden = true
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	if jumps != 1 {
		t.Fatal("hidden tree captured shortcut")
	}
}

func TestFocusedTailReplacesStatusDot(t *testing.T) {
	projects := sampleWorkspaceProjects()
	force, focus := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{ShowWorktrees: true, ReduceMotion: true, OnSessionTail: func(c *ui.Context, _ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) bool {
			if s.ID != "s-main" {
				return false
			}
			action := ui.ButtonBase(c).Size(8, 8).Label("Tail")
			if focus {
				action.Focus()
			}
			return force
		}}).Width(340).Height(420)
	}, 360, 440)
	idle := append([]byte(nil), tt.Image().Pix...)
	force = true
	tt.Frame()
	if bytes.Equal(idle, tt.Image().Pix) {
		t.Fatal("fixture lacks visible status dot")
	}
	force = false
	focus = true
	tt.Frame()
	if !tt.Focused("Tail") {
		t.Fatal("tail did not receive focus")
	}
	focused := append([]byte(nil), tt.Image().Pix...)
	force = true
	tt.Frame()
	if !bytes.Equal(focused, tt.Image().Pix) {
		t.Error("focusing the tail left the status dot visible")
	}
}

func TestWorkspaceTreeCollapsedSelectedSessionKeepsBadgesAndWeakSelection(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{
				{
					ID: "proj-git", Label: "mila-ui", Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID: "wt-nav", Branch: "feat/session-nav", Expanded: true, ActiveShells: 1,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID: "s-selected", Title: "Active routing", ProviderIcon: brands.OpenAI(),
									Runtime: status.RuntimeAgent, ActiveWorkers: 3,
									Status: status.SessionStatusOptions{Tone: status.SessionRunning},
								},
							},
						},
						{
							ID: "wt-other", Branch: "fix/scroll-clip", Expanded: false,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID: "s-other", Title: "Other run", ProviderIcon: brands.Claude(),
									Runtime: status.RuntimeAgent,
									Status:  status.SessionStatusOptions{Tone: status.SessionRunning},
								},
							},
						},
					},
				},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			selectedID := "s-selected"

			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
					Label:         "Workspace",
					SelectedID:    selectedID,
					ShowWorktrees: true,
					ReduceMotion:  true,
					OnWorktreeTail: func(c *ui.Context, _ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
						c.Key("wt-open")
						sidebar.RowAction(c, row, "Open "+wt.Branch, icons.AppWindow())
						c.Key("wt-new")
						sidebar.RowAction(c, row, "New "+wt.Branch, icons.MessageSquarePlus())
					},
					OnSessionTail: func(c *ui.Context, _ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) bool {
						c.Key("sess-arch")
						sidebar.RowAction(c, row, "Archive "+s.Title, icons.Archive())
						return false
					},
				}).Width(340).Height(320).Background(app.Theme.Background)
			}, 360, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")

			// Single click feat/session-nav to collapse it, then move mouse completely away.
			wtBox, ok := tt.Find("feat/session-nav")
			if !ok {
				t.Fatal("missing feat/session-nav row")
			}
			tt.ClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
			tt.Frame()
			tt.Move(0, 0)
			tt.Frame()

			if projects[0].Worktrees[0].Expanded {
				t.Fatal("clicking feat/session-nav did not collapse it")
			}

			// 1. All three conservation badges ([>_ 1], [• 3], [● 1]) MUST stay visibly painted after pointer leaves.
			runBox, okR := tt.Find("1 running sessions")
			workerBox, okW := tt.Find("3 active background workers")
			shellBox, okS := tt.Find("1 active shells")
			if !okR || !okW || !okS {
				t.Fatalf("collapsed feat/session-nav missing conservation badges: shell=%v worker=%v run=%v", okS, okW, okR)
			}
			if !(shellBox.X < workerBox.X && workerBox.X < runBox.X) {
				t.Fatalf("collapsed conservation badge order wrong: shell=%.1f worker=%.1f run=%.1f", shellBox.X, workerBox.X, runBox.X)
			}
			gapSW := workerBox.X - (shellBox.X + shellBox.W)
			gapWR := runBox.X - (workerBox.X + workerBox.W)
			if diff := gapSW - gapWR; diff < -0.5 || diff > 0.5 {
				t.Fatalf("%s: collapsed conservation badge gaps uneven: shell->worker=%.1f worker->run=%.1f", mode, gapSW, gapWR)
			}
			if diff := workerBox.W - runBox.W; diff < -0.5 || diff > 0.5 {
				t.Fatalf("%s: single-digit count badge widths mismatched: worker=%.1f run=%.1f", mode, workerBox.W, runBox.W)
			}
			restImg := tt.Image()
			// At rest (pointer outside row), sample the row's own background and verify
			// each of the three badges paints distinct foreground pixels independently.
			rowBg := restImg.RGBAAt(int(shellBox.X-6), int(shellBox.Y+shellBox.H/2))
			for _, b := range []struct {
				name string
				rect ui.Rect
			}{
				{"shell", shellBox},
				{"worker", workerBox},
				{"running", runBox},
			} {
				ink := 0
				for y := int(b.rect.Y); y < int(b.rect.Y+b.rect.H); y++ {
					for x := int(b.rect.X); x < int(b.rect.X+b.rect.W); x++ {
						if restImg.RGBAAt(x, y) != rowBg {
							ink++
						}
					}
				}
				if ink == 0 {
					t.Fatalf("%s: collapsed %s badge painted no visible foreground pixels at rest", mode, b.name)
				}
			}

			// 2. Collapsed worktree containing the selected session keeps a restrained weak-selected visual mark
			//    without setting Selected(true), distinct from unselected collapsed fix/scroll-clip.
			navItem, okN := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · 1 active shells · 3 active background workers · 1 running sessions")
			otherItem, okO := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · 1 running sessions")
			if !okN || !okO {
				t.Fatalf("missing collapsed worktree items: nav=%v other=%v", okN, okO)
			}
			if navItem.Selected {
				t.Fatal("collapsed ancestor worktree must not claim direct Selected(true)")
			}
			barX := int(navItem.Bounds.X + 1)
			if mode == theme.AppearanceBlack {
				barX = int(navItem.Bounds.X + 7)
			}
			navBarPx := restImg.RGBAAt(barX, int(navItem.Bounds.Y+navItem.Bounds.H/2))
			otherBarPx := restImg.RGBAAt(barX, int(otherItem.Bounds.Y+otherItem.Bounds.H/2))
			if navBarPx == otherBarPx {
				t.Fatalf("%s: collapsed worktree containing selected session lacks weak-selected indicator: nav=%v other=%v",
					mode, navBarPx, otherBarPx)
			}

			// 3. Counts above 9 cap both badges at "9+" while preserving exact accessible totals.
			projects[0].Worktrees[0].ActiveShells = 12
			projects[0].Worktrees[0].Sessions[0].ActiveWorkers = 14
			tt.Frame()
			capped := 0
			for _, txt := range tt.Texts() {
				if txt == "9+" {
					capped++
				}
			}
			if capped < 2 {
				t.Fatalf("%s: expected both >9 badges to cap at 9+, got %d in texts=%v", mode, capped, tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · 12 active shells · 14 active background workers · 1 running sessions"); !ok {
				t.Fatalf("%s: capped 9+ badges lost exact accessible totals", mode)
			}
		})
	}
}

func TestWorkspaceTreeWorktreeDoubleClickReleaseSuppression(t *testing.T) {
	newFixture := func() (*ui.Tester, []sidebar.WorkspaceProject, *int, float32, float32) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p1", Label: "repo", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "w1", Branch: "feat/dbl", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s1", Title: "Session 1", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
						},
					},
				},
			},
		}
		opened := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
				Label:            "Nav",
				ShowWorktrees:    true,
				ReduceMotion:     true,
				OnSelectWorktree: func(_, _ string) { opened++ },
			}).Width(320).Height(220)
		}, 360, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		wtRow, ok := tt.Find("feat/dbl")
		if !ok {
			t.Fatal("missing feat/dbl worktree row")
		}
		return tt, projects, &opened, wtRow.X + wtRow.W/2, wtRow.Y + wtRow.H/2
	}

	t.Run("coalesced-double-click-then-hover-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Coalesced second click (press+release in same frame) triggers DoubleClicked and Clicked together.
		tt.ClickAt(wx, wy)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("coalesced double-click failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Stay hovered past the double-click window; the next single click must not be swallowed.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after coalesced double-click while hovered was swallowed")
		}
	})

	t.Run("split-frame-double-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press fires DoubleClicked before release.
		tt.Press(wx, wy)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("split-frame double-click press failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Trailing release must be suppressed so fold state stays restored.
		tt.Release(wx, wy)
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("trailing release of split-frame double-click inverted fold state")
		}
		// Subsequent single click while still hovered works normally.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after split-frame double-click while hovered was swallowed")
		}
	})

	t.Run("canceled-second-press-while-hovered", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		tt.Press(wx, wy)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("second press failed to open and restore: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Cancel the second press while pointer remains over the row.
		tt.CancelPress()
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("canceled second press altered fold state")
		}
		// Next single click while still hovered must toggle fold state.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after canceled second press while hovered was swallowed")
		}
	})

	t.Run("drag-out-and-back-before-second-release", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press triggers DoubleClicked and restores Expanded=true.
		tt.Press(wx, wy)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("second press failed to open and restore: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Drag pointer outside the row while still holding primary button, then redraw.
		tt.Move(wx, wy+120)
		tt.Frame()
		// Move back inside the row and release: trailing click must stay suppressed.
		tt.Move(wx, wy)
		tt.Frame()
		tt.Release(wx, wy)
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("moving pointer out and back before releasing second press inverted fold state")
		}
		// A later fresh single click while hovered still toggles disclosure.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(wx, wy)
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after move-out-and-back double-click was swallowed")
		}
	})
}

func TestWorkspaceTreeAccessibleLabelCacheInvalidation(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "feat/cache", Primary: false, Expanded: false, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s1", Title: "Build", ActiveWorkers: 2,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
					},
				},
			},
		},
	}
	opts := sidebar.WorkspaceTreeOptions{
		Label:         "Nav",
		ShowWorktrees: true,
		ReduceMotion:  true,
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		sidebar.WorkspaceTree(c, projects, opts).Width(320).Height(220)
	}, 360, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 2 active background workers · 1 running sessions"); !ok {
		t.Fatal("initial collapsed worktree label mismatch")
	}

	// HideWorkerBadges invalidates worktree label.
	opts.HideWorkerBadges = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 1 running sessions"); !ok {
		t.Fatal("HideWorkerBadges change did not update worktree label")
	}

	// Expanding worktree hides folded stats unless worktree spotlight is active.
	projects[0].Worktrees[0].Expanded = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells"); !ok {
		t.Fatal("expanding worktree did not update worktree label")
	}
	opts.WorktreePeek.Enabled = true
	opts.WorktreePeek.ForceActive = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 1 running sessions"); !ok {
		t.Fatal("spotlight activation did not restore folded stats in worktree label")
	}
	opts.WorktreePeek.ForceActive = false
	opts.HideWorkerBadges = false

	// Locale switch invalidates both worktree and session labels.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 个活跃终端"); !ok {
		t.Fatalf("locale switch did not update worktree label: %v", tt.AccessAll())
	}

	// Flattened mode + QueuePaused + Unread uses localized sessionWithUnread and sessionWithQueuePaused templates in both EN and ZH.
	tt.SetLocale("en")
	opts.ShowWorktrees = false
	projects[0].Worktrees[0].Sessions[0].Status = status.SessionStatusOptions{
		Tone:        status.SessionIdle,
		Unread:      true,
		QueuePaused: true,
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · Worktree: feat/cache · 2 active background workers · Idle, round finished or interrupted · Unread replies · Queue paused"); !ok {
		t.Fatalf("EN session label mismatch: %v", tt.AccessAll())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · Worktree：feat/cache · 2 个活跃后台子任务 · 空闲、本轮完成或已中断 · 有未读回复 · 队列已暂停"); !ok {
		t.Fatalf("ZH session label mismatch: %v", tt.AccessAll())
	}

	// Runtime i18n.Register override takes effect on the next frame without changing locale or remounting rows.
	opts.ShowWorktrees = true
	opts.WorktreePeek.Enabled = true
	opts.WorktreePeek.ForceActive = true
	projects[0].Worktrees[0].Expanded = true
	tt.SetLocale("de")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 个活跃终端 · 2 个活跃后台子任务"); !ok {
		t.Fatalf("precondition: fallback worktree label mismatch before i18n.Register: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · 2 个活跃后台子任务 · 空闲、本轮完成或已中断 · 有未读回复 · 队列已暂停"); !ok {
		t.Fatalf("precondition: fallback session label mismatch before i18n.Register: %v", tt.AccessAll())
	}
	cat, err := mygoi18n.NewCatalog(fstest.MapFS{
		"de.json": &fstest.MapFile{Data: []byte(`{
			"@@locale": "de",
			"mila.sessionShellCount": "{count} Shells aktiv",
			"mila.sessionWorkersActive": "{count} Worker aktiv",
			"mila.sessionIdle": "Bereit",
			"mila.sessionWithUnread": "{status} · Ungelesen",
			"mila.sessionWithQueuePaused": "{status} · Pausiert"
		}`)},
	}, "de")
	if err != nil {
		t.Fatal(err)
	}
	mygoi18n.Register(cat)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 Shells aktiv · 2 Worker aktiv"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached worktree label without locale switch: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · 2 Worker aktiv · Bereit · Ungelesen · Pausiert"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached session label without locale switch: %v", tt.AccessAll())
	}
}

func BenchmarkWorkspaceTreeWarmFrame(b *testing.B) {
	sessions := make([]sidebar.WorkspaceSession, 0, 20)
	for i := range 20 {
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:            fmt.Sprintf("s-%02d", i),
			Title:         fmt.Sprintf("Session %02d", i),
			Runtime:       status.RuntimeAgent,
			ActiveWorkers: i % 3,
			Status:        status.SessionStatusOptions{Tone: status.SessionIdle, Unread: i%4 == 0, QueuePaused: i%5 == 0},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w1", Branch: "main", Primary: true, Expanded: true, ActiveShells: 2, Sessions: sessions[:10]},
				{ID: "w2", Branch: "feat/cache", Expanded: false, ActiveShells: 1, Sessions: sessions[10:]},
			},
		},
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:         "Nav",
			ShowWorktrees: true,
			ReduceMotion:  true,
		}).Width(320).Height(420)
	}, 360, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
