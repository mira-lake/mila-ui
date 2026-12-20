package threadpanel_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestGitHistorySurvivesWorkingTreeUpdates(t *testing.T) {
	for _, target := range []string{"timeline", "detail", "narrow detail"} {
		t.Run(target, func(t *testing.T) {
			data := sampleGitData()
			state := threadpanel.GitState{SelectedSHA: data.Commits[0].SHA}
			width := 760
			if target == "narrow detail" {
				width, state.DetailOpen = 420, true
			}
			sig := ui.NewSignal(&data)
			selected, opened := "", ""
			tt := newGitPanelTester(t, theme.AppearanceDark, "en", width, 800, func() {
				threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{
					Width: float32(width), FitViewport: true,
					OnSelectCommit:   func(sha string) { selected = sha },
					OnOpenCommitDiff: func(sha string) { opened = sha },
				})
			})
			label := "Open full diff in Changes"
			if target == "timeline" {
				label = data.Commits[1].Subject
			}
			button, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || button.Bounds.Empty() {
				t.Fatalf("missing %s", label)
			}
			pt := button.Bounds.Center()
			tt.Press(pt, 0)
			next := data
			next.ChangedCount++
			next.MenuActions = slices.Clone(data.MenuActions)
			next.MenuActions[1].Disabled = true
			sig.Set(&next)
			tt.Frame()
			tt.Release(pt)
			tt.Frame()
			if target == "timeline" {
				if selected != data.Commits[1].SHA {
					t.Fatal("working tree update interrupted commit selection")
				}
			} else if opened != data.Commits[0].SHA {
				t.Fatal("working tree update interrupted the detail action")
			}
		})
	}
}

func TestGitHistoryFollowsReplacements(t *testing.T) {
	data := sampleGitData()
	state := threadpanel.GitState{SelectedSHA: data.Commits[0].SHA}
	sig := ui.NewSignal(&data)
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 760, 800, func() {
		threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 760})
	})
	next := data
	next.Commits = slices.Clone(data.Commits)
	next.Commits[0].Subject = "New subject"
	next.Commits[0].Author = "New author"
	sig.Set(&next)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "New subject"); !ok || !tt.HasText("New author") || tt.HasText("Dev A") {
		t.Fatal("a same-length replacement with the same commit IDs left stale timeline or detail content")
	}
	shorter := next
	shorter.Commits = next.Commits[:1]
	sig.Set(&shorter)
	tt.Frame()
	if tt.HasText(data.Commits[1].Subject) {
		t.Fatal("a shorter slice retained the removed commit")
	}
}

func TestGitStatusSurvivesMenuUpdate(t *testing.T) {
	for _, label := range []string{"Branch", "Changed files (3)", "Compare base"} {
		t.Run(label, func(t *testing.T) {
			data := sampleGitData()
			sig := ui.NewSignal(&data)
			var state threadpanel.GitState
			var visited bool
			tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 800, func() {
				threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{
					Width: 420, OnOpenChanges: func() { visited = true },
				})
			})
			button, ok := tt.AccessByRole(ui.RoleButton, label)
			if label == "Compare base" {
				button, ok = tt.AccessByRole(ui.RoleComboBox, label)
			}
			if !ok {
				t.Fatal("missing control")
			}
			pt := button.Bounds.Center()
			if label == "Compare base" {
				tt.ClickAt(pt)
				tt.Type("release")
			} else {
				tt.Press(pt, 0)
			}
			next := data
			next.MenuActions = nil
			next.BaseOptions = slices.Clone(data.BaseOptions)
			sig.Set(&next)
			tt.Frame()
			if label == "Compare base" {
				if _, ok := tt.AccessNamed("release/1.2"); !ok {
					t.Fatal("menu update closed the base picker")
				}
				return
			}
			tt.Release(pt)
			tt.Frame()
			if label == "Branch" && tt.Clipboard() != data.Branch || label != "Branch" && !visited {
				t.Fatal("menu update interrupted the active control")
			}
		})
	}
}

func TestGitFileChoiceFollowsFileChanges(t *testing.T) {
	for _, variant := range []string{"unchanged", "changed"} {
		t.Run(variant, func(t *testing.T) {
			changed := variant == "changed"
			data := sampleGitData()
			data.CommitFiles = []threadpanel.GitFileSelection{{Path: "src/app.go"}}
			sig := ui.NewSignal(&data)
			state := threadpanel.GitState{PickFilesOpen: true}
			var toggles int
			tt := newGitPanelTester(t, theme.AppearanceDark, "en", 420, 800, func() {
				threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{
					Width: 420, OnToggleCommitFile: func(string, bool) { toggles++ },
				})
			})
			check, ok := tt.AccessByRole(ui.RoleCheckBox, "src/app.go")
			if !ok || check.Checked {
				t.Fatal("expected an unchecked file")
			}
			pt := check.Bounds.Center()
			tt.Press(pt, 0)
			next := data
			next.MenuActions = nil
			next.CommitFiles = slices.Clone(data.CommitFiles)
			next.CommitFiles[0].Staged = changed
			sig.Set(&next)
			tt.Frame()
			tt.Release(pt)
			tt.Frame()
			if !changed && toggles != 1 {
				t.Fatal("menu update interrupted file selection")
			}
			if changed {
				if updated, ok := tt.AccessByRole(ui.RoleCheckBox, "src/app.go"); !ok || !updated.Checked || toggles != 0 {
					t.Fatal("stale press reached a new staging choice")
				}
			}
		})
	}
}
