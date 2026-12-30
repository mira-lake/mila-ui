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
		state := &threadpanel.ArtifactsState{}
		tt := newArtifactsTester(t, state, &d, &threadpanel.ArtifactsOptions{Width: 340}, theme.AppearanceLight, 340, 680, "en")
		checkDrillFocus(t, tt, "Verification report", func() { state.List.Focus(); tt.Frame() })
	})
}

func checkDrillFocus(t *testing.T, tt *ui.Tester, title string, focusList ...func()) {
	t.Helper()
	if len(focusList) > 0 && focusList[0] != nil {
		focusList[0]()
	} else {
		row, ok := tt.AccessByRole(ui.RoleListItem, title)
		if !ok {
			t.Fatal("missing list item")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
	}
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

func TestPanelDrillIgnoresInheritedEnterRepeat(t *testing.T) {
	for _, kind := range []string{"git", "artifacts"} {
		for _, dir := range []string{"back", "forward"} {
			t.Run(kind+"/"+dir, func(t *testing.T) {
				back := dir == "back"
				g := threadpanel.GitState{DetailOpen: back, SelectedSHA: "abc"}
				a := threadpanel.ArtifactsState{DetailOpen: back, SelectedID: "abc"}
				open := &g.DetailOpen
				tt := panelTester(t, func() {
					if kind == "git" {
						d := threadpanel.GitData{Commits: []threadpanel.GitCommit{{SHA: "abc", Subject: "Fix"}}}
						threadpanel.GitPanel(&g, ui.NewSignal(&d), threadpanel.GitOptions{Width: 340})
					} else {
						d := threadpanel.ArtifactsData{Items: []threadpanel.Artifact{{ID: "abc", Title: "Fix"}}}
						threadpanel.ArtifactsPanel(&a, ui.NewSignal(&d), threadpanel.ArtifactsOptions{Width: 340})
						open = &a.DetailOpen
					}
				}, 340, 640, ui.TesterOptions{})
				tt.SetLocale("en")
				tt.Frame()
				if back {
					if err := tt.Focus("Back"); err != nil {
						t.Fatal(err)
					}
				} else if kind == "artifacts" {
					a.List.Focus()
					tt.Frame()
				} else {
					row, ok := tt.AccessByRole(ui.RoleListItem, "Fix")
					if !ok {
						t.Fatal("missing row")
					}
					tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
				}
				tt.KeyPress(0, ui.KeyEnter)
				tt.Frame()
				if *open == back {
					t.Fatal("first Enter failed")
				}
				tt.KeyRepeat(0, ui.KeyEnter)
				tt.KeyRelease(0, ui.KeyEnter)
				if *open == back {
					t.Fatal("inherited Enter repeat reversed navigation")
				}
				// A fresh Enter press must still work after the held key is released.
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if *open != back {
					t.Fatal("fresh Enter press failed after repeat")
				}
			})
		}
	}
}

func TestPanelDrillBackRespectsHostFocus(t *testing.T) {
	for _, kind := range []string{"git", "artifacts"} {
		t.Run(kind, func(t *testing.T) {
			draft := ui.NewSignal("")
			got := 0
			tt := panelTester(t, func() {
				c := ui.Current()
				input := ui.TextInput(draft).Label("Draft")
				input.OnFocus(func(on bool) {
					if on {
						got++
					}
				})
				var p ui.Element
				var open *bool
				if kind == "git" {
					d := threadpanel.GitData{Commits: []threadpanel.GitCommit{{SHA: "abc", Subject: "Fix"}}}
					s := &threadpanel.GitState{DetailOpen: true, SelectedSHA: "abc"}
					p = threadpanel.GitPanel(s, ui.NewSignal(&d), threadpanel.GitOptions{Width: 340})
					open = &s.DetailOpen
				} else {
					d := threadpanel.ArtifactsData{Items: []threadpanel.Artifact{{ID: "doc", Title: "Doc"}}}
					s := &threadpanel.ArtifactsState{DetailOpen: true, SelectedID: "doc"}
					p = threadpanel.ArtifactsPanel(s, ui.NewSignal(&d), threadpanel.ArtifactsOptions{Width: 340})
					open = &s.DetailOpen
				}
				ui.Watch(p.FocusWithin, func(in, was bool) {
					if was && !in && !*open {
						c.Post(func() { input.Focus() })
					}
				})
			}, 340, 640, ui.TesterOptions{})
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("Back"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			listFocus := false
			for _, v := range tt.AccessAll() {
				if v.Focused && (v.Role == ui.RoleList || v.Role == ui.RoleListItem) {
					listFocus = true
				}
			}
			tt.Type("x")
			if got != 1 || !tt.Focused("Draft") || draft.Peek() != "x" {
				t.Fatalf("focus gains=%d focused=%v draft=%q list=%v", got, tt.Focused("Draft"), draft.Peek(), listFocus)
			}
		})
	}
}
