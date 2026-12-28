package sidebar_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func cloneRectPixels(img *image.RGBA, r ui.Rect) []byte {
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func maxChannelDiff(a, b []byte) int {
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

func TestWorkspaceTreeScopedRevealAcrossProjects(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{ID: "first", Label: "First", Expanded: true, Worktrees: []sidebar.WorkspaceWorktree{{ID: "main", Branch: "one"}}},
		{ID: "middle", Label: "Middle", Expanded: true},
		{ID: "last", Label: "Last", Worktrees: []sidebar.WorkspaceWorktree{{ID: "main", Branch: "two"}}},
	}
	for i := range 90 {
		name := fmt.Sprintf("session-%d", i)
		projects[1].Sessions = append(projects[1].Sessions, sidebar.WorkspaceSession{ID: name, Title: name})
	}
	var ws sidebar.WorkspaceState
	current := ui.NewSignal("last")
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(&ws, projects, sidebar.WorkspaceTreeOptions{
			Label: prop.Str("Projects"), ShowWorktrees: true,
			SelectedID: prop.Str("main"), SelectedProjectID: current.Get,
		}).Style(s.Width(320), s.Height(260))
	}, testkit.WithSize(340, 280)).Tester
	tt.Frame()
	check := func(name string, selected bool) {
		t.Helper()
		tt.Frame()
		tree, hasTree := tt.AccessByRole(ui.RoleTree, "Projects")
		row, ok := tt.AccessByRole(ui.RoleTreeItem, name)
		if !hasTree || !ok || row.Selected != selected || row.Bounds.Y < tree.Bounds.Y-1 ||
			row.Bounds.Y+row.Bounds.H > tree.Bounds.Y+tree.Bounds.H+1 {
			t.Fatalf("row %q visible=%t selected=%t in %v at %v", name, ok, row.Selected, tree.Bounds, row.Bounds)
		}
	}
	check("one", false)
	ws.Reveal(sidebar.WorkspaceTarget{ProjectID: "last", WorktreeID: "main"})
	check("two", true)
	ws.Reveal(sidebar.WorkspaceTarget{ProjectID: "missing", WorktreeID: "main"})
	check("two", true)
	ws.Reveal(sidebar.WorkspaceTarget{WorktreeID: "main"})
	check("two", true)
	current.Set("first")
	ws.Reveal(sidebar.WorkspaceTarget{ProjectID: "first", WorktreeID: "main"})
	check("one", true)
}

func TestWorkspaceTreeRevealSweepExpandsPaintsAndSettles(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "same", Label: "alpha", Expanded: false,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "same", Branch: "main", Primary: true, Expanded: false,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "same", Title: "Target session", Status: sidebar.SessionStatus{Tone: session.Idle}},
				{ID: "s2", Title: "Sibling session", Status: sidebar.SessionStatus{Tone: session.Idle}},
			},
		}},
	}}
	var ws sidebar.WorkspaceState
	revealHighlight := true
	treeDisabled := false
	builds := 0

	var data hostChanges
	tt := testkit.New(t, func() {
		builds++
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("Workspace"),
			ShowWorktrees:   true,
			RevealHighlight: func() bool { data.track(); return revealHighlight },
		}).Disabled(func() bool { data.track(); return treeDisabled }).Style(s.Width(320)).Style(s.Height(260))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 280)).Tester
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("Target session") {
		t.Fatal("collapsed project should hide Target session initially")
	}

	// All three kinds share the ID. A project reveal keeps it collapsed.
	ws.Reveal(sidebar.WorkspaceTarget{ProjectID: "same"})
	tt.Frame()
	project, ok := tt.AccessByRole(ui.RoleTreeItem, "alpha")
	if !ok || projects[0].Expanded {
		t.Fatal("project reveal must leave its own disclosure unchanged")
	}
	projectBase := cloneRectPixels(tt.Image(), project.Bounds)
	tt.Advance(260 * time.Millisecond)
	if maxChannelDiff(projectBase, cloneRectPixels(tt.Image(), project.Bounds)) < 8 {
		t.Fatal("missing highlight on collapsed project")
	}
	ws.Reveal(sidebar.WorkspaceTarget{})
	tt.Frame()
	if tt.FrameRequested() || maxChannelDiff(projectBase, cloneRectPixels(tt.Image(), project.Bounds)) != 0 {
		t.Fatal("empty reveal did not clear project highlight")
	}

	// Reveal the session through both collapsed ancestors.
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "same"})
	tt.Frame()
	if !projects[0].Expanded || !projects[0].Worktrees[0].Expanded {
		t.Fatalf("collapsed ancestors did not open: proj=%t wt=%t", projects[0].Expanded, projects[0].Worktrees[0].Expanded)
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Target session · Idle, round finished or interrupted")
	if !ok {
		t.Fatal("revealed session row did not mount after ancestor expansion")
	}
	if !tt.FrameRequested() {
		t.Fatal("expected pending animation frame right after arming reveal sweep")
	}
	baseline := cloneRectPixels(tt.Image(), row.Bounds)
	projectBase = cloneRectPixels(tt.Image(), project.Bounds)

	// Advance to midpoint (~260ms): pure paint-only frames with visible tint wash.
	buildsBefore := builds
	tt.Advance(260 * time.Millisecond)
	if builds != buildsBefore {
		t.Fatalf("reveal sweep triggered %d view rebuilds during paint-only advance, want 0", builds-buildsBefore)
	}
	if maxChannelDiff(projectBase, cloneRectPixels(tt.Image(), project.Bounds)) != 0 {
		t.Fatal("session highlight leaked to project with the same ID")
	}
	mid := cloneRectPixels(tt.Image(), row.Bounds)
	if diff := maxChannelDiff(baseline, mid); diff < 8 {
		t.Fatalf("expected visible reveal sweep tint at midpoint, max channel diff=%d", diff)
	}
	if !tt.FrameRequested() {
		t.Fatal("expected reveal sweep to remain pending at midpoint")
	}

	// Past 520ms: sweep expires, clears old pixels, leaves zero pending frames.
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("reveal sweep left pending animation frames after 520ms")
	}
	after := cloneRectPixels(tt.Image(), row.Bounds)
	if diff := maxChannelDiff(baseline, after); diff != 0 {
		t.Fatalf("expired reveal sweep left lingering pixel diff=%d", diff)
	}

	// Worktree rows also support the one-shot reveal sweep.
	projects[0].Expanded = false
	data.publish()
	tt.Frame()
	ws.Reveal(sidebar.WorkspaceTarget{WorktreeID: "same"})
	tt.Frame()
	if !projects[0].Expanded {
		t.Fatal("revealing worktree did not expand collapsed project")
	}
	wtRow, ok := tt.AccessByRole(ui.RoleTreeItem, "main")
	if !ok {
		t.Fatal("missing revealed worktree row")
	}
	wtBase := cloneRectPixels(tt.Image(), wtRow.Bounds)
	tt.Advance(260 * time.Millisecond)
	if diff := maxChannelDiff(wtBase, cloneRectPixels(tt.Image(), wtRow.Bounds)); diff < 8 {
		t.Fatalf("expected visible worktree reveal sweep tint, max channel diff=%d", diff)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("worktree reveal sweep left pending frames after 520ms")
	}
}

