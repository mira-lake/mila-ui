package input_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScopedPackagesAvoidBareEditorAndPointerKeys(t *testing.T) {
	pkgs := []string{
		"input", "numberinput", "codeinput", "floatinput",
		"textarea", "enveditor", "editabletext", "slider",
		"picker", "calendar", "colorpicker", "iconpicker", "pathpicker",
		"checkbox", "dropzone", "taginput", "shortcut",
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
						t.Errorf("%s:%d: bare \"editor\" key collides with search box", path, pos.Line)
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

func TestReadOnlyActionInputKeepsCopyAndActiveAction(t *testing.T) {
	val := ui.NewSignal("https://example.com/token")
	submitted := ""
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Children(func() {
			ed = input.ActionInput(val, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Endpoint"), ReadOnly: prop.True},
				Action:   prop.Str("Copy"),
				Variant:  button.Primary,
				OnSubmit: func(v string) { submitted = v },
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))

	h.Frame()
	tok := h.Tokens().Peek()
	fieldRect := ed.Bounds()

	// Quiet Disabled surface token is reused on the ReadOnly input interior.
	wantFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
	gotFill := h.Image().RGBAAt(int(fieldRect.X+fieldRect.W-12), int(fieldRect.Y+fieldRect.H/2))
	if gotFill != (color.RGBA{R: wantFill.R, G: wantFill.G, B: wantFill.B, A: 255}) {
		t.Fatalf("ReadOnly ActionInput interior = %v, want quiet disabled fill %v", gotFill, wantFill)
	}

	// Adjacent action button stays enabled and clickable even when Input is ReadOnly.
	btn, ok := h.AccessByRole(ui.RoleButton, "Copy")
	if !ok || btn.Disabled {
		t.Fatalf("adjacent Copy button disabled=%t ok=%t, want enabled", btn.Disabled, ok)
	}
	if err := h.Click("Copy"); err != nil {
		t.Fatalf("click Copy: %v", err)
	}
	if submitted != val.Peek() {
		t.Fatalf("Copy submitted %q, want %q", submitted, val.Peek())
	}

	// ReadOnly editor remains focusable and rejects text mutation.
	h.Key(0, ui.KeyTab)
	h.Type("mutated")
	if val.Peek() != "https://example.com/token" {
		t.Fatalf("ReadOnly input mutated to %q", val.Peek())
	}
}
