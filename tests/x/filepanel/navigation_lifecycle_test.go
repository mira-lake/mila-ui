package filepanel_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestPanelFilterDuringRead(t *testing.T) {
	for _, filtered := range []bool{false, true} {
		var st filepanel.State
		prefs := &filepanel.Prefs{FilterChangedOnly: filtered}
		data := filepanel.Data{Tree: []*filetree.FileNode{{Directory: true, ContainsChanges: true, ID: "d", Name: "d", Path: "d"}, {Directory: true, ContainsChanges: true, ID: "e", Name: "e", Path: "e"}}, Document: &filepanel.Document{Path: "e/a"}}
		tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: prefs}, theme.AppearanceLight, 960, 560, "en")
		first := st.Tree.Begin(st.Tree.Nodes[0])
		second := st.Tree.Begin(st.Tree.Nodes[1])
		prefs.FilterChangedOnly = !filtered
		st.Refresh()
		tt.Frame()
		for i, read := range []filetree.FileTreeRead{first, second} {
			dir := read.Item.ID
			if !st.Tree.Apply(read, []*filetree.FileNode{{ID: dir + "a", Name: "a", Path: dir + "/a", Modified: true}, {ID: dir + "b", Name: "b", Path: dir + "/b"}}, "") {
				t.Fatal("read rejected")
			}
			tt.Frame()
			tt.Frame()
			if !tt.HasText(fmt.Sprintf("Changed (%d)", i+1)) {
				t.Errorf("stale count %v", tt.Texts())
			}
		}
		if st.Tree.Active().ID != "ea" {
			t.Errorf("missing active after projection: %v", st.Tree.Active())
		}
		for _, only := range []bool{true, false} {
			prefs.FilterChangedOnly = only
			st.Refresh()
			tt.Frame()
			want := 2
			if only {
				want = 1
			}
			for _, d := range st.Tree.Nodes {
				if len(d.Children) != want {
					t.Errorf("only=%v %s has %d children", only, d.ID, len(d.Children))
				}
			}
		}
	}
}

func TestFilteredExpansionIdentity(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Tree: sampleFilesTree()}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: &filepanel.Prefs{FilterChangedOnly: true}}, theme.AppearanceLight, 960, 560, "en")
	old := st.Tree.Nodes[0]
	old.Expanded = false
	for _, n := range data.Tree {
		if n.ID == old.ID {
			n.ID = "replacement"
		}
	}
	st.Refresh()
	tt.Frame()
	if n := st.Tree.Nodes[0]; n.ID != "replacement" || !n.Expanded {
		t.Errorf("new node %q expanded=%v", n.ID, n.Expanded)
	}
}

func TestPreviewCloseChangesRoot(t *testing.T) {
	for _, action := range []string{"reset", "root", "close"} {
		st := filepanel.State{PreviewTab: true, PreviewPath: "p.go"}
		data := ui.NewSignal(&filepanel.Data{RootPath: "a", Document: &filepanel.Document{Path: "p.go"}, Tree: []*filetree.FileNode{{ID: "q", Name: "q.go", Path: "q.go"}}})
		selected, closed := false, false
		tt := panelTester(t, func() {
			filepanel.Panel(&st, data, filepanel.Options{OnCloseFile: func(string) {
				closed = true
				switch action {
				case "root":
					data.Set(&filepanel.Data{RootPath: "b"})
				case "reset":
					st.Reset()
				default:
					data.Set(&filepanel.Data{RootPath: "a"})
				}
			}, OnSelectFile: func(string) { selected = true }})
		}, 960, 560)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("q.go"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !closed || selected != (action == "close") {
			t.Errorf("%s closed=%v selected=%v", action, closed, selected)
		}
	}
}

func TestNarrowTreeDocumentRemoved(t *testing.T) {
	var st filepanel.State
	doc := &filepanel.Document{Path: "a.go"}
	data := filepanel.Data{Tree: sampleFilesTree(), Document: doc}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Width: 400}, theme.AppearanceLight, 400, 560, "en")
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	data = filepanel.Data{}
	st.Refresh()
	tt.Frame()
	if button, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree"); !ok || !button.Disabled {
		t.Error("empty tree toggle enabled")
	}
	data.Tree = sampleFilesTree()
	st.Refresh()
	tt.Frame()
	data.Document = doc
	st.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Error("new document covered by stale tree")
	}
}

