package sidebar_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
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

func TestWorkspacePrefsZeroValueJSONAndRoundTrip(t *testing.T) {
	var zero sidebar.WorkspacePrefs
	raw, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("json.Marshal(WorkspacePrefs{}): %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero WorkspacePrefs JSON = %s, want {}", raw)
	}

	if got := zero.EffectiveSort(); got != sidebar.WorkspaceSortRecent {
		t.Fatalf("zero EffectiveSort = %q, want %q", got, sidebar.WorkspaceSortRecent)
	}
	if !zero.ShowWorktrees() || !zero.ShowWorktreeGuides() || !zero.ShowWorktreeNodes() ||
		!zero.ShowWorkerBadges() || !zero.ShowRuntimeTag() || !zero.HoverEnabled() || !zero.RevealHighlight() {
		t.Fatal("zero WorkspacePrefs did not default all display toggles to true")
	}
	if !zero.IsStatusIncluded(sidebar.WorkspaceStatusRunning) ||
		!zero.IsStatusIncluded(sidebar.WorkspaceStatusWaiting) ||
		!zero.IsStatusIncluded(sidebar.WorkspaceStatusIdle) ||
		!zero.IsStatusIncluded(sidebar.WorkspaceStatusHibernated) ||
		!zero.IsRuntimeIncluded(sidebar.WorkspaceRuntimeAgent) ||
		!zero.IsRuntimeIncluded(sidebar.WorkspaceRuntimeCLI) ||
		!zero.IsProjectVisible("any-proj") {
		t.Fatal("zero WorkspacePrefs did not include all statuses, runtimes, and projects")
	}

	// Full lossless JSON round-trip preserves excluded facets, hidden projects,
	// display flags, manual sort, and collapsed section without resetting facets.
	var want sidebar.WorkspacePrefs
	want.Sort = sidebar.WorkspaceSortManual
	want.AttentionOnly = true
	want.HideHibernated = true
	want.HideEmptyWorktrees = true
	want.SetStatusIncluded(sidebar.WorkspaceStatusIdle, false)
	want.SetStatusIncluded(sidebar.WorkspaceStatusHibernated, false)
	want.SetRuntimeIncluded(sidebar.WorkspaceRuntimeCLI, false)
	want.UnreadFilter = sidebar.WorkspaceUnreadOnly
	want.WorkersFilter = sidebar.WorkspaceWorkersWith
	want.SetProjectVisible("p-notes", false)
	want.HideWorktrees = true
	want.HideWorktreeGuides = true
	want.HideWorktreeNodes = true
	want.HideWorkerBadges = true
	want.HideRuntimeTag = true
	want.DisableHoverCard = true
	want.DisableReveal = true
	want.SectionCollapsed = true

	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(populated): %v", err)
	}
	var got sidebar.WorkspacePrefs
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("json.Unmarshal(populated): %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip mismatch:\n got: %+v\nwant: %+v", got, want)
	}

	// Filtering with unmarshaled prefs immediately enforces restored exclusions.
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	restored := got
	restored.AttentionOnly = false
	restored.UnreadFilter = sidebar.WorkspaceUnreadAll
	restored.WorkersFilter = sidebar.WorkspaceWorkersAll
	restored.HideHibernated = false
	restored.HideWorktrees = false
	vis, filtering := st.FilterProjects(projects, restored)
	if !filtering || len(vis) != 1 || vis[0].ID != "p-main" {
		t.Fatalf("restored prefs did not enforce hidden project p-notes: filtering=%v vis=%+v", filtering, vis)
	}
	for _, wt := range vis[0].Worktrees {
		for _, sess := range wt.Sessions {
			if sess.Runtime == session.RuntimeCLI || sess.Status.Tone == session.Idle {
				t.Fatalf("restored prefs leaked excluded session %q (runtime=%q tone=%q)", sess.ID, sess.Runtime, sess.Status.Tone)
			}
		}
	}

	// Partial legacy JSON restores omitted fields at factory defaults.
	var partial sidebar.WorkspacePrefs
	if err := json.Unmarshal([]byte(`{"sort":"name","excluded_statuses":["hibernated"]}`), &partial); err != nil {
		t.Fatalf("unmarshal partial JSON: %v", err)
	}
	if partial.EffectiveSort() != sidebar.WorkspaceSortName ||
		partial.IsStatusIncluded(sidebar.WorkspaceStatusHibernated) ||
		!partial.IsStatusIncluded(sidebar.WorkspaceStatusRunning) ||
		!partial.ShowWorktrees() || !partial.HoverEnabled() {
		t.Fatalf("partial JSON did not preserve defaults: %+v", partial)
	}

	// Re-including excluded facets and showing hidden projects normalizes back to "{}".
	partial.Sort = ""
	partial.SetStatusIncluded(sidebar.WorkspaceStatusHibernated, true)
	partial.SetRuntimeIncluded(sidebar.WorkspaceRuntimeCLI, false)
	partial.SetRuntimeIncluded(sidebar.WorkspaceRuntimeCLI, true)
	partial.SetProjectVisible("p-notes", false)
	partial.SetProjectVisible("p-notes", true)
	backToZero, err := json.Marshal(partial)
	if err != nil {
		t.Fatalf("marshal normalized prefs: %v", err)
	}
	if string(backToZero) != "{}" {
		t.Fatalf("normalized WorkspacePrefs JSON = %s, want {}", backToZero)
	}

	// Clone deep-copies slices/maps and drops false entries from HiddenProjects.
	orig := sidebar.WorkspacePrefs{
		ExcludedStatuses: []string{sidebar.WorkspaceStatusIdle},
		ExcludedRuntimes: []string{sidebar.WorkspaceRuntimeCLI},
		HiddenProjects:   map[string]bool{"p-main": true, "p-false": false},
	}
	cloned := orig.Clone()
	if _, hasFalse := cloned.HiddenProjects["p-false"]; hasFalse || len(cloned.HiddenProjects) != 1 {
		t.Fatalf("Clone did not strip false HiddenProjects entries: %+v", cloned.HiddenProjects)
	}
	cloned.ExcludedStatuses[0] = sidebar.WorkspaceStatusRunning
	cloned.ExcludedRuntimes[0] = sidebar.WorkspaceRuntimeAgent
	cloned.HiddenProjects["p-extra"] = true
	if orig.ExcludedStatuses[0] != sidebar.WorkspaceStatusIdle ||
		orig.ExcludedRuntimes[0] != sidebar.WorkspaceRuntimeCLI ||
		orig.HiddenProjects["p-extra"] {
		t.Fatalf("mutating Clone aliased original prefs: orig=%+v", orig)
	}

	// Clearing filters keeps the chosen projects and the display settings.
	cf := want.Clone()
	cf.ClearFilters()
	if cf.IsProjectVisible("p-notes") || cf.ActiveViewFilterCount(projects) != 0 {
		t.Fatalf("project visibility was cleared or counted as a filter: %+v", cf)
	}
	if cf.HasActiveFilters(projects) {
		t.Fatalf("HasActiveFilters still true after ClearFilters: %+v", cf)
	}
	if cf.Sort != sidebar.WorkspaceSortManual || !cf.HideWorktrees || !cf.DisableHoverCard || !cf.SectionCollapsed {
		t.Fatalf("ClearFilters clobbered sort, display toggles, or SectionCollapsed: %+v", cf)
	}

	// ResetView resets sort, display toggles, and view filters while preserving AttentionOnly and SectionCollapsed.
	rv := want.Clone()
	rv.ResetView()
	if rv.EffectiveSort() != sidebar.WorkspaceSortRecent || !rv.ShowWorktrees() || !rv.HoverEnabled() || !rv.RevealHighlight() {
		t.Fatalf("ResetView did not restore defaults: %+v", rv)
	}
	if rv.ActiveViewFilterCount(projects) != 0 || !rv.IsProjectVisible("p-notes") {
		t.Fatalf("ResetView left active view filters: %+v", rv)
	}
	if !rv.AttentionOnly || !rv.SectionCollapsed {
		t.Fatalf("ResetView clobbered AttentionOnly or SectionCollapsed: %+v", rv)
	}

	// SwitchToManualSort returns true on transition from default/recent/name/status and false when already manual.
	var sm sidebar.WorkspacePrefs
	if !sm.SwitchToManualSort() || sm.Sort != sidebar.WorkspaceSortManual {
		t.Fatalf("SwitchToManualSort from zero = %q, want manual", sm.Sort)
	}
	if sm.SwitchToManualSort() {
		t.Fatal("SwitchToManualSort when already manual returned true")
	}
}