func TestWorkspaceTreeRevealSweepRespectsGuardsAndCancelsImmediately(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "alpha", Expanded: false,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s1", Title: "One", Status: sidebar.SessionStatus{Tone: session.Idle}},
			{ID: "s2", Title: "Two", Status: sidebar.SessionStatus{Tone: session.Idle}},
		},
	}}
	var ws sidebar.WorkspaceState
	revealHighlight := false
	lateDisabled := false

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		el := sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("Workspace"),
			RevealHighlight: func() bool { data.track(); return revealHighlight },
		}).Style(s.Width(300)).Style(s.Height(200))
		el.Disabled(func() bool { data.track(); return lateDisabled })
	}, testkit.WithoutTheme(), testkit.WithSize(320, 220)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// RevealHighlight: false expands without sweeping or scheduling frames.
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	if !projects[0].Expanded {
		t.Fatal("RevealHighlight: false should still expand collapsed ancestor")
	}
	if tt.FrameRequested() {
		t.Fatal("RevealHighlight: false scheduled animation frame")
	}
	// Enabling RevealHighlight without a new Reveal command must not retroactively flash.
	revealHighlight = true
	data.publish()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("toggling RevealHighlight on without a new Reveal command flashed retroactively")
	}

	// Filtered-out / missing target must not spin animation frames.
	projects[0].Expanded = false
	data.publish()
	tt.Frame()
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "missing-id"})
	tt.Frame()
	if projects[0].Expanded {
		t.Fatal("missing Reveal target unexpectedly expanded collapsed project")
	}
	if tt.FrameRequested() {
		t.Fatal("missing Reveal target scheduled animation frames")
	}

	// ReduceMotion suppresses reveal sweep completely.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("ReduceMotion: true scheduled reveal sweep frames")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()

	// Flipping RevealHighlight to false mid-sweep cancels immediately.
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("expected pending frame for active sweep")
	}
	revealHighlight = false
	data.publish()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("disabling RevealHighlight mid-sweep left pending frame")
	}

	// Issuing a missing reveal mid-sweep cancels immediately without lingering.
	revealHighlight = true
	data.publish()
	tt.Frame()
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "missing-id"})
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("missing Reveal mid-sweep left pending frame")
	}

	// Allow the inherited disabled paint probe to publish once.
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	lateDisabled = true
	data.publish()
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("late Disabled left pending sweep frame")
	}
	lateDisabled = false
	data.publish()
	tt.Advance(600 * time.Millisecond)

	// Window hidden / inactive stops scheduling frames.
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "s1"})
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("inactive window left pending sweep frame")
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("hidden window left pending sweep frame")
	}
	tt.SetWindowHidden(false)
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("expected idle state after expiry")
	}
}

