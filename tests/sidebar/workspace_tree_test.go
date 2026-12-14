package sidebar_test

import (
	"bytes"
	"fmt"
	"image/color"
	"runtime"
	"testing"
	"testing/fstest"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Surface), style.Padding(24)).Children(func() {
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:            prop.Str("Projects"),
				SelectedID:       prop.Str("s1"),
				TreeGuides:       true,
				HideDisclosure:   true,
				NeutralSelection: true,
				GuideRowHeight:   34,
				ContentPadding:   [4]float32{18, 16, 18, 16},
				Scroll:           scroll,
			}).Style(style.Width(300)).Style(style.Height(220)).Style(style.Background(style.Palette.Background)).Style(style.Radius(14)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 280), testkit.WithReduceMotion(true)).Tester
	tt.Scroll(ui.Point{X: 160, Y: 140}, 0, 32)
	tt.Frame()
	if scroll.Y() <= 0 {
		t.Fatalf("sidebar did not scroll: scrollY=%g", scroll.Y())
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
						{ID: "s-main", Title: "Main audit", ProviderIcon: icons.Sparkles(), Runtime: status.RuntimeAgent, Status: sidebar.SessionStatus{Tone: status.SessionIdle, Unread: true}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/nav", Primary: false, Expanded: false, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-agent", Title: "Routing pass", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, ActiveWorkers: 3, Status: sidebar.SessionStatus{Tone: status.SessionRunning, QueuePaused: true}},
						{ID: "s-cli", Title: "CLI diag", ProviderIcon: icons.Bot(), Runtime: status.RuntimeCLI, Status: sidebar.SessionStatus{Tone: status.SessionHibernated}},
					},
				},
			},
		},
		{
			ID: "proj-chat", Label: "General Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-note", Title: "Quick memo", ProviderIcon: icons.Bot(), Runtime: status.RuntimeAgent, Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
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

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() int {
			data.track()
			k := int(runtimeMode)
			if showWorktrees {
				k |= 8
			}
			return k
		}, func(k int) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Workspace"),
				SelectedID:       func() string { data.track(); return selectedID },
				ShowWorktrees:    k&8 != 0,
				RuntimeTagMode:   sidebar.RuntimeTagMode(k & 7),
				AnimateChanges:   true,
				OnSelectWorktree: func(_, wtID string) { defer data.refresh(); selectedWt = wtID; selectedID = wtID },
				OnSelectSession:  func(_, _, sID string) { defer data.refresh(); selectedSess = sID; selectedID = sID },
			}).Style(style.Width(340)).Style(style.Height(420))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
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
	tt.MoveTo(ui.Point{X: mainSessBox.X + mainSessBox.W/2, Y: mainSessBox.Y + mainSessBox.H/2})
	if !tt.HasText("Agent") {
		t.Fatal("RuntimeTagHover did not reveal Agent tag on hover")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	if tt.HasText("Agent") {
		t.Fatal("RuntimeTagHover did not hide Agent tag after pointer left")
	}

	// RuntimeTagAlways displays runtime tags continuously; RuntimeTagHidden suppresses even on hover.
	runtimeMode = sidebar.RuntimeTagAlways
	data.publish()
	tt.Frame()
	if !tt.HasText("Agent") {
		t.Fatal("RuntimeTagAlways did not show Agent tag at rest")
	}
	runtimeMode = sidebar.RuntimeTagHidden
	data.publish()
	tt.Frame()
	tt.MoveTo(ui.Point{X: mainSessBox.X + mainSessBox.W/2, Y: mainSessBox.Y + mainSessBox.H/2})
	if tt.HasText("Agent") {
		t.Fatal("RuntimeTagHidden unexpectedly revealed Agent tag on hover")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	runtimeMode = sidebar.RuntimeTagHover
	data.publish()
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
	tt.ClickAt(ui.Point{X: wtText.X + wtText.W/2, Y: wtText.Y + wtText.H/2})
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
	tt.ClickAt(ui.Point{X: emptyBox.X + emptyBox.W/2, Y: emptyBox.Y + emptyBox.H/2})
	tt.Advance(50 * time.Millisecond)
	tt.PressButton(ui.Point{X: emptyBox.X + emptyBox.W/2, Y: emptyBox.Y + emptyBox.H/2}, 0, 2)
	tt.Release(ui.Point{X: emptyBox.X + emptyBox.W/2, Y: emptyBox.Y + emptyBox.H/2})
	if selectedWt != "wt-empty" {
		t.Fatalf("double-clicking empty worktree did not open workspace: selectedWt=%q", selectedWt)
	}

	// Switching ShowWorktrees=false flattens Git projects to 2 levels and shows
	// worktree icon badge ONLY on standalone (non-primary) worktree sessions.
	showWorktrees = false
	data.publish()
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
	var ws sidebar.WorkspaceState
	scroll := ui.NewScrollState()
	mode := theme.AppearanceDark

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.Adopt(ui.NewMemo(func() theme.AppearanceMode { data.track(); return mode }))
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:          prop.Str("Workspace"),
			SelectedID:     prop.Str("s-agent"),
			ShowWorktrees:  true,
			AnimateChanges: true,
			Scroll:         scroll,
		}).Style(style.Width(340)).Style(style.Height(380))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 400)).Tester
	tt.Advance(300 * time.Millisecond)

	// 1. Atomic worktree + session creation settles cleanly without stuck motion.
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-new", Branch: "feat/atomic", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-atomic", Title: "Atomic session", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
		},
	})
	data.publish()
	ws.Reveal("s-atomic")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("feat/atomic") || !tt.HasText("Atomic session") {
		t.Fatal("atomic worktree + session did not render")
	}

	// 2. Batch concurrent creation (new worktree with 2 sessions + 1 in main).
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-batch", Branch: "feat/batch", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-b1", Title: "Batch worker 1", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
			{ID: "s-b2", Title: "Batch worker 2", ProviderIcon: icons.Bot(), Runtime: status.RuntimeCLI, Status: sidebar.SessionStatus{Tone: status.SessionHibernated}},
		},
	})
	projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions, sidebar.WorkspaceSession{
		ID: "s-b3", Title: "Main batch", ProviderIcon: icons.Sparkles(), Runtime: status.RuntimeAgent, Status: sidebar.SessionStatus{Tone: status.SessionIdle},
	})
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("feat/batch") || !tt.HasText("Main batch") {
		t.Fatal("batch created rows missing")
	}

	// 3. Remove an entire worktree cleanly.
	projects[0].Worktrees = projects[0].Worktrees[:len(projects[0].Worktrees)-1]
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("feat/batch") {
		t.Fatal("removed worktree lingered in tree")
	}

	// 4. Verify all three appearances and RTL build cleanly.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		data.publish()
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
	jumpForce := false
	wtPeekForce := false
	selectedID := "s-main"
	var jumpedID string

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() int {
			data.track()
			k := 0
			if hideWorkers {
				k |= 1
			}
			if monoBadges {
				k |= 2
			}
			return k
		}, func(k int) {
			var badgeTint theme.Tint
			if k&2 != 0 {
				badgeTint = theme.TintPercent(0)
			}
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Workspace"),
				SelectedID:       func() string { data.track(); return selectedID },
				ShowWorktrees:    true,
				RuntimeTagMode:   sidebar.RuntimeTagHover,
				HideWorkerBadges: k&1 != 0,
				BadgeTint:        badgeTint,
				Jump: sidebar.WorkspaceJumpOptions{
					Enabled:     prop.True,
					ForceActive: func() bool { data.track(); return jumpForce },
				},
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:     prop.True,
					ForceActive: func() bool { data.track(); return wtPeekForce },
				},
				OnSelectSession: func(_, _, sID string) {
					defer data.refresh()
					jumpedID = sID
					selectedID = sID
				},
			}).Style(style.Width(340)).Style(style.Height(420))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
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
	tt.MoveTo(ui.Point{X: routingBox.X + routingBox.W/2, Y: routingBox.Y + routingBox.H/2})
	routingAgent, okRA := tt.Find("Runtime: Agent")
	if !okRA {
		t.Fatal("hovering Routing pass did not reveal Agent tag")
	}
	if _, okW := tt.Find("3 active background workers"); !okW {
		t.Fatal("hovering Routing pass unexpectedly hid purple worker badge")
	}
	tt.MoveTo(ui.Point{X: cliBox.X + cliBox.W/2, Y: cliBox.Y + cliBox.H/2})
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
	data.publish()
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
	data.publish()
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	workerRestBox, okWR := tt.Find("3 active background workers")
	if !okWR {
		t.Fatal("missing resting worker badge")
	}
	restPix := append([]byte(nil), tt.Image().Pix...)

	jumpForce = true
	data.publish()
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
	jumpForce = false
	data.publish()
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	if jumpedID != "s-main" {
		t.Fatalf("blind 0ms Alt+1 jump target = %q, want s-main", jumpedID)
	}

	// 5. Shortcut B (Worktree summary perspective): surfaces folded [• 3][● 1] on
	// expanded feat/nav worktree, NEVER adds rollups to project rows, NEVER shows
	// 1..4 keycaps or Agent/CLI tags, and visually dims session rows into the backdrop.
	wtPeekForce = true
	data.publish()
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
	wtPeekForce = false
	monoBadges = true
	data.publish()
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
							Status: sidebar.SessionStatus{Tone: status.SessionRunning, Unread: true},
						},
						{
							ID: "s-hib", Title: "Hibernated", Runtime: status.RuntimeCLI,
							Status: sidebar.SessionStatus{Tone: status.SessionHibernated},
						},
					},
				},
			},
		},
	}
	sem := status.SessionDotFull
	sat := status.SessionDotStandard
	hibText := ""
	var data hostChanges
	tt := testkit.New(t, func() {
		hibText = status.SessionStatusText(status.SessionHibernated)
		ui.DynamicOn(func() [2]uint8 {
			data.track()
			return [2]uint8{uint8(sem), uint8(sat)}
		}, func(k [2]uint8) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:               prop.Str("Nav"),
				ShowWorktrees:       true,
				StatusDotSemantics:  status.SessionDotSemantics(k[0]),
				StatusDotSaturation: status.SessionDotSaturation(k[1]),
			}).Style(style.Width(320)).Style(style.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	basePix := append([]byte(nil), tt.Image().Pix...)

	sem = status.SessionDotFocused
	data.publish()
	tt.Frame()
	focusedPix := append([]byte(nil), tt.Image().Pix...)
	if string(focusedPix) == string(basePix) {
		t.Fatal("StatusDotSemantics=SessionDotFocused produced no visual change on hibernated row")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Hibernated · "+hibText); !ok {
		t.Fatalf("focused semantics altered hibernated accessible label (want %q)", "Hibernated · "+hibText)
	}

	sat = status.SessionDotSoft
	data.publish()
	tt.Frame()
	softPix := append([]byte(nil), tt.Image().Pix...)
	if string(softPix) == string(focusedPix) {
		t.Fatal("StatusDotSaturation=SessionDotSoft produced no visual change")
	}

	sat = status.SessionDotMonochrome
	data.publish()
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
							Status: sidebar.SessionStatus{Tone: status.SessionOffline, QueuePaused: true},
						},
						{
							ID: "s-err", Title: "Failed build", Runtime: status.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: status.SessionError},
						},
					},
				},
			},
		},
	}
	openedWT := ""
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:            prop.Str("Nav"),
			ShowWorktrees:    true,
			OnSelectWorktree: func(_, wtID string) { defer data.refresh(); openedWT = wtID },
		}).Style(style.Width(320)).Style(style.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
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
	tt.MoveTo(ui.Point{X: errRow.X + errRow.W/2, Y: errRow.Y + errRow.H/2})
	tt.Frame()
	if _, ok := tt.Find("Known execution error"); !ok {
		t.Fatal("bare WorkspaceTree lost status dot on hover when OnSessionTail is nil")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})

	// Normal double-click on expanded worktree opens it AND keeps it expanded.
	wtRow, ok := tt.Find("feat/guard")
	if !ok {
		t.Fatal("missing feat/guard worktree row")
	}
	wx, wy := wtRow.X+wtRow.W/2, wtRow.Y+wtRow.H/2
	tt.ClickAt(ui.Point{X: wx, Y: wy})
	tt.Frame()
	if projects[0].Worktrees[0].Expanded {
		t.Fatal("single click did not fold worktree")
	}
	tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
	tt.Release(ui.Point{X: wx, Y: wy}) // second click triggers DoubleClicked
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
			Status:  sidebar.SessionStatus{Tone: tone},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{ID: "p1", Label: "big-repo", Expanded: true, Worktrees: []sidebar.WorkspaceWorktree{
			{ID: "w1", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
		}},
	}
	builds := 0
	tt := testkit.New(t, func() {
		builds++
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Nav"),
			ShowWorktrees: true,
		}).Style(style.Width(320)).Style(style.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240)).Tester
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
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Hidden(func() bool { data.track(); return hidden }).Children(func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True, ForceActive: prop.True},
				OnSelectSession: func(_, _, _ string) { defer data.refresh(); jumps++ },
			}).Style(style.Width(340)).Style(style.Height(420))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440)).Tester
	tt.Key(ui.Alt, ui.Key1)
	if jumps != 1 {
		t.Fatal("visible shortcut was unavailable")
	}
	hidden = true
	data.publish()
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	if jumps != 1 {
		t.Fatal("hidden tree captured shortcut")
	}
}

