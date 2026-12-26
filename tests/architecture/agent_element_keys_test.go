package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Element keys reach automation as text: struct values print as Go dumps and
// pointers as addresses. Every key in these packages must be a string built
// from literals, helpers or String methods, never a field, address or literal
// composite.
func TestAgentPackagesUseCleanElementKeys(t *testing.T) {
	fset := token.NewFileSet()
	for _, pkg := range []string{"x/composer", "x/goal", "x/modelpicker", "ui/meter", "x/contextmeter", "internal/uishared/metertrack", "x/working", "x/quotapool"} {
		dir := filepath.Join(repoRoot(t), pkg)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			path := filepath.Join(dir, name)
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
				var arg ast.Expr
				switch {
				case sel.Sel.Name == "Key" && len(call.Args) == 1:
					arg = call.Args[0]
				case sel.Sel.Name == "Owner" && len(call.Args) == 2:
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "overlay" {
						arg = call.Args[1]
					}
				}
				if arg == nil {
					return true
				}
				line := fset.Position(arg.Pos()).Line
				if problem := elementKeyProblem(arg); problem != "" {
					t.Errorf("%s:%d: %s", path, line, problem)
				}
				return true
			})
		}
	}
}

func elementKeyProblem(arg ast.Expr) string {
	switch e := arg.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING && e.Value == `"editor"` {
			return `bare "editor" key collides with other editors`
		}
		if e.Kind != token.STRING {
			return "non-string literal key"
		}
	case *ast.UnaryExpr:
		return "pointer address passed as element key"
	case *ast.CompositeLit:
		return "composite literal passed as element key"
	case *ast.SelectorExpr:
		return "field value passed as element key; name it with a string"
	case *ast.BinaryExpr:
		if p := elementKeyProblem(e.X); p != "" {
			return p
		}
		return elementKeyProblem(e.Y)
	case *ast.CallExpr:
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Sprintf" && len(e.Args) > 0 {
			if lit, ok := e.Args[0].(*ast.BasicLit); ok {
				for _, verb := range []string{"%v", "%+v", "%#v", "%p", "%q", "%x"} {
					if strings.Contains(lit.Value, verb) {
						return "Sprintf " + verb + " key may print Go values"
					}
				}
			}
		}
	}
	return ""
}