func TestWorkspaceSectionBarOnPrefsChangeCoversAllMutations(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	var snapshots []sidebar.WorkspacePrefs

	var host *ui.Context
	var layout hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		host = ui.Current()
		ui.Column().Style(s.Width(300), s.Height(540)).Children(func() {
			ui.Dynamic(func() {
				layout.track()
				sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
					Prefs: &prefs,
					OnPrefsChange: func(next sidebar.WorkspacePrefs) {
						snapshots = append(snapshots, next)
					},
					Collapsible: true,
					DisplayControls: sidebar.WorkspaceDisplayControls{
						Worktrees:       true,
						WorktreeGuides:  true,
						WorktreeNodes:   true,
						WorkerBadges:    true,
						RuntimeTag:      true,
						HoverCard:       true,
						RevealHighlight: true,
					},
				})
			})
			ui.Show(func() bool {
				st.Track()
				vis, filtering := st.FilterProjects(projects, prefs)
				return filtering && len(vis) == 0
			}, func() {
				sidebar.WorkspaceEmptyFilterFooter(&st, sidebar.WorkspaceEmptyFilterOptions{
					Prefs: &prefs,
					OnPrefsChange: func(next sidebar.WorkspacePrefs) {
						snapshots = append(snapshots, next)
					},
				})
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(960, 620), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()

	lastSnap := func() sidebar.WorkspacePrefs {
		t.Helper()
		if len(snapshots) == 0 {
			t.Fatal("expected at least one OnPrefsChange callback")
		}
		return snapshots[len(snapshots)-1]
	}

	// 1. Collapsible section header toggles SectionCollapsed and notifies.
	before := len(snapshots)
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("click collapsible Projects header: %v", err)
	}
	tt.Frame()
	if len(snapshots) != before+1 || !prefs.SectionCollapsed || !lastSnap().SectionCollapsed {
		t.Fatalf("collapse toggle: count=%d prefs=%v snap=%v", len(snapshots)-before, prefs.SectionCollapsed, lastSnap().SectionCollapsed)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("re-expand collapsible Projects header: %v", err)
	}
	tt.Frame()
	if prefs.SectionCollapsed || lastSnap().SectionCollapsed {
		t.Fatal("second header click did not expand section")
	}

	// Open View and filter menu.
	viewBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "View and filter")
	if !ok {
		t.Fatal("missing View and filter menu button")
	}
	tt.ClickAt(ui.Point{X: viewBtn.Bounds.X + viewBtn.Bounds.W/2, Y: viewBtn.Bounds.Y + viewBtn.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)

	// 2. Sort submenu -> Name.
	sortEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Sort")
	if !ok {
		t.Fatal("missing Sort submenu item")
	}
	tt.MoveTo(ui.Point{X: sortEntry.Bounds.X + sortEntry.Bounds.W/2, Y: sortEntry.Bounds.Y + sortEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	nameItem, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Name")
	if !ok {
		t.Fatal("missing Name sort radio item")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: nameItem.Bounds.X + nameItem.Bounds.W/2, Y: nameItem.Bounds.Y + nameItem.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.Sort != sidebar.WorkspaceSortName || lastSnap().Sort != sidebar.WorkspaceSortName {
		t.Fatalf("sort change did not notify: count=%d sort=%q", len(snapshots)-before, prefs.Sort)
	}

	// 3. Filter -> Status -> uncheck Hibernated, then check clone isolation.
	filterEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Filter")
	if !ok {
		t.Fatal("missing Filter submenu item")
	}
	tt.MoveTo(ui.Point{X: filterEntry.Bounds.X + filterEntry.Bounds.W/2, Y: filterEntry.Bounds.Y + filterEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	statusEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Run status")
	if !ok {
		t.Fatal("missing Run status facet entry")
	}
	tt.MoveTo(ui.Point{X: statusEntry.Bounds.X + statusEntry.Bounds.W/2, Y: statusEntry.Bounds.Y + statusEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	hibOpt, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Hibernated")
	if !ok {
		t.Fatal("missing Hibernated checkbox")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: hibOpt.Bounds.X + hibOpt.Bounds.W/2, Y: hibOpt.Bounds.Y + hibOpt.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || !slices.Equal(lastSnap().ExcludedStatuses, []string{sidebar.WorkspaceStatusHibernated}) {
		t.Fatalf("status facet did not notify: count=%d excluded=%v", len(snapshots)-before, lastSnap().ExcludedStatuses)
	}
	// Mutating received snapshot must not alias live prefs.
	snapshots[len(snapshots)-1].ExcludedStatuses[0] = "tampered"
	if !slices.Equal(prefs.ExcludedStatuses, []string{sidebar.WorkspaceStatusHibernated}) {
		t.Fatalf("OnPrefsChange snapshot aliased live prefs: %v", prefs.ExcludedStatuses)
	}

	// 4. Filter -> Unread -> uncheck Read => UnreadFilter == "unread".
	unreadEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Unread")
	if !ok {
		t.Fatal("missing Unread facet entry")
	}
	tt.MoveTo(ui.Point{X: unreadEntry.Bounds.X + unreadEntry.Bounds.W/2, Y: unreadEntry.Bounds.Y + unreadEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	readOpt, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Read")
	if !ok {
		t.Fatal("missing Read checkbox")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: readOpt.Bounds.X + readOpt.Bounds.W/2, Y: readOpt.Bounds.Y + readOpt.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.UnreadFilter != sidebar.WorkspaceUnreadOnly || lastSnap().UnreadFilter != sidebar.WorkspaceUnreadOnly {
		t.Fatalf("unread facet did not switch to unread-only: count=%d unread=%q", len(snapshots)-before, prefs.UnreadFilter)
	}

	// 5. Filter -> Subagents -> uncheck No active subagents => WorkersFilter == "with".
	workersEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Subagents")
	if !ok {
		t.Fatal("missing Subagents facet entry")
	}
	tt.MoveTo(ui.Point{X: workersEntry.Bounds.X + workersEntry.Bounds.W/2, Y: workersEntry.Bounds.Y + workersEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	noneOpt, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "No active subagents")
	if !ok {
		t.Fatal("missing No active subagents checkbox")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: noneOpt.Bounds.X + noneOpt.Bounds.W/2, Y: noneOpt.Bounds.Y + noneOpt.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.WorkersFilter != sidebar.WorkspaceWorkersWith || lastSnap().WorkersFilter != sidebar.WorkspaceWorkersWith {
		t.Fatalf("workers facet did not switch to with-workers: count=%d workers=%q", len(snapshots)-before, prefs.WorkersFilter)
	}

	// 6. Visible projects submenu -> hide notes -> Show all.
	projEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Visible projects")
	if !ok {
		t.Fatal("missing Visible projects visibility submenu")
	}
	tt.MoveTo(ui.Point{X: projEntry.Bounds.X + projEntry.Bounds.W/2, Y: projEntry.Bounds.Y + projEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	notesToggle, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "notes")
	if !ok {
		t.Fatal("missing notes project visibility toggle")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: notesToggle.Bounds.X + notesToggle.Bounds.W/2, Y: notesToggle.Bounds.Y + notesToggle.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.IsProjectVisible("p-notes") || lastSnap().IsProjectVisible("p-notes") {
		t.Fatalf("project visibility toggle did not notify: count=%d visible=%v", len(snapshots)-before, prefs.IsProjectVisible("p-notes"))
	}
	showAllProj, ok := tt.AccessByRole(ui.RoleMenuItem, "Show all")
	if !ok {
		t.Fatal("missing Show all in Projects submenu")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: showAllProj.Bounds.X + showAllProj.Bounds.W/2, Y: showAllProj.Bounds.Y + showAllProj.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || !prefs.IsProjectVisible("p-notes") || !lastSnap().IsProjectVisible("p-notes") {
		t.Fatalf("Show all projects did not notify: count=%d visible=%v", len(snapshots)-before, prefs.IsProjectVisible("p-notes"))
	}

	// 7. Visibility submenu -> toggle Hover detail cards off, then top-level switches + Reset.
	visEntry, ok := tt.AccessByRole(ui.RoleMenuItem, "Visibility")
	if !ok {
		t.Fatal("missing Visibility submenu")
	}
	tt.MoveTo(ui.Point{X: visEntry.Bounds.X + visEntry.Bounds.W/2, Y: visEntry.Bounds.Y + visEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	hoverToggle, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Hover detail cards")
	if !ok {
		t.Fatal("missing Hover detail cards visibility toggle")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: hoverToggle.Bounds.X + hoverToggle.Bounds.W/2, Y: hoverToggle.Bounds.Y + hoverToggle.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.HoverEnabled() || lastSnap().HoverEnabled() {
		t.Fatalf("hover toggle did not notify: count=%d hover=%v", len(snapshots)-before, prefs.HoverEnabled())
	}

	// Close submenu back to root menu, toggle Show Worktree levels, then click Reset.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	wtSw, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Show Worktree levels")
	if !ok {
		t.Fatal("missing Show Worktree levels switch")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: wtSw.Bounds.X + wtSw.Bounds.W/2, Y: wtSw.Bounds.Y + wtSw.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.ShowWorktrees() || lastSnap().ShowWorktrees() {
		t.Fatalf("Show worktrees toggle did not notify: count=%d show=%v", len(snapshots)-before, prefs.ShowWorktrees())
	}

	resetItem, ok := tt.AccessByRole(ui.RoleMenuItem, "Reset")
	if !ok {
		t.Fatal("missing Reset menu header action")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: resetItem.Bounds.X + resetItem.Bounds.W/2, Y: resetItem.Bounds.Y + resetItem.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || !prefs.ShowWorktrees() || !prefs.HoverEnabled() || prefs.Sort != "" || prefs.ActiveViewFilterCount(projects) != 0 {
		t.Fatalf("Reset did not restore & notify: count=%d prefs=%+v", len(snapshots)-before, prefs)
	}

	// Close menu, apply a filter so active-filter bar appears, and verify Clear filters fires OnPrefsChange.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	prefs.SetProjectVisible("p-notes", false)
	host.Post(st.Invalidate)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear filters"); ok {
		t.Fatal("a hidden project alone should leave the filter strip closed")
	}
	prefs.HideHibernated = true
	host.Post(st.Invalidate)
	tt.Frame()
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear filters")
	if !ok {
		t.Fatal("missing active-filter Clear filters button")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.HideHibernated || lastSnap().HideHibernated {
		t.Fatalf("active-filter Clear filters did not notify: count=%d hideHib=%v", len(snapshots)-before, prefs.HideHibernated)
	}
	if prefs.IsProjectVisible("p-notes") || lastSnap().IsProjectVisible("p-notes") || tt.HasText("Clear filters") {
		t.Fatal("clearing a filter should preserve hidden projects in the view and saved preferences")
	}
	prefs.ShowAllProjects(projects)

	// EmptyFilterFooter clearing AttentionOnly also fires OnPrefsChange.
	prefs.AttentionOnly = true
	projects = []sidebar.WorkspaceProject{{
		ID: "p-idle", Label: "clean", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{{
			ID: "s-idle", Title: "Quiet", Status: sidebar.SessionStatus{Tone: session.Idle},
		}},
	}}
	layout.publish()
	host.Post(st.Invalidate)
	tt.Frame()
	showAllBtn, ok := tt.AccessByRole(ui.RoleButton, "Show all projects")
	if !ok {
		t.Fatal("missing Show all projects button in WorkspaceEmptyFilterFooter")
	}
	before = len(snapshots)
	tt.ClickAt(ui.Point{X: showAllBtn.Bounds.X + showAllBtn.Bounds.W/2, Y: showAllBtn.Bounds.Y + showAllBtn.Bounds.H/2})
	tt.Frame()
	if len(snapshots) != before+1 || prefs.AttentionOnly || lastSnap().AttentionOnly {
		t.Fatalf("empty footer Show all projects did not notify: count=%d attn=%v", len(snapshots)-before, prefs.AttentionOnly)
	}

	// Nil Prefs falls back to WorkspaceFilterState's internal copy and still fires OnPrefsChange.
	var fbState sidebar.WorkspaceFilterState
	var fbSnaps []sidebar.WorkspacePrefs
	ttFB := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceSectionBar(&fbState, projects, sidebar.WorkspaceSectionBarOptions{
			Collapsible: true,
			OnPrefsChange: func(next sidebar.WorkspacePrefs) {
				fbSnaps = append(fbSnaps, next)
			},
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 140), testkit.WithReduceMotion(true)).Tester
	ttFB.SetLocale("en")
	ttFB.Frame()
	if err := ttFB.Click("Projects"); err != nil {
		t.Fatalf("fallback collapse click: %v", err)
	}
	ttFB.Frame()
	if len(fbSnaps) != 1 || !fbSnaps[0].SectionCollapsed {
		t.Fatalf("nil-Prefs fallback OnPrefsChange = %+v, want [SectionCollapsed:true]", fbSnaps)
	}
}

func TestWorkspaceTreeOnProjectAndWorktreeTogglePointerAndKeyboard(t *testing.T) {
	t.Run("standard tree pointer, double-click rollback, and keyboard", func(t *testing.T) {
		projects := []sidebar.WorkspaceProject{
			{
				ID: "p-1", Label: "alpha", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "wt-1", Branch: "main", Primary: true, Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s-1", Title: "Main session", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
					{
						ID: "wt-empty", Branch: "chore/empty", Expanded: false,
					},
				},
			},
		}

		type projEv struct {
			id       string
			expanded bool
		}
		type wtEv struct {
			projID   string
			wtID     string
			expanded bool
		}
		var projEvents []projEv
		var wtEvents []wtEv
		selectWT := 0

		var data hostChanges
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("Workspace"),
				ShowWorktrees: true,
				OnSelectWorktree: func(_, _ string) {
					defer data.refresh()
					selectWT++
				},
				OnProjectToggle: func(projectID string, expanded bool) {
					projEvents = append(projEvents, projEv{id: projectID, expanded: expanded})
				},
				OnWorktreeToggle: func(projectID, worktreeID string, expanded bool) {
					wtEvents = append(wtEvents, wtEv{projID: projectID, wtID: worktreeID, expanded: expanded})
				},
			}).Style(s.Width(300)).Style(s.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		// Pointer click on project toggles collapse & expand.
		projRow, ok := tt.AccessByRole(ui.RoleTreeItem, "alpha")
		if !ok {
			t.Fatal("missing alpha project row")
		}
		tt.ClickAt(ui.Point{X: projRow.Bounds.X + 40, Y: projRow.Bounds.Y + projRow.Bounds.H/2})
		tt.Frame()
		tt.ClickAt(ui.Point{X: projRow.Bounds.X + 40, Y: projRow.Bounds.Y + projRow.Bounds.H/2})
		tt.Frame()
		wantProj := []projEv{{id: "p-1", expanded: false}, {id: "p-1", expanded: true}}
		if !slices.Equal(projEvents, wantProj) {
			t.Fatalf("pointer projEvents = %+v, want %+v", projEvents, wantProj)
		}

		// Keyboard Left/Right and Enter/Space on focused project fire OnProjectToggle.
		projEvents = nil
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		wantProjKey := []projEv{
			{id: "p-1", expanded: false},
			{id: "p-1", expanded: true},
			{id: "p-1", expanded: false},
			{id: "p-1", expanded: true},
		}
		if !slices.Equal(projEvents, wantProjKey) {
			t.Fatalf("keyboard projEvents = %+v, want %+v", projEvents, wantProjKey)
		}

		// Pointer click on non-empty worktree toggles collapse & expand.
		wtRow, ok := tt.AccessByRole(ui.RoleTreeItem, "main")
		if !ok {
			t.Fatal("missing main worktree row")
		}
		tt.ClickAt(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2})
		tt.Frame()
		tt.Advance(700 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2})
		tt.Frame()
		wantWT := []wtEv{
			{projID: "p-1", wtID: "wt-1", expanded: false},
			{projID: "p-1", wtID: "wt-1", expanded: true},
		}
		if !slices.Equal(wtEvents, wantWT) {
			t.Fatalf("pointer wtEvents = %+v, want %+v", wtEvents, wantWT)
		}

		// Double-click on worktree rolls back click #1 and notifies both transitions so host stays synced.
		wtEvents = nil
		tt.Advance(700 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2})
		tt.Advance(80 * time.Millisecond)
		tt.PressButton(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2}, 0, 2)
		tt.Release(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2})
		tt.Frame()
		wantWTDblClick := []wtEv{
			{projID: "p-1", wtID: "wt-1", expanded: false},
			{projID: "p-1", wtID: "wt-1", expanded: true},
		}
		if selectWT != 1 || !projects[0].Worktrees[0].Expanded {
			t.Fatalf("double-click state: selectWT=%d expanded=%v", selectWT, projects[0].Worktrees[0].Expanded)
		}
		if !slices.Equal(wtEvents, wantWTDblClick) {
			t.Fatalf("double-click wtEvents = %+v, want %+v", wtEvents, wantWTDblClick)
		}

		// Keyboard Left/Right and Enter/Space on focused worktree fire OnWorktreeToggle.
		wtEvents = nil
		tt.Advance(700 * time.Millisecond)
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tt.Advance(700 * time.Millisecond)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Advance(700 * time.Millisecond)
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		wantWTKey := []wtEv{
			{projID: "p-1", wtID: "wt-1", expanded: false},
			{projID: "p-1", wtID: "wt-1", expanded: true},
			{projID: "p-1", wtID: "wt-1", expanded: false},
			{projID: "p-1", wtID: "wt-1", expanded: true},
		}
		if !slices.Equal(wtEvents, wantWTKey) {
			t.Fatalf("keyboard wtEvents = %+v, want %+v", wtEvents, wantWTKey)
		}

		// Empty worktree never fires OnWorktreeToggle on pointer click or arrow keys.
		wtEvents = nil
		emptyRow, ok := tt.AccessByRole(ui.RoleTreeItem, "chore/empty")
		if !ok {
			t.Fatal("missing empty worktree row")
		}
		tt.ClickAt(ui.Point{X: emptyRow.Bounds.X + 40, Y: emptyRow.Bounds.Y + emptyRow.Bounds.H/2})
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if len(wtEvents) != 0 {
			t.Fatalf("empty worktree fired unexpected OnWorktreeToggle: %+v", wtEvents)
		}
	})

	t.Run("virtualized tree keyboard and pointer toggles", func(t *testing.T) {
		sessions := make([]sidebar.WorkspaceSession, 55)
		for i := range sessions {
			sessions[i] = sidebar.WorkspaceSession{
				ID:     fmt.Sprintf("vs-%02d", i),
				Title:  fmt.Sprintf("Session %02d", i),
				Status: sidebar.SessionStatus{Tone: session.Idle},
			}
		}
		projects := []sidebar.WorkspaceProject{
			{
				ID: "vp-1", Label: "v-alpha", Expanded: true,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "vwt-1", Branch: "main", Primary: true, Expanded: true,
						Sessions: sessions,
					},
				},
			},
		}
		var projEvents []string
		var wtEvents []string

		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Label:         prop.Str("VirtualWorkspace"),
				ShowWorktrees: true,
				OnProjectToggle: func(projectID string, expanded bool) {
					projEvents = append(projEvents, fmt.Sprintf("%s:%t", projectID, expanded))
				},
				OnWorktreeToggle: func(projectID, worktreeID string, expanded bool) {
					wtEvents = append(wtEvents, fmt.Sprintf("%s/%s:%t", projectID, worktreeID, expanded))
				},
			}).Style(s.Width(300)).Style(s.Height(320))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 340), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()

		// Focus worktree row via pointer click (collapses), then press Right to expand in virtual mode.
		wtRow, ok := tt.AccessByRole(ui.RoleTreeItem, "main")
		if !ok {
			t.Fatal("missing virtual main worktree row")
		}
		tt.ClickAt(ui.Point{X: wtRow.Bounds.X + 40, Y: wtRow.Bounds.Y + wtRow.Bounds.H/2})
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		wantWT := []string{"vp-1/vwt-1:false", "vp-1/vwt-1:true"}
		if !slices.Equal(wtEvents, wantWT) {
			t.Fatalf("virtual wtEvents = %v, want %v", wtEvents, wantWT)
		}

		// Move Up to project row, press Left to collapse, then Right to expand.
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		wantProj := []string{"vp-1:false", "vp-1:true"}
		if !slices.Equal(projEvents, wantProj) {
			t.Fatalf("virtual projEvents = %v, want %v", projEvents, wantProj)
		}
	})
}

func TestWorkspacePrefsNormalizeEmptyHiddenProjects(t *testing.T) {
	for name, normalize := range map[string]func(*sidebar.WorkspacePrefs, []sidebar.WorkspaceProject){
		"show":  (*sidebar.WorkspacePrefs).ShowAllProjects,
		"prune": (*sidebar.WorkspacePrefs).PruneHiddenProjects,
	} {
		t.Run(name, func(t *testing.T) {
			var p sidebar.WorkspacePrefs
			if err := json.Unmarshal([]byte(`{"hidden_projects":{}}`), &p); err != nil {
				t.Fatal(err)
			}
			normalize(&p, []sidebar.WorkspaceProject{{ID: "p"}})
			if p.HiddenProjects != nil {
				t.Errorf("HiddenProjects = %#v, want nil", p.HiddenProjects)
			}
			raw, err := json.Marshal(p)
			if err != nil || string(raw) != "{}" {
				t.Fatalf("normalized JSON = %s, err = %v", raw, err)
			}
		})
	}
}
