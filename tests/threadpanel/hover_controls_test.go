package threadpanel_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestCollaborationHeaderClickFromList(t *testing.T) {
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	data := threadpanel.CollaborationData{CurrentID: "session", Members: []threadpanel.CollabMember{
		{ID: "session", Title: "Session", Relation: threadpanel.CollabRelationCurrent, Runtime: status.RuntimeAgent},
		{ID: "build", ParentID: "session", Title: "Build", Relation: threadpanel.CollabRelationChildSession, Runtime: status.RuntimeCLI},
		{ID: "test", ParentID: "session", Title: "Test", Relation: threadpanel.CollabRelationChildSession, Runtime: status.RuntimeAgent},
	}}
	var changes []bool
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{
			Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
				return data, threadpanel.CollaborationOptions{
					Prefs: &prefs,
					OnPrefsChange: func(next threadpanel.CollaborationPrefs) {
						changes = append(changes, next.ShowRuntimeTags)
					},
				}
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

func TestFilesPanelRevealAfterTabChange(t *testing.T) {
	var state threadpanel.FilesState
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		OpenFiles: []string{"README.md", "src/main.go"},
		Document:  &threadpanel.FileDocument{Path: "src/main.go", Revision: "1", Content: "package main"},
	}
	opts := threadpanel.FilesOptions{Width: 580, RevealHighlight: true}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 580, 600, "en")
	data.Document = &threadpanel.FileDocument{Path: "README.md", Revision: "1", Content: "# Title"}
	opts.RevealSeq++
	state.Refresh()
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "README.md")
	if !ok || !row.Selected || row.Offscreen {
		t.Fatalf("missing selected file: %+v", row)
	}
	r := row.Bounds
	region := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
	first := tt.Image()
	tt.Frame()
	committed := tt.Image()
	tt.Advance(260 * time.Millisecond)
	if diffCountInRect(committed, tt.Image(), region) == 0 {
		t.Fatal("no reveal sweep on selected file")
	}
	tt.Advance(400 * time.Millisecond)
	settled := tt.Image()
	if diff := diffCountInRect(first, settled, region); diff != 0 {
		t.Errorf("expired reveal differs from initial row by %d pixels", diff)
	}
	if diff := diffCountInRect(committed, settled, region); diff != 0 {
		t.Errorf("expired reveal differs from committed row by %d pixels", diff)
	}
}
