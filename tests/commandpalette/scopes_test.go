package commandpalette_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleScopedItems() []commandpalette.Item {
	return []commandpalette.Item{
		{ID: "act-new", Label: "New session", Group: "Actions", Scope: "actions", Icon: icons.Plus(), Shortcut: []string{"Ctrl", "N"}},
		{ID: "act-open", Label: "Open folder", Group: "Actions", Scope: "actions", Icon: icons.Folder()},
		{ID: "sess-1", Label: "Fix scroll clip", Group: "Sessions", Scope: "sessions", Icon: icons.MessageSquare(), Meta: "studio-app"},
		{ID: "sess-2", Label: "Audit contrast", Group: "Sessions", Scope: "sessions", Icon: icons.MessageSquare(), Meta: "studio-app"},
		{ID: "file-1", Label: "palette.go", Group: "Files", Scope: "files", Icon: icons.FileText(), Meta: "ui/commandpalette"},
	}
}

func sampleScopes() []commandpalette.Scope {
	return []commandpalette.Scope{
		{ID: "", Label: "All"},
		{ID: "sessions", Label: "Sessions"},
		{ID: "actions", Label: "Actions"},
		{ID: "files", Label: "Files"},
	}
}

func TestPaletteScopesFilterPointerFocusAndReset(t *testing.T) {
	var s commandpalette.State
	var chosen []string
	var scopeChanges []string
	items := sampleScopedItems()
	scopes := sampleScopes()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Button(c, "Open").OnClick(func() { s.Open = true })
		commandpalette.Palette(c, &s, items, commandpalette.Options{
			Title:         "Search",
			Scopes:        scopes,
			OnScopeChange: func(id string) { scopeChanges = append(scopeChanges, id) },
			OnChoose:      func(id string) { chosen = append(chosen, id) },
		})
	}, 800, 640)

	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Search") {
		t.Fatal("editor did not receive initial focus")
	}
	// All scope shows items from every category; record dialog height & footer tab Y to assert fixed geometry.
	if !tt.HasText("New session") || !tt.HasText("Fix scroll clip") || !tt.HasText("palette.go") {
		t.Fatal("All scope missing items across categories")
	}
	dlgAll, ok := tt.AccessByRole(ui.RoleDialog, "Search")
	if !ok {
		t.Fatal("missing Search dialog")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Sessions")
	if !ok {
		t.Fatal("missing Sessions scope tab")
	}
	allH, allTabY := dlgAll.Bounds.H, tab.Bounds.Y

	// Clicking Sessions scope pill narrows items, keeps dialog height and footer Y locked, fires OnScopeChange once, and keeps editor focus.
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	tt.Frame()
	if s.Scope != "sessions" || len(scopeChanges) != 1 || scopeChanges[0] != "sessions" {
		t.Fatalf("after clicking Sessions: scope=%q changes=%v", s.Scope, scopeChanges)
	}
	if !tt.Focused("Search") {
		t.Fatal("clicking scope pill stole focus from search editor")
	}
	if tt.HasText("New session") || tt.HasText("palette.go") || !tt.HasText("Fix scroll clip") {
		t.Fatal("Sessions scope did not filter items to sessions only")
	}
	dlgSess, _ := tt.AccessByRole(ui.RoleDialog, "Search")
	tabSess, _ := tt.AccessByRole(ui.RoleTab, "Sessions")
	if math.Abs(float64(dlgSess.Bounds.H-allH)) > 0.5 || math.Abs(float64(tabSess.Bounds.Y-allTabY)) > 0.5 {
		t.Fatalf("scoped palette height/footer moved between All (h=%.1f y=%.1f) and Sessions (h=%.1f y=%.1f)",
			allH, allTabY, dlgSess.Bounds.H, tabSess.Bounds.Y)
	}

	// Empty query match must also keep the exact same fixed dialog height and footer Y.
	s.Query = "no-matching-entry"
	tt.Frame()
	dlgEmpty, _ := tt.AccessByRole(ui.RoleDialog, "Search")
	tabEmpty, _ := tt.AccessByRole(ui.RoleTab, "Sessions")
	if math.Abs(float64(dlgEmpty.Bounds.H-allH)) > 0.5 || math.Abs(float64(tabEmpty.Bounds.Y-allTabY)) > 0.5 {
		t.Fatalf("scoped palette height/footer moved in empty state: got (h=%.1f y=%.1f), want (h=%.1f y=%.1f)",
			dlgEmpty.Bounds.H, tabEmpty.Bounds.Y, allH, allTabY)
	}
	s.Query = ""
	tt.Frame()

	// Re-clicking active Sessions pill does not fire duplicate OnScopeChange.
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	tt.Frame()
	if len(scopeChanges) != 1 {
		t.Fatalf("re-clicking active scope fired OnScopeChange again: %v", scopeChanges)
	}

	// Typing narrows within the active scope; Enter confirms the first match in that scope.
	tt.Type("Audit")
	tt.Frame()
	if tt.HasText("Fix scroll clip") || !tt.HasText("Audit contrast") {
		t.Fatal("query did not filter within active Sessions scope")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if s.Open || len(chosen) != 1 || chosen[0] != "sess-2" {
		t.Fatalf("Enter in scoped palette: open=%v chosen=%v", s.Open, chosen)
	}
	if !tt.Focused("Open") {
		t.Fatal("confirming scoped choice did not return focus to opener")
	}
	// Scope survives dismissal just like Query.
	if s.Scope != "sessions" {
		t.Fatalf("Scope did not survive dismissal: got %q, want sessions", s.Scope)
	}
}

func TestPaletteScopesKeyboardNavigationAndDisabledSkip(t *testing.T) {
	s := commandpalette.State{Open: true}
	var scopeChanges []string
	scopes := []commandpalette.Scope{
		{ID: "", Label: "All"},
		{ID: "sessions", Label: "Sessions"},
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "actions", Label: "Actions"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		commandpalette.Palette(c, &s, sampleScopedItems(), commandpalette.Options{
			Title:         "Search",
			Scopes:        scopes,
			OnScopeChange: func(id string) { scopeChanges = append(scopeChanges, id) },
		})
	}, 800, 640)

	// Tab from editor lands directly on the active All scope tab (single Tab stop for the scope bar).
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("All") {
		t.Fatal("Tab from editor did not focus active All scope tab")
	}

	// Right arrow moves All -> Sessions -> (skips Disabled) -> Actions -> Home/End.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if s.Scope != "sessions" || !tt.Focused("Sessions") {
		t.Fatalf("1st Right: scope=%q focused=%v", s.Scope, tt.Focused("Sessions"))
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if s.Scope != "actions" || !tt.Focused("Actions") {
		t.Fatalf("2nd Right did not skip disabled scope: scope=%q focused=%v", s.Scope, tt.Focused("Actions"))
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if s.Scope != "" || !tt.Focused("All") {
		t.Fatalf("Home did not jump to first enabled scope: scope=%q focused=%v", s.Scope, tt.Focused("All"))
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if s.Scope != "actions" || !tt.Focused("Actions") {
		t.Fatalf("End did not jump to last enabled scope: scope=%q focused=%v", s.Scope, tt.Focused("Actions"))
	}
	// Tab wraps back to the search editor (single Tab stop for the entire scope bar).
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Search") {
		t.Fatal("Tab from scope bar did not wrap back to search editor")
	}
	if len(scopeChanges) != 4 {
		t.Fatalf("scopeChanges = %v, want 4 transitions", scopeChanges)
	}
}

func TestPaletteScopesEdgeCasesHostFilteredAndAppearances(t *testing.T) {
	// Duplicate IDs, blank labels, and stale/disabled State.Scope resolve safely without mutating State.Scope.
	s := commandpalette.State{Open: true, Scope: "missing"}
	var searchQueries []string
	var hostScopeChanges []string
	hostFiltered := false
	mode := theme.AppearanceBlack

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		commandpalette.Palette(c, &s, sampleScopedItems(), commandpalette.Options{
			Title:        "Search",
			HostFiltered: hostFiltered,
			Scopes: []commandpalette.Scope{
				{ID: "blank", Label: "   "},
				{ID: "empty", Label: "Empty"},
				{ID: "empty", Label: "Duplicate Empty"},
				{ID: "sessions", Label: "Sessions"},
			},
			OnScopeChange: func(id string) { hostScopeChanges = append(hostScopeChanges, id) },
			OnSearch:      func(q string) { searchQueries = append(searchQueries, q) },
		})
	}, 320, 520)

	// Stale s.Scope ("missing") falls back to first enabled scope ("empty"), showing empty state while keeping scope bar clickable.
	if s.Scope != "missing" {
		t.Fatalf("fallback mutated caller State.Scope to %q", s.Scope)
	}
	if tt.HasText("Duplicate Empty") {
		t.Fatal("duplicate Scope.ID was not deduplicated")
	}
	if tt.HasText("New session") || tt.HasText("Fix scroll clip") {
		t.Fatal("fallback empty scope leaked items from other scopes")
	}

	// Render across Light, Dark, and OLED cleanly even at 320px width.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		tt.Frame()
	}

	// Clicking Sessions from empty state restores matching rows immediately.
	sessTab, ok := tt.AccessByRole(ui.RoleTab, "Sessions")
	if !ok {
		t.Fatal("Sessions scope tab missing in empty state")
	}
	tt.ClickAt(sessTab.Bounds.X+sessTab.Bounds.W/2, sessTab.Bounds.Y+sessTab.Bounds.H/2)
	tt.Frame()
	if s.Scope != "sessions" || !tt.HasText("Fix scroll clip") {
		t.Fatalf("clicking Sessions from empty state failed: scope=%q", s.Scope)
	}

	// HostFiltered: true preserves all host-supplied items regardless of Item.Scope.
	hostFiltered = true
	tt.Frame()
	if !tt.HasText("New session") || !tt.HasText("Fix scroll clip") {
		t.Fatal("HostFiltered: true unexpectedly filtered items by Scope")
	}
	if len(hostScopeChanges) != 1 || hostScopeChanges[0] != "sessions" {
		t.Fatalf("hostScopeChanges = %v, want [sessions]", hostScopeChanges)
	}

	// With OnSearch configured, Tab still hands off to host search.
	s.Query = "clip"
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if s.Open || len(searchQueries) != 1 || searchQueries[0] != "clip" {
		t.Fatalf("Tab search handoff broken with Scopes: open=%v queries=%v", s.Open, searchQueries)
	}
}
