package threadpanel_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestOverviewCopyKeyboard(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		var state threadpanel.OverviewState
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				ui.Button("Before")
				ui.Column().Style(s.Width(s.Fill), s.Height(60)).Children(func() {
					threadpanel.Overview(&state, ui.NewSignal(&threadpanel.OverviewData{Directory: "project"}), threadpanel.OverviewOptions{})
				})
				ui.Button("After")
			})
		}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Copy directory"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.Focused("Before") {
			t.Fatal("reverse Tab skipped the previous control")
		}
		tt.MoveTo(ui.Point{X: 310, Y: 250})
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Copy directory") {
			t.Fatal("resting copy button lost its place in Tab order")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Collaboration") {
			t.Fatal("Tab did not reach the next section")
		}
	})
	for _, artifact := range []bool{false, true} {
		name := "Copy commit SHA"
		if artifact {
			name = "Copy artifact path"
		}
		t.Run(name, func(t *testing.T) {
			var state threadpanel.OverviewState
			data := sampleOverviewData()
			data.Commits = data.Commits[:1]
			tt := panelTester(t, func() {
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 420, 1500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			value := data.Commits[0].SHA
			trigger := "Artifact details: " + data.Artifacts[0].Title
			if artifact {
				value = data.Artifacts[0].Revisions[1].Path
				if err := tt.Click(trigger); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			target, ok := tt.AccessNamed(name)
			if !ok {
				t.Fatalf("missing action %s", name)
			}
			tt.MoveTo(target.Bounds.Center())
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != value || state.Selected["commits"] != "" {
				t.Fatal("copy changed the selected row or used a different value")
			}
			tt.Advance(4 * time.Second)
			tt.SetClipboard("unchanged")
			tt.Key(0, ui.KeyEnter)
			if tt.Clipboard() != value || !tt.Focused(name) {
				t.Fatalf("Enter did not repeat copy, clipboard=%q focused=%t", tt.Clipboard(), tt.Focused(name))
			}
			if artifact {
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if state.ArtifactDetailsOpen("specification") || !tt.Focused(trigger) {
					t.Fatal("Escape did not return to the version action")
				}
			}
		})
	}
}

func TestOverviewSessionTreeKeyboard(t *testing.T) {
	for _, useArrow := range []bool{false, true} {
		mode := "keyboard"
		if useArrow {
			mode = "disclosure"
		}
		t.Run(mode, func(t *testing.T) {
			var state threadpanel.OverviewState
			items := sampleOverviewData().Collaborators
			var requests []string
			tt := panelTester(t, func() {
				threadpanel.Overview(&state, ui.NewSignal(&threadpanel.OverviewData{Collaborators: items}), threadpanel.OverviewOptions{
					OnOpenSession: func(id string) { requests = append(requests, id) },
				})
			}, 380, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			parent, ok := tt.AccessByRole(ui.RoleTreeItem, items[2].Title)
			if !ok {
				t.Fatal("missing session row")
			}
			if useArrow {
				tt.ClickAt(ui.Point{X: parent.Bounds.X + 23, Y: parent.Bounds.Y + 14})
				if !*state.CollaborationOpen["keyboard"] || len(requests) != 0 {
					t.Fatal("disclosure activated a session or missed the branch")
				}
			}
			if err := tt.Click(items[2].Title); err != nil {
				t.Fatal(err)
			}
			if state.CollaborationSelected != "keyboard" || *state.CollaborationOpen["keyboard"] != useArrow || strings.Join(requests, ",") != "keyboard" {
				t.Fatalf("title activation changed disclosure or selection: %s %v", state.CollaborationSelected, requests)
			}
			if !useArrow {
				tt.Key(0, ui.KeyRight)
			}
			if !*state.CollaborationOpen["keyboard"] || !tt.HasText(items[3].Title) {
				t.Fatal("missing expanded child")
			}
			tt.Key(0, ui.KeyDown)
			if state.CollaborationSelected != "regression" || len(requests) != 1 {
				t.Fatalf("Down selected %q, requests %v", state.CollaborationSelected, requests)
			}
			if useArrow {
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnter)
				if strings.Join(requests, ",") != "keyboard,regression,regression" {
					t.Fatalf("row and row action requests %v", requests)
				}
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(0, ui.KeyUp)
				if state.CollaborationSelected != "keyboard" || len(requests) != 3 {
					t.Fatal("reverse Tab did not restore row navigation")
				}
				state.RevealCollaborator(items, "visual")
				tt.Frame()
				if state.CollaborationSelected != "visual" || !tt.Focused(items[1].Title) || len(requests) != 3 {
					t.Fatalf("source focus selected %q, requests %v", state.CollaborationSelected, requests)
				}
			} else {
				tt.Key(0, ui.KeyLeft)
				if state.CollaborationSelected != "keyboard" || !*state.CollaborationOpen["keyboard"] {
					t.Fatalf("Left failed to focus parent: %q", state.CollaborationSelected)
				}
				tt.Key(0, ui.KeyLeft)
				if *state.CollaborationOpen["keyboard"] || !*state.CollaborationOpen["revision"] || len(requests) != 1 {
					t.Fatal("second Left did not collapse only the parent")
				}
			}
			search, ok := tt.AccessByRole(ui.RoleButton, "Search collaboration")
			if !ok {
				t.Fatal("missing search button")
			}
			tt.MoveTo(search.Bounds.Center())
			if err := tt.Click("Search collaboration"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Search collaboration") {
				t.Fatal("missing search focus")
			}
			tt.Type("shortcuts")
			if !tt.HasText(items[3].Title) || tt.HasText(items[1].Title) || *state.CollaborationOpen["keyboard"] != useArrow {
				t.Fatal("filter changed the original disclosure")
			}
			tt.Key(0, ui.KeyEscape)
			if state.CollaborationQuery != "" || !state.CollaborationSearch {
				t.Fatal("first Escape should clear search")
			}
			tt.Key(0, ui.KeyEscape)
			if state.CollaborationSearch || !*state.Open["collaboration"] || !tt.Focused("Search collaboration") {
				t.Fatal("second Escape should return to the search action")
			}
		})
	}
}

func TestGitPanelCommitValidation(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	var submitted []string
	tt := panelTester(t, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			ValidateCommitMessage: func(text string) string {
				if strings.TrimSpace(text) == "" {
					return "Message required"
				}
				return ""
			},
			OnPrimaryAction: func(_, text string) { submitted = append(submitted, text); state.CommitMessage = "" },
		})
	}, 460, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing commit message")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Compose("ni", 2)
	btn, ok := tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || !btn.Disabled || state.CommitMessage != "" {
		t.Fatal("composition enabled an empty commit")
	}
	tt.Type("你")
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || btn.Disabled || state.CommitMessage != "你" || !tt.Focused("Commit message") {
		t.Fatal("committed input failed to unlock the primary action in place")
	}
	tt.Type("好")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || !btn.Disabled || state.CommitMessage != "" || !tt.Focused("Commit message") {
		t.Fatal("clearing the message lost focus or left the action enabled")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || btn.Disabled || state.CommitMessage != "你好" || !tt.Focused("Commit message") {
		t.Fatal("undo failed to restore the message and revalidate in place")
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 1 || submitted[0] != "你好" || state.CommitMessage != "" || !tt.HasText("Message required") {
		t.Fatalf("submission and reset failed: %v message=%q", submitted, state.CommitMessage)
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("  ")
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || !btn.Disabled || state.CommitMessage != "  " || !tt.HasText("Message required") {
		t.Fatal("whitespace validation failed")
	}
}

func TestCollaborationPanelSessionKeys(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	var requests []string
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
			OnOpen:      func(id string) { requests = append(requests, id) },
			OnOpenInTab: func(id string) { requests = append(requests, id+"-tab") },
		})
	}, 480, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("API contract worker"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if state.SelectedID != "sub-leaf" || len(requests) != 1 {
		t.Fatalf("Down selected %q with requests %v", state.SelectedID, requests)
	}
	tt.Key(0, ui.KeyLeft)
	if state.SelectedID != "child-sub" || len(requests) != 1 {
		t.Fatal("Left failed to return to the parent")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if tt.HasText("Schema diff subagent") {
		t.Fatal("Left failed to collapse the focused parent")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if state.SelectedID != "sub-leaf" || len(requests) != 1 {
		t.Fatal("Right failed to reach the first child")
	}
	tt.Key(0, ui.KeyDown)
	if state.SelectedID != "child-fork" || len(requests) != 1 {
		t.Fatalf("newly mounted child lost row order: %s", state.SelectedID)
	}
}

func TestGitPanelCommitValidationAtActivation(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	state.CommitMessage = "ready"
	blocked := false
	const reason = "Pending checks"
	var submitted []string
	tt := panelTester(t, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			ValidateCommitMessage: func(text string) string {
				if blocked || text == "" {
					return reason
				}
				return ""
			},
			OnGenerateCommitMessage: func() { state.CommitMessage = "generated" },
			OnPrimaryAction:         func(_, text string) { submitted = append(submitted, text) },
		})
	}, 460, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || btn.Disabled {
		t.Fatal("valid input was rejected")
	}
	tt.Press(btn.Bounds.Center(), 0)
	blocked = true
	tt.Release(btn.Bounds.Center())
	if len(submitted) > 0 {
		t.Fatal("validation was stale at activation")
	}
	data.PrimaryAction.Disabled = true
	data.PrimaryAction.DisabledReason = "Repository unavailable"
	state.Refresh()
	tt.Frame()
	if !tt.HasText(data.PrimaryAction.DisabledReason) || tt.HasText(reason) {
		t.Fatal("the action's disabled reason must take precedence")
	}
	data.PrimaryAction.Disabled = false
	data.PrimaryAction.Running = true
	state.Refresh()
	tt.Frame()
	if tt.HasText(reason) || tt.HasText(data.PrimaryAction.DisabledReason) {
		t.Fatal("running action displayed a disabled reason")
	}
	data.PrimaryAction.Running = false
	data.ShowCommitBox = false
	state.Refresh()
	tt.Frame()
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 1 || tt.HasText(reason) {
		t.Fatal("absent commit box still blocked submission")
	}
	data.ShowCommitBox = true
	state.CommitMessage = ""
	blocked = false
	state.Refresh()
	tt.Frame()
	if !tt.HasText(reason) {
		t.Fatal("empty message did not disable commit")
	}
	if err := tt.Click("AI Generate"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 2 || submitted[1] != "generated" {
		t.Fatalf("generated message did not reach validation: %v", submitted)
	}
}
