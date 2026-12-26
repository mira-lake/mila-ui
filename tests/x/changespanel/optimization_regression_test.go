package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelLazyMenusOpenAndDispatchActions(t *testing.T) {
	var state changespanel.State
	prefs := changespanel.Prefs{}
	var selectedScope changespanel.Scope
	prefsChanges := 0

	data := changespanel.Data{
		Scope:     changespanel.ScopeUncommitted,
		BaseLabel: "main",
		Files: []changespanel.File{
			{
				Path:    "pkg/app/main.go",
				Kind:    changespanel.FileModified,
				Added:   12,
				Deleted: 4,
				OldText: "package app\nfunc old() {}\n",
				NewText: "package app\nfunc next() {}\n",
			},
			{
				Path:    "pkg/app/main_test.go",
				Kind:    changespanel.FileModified,
				IsTest:  true,
				Added:   6,
				Deleted: 1,
				OldText: "package app\n",
				NewText: "package app\n// test\n",
			},
		},
	}
	opts := changespanel.Options{
		Prefs: &prefs,
		Width: 760,
		OnScopeChange: func(sc changespanel.Scope) {
			selectedScope = sc
		},
		OnPrefsChange: func(next changespanel.Prefs) {
			prefsChanges++
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		changespanel.Panel(&state, ui.NewSignal(&data), opts)
	}, 760, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Open scope dropdown from closed state and pick Branch scope.
	scopeBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "Uncommitted")
	if !ok {
		t.Fatal("missing scope menu button")
	}
	tt.ClickAt(ui.Point{X: scopeBtn.Bounds.X + scopeBtn.Bounds.W/2, Y: scopeBtn.Bounds.Y + scopeBtn.Bounds.H/2})
	tt.Frame()
	branchItem, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Branch vs base")
	if !ok {
		t.Fatal("scope menu did not populate Branch vs base item on open")
	}
	tt.ClickAt(ui.Point{X: branchItem.Bounds.X + branchItem.Bounds.W/2, Y: branchItem.Bounds.Y + branchItem.Bounds.H/2})
	tt.Frame()
	if selectedScope != changespanel.ScopeBranch {
		t.Fatalf("OnScopeChange got %q, want %q", selectedScope, changespanel.ScopeBranch)
	}

	// Open options dropdown from closed state and toggle Hide tests.
	optBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "Panel options")
	if !ok {
		t.Fatal("missing options menu button")
	}
	tt.ClickAt(ui.Point{X: optBtn.Bounds.X + optBtn.Bounds.W/2, Y: optBtn.Bounds.Y + optBtn.Bounds.H/2})
	tt.Frame()
	hideTestsItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Hide tests")
	if !ok {
		t.Fatal("options menu did not populate Hide tests switch on open")
	}
	tt.ClickAt(ui.Point{X: hideTestsItem.Bounds.X + hideTestsItem.Bounds.W/2, Y: hideTestsItem.Bounds.Y + hideTestsItem.Bounds.H/2})
	tt.Frame()
	if !prefs.HideTests || prefsChanges == 0 {
		t.Fatalf("toggling Hide test files failed: HideTests=%v prefsChanges=%d", prefs.HideTests, prefsChanges)
	}
}
