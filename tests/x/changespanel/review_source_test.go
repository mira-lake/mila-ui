package changespanel_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func reviewPanel(t testing.TB, state *changespanel.State, data *changespanel.Data, prefs *changespanel.Prefs, opt changespanel.Options) (*ui.Tester, *ui.Signal[*changespanel.Data]) {
	t.Helper()
	src := ui.NewSignal(data)
	opt.Prefs = prefs
	tt := panelTester(t, func() { changespanel.Panel(state, src, opt) }, 800, 600)

	tt.SetLocale("en")
	for range 3 {
		tt.Frame()
	}
	return tt, src
}

func TestReviewSourceChanges(t *testing.T) {
	for _, action := range []string{"selection", "draft"} {
		for _, change := range []string{
			"revision", "revision-text", "text", "unversioned", "scope", "staging", "eviction", "removed",
			"RootPath", "OldPath", "Kind", "AllowStaging", "OldText",
		} {
			t.Run(action+"/"+change, func(t *testing.T) {
				f := changespanel.File{Path: "a.txt", Staged: true, Revision: "one", OldText: "old", NewText: "one"}
				if change == "unversioned" || change == "eviction" {
					f.Revision = ""
				}
				d := changespanel.Data{Files: []changespanel.File{f}, AllowStaging: true, ScopeOptions: []changespanel.Scope{changespanel.ScopeUncommitted}}
				var st changespanel.State
				st.ExpandAll(d.Files)
				tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAddNote: func(changespanel.ReviewNote) { t.Fatal("submitted outdated draft") }, OnAttachToChat: func(changespanel.SelectionRef) { t.Fatal("attached outdated selection") }})
				line, ok := tt.AccessNamed("one")
				if !ok {
					t.Fatal("missing new line")
				}
				tt.ClickAt(ui.Point{X: max(float32(4), line.Bounds.X-12), Y: line.Bounds.Center().Y})
				tt.Frame()
				if !tt.HasText("Attach to chat") {
					t.Fatal("selection missing")
				}
				var press ui.Point
				if action == "selection" && change == "revision" {
					a, ok := tt.AccessByRole(ui.RoleButton, "Attach to chat")
					if !ok {
						t.Fatal("missing attachment button")
					}
					press = a.Bounds.Center()
					tt.Press(press, 0)
				}
				if action == "draft" {
					clickCenter(t, tt, ui.RoleButton, "Add note")
					tt.Frame()
					tt.Type("original draft")
					tt.Frame()
					if field, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok || field.Value != "original draft" {
						t.Fatal("draft input missing")
					}
				}
				next := d
				switch change {
				case "RootPath":
					next.RootPath = "other"
				case "OldPath":
					f.OldPath = "original.txt"
				case "Kind":
					f.Kind = changespanel.FileRenamed
				case "AllowStaging":
					next.AllowStaging = false
				case "OldText":
					f.OldText = "new"
				case "revision-text":
					f.Revision, f.NewText = "two", "two"
				case "revision":
					f.Revision = "two"
				case "text":
					f.NewText = "two"
				case "unversioned":
					f.NewText = "two"
				case "scope":
					next.ScopeOptions = []changespanel.Scope{changespanel.ScopeBranch}
				case "staging":
					f.Staged = false
				case "eviction":
					st.SetExpanded(f.Path, false)
					for i := range 10 {
						next.Files = append(next.Files, changespanel.File{Path: fmt.Sprint(i), NewText: "other"})
					}
					src.Set(&next)
					st.ExpandAll(next.Files[1:])
					for range 3 {
						tt.Frame()
					}
					st.CollapseAll(next.Files[1:])
					tt.Frame()
					tt.Frame()
					st.SetExpanded(f.Path, true)
					f.NewText = "two"
				}
				updated := next
				updated.Files = []changespanel.File{f}
				if change == "unversioned" {
					updated.Files = append(updated.Files, changespanel.File{Path: f.Path, NewText: "other"})
				}
				if change == "removed" {
					updated.Files = nil
				}
				if action == "draft" && change == "revision" {
					tt.Compose("zhong", 5)
					tt.Frame()
				}
				src.Set(&updated)
				if press != (ui.Point{}) {
					tt.Release(press)
				}
				for range 4 {
					tt.Frame()
				}
				if tt.HasText("Attach to chat") {
					t.Error("selection survived source replacement")
				}
				if action == "draft" {
					if change == "revision" {
						tt.Key(ui.Ctrl, ui.KeyEnter)
						tt.Compose("", 0)
						tt.Frame()
						if field, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok || !field.Focused || field.Value != "original draft" {
							t.Fatal("lost draft during composition")
						}
						return
					}
					clickCenter(t, tt, ui.RoleButton, "Copy")
					if got := tt.Clipboard(); got != "original draft" {
						t.Errorf("draft copy = %q", got)
					}
					if tt.HasText("Add to queue") || !tt.HasText("The document changed. Notes still belong to their original version.") {
						t.Errorf("missing draft warning: %v", tt.Texts())
					}
				}
			})
		}
	}
}

