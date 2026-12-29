package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestQuickJumpRevealsSelectionAfterTyping(t *testing.T) {
	files := []changespanel.File{{Path: "start.txt"}}
	for c := 'A'; c <= 'Z'; c++ {
		files = append(files, changespanel.File{Path: "find" + string(c) + ".go"})
	}
	var st changespanel.State
	tt, _ := reviewPanel(t, &st, &changespanel.Data{Files: files}, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	start, ok := tt.AccessByRole(ui.RoleListItem, "start.txt")
	if !ok || !start.Selected {
		t.Fatal("missing initial selection")
	}
	tt.Wheel(start.Bounds.Center(), 0, 420, true, 0)
	tt.Frame()
	if r, ok := tt.AccessByRole(ui.RoleListItem, "findA.go"); ok && r.Bounds.H > 0 {
		t.Fatal("list did not scroll")
	}
	tt.Type("find")
	for range 3 {
		tt.Frame()
	}
	first, ok := tt.AccessByRole(ui.RoleListItem, "findA.go")
	visible := ok && first.Selected && first.Bounds.H > 0
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !visible || st.SelectedPath != "findA.go" {
		t.Fatalf("visible=%v selected=%q", visible, st.SelectedPath)
	}
}

func TestQuickJumpAllowsRevealedDraftTestFile(t *testing.T) {
	files := []changespanel.File{
		{Path: "foo_test.go", IsTest: true, NewText: "first"},
		{Path: "foo.go", NewText: "second"},
	}
	var st changespanel.State
	st.ExpandAll(files)
	prefs := &changespanel.Prefs{IndexClosed: true}
	var calls []string
	tt, _ := reviewPanel(t, &st, &changespanel.Data{Files: files}, prefs, changespanel.Options{
		OnAddNote:    func(changespanel.ReviewNote) {},
		OnSelectFile: func(path string) { calls = append(calls, path) },
	})
	add := func(text string) {
		t.Helper()
		row, ok := tt.AccessNamed(text)
		if !ok {
			t.Fatalf("missing %s", text)
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X - 12, Y: row.Bounds.Center().Y})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		for range 4 {
			tt.Frame()
		}
	}
	add("first")
	tt.Type("keep")
	tt.Frame()
	prefs.HideTests = true
	st.Refresh()
	for range 3 {
		tt.Frame()
	}
	add("second")
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	tt.Type("foo")
	tt.Frame()
	var target string
	for _, row := range tt.AccessAll() {
		if row.Role == ui.RoleListItem && row.Selected {
			target = row.Name
		}
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("popover still open")
	}
	if target == "" || len(calls) != 1 || calls[0] != target || st.SelectedPath != target {
		t.Fatalf("target=%q calls=%v selected=%q", target, calls, st.SelectedPath)
	}
}

func TestQuickJumpKeepsSelectionOnFirstVisibleAndUnstagedFlag(t *testing.T) {
	for _, mode := range []string{"first-visible", "same-file"} {
		t.Run(mode, func(t *testing.T) {
			var st changespanel.State
			var calls []string
			f := changespanel.File{Path: "b.go", Revision: "r1", NewText: "b"}
			hidden := changespanel.File{Path: "a_test.go", IsTest: true}
			files := []changespanel.File{hidden}
			if mode == "same-file" {
				files = append(files, f)
			}
			tt, src := reviewPanel(t, &st, &changespanel.Data{Files: files}, &changespanel.Prefs{HideTests: true}, changespanel.Options{
				OnSelectFile: func(p string) { calls = append(calls, p) },
			})
			clickCenter(t, tt, ui.RoleButton, "Jump to file")
			if mode == "same-file" {
				tt.Type("b.go")
				tt.Frame()
				before, ok := tt.AccessByRole(ui.RoleListItem, "b.go")
				if !ok || !before.Selected {
					t.Fatal("missing initial b.go selection")
				}
				f.Staged = true
			}
			src.Set(&changespanel.Data{Files: []changespanel.File{hidden, f}})
			tt.Frame()
			if !tt.Focused("Jump to file") {
				t.Fatal("search lost focus")
			}
			row, ok := tt.AccessByRole(ui.RoleListItem, "b.go")
			if !ok || row.Bounds.H == 0 {
				t.Fatal("b.go missing from results")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !row.Selected || len(calls) != 1 || calls[0] != f.Path || st.SelectedPath != f.Path {
				t.Fatalf("highlight=%v calls=%v selected=%q", row.Selected, calls, st.SelectedPath)
			}
		})
	}
}
