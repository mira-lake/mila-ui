package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestPanelHeaderFocusAfterRename(t *testing.T) {
	tabs := ui.NewSignalFunc(workbenchPanelTabs("en"), nil)
	tt := panelTester(t, func() {
		threadpanel.PanelHeader("overview", tabs, threadpanel.PanelHeaderOptions{OnSelect: func(string) {}})
	}, 600, 100, ui.TesterOptions{})
	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	next := workbenchPanelTabs("en")
	next[1].Label = "Documents"
	tabs.Set(next)
	tt.Frame()
	if !tt.Focused("Documents") {
		t.Fatal("renamed tab lost focus")
	}
}

func TestPanelDrillFocus(t *testing.T) {
	t.Run("git", func(t *testing.T) {
		var state threadpanel.GitState
		d := sampleGitData()
		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 640, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 340})
		})
		checkDrillFocus(t, tt, "Add Git inspector summary rows")
	})
	t.Run("artifacts", func(t *testing.T) {
		d := sampleArtifactsData()
		tt := newArtifactsTester(t, &threadpanel.ArtifactsState{}, &d, &threadpanel.ArtifactsOptions{Width: 340}, theme.AppearanceLight, 340, 680, "en")
		checkDrillFocus(t, tt, "Verification report")
	})
}

func checkDrillFocus(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleListItem, title)
	if !ok {
		t.Fatal("missing list item")
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.AccessNamed("Back"); !ok {
		t.Fatal("detail not open")
	}
	if !tt.Focused("Back") {
		t.Error("Back did not receive focus")
	}
	if err := tt.Focus("Back"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Focused && (a.Role == ui.RoleList || a.Role == ui.RoleListItem) {
			return
		}
	}
	t.Error("list did not receive focus")
}

func TestGitBasePickerDuringSync(t *testing.T) {
	var state threadpanel.GitState
	d := sampleGitData()
	data := ui.NewSignal(&d)
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 400, 540, func() {
		threadpanel.GitPanel(&state, data, threadpanel.GitOptions{Width: 400, OnSelectBase: func(string) {}})
	})
	if err := tt.Click("Compare base"); err != nil {
		t.Fatal(err)
	}
	tt.Type("rel")
	next := d
	next.Ahead++
	data.Set(&next)
	tt.Frame()
	if _, ok := tt.AccessNamed("3 ahead, 1 behind main"); !ok {
		t.Error("sync summary was not updated")
	}
	tt.Type("ease")
	if state.BaseQuery != "release" {
		t.Fatalf("query interrupted at %q", state.BaseQuery)
	}
}

func TestPanelBackToEmptyFilter(t *testing.T) {
	d := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{SelectedID: "doc-1", DetailOpen: true, Query: "no such title"}
	tt := newArtifactsTester(t, state, &d, &threadpanel.ArtifactsOptions{Width: 340}, theme.AppearanceLight, 340, 680, "en")
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessNamed("Verification report"); ok {
		t.Fatal("list should be empty")
	}
	const search = "Filter artifacts…"
	if err := tt.Focus(search); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Ver")
	tt.Frame()
	if _, ok := tt.AccessNamed("Verification report"); !ok {
		t.Fatal("result did not return")
	}
	if !tt.Focused(search) {
		t.Fatal("results stole the search cursor")
	}
}

func TestDrillRespectsHostFocus(t *testing.T) {
	var state threadpanel.GitState
	d := sampleGitData()
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 720, func() {
		outside := ui.Button("Outside")
		c := ui.Current()
		threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 340, OnSelectCommit: func(string) {
			c.Post(func() { outside.Focus() })
		}})
	})
	if err := tt.Click(d.Commits[0].Subject); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.DetailOpen {
		t.Fatal("detail did not open")
	}
	if !tt.Focused("Outside") {
		t.Fatal("Back took host focus")
	}
}

func TestGitBackBelowFold(t *testing.T) {
	d := sampleGitData()
	state := threadpanel.GitState{DetailOpen: true, SelectedSHA: d.Commits[0].SHA}
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 200, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 340})
	})
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.Scroll.MaxY() <= 0 {
		t.Fatal("master did not overflow")
	}
	if err := tt.Focus("Commit message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("draft")
	state.Scroll.ScrollTo(0, state.Scroll.MaxY())
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Commit message") {
		t.Error("commits stole the draft cursor")
	}
}
