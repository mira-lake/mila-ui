package table_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

// TestScopedPackagesAutomationKeyHygiene asserts that every Key(...) call in
// the scoped UI packages passes clean, deterministic, scoped keys without
// Go struct literals, pointer addresses (&...), or NUL bytes (\x00).
func TestScopedPackagesAutomationKeyHygiene(t *testing.T) {
	packages := []string{
		"table", "treetable", "reorderlist", "filter", "checklist",
		"descriptions", "messagenav", "progressring", "scrollprogress",
		"badge", "tag", "spoiler", "timer", "notification", "notificationcenter",
	}
	fset := token.NewFileSet()
	for _, pkg := range packages {
		files, err := filepath.Glob(filepath.Join("..", "..", "ui", pkg, "*.go"))
		if err != nil {
			t.Fatalf("glob ui/%s: %v", pkg, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Key" {
					return true
				}
				arg := call.Args[0]
				pos := fset.Position(call.Pos())
				switch v := arg.(type) {
				case *ast.UnaryExpr:
					if v.Op == token.AND {
						t.Errorf("%s:%d: Key() passes pointer expression (&...) which leaks 0x address", path, pos.Line)
					}
				case *ast.CompositeLit:
					t.Errorf("%s:%d: Key() passes struct literal which formats as {...}", path, pos.Line)
				case *ast.BasicLit:
					if v.Kind == token.STRING {
						if s, err := strconv.Unquote(v.Value); err == nil {
							if strings.ContainsRune(s, 0) || strings.Contains(s, "0x") || strings.Contains(s, "&{") || strings.Contains(s, "%v") {
								t.Errorf("%s:%d: Key() string %q contains forbidden sequence", path, pos.Line, s)
							}
						}
					}
				case *ast.Ident:
					if v.Name == "state" || v.Name == "open" {
						t.Errorf("%s:%d: Key(%s) passes pointer variable instead of scoped string key", path, pos.Line, v.Name)
					}
				}
				return true
			})
		}
	}

	// Smoke-test live table and pagination accessibility nodes for clean text.
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			table.PageNav(c.Key("nav"), table.PageNavOptions{Page: 2, PageCount: 5, ReduceMotion: true, OnPageChange: func(int) {}})
		})
	}, 320, 80)
	for _, node := range tt.AccessAll() {
		for _, field := range []string{node.Name, node.Value, node.Description} {
			if strings.ContainsRune(field, 0) || strings.Contains(field, "0x") || strings.Contains(field, "&{") || strings.Contains(field, "%v") {
				t.Fatalf("table accessibility field %q contains forbidden sequence", field)
			}
		}
	}
}