func TestReviewHiddenTarget(t *testing.T) {
	d := changespanel.Data{Files: []changespanel.File{{Path: "a", IsTest: true}, {Path: "b"}}, Notes: []changespanel.ReviewNote{{Path: "a", Line: 3, Body: "hidden"}}}
	st := changespanel.State{NotesOpen: true}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{HideTests: true}, changespanel.Options{OnSelectFile: func(string) { t.Error("selected hidden file") }})
	clickCenter(t, tt, ui.RoleButton, "a:3")
	if st.SelectedPath != "" {
		t.Fatal("hidden file selected")
	}
}

func TestReviewGeneratedSides(t *testing.T) {
	d := changespanel.Data{AllowStaging: true, Files: []changespanel.File{{Path: "go.sum", Staged: true}, {Path: "go.sum"}}}
	st := changespanel.State{NoiseGroupOpen: true, SelectedPath: "go.sum"}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	check := func(role ui.AccessRole) {
		t.Helper()
		seen := 0
		for _, row := range tt.AccessAll() {
			if row.Role != role || !strings.HasPrefix(row.Name, "go.sum · ") {
				continue
			}
			seen++
			if row.Selected != strings.HasPrefix(row.Name, "go.sum · Changes") {
				t.Errorf("role %v, %q selected=%v", role, row.Name, row.Selected)
			}
		}
		if seen != 2 || !tt.HasText("go.sum · Staged") || !tt.HasText("go.sum · Changes") {
			t.Errorf("role %v missing sides: %v", role, formatAccess(tt))
		}
	}
	check(ui.RoleTreeItem)
	clickCenter(t, tt, ui.RoleButton, "List view")
	tt.Frame()
	check(ui.RoleListItem)
	clickCenter(t, tt, ui.RoleButton, "Tree view")
	tt.Frame()
	check(ui.RoleTreeItem)
}

func TestReviewQuickJumpFocus(t *testing.T) {
	var st changespanel.State
	tt, _ := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.go"}}}, &changespanel.Prefs{}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	for _, key := range []ui.Key{ui.KeyTab, ui.KeyDown, ui.KeyDown, ui.KeyEnter} {
		tt.Key(0, key)
		tt.Frame()
	}
	if st.SelectedPath != "c.go" {
		t.Fatalf("jumped to %q", st.SelectedPath)
	}
}

func TestReviewPreviewLayout(t *testing.T) {
	var st changespanel.State
	p := changespanel.Prefs{SplitMode: changespanel.DiffSplitSideBySide, WrapLines: true}
	st.SetExpanded("a", true)
	tt, _ := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "one"}}}, &p, changespanel.Options{})
	a, ok := tt.AccessByRole(ui.RoleSplitter, "File index divider")
	if !ok || st.DiffState.Layout != editor.DiffSplit {
		t.Fatal("missing split layout")
	}
	point := a.Bounds.Center()
	tt.Press(point, 0)
	tt.Frame()
	point.X -= 110
	tt.MoveTo(point)
	tt.Frame()
	tt.Frame()
	if p.IndexWidth < 300 || st.DiffState.Layout != editor.DiffUnified {
		t.Errorf("preview width %v, layout %v", p.IndexWidth, st.DiffState.Layout)
	}
	tt.Release(point)
}

