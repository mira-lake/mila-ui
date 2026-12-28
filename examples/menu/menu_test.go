package menuexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	menuexamples "github.com/mira-lake/mila-ui/examples/menu"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func newModel() *menuexamples.Model {
	return &menuexamples.Model{
		Open:      ui.NewSignal(false),
		Checked:   ui.NewSignal(false),
		AccountID: ui.NewSignal(""),
		BarOpen:   ui.NewSignal(""),
		Current:   ui.NewSignal("design"),
		Menus: map[string]*menu.ActionMenuState{
			"design":  {},
			"release": {},
		},
	}
}

func TestMenu01Through08Smoke(t *testing.T) {
	cases := []struct {
		name     string
		mount    func(*menuexamples.Model, func(string))
		pick     string
		wantID   string
		keepOpen bool
	}{
		{"Menu01", menuexamples.Menu01, "Rename", "rename", false},
		{"Menu02", menuexamples.Menu02, "Show timestamps", "timestamps", true},
		{"Menu03", menuexamples.Menu03, "Export session", "export", false},
		{"Menu04", menuexamples.Menu04, "New session", "new", false},
		{"Menu05", menuexamples.Menu05, "Settings", "settings", false},
		{"Menu06", menuexamples.Menu06, "Candidate 1", "candidate-01", false},
		{"Menu07", menuexamples.Menu07, "Rename", "rename", false},
		{"Menu08", menuexamples.Menu08, "Export session", "export", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := newModel()
			got := ""
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, func(id string) { got = id })
				})
			}, 480, 360)
			defer tt.Close()

			if err := tt.Click("Open menu"); err != nil {
				t.Fatalf("click Open menu: %v", err)
			}
			if !model.Open.Peek() {
				t.Fatal("menu did not open")
			}
			if err := tt.Click(tc.pick); err != nil {
				t.Fatalf("click %s: %v", tc.pick, err)
			}
			if got != tc.wantID {
				t.Fatalf("action = %q, want %q", got, tc.wantID)
			}
			if tc.keepOpen && !model.Checked.Peek() {
				t.Fatal("checkable menu item did not toggle Checked")
			}
		})
	}
}

func TestMenu08MoveDestination(t *testing.T) {
	ui.TakeTurn(t)
	model := newModel()
	var picked []string
	tt := ui.NewTester(func() {
		menuexamples.Menu08(model, func(id string) { picked = append(picked, id) })
	}, 920, 480)
	defer tt.Close()
	if err := tt.Click("Open menu"); err != nil {
		t.Fatal(err)
	}
	for _, key := range []ui.Key{ui.KeyHome, ui.KeyDown, ui.KeyRight, ui.KeyEnd, ui.KeyRight, ui.KeyEnd} {
		tt.Key(0, key)
	}
	if !tt.Focused("Archive") || len(picked) != 0 {
		t.Fatalf("opening project lists should only focus Archive, got %v", picked)
	}
	tt.Key(0, ui.KeyEnter)
	if model.Open.Peek() || len(picked) != 1 || picked[0] != "archive" {
		t.Fatalf("expected one request for project Archive, got %v", picked)
	}
}

