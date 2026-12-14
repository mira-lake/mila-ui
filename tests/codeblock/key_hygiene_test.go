package codeblock_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestReadingPackagesKeyHygieneAST(t *testing.T) {
	pkgs := []string{
		"codeblock", "annotation", "textdiff", "tableofcontents",
		"imageviewer", "selectionbar", "compare", "backdrop",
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
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "overlay" && len(call.Args) >= 1 {
						keyArg = call.Args[0]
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

func TestReadingPackagesRuntimeKeysCleanAndCollisionFree(t *testing.T) {
	t.Run("codeblock_toc_selectionbar", func(t *testing.T) {
		var cb codeblock.State
		var toc tableofcontents.State
		badID := "p\x00{bad}"
		lookalike := fnvLookalike(badID)
		tocItems := []tableofcontents.Item{
			{ID: "dup", Label: "One", Level: 1, Position: 0},
			{ID: "dup", Label: "Two", Level: 1, Position: 100},
			{ID: badID, Label: "BadChars", Level: 1, Position: 200},
			{ID: lookalike, Label: "HashLike", Level: 1, Position: 300},
			{ID: "editor", Label: "Editor", Level: 1, Position: 400},
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				codeblock.CodeBlock(&cb, "package demo\n", codeblock.Options{Title: prop.Str("a.go"), Controls: true, Copy: true}).Key("cb")
				tableofcontents.Navigation(&toc, tocItems, tableofcontents.Reading{Height: 200}, tableofcontents.Options{Height: 120}).Key("toc")
				selectionbar.Bar(ui.NewSignal(2), []selectionbar.Action{
					{ID: badID, Label: "One", OnClick: func() {}},
					{ID: lookalike, Label: "Two", OnClick: func() {}},
					{ID: "editor", Label: "Three", OnClick: func() {}},
				}, selectionbar.Options{
					Total: func() int { return 5 },
				}).Key("sel")
			})
		}, testkit.WithSize(720, 600))
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "a.go"); !ok {
			t.Fatal("codeblock missing from composite reading tree")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "One"); !ok {
			t.Fatal("selectionbar action missing from composite reading tree")
		}
	})

	t.Run("annotation", func(t *testing.T) {
		badID := "p\x00{bad}"
		lookalike := fnvLookalike(badID)
		doc, err := annotation.NewDocument(badID, "v1", []annotation.Paragraph{
			{ID: badID, Spans: []ui.Span{{Text: "Alpha paragraph."}}},
			{ID: lookalike, Spans: []ui.Span{{Text: "Beta paragraph."}}},
			{ID: "editor", Spans: []ui.Span{{Text: "Gamma paragraph."}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var st annotation.State
		st.Reset(doc)
		if _, err := st.Add(annotation.Range{
			Start: annotation.Position{Paragraph: badID, Offset: 0},
			End:   annotation.Position{Paragraph: badID, Offset: 5},
		}, "First note"); err != nil {
			t.Fatal(err)
		}
		if _, err := st.Add(annotation.Range{
			Start: annotation.Position{Paragraph: lookalike, Offset: 0},
			End:   annotation.Position{Paragraph: lookalike, Offset: 4},
		}, "Second note"); err != nil {
			t.Fatal(err)
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
				annotation.Reader(&st, doc, annotation.ReaderOptions{Embedded: true, ReduceMotion: true}).Key("reader")
				annotation.Review(&st, doc, annotation.ReviewOptions{ReduceMotion: true}).Key("review")
			})
		}, testkit.WithSize(720, 680))
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("First note") || !tt.HasText("Second note") {
			t.Fatal("annotation review missing notes under adversarial paragraph IDs")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Open annotation 1"); !ok {
			t.Fatal("annotation reader missing marker under adversarial paragraph IDs")
		}
	})
}