func TestWorkspaceTreeVirtualRevealSweepExpandsScrollsAndSettles(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 70)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("sess-%03d", i),
			Title:  fmt.Sprintf("Session %03d", i),
			Status: sidebar.SessionStatus{Tone: session.Idle},
		}
	}
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-main", Label: "main-proj", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{{
				ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
				Sessions: sessions,
			}},
		},
		{
			ID: "p-deep", Label: "deep-proj", Expanded: false,
			Worktrees: []sidebar.WorkspaceWorktree{{
				ID: "wt-deep", Branch: "feat/deep", Expanded: false,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "sess-deep", Title: "Deep target", Status: sidebar.SessionStatus{Tone: session.Idle}},
				},
			}},
		},
	}
	scroll := ui.NewScrollState()
	var ws sidebar.WorkspaceState

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("VirtualWorkspace"),
			ShowWorktrees:   true,
			Scroll:          scroll,
			RevealHighlight: prop.True,
		}).Style(s.Width(320)).Style(s.Height(260))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 280)).Tester
	tt.SetLocale("en")
	tt.Frame()

	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "sess-deep"})
	tt.Frame()
	if !projects[1].Expanded || !projects[1].Worktrees[0].Expanded {
		t.Fatalf("virtual reveal did not expand collapsed ancestors: proj=%t wt=%t", projects[1].Expanded, projects[1].Worktrees[0].Expanded)
	}
	treeNode, okTree := tt.AccessByRole(ui.RoleTree, "VirtualWorkspace")
	row, okRow := tt.AccessByRole(ui.RoleTreeItem, "Deep target · Idle, round finished or interrupted")
	if !okTree || !okRow {
		t.Fatalf("missing virtual tree (%t) or deep target row (%t)", okTree, okRow)
	}
	if row.Bounds.Y < treeNode.Bounds.Y-1 || row.Bounds.Y+row.Bounds.H > treeNode.Bounds.Y+treeNode.Bounds.H+1 {
		t.Fatalf("deep target bounds %v outside viewport %v", row.Bounds, treeNode.Bounds)
	}
	base := cloneRectPixels(tt.Image(), row.Bounds)
	if !tt.FrameRequested() {
		t.Fatal("expected virtual reveal sweep to schedule animation frames")
	}

	tt.Advance(260 * time.Millisecond)
	row, _ = tt.AccessByRole(ui.RoleTreeItem, "Deep target · Idle, round finished or interrupted")
	if diff := maxChannelDiff(base, cloneRectPixels(tt.Image(), row.Bounds)); diff < 8 {
		t.Fatalf("expected visible virtual reveal sweep tint at midpoint, max channel diff=%d", diff)
	}
	tt.Advance(320 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("virtual reveal sweep left pending frames after 520ms")
	}
}

func TestWorkspaceSectionBarRevealHighlightPrefMenuToggleAndReset(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	offerReveal := false

	var host *ui.Context
	var menuChanges hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(s.Width(280), s.Height(480)).Children(func() {
			host = ui.Current()
			ui.Dynamic(func() {
				menuChanges.track()
				sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
					Prefs: &prefs,
					DisplayControls: sidebar.WorkspaceDisplayControls{
						Worktrees:       true,
						WorktreeGuides:  true,
						HoverCard:       true,
						RevealHighlight: offerReveal,
					},
				})
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	// Omitted control omits the menu entry completely.
	st.ViewMenuOpen = true
	host.Post(st.Invalidate)
	tt.Frame()
	if tt.HasText("Link reveal highlight") {
		t.Fatal("omitted RevealHighlight unexpectedly rendered menu entry")
	}

	// Enabled control exposes localized switch without altering Visibility submenu count (2).
	offerReveal = true
	menuChanges.publish()
	host.Post(func() { st.ViewMenuOpen = true; st.Invalidate() })
	tt.Frame()
	if !tt.HasText("Link reveal highlight") {
		t.Fatal("enabled RevealHighlight missing English switch entry")
	}
	if tt.HasText("Reset") {
		t.Fatal("default true RevealHighlight should not mark View menu modified")
	}
	if err := tt.Click("Link reveal highlight"); err != nil {
		t.Fatalf("click RevealHighlight switch: %v", err)
	}
	tt.Frame()
	if prefs.RevealHighlight() {
		t.Fatal("clicking switch did not toggle RevealHighlight to false")
	}
	if !tt.HasText("Reset") {
		t.Fatal("RevealHighlight=false should mark View menu modified and expose Reset")
	}
	// Reset restores default true.
	if err := tt.Click("Reset"); err != nil {
		t.Fatalf("click Reset: %v", err)
	}
	tt.Frame()
	if !prefs.RevealHighlight() {
		t.Fatal("Reset did not restore RevealHighlight to default true")
	}

	// Chinese localization matches exact copy.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("联动扫光提示") {
		t.Fatal("enabled RevealHighlight missing zh-Hans switch entry 联动扫光提示")
	}
}
