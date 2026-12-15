package composer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/x/composer"
)

// Element keys reach automation as text: struct values print as Go dumps and
// pointers as addresses. Every key in these packages must be a string built
// from literals, helpers or String methods, never a field, address or literal
// composite.
func TestAgentPackagesUseCleanElementKeys(t *testing.T) {
	fset := token.NewFileSet()
	for _, pkg := range []string{"composer", "meter", "working", "quotapool"} {
		dir := filepath.Join("..", "..", "..", "x", pkg)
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

// Adversarial host IDs must stay distinct sibling keys: the Tester panics on
// any duplicate key under one parent.
func TestExecutionPickerAdversarialModelIDsKeepDistinctKeys(t *testing.T) {
	long := strings.Repeat("model-identifier-", 8)
	ids := []string{"editor", "", "bad\x00id", "~3-abc", "a|b", long + "1", long + "2", "模型"}
	var models []composer.ExecutionModel
	for i, id := range ids {
		models = append(models, composer.ExecutionModel{ID: id, Label: "Model " + string(rune('A'+i)), Provider: "P"})
	}
	state := &composer.ExecutionState{}
	modelID := ids[0]
	tt := newComposerTester(t, 820, 640, false, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {

			composer.ExecutionPicker(state, composer.ExecutionOptions{
				Models:        modelsVal(models),
				ModelID:       func() string { return modelID },
				OnModelChange: func(id string) { modelID = id },
			})
		})
	})
	state.Open = true
	state.Refresh()
	tt.Frame()
	tt.Frame()
	for i := range ids {
		if _, ok := tt.AccessNamed("Model " + string(rune('A'+i))); !ok {
			t.Fatalf("model row %d missing from open picker", i)
		}
	}
}
