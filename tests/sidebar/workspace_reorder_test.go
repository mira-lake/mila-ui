package sidebar_test

import (
	"fmt"
	"image/color"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func absFloat32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func colorCloseRGBA(a color.RGBA, b s.Color, tol int) bool {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr <= tol && dg <= tol && db <= tol
}

func moveSliceAt[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return items
	}
	out := slices.Clone(items)
	item := out[from]
	out = append(out[:from], out[from+1:]...)
	out = append(out[:to], append([]T{item}, out[to:]...)...)
	return out
}

func treeItemBoundsByPrefix(t *testing.T, tt *ui.Tester, prefix string) ui.Rect {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleTreeItem && strings.HasPrefix(info.Name, prefix) {
			return info.Bounds
		}
	}
	t.Fatalf("missing tree item with prefix %q", prefix)
	return ui.Rect{}
}

func reorderSampleProjects() []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "p-alpha", Label: "Alpha", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-a1", Title: "Alpha One", ProviderIcon: icons.Sparkles(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
						{ID: "s-a2", Title: "Alpha Two", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionRunning}},
						{ID: "s-a3", Title: "Alpha Three", ProviderIcon: icons.Bot(), Runtime: status.RuntimeCLI, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/drag", Primary: false, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-f1", Title: "Feat One", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
						{ID: "s-f2", Title: "Feat Two", ProviderIcon: icons.Bot(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					},
				},
			},
		},
		{
			ID: "p-beta", Label: "Beta", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-b-main", Branch: "beta-main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-b1", Title: "Beta One", ProviderIcon: icons.Sparkles(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					},
				},
			},
		},
		{
			ID: "p-notes", Label: "Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-n1", Title: "Note One", ProviderIcon: icons.Bot(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				{ID: "s-n2", Title: "Note Two", ProviderIcon: icons.Sparkles(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				{ID: "s-n3", Title: "Note Three", ProviderIcon: icons.Terminal(), Runtime: status.RuntimeAgent, Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			},
		},
	}
}

func TestWorkspaceTreeThreeLevelDragReorderAndIsolation(t *testing.T) {
	projects := reorderSampleProjects()
	showWorktrees := true
	var events []string
	var selectedWorktrees []string
	var selectedSessions []string

	applyProjectMove := func(id string, to int) {
		events = append(events, fmt.Sprintf("P:%s->%d", id, to))
		for i := range projects {
			if projects[i].ID == id {
				projects = moveSliceAt(projects, i, to)
				return
			}
		}
	}
	applyWorktreeMove := func(projID, wtID string, to int) {
		events = append(events, fmt.Sprintf("W:%s/%s->%d", projID, wtID, to))
		for pi := range projects {
			if projects[pi].ID != projID {
				continue
			}
			for wi := range projects[pi].Worktrees {
				if projects[pi].Worktrees[wi].ID == wtID {
					projects[pi].Worktrees = moveSliceAt(projects[pi].Worktrees, wi, to)
					return
				}
			}
		}
	}
	applySessionMove := func(projID, wtID, sessID string, to int) {
		events = append(events, fmt.Sprintf("S:%s/%s/%s->%d", projID, wtID, sessID, to))
		for pi := range projects {
			if projects[pi].ID != projID {
				continue
			}
			if wtID == "" {
				for si := range projects[pi].Sessions {
					if projects[pi].Sessions[si].ID == sessID {
						projects[pi].Sessions = moveSliceAt(projects[pi].Sessions, si, to)
						return
					}
				}
				return
			}
			for wi := range projects[pi].Worktrees {
				if projects[pi].Worktrees[wi].ID != wtID {
					continue
				}
				for si := range projects[pi].Worktrees[wi].Sessions {
					if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
						projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
						return
					}
				}
			}
		}
	}

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
			data.track()
			return projects, sidebar.WorkspaceTreeOptions{
				Label:             "Workspace",
				ShowWorktrees:     showWorktrees,
				ReduceMotion:      true,
				OnSelectWorktree:  func(_, wtID string) { defer data.refresh(); selectedWorktrees = append(selectedWorktrees, wtID) },
				OnSelectSession:   func(_, _, sessID string) { defer data.refresh(); selectedSessions = append(selectedSessions, sessID) },
				OnReorderProject:  applyProjectMove,
				OnReorderWorktree: applyWorktreeMove,
				OnReorderSession:  applySessionMove,
			}
		}).Style(s.Width(280)).Style(s.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Session intra-worktree reorder: drag Alpha One (idx 0) past Alpha Three (idx 2).
	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	if tt.Cursor() != s.CursorGrabbing {
		t.Fatalf("expected grabbing cursor while dragging session, got %v", tt.Cursor())
	}
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	gotAlphaSess := []string{
		projects[0].Worktrees[0].Sessions[0].ID,
		projects[0].Worktrees[0].Sessions[1].ID,
		projects[0].Worktrees[0].Sessions[2].ID,
	}
	if !slices.Equal(gotAlphaSess, []string{"s-a2", "s-a3", "s-a1"}) {
		t.Fatalf("session reorder order = %v, want [s-a2 s-a3 s-a1]; events=%v", gotAlphaSess, events)
	}
	if len(selectedSessions) != 0 {
		t.Fatalf("session drag must not trigger OnSelectSession, got %v", selectedSessions)
	}

	// 2. Cross-parent isolation for sessions: drag Alpha Two (idx 0 in wt-main) all the way
	// down onto Note Three (inside p-notes); it must clamp to wt-main index 2 and NEVER re-parent.
	s2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	n3 := treeItemBoundsByPrefix(t, tt, "Note Three")
	tt.Press(ui.Point{X: s2.X + 40, Y: s2.Y + s2.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2.X + 40, Y: n3.Y + n3.H/2})
	tt.Release(ui.Point{X: s2.X + 40, Y: n3.Y + n3.H/2})
	tt.Frame()

	gotAlphaSess = []string{
		projects[0].Worktrees[0].Sessions[0].ID,
		projects[0].Worktrees[0].Sessions[1].ID,
		projects[0].Worktrees[0].Sessions[2].ID,
	}
	if !slices.Equal(gotAlphaSess, []string{"s-a3", "s-a1", "s-a2"}) {
		t.Fatalf("cross-parent clamped session order = %v, want [s-a3 s-a1 s-a2]; events=%v", gotAlphaSess, events)
	}
	if len(projects[2].Sessions) != 3 {
		t.Fatalf("cross-parent drag mutated target project session count: %d", len(projects[2].Sessions))
	}

	// 3. Worktree intra-project reorder INCLUDING primary worktree: drag primary "main" (idx 0)
	// down past "feat/drag" (idx 1) and even down into Beta (must clamp within p-alpha).
	wtMain := treeItemBoundsByPrefix(t, tt, "main")
	betaProj := treeItemBoundsByPrefix(t, tt, "Beta")
	mainExpandedBefore := projects[0].Worktrees[0].Expanded
	tt.Press(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2}, 0)
	tt.MoveTo(ui.Point{X: wtMain.X + 40, Y: betaProj.Y + betaProj.H/2})
	tt.Release(ui.Point{X: wtMain.X + 40, Y: betaProj.Y + betaProj.H/2})
	tt.Frame()

	gotWTs := []string{projects[0].Worktrees[0].ID, projects[0].Worktrees[1].ID}
	if !slices.Equal(gotWTs, []string{"wt-feat", "wt-main"}) {
		t.Fatalf("worktree reorder (including primary) = %v, want [wt-feat wt-main]; events=%v", gotWTs, events)
	}
	if projects[0].Worktrees[1].Expanded != mainExpandedBefore {
		t.Fatal("dragging primary worktree unexpectedly toggled its disclosure")
	}
	if len(selectedWorktrees) != 0 {
		t.Fatalf("worktree drag must not trigger OnSelectWorktree, got %v", selectedWorktrees)
	}

	// 4. Direct non-Git project sessions (2-level under Notes): drag Note Three (idx 2) up before Note One (idx 0).
	n3 = treeItemBoundsByPrefix(t, tt, "Note Three")
	n1 := treeItemBoundsByPrefix(t, tt, "Note One")
	tt.Press(ui.Point{X: n3.X + 40, Y: n3.Y + n3.H/2}, 0)
	tt.MoveTo(ui.Point{X: n3.X + 40, Y: n1.Y + 4})
	tt.Release(ui.Point{X: n3.X + 40, Y: n1.Y + 4})
	tt.Frame()

	gotNotes := []string{projects[2].Sessions[0].ID, projects[2].Sessions[1].ID, projects[2].Sessions[2].ID}
	if !slices.Equal(gotNotes, []string{"s-n3", "s-n1", "s-n2"}) {
		t.Fatalf("direct non-Git session reorder = %v, want [s-n3 s-n1 s-n2]; events=%v", gotNotes, events)
	}

	// 5. Top-level project reorder: drag expanded Alpha (idx 0) down past Beta (idx 1) to Notes (idx 2).
	alphaProj := treeItemBoundsByPrefix(t, tt, "Alpha")
	notesProj := treeItemBoundsByPrefix(t, tt, "Notes")
	alphaExpandedBefore := projects[0].Expanded
	tt.Press(ui.Point{X: alphaProj.X + 40, Y: alphaProj.Y + alphaProj.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaProj.X + 40, Y: notesProj.Y + notesProj.H - 4})
	tt.Release(ui.Point{X: alphaProj.X + 40, Y: notesProj.Y + notesProj.H - 4})
	tt.Frame()

	gotProjs := []string{projects[0].ID, projects[1].ID, projects[2].ID}
	if !slices.Equal(gotProjs, []string{"p-beta", "p-notes", "p-alpha"}) {
		t.Fatalf("project reorder = %v, want [p-beta p-notes p-alpha]; events=%v", gotProjs, events)
	}
	if projects[2].Expanded != alphaExpandedBefore {
		t.Fatal("dragging project header unexpectedly toggled its disclosure")
	}

	// 6. Flattened 2-level mode (ShowWorktrees: false): sessions in wt-feat stay isolated from wt-main.
	showWorktrees = false
	data.publish()
	tt.Frame()
	events = nil
	featOne := treeItemBoundsByPrefix(t, tt, "Feat One")
	alphaTwo := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	tt.Press(ui.Point{X: featOne.X + 40, Y: featOne.Y + featOne.H/2}, 0)
	tt.MoveTo(ui.Point{X: featOne.X + 40, Y: alphaTwo.Y + alphaTwo.H/2})
	tt.Release(ui.Point{X: featOne.X + 40, Y: alphaTwo.Y + alphaTwo.H/2})
	tt.Frame()

	// Feat One was idx 0 of wt-feat (2 sessions); dragging past wt-main clamps to idx 1 of wt-feat.
	if len(events) != 1 || events[0] != "S:p-alpha/wt-feat/s-f1->1" {
		t.Fatalf("flattened Git session cross-worktree clamp = %v, want [S:p-alpha/wt-feat/s-f1->1]", events)
	}
}

