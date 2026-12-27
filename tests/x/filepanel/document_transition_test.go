package filepanel_test

import (
	"context"
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDocumentTransitionPanel(t *testing.T) {
	for _, path := range []string{"a.go", "a.md"} {
		for _, undo := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/undo=%v", path, undo), func(t *testing.T) {
				var state filepanel.State
				var saved []string
				var done func(string, error)
				data := filepanel.Data{Document: &filepanel.Document{Path: path, Revision: "1", Content: "A"}}
				opts := filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					done = complete
					saved = append(saved, req.Content)
				}}
				tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 560, "en")
				clickEditorBody(t, tt, path)
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("B")
				tt.Frame()
				tt.Advance(time.Second)
				tt.Frame()
				if !slices.Equal(saved, []string{"B"}) {
					t.Fatalf("initial save %q", saved)
				}
				if undo {
					tt.Key(ui.Cmd, ui.KeyZ)
					tt.Frame()
					data.Document = &filepanel.Document{Path: "other.go"}
					state.Refresh()
					tt.Frame()
					if len(saved) != 1 {
						t.Fatal("overlapping departure write")
					}
					done("2", nil)
					if !slices.Equal(saved, []string{"B", "A"}) {
						t.Fatalf("missing final undo: %q", saved)
					}
					return
				}
				tt.Type("C")
				tt.Frame()
				data.Document = &filepanel.Document{Path: path, Loading: true}
				state.Refresh()
				tt.Frame()
				done("2", nil)
				data.Document = &filepanel.Document{Path: path, Revision: "2", Content: "B"}
				state.Refresh()
				tt.Frame()
				tt.Advance(time.Second)
				tt.Frame()
				if !state.HasUnsavedChanges(path) || !slices.Equal(saved, []string{"B", "BC"}) {
					t.Fatalf("lost newer text, saves %q", saved)
				}
			})
		}
	}
}

func TestDocumentTransitionPreview(t *testing.T) {
	for _, panel := range []bool{true, false} {
		t.Run(fmt.Sprint(panel), func(t *testing.T) {
			prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: true, DisablePreview: true}
			doc := &filepanel.Document{Path: "a.html", Content: "A", Revision: "1"}
			var saved []string
			save := func(req filepanel.SaveRequest, complete func(string, error)) {
				saved = append(saved, req.Content)
			}
			var refresh func()
			var tt *ui.Tester
			if panel {
				var st filepanel.State
				tt = newFilesTester(t, &st, &filepanel.Data{Document: doc}, &filepanel.Options{Prefs: prefs, OnSave: save}, theme.AppearanceLight, 760, 560, "en")
				refresh = st.Refresh
			} else {
				var st filepanel.ViewState
				sig := ui.NewSignal(doc)
				tt = panelTester(t, func() {
					filepanel.View(&st, sig, filepanel.ViewOptions{Prefs: prefs, OnSave: save, RenderHTML: func(filepanel.Document) {}})
				}, 760, 560)
				tt.Frame()
				refresh = st.Refresh
			}
			clickEditorBody(t, tt, doc.Path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("B")
			tt.Frame()
			prefs.DisablePreview = false
			refresh()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if !slices.Equal(saved, []string{"B"}) {
				t.Fatalf("preview saves %q", saved)
			}
		})
	}
}

func TestDocumentTransitionFailure(t *testing.T) {
	for _, path := range []string{"a.go", "a.md"} {
		t.Run(path, func(t *testing.T) {
			var st filepanel.ViewState
			d := ui.NewSignal(&filepanel.Document{Path: path, Revision: "1", Content: "A"})
			prefs := &filepanel.Prefs{AutoSave: true}
			tt := panelTester(t, func() {
				filepanel.View(&st, d, filepanel.ViewOptions{Prefs: prefs, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					p := req.Path
					complete("", context.Canceled)
					d.Set(&filepanel.Document{Path: p, Error: "full"})
				}})
			}, 760, 560)
			tt.SetLocale("en")
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("B")
			tt.Frame()
			d.Set(&filepanel.Document{Path: path, Revision: "2", Content: "remote"})
			tt.Frame()
			if _, ok := tt.Find("Unsaved changes"); !ok {
				t.Error("conflict hid dirty indicator")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Error("conflict hid Save")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if !tt.HasText("full") || !st.HasUnsavedChanges() {
				t.Error("error must leave draft dirty")
			}
			d.Set(&filepanel.Document{Path: path, Revision: "3", Content: "remote"})
			tt.Frame()
			if got := fileViewText(&st, path); got != "B" {
				t.Fatalf("recovered %q", got)
			}
		})
	}
}