func TestMenu09Through12Smoke(t *testing.T) {
	t.Run("Menu09", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.Menu09(model, func(id string) { got = id })
			})
		}, 480, 520)
		defer tt.Close()

		if err := tt.Click("Workspace menu"); err != nil {
			t.Fatalf("click Workspace menu: %v", err)
		}
		if err := tt.Click("Team settings"); err != nil {
			t.Fatalf("click Team settings: %v", err)
		}
		if got != "settings" {
			t.Fatalf("action = %q, want settings", got)
		}
	})

	t.Run("Menu10", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.Menu10(model, func(id string) { got = id })
			})
		}, 480, 520)
		defer tt.Close()

		if err := tt.Click("Switch account"); err != nil {
			t.Fatalf("click Switch account: %v", err)
		}
		if err := tt.Click("Sam Rivera"); err != nil {
			t.Fatalf("click Sam Rivera: %v", err)
		}
		if got != "sam" || model.AccountID.Peek() != "sam" {
			t.Fatalf("got=%q accountID=%q, want sam", got, model.AccountID.Peek())
		}
	})

	t.Run("Menu11", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.Menu11(model, func(id string) { got = id })
			})
		}, 480, 520)
		defer tt.Close()

		if err := tt.Click("Add"); err != nil {
			t.Fatalf("click Add: %v", err)
		}
		if err := tt.Click("Plan mode"); err != nil {
			t.Fatalf("click Plan mode: %v", err)
		}
		if got != "plan" {
			t.Fatalf("action = %q, want plan", got)
		}
	})

	t.Run("Menu12", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		prefs := &menuexamples.ViewPrefs{
			SortBy:         ui.NewSignal("created"),
			TypeAgent:      ui.NewSignal(true),
			TypeCLI:        ui.NewSignal(true),
			ShowUpdated:    ui.NewSignal(true),
			ShowStatus:     ui.NewSignal(true),
			Compact:        ui.NewSignal(false),
			HideHibernated: ui.NewSignal(false),
		}
		resets := 0
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.Menu12(model, prefs, func() { resets++ }, func(id string) { got = id })
			})
		}, 560, 560)
		defer tt.Close()

		if err := tt.Click("View options"); err != nil {
			t.Fatalf("click View options: %v", err)
		}
		if err := tt.Click("Compact view"); err != nil {
			t.Fatalf("click Compact view: %v", err)
		}
		if !prefs.Compact.Peek() {
			t.Fatal("Compact view switch did not toggle")
		}
		if err := tt.Click("Reset"); err != nil {
			t.Fatalf("click Reset: %v", err)
		}
		if resets != 1 {
			t.Fatalf("resets = %d, want 1", resets)
		}
		if err := tt.Click("New folder"); err != nil {
			t.Fatalf("click New folder: %v", err)
		}
		if got != "new-folder" {
			t.Fatalf("action = %q, want new-folder", got)
		}
	})
}