func TestWorkspaceTreeDragGuardsCancelAndInteractions(t *testing.T) {
	projects := reorderSampleProjects()
	disableReorder := false
	treeDisabled := false
	var reorderCount int
	var tailClicks int
	var selectedWT string
	var selectedSess string
	var ctxMenu menu.ActionMenuState

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
			data.track()
			return projects, sidebar.WorkspaceTreeOptions{
				Label:             "Workspace",
				ShowWorktrees:     true,
				Disabled:          treeDisabled,
				DisableReorder:    disableReorder,
				ReduceMotion:      true,
				OnSelectWorktree:  func(_, wtID string) { defer data.refresh(); selectedWT = wtID },
				OnSelectSession:   func(_, _, sessID string) { defer data.refresh(); selectedSess = sessID },
				OnReorderProject:  func(string, int) { reorderCount++ },
				OnReorderWorktree: func(string, string, int) { reorderCount++ },
				OnReorderSession:  func(string, string, string, int) { reorderCount++ },
				OnProjectTail: func(project sidebar.WorkspaceProject, row ui.Element) {

					sidebar.RowAction(row, "New · "+project.Label, icons.Plus()).OnClick(func() {
						tailClicks++
					})
				},
				OnSessionRow: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
					if sess.ID != "s-a1" {
						return
					}

					menu.ActionMenu(&ctxMenu, menu.ActionMenuOptions{
						ObjectID:    sess.ID,
						ContextOnly: true,
						Actions: []menu.ActionItem{
							{ID: "rename", Label: "Rename"},
						},
					}, row)
				},
			}
		}).Style(s.Width(280)).Style(s.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Sub-threshold movement (< 6 DIP) acts as a normal click, never triggers reorder.
	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2 + 3})
	tt.Release(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2 + 3})
	tt.Frame()
	if reorderCount != 0 || selectedSess != "s-a1" {
		t.Fatalf("sub-threshold click: reorders=%d selectedSess=%q, want 0 / s-a1", reorderCount, selectedSess)
	}

	// 2. Dragging out past threshold and returning to the original row emits NO reorder AND NO click.
	selectedSess = ""
	s2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s2.X + 40, Y: s2.Y + s2.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2.X + 40, Y: s3.Y + s3.H - 4})
	tt.MoveTo(ui.Point{X: s2.X + 40, Y: s2.Y + s2.H/2})
	tt.Release(ui.Point{X: s2.X + 40, Y: s2.Y + s2.H/2})
	tt.Frame()
	if reorderCount != 0 || selectedSess != "" {
		t.Fatalf("drag back to origin fired callback: reorders=%d selectedSess=%q", reorderCount, selectedSess)
	}

	// 3. Escape cancels an active drag cleanly without triggering reorder or click.
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	if reorderCount != 0 || selectedSess != "" {
		t.Fatalf("Escape cancel still emitted callback: reorders=%d selectedSess=%q", reorderCount, selectedSess)
	}

	// 4. System CancelPress cancels cleanly without triggering reorder.
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.CancelPress()
	tt.Frame()
	if reorderCount != 0 {
		t.Fatalf("CancelPress still emitted reorder: %d", reorderCount)
	}

	// 5. Single-click and double-click on worktree row remain intact.
	wtMain := treeItemBoundsByPrefix(t, tt, "main")
	tt.ClickAt(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2})
	tt.Frame()
	if projects[0].Worktrees[0].Expanded {
		t.Fatal("single-click on worktree did not collapse it")
	}
	tt.ClickAt(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2})
	tt.Frame()
	if !projects[0].Worktrees[0].Expanded {
		t.Fatal("second single-click on worktree did not re-expand it")
	}
	tt.Advance(700 * time.Millisecond)
	tt.ClickAt(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2})
	tt.PressButton(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2}, 0, 2)
	tt.Release(ui.Point{X: wtMain.X + 40, Y: wtMain.Y + wtMain.H/2})
	tt.Frame()
	if selectedWT != "wt-main" || reorderCount != 0 || !projects[0].Worktrees[0].Expanded {
		t.Fatalf("double-click worktree: selectedWT=%q reorders=%d expanded=%v", selectedWT, reorderCount, projects[0].Worktrees[0].Expanded)
	}

	// 6. Hover tail action clicks cleanly without triggering drag or project collapse.
	alphaProj := treeItemBoundsByPrefix(t, tt, "Alpha")
	tt.MoveTo(ui.Point{X: alphaProj.X + alphaProj.W/2, Y: alphaProj.Y + alphaProj.H/2})
	tt.Frame()
	if err := tt.Click("New · Alpha"); err != nil {
		t.Fatalf("click hover tail action: %v", err)
	}
	tt.Frame()
	if tailClicks != 1 || reorderCount != 0 || !projects[0].Expanded {
		t.Fatalf("tail action click: clicks=%d reorders=%d expanded=%v", tailClicks, reorderCount, projects[0].Expanded)
	}

	// 7. Right-click context menu opens without triggering reorder.
	s1 = treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.RightClickAt(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2})
	tt.Advance(200 * time.Millisecond)
	if !ctxMenu.ContextOpen.Peek() || reorderCount != 0 {
		t.Fatalf("right-click context menu: open=%v reorders=%d", ctxMenu.ContextOpen, reorderCount)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 8. DisableReorder prevents drag reorder cleanly, including mid-drag disable.
	disableReorder = true
	data.publish()
	tt.Frame()
	s1 = treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3 = treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	if reorderCount != 0 {
		t.Fatalf("DisableReorder=true still fired reorder (%d)", reorderCount)
	}

	// Mid-drag DisableReorder cancels active drag cleanly.
	disableReorder = false
	data.publish()
	tt.Frame()
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	disableReorder = true
	data.publish()
	tt.Frame()
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	if reorderCount != 0 {
		t.Fatalf("mid-drag DisableReorder still fired reorder (%d)", reorderCount)
	}

	// 9. Disabled=true prevents drag reorder as well.
	disableReorder = false
	treeDisabled = true
	data.publish()
	tt.Frame()
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	if reorderCount != 0 {
		t.Fatalf("Disabled=true still fired reorder (%d)", reorderCount)
	}
}

func TestWorkspaceTreeNilCallbacksIsolateDraggableLevels(t *testing.T) {
	projects := reorderSampleProjects()
	projectMoves := 0

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
			Label:            "Workspace",
			ShowWorktrees:    true,
			ReduceMotion:     true,
			OnReorderProject: func(string, int) { projectMoves++ },
			// OnReorderWorktree and OnReorderSession intentionally nil.
		}).Style(s.Width(280)).Style(s.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// Dragging a session with OnReorderSession==nil does not set grabbing cursor or fire moves.
	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	if tt.Cursor() == s.CursorGrabbing {
		t.Fatal("session with nil OnReorderSession entered grabbing state")
	}
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	// Dragging a project with OnReorderProject!=nil works normally.
	alphaProj := treeItemBoundsByPrefix(t, tt, "Alpha")
	notesProj := treeItemBoundsByPrefix(t, tt, "Notes")
	tt.Press(ui.Point{X: alphaProj.X + 40, Y: alphaProj.Y + alphaProj.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaProj.X + 40, Y: notesProj.Y + notesProj.H - 4})
	tt.Release(ui.Point{X: alphaProj.X + 40, Y: notesProj.Y + notesProj.H - 4})
	tt.Frame()
	if projectMoves != 1 {
		t.Fatalf("projectMoves = %d, want 1", projectMoves)
	}
}

