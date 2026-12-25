package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationHeaderClickFromList(t *testing.T) {
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	data := threadpanel.CollaborationData{CurrentID: "session", Members: []threadpanel.CollabMember{
		{ID: "session", Title: "Session", Relation: session.CollabRelationCurrent, Runtime: session.RuntimeAgent},
		{ID: "build", ParentID: "session", Title: "Build", Relation: session.CollabRelationChildSession, Runtime: session.RuntimeCLI},
		{ID: "test", ParentID: "session", Title: "Test", Relation: session.CollabRelationChildSession, Runtime: session.RuntimeAgent},
	}}
	var changes []bool
	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
			Prefs: &prefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) {
				changes = append(changes, next.ShowRuntimeTags)
			},
		})
	}, 340, 460)
	tt.SetLocale("en")
	tt.Frame()
	row := func(name string) ui.Rect {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTreeItem, name)
		if !ok || item.Offscreen {
			t.Fatalf("missing visible row %q", name)
		}
		return item.Bounds
	}
	toggle := func(want bool) {
		t.Helper()
		button, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
		if !ok || button.Checked == want {
			t.Fatalf("unexpected initial toggle state, found=%t checked=%t", ok, button.Checked)
		}
		before := len(changes)
		// Move, press and release without a layout pass in between.
		tt.ClickAt(button.Bounds.Center())
		if len(changes) != before+1 || changes[before] != want || prefs.ShowRuntimeTags != want {
			t.Fatalf("expected one change to %t, got %v", want, changes)
		}
		for _, label := range []string{"Runtime: Agent", "Runtime: CLI"} {
			if _, found := tt.Find(label); found != want {
				t.Fatalf("%q present=%t, want %t", label, found, want)
			}
		}
	}
	tt.MoveTo(row("Session").Center())
	toggle(true)
	tt.MoveTo(row("Build").Center())
	data.Members = []threadpanel.CollabMember{data.Members[0], data.Members[2], data.Members[1]}
	state.Refresh()
	tt.Frame()
	if row("Build").Y >= row("Test").Y {
		t.Fatal("a live update reordered rows under the pointer")
	}
	toggle(false)
	if row("Build").Y <= row("Test").Y {
		t.Fatal("leaving the list did not restore the updated order")
	}
}
