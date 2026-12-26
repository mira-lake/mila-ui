package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestStraightColorMixAvoidsTransparentSentinels(t *testing.T) {
	for name, file := range libraryFiles(t) {
		if n := transparentMixes(file); n != 0 {
			t.Errorf("%s: %d transparent endpoints need a hue-preserving fade or premultiplied mix", name, n)
		}
	}
}

func transparentMixes(f productionFile) int {
	total := 0
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		method := gateSelector(call.Fun, "Mix")
		if method == nil {
			continue
		}
		if transparentSentinel(f, method.X) ||
			len(call.Args) == 2 && transparentSentinel(f, call.Args[0]) && colorOperand(f, method.X) {
			total++
		}
	}
	return total
}

func TestTransparentMixIndexAndShadow(t *testing.T) {
	for _, tc := range []struct {
		body string
		want int
	}{
		{"_=m.from[0].Mix(s.Transparent,.4)", 1},
		{"_=m.from[0].Mix(m.from[1],.4)", 0},
		{"s:=struct{Transparent s.Color}{m.from[0]};_=s.Transparent.Mix(m.from[1],.4)", 0},
	} {
		t.Run(tc.body, func(t *testing.T) {
			fixtureTracks(t, `import s "github.com/egoist/mygo/style"
 type state struct{from [2]s.Color}
 func f(m *state){`+tc.body+"}", func(t *testing.T, f productionFile) {
				if got := transparentMixes(f); got != tc.want {
					t.Fatalf("transparent mixes = %d, want %d", got, tc.want)
				}
			})
		})
	}
}

func TestTransparentMixFixtures(t *testing.T) {
	for _, src := range []string{
		`import s "github.com/egoist/mygo/style"
		func f(c s.Color){
			_=s.Transparent.Mix(c,.2)
			_=s.Color{}.Mix(c,.2)
			_=s.RGB(10,20,30).Mix(s.Transparent,.2)
			_=s.RGB(10,20,30).Mix(c,.2)
			_=s.Color{A:255}.Mix(c,.2)
			s:=struct{Transparent s.Color}{c}
			_=s.Transparent.Mix(c,.2)
		}`,
		`import . "github.com/egoist/mygo/style"
		func f(c Color){
			_=Transparent.Mix(c,.2)
			_=(Color{}).Mix(c,.2)
			_=RGB(10,20,30).Mix(Color{},.2)
			_=RGB(10,20,30).Mix(c,.2)
			Transparent:=c
			_=Transparent.Mix(c,.2)
		}`,
	} {
		fixtureTracks(t, src, func(t *testing.T, f productionFile) {
			if got := transparentMixes(f); got != 3 {
				t.Errorf("transparent mixes = %d, want 3", got)
			}
		})
	}
}