func TestWorkspaceTreeDragRecessedWellAndLiftedChromeModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	dirs := []ui.Direction{ui.LeftToRight, ui.RightToLeft}
	for _, mode := range modes {
		for _, dir := range dirs {
			projects := reorderSampleProjects()
			var capturedTok theme.Tokens
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				capturedTok = *theme.TokensOf().Peek()
				sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
					Label:            "Workspace",
					ShowWorktrees:    true,
					ReduceMotion:     true,
					OnReorderSession: func(string, string, string, int) {},
				}).Style(s.Width(260)).Style(s.Height(420))
			}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
			tt.SetDirection(dir)
			tt.Frame()

			restImg := tt.Image()
			s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
			s2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
			s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")

			// Lift Alpha One by 16 DIP (< 18 DIP swap midpoint so slot 0 remains target):
			// top half of slot 0 exposes the recessed landing well and leading 2.5-DIP rail,
			// while the lifted card overlaps Alpha Two's top half at ZIndex(20).
			tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
			tt.MoveTo(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2 + 16})
			tt.Frame()
			dragImg := tt.Image()

			liftedS1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
			if absFloat32(liftedS1.Y-(s1.Y+16)) > 1.5 {
				t.Fatalf("mode=%v dir=%v lifted row Y=%.1f, want %.1f", mode, dir, liftedS1.Y, s1.Y+16)
			}

			// Verify leading 2.5-DIP Selection.Mark rail inside the exposed recessed landing well.
			railX0 := int(s1.X) + 4
			railX1 := int(s1.X) + 10
			if dir == ui.RightToLeft {
				railX0 = int(s1.X+s1.W) - 10
				railX1 = int(s1.X+s1.W) - 4
			}
			markHits := 0
			for y := int(s1.Y) + 7; y <= int(s1.Y)+13; y++ {
				for x := railX0; x <= railX1; x++ {
					if colorCloseRGBA(dragImg.RGBAAt(x, y), capturedTok.Selection.Mark, 42) {
						markHits++
					}
				}
			}
			if markHits == 0 {
				t.Fatalf("mode=%v dir=%v missing recessed landing well leading rail in [%d..%d, %d..%d]",
					mode, dir, railX0, railX1, int(s1.Y)+7, int(s1.Y)+13)
			}

			// Verify lifted card surface + crisp Selection.Mark border paint on top of Alpha Two (ZIndex 20).
			liftedBorderHits := 0
			for y := int(liftedS1.Y) - 1; y <= int(liftedS1.Y)+1; y++ {
				for x := int(liftedS1.X) + 16; x < int(liftedS1.X+liftedS1.W)-16; x++ {
					if colorCloseRGBA(dragImg.RGBAAt(x, y), capturedTok.Selection.Mark, 48) {
						liftedBorderHits++
					}
				}
			}
			if liftedBorderHits == 0 {
				t.Fatalf("mode=%v dir=%v missing lifted card Selection.Mark border at Y=%.1f", mode, dir, liftedS1.Y)
			}

			wantFill := capturedTok.Surface.Overlay
			if mode == theme.AppearanceBlack {
				wantFill = capturedTok.Surface.Hover
			}
			overlapY := int(s2.Y) + 4
			liftedFillHits := 0
			for x := int(liftedS1.X) + 8; x < int(liftedS1.X+liftedS1.W)-8; x++ {
				if colorCloseRGBA(dragImg.RGBAAt(x, overlapY), wantFill, 28) {
					liftedFillHits++
				}
			}
			if liftedFillHits == 0 {
				t.Fatalf("mode=%v dir=%v lifted card surface did not paint above overlapped sibling at y=%d", mode, dir, overlapY)
			}

			// Drag all the way to Alpha Three: Alpha Two & Alpha Three displace up,
			// and the recessed well shifts to slot 2.
			tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H/2})
			tt.Frame()
			displacedS2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
			displacedS3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
			if absFloat32(displacedS2.Y-s1.Y) > 1.5 || absFloat32(displacedS3.Y-s2.Y) > 1.5 {
				t.Fatalf("mode=%v dir=%v displaced neighbors = (%.1f, %.1f), want (%.1f, %.1f)",
					mode, dir, displacedS2.Y, displacedS3.Y, s1.Y, s2.Y)
			}
			_ = restImg

			tt.Key(0, ui.KeyEscape)
			tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H/2})
			tt.Frame()
		}
	}
}

func TestWorkspaceTreeTactileLiftNeighborShiftAndGroupTranslation(t *testing.T) {
	projects := reorderSampleProjects()
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
			Label:             "Workspace",
			ShowWorktrees:     true,
			ReduceMotion:      true,
			OnReorderProject:  func(string, int) {},
			OnReorderWorktree: func(string, string, int) {},
			OnReorderSession:  func(string, string, string, int) {},
		}).Style(s.Width(280)).Style(s.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Session drag: dragged row translates, crossed siblings shift up, non-siblings stay fixed.
	s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Rest := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	f1Rest := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaRest := treeItemBoundsByPrefix(t, tt, "Beta")
	n1Rest := treeItemBoundsByPrefix(t, tt, "Note One")

	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H/2})
	tt.Frame()

	s1Drag := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Drag := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Drag := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	f1Drag := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaDrag := treeItemBoundsByPrefix(t, tt, "Beta")
	n1Drag := treeItemBoundsByPrefix(t, tt, "Note One")

	if absFloat32(s1Drag.Y-s3Rest.Y) > 1.5 {
		t.Fatalf("dragged session Y=%.1f, want near %.1f", s1Drag.Y, s3Rest.Y)
	}
	if absFloat32(s2Drag.Y-s1Rest.Y) > 1.5 || absFloat32(s3Drag.Y-s2Rest.Y) > 1.5 {
		t.Fatalf("crossed sibling sessions Y=(%.1f, %.1f), want (%.1f, %.1f)", s2Drag.Y, s3Drag.Y, s1Rest.Y, s2Rest.Y)
	}
	if absFloat32(f1Drag.Y-f1Rest.Y) > 0.5 || absFloat32(betaDrag.Y-betaRest.Y) > 0.5 || absFloat32(n1Drag.Y-n1Rest.Y) > 0.5 {
		t.Fatalf("non-sibling rows shifted during session drag: feat=%.1f(want %.1f) beta=%.1f(want %.1f) note=%.1f(want %.1f)",
			f1Drag.Y, f1Rest.Y, betaDrag.Y, betaRest.Y, n1Drag.Y, n1Rest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H/2})
	tt.Frame()

	// 2. Worktree drag: entire worktree block (header + child sessions) translates together and clamps within project.
	wtMainRest := treeItemBoundsByPrefix(t, tt, "main")
	wtFeatRest := treeItemBoundsByPrefix(t, tt, "feat/drag")
	f2Rest := treeItemBoundsByPrefix(t, tt, "Feat Two")
	betaOneRest := treeItemBoundsByPrefix(t, tt, "Beta One")

	tt.Press(ui.Point{X: wtMainRest.X + 40, Y: wtMainRest.Y + wtMainRest.H/2}, 0)
	tt.MoveTo(ui.Point{X: wtMainRest.X + 40, Y: betaRest.Y + betaRest.H/2})
	tt.Frame()

	wtMainDrag := treeItemBoundsByPrefix(t, tt, "main")
	s1WithWT := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3WithWT := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	wtFeatDrag := treeItemBoundsByPrefix(t, tt, "feat/drag")
	f1WithWT := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaWithWT := treeItemBoundsByPrefix(t, tt, "Beta")
	betaOneWithWT := treeItemBoundsByPrefix(t, tt, "Beta One")

	wtDelta := wtMainDrag.Y - wtMainRest.Y
	if wtDelta < 80 {
		t.Fatalf("expected worktree block to translate downward, delta=%.1f", wtDelta)
	}
	if absFloat32((s1WithWT.Y-s1Rest.Y)-wtDelta) > 1.0 || absFloat32((s3WithWT.Y-s3Rest.Y)-wtDelta) > 1.0 {
		t.Fatalf("worktree children did not translate with header: headerDelta=%.1f s1Delta=%.1f s3Delta=%.1f",
			wtDelta, s1WithWT.Y-s1Rest.Y, s3WithWT.Y-s3Rest.Y)
	}
	// Clamped to parent project span (+4 DIP rubber overshoot max).
	if s3WithWT.Y+s3WithWT.H > f2Rest.Y+f2Rest.H+6 {
		t.Fatalf("dragged worktree bottom %.1f escaped parent project bottom %.1f", s3WithWT.Y+s3WithWT.H, f2Rest.Y+f2Rest.H)
	}
	if absFloat32(wtFeatDrag.Y-wtMainRest.Y) > 1.5 {
		t.Fatalf("displaced sibling worktree Y=%.1f, want %.1f", wtFeatDrag.Y, wtMainRest.Y)
	}
	featDelta := wtFeatDrag.Y - wtFeatRest.Y
	if absFloat32((f1WithWT.Y-f1Rest.Y)-featDelta) > 1.0 {
		t.Fatalf("displaced sibling worktree child did not move with header: wtDelta=%.1f childDelta=%.1f", featDelta, f1WithWT.Y-f1Rest.Y)
	}
	if absFloat32(betaWithWT.Y-betaRest.Y) > 0.5 || absFloat32(betaOneWithWT.Y-betaOneRest.Y) > 0.5 {
		t.Fatalf("other project moved during worktree drag: beta=%.1f(want %.1f) betaOne=%.1f(want %.1f)",
			betaWithWT.Y, betaRest.Y, betaOneWithWT.Y, betaOneRest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: wtMainRest.X + 40, Y: betaRest.Y + betaRest.H/2})
	tt.Frame()

	// 3. Project drag: entire variable-height project block translates together and displaces Beta & Notes.
	alphaRest := treeItemBoundsByPrefix(t, tt, "Alpha")
	notesRest := treeItemBoundsByPrefix(t, tt, "Notes")

	tt.Press(ui.Point{X: alphaRest.X + 40, Y: alphaRest.Y + alphaRest.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaRest.X + 40, Y: notesRest.Y + notesRest.H - 4})
	tt.Frame()

	alphaDrag := treeItemBoundsByPrefix(t, tt, "Alpha")
	wtMainWithProj := treeItemBoundsByPrefix(t, tt, "main")
	s1WithProj := treeItemBoundsByPrefix(t, tt, "Alpha One")
	betaWithProj := treeItemBoundsByPrefix(t, tt, "Beta")
	betaOneWithProj := treeItemBoundsByPrefix(t, tt, "Beta One")
	notesWithProj := treeItemBoundsByPrefix(t, tt, "Notes")

	projDelta := alphaDrag.Y - alphaRest.Y
	if projDelta < 200 {
		t.Fatalf("expected expanded project block to translate downward, delta=%.1f", projDelta)
	}
	if absFloat32((wtMainWithProj.Y-wtMainRest.Y)-projDelta) > 1.0 || absFloat32((s1WithProj.Y-s1Rest.Y)-projDelta) > 1.0 {
		t.Fatalf("project descendants did not translate with project header: projDelta=%.1f wtDelta=%.1f s1Delta=%.1f",
			projDelta, wtMainWithProj.Y-wtMainRest.Y, s1WithProj.Y-s1Rest.Y)
	}
	if absFloat32(betaWithProj.Y-alphaRest.Y) > 1.5 {
		t.Fatalf("Beta did not displace to top slot during Alpha drag: got %.1f, want %.1f", betaWithProj.Y, alphaRest.Y)
	}
	betaShift := betaWithProj.Y - betaRest.Y
	if absFloat32((betaOneWithProj.Y-betaOneRest.Y)-betaShift) > 1.0 {
		t.Fatalf("Beta child did not displace with Beta header: betaShift=%.1f childShift=%.1f", betaShift, betaOneWithProj.Y-betaOneRest.Y)
	}
	if notesWithProj.Y >= notesRest.Y-100 {
		t.Fatalf("Notes did not displace upward during Alpha drag: got %.1f, rest %.1f", notesWithProj.Y, notesRest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: alphaRest.X + 40, Y: notesRest.Y + notesRest.H - 4})
	tt.Frame()
}