func TestReviewDiffTab(t *testing.T) {
	var st changespanel.DiffViewState
	f := changespanel.File{Path: "a", OldText: "before", NewText: strings.Repeat("word ", 100) + "\nend"}
	src := ui.NewSignal(&f)
	tt := panelTester(t, func() { changespanel.DiffView(&st, src, changespanel.DiffViewOptions{}) }, 520, 500)

	tt.SetLocale("en")
	for range 3 {
		tt.Frame()
	}
	before := st.Diff.LineTop(editor.DiffNew, 1)
	st.Diff.Wrap = true
	st.Refresh()
	for range 3 {
		tt.Frame()
	}
	if after := st.Diff.LineTop(editor.DiffNew, 1); after <= before {
		t.Errorf("wrap height %v -> %v", before, after)
	}
	f2 := f
	f2.Kind = changespanel.FileBinary
	src.Set(&f2)
	for range 3 {
		tt.Frame()
	}
	if st.Diff.New != nil || !tt.HasText("Binary") {
		t.Errorf("binary diff: %v", tt.Texts())
	}
}

func BenchmarkReviewUpdate(b *testing.B) {
	for _, mode := range []string{"width", "notes", "height"} {
		b.Run(mode, func(b *testing.B) {
			var st changespanel.State
			var tt *ui.Tester
			d := changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "one"}}}
			if mode == "height" {
				var tab changespanel.DiffViewState
				tt = panelTester(b, func() { changespanel.DiffView(&tab, ui.NewSignal(&d.Files[0]), changespanel.DiffViewOptions{}) }, 800, 600)
			} else {
				if mode == "notes" {
					for i := range 100 {
						d.Notes = append(d.Notes, changespanel.ReviewNote{ID: fmt.Sprint(i), Body: strings.Repeat("a", 2048)})
					}
				} else {
					for i := range 100 {
						d.Files = append(d.Files, changespanel.File{Path: fmt.Sprint(i)})
					}
				}
				tt, _ = reviewPanel(b, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
			}
			for range 3 {
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch mode {
				case "notes":
					st.Refresh()
				case "width":
					tt.Resize(800+float32(i%2), 600)
				case "height":
					tt.Resize(800, 600+float32(i%2))
				}
				tt.Frame()
				tt.Frame()
			}
		})
	}
}

func TestReviewOuterScroll(t *testing.T) {
	testReviewOuterScroll(t, true)
}

func TestReviewCollapsedOuterScroll(t *testing.T) {
	testReviewOuterScroll(t, false)
}

func testReviewOuterScroll(t *testing.T, expanded bool) {
	const path = "a"
	d := changespanel.Data{Files: []changespanel.File{{Path: path, NewText: strings.Repeat("a\n", 120)}}, Notes: []changespanel.ReviewNote{{ID: "one", Path: path, Line: 110, Body: "note"}}}
	st := changespanel.State{NotesOpen: true, ShowFullFile: map[string]bool{path: true}}
	if expanded {
		st.ExpandAll(d.Files)
	}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleButton, "a:110")
	for range 4 {
		tt.Frame()
	}
	if st.Scroll.Y() < 1000 {
		t.Errorf("outer scroll %v", st.Scroll.Y())
	}
}

func TestReviewSavedAnchor(t *testing.T) {
	for _, line := range []int{1, 2} {
		t.Run(fmt.Sprintf("line-%d", line), func(t *testing.T) {
			f := changespanel.File{Path: "a", NewText: "one"}
			note := changespanel.ReviewNote{ID: "same", Path: "a", Line: 1, Body: "keep"}
			d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}}
			var st changespanel.State
			st.ExpandAll(d.Files)
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
			if !tt.HasText("keep") {
				t.Fatal("missing annotation")
			}
			f.NewText = "two"
			if line == 2 {
				f.NewText += "\nthree"
			}
			note.Line = line
			src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}})
			tt.Frame()
			if tt.HasText("keep") != (line == 2) {
				t.Fatal("only a replacement anchor should appear on new text")
			}
		})
	}
}