func TestWorkspaceJumpKeepsPendingUndoClickable(t *testing.T) {
	var undo button.UndoButtonState
	commits := 0
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, []sidebar.WorkspaceProject{{
			ID: "project", Label: "Project", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{{ID: "s-main", Title: "Main"}, {ID: "s-next", Title: "Next"}},
		}}, sidebar.WorkspaceTreeOptions{
			ShowWorktrees: true, Jump: sidebar.WorkspaceJumpOptions{Enabled: prop.True},
			OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
				if sess.ID != "s-main" {
					return false
				}
				button.UndoButton(&undo, "Archive", button.UndoButtonOptions{
					Style: button.Style{Size: button.Small, IconOnly: true}, Icon: icons.Archive,
					UndoLabel: prop.Str("Undo archive"), OnCommit: func(uint64) { commits++ },
				})
				return false
			},
			SessionTailActive: func(_, _, id string) bool { return id == "s-main" && undo.Phase() != button.UndoIdle },
		}).Style(style.Width(340), style.Height(420))
	}, testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
	if err := tt.Click("Archive"); err != nil || undo.Phase() != button.UndoPending {
		t.Fatalf("start archive: %v, phase %v", err, undo.Phase())
	}
	tt.HoldModifiers(ui.Alt)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasExactText("2") || tt.HasExactText("1") {
		t.Fatalf("expected jump hints only on sessions without a pending action: %v", tt.Texts())
	}
	if err := tt.Click("Undo archive"); err != nil || undo.Phase() != button.UndoIdle {
		t.Fatalf("undo during jump: %v, phase %v", err, undo.Phase())
	}
	if !tt.HasExactText("1") {
		t.Fatal("first jump hint did not return after undo")
	}
	tt.HoldModifiers(0)
	tt.Advance(3 * time.Second)
	if commits != 0 {
		t.Fatal("archive committed after undo")
	}
}