func TestWorkspaceTreeSpringSettleDropGlowDeclineAndPreLift(t *testing.T) {
	projects := reorderSampleProjects()
	acceptMove := true
	disabled := false
	mounted := true
	var selected []string
	var reorderEvents []string
	var capturedTok theme.Tokens

	var data hostChanges
	tt := testkit.New(t, func() {
		// A wider focus ring distinguishes it from the two-pixel drop glow
		// even when both have the same accent color.
		native := *theme.Theme(true)
		native.FocusRingWidth = 4
		capturedTok = theme.TokensFor(&native)
		theme.AdoptTokens(ui.NewSignal(&capturedTok))
		ui.DynamicOn(func() bool { data.track(); return mounted }, func(mounted bool) {
			if !mounted {
				ui.Box().Style(s.Width(280), s.Height(520))
				return
			}
			sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
				data.track()
				return projects, sidebar.WorkspaceTreeOptions{
					Label:           "Animated Workspace",
					ShowWorktrees:   true,
					AnimateChanges:  true,
					Disabled:        disabled,
					OnSelectSession: func(_, _, sessID string) { defer data.refresh(); selected = append(selected, sessID) },
					OnReorderProject: func(projID string, to int) {
						reorderEvents = append(reorderEvents, fmt.Sprintf("P:%s->%d", projID, to))
						if !acceptMove {
							return
						}
						for i := range projects {
							if projects[i].ID == projID {
								projects = moveSliceAt(projects, i, to)
								return
							}
						}
					},
					OnReorderWorktree: func(projID, wtID string, to int) {
						reorderEvents = append(reorderEvents, fmt.Sprintf("W:%s->%d", wtID, to))
						if !acceptMove {
							return
						}
						for pi := range projects {
							if projects[pi].ID != projID {
								continue
							}
							for wi := range projects[pi].Worktrees {
								if projects[pi].Worktrees[wi].ID == wtID {
									projects[pi].Worktrees = moveSliceAt(projects[pi].Worktrees, wi, to)
									return
								}
							}
						}
					},
					OnReorderSession: func(projID, wtID, sessID string, to int) {
						reorderEvents = append(reorderEvents, fmt.Sprintf("%s->%d", sessID, to))
						if !acceptMove {
							return
						}
						for pi := range projects {
							if projects[pi].ID != projID {
								continue
							}
							for wi := range projects[pi].Worktrees {
								if projects[pi].Worktrees[wi].ID != wtID {
									continue
								}
								for si := range projects[pi].Worktrees[wi].Sessions {
									if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
										projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
										return
									}
								}
							}
						}
					},
				}
			}).Style(s.Width(280)).Style(s.Height(520))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560)).Tester
	tt.Frame()

	// 1. Pre-lift brief hold: immediate press stays non-grabbing, holding >= 120ms elevates to grabbing,
	//    and releasing without dragging still performs a normal click with 0 reorders.
	s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	if tt.Cursor() == s.CursorGrabbing {
		t.Fatal("immediate press without movement must not jump to grabbing cursor before brief hold")
	}
	tt.Advance(140 * time.Millisecond)
	if tt.Cursor() != s.CursorGrabbing {
		t.Fatalf("expected pre-lift grabbing cursor after brief hold, got %v", tt.Cursor())
	}
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2})
	tt.Frame()
	if len(selected) != 1 || selected[0] != "s-a1" || len(reorderEvents) != 0 {
		t.Fatalf("pre-lift click release: selected=%v reorders=%v, want [s-a1] / []", selected, reorderEvents)
	}

	// 2. Smooth spring neighbor displacement + residual settle on accepted drop.
	s2Rest := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
	tt.Advance(45 * time.Millisecond)
	s2Mid := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if !(s2Mid.Y < s2Rest.Y-1 && s2Mid.Y > s1Rest.Y+1) {
		t.Fatalf("expected Alpha Two mid-spring between %.1f and %.1f, got %.1f", s1Rest.Y, s2Rest.Y, s2Mid.Y)
	}
	tt.Advance(260 * time.Millisecond)
	s2Displaced := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if absFloat32(s2Displaced.Y-s1Rest.Y) > 1.5 {
		t.Fatalf("expected Alpha Two settled at %.1f after neighborSpring, got %.1f", s1Rest.Y, s2Displaced.Y)
	}

	// Release at +4 DIP overshoot; Alpha One should commit and settle smoothly to s3Rest.Y.
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
	tt.Frame()
	if len(reorderEvents) != 1 || reorderEvents[0] != "s-a1->2" {
		t.Fatalf("reorderEvents = %v, want [s-a1->2]", reorderEvents)
	}
	s1AtRelease := treeItemBoundsByPrefix(t, tt, "Alpha One")
	if s1AtRelease.Y <= s3Rest.Y+0.5 {
		t.Fatalf("expected smooth residual hold at release Y > %.1f, got %.1f", s3Rest.Y, s1AtRelease.Y)
	}
	// Drop glow highlights the settled row perimeter briefly (~150ms) and expires cleanly.
	glowImg := tt.Image()
	glowHits := 0
	for y := int(s1AtRelease.Y) - 1; y <= int(s1AtRelease.Y)+1; y++ {
		for x := int(s1AtRelease.X) + 16; x < int(s1AtRelease.X+s1AtRelease.W)-16; x++ {
			if colorCloseRGBA(glowImg.RGBAAt(x, y), capturedTok.Selection.Mark, 48) {
				glowHits++
			}
		}
	}
	if glowHits == 0 {
		t.Fatalf("expected brief drop glow Selection.Mark border on released row at Y=%.1f", s1AtRelease.Y)
	}
	// Keyboard focus must remain visible even during the brief drop glow.
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	focused := treeItemBoundsByPrefix(t, tt, "Alpha One")
	focusImg := tt.Image()
	focusHits := 0
	y := int(focused.Y) + 3
	for x := int(focused.X) + 16; x < int(focused.X+focused.W)-16; x++ {
		if colorCloseRGBA(focusImg.RGBAAt(x, y), capturedTok.Focus.Ring, 16) {
			focusHits++
		}
	}
	if focusHits < int(focused.W)/2 {
		t.Fatalf("focus ring after keyboard return has %d pixels at %v, want %v over %v", focusHits, focused, capturedTok.Focus.Ring, capturedTok.Selection.Mark)
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(320 * time.Millisecond)
	s1Final := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Final := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Final := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	if absFloat32(s2Final.Y-s1Rest.Y) > 0.5 || absFloat32(s3Final.Y-s2Rest.Y) > 0.5 || absFloat32(s1Final.Y-s3Rest.Y) > 0.5 {
		t.Fatalf("post-settle Ys = (%.1f, %.1f, %.1f), want (%.1f, %.1f, %.1f)",
			s2Final.Y, s3Final.Y, s1Final.Y, s1Rest.Y, s2Rest.Y, s3Rest.Y)
	}
	settledImg := tt.Image()
	staleGlowHits := 0
	for y := int(s1Final.Y) - 1; y <= int(s1Final.Y)+1; y++ {
		for x := int(s1Final.X) + 16; x < int(s1Final.X+s1Final.W)-16; x++ {
			if colorCloseRGBA(settledImg.RGBAAt(x, y), capturedTok.Selection.Mark, 24) {
				staleGlowHits++
			}
		}
	}
	if staleGlowHits != 0 {
		t.Fatalf("expected drop glow to expire after 320ms, still saw %d mark pixels", staleGlowHits)
	}

	// 2b. Animated worktree & project reorder settle cleanly with AnimateChanges=true.
	reorderEvents = nil
	wtMain0 := treeItemBoundsByPrefix(t, tt, "main")
	beta0 := treeItemBoundsByPrefix(t, tt, "Beta")
	tt.Press(ui.Point{X: wtMain0.X + 40, Y: wtMain0.Y + wtMain0.H/2}, 0)
	tt.MoveTo(ui.Point{X: wtMain0.X + 40, Y: beta0.Y + beta0.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: wtMain0.X + 40, Y: beta0.Y + beta0.H/2})
	tt.Advance(320 * time.Millisecond)
	if len(reorderEvents) != 1 || reorderEvents[0] != "W:wt-main->1" {
		t.Fatalf("animated worktree reorder events = %v, want [W:wt-main->1]", reorderEvents)
	}
	if wtFeatNow := treeItemBoundsByPrefix(t, tt, "feat/drag"); absFloat32(wtFeatNow.Y-wtMain0.Y) > 0.5 {
		t.Fatalf("animated worktree settle: feat/drag Y=%.1f, want %.1f", wtFeatNow.Y, wtMain0.Y)
	}

	reorderEvents = nil
	alpha0 := treeItemBoundsByPrefix(t, tt, "Alpha")
	notes0 := treeItemBoundsByPrefix(t, tt, "Notes")
	tt.Press(ui.Point{X: alpha0.X + 40, Y: alpha0.Y + alpha0.H/2}, 0)
	tt.MoveTo(ui.Point{X: alpha0.X + 40, Y: notes0.Y + notes0.H - 4})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: alpha0.X + 40, Y: notes0.Y + notes0.H - 4})
	tt.Advance(320 * time.Millisecond)
	if len(reorderEvents) != 1 || reorderEvents[0] != "P:p-alpha->2" {
		t.Fatalf("animated project reorder events = %v, want [P:p-alpha->2]", reorderEvents)
	}
	if betaNow := treeItemBoundsByPrefix(t, tt, "Beta"); absFloat32(betaNow.Y-alpha0.Y) > 0.5 {
		t.Fatalf("animated project settle: Beta Y=%.1f, want %.1f", betaNow.Y, alpha0.Y)
	}
	// Restore Alpha to top so subsequent session checks remain inside the 520-DIP viewport.
	projects = moveSliceAt(projects, 2, 0)
	projects[0].Worktrees = moveSliceAt(projects[0].Worktrees, 1, 0)
	data.publish()
	tt.Frame()
	tt.Advance(350 * time.Millisecond)

	// 3. Host-declined drop springs smoothly back to original slot via declineSpring.
	acceptMove = false
	reorderEvents = nil
	s2Before := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s1Before := treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(45 * time.Millisecond)
	s2Returning := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if s2Returning.Y <= s2Before.Y+1 {
		t.Fatalf("expected declined drop to animate smoothly back from %.1f, got %.1f", s1Before.Y, s2Returning.Y)
	}
	tt.Advance(350 * time.Millisecond)
	s2DeclinedDone := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if absFloat32(s2DeclinedDone.Y-s2Before.Y) > 0.5 {
		t.Fatalf("declined row did not return to %.1f, got %.1f", s2Before.Y, s2DeclinedDone.Y)
	}

	// 4. Esc cancels an active animated drag and springs back cleanly to original positions.
	acceptMove = true
	reorderEvents = nil
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(350 * time.Millisecond)
	if len(reorderEvents) != 0 {
		t.Fatalf("Esc cancel emitted reorder: %v", reorderEvents)
	}
	s2AfterEsc := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s1AfterEsc := treeItemBoundsByPrefix(t, tt, "Alpha One")
	if absFloat32(s2AfterEsc.Y-s2Before.Y) > 0.5 || absFloat32(s1AfterEsc.Y-s1Before.Y) > 0.5 {
		t.Fatalf("Esc cancel did not restore resting Ys: got (%.1f, %.1f), want (%.1f, %.1f)",
			s2AfterEsc.Y, s1AfterEsc.Y, s2Before.Y, s1Before.Y)
	}

	// 5. Mid-settle disable and unmount/remount reset cleanly with no residual offset.
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	disabled = true
	data.publish()
	tt.Frame()
	mounted = false
	data.publish()
	tt.Frame()
	disabled = false
	mounted = true
	data.publish()
	tt.Frame()
	s3Top := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	if absFloat32(s3Top.Y-s1Rest.Y) > 0.5 {
		t.Fatalf("remounted top session Y=%.1f, want %.1f", s3Top.Y, s1Rest.Y)
	}
}

