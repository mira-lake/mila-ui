package sidebar_test

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkspaceHotPathsSteadyStateZeroAllocs(t *testing.T) {
	projects := sampleFilterProjects()
	prefs := sidebar.WorkspacePrefs{
		HiddenProjects: map[string]bool{"other-project": true},
	}
	var filterState sidebar.WorkspaceFilterState

	// Warm pass-through state before measuring steady-state allocations.
	_, _ = filterState.FilterProjects(projects, sidebar.WorkspacePrefs{})

	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(50, fn); allocs != 0 {
			t.Errorf("%s allocated %v times per run, want 0", name, allocs)
		}
	}

	checkZero("AttentionCount", func() {
		if got := sidebar.AttentionCount(projects); got != 3 {
			t.Fatalf("AttentionCount = %d, want 3", got)
		}
	})
	checkZero("HasUnreadSessions", func() {
		if !sidebar.HasUnreadSessions(projects) {
			t.Fatal("HasUnreadSessions = false, want true")
		}
	})
	checkZero("WorkspacePrefs.HiddenProjectCount+ActiveViewFilterCount+HasActiveFilters", func() {
		_ = prefs.HiddenProjectCount(projects)
		_ = prefs.ActiveViewFilterCount(projects)
		_ = prefs.HasActiveFilters(projects)
	})
	checkZero("WorkspaceFilterState.FilterProjects pass-through", func() {
		vis, filtering := filterState.FilterProjects(projects, sidebar.WorkspacePrefs{})
		if filtering || len(vis) != len(projects) {
			t.Fatalf("pass-through = (%d, %v)", len(vis), filtering)
		}
	})
}

func TestWorkspacePrefsJSONAndCloneParity(t *testing.T) {
	// Public WorkspacePrefs zero value marshals to "{}" and tolerates unknown
	// fields, invalid enums, and legacy persisted hidden_projects keys.
	rawZero, err := json.Marshal(sidebar.WorkspacePrefs{})
	if err != nil || string(rawZero) != "{}" {
		t.Fatalf("json.Marshal(zero) = (%s, %v), want ({}, nil)", rawZero, err)
	}
	var decoded sidebar.WorkspacePrefs
	if err := json.Unmarshal([]byte(`{"sort":"bogus","unknown_future_field":123,"hidden_projects":{"":true,"p-false":false,"p1":true}}`), &decoded); err != nil {
		t.Fatalf("json.Unmarshal valid with unknown fields: %v", err)
	}
	if decoded.Sort != "bogus" || decoded.EffectiveSort() != sidebar.WorkspaceSortRecent {
		t.Fatalf("decoded Sort=%q EffectiveSort=%q", decoded.Sort, decoded.EffectiveSort())
	}
	if decoded.IsProjectVisible("") || decoded.IsProjectVisible("p1") || !decoded.IsProjectVisible("p2") {
		t.Fatalf("persisted HiddenProjects visibility mismatch: %+v", decoded.HiddenProjects)
	}
	if err := json.Unmarshal([]byte(`{invalid`), &decoded); err == nil {
		t.Fatal("expected error for malformed JSON")
	}

	p := sidebar.WorkspacePrefs{
		ExcludedStatuses: make([]string, 0, 64),
		ExcludedRuntimes: make([]string, 0, 32),
		HiddenProjects:   map[string]bool{"": true, "p-false": false},
	}
	cloned := p.Clone()
	if cloned.ExcludedStatuses != nil || cap(cloned.ExcludedStatuses) != 0 {
		t.Fatalf("Clone retained ExcludedStatuses backing array: cap=%d", cap(cloned.ExcludedStatuses))
	}
	if cloned.ExcludedRuntimes != nil || cap(cloned.ExcludedRuntimes) != 0 {
		t.Fatalf("Clone retained ExcludedRuntimes backing array: cap=%d", cap(cloned.ExcludedRuntimes))
	}
	if len(cloned.HiddenProjects) != 1 || !cloned.HiddenProjects[""] {
		t.Fatalf("Clone did not preserve persisted empty-ID hidden entry and drop false: %v", cloned.HiddenProjects)
	}
	if sidebar.SessionNeedsAttention(sidebar.WorkspaceSession{
		ID:      "exiting",
		Exiting: true,
		Status:  status.SessionStatusOptions{Tone: status.SessionError, Unread: true},
	}) {
		t.Fatal("exiting session should not need attention")
	}
}

