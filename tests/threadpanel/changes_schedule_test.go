package threadpanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func BenchmarkChangesExpandedRefresh(b *testing.B) {
	var state threadpanel.ChangesState
	data := threadpanel.ChangesData{Scope: threadpanel.ChangeScopeUncommitted}
	for i := range 12 {
		data.Files = append(data.Files, threadpanel.ChangeFile{
			Path: fmt.Sprintf("item-%d.txt", i), OldText: "one\n", NewText: "two\n", Added: 1, Deleted: 1,
		})
	}
	state.ExpandAll(data.Files)
	tt := panelTester(b, func() {
		threadpanel.ChangesPanel(&state, ui.NewSignal(&data), threadpanel.ChangesOptions{Width: 520})
	}, 520, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		state.Refresh()
		tt.Frame()
	}
}

func TestChangesNoteJumpAfterIdleRefresh(t *testing.T) {
	const path = "detail.txt"
	oldText, newText := makeNumberedLines("detail", 520, 2)
	data := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{{Path: path, OldText: oldText, NewText: newText, Added: 1, Deleted: 1}},
		Notes: []threadpanel.ChangeReviewNote{{ID: "deep", Path: path, OldSide: true, Line: 250, Body: "Check context"}},
	}
	state := threadpanel.ChangesState{NotesOpen: true, ShowFullFile: map[string]bool{path: true}}
	state.ExpandAll(data.Files)
	tt := newChangesTester(t, &state, &data, &threadpanel.ChangesOptions{Width: 680}, 680, 900, theme.AppearanceLight, "en")
	state.Refresh()
	tt.Frame()
	if !hasAccessContaining(tt, "detail shared line 001") || hasAccessContaining(tt, "detail shared line 250") {
		t.Fatal("refresh moved the diff before selecting a note")
	}
	clickCenter(t, tt, ui.RoleButton, path+":250")
	tt.Frame()
	tt.Frame()
	if !hasAccessContaining(tt, "detail shared line 250") || hasAccessContaining(tt, "detail shared line 001") {
		t.Fatal("note did not scroll the diff to the requested line")
	}
}

func TestChangesMenuFirstOpenAndReplacement(t *testing.T) {
	var state threadpanel.ChangesState
	const path = "item.txt"
	data := threadpanel.ChangesData{Files: []threadpanel.ChangeFile{{Path: path, OldText: "one", NewText: "two"}}}
	var opened string
	onOpen := func(string) { t.Fatal("retired callback ran") }
	opts := threadpanel.ChangesOptions{Width: 520, OnOpenFileInTab: func(p string) { onOpen(p) }}
	tt := newChangesTester(t, &state, &data, &opts, 520, 640, theme.AppearanceLight, "en")
	row, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatal("missing file row")
	}
	tt.RightClickAt(row.Bounds.Center())
	tt.Frame()
	clickNamed(t, tt, "Show whole file")
	if !state.ShowFullFile[path] {
		t.Fatal("first context menu missed its switch")
	}
	tt.Key(0, ui.KeyEscape)
	onOpen = func(p string) { opened = p }
	state.Refresh()
	tt.Frame()
	hoverChangeRow(t, tt, path)
	clickCenter(t, tt, ui.RoleMenuButton, "File actions: "+path)
	tt.MoveTo(ui.Point{X: 5, Y: 630})
	tt.Frame()
	clickCenter(t, tt, ui.RoleMenuItem, "Open in main tab")
	if opened != path {
		t.Fatalf("new menu opened %q", opened)
	}
}