func TestWorkspaceTreeVirtualizedDragSafety(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 60)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("vs-%02d", i),
			Title:  fmt.Sprintf("Virtual Session %02d", i),
			Status: status.SessionStatusOptions{Tone: status.SessionIdle},
		}
	}
	projects := []sidebar.WorkspaceProject{
		{ID: "vp-1", Label: "Large Repo", Expanded: true, Sessions: sessions},
		{ID: "vp-2", Label: "Second Repo", Expanded: false},
	}
	scroll := ui.NewScrollState()
	var movedID string
	var movedTo int
	reduceMotion := true

	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
			data.track()
			return projects, sidebar.WorkspaceTreeOptions{
				Label:        "Virtual Workspace",
				ReduceMotion: reduceMotion,
				Scroll:       scroll,
				OnReorderProject: func(projID string, to int) {
					movedID, movedTo = projID, to
					for i := range projects {
						if projects[i].ID == projID {
							projects = moveSliceAt(projects, i, to)
							break
						}
					}
				},
				OnReorderSession: func(projID, wtID, sessID string, to int) {
					if projID == "vp-1" && wtID == "" {
						movedID, movedTo = sessID, to
						for i := range projects[0].Sessions {
							if projects[0].Sessions[i].ID == sessID {
								projects[0].Sessions = moveSliceAt(projects[0].Sessions, i, to)
								break
							}
						}
					}
				},
			}
		}).Style(s.Width(260)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(280, 380)).Tester
	tt.Frame()

	s0 := treeItemBoundsByPrefix(t, tt, "Virtual Session 00")
	s1Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s3 := treeItemBoundsByPrefix(t, tt, "Virtual Session 03")
	s4Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	tt.Press(ui.Point{X: s0.X + 40, Y: s0.Y + s0.H/2}, 0)
	tt.MoveTo(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	// Verify tactile translation + NeighborShift in virtualized mode while uncrossed siblings stay fixed.
	s0Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 00")
	s1Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s4Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	if s0Drag.Y < s3.Y-2 {
		t.Fatalf("virtualized dragged row did not translate with pointer: got %.1f, want near %.1f", s0Drag.Y, s3.Y)
	}
	if absFloat32(s1Drag.Y-s0.Y) > 1.5 {
		t.Fatalf("virtualized crossed neighbor Y=%.1f, want %.1f", s1Drag.Y, s0.Y)
	}
	if absFloat32(s4Drag.Y-s4Rest.Y) > 0.5 {
		t.Fatalf("virtualized uncrossed sibling shifted: got %.1f, want %.1f", s4Drag.Y, s4Rest.Y)
	}

	tt.Release(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	if movedID != "vs-00" || movedTo != 3 {
		t.Fatalf("virtualized session drag = (%q, %d), want (vs-00, 3)", movedID, movedTo)
	}
	if projects[0].Sessions[3].ID != "vs-00" {
		t.Fatalf("virtualized session order[3] = %q, want vs-00", projects[0].Sessions[3].ID)
	}

	// Animated virtualized drag + Escape cancel restores resting positions cleanly.
	reduceMotion = false
	data.publish()
	tt.Frame()
	movedID, movedTo = "", -1
	s1 := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s4 := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	if absFloat32(s1.Y-s0.Y) > 0.5 {
		t.Fatalf("expected Virtual Session 01 at top slot %.1f, got %.1f", s0.Y, s1.Y)
	}
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s4.Y + s4.H - 4})
	tt.Advance(240 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s1.X + 40, Y: s4.Y + s4.H - 4})
	tt.Advance(350 * time.Millisecond)
	if movedID != "" || movedTo != -1 {
		t.Fatalf("virtualized Escape cancel still emitted reorder (%q, %d)", movedID, movedTo)
	}
	s1After := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	if absFloat32(s1After.Y-s1.Y) > 0.5 {
		t.Fatalf("virtualized Escape cancel did not settle back to %.1f, got %.1f", s1.Y, s1After.Y)
	}

	// Virtualized expanded project drag moves the header and mounted child sessions together.
	reduceMotion = true
	data.publish()
	tt.Frame()
	p1Rest := treeItemBoundsByPrefix(t, tt, "Large Repo")
	vs1Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	tt.Press(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2 + 24})
	tt.Frame()
	p1Drag := treeItemBoundsByPrefix(t, tt, "Large Repo")
	vs1Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	if p1Drag.Y <= p1Rest.Y+18 {
		t.Fatalf("virtualized project did not translate downward: got %.1f, rest %.1f", p1Drag.Y, p1Rest.Y)
	}
	if absFloat32((vs1Drag.Y-vs1Rest.Y)-(p1Drag.Y-p1Rest.Y)) > 1.0 {
		t.Fatalf("virtualized project child did not translate with header: headerDelta=%.1f childDelta=%.1f",
			p1Drag.Y-p1Rest.Y, vs1Drag.Y-vs1Rest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2 + 24})
	tt.Frame()
	_ = s1Rest
}