func TestDocumentTransitionMetadata(t *testing.T) {
	var st filepanel.ViewState
	d := ui.NewSignal(&filepanel.Document{Path: "a.go", Revision: "1"})
	tt := panelTester(t, func() { filepanel.View(&st, d, filepanel.ViewOptions{}) }, 760, 560)
	tt.SetLocale("en")
	tt.Frame()
	buf := st.Code.Buffer
	d.Set(&filepanel.Document{Path: "a.go", Revision: "1", Language: "json"})
	tt.Frame()
	if st.Code.Buffer != buf || buf.Language() != editor.LanguageNamed("json") {
		t.Error("language did not follow document")
	}
	clickNamed(t, tt, "File view options")
	if _, ok := tt.AccessByRole(ui.RoleMenu, "File view options"); !ok {
		t.Fatal("menu did not open")
	}
	prior := d.Peek()
	d.Set(&filepanel.Document{Path: "a.go", Loading: true})
	tt.Frame()
	d.Set(prior)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenu, "File view options"); ok {
		t.Error("menu reopened")
	}
}

func TestDocumentTransitionTree(t *testing.T) {
	var st filepanel.State
	prefs := &filepanel.Prefs{}
	data := filepanel.Data{RootPath: "a", Tree: []*filetree.FileNode{{ID: "d", Path: "d", Name: "d", Directory: true, ContainsChanges: true}}, Document: &filepanel.Document{Path: "d/a.go"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: prefs}, theme.AppearanceLight, 960, 560, "en")
	refresh := func() { st.Refresh(); tt.Frame() }
	for _, id := range []string{"old", "new"} {
		if !st.Tree.Apply(st.Tree.Begin(st.Tree.Nodes[0]), []*filetree.FileNode{{Path: "d/a.go", ID: id, Name: "a.go", Modified: true}, {Path: "d/b.go", ID: "b", Name: "b.go"}}, "") {
			t.Fatal("apply failed")
		}
		refresh()
		if st.Tree.Active().ID != id {
			t.Errorf("selected %q, want %q", st.Tree.Active().ID, id)
		}
	}
	prefs.FilterChangedOnly = true
	refresh()
	if len(st.Tree.Nodes[0].Children) != 1 {
		t.Error("unmodified lazy child in filter")
	}
	st.Tree.Nodes[0].Expanded = false
	data.Tree[0].StatusLabel = "update"
	refresh()
	if st.Tree.Nodes[0].Expanded {
		t.Error("collapsed directory reopened")
	}
	prefs.FilterChangedOnly = false
	refresh()
	if len(st.Tree.Nodes[0].Children) != 2 {
		t.Error("lost lazy children")
	}
	prefs.TreeClosed = true
	data.RootPath = "b"
	refresh()
	if len(st.Tree.Nodes) != 0 {
		t.Error("old workspace retained")
	}
}

func TestDocumentTransitionActions(t *testing.T) {
	st := filepanel.State{PreviewTab: true}
	data := filepanel.Data{RootPath: "a", Tree: sampleFilesTree(), Document: &filepanel.Document{Path: "README.md", Content: "original"}}
	var opened, single, batch int
	var selected string
	tt := newFilesTester(t, &st, &data, &filepanel.Options{OnOpenInTab: func(string) { opened++ }, OnSelectFile: func(p string) { selected = p }, OnCloseFile: func(string) { single++ }, OnCloseFiles: func([]string) { batch++ }}, theme.AppearanceLight, 960, 560, "en")
	btn, _ := tt.AccessByRole(ui.RoleButton, "Open in Tab")
	p := ui.Point{X: btn.Bounds.X + 10, Y: btn.Bounds.Y + 10}
	tt.Press(p, 0)
	data.RootPath = "b"
	st.Refresh()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if opened != 0 {
		t.Error("press crossed workspace")
	}
	clickNamed(t, tt, "Open in Tab")
	if opened != 1 {
		t.Error("fresh click failed")
	}
	clickNamed(t, tt, "guide.md")
	if selected != "docs/guide.md" {
		t.Fatalf("selected %q", selected)
	}
	data.Document = &filepanel.Document{Path: selected}
	st.Refresh()
	tt.Frame()
	if st.PreviewPath != selected {
		t.Error("lost pending preview")
	}
	clickEditorBody(t, tt, selected)
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if single != 1 || batch != 0 {
		t.Errorf("close callbacks %d/%d", single, batch)
	}
	clickNamed(t, tt, "Search files")
	tt.Type("guide")
	tt.Frame()
	clickNamed(t, tt, "Collapse all")
	clickNamed(t, tt, "Search files")
	tt.Type("x")
	tt.Frame()
	if st.Tree.Query != "x" {
		t.Errorf("stale query %q", st.Tree.Query)
	}
}