func transparentSentinel(f productionFile, expr ast.Expr) bool {
	if literal, ok := ast.Unparen(expr).(*ast.CompositeLit); ok {
		return len(literal.Elts) == 0 && gateMember(f, literal.Type, tokenStylePath) == "Color"
	}
	return gateMember(f, expr, tokenStylePath) == "Transparent"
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
	white := style.RGB(255, 255, 255)
	for _, kind := range []string{"linear", "radial", "path"} {
		t.Run(kind, func(t *testing.T) {
			ui.TakeTurn(t)
			tt := ui.NewTester(func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(white)).Children(func() {
					for _, end := range []style.Color{style.Transparent, paintutil.TransparentOf(white), style.RGB(255, 0, 0)} {
						stops := []ui.GradientStop{{Color: white, At: 0}, {Color: end, At: 1}}
						ui.Box().Style(style.Size(48)).Draw(func(p *ui.Painter, r ui.Rect) {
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
			defer tt.Close()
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
		"mountPopupSearchOverlay": "ui/picker/",
		"renderExecutionSearch":   "x/modelpicker/",
		"chooser":                 "x/composer/",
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
			total, missing := searchRowFocus(source.syntax, decl)
			if total == 0 {
				t.Errorf("%s: no search editor detected in %s", path, name)
			}
			for _, pos := range missing {
				t.Errorf("%s: a search editor needs a focus-within cue on its row", fset.Position(pos))
			}
		}
	})
	for name, pkg := range searchBuilders {
		t.Errorf("%s: update the search focus check for the moved search builder %s", pkg, name)
	}
}

// Search inputs can live inside a dynamic panel and several input handlers.
// Match the row and its child builder in the same lexical block.
func searchRowFocus(file *ast.File, fn *ast.FuncDecl) (int, []token.Pos) {
	var inputPkg, overlayPkg string
	for alias, pkg := range fileImports(file) {
		switch pkg {
		case modulePath + "/ui/input":
			inputPkg = alias
		case modulePath + "/internal/uishared/overlay":
			overlayPkg = alias
		}
	}
	isEditor := func(call *ast.CallExpr) bool {
		return inputPkg != "" && (importedName(call.Fun, inputPkg, "Input") || importedName(call.Fun, inputPkg, "SearchInput"))
	}
	guarded := make(map[*ast.CallExpr]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		block, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		rows := make(map[string]bool)
		for _, stmt := range block.List {
			expr, ok := stmt.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := expr.X.(*ast.CallExpr)
			if !ok {
				continue
			}
			if overlayPkg != "" && importedName(call.Fun, overlayPkg, "ApplySearchRowFocus") && len(call.Args) == 2 {
				if id, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok {
					rows[id.Name] = true
				}
				continue
			}
			method, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || method.Sel.Name != "Children" || len(call.Args) != 1 {
				continue
			}
			id, ok := ast.Unparen(method.X).(*ast.Ident)
			if !ok || !rows[id.Name] {
				continue
			}
			ast.Inspect(call.Args[0], func(child ast.Node) bool {
				if c, ok := child.(*ast.CallExpr); ok {
					guarded[c] = true
				}
				return true
			})
		}
		return true
	})
	var total int
	var missing []token.Pos
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if isEditor(call) {
				total++
			} else if nativeRingDisabled(call) == nil {
				return true
			}
			if !guarded[call] {
				missing = append(missing, call.Pos())
			}
		}
		return true
	})
	return total, missing
}

func TestSearchRowFocusFixtures(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"nested", "layer.Children(func(){o.ApplySearchRowFocus(r, radius); r.Children(func(){hub.Wrap(func(){i.Input(value,opts)})})})", 0},
		{"different row", "o.ApplySearchRowFocus(other,radius); r.Children(func(){i.Input(value,opts)})", 1},
		{"missing cue", "r.Children(func(){i.SearchInput(value,opts)})", 1},
		{"unguarded sibling", "o.ApplySearchRowFocus(r,radius); r.Children(func(){i.Input(value,opts)}); editor.FocusRing(false)", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "search.go", "package sample\nimport i \""+modulePath+"/ui/input\"\nimport o \""+modulePath+"/internal/uishared/overlay\"\nfunc build(){"+tc.body+"}", 0)
			if err != nil {
				t.Fatal(err)
			}
			total, missing := searchRowFocus(f, contrastFunction(f, "build"))
			if total != 1 || len(missing) != tc.want {
				t.Fatalf("found %d inputs and %d missing cues, want 1 and %d", total, len(missing), tc.want)
			}
		})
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

func TestGenericAccentVariantsFollowAppearance(t *testing.T) {
	targets := []struct {
		pkg, name, discriminant, variant string
		usesDefault                      bool
		fn                               *ast.FuncDecl
	}{
		{pkg: "ui/table/", name: "valueBarColors", discriminant: "tone", variant: "ValueBarAccent", usesDefault: true},
		{pkg: "ui/slideconfirm/", name: "resolveSlidePalette", discriminant: "variant", variant: "Primary"},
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