func TestNarrowMenuTreeFocus(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Tree: sampleFilesTree(), Document: &filepanel.Document{Path: "a.go"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Width: 400}, theme.AppearanceLight, 400, 700, "en")
	for _, label := range []string{"File view options", "Show file tree", "Show file tree"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Focused && (n.Role == ui.RoleTextField || n.Name == "Show or hide file tree") {
				t.Errorf("%s moved focus to %q", label, n.Name)
			}
		}
	}
}

func TestLocalDirectionPanelRefresh(t *testing.T) {
	var st filepanel.State
	data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.go", Content: "abc"}})
	tt := panelTester(t, func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() { filepanel.Panel(&st, data, filepanel.Options{Width: 760}) })
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "a.go")
	direction, _ := tt.AccessByRole(ui.RoleTextField, "a.go")
	st.Refresh()
	tt.Frame()
	if now, ok := tt.AccessByRole(ui.RoleTextField, "a.go"); !ok || now.ID != direction.ID {
		t.Errorf("direction remount %d -> %d", direction.ID, now.ID)
	}
	if !st.Code.Focused() {
		t.Error("refresh remounted editor")
	}
}

func TestTabMenuReset(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{RootPath: "/a", OpenFiles: []string{"a.go", "b.go"}, Document: &filepanel.Document{Path: "a.go"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{OnCloseFile: func(string) {}}, theme.AppearanceLight, 760, 560, "en")
	for range 2 {
		tab, ok := tt.AccessByRole(ui.RoleTab, "a.go")
		if !ok {
			t.Fatal("no tab")
		}
		tt.RightClickAt(tab.Bounds.Center())
		tt.Frame()
		if !tt.HasText("Close to Right") {
			t.Fatalf("no menu %v", tt.Texts())
		}
		st.Reset()
		st.Refresh()
		tt.Frame()
		tt.Frame()
		if tt.HasText("Close to Right") {
			t.Fatal("menu survived reset")
		}
	}
}

func TestMarkdownSourcePrefLayout(t *testing.T) {
	var st filepanel.State
	st.Markdown.SetMode(markdowneditor.ModeSource)
	prefs := &filepanel.Prefs{TreeClosed: true}
	tt := newFilesTester(t, &st, &filepanel.Data{Document: &filepanel.Document{Path: "a.md", Content: "abc"}}, &filepanel.Options{Prefs: prefs}, theme.AppearanceLight, 760, 560, "en")
	ed := st.Markdown.SourceState()
	before, ok := ed.Rect(0)
	prefs.Editor.HideLineNumbers = true
	st.Refresh()
	tt.Frame()
	tt.Frame()
	after, valid := ed.Rect(0)
	if !ok || !valid || after.X >= before.X {
		t.Errorf("gutter unchanged %v -> %v", before, after)
	}
}

func TestViewAdoptPreviewRevision(t *testing.T) {
	var st filepanel.ViewState
	prefs := &filepanel.Prefs{DisablePreview: true}
	doc := ui.NewSignal(&filepanel.Document{Path: "a.html", Revision: "1", Content: "a"})
	tt := panelTester(t, func() {
		filepanel.View(&st, doc, filepanel.ViewOptions{Prefs: prefs, RetainOnUnmount: true, RenderHTML: func(filepanel.Document) {}})
	}, 760, 560)
	tt.Frame()
	buf := st.Code.Buffer
	prefs.DisablePreview = false
	st.Refresh()
	tt.Frame()
	if buf == nil || st.Code.Buffer != buf {
		t.Fatal("preview lost history")
	}
	doc.Set(&filepanel.Document{Path: "a.html", Revision: "2", Content: "b"})
	tt.Frame()
	if st.Code.Buffer != nil {
		t.Fatal("stale source retained")
	}
}

func TestPanelHighlightUnavailable(t *testing.T) {
	for _, hide := range []bool{false, true} {
		var st filepanel.State
		disabled, hidden := ui.NewSignal(false), ui.NewSignal(false)
		tt := panelTester(t, func() {
			ui.Column().Hidden(hidden.Get).Disabled(disabled.Get).Children(func() {
				filepanel.Panel(&st, ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.go", Content: "a", Reveal: &filepanel.Location{Line: 1}}}), filepanel.Options{})
			})
		}, 760, 560)
		tt.Frame()
		if len(st.Code.LineBackgrounds) == 0 {
			t.Fatal("missing highlight")
		}
		hidden.Set(hide)
		disabled.Set(!hide)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if len(st.Code.LineBackgrounds) != 0 {
			t.Errorf("hidden=%v retained highlight", hide)
		}
	}
}

func TestPanelToolbarFocus(t *testing.T) {
	var st filepanel.State
	doc := &filepanel.Document{Path: "a.md", Revision: "1", Content: "---\na: b\n---\nhello"}
	tt := newFilesTester(t, &st, &filepanel.Data{Document: doc}, &filepanel.Options{}, theme.AppearanceLight, 960, 560, "en")
	if err := tt.Focus("Format"); err != nil {
		t.Fatal(err)
	}
	revision, _ := tt.AccessByRole(ui.RoleButton, "Format")
	doc.Revision = "2"
	st.Refresh()
	tt.Frame()
	if now, ok := tt.AccessByRole(ui.RoleButton, "Format"); !ok || now.ID != revision.ID {
		t.Errorf("revision remount %d -> %d", revision.ID, now.ID)
	}
	if !tt.Focused("Format") {
		t.Error("revision dropped focus")
	}
	st.Markdown.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	label := "YAML frontmatter · 3 lines"
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	metadata, _ := tt.AccessByRole(ui.RoleButton, label)
	st.Markdown.SourceState().Buffer.Set(strings.ReplaceAll(doc.Content, "a: b", "a: c"))
	tt.Frame()
	if now, ok := tt.AccessByRole(ui.RoleButton, label); !ok || now.ID != metadata.ID {
		t.Errorf("metadata remount %d -> %d", metadata.ID, now.ID)
	}
	if !tt.Focused(label) {
		t.Error("metadata edit dropped focus")
	}
}

func TestPanelOverflowLabel(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{OpenFiles: []string{"first.go", "second.go", "third.go", "fourth.go"}, Document: &filepanel.Document{Path: "first.go"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{}, theme.AppearanceLight, 300, 560, "en")
	if err := tt.Click("All open files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, n := range tt.AccessAll() {
		if n.Name == "All open files" && n.Role != ui.RoleButton {
			return
		}
	}
	t.Error("missing overflow name")
}

func TestEmptyTreePreferenceCallback(t *testing.T) {
	var st filepanel.State
	prefs := &filepanel.Prefs{TreeClosed: true}
	data := filepanel.Data{Document: &filepanel.Document{Path: "a.go"}, Tree: sampleFilesTree()}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: prefs, OnPrefsChange: func(filepanel.Prefs) { prefs.TreeClosed = true }}, theme.AppearanceLight, 760, 560, "en")
	data.Document = nil
	st.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Error("ignored synchronous preference")
	}
}