func TestReviewPresentationKeepsSource(t *testing.T) {
	for _, change := range []string{"IgnoreWhitespace", "Language"} {
		for _, action := range []string{"selection", "draft"} {
			t.Run(change+"/"+action, func(t *testing.T) {
				f := changespanel.File{Path: "a.txt", Revision: "v", OldText: "  shared\nold", NewText: "shared\none"}
				d := changespanel.Data{Files: []changespanel.File{f}}
				var st changespanel.State
				st.ExpandAll(d.Files)
				prefs := &changespanel.Prefs{IndexClosed: true}
				var attached changespanel.SelectionRef
				var added changespanel.ReviewNote
				tt, src := reviewPanel(t, &st, &d, prefs, changespanel.Options{
					OnAttachToChat: func(ref changespanel.SelectionRef) { attached = ref },
					OnAddNote:      func(n changespanel.ReviewNote) { added = n },
				})
				line, ok := tt.AccessNamed("one")
				if !ok {
					t.Fatal("missing new line")
				}
				tt.ClickAt(ui.Point{X: max(float32(4), line.Bounds.X-12), Y: line.Bounds.Center().Y})
				tt.Frame()
				if !tt.HasText("Attach to chat") {
					t.Fatal("selection missing")
				}
				if action == "draft" {
					clickCenter(t, tt, ui.RoleButton, "Add note")
					tt.Frame()
					tt.Type("keep draft")
					tt.Frame()
				}
				if change == "IgnoreWhitespace" {
					prefs.IgnoreWhitespace = true
					st.Refresh()
				} else {
					f.Language = "go"
					src.Set(&changespanel.Data{Files: []changespanel.File{f}})
				}
				for range 4 {
					tt.Frame()
				}
				if action == "selection" {
					clickCenter(t, tt, ui.RoleButton, "Attach to chat")
					if attached.Snippet != "one" || attached.StartLine != 2 {
						t.Errorf("attachment = %+v", attached)
					}
				} else {
					clickCenter(t, tt, ui.RoleButton, "Add to queue")
					if added.Body != "keep draft" || added.Line != 2 {
						t.Errorf("submitted note = %+v", added)
					}
				}
			})
		}
	}
}

func TestDiffViewLanguageKeepsSelection(t *testing.T) {
	var st changespanel.DiffViewState
	st.Diff.LineSelection = true
	f := changespanel.File{Path: "a.txt", OldText: "old", NewText: "one"}
	src := ui.NewSignal(&f)
	tt := panelTester(t, func() { changespanel.DiffView(&st, src, changespanel.DiffViewOptions{}) }, 520, 500)
	tt.Frame()
	selection := editor.DiffLineRange{Side: editor.DiffNew}
	st.Diff.SetSelectedLines(selection, true)
	next := f
	next.Language = "go"
	src.Set(&next)
	tt.Frame()
	tt.Frame()
	if got, ok := st.Diff.SelectedLines(); !ok || got != selection {
		t.Errorf("selection after language change = %v, %v", got, ok)
	}
}

func TestFileActionsStayOnOriginalSource(t *testing.T) {
	for _, action := range []string{"menu", "context", "viewed"} {
		t.Run(action, func(t *testing.T) {
			var st changespanel.State
			d := changespanel.Data{RootPath: "before", Files: []changespanel.File{{Path: "a", NewText: "one"}}}
			calls := 0
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnRevertFile:   func(string) { calls++ },
				OnViewedChange: func(string, string, bool) { calls++ },
			})
			target, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: a")
			if !ok {
				t.Fatal("missing viewed button")
			}
			p := target.Bounds.Center()
			if action != "viewed" {
				if action == "context" {
					header, ok := tt.AccessByRole(ui.RoleButton, "a")
					if !ok {
						t.Fatal("missing file header")
					}
					tt.RightClickAt(header.Bounds.Center())
					tt.Frame()
				} else {
					tt.MoveTo(p)
					tt.Frame()
					clickCenter(t, tt, ui.RoleMenuButton, "File actions: a")
				}
				r, ok := tt.Find("Revert file")
				if !ok {
					t.Fatal("missing revert")
				}
				p = r.Center()
			}
			tt.Press(p, 0)
			next := d
			if action == "context" {
				next.Files = []changespanel.File{{Path: "a", NewText: "two"}}
			} else {
				next.RootPath = "after"
			}
			src.Set(&next)
			tt.Frame()
			tt.Release(p)
			tt.Frame()
			if calls != 0 {
				t.Fatal("action crossed source boundary")
			}
			if tt.HasText("Revert file") {
				t.Fatal("stale menu still open")
			}
			if action == "viewed" {
				clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a")
			} else {
				header, ok := tt.AccessByRole(ui.RoleButton, "a")
				if !ok {
					t.Fatal("missing refreshed header")
				}
				if action == "context" {
					tt.RightClickAt(header.Bounds.Center())
					tt.Frame()
				} else {
					tt.MoveTo(header.Bounds.Center())
					tt.Frame()
					clickCenter(t, tt, ui.RoleMenuButton, "File actions: a")
				}
				if err := tt.Click("Revert file"); err != nil {
					t.Fatal(err)
				}
			}
			if calls != 1 {
				t.Fatalf("fresh action calls=%d", calls)
			}
		})
	}
}

