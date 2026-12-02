package architecture_test

import (
	"go/ast"
	"go/token"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestStraightColorMixAvoidsTransparentSentinels(t *testing.T) {
	walkLibrarySources(t, func(name string, file *ast.File) {
		if strings.HasPrefix(name, "internal/uikernel/") {
			return
		}
		for alias, path := range fileImports(file) {
			if path != "github.com/egoist/mygo/ui" || alias == "_" {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if ok && method.Sel.Name == "Mix" && transparentSentinel(method.X, alias) {
					t.Errorf("%s: use a hue-preserving fade or premultiplied mix for a transparent endpoint", name)
				}
				return true
			})
		}
	})
}

func transparentSentinel(expr ast.Expr, alias string) bool {
	if literal, ok := ast.Unparen(expr).(*ast.CompositeLit); ok {
		return len(literal.Elts) == 0 && importedName(literal.Type, alias, "Color")
	}
	return importedName(expr, alias, "Transparent")
}

func importedName(expr ast.Expr, alias, name string) bool {
	if alias == "." {
		return identifierIs(expr, name)
	}
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	return ok && sel.Sel.Name == name && identifierIs(sel.X, alias)
}

func identifierIs(expr ast.Expr, name string) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && id.Name == name
}

func TestTransparentGradientStopsStayWhiteOverWhite(t *testing.T) {
	white := ui.RGB(255, 255, 255)
	for _, kind := range []string{"linear", "radial", "path"} {
		t.Run(kind, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Fill().Background(white).Children(func() {
					for _, end := range []ui.Color{ui.Transparent, paintutil.TransparentOf(white), ui.RGB(255, 0, 0)} {
						stops := []ui.GradientStop{{Color: white, At: 0}, {Color: end, At: 1}}
						ui.Box(c).Size(48, 48).Draw(func(p *ui.Painter, r ui.Rect) {
							linear := ui.LinearGradient{Angle: 90, Stops: stops}
							switch kind {
							case "linear":
								p.FillGradient(r, linear, 0)
							case "radial":
								p.FillRadialGradient(r, ui.RadialGradient{Radius: 24, Stops: stops}, 0)
							case "path":
								var path ui.Path
								path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).
									LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
								p.FillPathGradient(&path, linear)
							}
						})
					}
				})
			}, 144, 48)
			img := tt.Image()
			want := color.RGBA{R: 255, G: 255, B: 255, A: 255}
			painted := false
			for y := 2; y < 46; y++ {
				for x := 2; x < 46; x++ {
					a, b := img.RGBAAt(x, y), img.RGBAAt(x+48, y)
					painted = painted || img.RGBAAt(x+96, y) != want
					if a != want || b != want {
						t.Fatalf("pixel (%d,%d): transparent = %v, hue-matched transparent = %v, want %v", x, y, a, b, want)
					}
				}
			}
			if !painted {
				t.Fatal("opaque control gradient did not render")
			}
		})
	}
}

func TestPopupSearchEditorsKeepRowFocus(t *testing.T) {
	searchBuilders := map[string]string{
		"renderPopupSearchHeader":  "ui/picker/",
		"renderExecutionSearch":    "ui/composer/",
		"renderChooserFilterInput": "ui/composer/",
	}
	walkPublicUIPackages(t, func(path string, fset *token.FileSet, source uiSource) {
		for name, pkg := range searchBuilders {
			if !strings.HasPrefix(path, pkg) {
				continue
			}
			decl := contrastFunction(source.syntax, name)
			if decl == nil {
				continue
			}
			delete(searchBuilders, name)

			guarded := make(map[*ast.CallExpr]bool)
			for _, stmt := range decl.Body.List {
				expr, ok := stmt.(*ast.ExprStmt)
				if !ok {
					continue
				}
				call, ok := expr.X.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					continue
				}
				method, ok := call.Fun.(*ast.SelectorExpr)
				children, childBlock := call.Args[0].(*ast.FuncLit)
				if !ok || method.Sel.Name != "Children" || !childBlock || !searchRowHasFocusCue(source.syntax, decl, method.X) {
					continue
				}
				ast.Inspect(children.Body, func(n ast.Node) bool {
					if input := nativeRingDisabled(n); input != nil {
						guarded[input] = true
					}
					return true
				})
			}
			ast.Inspect(decl.Body, func(n ast.Node) bool {
				if input := nativeRingDisabled(n); input != nil && !guarded[input] {
					t.Errorf("%s: a search editor with its native ring disabled needs a focus-within cue on its row", fset.Position(input.Pos()))
				}
				return true
			})
		}
	})
	for name, pkg := range searchBuilders {
		t.Errorf("%s: update the search focus check for the moved search builder %s", pkg, name)
	}
}