func TestFilterProjectsWorktreeOverrideIsolationAndInsertionSafety(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "proj-a", Label: "Alpha",
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "main", Branch: "main", Sessions: []sidebar.WorkspaceSession{{ID: "sa", Title: "deploy fix", Status: status.SessionStatusOptions{Tone: status.SessionRunning}}}},
			},
		},
		{
			ID: "proj-b", Label: "Beta",
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "main", Branch: "main", Sessions: []sidebar.WorkspaceSession{{ID: "sb", Title: "deploy fix", Status: status.SessionStatusOptions{Tone: status.SessionRunning}}}},
			},
		},
	}
	var st sidebar.WorkspaceFilterState
	st.SearchQuery = "deploy"
	vis1, filtering := st.FilterProjects(projects, sidebar.WorkspacePrefs{})
	if !filtering || len(vis1) != 2 {
		t.Fatalf("FilterProjects = (%d, %v), want (2, true)", len(vis1), filtering)
	}
	if vis1[0].Worktrees[0].Open == vis1[1].Worktrees[0].Open {
		t.Fatal("same worktree ID across two projects shared one disclosure pointer")
	}
	*vis1[0].Worktrees[0].Open = false
	vis2, _ := st.FilterProjects(projects, sidebar.WorkspacePrefs{})
	if *vis2[0].Worktrees[0].Open || !*vis2[1].Worktrees[0].Open {
		t.Fatalf("collapsing proj-a/main affected proj-b/main: a=%v b=%v", *vis2[0].Worktrees[0].Open, *vis2[1].Worktrees[0].Open)
	}
	// Display-only toggles preserve manual collapse under the same search query.
	visDisp, _ := st.FilterProjects(projects, sidebar.WorkspacePrefs{HideHibernated: true, HideEmptyWorktrees: true})
	if *visDisp[0].Worktrees[0].Open || !*visDisp[1].Worktrees[0].Open {
		t.Fatalf("display-only toggle reset manual collapse: a=%v b=%v", *visDisp[0].Worktrees[0].Open, *visDisp[1].Worktrees[0].Open)
	}

	// Inserting a row before an empty-ID project must not transfer its collapse state.
	anon := []sidebar.WorkspaceProject{
		{ID: "", Label: "Anon1", Sessions: []sidebar.WorkspaceSession{{ID: "s1", Title: "deploy", Status: status.SessionStatusOptions{Tone: status.SessionRunning}}}},
	}
	var anonSt sidebar.WorkspaceFilterState
	anonSt.SearchQuery = "deploy"
	a1, _ := anonSt.FilterProjects(anon, sidebar.WorkspacePrefs{})
	*a1[0].Open = false
	anonPrepended := []sidebar.WorkspaceProject{
		{ID: "", Label: "Inserted", Sessions: []sidebar.WorkspaceSession{{ID: "s0", Title: "deploy", Status: status.SessionStatusOptions{Tone: status.SessionRunning}}}},
		anon[0],
	}
	a2, _ := anonSt.FilterProjects(anonPrepended, sidebar.WorkspacePrefs{})
	if !*a2[0].Open {
		t.Fatal("inserting row before empty-ID project inherited old collapse state")
	}
}

func TestArchivedDuplicateFirstNilIconAndHiddenValidation(t *testing.T) {
	entries := []sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha session", ProjectID: "p1", ProjectLabel: "Alpha", ProviderIcon: nil, ArchivedAtLabel: "1h ago", ArchivedAtOrder: 30},
		{ID: "s1", Title: "Duplicate with icon", ProjectID: "p1", ProjectLabel: "Alpha", ProviderIcon: icons.Terminal(), ArchivedAtLabel: "2h ago", ArchivedAtOrder: 20},
		{ID: "s2", Title: "Hidden target", ProjectID: "p2", ProjectLabel: "Beta", ProviderIcon: nil, ArchivedAtLabel: "3h ago", ArchivedAtOrder: 10},
	}
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)
	var deleted []string
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.ArchivedSessionsViewFunc(&st, func() ([]sidebar.ArchivedSession, sidebar.ArchivedSessionsOptions) {
			data.track()
			return entries, sidebar.ArchivedSessionsOptions{
				ReduceMotion: true,
				OnDelete:     func(ids []string) { defer data.refresh(); deleted = append(deleted, ids...) },
			}
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640)).Tester

	if err := tt.Click("批量管理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("选择 Alpha session"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("选择 Hidden target"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("彻底删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 2 条已归档会话？"); !ok {
		t.Fatal("expected bulk delete dialog covering both duplicate-first-nil-icon and second entries")
	}

	// Filtering out s2 hides it from visible rows while it remains live in
	// entries; the pending dialog must remain valid against the single snapshot.
	st.Query = "Alpha"
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 2 条已归档会话？"); !ok {
		t.Fatal("bulk delete dialog closed when a live target was merely hidden by search query")
	}

	// Mutating the winning first duplicate's ProviderIcon from nil to non-nil must invalidate the pending dialog.
	entries = []sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha session", ProjectID: "p1", ProjectLabel: "Alpha", ProviderIcon: icons.Terminal(), ArchivedAtLabel: "1h ago", ArchivedAtOrder: 30},
		{ID: "s1", Title: "Duplicate with icon", ProjectID: "p1", ProjectLabel: "Alpha", ProviderIcon: icons.Terminal(), ArchivedAtLabel: "2h ago", ArchivedAtOrder: 20},
		{ID: "s2", Title: "Hidden target", ProjectID: "p2", ProjectLabel: "Beta", ProviderIcon: nil, ArchivedAtLabel: "3h ago", ArchivedAtOrder: 10},
	}
	data.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 2 条已归档会话？"); ok {
		t.Fatal("bulk delete dialog remained open after winning nil-icon entry changed ProviderIcon")
	}
	if len(deleted) != 0 {
		t.Fatalf("unexpected delete callback: %v", deleted)
	}
}