func TestWorkspaceTreeDragAnimatedAndRTL(t *testing.T) {
	projects := reorderSampleProjects()
	moves := 0
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
			Label:            "RTL Workspace",
			ShowWorktrees:    true,
			AnimateChanges:   true,
			OnReorderSession: func(string, string, string, int) { moves++ },
		}).Style(s.Width(280)).Style(s.Height(520))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560)).Tester
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()

	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s2.Y + s2.H - 2})
	tt.Advance(40 * time.Millisecond)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 2})
	tt.Advance(160 * time.Millisecond)
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 2})
	tt.Advance(160 * time.Millisecond)
	if moves != 1 {
		t.Fatalf("RTL animated drag moves = %d, want 1", moves)
	}
}

func TestWorkspaceFilterManualSortHelper(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p-1", Label: "Repo", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-z", Title: "Zeta", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
			{ID: "s-a", Title: "Alpha", Status: status.SessionStatusOptions{Tone: status.SessionError}},
		},
	}}

	var st sidebar.WorkspaceFilterState
	prefs := sidebar.WorkspacePrefs{
		Sort:          sidebar.WorkspaceSortName,
		HideWorktrees: true,
	}
	vis, filtering := st.FilterProjects(projects, prefs)
	if filtering || vis[0].Sessions[0].ID != "s-a" {
		t.Fatalf("name sort failed: filtering=%v first=%q", filtering, vis[0].Sessions[0].ID)
	}

	if !prefs.SwitchToManualSort() {
		t.Fatal("SwitchToManualSort from WorkspaceSortName returned false, want true")
	}
	if prefs.Sort != sidebar.WorkspaceSortManual {
		t.Fatalf("Sort = %q, want %q", prefs.Sort, sidebar.WorkspaceSortManual)
	}
	if prefs.SwitchToManualSort() {
		t.Fatal("second SwitchToManualSort returned true, want false")
	}

	vis, filtering = st.FilterProjects(projects, prefs)
	if filtering || vis[0].Sessions[0].ID != "s-z" {
		t.Fatalf("WorkspaceSortManual did not preserve caller order: filtering=%v first=%q", filtering, vis[0].Sessions[0].ID)
	}

	// AttentionOnly still orders urgent sessions first when Sort is manual.
	prefs.AttentionOnly = true
	vis, filtering = st.FilterProjects(projects, prefs)
	if !filtering || len(vis[0].Sessions) != 1 || vis[0].Sessions[0].ID != "s-a" {
		t.Fatalf("AttentionOnly under WorkspaceSortManual = %+v", vis)
	}
}

func TestWorkspaceTreeVirtualizedWholeGroupLongDistanceAutoScroll(t *testing.T) {
	makeSessions := func(prefix, titlePrefix string, n int) []sidebar.WorkspaceSession {
		out := make([]sidebar.WorkspaceSession, n)
		for i := range n {
			out[i] = sidebar.WorkspaceSession{
				ID:     fmt.Sprintf("%s-%03d", prefix, i),
				Title:  fmt.Sprintf("%s %03d", titlePrefix, i),
				Status: status.SessionStatusOptions{Tone: status.SessionIdle},
			}
		}
		return out
	}

	projects := []sidebar.WorkspaceProject{
		{ID: "gp-1", Label: "Group Alpha", Expanded: true, Sessions: makeSessions("ga", "Alpha Sess", 100)},
		{ID: "gp-2", Label: "Group Beta", Expanded: true, Sessions: makeSessions("gb", "Beta Sess", 100)},
	}
	scroll := ui.NewScrollState()
	var movedID string
	var movedTo int

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
			Label:        "Large Virtual Groups",
			ReduceMotion: true,
			Scroll:       scroll,
			OnReorderProject: func(projID string, to int) {
				movedID, movedTo = projID, to
				for i := range projects {
					if projects[i].ID == projID {
						projects = moveSliceAt(projects, i, to)
						break
					}
				}
			},
		}).Style(s.Width(260)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(280, 380), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	alphaHeader := treeItemBoundsByPrefix(t, tt, "Group Alpha")
	alphaSess0Rest := treeItemBoundsByPrefix(t, tt, "Alpha Sess 000")
	expectedHeaderToChild := alphaSess0Rest.Y - alphaHeader.Y

	// Drag Group Alpha header into the bottom auto-scroll zone and advance well
	// past 1 viewport and past the two-group swap midpoint (~1820 DIP).
	tt.Press(ui.Point{X: alphaHeader.X + 40, Y: alphaHeader.Y + alphaHeader.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaHeader.X + 40, Y: 352})
	for range 12 {
		tt.Advance(600 * time.Millisecond)
		if scroll.Y() > 2050 {
			break
		}
	}
	if scroll.Y() <= 1900 {
		t.Fatalf("expected long-distance auto-scroll past midpoint (>1900 DIP), got scroll.Y()=%.1f", scroll.Y())
	}

	// Move pointer to the middle of the viewport so displaced Beta rows occupy
	// the upper half and the lifted Alpha header + its first children occupy the
	// lower half of the viewport.
	tt.MoveTo(ui.Point{X: alphaHeader.X + 40, Y: 200})
	tt.Frame()

	// 1. Verify Group Alpha header and its immediate child sessions right below it
	//    are mounted and visibly translated together inside the floating card.
	alphaHeaderDrag := treeItemBoundsByPrefix(t, tt, "Group Alpha")
	alphaSess0Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 000")
	alphaSess1Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 001")
	alphaSess2Drag := treeItemBoundsByPrefix(t, tt, "Alpha Sess 002")
	if alphaHeaderDrag.Y < 150 || alphaHeaderDrag.Y > 240 {
		t.Fatalf("lifted Group Alpha header Y=%.1f outside expected mid-viewport band [150..240]", alphaHeaderDrag.Y)
	}
	if absFloat32((alphaSess0Drag.Y-alphaHeaderDrag.Y)-expectedHeaderToChild) > 1.5 {
		t.Fatalf("Alpha Sess 000 gap below lifted header = %.1f, want %.1f", alphaSess0Drag.Y-alphaHeaderDrag.Y, expectedHeaderToChild)
	}
	if !(alphaSess0Drag.Y < alphaSess1Drag.Y && alphaSess1Drag.Y < alphaSess2Drag.Y) {
		t.Fatalf("lifted child sessions out of order: Ys=(%.1f, %.1f, %.1f)", alphaSess0Drag.Y, alphaSess1Drag.Y, alphaSess2Drag.Y)
	}

	// 2. Verify displaced neighbor Group Beta rows shifted into the visible
	//    upper viewport are actually mounted and visible.
	betaVisibleInViewport := 0
	totalMountedTreeItems := 0
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleTreeItem {
			continue
		}
		totalMountedTreeItems++
		if strings.HasPrefix(info.Name, "Beta Sess") && info.Bounds.Y+info.Bounds.H > 0 && info.Bounds.Y < 200 {
			betaVisibleInViewport++
		}
	}
	if betaVisibleInViewport < 3 {
		t.Fatalf("expected displaced Group Beta sessions mounted in upper viewport, got %d (scroll.Y()=%.1f)", betaVisibleInViewport, scroll.Y())
	}

	// 3. Total mounted tree items must remain strictly viewport-bounded out of 202 total rows.
	if totalMountedTreeItems > 90 {
		t.Fatalf("mounted tree items = %d out of 202 total rows; expected viewport-bounded count (<= 90)", totalMountedTreeItems)
	}

	// Release commits the project reorder cleanly.
	tt.Release(ui.Point{X: alphaHeader.X + 40, Y: 200})
	tt.Frame()
	if movedID != "gp-1" || movedTo != 1 || projects[0].ID != "gp-2" || projects[1].ID != "gp-1" {
		t.Fatalf("long-distance virtual project drop = (%q, %d), order=[%s %s]", movedID, movedTo, projects[0].ID, projects[1].ID)
	}
}