func TestDocumentTransitionImage(t *testing.T) {
	var st filepanel.State
	data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.svg", Image: solidTestBitmap(8, 8, color.RGBA{A: 255})}})
	shown := ui.NewSignal(false)
	tt := panelTester(t, func() {
		ui.Show(shown.Get, func() { filepanel.Panel(&st, data, filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true}}) })
	}, 960, 680)
	tt.SetLocale("en")
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Inspect image: a.svg"); !ok || a.Bounds.W == 0 {
		t.Errorf("first frame %v", a.Bounds)
	}
}

func BenchmarkDocumentTransitionResize(b *testing.B) {
	for _, mode := range []string{"tabs", "tree", "image"} {
		b.Run(mode, func(b *testing.B) {
			var st filepanel.State
			data := filepanel.Data{Document: &filepanel.Document{Path: "a.go"}}
			switch mode {
			case "tabs":
				for i := range 768 {
					data.OpenFiles = append(data.OpenFiles, fmt.Sprintf("item%d.go", i))
				}
			case "tree":
				for i := range 4096 {
					p := fmt.Sprint(i)
					data.Tree = append(data.Tree, &filetree.FileNode{ID: p, Name: p, Path: p})
				}
			case "image":
				data.Document = &filepanel.Document{Path: "a.svg", Image: solidTestBitmap(8, 8, color.RGBA{A: 255})}
			}
			tt := newFilesTester(b, &st, &data, &filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: mode != "tree"}}, theme.AppearanceLight, 960, 560, "en")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Resize(float32(960+i%20), 560)
				tt.Frame()
			}
		})
	}
}

func TestDocumentTransitionCyclicRead(t *testing.T) {
	var st filepanel.State
	prefs := &filepanel.Prefs{}
	data := filepanel.Data{RootPath: "a", Tree: []*filetree.FileNode{{ID: "d", Path: "d", Name: "d", Directory: true, Loaded: true, Children: []*filetree.FileNode{{Path: "d/old", ID: "old", Name: "old"}}}}, Document: &filepanel.Document{Path: "d/old"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: prefs}, theme.AppearanceLight, 960, 560, "en")
	loop := &filetree.FileNode{Directory: true, Loaded: true, Path: "d/child", Name: "child", ID: "child"}
	leaf := &filetree.FileNode{ID: "new", Path: "d/new", Name: "new", Modified: true}
	loop.Children = []*filetree.FileNode{loop, leaf}
	if !st.Tree.Apply(st.Tree.Begin(st.Tree.Nodes[0]), []*filetree.FileNode{loop, leaf}, "") {
		t.Fatal("read rejected")
	}
	st.Refresh()
	tt.Frame()
	if st.Tree.Active() != (filetree.Item{}) {
		t.Fatal("removed item still active")
	}
	prefs.FilterChangedOnly = true
	data.Document = &filepanel.Document{Path: "d/new"}
	st.Refresh()
	tt.Frame()
	if st.Tree.Active().ID != "new" {
		t.Errorf("active %q", st.Tree.Active().ID)
	}
}

func TestDocumentTransitionRetry(t *testing.T) {
	for _, path := range []string{"a.go", "a.md"} {
		t.Run(path, func(t *testing.T) {
			var st filepanel.ViewState
			original := &filepanel.Document{Path: path, Revision: "1", Content: "A"}
			doc := ui.NewSignal(original)
			var attempts int
			tt := panelTester(t, func() {
				filepanel.View(&st, doc, filepanel.ViewOptions{Prefs: &filepanel.Prefs{AutoSave: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					attempts++
					if attempts == 1 {
						complete("", context.Canceled)
						doc.Set(&filepanel.Document{Path: path, Error: "disk full"})
						return
					}
					complete("", nil)
				}})
			}, 760, 560)
			tt.SetLocale("en")
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("B")
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if attempts != 1 || !st.HasUnsavedChanges() {
				t.Fatal("failed save released draft")
			}
			doc.Set(original)
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("Unsaved changes"); !ok {
				t.Error("failed save recovery hid dirty state")
			}
			clickNamed(t, tt, "Save")
			if attempts != 2 || st.HasUnsavedChanges() {
				t.Fatal("retry failed")
			}
		})
	}
}