func TestFocusedTailReplacesStatusDot(t *testing.T) {
	projects := sampleWorkspaceProjects()
	force, focus := false, false
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{ShowWorktrees: true, SessionTailActive: func(_, _, id string) bool { data.track(); return id == "s-main" && force }, OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) bool {
			if s.ID != "s-main" {
				return false
			}
			action := ui.ButtonBase().Style(style.Width(8), style.Height(8)).Label("Tail")
			ui.Watch(func() bool { data.track(); return focus }, func(f, _ bool) {
				if f {
					action.Focus()
				}
			})
			return false
		}}).Style(style.Width(340)).Style(style.Height(420))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
	idle := append([]byte(nil), tt.Image().Pix...)
	force = true
	data.publish()
	tt.Frame()
	if bytes.Equal(idle, tt.Image().Pix) {
		t.Fatal("fixture lacks visible status dot")
	}
	force = false
	focus = true
	data.publish()
	tt.Frame()
	if !tt.Focused("Tail") {
		t.Fatal("tail did not receive focus")
	}
	focused := append([]byte(nil), tt.Image().Pix...)
	force = true
	data.publish()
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
									ID: "s-selected", Title: "Active routing", ProviderIcon: icons.Terminal(),
									Runtime: status.RuntimeAgent, ActiveWorkers: 3,
									Status: sidebar.SessionStatus{Tone: status.SessionRunning},
								},
							},
						},
						{
							ID: "wt-other", Branch: "fix/scroll-clip", Expanded: false,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID: "s-other", Title: "Other run", ProviderIcon: icons.Bot(),
									Runtime: status.RuntimeAgent,
									Status:  sidebar.SessionStatus{Tone: status.SessionRunning},
								},
							},
						},
					},
				},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			selectedID := "s-selected"

			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					data.track()
					return projects
				}, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("Workspace"),
					SelectedID:    func() string { data.track(); return selectedID },
					ShowWorktrees: true,
					OnWorktreeTail: func(_ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {

						sidebar.RowAction(row, "Open "+wt.Branch, icons.AppWindow())

						sidebar.RowAction(row, "New "+wt.Branch, icons.MessageSquarePlus())
					},
					OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) bool {

						sidebar.RowAction(row, "Archive "+s.Title, icons.Archive())
						return false
					},
				}).Style(style.Width(340)).Style(style.Height(320)).Style(style.Background(app.Theme.Background))
			}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")

			// Single click feat/session-nav to collapse it, then move mouse completely away.
			wtBox, ok := tt.Find("feat/session-nav")
			if !ok {
				t.Fatal("missing feat/session-nav row")
			}
			tt.ClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
			tt.Frame()
			tt.MoveTo(ui.Point{X: 0, Y: 0})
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
			data.publish()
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
							{ID: "s1", Title: "Session 1", Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
						},
					},
				},
			},
		}
		opened := 0
		var data hostChanges
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Nav"),
				ShowWorktrees:    true,
				OnSelectWorktree: func(_, _ string) { defer data.refresh(); opened++ },
			}).Style(style.Width(320)).Style(style.Height(220))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
		wtRow, ok := tt.Find("feat/dbl")
		if !ok {
			t.Fatal("missing feat/dbl worktree row")
		}
		return tt, projects, &opened, wtRow.X + wtRow.W/2, wtRow.Y + wtRow.H/2
	}

	t.Run("coalesced-double-click-then-hover-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Coalesced second click (press+release in same frame) triggers DoubleClicked and Clicked together.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("coalesced double-click failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Stay hovered past the double-click window; the next single click must not be swallowed.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after coalesced double-click while hovered was swallowed")
		}
	})

	t.Run("split-frame-double-click", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press fires DoubleClicked before release.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("split-frame double-click press failed: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Trailing release must be suppressed so fold state stays restored.
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("trailing release of split-frame double-click inverted fold state")
		}
		// Subsequent single click while still hovered works normally.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after split-frame double-click while hovered was swallowed")
		}
	})

	t.Run("canceled-second-press-while-hovered", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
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
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("single click after canceled second press while hovered was swallowed")
		}
	})

	t.Run("drag-out-and-back-before-second-release", func(t *testing.T) {
		tt, projects, opened, wx, wy := newFixture()
		tt.ClickAt(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if projects[0].Worktrees[0].Expanded {
			t.Fatal("first click did not collapse worktree")
		}
		// Second press triggers DoubleClicked and restores Expanded=true.
		tt.PressButton(ui.Point{X: wx, Y: wy}, 0, 2)
		tt.Frame()
		if *opened != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("second press failed to open and restore: opened=%d expanded=%v", *opened, projects[0].Worktrees[0].Expanded)
		}
		// Drag pointer outside the row while still holding primary button, then redraw.
		tt.MoveTo(ui.Point{X: wx, Y: wy + 120})
		tt.Frame()
		// Move back inside the row and release: trailing click must stay suppressed.
		tt.MoveTo(ui.Point{X: wx, Y: wy})
		tt.Frame()
		tt.Release(ui.Point{X: wx, Y: wy})
		tt.Frame()
		if !projects[0].Worktrees[0].Expanded {
			t.Fatal("moving pointer out and back before releasing second press inverted fold state")
		}
		// A later fresh single click while hovered still toggles disclosure.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wx, Y: wy})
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
							Status: sidebar.SessionStatus{Tone: status.SessionRunning},
						},
					},
				},
			},
		},
	}
	showWT := true
	hideWorkers := false
	peekEnabled := false
	peekForce := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() int {
			data.track()
			k := 0
			if showWT {
				k |= 1
			}
			if hideWorkers {
				k |= 2
			}
			return k
		}, func(k int) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:            prop.Str("Nav"),
				ShowWorktrees:    k&1 != 0,
				HideWorkerBadges: k&2 != 0,
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:     func() bool { data.track(); return peekEnabled },
					ForceActive: func() bool { data.track(); return peekForce },
				},
			}).Style(style.Width(320)).Style(style.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 2 active background workers · 1 running sessions"); !ok {
		t.Fatal("initial collapsed worktree label mismatch")
	}

	// HideWorkerBadges invalidates worktree label.
	hideWorkers = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 1 running sessions"); !ok {
		t.Fatal("HideWorkerBadges change did not update worktree label")
	}

	// Expanding worktree hides folded stats unless worktree spotlight is active.
	projects[0].Worktrees[0].Expanded = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells"); !ok {
		t.Fatal("expanding worktree did not update worktree label")
	}
	peekEnabled = true
	peekForce = true
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 active shells · 1 running sessions"); !ok {
		t.Fatal("spotlight activation did not restore folded stats in worktree label")
	}
	peekForce = false
	hideWorkers = false

	// Locale switch invalidates both worktree and session labels.
	data.publish()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 个活跃终端"); !ok {
		t.Fatalf("locale switch did not update worktree label: %v", tt.AccessAll())
	}

	// Flattened mode + QueuePaused + Unread uses localized sessionWithUnread and sessionWithQueuePaused templates in both EN and ZH.
	tt.SetLocale("en")
	showWT = false
	projects[0].Worktrees[0].Sessions[0].Status = sidebar.SessionStatus{
		Tone:        status.SessionIdle,
		Unread:      true,
		QueuePaused: true,
	}
	data.publish()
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
	showWT = true
	peekEnabled = true
	peekForce = true
	projects[0].Worktrees[0].Expanded = true
	data.publish()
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
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/cache · 1 Shells aktiv · 2 Worker aktiv"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached worktree label without locale switch: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Build · 2 Worker aktiv · Bereit · Ungelesen · Pausiert"); !ok {
		t.Fatalf("runtime i18n.Register did not refresh cached session label without locale switch: %v", tt.AccessAll())
	}
}

