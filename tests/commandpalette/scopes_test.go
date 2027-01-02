package commandpalette_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Button("Open").OnClick(func() { s.Open.Set(true) })
		commandpalette.Palette(&s, items, commandpalette.Options{
			Title:         prop.Str("Search"),
			Scopes:        func() []commandpalette.Scope { return scopes },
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
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()
	if s.Scope.Peek() != "sessions" || len(scopeChanges) != 1 || scopeChanges[0] != "sessions" {
		t.Fatalf("after clicking Sessions: scope=%q changes=%v", s.Scope.Peek(), scopeChanges)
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
	s.Query.Set("no-matching-entry")
	tt.Frame()
	dlgEmpty, _ := tt.AccessByRole(ui.RoleDialog, "Search")
	tabEmpty, _ := tt.AccessByRole(ui.RoleTab, "Sessions")
	if math.Abs(float64(dlgEmpty.Bounds.H-allH)) > 0.5 || math.Abs(float64(tabEmpty.Bounds.Y-allTabY)) > 0.5 {
		t.Fatalf("scoped palette height/footer moved in empty state: got (h=%.1f y=%.1f), want (h=%.1f y=%.1f)",
			dlgEmpty.Bounds.H, tabEmpty.Bounds.Y, allH, allTabY)
	}
	s.Query.Set("")
	tt.Frame()

	// Re-clicking active Sessions pill does not fire duplicate OnScopeChange.
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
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
	if s.Open.Peek() || len(chosen) != 1 || chosen[0] != "sess-2" {
		t.Fatalf("Enter in scoped palette: open=%v chosen=%v", s.Open.Peek(), chosen)
	}
	if !tt.Focused("Open") {
		t.Fatal("confirming scoped choice did not return focus to opener")
	}
	// Scope survives dismissal just like Query.
	if s.Scope.Peek() != "sessions" {
		t.Fatalf("Scope did not survive dismissal: got %q, want sessions", s.Scope.Peek())
	}
}

func TestPaletteScopesKeyboardNavigationAndDisabledSkip(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	var scopeChanges []string
	scopes := []commandpalette.Scope{
		{ID: "", Label: "All"},
		{ID: "sessions", Label: "Sessions"},
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "actions", Label: "Actions"},
	}

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		commandpalette.Palette(&s, sampleScopedItems(), commandpalette.Options{
			Title:         prop.Str("Search"),
			Scopes:        func() []commandpalette.Scope { return scopes },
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
	if s.Scope.Peek() != "sessions" || !tt.Focused("Sessions") {
		t.Fatalf("1st Right: scope=%q focused=%v", s.Scope.Peek(), tt.Focused("Sessions"))
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if s.Scope.Peek() != "actions" || !tt.Focused("Actions") {
		t.Fatalf("2nd Right did not skip disabled scope: scope=%q focused=%v", s.Scope.Peek(), tt.Focused("Actions"))
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if s.Scope.Peek() != "" || !tt.Focused("All") {
		t.Fatalf("Home did not jump to first enabled scope: scope=%q focused=%v", s.Scope.Peek(), tt.Focused("All"))
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if s.Scope.Peek() != "actions" || !tt.Focused("Actions") {
		t.Fatalf("End did not jump to last enabled scope: scope=%q focused=%v", s.Scope.Peek(), tt.Focused("Actions"))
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
	s := commandpalette.State{Open: ui.NewSignal(true), Scope: ui.NewSignal("missing")}
	var searchQueries []string
	var hostScopeChanges []string
	hostFiltered := ui.NewSignal(false)
	mode := ui.NewSignal(theme.AppearanceBlack)

	tt := tester(t, func() {
		theme.Adopt(mode)
		commandpalette.Palette(&s, sampleScopedItems(), commandpalette.Options{
			Title:        prop.Str("Search"),
			HostFiltered: hostFiltered.Get,
			Scopes: func() []commandpalette.Scope {
				return []commandpalette.Scope{
					{ID: "blank", Label: "   "},
					{ID: "empty", Label: "Empty"},
					{ID: "empty", Label: "Duplicate Empty"},
					{ID: "sessions", Label: "Sessions"},
				}
			},
			OnScopeChange: func(id string) { hostScopeChanges = append(hostScopeChanges, id) },
			OnSearch:      func(q string) { searchQueries = append(searchQueries, q) },
		})
	}, 320, 520)

	// Stale s.Scope.Peek() ("missing") falls back to first enabled scope ("empty"), showing empty state while keeping scope bar clickable.
	if s.Scope.Peek() != "missing" {
		t.Fatalf("fallback mutated caller State.Scope to %q", s.Scope.Peek())
	}
	if tt.HasText("Duplicate Empty") {
		t.Fatal("duplicate Scope.ID was not deduplicated")
	}
	if tt.HasText("New session") || tt.HasText("Fix scroll clip") {
		t.Fatal("fallback empty scope leaked items from other scopes")
	}

	// Render across Light, Dark, and OLED cleanly even at 320px width.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
	}

	// Clicking Sessions from empty state restores matching rows immediately.
	sessTab, ok := tt.AccessByRole(ui.RoleTab, "Sessions")
	if !ok {
		t.Fatal("Sessions scope tab missing in empty state")
	}
	tt.ClickAt(ui.Point{X: sessTab.Bounds.X + sessTab.Bounds.W/2, Y: sessTab.Bounds.Y + sessTab.Bounds.H/2})
	tt.Frame()
	if s.Scope.Peek() != "sessions" || !tt.HasText("Fix scroll clip") {
		t.Fatalf("clicking Sessions from empty state failed: scope=%q", s.Scope.Peek())
	}

	// HostFiltered: true preserves all host-supplied items regardless of Item.Scope.
	hostFiltered.Set(true)
	tt.Frame()
	if !tt.HasText("New session") || !tt.HasText("Fix scroll clip") {
		t.Fatal("HostFiltered: true unexpectedly filtered items by Scope")
	}
	if len(hostScopeChanges) != 1 || hostScopeChanges[0] != "sessions" {
		t.Fatalf("hostScopeChanges = %v, want [sessions]", hostScopeChanges)
	}

	// With OnSearch configured, Tab still hands off to host search.
	s.Query.Set("clip")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if s.Open.Peek() || len(searchQueries) != 1 || searchQueries[0] != "clip" {
		t.Fatalf("Tab search handoff broken with Scopes: open=%v queries=%v", s.Open.Peek(), searchQueries)
	}
}

func TestActivateFallbackScope(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	s.Scope.Set("sessions")
	scopes := ui.NewSignalFunc(sampleScopes(), nil)
	got := ""
	tt := tester(t, func() {
		commandpalette.Palette(s, sampleScopedItems(), commandpalette.Options{Scopes: scopes.Get, HostFiltered: prop.True, OnScopeChange: func(id string) { got = id }})
	}, 800, 600)
	scopes.Set(sampleScopes()[2:])
	tt.Frame()
	if got != "" || s.Scope.Peek() != "sessions" {
		t.Fatal("automatic fallback wrote state")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Actions")
	if !ok {
		t.Fatal("missing fallback")
	}
	tt.ClickAt(tab.Bounds.Center())
	if got != "actions" || s.Scope.Peek() != got {
		t.Fatalf("state %q callback %q", s.Scope.Peek(), got)
	}
}

func TestPaletteScopesCoexistWithHostKeysAndEmptyAllID(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	hostClicks := 0
	var scopeChanges []string
	scopes := []commandpalette.Scope{
		{ID: "", Label: "All"},
		{ID: "appearance", Label: "Appearance"},
		{ID: "actions", Label: "Actions"},
	}
	items := []commandpalette.Item{
		{ID: "theme-dark", Label: "Dark Mode", Scope: "appearance"},
		{ID: "act-run", Label: "Run Task", Scope: "actions"},
	}

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Button("Host Appearance").Key("appearance").OnClick(func() { hostClicks++ })
		commandpalette.Palette(&s, items, commandpalette.Options{
			Title:         prop.Str("Search"),
			Scopes:        func() []commandpalette.Scope { return scopes },
			OnScopeChange: func(id string) { scopeChanges = append(scopeChanges, id) },
		})
	}, 800, 640)

	allTab, ok := tt.AccessByRole(ui.RoleTab, "All")
	if !ok {
		t.Fatal("missing All scope tab")
	}
	appTab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance scope tab")
	}
	if allTab.ID == appTab.ID {
		t.Fatalf("All and Appearance scope tabs collided on ID %d", allTab.ID)
	}
	tt.ClickAt(appTab.Bounds.Center())
	tt.Frame()
	if s.Scope.Peek() != "appearance" || len(scopeChanges) != 1 || scopeChanges[0] != "appearance" {
		t.Fatalf("clicking Appearance scope failed: scope=%q changes=%v", s.Scope.Peek(), scopeChanges)
	}
	if hostClicks != 0 {
		t.Fatalf("clicking palette Appearance scope triggered host control: clicks=%d", hostClicks)
	}
	if !tt.HasText("Dark Mode") || tt.HasText("Run Task") {
		t.Fatal("Appearance scope did not filter items cleanly")
	}
	tt.ClickAt(allTab.Bounds.Center())
	tt.Frame()
	if s.Scope.Peek() != "" || !tt.HasText("Run Task") || !tt.HasText("Dark Mode") {
		t.Fatalf("returning to All scope failed: scope=%q", s.Scope.Peek())
	}
}
