package sidebar_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
						{ID: "s-main", Title: "Main audit", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/nav", Primary: false, Expanded: false, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-agent", Title: "Routing pass", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, ActiveWorkers: 3, Status: sidebar.SessionStatus{Tone: session.Running, QueuePaused: true}},
						{ID: "s-cli", Title: "CLI diag", ProviderIcon: icons.Bot(), Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Hibernated}},
					},
				},
			},
		},
		{
			ID: "proj-chat", Label: "General Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-note", Title: "Quick memo", ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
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
	collapsedLabel := "feat/nav · 1 active shell · 3 active subagents · 1 running session"
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, collapsedLabel); !ok {
		t.Fatalf("missing collapsed worktree item with conservation label %q", collapsedLabel)
	}
	shellBox, okS := tt.Find("1 active shell")
	workerBox, okW := tt.Find("3 active subagents")
	runBox, okR := tt.Find("1 running session")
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
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · 1 active shell"); !ok {
		t.Fatal("expanded worktree did not drop running/worker summary while keeping active shells")
	}
	if _, ok := tt.Find("1 running session"); ok {
		t.Fatal("expanded worktree duplicated running count badge")
	}
	if _, ok := tt.Find("1 active shell"); !ok {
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
			{ID: "s-atomic", Title: "Atomic session", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
		},
	})
	data.publish()
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s-atomic"})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("feat/atomic") || !tt.HasText("Atomic session") {
		t.Fatal("atomic worktree + session did not render")
	}

	// 2. Batch concurrent creation (new worktree with 2 sessions + 1 in main).
	projects[0].Worktrees = append(projects[0].Worktrees, sidebar.WorkspaceWorktree{
		ID: "wt-batch", Branch: "feat/batch", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-b1", Title: "Batch worker 1", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
			{ID: "s-b2", Title: "Batch worker 2", ProviderIcon: icons.Bot(), Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Hibernated}},
		},
	})
	projects[0].Worktrees[0].Sessions = append(projects[0].Worktrees[0].Sessions, sidebar.WorkspaceSession{
		ID: "s-b3", Title: "Main batch", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle},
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
	if _, okW := tt.Find("3 active subagents"); !okW {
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
	if _, okW := tt.Find("3 active subagents"); okW {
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
	workerRestBox, okWR := tt.Find("3 active subagents")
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
	workerJumpBox, okWJ := tt.Find("3 active subagents")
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
	if _, okR := tt.Find("1 running session"); !okR {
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
							ID: "s-run", Title: "Active run", Runtime: session.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: session.Running, Unread: true},
						},
						{
							ID: "s-hib", Title: "Hibernated", Runtime: session.RuntimeCLI,
							Status: sidebar.SessionStatus{Tone: session.Hibernated},
						},
					},
				},
			},
		},
	}
	sem := session.DotFull
	sat := session.DotStandard
	var hibText, agentsText string
	var data hostChanges
	tt := testkit.New(t, func() {
		hibText = session.StatusText(session.Hibernated)
		agentsText = session.StatusText(session.Agents)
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
				HideWorkerBadges:    true,
				StatusDotSemantics:  session.DotSemantics(k[0]),
				StatusDotSaturation: session.DotSaturation(k[1]),
			}).Style(style.Width(320)).Style(style.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	basePix := append([]byte(nil), tt.Image().Pix...)

	sat = session.DotSoft
	data.publish()
	tt.Frame()
	softPix := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(softPix, basePix) {
		t.Fatal("StatusDotSaturation=SessionDotSoft produced no visual change")
	}

	sat = session.DotMonochrome
	data.publish()
	tt.Frame()
	monoPix := append([]byte(nil), tt.Image().Pix...)
	if string(monoPix) == string(softPix) {
		t.Fatal("StatusDotSaturation=SessionDotMonochrome produced no visual change")
	}

	title, ok := tt.Find("Hibernated")
	if !ok {
		t.Fatal("missing resting title")
	}
	sem = session.DotMinimal
	data.publish()
	tt.Frame()
	if after, found := tt.Find("Hibernated"); !found || after != title || bytes.Equal(tt.Image().Pix, monoPix) {
		t.Fatalf("minimal mode must change the marks without moving the title: %v -> %v", title, after)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Hibernated · "+hibText); !ok {
		t.Fatalf("minimal display lost the hibernation label %q", hibText)
	}
	row := &projects[0].Worktrees[0].Sessions[0]
	row.Status = sidebar.SessionStatus{Tone: session.Unread}
	data.publish()
	tt.Frame()
	found := false
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTreeItem && strings.HasPrefix(item.Name, "Active run") {
			found = strings.Contains(item.Name, agentsText) && strings.Contains(item.Name, "Unread replies")
		}
	}
	if !found {
		t.Fatal("minimal row must retain both active workers and unread replies")
	}
	active := bytes.Clone(tt.Image().Pix)
	row.Status = sidebar.SessionStatus{Tone: session.Agents, Unread: true}
	data.publish()
	tt.Frame()
	if !bytes.Equal(active, tt.Image().Pix) {
		t.Fatal("idle with active workers lost its running mark or unread cue")
	}
	row.Status.Unread = false
	data.publish()
	tt.Frame()
	if bytes.Equal(active, tt.Image().Pix) {
		t.Fatal("monochrome row without a provider icon lost its unread cue")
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
							ID: "s-off", Title: "Released paused", Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Offline, QueuePaused: true},
						},
						{
							ID: "s-err", Title: "Failed build", Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Error},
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
		tone := session.Idle
		if i >= 35 {
			tone = session.Running // strictly below the 220px scroll viewport
		}
		sessions = append(sessions, sidebar.WorkspaceSession{
			ID:      fmt.Sprintf("s-%02d", i),
			Title:   fmt.Sprintf("Session %02d", i),
			Runtime: session.RuntimeAgent,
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
	var undo undobutton.State
	commits := 0
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, []sidebar.WorkspaceProject{{
			ID: "project", Label: "Project", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{{ID: "s-main", Title: "Main"}, {ID: "s-next", Title: "Next"}},
		}}, sidebar.WorkspaceTreeOptions{
			ShowWorktrees: true, Jump: sidebar.WorkspaceJumpOptions{Enabled: prop.True},
			OnSelectSession: func(string, string, string) {},
			OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
				if sess.ID != "s-main" {
					return false
				}
				undobutton.Button(&undo, "Archive", undobutton.Options{
					Style: button.Style{Size: button.Small, IconOnly: true}, Icon: icons.Archive,
					UndoLabel: prop.Str("Undo archive"), OnCommit: func(uint64) { commits++ },
				})
				return false
			},
			SessionTailActive: func(_, _, id string) bool { return id == "s-main" && undo.Phase() != undobutton.Idle },
		}).Style(style.Width(340), style.Height(420))
	}, testkit.WithSize(360, 440), testkit.WithReduceMotion(true)).Tester
	if err := tt.Click("Archive"); err != nil || undo.Phase() != undobutton.Pending {
		t.Fatalf("start archive: %v, phase %v", err, undo.Phase())
	}
	tt.HoldModifiers(ui.Alt)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasExactText("2") || tt.HasExactText("1") {
		t.Fatalf("expected jump hints only on sessions without a pending action: %v", tt.Texts())
	}
	if err := tt.Click("Undo archive"); err != nil || undo.Phase() != undobutton.Idle {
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

func TestWorkspaceJumpSpotlightWorktreeTextContrast(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "studio-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Node: "local", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-main", Title: "Active session", Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/nav", Node: "node-b", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-feat", Title: "Secondary session", Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
			},
		},
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				var wsState sidebar.WorkspaceState
				h := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(320), style.Height(360), style.Background(tok.Surface.Canvas)).Children(func() {
						sidebar.WorkspaceTree(&wsState, projects, sidebar.WorkspaceTreeOptions{
							SelectedID:    prop.Str("s-main"),
							ShowWorktrees: true,
							Jump:          sidebar.WorkspaceJumpOptions{Enabled: prop.True, ForceActive: prop.True},
						}).Style(style.Width(320), style.Height(360))
					})
				}, testkit.WithoutTheme(), testkit.WithSize(340, 380), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()
				h.Frame()

				bg := testkit.ColorFromStyle(tok.Surface.Canvas)
				h.AssertTextContrast("node-b", bg, theme.ContrastNormalText)
				h.AssertTextContrast("feat/nav", bg, theme.ContrastNormalText)
			})
		}
	}
}
