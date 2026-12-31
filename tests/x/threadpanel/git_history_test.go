package threadpanel_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestGitHistorySurvivesWorkingTreeUpdates(t *testing.T) {
	for _, target := range []string{"timeline", "detail", "narrow detail"} {
		for _, update := range []string{"menu", "message", "clock", "date"} {
			t.Run(target+"/"+update, func(t *testing.T) {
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
				role, label := ui.RoleButton, "Open full diff in Changes"
				if target == "timeline" {
					role, label = ui.RoleListItem, data.Commits[1].Subject
				}
				targetNode, ok := tt.AccessByRole(role, label)
				if !ok || targetNode.Bounds.Empty() {
					t.Fatalf("missing %s", label)
				}
				pt := targetNode.Bounds.Center()
				tt.Press(pt, 0)
				next := data
				switch update {
				case "message":
					state.CommitMessage = "draft"
					state.Refresh()
				case "clock":
					next.Now = data.Now.Add(time.Second)
				case "date":
					next.Now = data.Now.Add(365 * 24 * time.Hour)
				case "menu":
					next.ChangedCount++
					next.MenuActions = slices.Clone(data.MenuActions)
					next.MenuActions[1].Disabled = true
				}
				sig.Set(&next)
				tt.Frame()
				if update == "date" && !tt.HasText(timer.FormatRelativeTime(next.Commits[0].Timestamp, next.Now, "en")) {
					t.Fatal("relative date did not follow the clock")
				}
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
	if _, ok := tt.AccessByRole(ui.RoleListItem, "New subject"); !ok || !tt.HasText("New author") || tt.HasText("Dev A") {
		t.Fatal("a same-length replacement with the same commit IDs left stale timeline or detail content")
	}
	state.SelectedSHA = data.Commits[1].SHA
	updated := next
	updated.ChangedCount++
	sig.Set(&updated)
	tt.Frame()
	if !tt.HasText("Dev B") || tt.HasText("New author") {
		t.Fatal("new snapshot ignored the host selection")
	}
	state.SelectedSHA = data.Commits[0].SHA
	state.Refresh()
	tt.Frame()
	if !tt.HasText("New author") || tt.HasText("Dev B") {
		t.Fatal("direct refresh ignored the host selection")
	}
	shorter := next
	shorter.Commits = next.Commits[:1]
	sig.Set(&shorter)
	tt.Frame()
	if tt.HasText(data.Commits[1].Subject) {
		t.Fatal("a shorter slice retained the removed commit")
	}
}

func TestGitDetailClockAppearsAndClears(t *testing.T) {
	data := sampleGitData()
	state := threadpanel.GitState{SelectedSHA: data.Commits[0].SHA, DetailOpen: true}
	sig := ui.NewSignal(&data)
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 800, func() {
		threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 420})
	})
	label := timer.FormatRelativeTime(data.Commits[0].Timestamp, data.Now, "en")
	empty := data
	empty.Now = time.Time{}
	sig.Set(&empty)
	tt.Frame()
	if tt.HasText(label) {
		t.Fatal("relative time remained after clock removal")
	}
	sig.Set(&data)
	tt.Frame()
	if !tt.HasText(label) {
		t.Fatal("relative time did not return with the clock")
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
			state.CommitMessage = "draft"
			state.Refresh()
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
			state.CommitMessage = "draft"
			state.Refresh()
			next.CommitFiles = slices.Clone(data.CommitFiles)
			next.CommitFiles[0].Staged = changed
			sig.Set(&next)
			tt.Frame()
			tt.Release(pt)
			tt.Frame()
			if !changed {
				if current, ok := tt.AccessByRole(ui.RoleCheckBox, "src/app.go"); !ok || current.Checked || toggles != 1 {
					t.Fatal("expected a single staging request pending host confirmation")
				}
			}
			if changed {
				if updated, ok := tt.AccessByRole(ui.RoleCheckBox, "src/app.go"); !ok || !updated.Checked || toggles != 0 {
					t.Fatal("stale press reached a new staging choice")
				}
			}
		})
	}
}
