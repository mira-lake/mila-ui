package sidebar_test

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
						{ID: "s-a1", Title: "Alpha One", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
						{ID: "s-a2", Title: "Alpha Two", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Running}},
						{ID: "s-a3", Title: "Alpha Three", ProviderIcon: icons.Bot(), Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/drag", Primary: false, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-f1", Title: "Feat One", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
						{ID: "s-f2", Title: "Feat Two", ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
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
						{ID: "s-b1", Title: "Beta One", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
			},
		},
		{
			ID: "p-notes", Label: "Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-n1", Title: "Note One", ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
				{ID: "s-n2", Title: "Note Two", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
				{ID: "s-n3", Title: "Note Three", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle}},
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
		ui.DynamicOn(func() bool { data.track(); return showWorktrees }, func(sw bool) {
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:             prop.Str("Workspace"),
				ShowWorktrees:     sw,
				OnSelectWorktree:  func(_, wtID string) { defer data.refresh(); selectedWorktrees = append(selectedWorktrees, wtID) },
				OnSelectSession:   func(_, _, sessID string) { defer data.refresh(); selectedSessions = append(selectedSessions, sessID) },
				OnReorderProject:  applyProjectMove,
				OnReorderWorktree: applyWorktreeMove,
				OnReorderSession:  applySessionMove,
			}).Style(s.Width(280)).Style(s.Height(720))
		})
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
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:             prop.Str("Workspace"),
			ShowWorktrees:     true,
			DisableReorder:    func() bool { data.track(); return disableReorder },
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
					ObjectID:    prop.Str(sess.ID),
					ContextOnly: true,
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{
							{ID: "rename", Label: "Rename"},
						}
					},
				}, row)
			},
		}).Disabled(func() bool { data.track(); return treeDisabled }).Style(s.Width(280)).Style(s.Height(720))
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
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:            prop.Str("Workspace"),
			ShowWorktrees:    true,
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
			var widthChange hostChanges
			width := float32(220)
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				capturedTok = *theme.TokensOf().Peek()
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					Label:            prop.Str("Workspace"),
					ShowWorktrees:    true,
					OnReorderSession: func(string, string, string, int) {},
				}).Style(s.Width(func() float32 { widthChange.track(); return width })).Style(s.Height(420))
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
			width = 260
			widthChange.publish()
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
				railX0 = int(liftedS1.X+liftedS1.W) - 10
				railX1 = int(liftedS1.X+liftedS1.W) - 4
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

func TestWorkspaceGroupLandingAcrossUnequalHeights(t *testing.T) {
	projects := workspaceBenchmarkProjects(9)
	for i := range projects {
		if i%2 == 1 {
			projects[i].Expanded = true
			projects[i].Sessions = []sidebar.WorkspaceSession{{ID: fmt.Sprint(i), Title: "Child", Status: sidebar.SessionStatus{Tone: session.Idle}}}
		}
	}
	var got int
	f := workspaceFixture{projects: projects}
	tt := f.mount(t, sidebar.WorkspaceTreeOptions{OnReorderProject: func(_ string, to int) { got = to }})
	tops := make([]float32, len(projects))
	for i, p := range projects {
		tops[i] = treeItemBoundsByPrefix(t, tt, p.Label).Y
	}
	for _, from := range []int{1, 4, 7} {
		for to := range projects {
			if to == from {
				continue
			}
			// A downward move aligns the bottom edges. The origin and destination
			// have the same gap to their next siblings.
			p := workspaceCenter(treeItemBoundsByPrefix(t, tt, projects[from].Label))
			drop := p
			drop.Y += tops[to] - tops[from]
			if to > from {
				height := func(i int) float32 {
					if i+1 < len(tops) {
						return tops[i+1] - tops[i]
					}
					return tops[1] - tops[0]
				}
				drop.Y += height(to) - height(from)
			}
			got = -1
			tt.Press(p, 0)
			tt.MoveTo(drop)
			tt.Release(drop)
			tt.Frame()
			tt.Frame()
			if got != to {
				t.Fatalf("move %d to %d landed at %d", from, to, got)
			}
		}
	}
}
