package codeblock_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestReadingPackagesKeyHygieneAST(t *testing.T) {
	pkgs := []string{
		"codeblock", "codeeditor", "diffviewer", "textdiff", "markdown",
		"annotation", "filetree", "tableofcontents", "searchresults",
		"imageviewer", "selectionbar", "compare", "backdrop", "inlineedit",
	}
	fset := token.NewFileSet()
	for _, pkg := range pkgs {
		dir := filepath.Join("..", "..", "ui", pkg)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				var keyArg ast.Expr
				switch sel.Sel.Name {
				case "Key":
					if len(call.Args) == 1 {
						keyArg = call.Args[0]
					}
				case "Owner":
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "overlay" && len(call.Args) == 2 {
						keyArg = call.Args[1]
					}
				}
				if keyArg == nil {
					return true
				}
				pos := fset.Position(keyArg.Pos())
				switch expr := keyArg.(type) {
				case *ast.BasicLit:
					if expr.Kind == token.STRING && expr.Value == `"editor"` {
						t.Errorf("%s:%d: bare \"editor\" key collides across components", path, pos.Line)
					}
				case *ast.UnaryExpr:
					if expr.Op == token.AND {
						t.Errorf("%s:%d: pointer address passed as element key", path, pos.Line)
					}
				case *ast.CompositeLit:
					t.Errorf("%s:%d: struct/composite literal passed as element key", path, pos.Line)
				}
				return true
			})
		}
	}
}

func fnvLookalike(raw string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("h-%016x", h.Sum64())
}

func assertTreeKeysClean(t *testing.T, root reflect.Value, label string) {
	t.Helper()
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		if !v.IsValid() {
			return
		}
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return
			}
			v = v.Elem()
		}
		if v.Kind() != reflect.Struct {
			return
		}
		if kf := v.FieldByName("key"); kf.IsValid() && !kf.IsZero() {
			var rendered string
			if kf.Kind() == reflect.Interface && !kf.IsNil() {
				elem := kf.Elem()
				switch elem.Kind() {
				case reflect.Pointer:
					t.Errorf("%s: pointer element key %T", label, elem.Interface())
				case reflect.Struct:
					t.Errorf("%s: struct element key %T", label, elem.Interface())
				case reflect.String:
					rendered = elem.String()
				}
			}
			if rendered != "" {
				if rendered == "editor" {
					t.Errorf("%s: bare \"editor\" key leaked", label)
				}
				if strings.Contains(rendered, "0x") || strings.Contains(rendered, "&{") || strings.ContainsAny(rendered, "\x00\r\n{}") {
					t.Errorf("%s: leaky key %q", label, rendered)
				}
				if len(rendered) > 96 {
					t.Errorf("%s: overly long key (%d bytes) %q", label, len(rendered), rendered)
				}
			}
		}
		if ch := v.FieldByName("children"); ch.IsValid() && ch.Kind() == reflect.Slice {
			for i := range ch.Len() {
				walk(ch.Index(i))
			}
		}
	}
	walk(root)
}

func inspectTesterKeys(t *testing.T, c *ui.Context, label string) {
	t.Helper()
	rt := reflect.ValueOf(c).Elem().FieldByName("rt")
	if !rt.IsValid() || rt.IsNil() {
		return
	}
	if root := rt.Elem().FieldByName("root"); root.IsValid() {
		assertTreeKeysClean(t, root, label)
	}
}

