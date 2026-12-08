package sidebar_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestWorkspaceTreeRevealSweepExpandsPaintsAndSettles(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "alpha", Expanded: false,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "wt1", Branch: "main", Primary: true, Expanded: false,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "Target session", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				{ID: "s2", Title: "Sibling session", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			},
		}},
	}}
	var revealID string
	var revealSeq uint64
	revealHighlight := true
	reduceMotion := false
	treeDisabled := false
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:           "Workspace",
			ShowWorktrees:   true,
			RevealID:        revealID,
			RevealSeq:       revealSeq,
			RevealHighlight: revealHighlight,
			ReduceMotion:    reduceMotion,
			Disabled:        treeDisabled,
		}).Width(320).Height(260)
	}, 340, 280)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("Target session") {
		t.Fatal("collapsed project should hide Target session initially")
	}

	// Trigger reveal on collapsed session inside collapsed project + worktree.
	revealID, revealSeq = "s1", 1
	tt.Frame()
	if !projects[0].Expanded || !projects[0].Worktrees[0].Expanded {
		t.Fatalf("collapsed ancestors did not open: proj=%t wt=%t", projects[0].Expanded, projects[0].Worktrees[0].Expanded)
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Target session · Idle, round finished or interrupted")
	if !ok {
		t.Fatal("revealed session row did not mount after ancestor expansion")
	}
	if !tt.FramePending() {
		t.Fatal("expected pending animation frame right after arming reveal sweep")
	}
	baseline := cloneRectPixels(tt.Image(), row.Bounds)

	// Advance to midpoint (~260ms): pure paint-only frames with visible tint wash.
	buildsBefore := builds
	tt.Advance(260 * time.Millisecond)
	if builds != buildsBefore {
		t.Fatalf("reveal sweep triggered %d view rebuilds during paint-only advance, want 0", builds-buildsBefore)
	}
	mid := cloneRectPixels(tt.Image(), row.Bounds)
	if diff := maxChannelDiff(baseline, mid); diff < 8 {
		t.Fatalf("expected visible reveal sweep tint at midpoint, max channel diff=%d", diff)
	}
	if !tt.FramePending() {
		t.Fatal("expected reveal sweep to remain pending at midpoint")
	}

	// Past 520ms: sweep expires, clears old pixels, leaves zero pending frames.
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("reveal sweep left pending animation frames after 520ms")
	}
	after := cloneRectPixels(tt.Image(), row.Bounds)
	if diff := maxChannelDiff(baseline, after); diff != 0 {
		t.Fatalf("expired reveal sweep left lingering pixel diff=%d", diff)
	}

	// Worktree rows also support the one-shot reveal sweep.
	projects[0].Expanded = false
	tt.Frame()
	revealID, revealSeq = "wt1", 2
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
	if tt.FramePending() {
		t.Fatal("worktree reveal sweep left pending frames after 520ms")
	}
}