func TestDraftRetainsOriginalLine(t *testing.T) {
	var st changespanel.State
	d := changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "one\ntwo"}}}
	st.ExpandAll(d.Files)
	var added changespanel.ReviewNote
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAddNote: func(n changespanel.ReviewNote) { added = n }})
	open := func(line int) {
		row, ok := tt.AccessNamed([]string{"one", "two"}[line])
		if !ok {
			t.Fatal("missing line")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X - 12, Y: row.Bounds.Center().Y})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		for range 3 {
			tt.Frame()
		}
	}
	open(0)
	open(1)
	tt.Type("keep")
	open(0)
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok || field.Value != "keep" || !field.Focused {
		t.Fatalf("draft value=%q focused=%t", field.Value, field.Focused)
	}
	clickCenter(t, tt, ui.RoleButton, "Add to queue")
	if added.Line != 2 || added.Body != "keep" {
		t.Fatalf("submitted %+v", added)
	}
}

func TestShortDiffTabShowsLastLine(t *testing.T) {
	var st changespanel.DiffViewState
	f := ui.NewSignal(&changespanel.File{Path: "a", NewText: strings.Repeat("one\n", 60) + "last"})
	tt := panelTester(t, func() { changespanel.DiffView(&st, f, changespanel.DiffViewOptions{}) }, 500, 120)
	for range 4 {
		tt.Frame()
	}
	st.Diff.SetScrollY(st.Diff.LineTop(editor.DiffNew, 60))
	for range 3 {
		tt.Frame()
	}
	last, ok := tt.AccessNamed("last")
	if !ok || last.Bounds.H <= 0 || last.Bounds.Y+last.Bounds.H > 120 {
		t.Fatalf("last line visible=%t bounds=%v", ok, last.Bounds)
	}
}

func TestReviewMenuClosesWhenRowLeaves(t *testing.T) {
	var st changespanel.State
	d := changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "one"}}}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{OnRevertFile: func(string) {}})
	target, ok := tt.AccessByRole(ui.RoleButton, "a")
	if !ok {
		t.Fatal("missing header")
	}
	tt.MoveTo(target.Bounds.Center())
	tt.Frame()
	clickCenter(t, tt, ui.RoleMenuButton, "File actions: a")
	if !tt.HasText("Revert file") {
		t.Fatal("menu missing")
	}
	for _, filter := range []string{"other", ""} {
		st.FilterQuery = filter
		st.Refresh()
		tt.Frame()
		tt.Frame()
	}
	if tt.HasText("Revert file") {
		t.Fatal("menu reopened")
	}
}

func TestReviewSendOwnsStagingFlag(t *testing.T) {
	st := changespanel.State{NotesOpen: true}
	staged := true
	d := changespanel.Data{
		AllowStaging: true,
		Files:        []changespanel.File{{Path: "a", Staged: true}},
		Notes:        []changespanel.ReviewNote{{ID: "n", Path: "a", Staged: &staged, Body: "note"}},
	}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(notes []changespanel.ReviewNote) { *notes[0].Staged = false }})
	clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
	if !staged {
		t.Fatal("callback modified original staging flag")
	}
}