func TestWorkspaceTreeOLEDSelectionAndWorktreeHierarchy(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w-main", Branch: "main", Node: "west1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-sel", Title: "Selected WWWMMM", ProviderIcon: icons.Terminal(),
							Runtime: status.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: status.SessionIdle},
						},
						{
							ID: "s-rest", Title: "Resting WWWMMM", ProviderIcon: icons.Bot(),
							Runtime: status.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: status.SessionIdle},
						},
					},
				},
				{
					ID: "w-feat", Branch: "feat/hierarchy", Node: "desk", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-feat", Title: "Feature session", ProviderIcon: icons.Sparkles(),
							Runtime: status.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: status.SessionIdle},
						},
					},
				},
			},
		},
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensFor(app.Theme)
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Workspace"),
			SelectedID:    prop.Str("s-sel"),
			ShowWorktrees: true,
		}).Style(style.Width(340)).Style(style.Height(320)).Style(style.Background(app.Theme.Background))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	selRow, okS := tt.AccessByRole(ui.RoleTreeItem, "Selected WWWMMM · Idle, round finished or interrupted")
	restRow, okR := tt.AccessByRole(ui.RoleTreeItem, "Resting WWWMMM · Idle, round finished or interrupted")
	mainWT, okM := tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	featWT, okF := tt.AccessByRole(ui.RoleTreeItem, "feat/hierarchy · desk")
	if !okS || !okR || !okM || !okF {
		t.Fatalf("missing expected rows: sel=%v rest=%v main=%v feat=%v", okS, okR, okM, okF)
	}
	if mainWT.Bounds.H != 30 || featWT.Bounds.H != 30 {
		t.Fatalf("worktree row heights = %.1f/%.1f, want 30", mainWT.Bounds.H, featWT.Bounds.H)
	}
	// Second worktree keeps a subtle top breathing gap above it beyond the 2-DIP session gap.
	if gap := featWT.Bounds.Y - (restRow.Bounds.Y + restRow.Bounds.H); gap < 5 {
		t.Fatalf("inter-worktree breathing gap = %.1f, want >= 5 DIP", gap)
	}

	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	wantSel := color.RGBA{tok.Selection.Surface.R, tok.Selection.Surface.G, tok.Selection.Surface.B, 255}
	// Selected OLED row uses charcoal fill without any stray 2px leading bar.
	if got := img.RGBAAt(int(selRow.Bounds.X+selRow.Bounds.W-60), int(selRow.Bounds.Y+selRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("OLED selected session background = %v, want %v", got, wantSel)
	}
	if got := img.RGBAAt(int(selRow.Bounds.X+23), int(selRow.Bounds.Y+selRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("OLED selected session kept a stray leading bar: got %v, want %v", got, wantSel)
	}
	if got := img.RGBAAt(int(restRow.Bounds.X+restRow.Bounds.W-60), int(restRow.Bounds.Y+restRow.Bounds.H/2)); got != black {
		t.Fatalf("OLED resting unselected session background = %v, want pure black", got)
	}

	// Hovering unselected session gives a quieter charcoal fill strictly below selection fill.
	tt.MoveTo(ui.Point{X: restRow.Bounds.X + restRow.Bounds.W/2, Y: restRow.Bounds.Y + restRow.Bounds.H/2})
	tt.Frame()
	hoverImg := tt.Image()
	restHover := hoverImg.RGBAAt(int(restRow.Bounds.X+restRow.Bounds.W-60), int(restRow.Bounds.Y+restRow.Bounds.H/2))
	if restHover == black || restHover.R >= wantSel.R {
		t.Fatalf("OLED unselected hover fill = %v must sit strictly between black and selection %v", restHover, wantSel)
	}

	// Collapsing the worktree containing the selected session renders a restrained half-step charcoal wash.
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	projects[0].Worktrees[0].Expanded = false
	data.publish()
	tt.Frame()
	collImg := tt.Image()
	collMain, okCM := tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	collFeat, okCF := tt.AccessByRole(ui.RoleTreeItem, "feat/hierarchy · desk")
	if !okCM || !okCF {
		t.Fatalf("missing collapsed worktrees: main=%v feat=%v", okCM, okCF)
	}
	mainBg := collImg.RGBAAt(int(collMain.Bounds.X+collMain.Bounds.W-60), int(collMain.Bounds.Y+collMain.Bounds.H/2))
	featBg := collImg.RGBAAt(int(collFeat.Bounds.X+collFeat.Bounds.W-60), int(collFeat.Bounds.Y+collFeat.Bounds.H/2))
	if featBg != black || mainBg == black || mainBg.R >= wantSel.R {
		t.Fatalf("OLED collapsed ancestor wash = %v (unselected %v), want strictly between black and %v", mainBg, featBg, wantSel)
	}
}

func TestWorkspaceTreeWorktreeNodeSlotAndToggle(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-multi", Label: "multi-host", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w1", Branch: "main", Node: "west1", Primary: true, ActiveShells: 1},
				{ID: "w2", Branch: "feat/nav", Node: "desk"},
				{ID: "w3", Branch: "feat/long-host", Node: "cluster-node-09"},
				{ID: "w4", Branch: "chore/no-node", Node: "", ActiveShells: 1},
			},
		},
		{
			ID: "p-single", Label: "single-host", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w5", Branch: "solo-main", Primary: true, ActiveShells: 1},
			},
		},
	}

	hideNodes := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() bool { data.track(); return hideNodes }, func(hn bool) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:             prop.Str("Workspace"),
				ShowWorktrees:     true,
				HideWorktreeNodes: hn,
			}).Style(style.Width(340)).Style(style.Height(340))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 360), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	b1, ok1 := tt.Find("main")
	b2, ok2 := tt.Find("feat/nav")
	b3, ok3 := tt.Find("feat/long-host")
	b4, ok4 := tt.Find("chore/no-node")
	bSolo, okSolo := tt.Find("solo-main")
	if !ok1 || !ok2 || !ok3 || !ok4 || !okSolo {
		t.Fatalf("missing worktree branches: %v %v %v %v %v", ok1, ok2, ok3, ok4, okSolo)
	}
	// All sibling branches in a project with node labels align on one straight vertical column,
	// regardless of whether each node is 4 chars, 5 chars, overflowing, or empty.
	for name, b := range map[string]ui.Rect{"feat/nav": b2, "feat/long-host": b3, "chore/no-node": b4} {
		if diff := b.X - b1.X; diff < -0.5 || diff > 0.5 {
			t.Fatalf("branch %s X=%.1f misaligned with main X=%.1f", name, b.X, b1.X)
		}
	}
	// A project whose worktrees supply no Node reserves zero slot width.
	if b1.X-bSolo.X < 40 {
		t.Fatalf("single-host branch X=%.1f should sit left of multi-host branch X=%.1f", bSolo.X, b1.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · desk"); !ok {
		t.Fatal("worktree accessible label missing visible node short-name")
	}

	// Enabling HideWorktreeNodes hides all node slots and aligns multi-host branches with single-host.
	hideNodes = true
	data.publish()
	tt.Frame()
	b1Hidden, ok1H := tt.Find("main")
	bSoloHidden, okSH := tt.Find("solo-main")
	if !ok1H || !okSH {
		t.Fatal("missing branches after HideWorktreeNodes")
	}
	if diff := b1Hidden.X - bSoloHidden.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("HideWorktreeNodes did not collapse slot: main X=%.1f solo X=%.1f", b1Hidden.X, bSoloHidden.X)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav"); !ok {
		t.Fatal("HideWorktreeNodes did not omit node short-name from accessible label")
	}
}