func TestDocumentTransitionFilteredRead(t *testing.T) {
	var st filepanel.State
	prefs := &filepanel.Prefs{FilterChangedOnly: true}
	data := filepanel.Data{Tree: []*filetree.FileNode{{Directory: true, ContainsChanges: true, ID: "d", Name: "d", Path: "d"}}, Document: &filepanel.Document{Path: "d/a"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: prefs}, theme.AppearanceLight, 960, 560, "en")
	for _, id := range []string{"first", "second"} {
		if !st.Tree.Apply(st.Tree.Begin(st.Tree.Nodes[0]), []*filetree.FileNode{{ID: id, Path: "d/a", Name: "a", Modified: true}, {ID: "b", Path: "d/b", Name: "b"}}, "") {
			t.Fatal("read rejected")
		}
		tt.Frame()
		tt.Frame()
		if len(st.Tree.Nodes[0].Children) != 1 || st.Tree.Active().ID != id {
			t.Errorf("filtered read %q has %d results, active %q", id, len(st.Tree.Nodes[0].Children), st.Tree.Active().ID)
		}
	}
	prefs.FilterChangedOnly = false
	st.Refresh()
	tt.Frame()
	if len(st.Tree.Nodes[0].Children) != 2 {
		t.Fatal("lost hidden child")
	}
}

func TestFileViewSynchronousReceipt(t *testing.T) {
	for _, path := range []string{"a.go", "a.md"} {
		for _, editDuringSave := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/editDuringSave=%v", path, editDuringSave), func(t *testing.T) {
				var state filepanel.ViewState
				var saved []string
				doc := ui.NewSignal(&filepanel.Document{Path: path, Revision: "0", Content: "A"})
				opts := filepanel.ViewOptions{Prefs: &filepanel.Prefs{AutoSave: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					p, text := req.Path, req.Content
					saved = append(saved, text)
					doc.Set(&filepanel.Document{Path: p, Revision: fmt.Sprint(len(saved)), Content: text})
					defer complete(doc.Peek().Revision, nil)
					if editDuringSave && len(saved) == 1 {
						if path == "a.md" {
							state.Markdown.RestoreDraft("A", text+"!")
						} else {
							n := state.Code.Buffer.Len()
							state.Code.Buffer.Edit(editor.Edit{Start: n, End: n, Text: "!"})
						}
					}
				}}
				tt := panelTester(t, func() { filepanel.View(&state, doc, opts) }, 760, 560)
				tt.Frame()
				tt.Frame()
				clickEditorBody(t, tt, path)
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("B")
				tt.Frame()
				buf := state.Code.Buffer
				flush := func() {
					tt.Advance(time.Second)
					tt.Frame()
					tt.Frame()
				}
				flush()
				if !slices.Equal(saved, []string{"B"}) || state.HasUnsavedChanges() != editDuringSave {
					t.Fatalf("first save %q, dirty %v", saved, state.HasUnsavedChanges())
				}
				want := "A"
				if editDuringSave {
					if got := fileViewText(&state, path); got != "B!" {
						t.Fatalf("lost edit during save: %q", got)
					}
					clickEditorBody(t, tt, path)
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Type("C")
					want = "C"
				} else {
					if buf != state.Code.Buffer || !tt.Focused(path) {
						t.Errorf("receipt replaced buffer or lost focus: same buffer %v, focused %v", buf == state.Code.Buffer, tt.Focused(path))
					}
					tt.Key(ui.Cmd, ui.KeyZ)
				}
				tt.Frame()
				if got := fileViewText(&state, path); got != want {
					t.Fatalf("after next edit got %q, want %q", got, want)
				}
				flush()
				if !slices.Equal(saved, []string{"B", want}) || state.HasUnsavedChanges() {
					t.Fatalf("subsequent saves %q, dirty %v", saved, state.HasUnsavedChanges())
				}
			})
		}
	}
}