func TestFileHeaderRefreshPreservesInteraction(t *testing.T) {
	for _, mode := range []string{"focus", "hover", "open"} {
		t.Run(mode, func(t *testing.T) {
			var st changespanel.State
			calls := 0
			d := changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "one"}}}
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnOpenFileInTab: func(string) { calls++ }})
			header, ok := tt.AccessByRole(ui.RoleButton, "a")
			if !ok {
				t.Fatal("missing header")
			}
			tt.MoveTo(header.Bounds.Center())
			tt.Frame()
			if mode == "focus" {
				if err := tt.Focus("a"); err != nil {
					t.Fatal(err)
				}
			}
			open, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: a")
			if !ok {
				t.Fatal("missing open button")
			}
			p := open.Bounds.Center()
			if mode == "open" {
				tt.Press(p, 0)
			}
			src.Set(&changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: "two"}}})
			if mode == "open" {
				tt.Release(p)
			}
			tt.Frame()
			next, ok := tt.AccessByRole(ui.RoleButton, "a")
			if !ok || next.ID != header.ID {
				t.Error("header was replaced")
			}
			if mode == "focus" && !next.Focused {
				t.Error("lost keyboard focus")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: a"); !ok {
				t.Error("lost hover")
			}
			if calls != 0 {
				t.Error("opened replacement")
			}
			if mode == "open" {
				clickCenter(t, tt, ui.RoleButton, "Open in main tab: a")
				if calls != 1 {
					t.Fatalf("fresh open calls=%d", calls)
				}
			}
		})
	}
}

func TestDraftReturnsThroughHiddenFile(t *testing.T) {
	for _, mode := range []string{"filter", "noise", "tests", "collapsed", "context"} {
		t.Run(mode, func(t *testing.T) {
			st := changespanel.State{NoiseGroupOpen: true}
			prefs := &changespanel.Prefs{IndexClosed: true}
			d := changespanel.Data{Files: []changespanel.File{{Path: "a.go", NewText: "first", IsGenerated: mode == "noise", IsTest: mode == "tests"}, {Path: "b.go", NewText: "second"}}}
			if mode == "context" {
				st.ShowFullFile = map[string]bool{"a.go": true}
				unchanged := "first\n" + strings.Repeat("same\n", 9)
				d.Files[0].OldText = unchanged + "before"
				d.Files[0].NewText = unchanged + "after"
			}
			st.ExpandAll(d.Files)
			tt, _ := reviewPanel(t, &st, &d, prefs, changespanel.Options{OnAddNote: func(changespanel.ReviewNote) {}})
			add := func(text string) {
				row, ok := tt.AccessNamed(text)
				if !ok {
					t.Fatalf("missing line %s", text)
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
			switch mode {
			case "filter":
				st.FilterQuery = "b.go"
			case "noise":
				st.NoiseGroupOpen = false
			case "tests":
				prefs.HideTests = true
			case "collapsed":
				st.SetExpanded("a.go", false)
			case "context":
				delete(st.ShowFullFile, "a.go")
			}
			st.Refresh()
			for range 3 {
				tt.Frame()
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); ok {
				t.Fatal("draft not hidden")
			}
			add("second")
			field, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
			if !ok || !field.Focused || field.Value != "keep" {
				t.Fatalf("draft visible=%t focused=%t value=%q", ok, field.Focused, field.Value)
			}
			if mode == "tests" {
				clickCenter(t, tt, ui.RoleButton, "Cancel")
				tt.Frame()
				if _, visible := tt.AccessByRole(ui.RoleButton, "a.go"); visible || !prefs.HideTests {
					t.Fatal("draft changed the test filter")
				}
			}
		})
	}
}

func TestReviewWrappedFirstJump(t *testing.T) {
	st := changespanel.State{NotesOpen: true, ShowFullFile: map[string]bool{"a": true}}
	d := changespanel.Data{Files: []changespanel.File{{Path: "a", NewText: strings.Repeat(strings.Repeat("word ", 60)+"\n", 109) + "destination\nmore"}}, Notes: []changespanel.ReviewNote{{ID: "one", Path: "a", Line: 110, Body: "note"}}}
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{WrapLines: true}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleButton, "a:110")
	for range 6 {
		tt.Frame()
	}
	row, ok := tt.AccessNamed("destination")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y > 500 || row.Bounds.H <= 0 {
		t.Fatalf("destination bounds=%v scroll=%v", row.Bounds, st.Scroll.Y())
	}
}

func TestReviewQuickJumpLiveUpdate(t *testing.T) {
	for _, mode := range []string{"revision", "removed"} {
		t.Run(mode, func(t *testing.T) {
			var st changespanel.State
			files := []changespanel.File{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.go"}}
			var jumped string
			tt, src := reviewPanel(t, &st, &changespanel.Data{Files: files}, &changespanel.Prefs{}, changespanel.Options{OnSelectFile: func(path string) { jumped = path }})
			clickCenter(t, tt, ui.RoleButton, "Jump to file")
			for _, key := range []ui.Key{ui.KeyTab, ui.KeyDown, ui.KeyDown} {
				tt.Key(0, key)
				tt.Frame()
			}
			next := append([]changespanel.File(nil), files...)
			next[0].Revision = "new"
			want := "c.go"
			if mode == "removed" {
				next = next[:2]
				want = ""
			}
			src.Set(&changespanel.Data{Files: next})
			if mode == "removed" {
				tt.Frame()
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if jumped != want {
				t.Fatalf("jumped to %q, want %q", jumped, want)
			}
			if mode == "removed" {
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if jumped == "" {
					t.Fatal("arrow navigation did not restore a jump target")
				}
			}
		})
	}
}

func TestReviewStaleDraftKeepsNewSelection(t *testing.T) {
	var st changespanel.State
	f := changespanel.File{Path: "a.txt", Revision: "one", OldText: "old", NewText: "one"}
	st.SetExpanded(f.Path, true)
	tt, src := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{f}}, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAddNote: func(changespanel.ReviewNote) {}})
	selectLine := func(text string) {
		line, ok := tt.AccessNamed(text)
		if !ok {
			t.Fatalf("missing line %q", text)
		}
		tt.ClickAt(ui.Point{X: max(float32(4), line.Bounds.X-12), Y: line.Bounds.Center().Y})
		tt.Frame()
	}
	selectLine("one")
	clickCenter(t, tt, ui.RoleButton, "Add note")
	tt.Frame()
	tt.Type("original draft")
	tt.Frame()
	f.Revision, f.NewText = "two", "two"
	src.Set(&changespanel.Data{Files: []changespanel.File{f}})
	tt.Frame()
	tt.Frame()
	selectLine("two")
	btn, ok := tt.AccessByRole(ui.RoleButton, "Add note")
	if !ok {
		t.Fatal("no selection toolbar")
	}
	if !btn.Disabled {
		t.Error("stale draft permits another note")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Add note"); !ok {
		t.Fatal("lost new selection")
	}

	clickCenter(t, tt, ui.RoleButton, "Cancel")
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Add note"); !ok || btn.Disabled {
		t.Fatal("selection did not become commentable after discarding the stale draft")
	}
}