func TestWorkspaceTreeViewportWindowingLargeList(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 0, 160)
	for i := range 160 {
		tone := status.SessionIdle
		if i%5 == 0 {
			tone = status.SessionRunning
		}
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:           fmt.Sprintf("sess-%03d", i),
			Title:        fmt.Sprintf("Session %03d", i),
			ProviderIcon: icons.Terminal(),
			Runtime:      status.RuntimeAgent,
			Status:       sidebar.SessionStatus{Tone: tone},
		})
	}
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-big", Label: "large-repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "wt-1", Branch: "main", Node: "west1", Primary: true, Expanded: true, Sessions: sessions[:80]},
				{ID: "wt-2", Branch: "feat/scale", Node: "desk", Expanded: true, Sessions: sessions[80:]},
			},
		},
	}

	scroll := ui.NewScrollState()
	var ws sidebar.WorkspaceState
	selectedID := "sess-000"
	var jumpedID string

	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("LargeWorkspace"),
			SelectedID:      func() string { data.track(); return selectedID },
			ShowWorktrees:   true,
			Scroll:          scroll,
			Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True, Modifier: ui.Alt},
			OnSelectSession: func(_, _, id string) { defer data.refresh(); jumpedID = id; selectedID = id },
		}).Style(style.Width(340)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	mounted := 0
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTreeItem {
			mounted++
		}
	}
	if mounted == 0 || mounted >= 45 {
		t.Fatalf("windowed 160-session tree mounted %d RoleTreeItems, want 1..44", mounted)
	}
	if !tt.HasText("Session 000") || tt.HasText("Session 140") {
		t.Fatalf("initial viewport window wrong: has0=%v has140=%v", tt.HasText("Session 000"), tt.HasText("Session 140"))
	}

	// Scrolling down mounts middle sessions and unmounts top sessions.
	scroll.ScrollTo(0, 2600)
	data.publish()
	tt.Frame()
	if tt.HasText("Session 000") || !tt.HasText("Session 075") {
		t.Fatalf("scrolled viewport window wrong at Y=%.0f: has0=%v has75=%v", scroll.Y(), tt.HasText("Session 000"), tt.HasText("Session 075"))
	}

	// RevealID brings a deep offscreen session strictly inside the scroll viewport
	// on both the request frame and the following frame, and does not yank back
	// when the user manually scrolls away under the same RevealSeq.
	assertRowInViewport := func(t *testing.T, tt *ui.Tester, label, stage string) {
		t.Helper()
		treeNode, okTree := tt.AccessByRole(ui.RoleTree, "LargeWorkspace")
		row, okRow := tt.AccessByRole(ui.RoleTreeItem, label)
		if !okTree || !okRow {
			t.Fatalf("%s: missing tree (%v) or row %q (%v)", stage, okTree, label, okRow)
		}
		if row.Bounds.H <= 0 || row.Bounds.Y < treeNode.Bounds.Y-1 || row.Bounds.Y+row.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
			t.Fatalf("%s: row %q bounds %v outside viewport %v", stage, label, row.Bounds, treeNode.Bounds)
		}
	}
	wantLabel145 := "Session 145 · Running"
	ws.Reveal("sess-145")
	tt.Frame()
	assertRowInViewport(t, tt, wantLabel145, "external-scroll reveal request frame")
	tt.Frame()
	assertRowInViewport(t, tt, wantLabel145, "external-scroll reveal settled frame")

	// Manual scroll away with unchanged RevealSeq must stay where the user scrolled.
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if scroll.Y() > 1 {
		t.Fatalf("unchanged RevealSeq snapped scroll back to Y=%.1f, want 0", scroll.Y())
	}
	if !tt.HasText("Session 000") {
		t.Fatal("manual scroll back to top did not remount Session 000")
	}

	// Scroll back down to verify Alt+1 resolves the first session while offscreen.
	scroll.ScrollTo(0, 2600)
	tt.Frame()
	tt.Key(ui.Alt, ui.Key1)
	tt.Frame()
	if jumpedID != "sess-000" {
		t.Fatalf("Alt+1 while scrolled in windowed tree selected %q, want sess-000", jumpedID)
	}

	// Internal Scroll (Scroll: nil) and initial-frame Reveal across both compact
	// and tall viewports must land the target strictly inside the visible viewport.
	for _, viewH := range []float32{320, 1500} {
		t.Run(fmt.Sprintf("internal-scroll-h%.0f", viewH), func(t *testing.T) {
			var ws2 sidebar.WorkspaceState
			ws2.Reveal("sess-150")
			tt2 := testkit.New(t, func() {
				sidebar.WorkspaceTree(&ws2, projects, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("LargeWorkspace"),
					ShowWorktrees: true,
				}).Style(style.Width(340)).Style(style.Height(viewH))
			}, testkit.WithoutTheme(), testkit.WithSize(360, float32(int(viewH)+20)), testkit.WithReduceMotion(true)).Tester
			tt2.SetLocale("en")
			wantLabel150 := "Session 150 · Running"
			tt2.Frame()
			assertRowInViewport(t, tt2, wantLabel150, "internal-scroll initial reveal frame")
			tt2.Frame()
			assertRowInViewport(t, tt2, wantLabel150, "internal-scroll next frame")
		})
	}
}

