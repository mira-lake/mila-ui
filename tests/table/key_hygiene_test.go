package table_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TestScopedPackagesAutomationKeyHygiene asserts that every Key(...) call in
// ui/table passes clean, deterministic, scoped keys without Go struct literals,
// pointer addresses (&...), or NUL bytes (\x00), and verifies live accessibility
// strings remain clean.
func TestScopedPackagesAutomationKeyHygiene(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", "..", "ui", "table", "*.go"))
	if err != nil {
		t.Fatalf("glob ui/table: %v", err)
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
					if str, err := strconv.Unquote(v.Value); err == nil {
						if strings.ContainsRune(str, 0) || strings.Contains(str, "0x") || strings.Contains(str, "&{") || strings.Contains(str, "%v") {
							t.Errorf("%s:%d: Key() string %q contains forbidden sequence", path, pos.Line, str)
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

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			table.PageNav(table.PageNavOptions{
				Page: 2, PageCount: 5, ReduceMotion: true, OnPageChange: func(int) {},
			})
		})
	}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceLight))
	for _, node := range h.AccessAll() {
		for _, field := range []string{node.Name, node.Value, node.Description} {
			if strings.ContainsRune(field, 0) || strings.Contains(field, "0x") || strings.Contains(field, "&{") || strings.Contains(field, "%v") {
				t.Fatalf("table accessibility field %q contains forbidden sequence", field)
			}
		}
	}
}