func TestContextActionSessionAndWorktreeMenuSmoke(t *testing.T) {
	t.Run("ContextMenu01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.ContextMenu01(model, func(id string) { got = id })
			})
		}, 480, 400)
		defer tt.Close()

		if err := tt.RightClick("Context menu target area"); err != nil {
			t.Fatalf("right-click target: %v", err)
		}
		if err := tt.Click("Rename"); err != nil {
			t.Fatalf("click Rename: %v", err)
		}
		if got != "rename" {
			t.Fatalf("action = %q, want rename", got)
		}
	})

	t.Run("ActionMenu01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		objects := []menuexamples.ObjectItem{
			{ID: "design", Title: "Design review", ActionLabel: "Actions for Design review"},
			{ID: "release", Title: "Release prep", ActionLabel: "Actions for Release prep"},
		}
		var gotObj, gotAct string
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.ActionMenu01(model, objects, func(id, act string) { gotObj, gotAct = id, act })
			})
		}, 480, 440)
		defer tt.Close()

		if err := tt.RightClick("Release prep"); err != nil {
			t.Fatalf("right-click Release prep: %v", err)
		}
		if model.Current.Peek() != "design" {
			t.Fatalf("right-click changed selection to %q", model.Current.Peek())
		}
		if err := tt.Click("Export session"); err != nil {
			t.Fatalf("click Export session: %v", err)
		}
		if gotObj != "release" || gotAct != "export" {
			t.Fatalf("got (%q, %q), want (release, export)", gotObj, gotAct)
		}
	})

	t.Run("ActionMenu02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		obj := menuexamples.ObjectItem{ID: "release", Title: "Release prep", ActionLabel: "Actions for Release prep"}
		deleted := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				row := ui.Row().Style(style.Width(style.Fill), style.Height(44), style.Align(style.Center)).Role(ui.RoleListItem).Label(obj.Title)
				row.Children(func() {
					ui.Text(obj.Title).Style(style.Grow(1))
					menuexamples.ActionMenu02(model, obj, row, func(string) {}, func(string) {}, func(id string) { deleted = id })
				})
			})
		}, 480, 440)
		defer tt.Close()

		if err := tt.RightClick("Release prep"); err != nil {
			t.Fatalf("right-click row: %v", err)
		}
		item, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold to delete")
		if !ok {
			t.Fatal("missing Hold to delete item")
		}
		p := item.Bounds.Center()
		tt.Press(p, 0)
		tt.Advance(650 * time.Millisecond)
		tt.Release(p)
		if deleted != "release" {
			t.Fatalf("deleted = %q, want release", deleted)
		}
	})

	t.Run("SessionMenu01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		var gotObj, gotAct string
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				menuexamples.SessionMenu01(model, "sess-1", func(id, act string) { gotObj, gotAct = id, act })
			})
		}, 560, 760)
		defer tt.Close()

		if err := tt.Click("Session actions"); err != nil {
			t.Fatalf("click Session actions: %v", err)
		}
		if err := tt.Click("Pin"); err != nil {
			t.Fatalf("click Pin: %v", err)
		}
		if gotObj != "sess-1" || gotAct != "pin" {
			t.Fatalf("got (%q, %q), want (sess-1, pin)", gotObj, gotAct)
		}

		gotObj, gotAct = "", ""
		if err := tt.Click("Session actions"); err != nil {
			t.Fatalf("reopen Session actions: %v", err)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyUp)
		item, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold to archive")
		if !ok {
			t.Fatal("missing Hold to archive item")
		}
		p := item.Bounds.Center()
		tt.ClickAt(p)
		if gotAct != "" || !model.SessionMenu.IsOpen() {
			t.Fatalf("short archive click invoked or closed: act=%q open=%v", gotAct, model.SessionMenu.IsOpen())
		}
		tt.Press(p, 0)
		tt.Advance(650 * time.Millisecond)
		tt.Release(p)
		if gotObj != "sess-1" || gotAct != "archive" || model.SessionMenu.IsOpen() {
			t.Fatalf("archive hold got (%q, %q) open=%v, want (sess-1, archive) closed", gotObj, gotAct, model.SessionMenu.IsOpen())
		}
	})

	t.Run("WorktreeMenu01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		external := []sidebar.WorktreeExternalApp{{ID: "editor", Label: "Editor"}}
		var gotID string
		var gotAct sidebar.WorktreeMenuActionID
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				wt := menuexamples.WorktreeItem{ID: "wt-1"}
				row := ui.Row().Style(style.Width(style.Fill), style.Height(48), style.Align(style.Center)).Role(ui.RoleListItem).Label("wt-1")
				row.Children(func() {
					ui.Text("feat/session-nav").Style(style.Grow(1))
					menuexamples.WorktreeMenu01(model, wt, row, external, func(string, string) {}, func(id string, act sidebar.WorktreeMenuActionID) {
						gotID, gotAct = id, act
					})
				})
			})
		}, 640, 800)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.RightClick("wt-1"); err != nil {
			t.Fatalf("right-click worktree row: %v", err)
		}
		if err := tt.Click("View changes"); err != nil {
			t.Fatalf("click View changes: %v", err)
		}
		if gotID != "wt-1" || gotAct != sidebar.WorktreeActionViewDiff {
			t.Fatalf("got (%q, %q), want (wt-1, %q)", gotID, gotAct, sidebar.WorktreeActionViewDiff)
		}
	})
}

func TestMenuBar01Through04Smoke(t *testing.T) {
	cases := []struct {
		name   string
		mount  func(*menuexamples.Model, func(string))
		open   string
		pick   string
		wantID string
	}{
		{"MenuBar01", menuexamples.MenuBar01, "File", "Save", "save"},
		{"MenuBar02", menuexamples.MenuBar02, "Edit", "Rename", "rename"},
		{"MenuBar03", menuexamples.MenuBar03, "More", "Settings", "settings"},
		{"MenuBar04", menuexamples.MenuBar04, "View", "Show timestamps", "timestamps"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := newModel()
			got := ""
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, func(id string) { got = id })
				})
			}, 520, 360)
			defer tt.Close()

			if err := tt.Click(tc.open); err != nil {
				t.Fatalf("click %s: %v", tc.open, err)
			}
			if err := tt.Click(tc.pick); err != nil {
				t.Fatalf("click %s: %v", tc.pick, err)
			}
			if got != tc.wantID {
				t.Fatalf("action = %q, want %q", got, tc.wantID)
			}
		})
	}
}