func makeScaleWorkspace(count int) []sidebar.WorkspaceProject {
	sessions := make([]sidebar.WorkspaceSession, count)
	for i := range count {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("s%d", i),
			Title:  fmt.Sprintf("Session %d", i),
			Status: sidebar.SessionStatus{Tone: status.SessionIdle},
		}
	}
	return []sidebar.WorkspaceProject{
		{
			ID: "p0", Label: "Project", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w0", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
			},
		},
	}
}

func TestWorkspaceTreeVirtualKeyboardAndAccessibility(t *testing.T) {
	projects := makeScaleWorkspace(160)
	// Disable & exit 10 consecutive sessions (> 6 overscan rows) to ensure
	// Up/Down skip arbitrary runs of non-navigable items across the full tree.
	for i := 3; i < 8; i++ {
		projects[0].Worktrees[0].Sessions[i].Disabled = true
	}
	for i := 8; i < 13; i++ {
		projects[0].Worktrees[0].Sessions[i].Exiting = true
	}
	const wantSetSize = 162 - 10 // 1 project + 1 worktree + 150 navigable sessions

	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("NavTree"),
			ShowWorktrees: true,
			Scroll:        scroll,
		}).Style(style.Width(340)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	requireFocused := func(wantLabel string, wantPos int) ui.AccessInfo {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTreeItem, wantLabel)
		if !ok {
			var focusedLabel string
			for _, it := range tt.AccessAll() {
				if it.Focused {
					focusedLabel = fmt.Sprintf("%q(pos=%d/%d)", it.Name, it.PosInSet, it.SetSize)
				}
			}
			t.Fatalf("missing RoleTreeItem %q (currently focused=%s, scroll.Y()=%.1f)", wantLabel, focusedLabel, scroll.Y())
		}
		if !item.Focused {
			t.Fatalf("expected %q to be focused", wantLabel)
		}
		if wantPos > 0 && (item.PosInSet != wantPos || item.SetSize != wantSetSize) {
			t.Fatalf("%q PosInSet/SetSize = %d/%d, want %d/%d", wantLabel, item.PosInSet, item.SetSize, wantPos, wantSetSize)
		}
		return item
	}

	tt.Key(0, ui.KeyTab)
	requireFocused("Project", 1)

	// Right on open project moves to its first child worktree.
	tt.Key(0, ui.KeyRight)
	requireFocused("main", 2)

	// Right on open worktree moves to its first navigable session.
	tt.Key(0, ui.KeyRight)
	requireFocused("Session 0 · Idle, round finished or interrupted", 3)

	// Left on session moves back to parent worktree.
	tt.Key(0, ui.KeyLeft)
	requireFocused("main", 2)

	// Left on open worktree collapses it while keeping focus on worktree.
	tt.Key(0, ui.KeyLeft)
	if projects[0].Worktrees[0].Expanded {
		t.Fatal("Left did not collapse open worktree")
	}
	requireFocused("main", 0)

	// Right re-expands collapsed worktree and second Right enters Session 0.
	tt.Key(0, ui.KeyRight)
	if !projects[0].Worktrees[0].Expanded {
		t.Fatal("Right did not expand collapsed worktree")
	}
	requireFocused("main", 2)
	tt.Key(0, ui.KeyRight)
	requireFocused("Session 0 · Idle, round finished or interrupted", 3)

	// Down skips past the 10 consecutive disabled/exiting sessions (s3..s12) to s13.
	tt.Key(0, ui.KeyDown) // s1
	tt.Key(0, ui.KeyDown) // s2
	tt.Key(0, ui.KeyDown) // skips s3..s12 -> s13
	requireFocused("Session 13 · Idle, round finished or interrupted", 6)

	// Up skips back across s3..s12 to s2.
	tt.Key(0, ui.KeyUp)
	requireFocused("Session 2 · Idle, round finished or interrupted", 5)

	// End jumps to the true last navigable item (Session 159) and brings it into view.
	tt.Key(0, ui.KeyEnd)
	endItem := requireFocused("Session 159 · Idle, round finished or interrupted", wantSetSize)
	treeNode, _ := tt.AccessByRole(ui.RoleTree, "NavTree")
	if endItem.Bounds.Y < treeNode.Bounds.Y-1 || endItem.Bounds.Y+endItem.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
		t.Fatalf("End target bounds %v outside viewport %v", endItem.Bounds, treeNode.Bounds)
	}

	// Home jumps back to the first navigable item (Project) and brings it into view.
	tt.Key(0, ui.KeyHome)
	homeItem := requireFocused("Project", 1)
	if homeItem.Bounds.Y < treeNode.Bounds.Y-1 || homeItem.Bounds.Y+homeItem.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
		t.Fatalf("Home target bounds %v outside viewport %v", homeItem.Bounds, treeNode.Bounds)
	}

	// RTL reverses Left/Right: Left enters child/opens, Right goes to parent/closes.
	t.Run("RTL", func(t *testing.T) {
		rtlProjects := makeScaleWorkspace(80)
		ttRTL := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, rtlProjects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("NavTreeRTL"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		ttRTL.SetLocale("en")
		ttRTL.SetDirection(ui.RightToLeft)
		ttRTL.Frame()

		ttRTL.Key(0, ui.KeyTab)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "Project"); !ok || !it.Focused {
			t.Fatal("RTL Tab did not focus Project")
		}
		ttRTL.Key(0, ui.KeyLeft)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("RTL Left did not move from open Project to child main")
		}
		ttRTL.Key(0, ui.KeyLeft)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "Session 0 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("RTL Left did not move from open main to child Session 0")
		}
		ttRTL.Key(0, ui.KeyRight)
		if it, ok := ttRTL.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("RTL Right did not move from Session 0 to parent main")
		}
		ttRTL.Key(0, ui.KeyRight)
		if rtlProjects[0].Worktrees[0].Expanded {
			t.Fatal("RTL Right did not collapse open worktree main")
		}
	})
}