func TestWorkspaceTreeRevealSweepRespectsGuardsAndCancelsImmediately(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p1", Label: "alpha", Expanded: false,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s1", Title: "One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			{ID: "s2", Title: "Two", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
		},
	}}
	var revealID string
	var revealSeq uint64
	revealHighlight := false
	reduceMotion := false
	treeDisabled := false
	lateDisabled := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		el := sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:           "Workspace",
			RevealID:        revealID,
			RevealSeq:       revealSeq,
			RevealHighlight: revealHighlight,
			ReduceMotion:    reduceMotion,
			Disabled:        treeDisabled,
		}).Width(300).Height(200)
		if lateDisabled {
			el.Disabled(true)
		}
	}, 320, 220)
	tt.SetLocale("en")
	tt.Frame()

	// RevealHighlight: false expands without sweeping or scheduling frames.
	revealID, revealSeq = "s1", 1
	tt.Frame()
	if !projects[0].Expanded {
		t.Fatal("RevealHighlight: false should still expand collapsed ancestor")
	}
	if tt.FramePending() {
		t.Fatal("RevealHighlight: false scheduled animation frame")
	}
	// Enabling RevealHighlight without advancing RevealSeq must not retroactively flash.
	revealHighlight = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toggling RevealHighlight on without RevealSeq advance flashed retroactively")
	}

	// Filtered-out / missing RevealID must not spin animation frames.
	projects[0].Expanded = false
	tt.Frame()
	revealID, revealSeq = "missing-id", 2
	tt.Frame()
	if projects[0].Expanded {
		t.Fatal("missing RevealID unexpectedly expanded collapsed project")
	}
	if tt.FramePending() {
		t.Fatal("missing RevealID scheduled animation frames")
	}

	// ReduceMotion suppresses reveal sweep completely.
	reduceMotion = true
	revealID, revealSeq = "s1", 3
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion: true scheduled reveal sweep frames")
	}
	reduceMotion = false
	tt.Frame()

	// Flipping RevealHighlight to false mid-sweep cancels immediately.
	revealID, revealSeq = "s1", 4
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected pending frame for active sweep")
	}
	revealHighlight = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabling RevealHighlight mid-sweep left pending frame")
	}

	// Changing target mid-sweep without advancing RevealSeq cancels immediately.
	revealHighlight = true
	revealID, revealSeq = "s1", 5
	tt.Frame()
	revealID = "s2"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("changing RevealID mid-sweep left pending frame")
	}

	// Late ancestor Disabled stops sweep with zero pending frames.
	revealID, revealSeq = "s1", 6
	tt.Frame()
	lateDisabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late Disabled left pending sweep frame")
	}
	lateDisabled = false
	tt.Advance(600 * time.Millisecond)

	// Window hidden / inactive stops scheduling frames.
	revealID, revealSeq = "s1", 7
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("inactive window left pending sweep frame")
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("hidden window left pending sweep frame")
	}
	tt.SetWindowHidden(false)
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("expected idle state after expiry")
	}
}

func TestWorkspaceTreeVirtualRevealSweepExpandsScrollsAndSettles(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 70)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("sess-%03d", i),
			Title:  fmt.Sprintf("Session %03d", i),
			Status: status.SessionStatusOptions{Tone: status.SessionIdle},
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
					{ID: "sess-deep", Title: "Deep target", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				},
			}},
		},
	}
	var scroll ui.ScrollState
	var revealID string
	var revealSeq uint64

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
			Label:           "VirtualWorkspace",
			ShowWorktrees:   true,
			Scroll:          &scroll,
			RevealID:        revealID,
			RevealSeq:       revealSeq,
			RevealHighlight: true,
		}).Width(320).Height(260)
	}, 340, 280)
	tt.SetLocale("en")
	tt.Frame()

	revealID, revealSeq = "sess-deep", 1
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
	if !tt.FramePending() {
		t.Fatal("expected virtual reveal sweep to schedule animation frames")
	}

	tt.Advance(260 * time.Millisecond)
	row, _ = tt.AccessByRole(ui.RoleTreeItem, "Deep target · Idle, round finished or interrupted")
	if diff := maxChannelDiff(base, cloneRectPixels(tt.Image(), row.Bounds)); diff < 8 {
		t.Fatalf("expected visible virtual reveal sweep tint at midpoint, max channel diff=%d", diff)
	}
	tt.Advance(320 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("virtual reveal sweep left pending frames after 520ms")
	}
}

func TestWorkspaceSectionBarRevealHighlightPrefMenuToggleAndReset(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	offerReveal := false

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column(c).Width(280).Height(480).Children(func() {
			sidebar.WorkspaceSectionBar(c, &st, projects, sidebar.WorkspaceSectionBarOptions{
				Prefs: &prefs,
				DisplayControls: sidebar.WorkspaceDisplayControls{
					Worktrees:       true,
					WorktreeGuides:  true,
					HoverCard:       true,
					RevealHighlight: offerReveal,
				},
			})
		})
	}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Omitted control omits the menu entry completely.
	st.ViewMenuOpen = true
	tt.Frame()
	if tt.HasText("Link reveal highlight") {
		t.Fatal("omitted RevealHighlight unexpectedly rendered menu entry")
	}

	// Enabled control exposes localized switch without altering Visibility submenu count (2).
	offerReveal = true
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