func TestWorkspaceTreeReleaseCommitRevalidationGuards(t *testing.T) {
	t.Run("same-frame backing slice mutation aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		arm, mutated := false, false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			route := ui.Column().Style(s.Width(s.Fill))
			route.Children(func() {
				sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
					Label:            "Mutate Guard",
					ShowWorktrees:    true,
					ReduceMotion:     true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
			route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				if arm {
					arm = false
					mutated = true
					projects[0].Worktrees[0].Sessions[2].ID = "s-replaced"

				}
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		arm = true
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !mutated || moves != 0 {
			t.Fatalf("mutated=%v moves=%d, want true / 0", mutated, moves)
		}
	})

	t.Run("group collapse on release pass aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		arm, collapsed := false, false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			route := ui.Column().Style(s.Width(s.Fill))
			route.Children(func() {
				sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
					Label:            "Collapse Guard",
					ShowWorktrees:    true,
					ReduceMotion:     true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
			route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				if arm {
					arm = false
					collapsed = true
					projects[0].Worktrees[0].Expanded = false

				}
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		arm = true
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !collapsed || moves != 0 {
			t.Fatalf("collapsed=%v moves=%d, want true / 0", collapsed, moves)
		}
	})

	t.Run("late Hidden after WorkspaceTree returns aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		hideTree := false
		moves, builds := 0, 0
		var data hostChanges
		tt := testkit.New(t, func() {
			builds++
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			tree := sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
				data.track()
				return projects, sidebar.WorkspaceTreeOptions{
					Label:            "Hidden Guard",
					ShowWorktrees:    true,
					ReduceMotion:     true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}
			}).Style(s.Width(260)).Style(s.Height(420))
			tree.Hidden(func() bool { data.track(); return hideTree })
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		hideTree = true
		data.publish()
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if moves != 0 {
			t.Fatalf("late Hidden(true) still delivered reorder (%d)", moves)
		}
		idle := builds
		tt.Advance(100 * time.Millisecond)
		if builds != idle {
			t.Fatalf("unexpected idle builds after hidden abort: %d", builds-idle)
		}
	})

	t.Run("same-frame OnChange backing slice mutation aborts delivery", func(t *testing.T) {
		projects := reorderSampleProjects()
		var guard ui.Element
		mutated := false
		moves := 0
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				// Earlier sibling control whose OnChange mutates the backing slice on the release pass.
				guard = ui.Box().Key("early-onchange-guard").Style(s.Width(1), s.Height(1))
				guard.OnChange(func() {
					mutated = true
					projects[0].Worktrees[0].Sessions[1].ID = "s-swapped"
				})
				sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
					Label:            "OnChange Mutate Guard",
					ShowWorktrees:    true,
					ReduceMotion:     true,
					OnReorderSession: func(string, string, string, int) { moves++ },
				}).Style(s.Width(260)).Style(s.Height(420))
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 440), testkit.WithReduceMotion(true)).Tester
		tt.Frame()

		s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
		s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
		tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
		tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		guard.SetChanged()
		tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
		tt.Frame()
		if !mutated || moves != 0 {
			t.Fatalf("OnChange mutated=%v moves=%d, want true / 0", mutated, moves)
		}
	})

	t.Run("same-length sibling replacement skips stale settle and glow", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			replacement []sidebar.WorkspaceSession
			wantAtIdx   int
		}{
			{
				name: "moved-index-with-replaced-sibling",
				replacement: []sidebar.WorkspaceSession{
					{ID: "s-new-1", Title: "New One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					{ID: "s-a3", Title: "Alpha Three", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					{ID: "s-a1", Title: "Alpha One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				},
				wantAtIdx: 2,
			},
			{
				name: "original-index-with-replaced-sibling",
				replacement: []sidebar.WorkspaceSession{
					{ID: "s-a1", Title: "Alpha One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					{ID: "s-new-1", Title: "New One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
					{ID: "s-new-2", Title: "New Two", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
				},
				wantAtIdx: 0,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				projects := reorderSampleProjects()
				var capturedTok theme.Tokens
				moves := 0
				tt := testkit.New(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					capturedTok = *theme.TokensOf().Peek()
					sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
						Label:         "Replace Guard",
						ShowWorktrees: true,
						OnReorderSession: func(_, _, _ string, _ int) {
							moves++
							projects[0].Worktrees[0].Sessions = slices.Clone(tc.replacement)
						},
					}).Style(s.Width(260)).Style(s.Height(420))
				}, testkit.WithoutTheme(), testkit.WithSize(280, 440)).Tester
				tt.Frame()

				s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
				s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
				wantY := s1Rest.Y
				if tc.wantAtIdx == 2 {
					wantY = s3Rest.Y
				}
				tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
				tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
				tt.Advance(240 * time.Millisecond)
				tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
				tt.Frame()
				if moves != 1 {
					t.Fatalf("expected callback once, got %d", moves)
				}
				// Alpha One must land directly at its resting slot with no stale
				// settle offset and no Selection.Mark drop glow border.
				s1Now := treeItemBoundsByPrefix(t, tt, "Alpha One")
				if absFloat32(s1Now.Y-wantY) > 0.5 {
					t.Fatalf("same-length replacement seeded stale settle offset: Y=%.1f, want %.1f", s1Now.Y, wantY)
				}
				img := tt.Image()
				glowHits := 0
				for y := int(s1Now.Y) - 1; y <= int(s1Now.Y)+1; y++ {
					for x := int(s1Now.X) + 16; x < int(s1Now.X+s1Now.W)-16; x++ {
						if colorCloseRGBA(img.RGBAAt(x, y), capturedTok.Selection.Mark, 24) {
							glowHits++
						}
					}
				}
				if glowHits != 0 {
					t.Fatalf("same-length replacement unexpectedly painted %d drop glow pixels", glowHits)
				}
			})
		}
	})
}

func TestWorkspaceTreeDragIdentityScopedByParentContainer(t *testing.T) {
	for _, tc := range []struct {
		name          string
		showWorktrees bool
		extraSessions int
	}{
		{name: "standard-3level", showWorktrees: true},
		{name: "standard-flattened", showWorktrees: false},
		{name: "virtual-3level", showWorktrees: true, extraSessions: 55},
	} {
		t.Run(tc.name, func(t *testing.T) {
			extra := make([]sidebar.WorkspaceSession, tc.extraSessions)
			for i := range extra {
				extra[i] = sidebar.WorkspaceSession{
					ID:     fmt.Sprintf("pad-%02d", i),
					Title:  fmt.Sprintf("Pad Session %02d", i),
					Status: status.SessionStatusOptions{Tone: status.SessionIdle},
				}
			}
			projects := []sidebar.WorkspaceProject{
				{
					ID: "p-dup", Label: "Shared IDs", Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID: "wt-one", Branch: "branch-one", Primary: true, Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-shared", Title: "One Shared", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
								{ID: "s-one-2", Title: "One Second", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
							},
						},
						{
							ID: "wt-two", Branch: "branch-two", Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-shared", Title: "Two Shared", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
								{ID: "s-two-2", Title: "Two Second", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
							},
						},
						{
							ID: "", Branch: "empty-id-branch", Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s-ambig-1", Title: "Ambig One", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
								{ID: "s-ambig-2", Title: "Ambig Two", Status: status.SessionStatusOptions{Tone: status.SessionIdle}},
							},
						},
					},
				},
			}
			if len(extra) > 0 {
				projects = append(projects, sidebar.WorkspaceProject{
					ID: "p-pad", Label: "Padding Repo", Expanded: true, Sessions: extra,
				})
			}

			var events []string
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
					Label:         "Container Scoped",
					ShowWorktrees: tc.showWorktrees,
					ReduceMotion:  true,
					OnReorderSession: func(projID, wtID, sessID string, to int) {
						events = append(events, fmt.Sprintf("%s/%s/%s->%d", projID, wtID, sessID, to))
						for pi := range projects {
							if projects[pi].ID != projID {
								continue
							}
							for wi := range projects[pi].Worktrees {
								if projects[pi].Worktrees[wi].ID != wtID {
									continue
								}
								for si := range projects[pi].Worktrees[wi].Sessions {
									if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
										projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
										return
									}
								}
							}
						}
					},
				}).Style(s.Width(280)).Style(s.Height(520))
			}, testkit.WithoutTheme(), testkit.WithSize(300, 560), testkit.WithReduceMotion(true)).Tester
			tt.Frame()

			// Drag s-shared in wt-one: must not be overwritten by wt-two's s-shared.
			oneShared := treeItemBoundsByPrefix(t, tt, "One Shared")
			oneSecond := treeItemBoundsByPrefix(t, tt, "One Second")
			tt.Press(ui.Point{X: oneShared.X + 40, Y: oneShared.Y + oneShared.H/2}, 0)
			tt.MoveTo(ui.Point{X: oneShared.X + 40, Y: oneSecond.Y + oneSecond.H - 4})
			tt.Release(ui.Point{X: oneShared.X + 40, Y: oneSecond.Y + oneSecond.H - 4})
			tt.Frame()

			if !slices.Equal(events, []string{"p-dup/wt-one/s-shared->1"}) {
				t.Fatalf("wt-one drag events = %v, want [p-dup/wt-one/s-shared->1]", events)
			}
			if projects[0].Worktrees[0].Sessions[1].ID != "s-shared" || projects[0].Worktrees[1].Sessions[0].ID != "s-shared" {
				t.Fatalf("unexpected orders after wt-one drag: wt1=%+v wt2=%+v",
					projects[0].Worktrees[0].Sessions, projects[0].Worktrees[1].Sessions)
			}

			// Drag s-shared in wt-two independently.
			twoShared := treeItemBoundsByPrefix(t, tt, "Two Shared")
			twoSecond := treeItemBoundsByPrefix(t, tt, "Two Second")
			tt.Press(ui.Point{X: twoShared.X + 40, Y: twoShared.Y + twoShared.H/2}, 0)
			tt.MoveTo(ui.Point{X: twoShared.X + 40, Y: twoSecond.Y + twoSecond.H - 4})
			tt.Release(ui.Point{X: twoShared.X + 40, Y: twoSecond.Y + twoSecond.H - 4})
			tt.Frame()

			if !slices.Equal(events, []string{"p-dup/wt-one/s-shared->1", "p-dup/wt-two/s-shared->1"}) {
				t.Fatalf("wt-two drag events = %v", events)
			}
			if projects[0].Worktrees[1].Sessions[1].ID != "s-shared" {
				t.Fatalf("wt-two did not reorder s-shared: %+v", projects[0].Worktrees[1].Sessions)
			}

			// Sessions inside an empty-ID worktree must not be draggable or alias direct sessions.
			ambig1 := treeItemBoundsByPrefix(t, tt, "Ambig One")
			ambig2 := treeItemBoundsByPrefix(t, tt, "Ambig Two")
			tt.Press(ui.Point{X: ambig1.X + 40, Y: ambig1.Y + ambig1.H/2}, 0)
			tt.MoveTo(ui.Point{X: ambig1.X + 40, Y: ambig2.Y + ambig2.H - 4})
			if tt.Cursor() == s.CursorGrabbing {
				t.Fatal("session inside empty-ID worktree entered grabbing state")
			}
			tt.Release(ui.Point{X: ambig1.X + 40, Y: ambig2.Y + ambig2.H - 4})
			tt.Frame()
			if len(events) != 2 {
				t.Fatalf("empty-ID worktree session unexpectedly emitted reorder: %v", events)
			}
		})
	}
}