func TestWorkspaceTreeFocusRetentionAndFallback(t *testing.T) {
	t.Run("scroll-out-retains-focus-and-navigates", func(t *testing.T) {
		projects := makeScaleWorkspace(160)
		scroll := ui.NewScrollState()
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("ScrollFocusTree"),
				ShowWorktrees: true,
				Scroll:        scroll,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		for range 15 { // Project -> main -> Session 0..13
			tt.Key(0, ui.KeyDown)
		}
		want13 := "Session 13 · Idle, round finished or interrupted"
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want13); !ok || !it.Focused {
			t.Fatal("expected Session 13 focused before scroll")
		}
		scroll.ScrollTo(0, 2700)
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want13); !ok || !it.Focused {
			t.Fatal("scrolling focused Session 13 out of viewport dropped focus")
		}
		tt.Key(0, ui.KeyDown)
		want14 := "Session 14 · Idle, round finished or interrupted"
		it14, ok := tt.AccessByRole(ui.RoleTreeItem, want14)
		if !ok || !it14.Focused {
			var focusedLabel string
			for _, it := range tt.AccessAll() {
				if it.Focused {
					focusedLabel = fmt.Sprintf("%q(pos=%d/%d)", it.Name, it.PosInSet, it.SetSize)
				}
			}
			t.Fatalf("Down after scrolling away did not move focus to Session 14 (found=%v, focused=%s, scroll.Y()=%.1f)", ok, focusedLabel, scroll.Y())
		}
		treeNode, _ := tt.AccessByRole(ui.RoleTree, "ScrollFocusTree")
		if it14.Bounds.Y < treeNode.Bounds.Y-1 || it14.Bounds.Y+it14.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
			t.Fatalf("Session 14 bounds %v were not scrolled back into viewport %v", it14.Bounds, treeNode.Bounds)
		}
	})

	t.Run("threshold-both-directions-and-no-focus-steal", func(t *testing.T) {
		// 45 sessions + 1 project + 1 worktree = 47 rows (non-virtual).
		projects := makeScaleWorkspace(45)
		scroll := ui.NewScrollState()
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				ui.Button("Outside")
				sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
					data.track()
					return projects
				}, sidebar.WorkspaceTreeOptions{
					Label:         prop.Str("ThresholdTree"),
					ShowWorktrees: true,
					Scroll:        scroll,
				}).Style(style.Width(340)).Style(style.Height(320))
			})
		}, testkit.WithoutTheme(), testkit.WithSize(360, 380), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		// Tab to Outside, then Tab into Tree -> Down -> Down to Session 0.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyDown)
		want0 := "Session 0 · Idle, round finished or interrupted"
		want1 := "Session 1 · Idle, round finished or interrupted"
		want2 := "Session 2 · Idle, round finished or interrupted"
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want0); !ok || !it.Focused {
			t.Fatal("Session 0 not focused at 47 rows")
		}

		// Grow across 48-row threshold (47 -> 49 rows, non-virtual -> virtual).
		projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions,
			sidebar.WorkspaceSession{ID: "s45", Title: "Session 45"},
			sidebar.WorkspaceSession{ID: "s46", Title: "Session 46"},
		)
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want0); !ok || !it.Focused {
			t.Fatal("focus lost crossing threshold 47 -> 49")
		}
		tt.Key(0, ui.KeyDown)
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want1); !ok || !it.Focused {
			t.Fatal("Down failed after crossing threshold 47 -> 49")
		}

		// Shrink back across 48-row threshold (49 -> 47 rows, virtual -> non-virtual).
		projects[0].Worktrees[0].Sessions = projects[0].Worktrees[0].Sessions[:45]
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want1); !ok || !it.Focused {
			t.Fatal("focus lost crossing threshold 49 -> 47")
		}
		tt.Key(0, ui.KeyDown)
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, want2); !ok || !it.Focused {
			t.Fatal("Down failed after crossing threshold 49 -> 47")
		}

		// Move focus outside the tree; threshold changes, scrolling, and deletion
		// must NEVER steal focus away from the external control.
		tt.Click("Outside")
		if !tt.Focused("Outside") {
			t.Fatal("Outside button did not take focus")
		}
		projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions,
			sidebar.WorkspaceSession{ID: "s45", Title: "Session 45"},
			sidebar.WorkspaceSession{ID: "s46", Title: "Session 46"},
		)
		scroll.ScrollTo(0, 800)
		data.publish()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("virtual switch / scroll stole focus from Outside button")
		}
		projects[0].Worktrees[0].Sessions = projects[0].Worktrees[0].Sessions[3:] // deletes s0..s2
		data.publish()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("deleting previously focused row stole focus from Outside button")
		}
	})

	t.Run("deterministic-fallback-delete-disable-exit-collapse", func(t *testing.T) {
		projects := makeScaleWorkspace(60)
		var data hostChanges
		tt := testkit.New(t, func() {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("FallbackTree"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		for range 7 { // Project -> main -> s0..s5
			tt.Key(0, ui.KeyDown)
		}
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 5 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("Session 5 not focused")
		}
		// Delete Session 5 -> falls back to Session 6.
		ss := projects[0].Worktrees[0].Sessions
		projects[0].Worktrees[0].Sessions = append(ss[:5], ss[6:]...)
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 6 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("deleting Session 5 did not fall back focus to Session 6")
		}
		// Disable Session 6 -> falls back to Session 7.
		projects[0].Worktrees[0].Sessions[5].Disabled = true
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 7 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("disabling Session 6 did not fall back focus to Session 7")
		}
		// Mark Session 7 Exiting -> falls back to Session 8.
		projects[0].Worktrees[0].Sessions[6].Exiting = true
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "Session 8 · Idle, round finished or interrupted"); !ok || !it.Focused {
			t.Fatal("marking Session 7 Exiting did not fall back focus to Session 8")
		}
		// Collapse enclosing worktree -> falls back to worktree row.
		projects[0].Worktrees[0].Expanded = false
		data.publish()
		tt.Frame()
		if it, ok := tt.AccessByRole(ui.RoleTreeItem, "main"); !ok || !it.Focused {
			t.Fatal("collapsing worktree did not fall back focus to main")
		}
	})
}