func TestReviewQuickJumpFirstAsyncMatch(t *testing.T) {
	var st changespanel.State
	tt, src := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{{Path: "a.go"}}}, &changespanel.Prefs{}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	tt.Type("foo")
	tt.Frame()
	if !tt.Focused("Jump to file") {
		t.Fatal("search lost focus")
	}
	src.Set(&changespanel.Data{Files: []changespanel.File{{Path: "a.go"}, {Path: "foo.go"}}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if st.SelectedPath != "foo.go" {
		t.Fatalf("selected %q, want foo.go", st.SelectedPath)
	}
}

func TestReviewIndexFollowsFileChanges(t *testing.T) {
	a, b := changespanel.File{Path: "a.go", Added: 1}, changespanel.File{Path: "b.go", Added: 2}
	st := changespanel.State{SelectedPath: a.Path}
	tt, src := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{a, b}}, &changespanel.Prefs{}, changespanel.Options{})
	check := func(name string) {
		t.Helper()
		tt.Frame()
		for _, row := range tt.AccessAll() {
			if row.Role == ui.RoleTreeItem && strings.HasPrefix(row.Name, name+" · ") {
				if !row.Selected {
					t.Fatalf("row %q was not selected", row.Name)
				}
				return
			}
		}
		t.Fatalf("missing row %s", name)
	}
	check(a.Path)
	st.SelectedPath = b.Path
	st.Refresh()
	check(b.Path)
	src.Set(&changespanel.Data{Files: []changespanel.File{a}})
	tt.Frame()
	src.Set(&changespanel.Data{Files: []changespanel.File{a, b}})
	check(b.Path)
}