func BenchmarkPanelUpdates(b *testing.B) {
	for _, mode := range []string{"read", "options", "metadata", "revision", "overflow"} {
		b.Run(mode, func(b *testing.B) {
			var st filepanel.State
			doc := &filepanel.Document{Path: "a.md", Content: "---\na: b\n---\n"}
			data := filepanel.Data{Document: doc}
			width := 960
			switch mode {
			case "read":
				for i := range 10000 {
					p := fmt.Sprint(i)
					data.Tree = append(data.Tree, &filetree.FileNode{ID: p, Name: p, Path: p, Directory: true})
				}
			case "metadata":
				st.Markdown.SetMode(markdowneditor.ModeSource)
				doc.Content += strings.Repeat("paragraph\n\n", 1000)
			case "overflow":
				width = 300
				for i := range 20 {
					data.OpenFiles = append(data.OpenFiles, fmt.Sprintf("doc%d.go", i))
				}
			}
			tt := newFilesTester(b, &st, &data, &filepanel.Options{}, theme.AppearanceLight, width, 650, "en")
			if mode == "options" || mode == "overflow" {
				label := "File view options"
				if mode == "overflow" {
					label = "All open files"
				}
				if err := tt.Click(label); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch mode {
				case "read":
					n := st.Tree.Nodes[i%len(st.Tree.Nodes)]
					if !st.Tree.Apply(st.Tree.Begin(n), []*filetree.FileNode{{ID: n.ID + "a", Path: n.Path + "/a", Name: "a"}}, "") {
						b.Fatal("read")
					}
				case "metadata":
					st.Markdown.SourceState().Buffer.Edit(editor.Edit{Start: 7, End: 8, Text: fmt.Sprint(i % 2)})
				case "revision":
					doc.Revision = fmt.Sprint(i)
					st.Refresh()
				default:
					tt.Resize(float32(width+1+i%2), 650)
				}
				tt.Frame()
				tt.Frame()
			}
		})
	}
}