func TestReadingPackagesRuntimeKeysCleanAndCollisionFree(t *testing.T) {
	t.Run("codeblock_and_codeeditor", func(t *testing.T) {
		var cb codeblock.State
		ed := &editor.State{Buffer: editor.NewBuffer("package main\nfunc main() {}\n")}
		var lastCtx *ui.Context
		tt := ui.NewTester(func(c *ui.Context) {
			lastCtx = c
			ui.Column(c).Fill().Children(func() {
				codeblock.CodeBlock(c.Key("cb"), &cb, "package demo\n", codeblock.Options{Title: "a.go", Controls: true, Copy: true})
				codeeditor.CodeEditor(c.Key("ce"), ed, codeeditor.Options{Title: "b.go", Controls: true, Copy: true, Height: 140})
			})
		}, 640, 480)
		tt.Frame()
		inspectTesterKeys(t, lastCtx, "codeblock+codeeditor")
	})

	t.Run("diffviewer_and_turnchanges", func(t *testing.T) {
		ds := &editor.DiffState{Old: editor.NewBuffer("a\n"), New: editor.NewBuffer("b\n")}
		tc := diffviewer.TurnChangesState{Expanded: true}
		badID := "bad\x00id{1}"
		lookalike := fnvLookalike(badID)
		longID := strings.Repeat("segment/", 12) + "file.go"
		files := []diffviewer.FileChange{
			{ID: badID, Path: "a.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: lookalike, Path: "b.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: longID, Path: longID, Kind: diffviewer.FileAdded, Stats: diffviewer.DiffStatsOptions{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: "editor", Path: "editor.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 1, Status: diffviewer.StatsComplete}},
		}
		var lastCtx *ui.Context
		tt := ui.NewTester(func(c *ui.Context) {
			lastCtx = c
			ui.Column(c).Fill().Children(func() {
				diffviewer.DiffViewer(c.Key("dv"), ds, diffviewer.Options{Title: "d.go", Controls: true, CopyNew: true, Height: 140})
				diffviewer.TurnChanges(c.Key("tc"), &tc, files, diffviewer.TurnChangesOptions{})
			})
		}, 640, 480)
		tt.Frame()
		inspectTesterKeys(t, lastCtx, "diffviewer+turnchanges")
	})

	t.Run("markdown_toc_annotation_inlineedit", func(t *testing.T) {
		var md markdown.State
		var toc tableofcontents.State
		badID := "p\x00{bad}"
		lookalike := fnvLookalike(badID)
		doc, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
			{ID: badID, Spans: []ui.Span{{Text: "Alpha paragraph"}}},
			{ID: lookalike, Spans: []ui.Span{{Text: "Beta paragraph"}}},
			{ID: "editor", Spans: []ui.Span{{Text: "Gamma paragraph"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var ann annotation.State
		ann.Reset(doc)
		_, _ = ann.Add(annotation.Range{
			Start: annotation.Position{Paragraph: badID, Offset: 0},
			End:   annotation.Position{Paragraph: badID, Offset: 5},
		}, "Note")
		var ie inlineedit.State
		const sampleText = "Hello world from inline edit."
		_ = ie.Select(sampleText, inlineedit.Selection{Start: 0, End: 5})

		tocItems := []tableofcontents.Item{
			{ID: "dup", Label: "One", Level: 1, Position: 0},
			{ID: "dup", Label: "Two", Level: 1, Position: 100},
			{ID: badID, Label: "BadChars", Level: 1, Position: 200},
			{ID: lookalike, Label: "HashLike", Level: 1, Position: 300},
			{ID: "editor", Label: "Editor", Level: 1, Position: 400},
		}
		var lastCtx *ui.Context
		tt := ui.NewTester(func(c *ui.Context) {
			lastCtx = c
			ui.Column(c).Fill().Children(func() {
				markdown.MarkdownReader(c.Key("md"), &md, "# Title\n\nBody\n", markdown.MarkdownReaderOptions{Title: "m.md", Controls: true, CopySource: true, Height: 120})
				tableofcontents.Navigation(c.Key("toc"), &toc, tocItems, tableofcontents.Reading{Height: 200}, tableofcontents.Options{Height: 120})
				annotation.Reader(c.Key("ann-r"), &ann, doc, annotation.ReaderOptions{Embedded: true})
				annotation.Review(c.Key("ann-v"), &ann, doc, annotation.ReviewOptions{})
				inlineedit.View(c.Key("ie"), &ie, inlineedit.Options{Text: sampleText, Embedded: true})
			})
		}, 720, 900)
		tt.Frame()
		inspectTesterKeys(t, lastCtx, "markdown+toc+annotation+inlineedit")
	})

	t.Run("filetree_searchresults_selectionbar", func(t *testing.T) {
		badID := "bad\x00{id}"
		lookalike := fnvLookalike(badID)
		ft := &filetree.State{
			Nodes: []*filetree.FileNode{
				{ID: badID, Name: "alpha.go", Path: "/a.go"},
				{ID: lookalike, Name: "beta.go", Path: "/b.go"},
				{ID: "editor", Name: "editor.go", Path: "/editor.go"},
			},
		}
		var sr searchresults.State
		d := searchresults.NewDocument("d1", "v1", "a.go", "/a.go", "needle one\nneedle two\nneedle three\n")
		hits := searchresults.Find(d.Text(), "needle")
		r1, _ := searchresults.NewResult(badID, d, hits[0])
		r2, _ := searchresults.NewResult(lookalike, d, hits[1])
		r3, _ := searchresults.NewResult("editor", d, hits[2])
		sr.Apply(sr.Begin("needle"), searchresults.Batch{Results: []searchresults.Result{r1, r2, r3}, Complete: true})

		var lastCtx *ui.Context
		tt := ui.NewTester(func(c *ui.Context) {
			lastCtx = c
			ui.Column(c).Fill().Children(func() {
				filetree.FileTree(c.Key("ft"), ft, filetree.Options{Search: true, Height: 140})
				searchresults.Panel(c.Key("sr"), &sr, searchresults.Options{Width: 600, Height: 220})
				selectionbar.Bar(c.Key("sb"), selectionbar.Options{
					Count: 2,
					Total: 5,
					Actions: []selectionbar.Action{
						{ID: badID, Label: "A", OnClick: func() {}},
						{ID: lookalike, Label: "B", OnClick: func() {}},
						{ID: "editor", Label: "C", OnClick: func() {}},
						{ID: "", Label: "D", OnClick: func() {}},
					},
				})
			})
		}, 680, 600)
		tt.Frame()
		inspectTesterKeys(t, lastCtx, "filetree+searchresults+selectionbar")
	})
}