func TestWorkspaceTreeFlattenedDisabledWorktree(t *testing.T) {
	for _, total := range []int{10, 60} {
		for _, showWT := range []bool{false, true} {
			t.Run(fmt.Sprintf("n=%d/showWT=%v", total, showWT), func(t *testing.T) {
				disabledSess := []sidebar.WorkspaceSession{
					{ID: "s-dis", Title: "DisabledWT Session", Status: sidebar.SessionStatus{Tone: status.SessionIdle}},
				}
				enabledSess := make([]sidebar.WorkspaceSession, total)
				for i := range total {
					enabledSess[i] = sidebar.WorkspaceSession{
						ID:     fmt.Sprintf("s-ok-%d", i),
						Title:  fmt.Sprintf("Enabled Session %d", i),
						Status: sidebar.SessionStatus{Tone: status.SessionIdle},
					}
				}
				projects := []sidebar.WorkspaceProject{
					{
						ID: "p0", Label: "Repo", Expanded: true,
						Worktrees: []sidebar.WorkspaceWorktree{
							{ID: "w-dis", Branch: "frozen", Primary: true, Expanded: true, Disabled: true, Sessions: disabledSess},
							{ID: "w-ok", Branch: "active", Expanded: true, Sessions: enabledSess},
						},
					},
				}
				var selected string
				var data hostChanges
				tt := testkit.New(t, func() {
					sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
						data.track()
						return projects
					}, sidebar.WorkspaceTreeOptions{
						Label:           prop.Str("FlatDisabledTree"),
						ShowWorktrees:   showWT,
						Jump:            sidebar.WorkspaceJumpOptions{Enabled: prop.True, Modifier: ui.Alt},
						OnSelectSession: func(_, _, id string) { defer data.refresh(); selected = id },
					}).Style(style.Width(340)).Style(style.Height(320))
				}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
				tt.SetLocale("en")
				tt.Frame()

				// Clicking session inside disabled worktree must not trigger selection.
				if rect, ok := tt.Find("DisabledWT Session"); ok {
					tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
				}
				if selected != "" {
					t.Fatalf("clicked session under disabled worktree selected %q, want empty", selected)
				}

				// Alt+1 must skip the disabled worktree's sessions and select s-ok-0.
				tt.Key(ui.Alt, ui.Key1)
				tt.Frame()
				if selected != "s-ok-0" {
					t.Fatalf("Alt+1 selected %q, want s-ok-0", selected)
				}
			})
		}
	}
}

func TestWorkspaceTreeScaleAllocationAndIdle(t *testing.T) {
	measure := func(count int) (totalAlloc uint64, idleBuilds int) {
		projects := makeScaleWorkspace(count)
		// Mark every session past index 10 as Running to verify offscreen
		// running sessions do not wake idle rebuilds in virtual mode.
		for i := 10; i < count; i++ {
			projects[0].Worktrees[0].Sessions[i].Status.Tone = status.SessionRunning
		}
		var builds int
		tt := testkit.New(t, func() {
			builds++
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("ScaleTree"),
				ShowWorktrees: true,
			}).Style(style.Width(340)).Style(style.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(360, 340)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Idle 2s check: offscreen Running sessions must cause 0 rebuilds.
		beforeIdle := builds
		tt.Advance(2 * time.Second)
		idleBuilds = builds - beforeIdle

		// Force 100 warm frames and measure TotalAlloc delta.
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		for range 100 {
			tt.Frame()
		}
		runtime.ReadMemStats(&m1)
		return m1.TotalAlloc - m0.TotalAlloc, idleBuilds
	}

	smallAlloc, smallIdle := measure(160)
	largeAlloc, largeIdle := measure(16000)
	t.Logf("100 frames TotalAlloc: 160 sessions=%d B, 16000 sessions=%d B (ratio=%.2fx)", smallAlloc, largeAlloc, float64(largeAlloc)/float64(max(smallAlloc, 1)))
	if smallIdle != 0 || largeIdle != 0 {
		t.Fatalf("offscreen running sessions caused idle rebuilds: small=%d large=%d", smallIdle, largeIdle)
	}
	if largeAlloc > smallAlloc*3 {
		t.Fatalf("16000-session allocation %d B exceeds 3x 160-session baseline %d B (O(N) allocation regression)", largeAlloc, smallAlloc)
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
			Status:        sidebar.SessionStatus{Tone: status.SessionIdle, Unread: i%4 == 0, QueuePaused: i%5 == 0},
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
	tt := testkit.New(b, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Nav"),
			ShowWorktrees: true,
		}).Style(style.Width(320)).Style(style.Height(420))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestWorkspaceTreePeekPreservesNonGitPendingAndSafeKeys(t *testing.T) {
	dirtyID := "bad\x00id\n{1}"
	projects := []sidebar.WorkspaceProject{
		{
			ID: "editor", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-feat", Branch: "feat/very-long-worktree-branch-name", Node: "desk", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "editor", Title: "Git running child", Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: status.SessionRunning},
						},
					},
				},
			},
		},
		{
			ID: dirtyID, Label: "Local notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: dirtyID, Title: "Pending non-Git review", Runtime: status.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: status.SessionWaiting},
				},
				{
					ID: "non-git-idle", Title: "Idle non-Git memo", Runtime: status.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: status.SessionIdle},
				},
			},
		},
	}

	peekActive := false
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Workspace"),
			ShowWorktrees: true,
			WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
				Enabled:     prop.True,
				ForceActive: func() bool { data.track(); return peekActive },
			},
		}).Style(style.Width(340)).Style(style.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 380), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// Verify 4-char server/host chip stays strictly before the worktree branch name.
	nodeRect, okNode := tt.Find("desk")
	branchRect, okBranch := tt.Find("feat/very-long-worktree-branch-name")
	if !okNode || !okBranch || nodeRect.X >= branchRect.X {
		t.Fatalf("host chip must precede branch name: node=%+v branch=%+v", nodeRect, branchRect)
	}

	// Capture row pixel slices at rest for Git child, non-Git pending, and non-Git idle.
	captureRow := func(label string) []byte {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing row text %q", label)
		}
		img := tt.Image()
		var out []byte
		x0, y0 := int(r.X), int(r.Y)
		x1, y1 := int(r.X+r.W), int(r.Y+r.H)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				out = append(out, px.R, px.G, px.B, px.A)
			}
		}
		return out
	}

	gitRest := captureRow("Git running child")
	nonGitPendingRest := captureRow("Pending non-Git review")
	nonGitIdleRest := captureRow("Idle non-Git memo")

	peekActive = true
	data.publish()
	tt.Frame()

	gitPeek := captureRow("Git running child")
	nonGitPendingPeek := captureRow("Pending non-Git review")
	nonGitIdlePeek := captureRow("Idle non-Git memo")

	if string(gitPeek) == string(gitRest) {
		t.Fatal("Git child session was not dimmed during WorktreePeek")
	}
	if string(nonGitIdlePeek) == string(nonGitIdleRest) {
		t.Fatal("Idle non-Git session was not dimmed during WorktreePeek")
	}
	if string(nonGitPendingPeek) != string(nonGitPendingRest) {
		t.Fatal("Pending non-Git attention session was dimmed/suppressed during WorktreePeek")
	}
}