func TestMarkdownHighlightOverride(t *testing.T) {
	var colors []editor.LineBackground
	for _, override := range []bool{false, true} {
		var st filepanel.State
		opts := filepanel.Options{}
		if override {
			st.Markdown.SetColorMode(codeblock.CodeColorDark)
		} else {
			opts.ColorMode = codeblock.CodeColorDark
		}
		newFilesTester(t, &st, &filepanel.Data{Document: &filepanel.Document{Path: "a.md", Content: "a", Reveal: &filepanel.Location{Line: 1}}}, &opts, theme.AppearanceLight, 760, 560, "en")
		colors = append(colors, st.Markdown.SourceState().LineBackgrounds[0])
	}
	if colors[0] != colors[1] {
		t.Errorf("dark mode mismatch %v", colors)
	}
}

func TestCompactPreviewToggleIdentity(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Document: &filepanel.Document{Path: "a.html", Content: "abc", RenderPreview: func() { ui.Text("document") }}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Width: 400}, theme.AppearanceLight, 400, 560, "en")
	before, ok := tt.AccessByRole(ui.RoleButton, "View source")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.ClickAt(before.Bounds.Center())
	tt.Frame()
	if after, ok := tt.AccessByRole(ui.RoleButton, "Preview"); !ok || after.ID != before.ID {
		t.Errorf("toggle remounted: %d -> %d", before.ID, after.ID)
	}
}

func TestPanelReadIsolation(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Tree: []*filetree.FileNode{{ID: "d", Path: "d", Directory: true}, {ID: "e", Path: "e", Directory: true}}}
	var c *ui.Context
	tt := panelTester(t, func() { c = ui.Current(); filepanel.Panel(&st, ui.NewSignal(&data), filepanel.Options{}) }, 960, 560)
	tt.SetLocale("en")
	tt.Frame()
	sibling := st.Tree.Nodes[1]
	shared := &filetree.FileNode{ID: "shared", Path: "shared", Modified: true}
	c.Post(func() {
		for _, dir := range st.Tree.Nodes {
			if !st.Tree.Apply(st.Tree.Begin(dir), []*filetree.FileNode{shared}, "") {
				t.Fatal("read rejected")
			}
		}
	})
	tt.Frame()
	tt.Frame()
	if st.Tree.Nodes[1] != sibling {
		t.Error("unrelated directory replaced")
	}
	if !tt.HasText("Changed (1)") {
		t.Error("duplicate leaf counted twice")
	}
	shared.Path = "moved"
	if st.Tree.Nodes[0].Children[0].Path != "shared" {
		t.Error("caller retained mutable child")
	}
}