func TestWorkspaceTreeLargeSiblingDragBoundedAllocations(t *testing.T) {
	measure := func(peerCount int) (idleBytesPerFrame, dragBytesPerStep uint64) {
		t.Helper()
		sessions := make([]sidebar.WorkspaceSession, peerCount)
		for i := range sessions {
			sessions[i] = sidebar.WorkspaceSession{
				ID:     fmt.Sprintf("peer-%04d", i),
				Title:  fmt.Sprintf("Peer Session %04d", i),
				Status: status.SessionStatusOptions{Tone: status.SessionIdle},
			}
		}
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p-huge", Label: "Huge Repo", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{ID: "wt-huge", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
				},
			},
		}
		scroll := ui.NewScrollState()
		var movedID string
		var movedTo int

		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
				Label:         "Huge Virtual Tree",
				ShowWorktrees: true,
				ReduceMotion:  true,
				Scroll:        scroll,
				OnReorderSession: func(projID, wtID, sessID string, to int) {
					movedID, movedTo = sessID, to
					if projID == "p-huge" && wtID == "wt-huge" {
						for i := range projects[0].Worktrees[0].Sessions {
							if projects[0].Worktrees[0].Sessions[i].ID == sessID {
								projects[0].Worktrees[0].Sessions = moveSliceAt(projects[0].Worktrees[0].Sessions, i, to)
								return
							}
						}
					}
				},
			}).Style(s.Width(260)).Style(s.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(280, 380), testkit.WithReduceMotion(true)).Tester
		tt.Frame()
		tt.Frame()

		var idleBefore, idleAfter runtime.MemStats
		const idleFrames = 20
		runtime.GC()
		runtime.ReadMemStats(&idleBefore)
		for range idleFrames {
			tt.Frame()
		}
		runtime.ReadMemStats(&idleAfter)
		idleBytesPerFrame = (idleAfter.TotalAlloc - idleBefore.TotalAlloc) / idleFrames

		s0 := treeItemBoundsByPrefix(t, tt, "Peer Session 0000")
		s3 := treeItemBoundsByPrefix(t, tt, "Peer Session 0003")
		tt.Press(ui.Point{X: s0.X + 40, Y: s0.Y + s0.H/2}, 0)
		tt.MoveTo(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H/2})
		tt.Frame()

		var before, after runtime.MemStats
		const dragSteps = 20
		runtime.GC()
		runtime.ReadMemStats(&before)
		for i := range dragSteps {
			y := s3.Y + s3.H/2 + float32(i%2)*4
			tt.MoveTo(ui.Point{X: s0.X + 40, Y: y})
		}
		runtime.ReadMemStats(&after)
		dragBytesPerStep = (after.TotalAlloc - before.TotalAlloc) / dragSteps

		tt.Release(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H/2})
		tt.Frame()
		if movedID != "peer-0000" || movedTo != 3 || projects[0].Worktrees[0].Sessions[3].ID != "peer-0000" {
			t.Fatalf("peerCount=%d drag drop = (%q, %d), idx3=%q", peerCount, movedID, movedTo, projects[0].Worktrees[0].Sessions[3].ID)
		}
		return idleBytesPerFrame, dragBytesPerStep
	}

	smallIdle, smallDrag := measure(200)
	largeIdle, largeDrag := measure(2500)
	t.Logf("virtual tree allocs: 200 peers (idle=%d B, drag=%d B) vs 2,500 peers (idle=%d B, drag=%d B)",
		smallIdle, smallDrag, largeIdle, largeDrag)

	// With idle collection skipped, uniform pitch math, in-place snapshot
	// verification, and reused scratch buffers, both idle and active drag
	// allocations stay viewport-bounded rather than scaling with 2,500 peers.
	if largeIdle > 24*1024 {
		t.Fatalf("2,500-sibling idle frame allocated %d B/frame, want <= 24576 B/frame", largeIdle)
	}
	if largeDrag > 48*1024 {
		t.Fatalf("2,500-sibling drag allocated %d B/step, want <= 49152 B/step", largeDrag)
	}
	if smallDrag > 0 && float64(largeDrag)/float64(smallDrag) > 1.5 {
		t.Fatalf("drag allocations scaled with peer count: 200=%d B/step, 2500=%d B/step", smallDrag, largeDrag)
	}
}

func TestWorkspaceTreeReorderCallbackDispatchesAfterBuildOutsidePaintAndHandlesRejection(t *testing.T) {
	projects := reorderSampleProjects()
	acceptMove := false
	inBuild := false
	inPaint := false
	ranInBuild := false
	ranInPaint := false
	var calls []string

	tt := testkit.New(t, func() {
		inBuild = true
		defer func() { inBuild = false }()
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		tree := sidebar.WorkspaceTree(projects, sidebar.WorkspaceTreeOptions{
			Label:         "Action Phase Dispatch",
			ShowWorktrees: true,
			ReduceMotion:  true,
			OnReorderSession: func(projID, wtID, sessID string, to int) {
				if inBuild {
					ranInBuild = true
				}
				if inPaint {
					ranInPaint = true
				}
				calls = append(calls, fmt.Sprintf("S:%s->%d", sessID, to))
				if !acceptMove {
					return
				}
				for pi := range projects {
					if projects[pi].ID != projID {
						continue
					}
					for wi := range projects[pi].Worktrees {
						if projects[pi].Worktrees[wi].ID != wtID {
							continue
						}
						for si := range projects[pi].Worktrees[wi].Sessions {
							if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
								projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
								return
							}
						}
					}
				}
			},
			OnReorderProject: func(projID string, to int) {
				if inBuild {
					ranInBuild = true
				}
				if inPaint {
					ranInPaint = true
				}
				calls = append(calls, fmt.Sprintf("P:%s->%d", projID, to))
				if !acceptMove {
					return
				}
				for pi := range projects {
					if projects[pi].ID == projID {
						projects = moveSliceAt(projects, pi, to)
						return
					}
				}
			},
		}).Style(s.Width(280)).Style(s.Height(520))
		tree.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Host rejection: callback runs in post-build action phase (neither mid-build nor inside DrawOver) strictly once.
	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if ranInPaint {
		t.Fatal("OnReorderSession ran inside DrawOver paint stack")
	}
	if ranInBuild {
		t.Fatal("OnReorderSession ran mid-build before chained tree/ancestor modifiers finished")
	}
	if len(calls) != 1 || calls[0] != "S:s-a1->2" {
		t.Fatalf("host-rejected reorder calls = %v, want single [S:s-a1->2]", calls)
	}
	if projects[0].Worktrees[0].Sessions[0].ID != "s-a1" {
		t.Fatalf("rejected move mutated order unexpectedly: %s", projects[0].Worktrees[0].Sessions[0].ID)
	}

	// 2. Accepted top-level project move: callback runs in post-build action phase strictly once,
	// and subsequent frames do not re-fire it.
	acceptMove = true
	calls = nil
	alpha := treeItemBoundsByPrefix(t, tt, "Alpha")
	notes := treeItemBoundsByPrefix(t, tt, "Notes")
	tt.Press(ui.Point{X: alpha.X + 40, Y: alpha.Y + alpha.H/2}, 0)
	tt.MoveTo(ui.Point{X: alpha.X + 40, Y: notes.Y + notes.H - 4})
	tt.Release(ui.Point{X: alpha.X + 40, Y: notes.Y + notes.H - 4})
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if ranInPaint {
		t.Fatal("OnReorderProject ran inside DrawOver paint stack")
	}
	if ranInBuild {
		t.Fatal("OnReorderProject ran mid-build before chained tree/ancestor modifiers finished")
	}
	if len(calls) != 1 || calls[0] != "P:p-alpha->2" {
		t.Fatalf("accepted project reorder calls = %v, want single [P:p-alpha->2]", calls)
	}
	if projects[2].ID != "p-alpha" {
		t.Fatalf("expected p-alpha at index 2, got %q", projects[2].ID)
	}
}

func TestWorkspaceTreeDispatchFrameLateDisableAbortsAndDoesNotReplayOnRecovery(t *testing.T) {
	for _, disableAncestor := range []bool{false, true} {
		name := "late-tree-disabled-on-dispatch-frame"
		if disableAncestor {
			name = "late-ancestor-disabled-on-dispatch-frame"
		}
		t.Run(name, func(t *testing.T) {
			projects := reorderSampleProjects()
			disabled := ui.NewSignal(false)
			moves := 0

			var data hostChanges
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				host := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
				host.Children(func() {
					tree := sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
						data.track()
						return projects, sidebar.WorkspaceTreeOptions{
							Label:            "Dispatch Disable Guard",
							ShowWorktrees:    true,
							ReduceMotion:     true,
							OnReorderSession: func(string, string, string, int) { moves++ },
						}
					}).Style(s.Width(280)).Style(s.Height(520))
					if !disableAncestor {
						tree.Disabled(disabled)
					}
				})
				if disableAncestor {
					host.Disabled(disabled)
				}
			}, testkit.WithoutTheme(), testkit.WithSize(320, 560), testkit.WithReduceMotion(true)).Tester
			tt.Frame()

			s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
			s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
			tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
			tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
			// Disable after the release pass and before the scheduled delivery.
			tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 4})
			disabled.Set(true)
			tt.Frame()
			if moves != 0 {
				t.Fatalf("dispatch-frame late Disabled(true) still delivered reorder (%d)", moves)
			}

			// Re-enabling on subsequent frames must not replay the retired commit.
			disabled.Set(false)

			tt.Frame()
			tt.Frame()
			if moves != 0 {
				t.Fatalf("re-enabling tree replayed retired reorder (%d)", moves)
			}
		})
	}
}
