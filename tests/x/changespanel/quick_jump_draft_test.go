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
	if target != "foo_test.go" || len(calls) != 1 || calls[0] != "foo_test.go" || st.SelectedPath != "foo_test.go" {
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

func TestBlankDraftDoesNotHijackNewNote(t *testing.T) {
	d := changespanel.Data{Files: []changespanel.File{
		{Path: "a", NewText: "first"},
		{Path: "b", NewText: "second"},
	}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	var got []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
		OnAddNote: func(n changespanel.ReviewNote) { got = append(got, n) },
	})
	open := func(text string) {
		t.Helper()
		r, ok := tt.AccessNamed(text)
		if !ok {
			t.Fatal(text)
		}
		tt.ClickAt(ui.Point{X: r.Bounds.X - 12, Y: r.Bounds.Center().Y})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		for range 3 {
			tt.Frame()
		}
	}
	open("first")
	tt.Type(" ")
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Add to queue"); !ok || !a.Disabled {
		t.Fatal("expected empty draft")
	}
	st.SetExpanded("a", false)
	for range 3 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); ok {
		t.Fatal("draft still visible")
	}
	open("second")
	tt.Type("review")
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if len(got) != 1 || got[0].Path != "b" || got[0].Body != "review" {
		t.Fatalf("got %+v", got)
	}
}

func TestRevealedDraftRespectsShowWholeFileOff(t *testing.T) {
	const tail = "\n1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12"
	files := []changespanel.File{
		{Path: "a.txt", OldText: "old" + tail, NewText: "first" + tail},
		{Path: "b.txt", NewText: "second"},
	}
	st := changespanel.State{ShowFullFile: map[string]bool{"a.txt": true}}
	st.ExpandAll(files)
	tt, _ := reviewPanel(t, &st, &changespanel.Data{Files: files}, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
		OnAddNote: func(changespanel.ReviewNote) {},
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
	st.SetExpanded("a.txt", false)
	for range 3 {
		tt.Frame()
	}
	add("second")
	st.SetExpanded("a.txt", true)
	for range 3 {
		tt.Frame()
	}
	if _, ok := tt.AccessNamed("12"); !ok {
		t.Fatal("missing full context")
	}
	header, ok := tt.AccessByRole(ui.RoleButton, "a.txt")
	if !ok {
		t.Fatal("missing header")
	}
	tt.RightClickAt(header.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Show whole file"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if st.ShowFullFile["a.txt"] {
		t.Fatal("switch still set")
	}
	for range 3 {
		tt.Frame()
	}
	_, present := tt.AccessNamed("12")
	if !tt.HasText("unmodified lines") || present {
		t.Fatalf("ShowFullFile=%v tail=%v folded=%v", st.ShowFullFile, present, tt.HasText("unmodified lines"))
	}
}