func nativeRingDisabled(n ast.Node) *ast.CallExpr {
	call, ok := n.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !identifierIs(call.Args[0], "false") {
		return nil
	}
	if setting, ok := call.Fun.(*ast.SelectorExpr); ok && setting.Sel.Name == "FocusRing" {
		return call
	}
	return nil
}

func searchRowHasFocusCue(file *ast.File, decl *ast.FuncDecl, row ast.Expr) bool {
	id, ok := ast.Unparen(row).(*ast.Ident)
	if !ok {
		return false
	}
	for alias, path := range fileImports(file) {
		if path != modulePath+"/internal/uishared/overlay" {
			continue
		}
		for _, stmt := range decl.Body.List {
			expr, ok := stmt.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := expr.X.(*ast.CallExpr)
			if ok && importedName(call.Fun, alias, "ApplySearchRowFocus") && len(call.Args) == 3 && identifierIs(call.Args[1], id.Name) {
				return true
			}
		}
	}
	return false
}

func TestGenericAccentVariantsFollowAppearance(t *testing.T) {
	targets := []struct {
		pkg, name, discriminant, variant string
		usesDefault                      bool
		fn                               *ast.FuncDecl
	}{
		{pkg: "ui/table/", name: "valueBarColors", discriminant: "tone", variant: "ValueBarAccent", usesDefault: true},
		{pkg: "ui/button/", name: "resolveSlidePalette", discriminant: "variant", variant: "SlidePrimary"},
	}
	var positions *token.FileSet
	walkPublicUIPackages(t, func(path string, fset *token.FileSet, source uiSource) {
		positions = fset
		for i := range targets {
			target := &targets[i]
			if !strings.HasPrefix(path, target.pkg) {
				continue
			}
			for _, decl := range source.syntax.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != target.name {
					continue
				}
				if target.fn != nil {
					t.Fatalf("%s: duplicate accent gate target %s (first at %s)", fset.Position(fn.Pos()), target.name, fset.Position(target.fn.Pos()))
				}
				target.fn = fn
			}
		}
	})
	for _, target := range targets {
		if target.fn == nil {
			t.Fatalf("%s: missing accent gate target %s", target.pkg, target.name)
		}
		checkGenericAccent(t, positions, target.fn, target.discriminant, target.variant, target.usesDefault)
	}
}

func contrastFunction(file *ast.File, name string) *ast.FuncDecl {
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name {
			return fn
		}
	}
	return nil
}

func checkGenericAccent(t *testing.T, fset *token.FileSet, fn *ast.FuncDecl, discriminant, variant string, usesDefault bool) {
	t.Helper()
	check := func(n ast.Node) bool {
		accent, ok := n.(*ast.SelectorExpr)
		if !ok || accent.Sel.Name != "Blue" {
			return true
		}
		if group, ok := ast.Unparen(accent.X).(*ast.SelectorExpr); ok && group.Sel.Name == "Accent" && identifierIs(group.X, "tok") {
			t.Errorf("%s: %s must use the appearance's generic accent", fset.Position(accent.Pos()), variant)
		}
		return true
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.SwitchStmt:
			if stmt.Tag == nil || !identifierIs(stmt.Tag, discriminant) {
				return true
			}
			var fallback *ast.CaseClause
			for _, branch := range stmt.Body.List {
				clause := branch.(*ast.CaseClause)
				if len(clause.List) == 0 {
					fallback = clause
				}
				for _, label := range clause.List {
					if identifierIs(label, variant) {
						ast.Inspect(clause, check)
						return true
					}
				}
			}
			if usesDefault && fallback != nil {
				ast.Inspect(fallback, check)
			}
		case *ast.IfStmt:
			cmp, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
			if ok && cmp.Op == token.EQL && ((identifierIs(cmp.X, discriminant) && identifierIs(cmp.Y, variant)) ||
				(identifierIs(cmp.Y, discriminant) && identifierIs(cmp.X, variant))) {
				ast.Inspect(stmt.Body, check)
			}
		}
		return true
	})
}
