package sidebar_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestRevealSessionOnlyRelaxesConflictingFilters(t *testing.T) {
	row := sidebar.WorkspaceSession{ID: "target", Title: "notes", Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Idle}}
	projects := []sidebar.WorkspaceProject{{ID: "p", Worktrees: []sidebar.WorkspaceWorktree{{ID: "w", Branch: "dev", Sessions: []sidebar.WorkspaceSession{row}}}}}
	state := sidebar.WorkspaceFilterState{SearchOpen: true, SearchQuery: "wrong"}
	prefs := sidebar.WorkspacePrefs{
		SectionCollapsed: true, AttentionOnly: true, Sort: sidebar.WorkspaceSortName,
		ExcludedStatuses: []string{sidebar.WorkspaceStatusIdle, sidebar.WorkspaceStatusRunning},
		ExcludedRuntimes: []string{sidebar.WorkspaceRuntimeCLI}, WorkersFilter: sidebar.WorkspaceWorkersWith,
		UnreadFilter: sidebar.WorkspaceUnreadOnly, HideHibernated: true, HideWorktreeNodes: true,
		HiddenProjects: map[string]bool{"p": true, "other": true},
	}
	if !state.RevealSession(&prefs, &projects[0], &projects[0].Worktrees[0], row) {
		t.Fatal("expected a preference change")
	}
	if prefs.IsProjectVisible("other") || prefs.IsStatusIncluded(sidebar.WorkspaceStatusRunning) || !prefs.HideHibernated ||
		!prefs.HideWorktreeNodes || prefs.Sort != sidebar.WorkspaceSortName {
		t.Fatalf("unrelated preferences changed: %+v", prefs)
	}
	if !projects[0].Expanded || !projects[0].Worktrees[0].Expanded || prefs.SectionCollapsed || state.SearchOpen || state.SearchQuery != "" {
		t.Fatal("session still obstructed")
	}
	state.SearchOpen, state.SearchQuery = true, "NOTES"
	visible, _ := state.FilterProjects(projects, prefs)
	if len(visible) != 1 || len(visible[0].Worktrees) != 1 || len(visible[0].Worktrees[0].Sessions) != 1 {
		t.Fatalf("missing search hit: %v", visible)
	}
	*visible[0].Open = false
	*visible[0].Worktrees[0].Open = false
	if state.RevealSession(&prefs, &projects[0], &projects[0].Worktrees[0], row) || !state.SearchOpen || state.SearchQuery != "NOTES" {
		t.Fatal("matching preferences or search were reset")
	}
	visible, _ = state.FilterProjects(projects, prefs)
	if !*visible[0].Open || !*visible[0].Worktrees[0].Open {
		t.Fatal("temporary disclosure still collapsed")
	}
}
