package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationSearchKeepsHeaderAndInputHistory(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	dataSig := ui.NewSignal(&data)
	var action ui.Element
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{Actions: func() { action = ui.Text("Tools") }})
	}, 420, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Search collaboration"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	first := action
	tt.Type("schema")
	tt.Frame()
	if !tt.HasText("Schema diff subagent") || !tt.Focused("Search collaboration") {
		t.Fatalf("search did not filter or lost focus, query=%q, open=%v", state.Query, state.SearchOpen)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("lost input undo history %q", state.Query)
	}
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.SearchOpen {
		t.Fatal("preedit Escape dismissed the search")
	}
	tt.Compose("", 0)
	tt.Type("schema")
	tt.Frame()
	if action != first || !first.Valid() {
		t.Fatal("search remounted the header")
	}
}

func TestPanelHeaderRejectsTransferredPress(t *testing.T) {
	active := ui.NewSignal("overview")
	tabs := []threadpanel.PanelTab{
		{ID: "overview", Label: "Overview", Icon: icons.Info()},
		{ID: "files", Label: "Files", Icon: icons.FolderOpen()},
	}
	var calls []string
	tt := panelTester(t, func() {
		threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
			OnSelect: func(id string) { calls = append(calls, id); active.Set(id) },
		})
	}, 460, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	for _, button := range []int{1, 2} {
		a, foundA := tt.AccessByRole(ui.RoleButton, "Overview")
		b, foundB := tt.AccessByRole(ui.RoleButton, "Files")
		if !foundA || !foundB {
			t.Fatal("missing tab")
		}
		tt.Press(a.Bounds.Center(), 0)
		tt.PressButton(b.Bounds.Center(), button, 1)
		tt.ReleaseButton(b.Bounds.Center(), 0)
		tt.ReleaseButton(b.Bounds.Center(), button)
		tt.Frame()
		if len(calls) != 0 {
			t.Fatalf("button %d transferred selection to %v", button, calls)
		}
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(calls) != 1 || calls[0] != "overview" {
		t.Fatalf("keyboard activation after capture change: %v", calls)
	}
}
