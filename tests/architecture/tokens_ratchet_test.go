package architecture_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

const (
	mygoUIImportPath    = "github.com/egoist/mygo/ui"
	milaThemeImportPath = "github.com/mira-lake/mila-ui/ui/theme"
	milaUIPrefix        = "github.com/mira-lake/mila-ui/ui/"
)

type tokenDebt struct {
	colorLit    int
	staticAlpha int
}

// legacyTokenDebt records the exact pre-standard baseline for existing packages
// under ui/, keyed by full package path relative to ui/ (so subpackages cannot
// borrow a parent package's legacy budget).
//
// Tracked via go/types:
//   - colorLit:    ui.Hex, ui.RGB, ui.RGBA (including aliases, dot imports, and
//     function values) plus non-empty ui.Color{...} composite literals.
//   - staticAlpha: theme.WithAlpha8(c, arg) for constants from 1 through 254, and
//     (ui.Color).Alpha(arg) and theme.ScaleAlpha(c, arg) where arg
//     is a compile-time constant expression (including const identifiers, unary/
//     binary folding like 1-.5 or +.5) or a local variable assigned only
//     compile-time constants in its function body.
//
// Packages absent from this map—including every new package—have an implicit
// ceiling of {0, 0}. Both regressions (got > limit) AND stale ceilings
// (got < limit or removed package) fail TestSemanticTokenRatchet so paid-down
// debt can never be silently re-spent.
// Narrow, verified static-opacity budgets that cannot be replaced by semantic tokens.
var legacyTokenDebt = map[string]tokenDebt{
	"codeblock":  {staticAlpha: 2}, // syntax_resolve.go: standalone IDE syntax-palette selection and scrollbar alpha constants
	"diffviewer": {staticAlpha: 1}, // gutter.go: translucent DrawOver intraline word overlay on OLED where tone.SurfacePressed is opaque
}

// exemptPaletteDataFiles lists the narrow file-scoped data exemptions outside
// ui/theme and ui/icons/brands, keyed by slash-separated path relative to ui/.
// Sibling UI chrome files in the same packages remain strictly enforced at {0, 0}.
var exemptPaletteDataFiles = map[string]string{
	"appearance/accent_data.go":    "curated brand accent color seeds for appearance accent swatches",
	"codeblock/syntax_themes.go":   "independent multi-style IDE syntax palettes (Mila/Classic/Catppuccin)",
	"colorpicker/spectrum_data.go": "mathematical HSV hue/SV spectrum stops, neutral checkerboard cells, and neutral sample inks",
}

// TestSemanticTokenRatchet enforces strict downward-only semantic token debt
// ceilings across every ui/* package outside ui/theme and third-party brand
// marks in ui/icons/brands.
func TestSemanticTokenRatchet(t *testing.T) {
	root := repoRoot(t)
	for relFile := range exemptPaletteDataFiles {
		full := filepath.Join(root, "ui", filepath.FromSlash(relFile))
		if _, err := os.Stat(full); err != nil {
			t.Errorf("ui/%s: stale exemptPaletteDataFiles entry (%v); remove it", relFile, err)
		}
	}
	actual := map[string]tokenDebt{}
	files := libraryFiles(t)
	for filename, f := range files {
		if rel, ok := strings.CutPrefix(filename, "ui/"); ok {
			pkg := path.Dir(rel)
			if pkg == "theme" || pkg == "icons/brands" || isExemptPaletteDataFile(pkg, path.Base(rel)) {
				continue
			}
			debt := tokenCounter(f)(f.file)
			sum := actual[pkg]
			sum.colorLit += debt.colorLit
			sum.staticAlpha += debt.staticAlpha
			actual[pkg] = sum

		}
	}
	for _, msg := range sharedTokenProblems(files, nil) {
		t.Error(msg)
	}
	if errs := checkRatchetBudgets(actual, legacyTokenDebt); len(errs) > 0 {
		for _, msg := range errs {
			t.Error(msg)
		}
	}
}

// checkRatchetBudgets validates strict ratchet monotonicity:
//   - got > limit  => regression (new ad-hoc color or static opacity)
//   - got < limit  => stale ceiling (must be lowered immediately so freed budget cannot be re-spent)
//   - stale key    => package removed or reached {0, 0} and must be deleted from legacyTokenDebt
func checkRatchetBudgets(actual, budgets map[string]tokenDebt) []string {
	var errs []string
	pkgs := make([]string, 0, len(actual))
	for pkg := range actual {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		got := actual[pkg]
		limit := budgets[pkg]
		if got.colorLit > limit.colorLit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: hardcoded color literal count (ui.Hex/RGB/RGBA/Color{...}) = %d, exceeds ratchet ceiling %d; consume ui/theme semantic tokens",
				pkg, got.colorLit, limit.colorLit))
		} else if got.colorLit < limit.colorLit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: hardcoded color literal count dropped to %d (ceiling %d); lower legacyTokenDebt[%q].colorLit to %d so freed debt cannot be re-spent",
				pkg, got.colorLit, limit.colorLit, pkg, got.colorLit))
		}
		if got.staticAlpha > limit.staticAlpha {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: static opacity derivation count (.Alpha/ScaleAlpha/WithAlpha8) = %d, exceeds ratchet ceiling %d; consume ui/theme semantic tokens",
				pkg, got.staticAlpha, limit.staticAlpha))
		} else if got.staticAlpha < limit.staticAlpha {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: static opacity derivation count dropped to %d (ceiling %d); lower legacyTokenDebt[%q].staticAlpha to %d so freed debt cannot be re-spent",
				pkg, got.staticAlpha, limit.staticAlpha, pkg, got.staticAlpha))
		}
	}

	budgetKeys := make([]string, 0, len(budgets))
	for pkg := range budgets {
		budgetKeys = append(budgetKeys, pkg)
	}
	sort.Strings(budgetKeys)
	for _, pkg := range budgetKeys {
		limit := budgets[pkg]
		if limit.colorLit == 0 && limit.staticAlpha == 0 {
			errs = append(errs, fmt.Sprintf("ui/%s: legacyTokenDebt entry is {0, 0}; remove it", pkg))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("ui/%s: stale legacyTokenDebt entry (package no longer exists or has zero debt); remove it", pkg))
		}
	}
	return errs
}

// TestSemanticTokenRatchetAdversarialBypasses verifies that every known AST
// bypass is caught by the go/types scanner while legitimate dynamic animation
// opacity expressions and empty ui.Color{} zero values remain allowed.
func TestSemanticTokenRatchetAdversarialBypasses(t *testing.T) {
	root := repoRoot(t)
	_, exports := listGoPackages(t, root)

	cases := []struct {
		name string
		src  string
		want tokenDebt
	}{
		{
			name: "direct_hex_rgb_rgba_struct_and_zero",
			src: `package p
import "github.com/egoist/mygo/ui"
func f() {
	_ = ui.Hex("#123456")
	_ = ui.RGB(1, 2, 3)
	_ = ui.RGBA(1, 2, 3, 0.5)
	_ = ui.Color{R: 10, G: 20, B: 30, A: 255}
	_ = ui.Color{} // transparent zero value: allowed
}
`,
			want: tokenDebt{colorLit: 4, staticAlpha: 0},
		},
		{
			name: "import_alias_and_function_values",
			src: `package p
import myui "github.com/egoist/mygo/ui"
import th "github.com/mira-lake/mila-ui/ui/theme"
func f(c myui.Color) {
	hexFn := myui.Hex
	_ = hexFn("#abcdef")
	_ = myui.RGB(4, 5, 6)
	alphaFn := c.Alpha
	_ = alphaFn(0.4)
	scaleFn := th.ScaleAlpha
	_ = scaleFn(c, 0.5)
}
`,
			want: tokenDebt{colorLit: 2, staticAlpha: 2},
		},
		{
			name: "dot_import",
			src: `package p
import . "github.com/egoist/mygo/ui"
func f() {
	_ = Hex("#ffffff")
	_ = RGBA(0, 0, 0, 0.2)
}
`,
			want: tokenDebt{colorLit: 2, staticAlpha: 0},
		},
		{
			name: "const_and_folded_alpha_expressions",
			src: `package p
import "github.com/egoist/mygo/ui"
import "github.com/mira-lake/mila-ui/ui/theme"
const half = 0.5
func f(c ui.Color) {
	_ = c.Alpha(half)
	_ = c.Alpha(1 - 0.5)
	_ = c.Alpha(+0.25)
	_ = c.Alpha(float32(0.12))
	_ = theme.ScaleAlpha(c, 1-half)
	_ = ui.Color.Alpha(c, 0.3)
}
`,
			want: tokenDebt{colorLit: 0, staticAlpha: 6},
		},
		{
			name: "color_type_alias",
			src: `package p
import "github.com/egoist/mygo/ui"
type ink = ui.Color
func f(c ink) {
 c.R,c.G,c.B,c.A=1,2,c.R,5
	_ = ink{R: 12}
	_ = c.Alpha(0.5)
}
`,
			want: tokenDebt{colorLit: 3, staticAlpha: 1},
		},
		{
			name: "static_branch_var_caught_dynamic_animation_allowed",
			src: `package p
import "github.com/egoist/mygo/ui"
func f(c ui.Color, dark bool, progress float32) {
	fillAlpha := float32(0.10)
	if dark {
		fillAlpha = 0.20
	}
	_ = c.Alpha(fillAlpha)       // static branch var => caught
	_ = c.Alpha(progress)        // parameter => allowed
	_ = c.Alpha(progress * 0.5)  // animation expression => allowed
	dyn := progress
	if dark {
		dyn = 0.5
	}
	_ = c.Alpha(dyn)             // mixed dynamic/const => allowed
}
`,
			want: tokenDebt{colorLit: 0, staticAlpha: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := typeCheckAndCountSource(t, tc.name+".go", tc.src, exports)
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	// Verify strict ratchet monotonicity & subpackage isolation rules.
	if errs := checkRatchetBudgets(
		map[string]tokenDebt{"foo": {colorLit: 2, staticAlpha: 1}},
		map[string]tokenDebt{"foo": {colorLit: 1, staticAlpha: 1}},
	); len(errs) == 0 {
		t.Error("expected error when got.colorLit > limit.colorLit")
	}
	if errs := checkRatchetBudgets(
		map[string]tokenDebt{"foo": {colorLit: 0, staticAlpha: 1}},
		map[string]tokenDebt{"foo": {colorLit: 1, staticAlpha: 1}},
	); len(errs) == 0 {
		t.Error("expected error when got.colorLit < limit.colorLit (stale ceiling)")
	}
	if errs := checkRatchetBudgets(
		map[string]tokenDebt{},
		map[string]tokenDebt{"removed": {colorLit: 1, staticAlpha: 0}},
	); len(errs) == 0 {
		t.Error("expected error for stale/removed key in legacyTokenDebt")
	}
	if errs := checkRatchetBudgets(
		map[string]tokenDebt{"foo": {colorLit: 1}, "foo/sub": {colorLit: 1}},
		map[string]tokenDebt{"foo": {colorLit: 1}},
	); len(errs) == 0 {
		t.Error("expected error when subpackage ui/foo/sub adds debt without its own ceiling")
	}

	// Verify file-scoped palette data exemptions never leak to sibling chrome files.
	if !isExemptPaletteDataFile("codeblock", "syntax_themes.go") {
		t.Error("expected codeblock/syntax_themes.go to be exempt")
	}
	if isExemptPaletteDataFile("codeblock", "codeblock.go") || isExemptPaletteDataFile("codeblock", "theme.go") {
		t.Error("sibling codeblock chrome files must never be exempt")
	}
	if !isExemptPaletteDataFile("colorpicker", "spectrum_data.go") {
		t.Error("expected colorpicker/spectrum_data.go to be exempt")
	}
	if isExemptPaletteDataFile("colorpicker", "colorpicker.go") || isExemptPaletteDataFile("colorpicker", "spectrum.go") {
		t.Error("sibling colorpicker chrome files must never be exempt")
	}
}

func TestSemanticTokenRatchetScansInactiveFiles(t *testing.T) {
	const source = `//go:build js

package p
import sdk "github.com/egoist/mygo/ui"
import palettes "github.com/mira-lake/mila-ui/ui/theme"
type ink = sdk.Color
const half = 0.5
func f(c ink, scale float32) {
c.R,c.A=12,255
	_ = sdk.Hex
	_ = ink{R: 12}
	_ = sdk.Color{}
	_ = c.Alpha(half)
	_ = c.Alpha(scale)
	_ = palettes.ScaleAlpha(c, 1-half)
}
`
	file, err := parser.ParseFile(token.NewFileSet(), "palette_js.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tokenCounter(productionFile{file: file})(file), (tokenDebt{colorLit: 3, staticAlpha: 2}); got != want {
		t.Errorf("inactive file token debt = %+v, want %+v", got, want)
	}
}

func isExemptPaletteDataFile(relPkg, filename string) bool {
	_, ok := exemptPaletteDataFiles[relPkg+"/"+filepath.ToSlash(filename)]
	return ok
}

func typeCheckAndCountSource(t *testing.T, filename, src string, exports map[string]string) tokenDebt {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	info := newTypeInfo()
	conf := types.Config{
		Importer: newExportImporter(fset, exports),
	}
	if _, err := conf.Check("synthetic/testpkg", fset, []*ast.File{f}, info); err != nil {
		t.Fatalf("type-check %s: %v", filename, err)
	}
	return tokenCounter(newProductionFile(f, info))(f)
}

func sharedTokenProblems(files map[string]productionFile, allowed map[string]tokenDebt) []string {
	actual := map[string]tokenDebt{}
	for filename, f := range files {
		if !strings.HasPrefix(filename, "internal/uishared/") {
			continue
		}
		count := tokenCounter(f)
		declarationNodes(f.file, func(name string, decl ast.Decl) {
			key := filename + " " + name
			sum := actual[key]
			got := count(decl)
			sum.colorLit += got.colorLit
			sum.staticAlpha += got.staticAlpha
			actual[key] = sum
		})
	}
	return symbolDifferences(actual, allowed)
}

// tokenCounter resolves file-wide bindings once, including assignments outside the declaration being counted.
func tokenCounter(file productionFile) func(ast.Node) tokenDebt {
	info := file.info
	byteRefs := alphaByteReferences(file)
	byteVars := collectConstOnlyVars(file, alphaByteConstant, false)
	if info == nil {
		imports := file.importNames()
		return func(root ast.Node) tokenDebt {
			return countSyntaxTokens(root, imports, file, byteRefs, byteVars)
		}
	}
	constVars := collectConstOnlyVars(file, func(v constant.Value) bool { return v != nil }, true)
	alphaFnVars, scaleFnVars := collectOpacityFnVars(file.file, info)
	return func(root ast.Node) tokenDebt {
		var total tokenDebt
		ast.Inspect(root, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.Ident:
				if fn, ok := info.Uses[node].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == mygoUIImportPath {
					switch fn.Name() {
					case "Hex", "RGB", "RGBA":
						total.colorLit++
					}
				}
			case *ast.IncDecStmt:
				if sel, ok := ast.Unparen(node.X).(*ast.SelectorExpr); ok && isRGBChannel(sel.Sel.Name) && sdkType(info.TypeOf(sel.X), "Color") {
					total.colorLit++
				}
			case *ast.AssignStmt:
				for i, lhs := range node.Lhs {
					sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
					if ok && i < len(node.Rhs) && sdkType(info.TypeOf(sel.X), "Color") && isRGBChannel(sel.Sel.Name) && info.Types[node.Rhs[i]].Value != nil {
						total.colorLit++
					}
				}
			case *ast.CompositeLit:
				if len(node.Elts) > 0 && isMyGoColorType(info.TypeOf(node)) {
					total.colorLit++
				}
			case *ast.CallExpr:
				if withStaticAlphaByte(file, node, byteRefs, byteVars) {
					total.staticAlpha++
				}
				if arg, ok := opacityCallArg(node, info, alphaFnVars, scaleFnVars); ok {
					if isStaticAlphaArg(arg, info, constVars) {
						total.staticAlpha++
					}
				}
			}
			return true
		})
		return total
	}
}

func isMyGoColorType(typ types.Type) bool {
	return namedType(typ, mygoUIImportPath, "Color")
}

// countSyntaxTokens covers references that can be identified without linking
// a platform file to the rest of its package.
func countSyntaxTokens(root ast.Node, imports map[string]string, file productionFile, byteRefs, byteVars map[any]bool) tokenDebt {
	var total tokenDebt
	selectorNames := map[*ast.Ident]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		var constructor ast.Expr
		switch node := n.(type) {
		case *ast.SelectorExpr:
			selectorNames[node.Sel] = true
			constructor = node
		case *ast.Ident:
			if !selectorNames[node] {
				constructor = node
			}
		case *ast.IncDecStmt:
			if sel, ok := ast.Unparen(node.X).(*ast.SelectorExpr); ok && isRGBChannel(sel.Sel.Name) && syntaxColor(sel.X, imports, 0) {
				total.colorLit++
			}
		case *ast.AssignStmt:
			for i, lhs := range node.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if ok && i < len(node.Rhs) && isRGBChannel(sel.Sel.Name) && syntaxColor(sel.X, imports, 0) && syntaxStaticNumber(node.Rhs[i]) {
					total.colorLit++
				}
			}
		case *ast.CompositeLit:
			if len(node.Elts) != 0 && syntaxColor(node.Type, imports, 0) {
				total.colorLit++
			}
		case *ast.CallExpr:
			fun := ast.Unparen(node.Fun)
			if withStaticAlphaByte(file, node, byteRefs, byteVars) {
				total.staticAlpha++
			}
			if len(node.Args) == 2 && syntaxImportMember(fun, imports, milaThemeImportPath) == "ScaleAlpha" &&
				syntaxStaticNumber(node.Args[1]) {
				total.staticAlpha++
			}
			if sel, ok := fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Alpha" &&
				(len(node.Args) == 1 || len(node.Args) == 2) &&
				syntaxColor(sel.X, imports, 0) && syntaxStaticNumber(node.Args[len(node.Args)-1]) {
				total.staticAlpha++
			}
		}
		switch syntaxImportMember(constructor, imports, mygoUIImportPath) {
		case "Hex", "RGB", "RGBA":
			total.colorLit++
		}
		return true
	})
	return total
}

func syntaxImportMember(expr ast.Expr, imports map[string]string, dependency string) string {
	switch node := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if node.Obj == nil && imports["."+dependency] == dependency {
			return node.Name
		}
	case *ast.SelectorExpr:
		if pkg, ok := node.X.(*ast.Ident); ok && pkg.Obj == nil && imports[pkg.Name] == dependency {
			return node.Sel.Name
		}
	}
	return ""
}

func syntaxColor(expr ast.Expr, imports map[string]string, depth int) bool {
	if depth > 32 {
		return false
	}
	if syntaxImportMember(expr, imports, mygoUIImportPath) == "Color" {
		return true
	}
	switch node := ast.Unparen(expr).(type) {
	case *ast.CompositeLit:
		return syntaxColor(node.Type, imports, depth+1)
	case *ast.CallExpr:
		switch syntaxImportMember(node.Fun, imports, mygoUIImportPath) {
		case "Hex", "RGB", "RGBA":
			return true
		}
		return syntaxColor(node.Fun, imports, depth+1)
	case *ast.Ident:
		if node.Obj == nil {
			return false
		}
		switch decl := node.Obj.Decl.(type) {
		case *ast.TypeSpec:
			return decl.Assign.IsValid() && syntaxColor(decl.Type, imports, depth+1)
		case *ast.Field:
			return syntaxColor(decl.Type, imports, depth+1)
		case *ast.ValueSpec:
			if decl.Type != nil {
				return syntaxColor(decl.Type, imports, depth+1)
			}
			if len(decl.Names) == len(decl.Values) {
				for i, name := range decl.Names {
					if name.Obj == node.Obj {
						return syntaxColor(decl.Values[i], imports, depth+1)
					}
				}
			}
		case *ast.AssignStmt:
			if len(decl.Lhs) == len(decl.Rhs) {
				for i, lhs := range decl.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Obj == node.Obj {
						return syntaxColor(decl.Rhs[i], imports, depth+1)
					}
				}
			}
		}
	}
	return false
}

func syntaxStaticNumber(expr ast.Expr) bool {
	switch node := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return node.Kind == token.INT || node.Kind == token.FLOAT
	case *ast.UnaryExpr:
		return syntaxStaticNumber(node.X)
	case *ast.BinaryExpr:
		return syntaxStaticNumber(node.X) && syntaxStaticNumber(node.Y)
	case *ast.Ident:
		return node.Obj != nil && node.Obj.Kind == ast.Con
	case *ast.CallExpr:
		if id, ok := ast.Unparen(node.Fun).(*ast.Ident); ok && id.Obj == nil && len(node.Args) == 1 {
			if typ, ok := types.Universe.Lookup(id.Name).(*types.TypeName); ok {
				basic, ok := types.Unalias(typ.Type()).(*types.Basic)
				return ok && basic.Info()&(types.IsInteger|types.IsFloat) != 0 && syntaxStaticNumber(node.Args[0])
			}
		}
	}
	return false
}

func isColorAlphaSelector(sel *ast.SelectorExpr, info *types.Info) bool {
	if sel.Sel.Name != "Alpha" {
		return false
	}
	if s := info.Selections[sel]; s != nil {
		return isMyGoColorType(s.Recv())
	}
	return false
}

func isScaleAlphaExpr(expr ast.Expr, info *types.Info) bool {
	var id *ast.Ident
	switch v := expr.(type) {
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	}
	if id == nil {
		return false
	}
	fn, ok := info.Uses[id].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == milaThemeImportPath && fn.Name() == "ScaleAlpha"
}

func opacityCallArg(call *ast.CallExpr, info *types.Info, alphaFnVars, scaleFnVars map[*types.Var]bool) (ast.Expr, bool) {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		if isColorAlphaSelector(fun, info) {
			if s := info.Selections[fun]; s != nil {
				switch s.Kind() {
				case types.MethodVal:
					if len(call.Args) == 1 {
						return call.Args[0], true
					}
				case types.MethodExpr:
					if len(call.Args) == 2 {
						return call.Args[1], true
					}
				}
			}
		}
		if isScaleAlphaExpr(fun, info) && len(call.Args) == 2 {
			return call.Args[1], true
		}
	case *ast.Ident:
		if isScaleAlphaExpr(fun, info) && len(call.Args) == 2 {
			return call.Args[1], true
		}
		if v, ok := info.Uses[fun].(*types.Var); ok {
			if alphaFnVars[v] && len(call.Args) == 1 {
				return call.Args[0], true
			}
			if scaleFnVars[v] && len(call.Args) == 2 {
				return call.Args[1], true
			}
		}
	}
	return nil, false
}

func collectOpacityFnVars(f *ast.File, info *types.Info) (alphaVars, scaleVars map[*types.Var]bool) {
	alphaVars = make(map[*types.Var]bool)
	scaleVars = make(map[*types.Var]bool)
	record := func(lhs ast.Expr, rhs ast.Expr) {
		id, ok := lhs.(*ast.Ident)
		if !ok {
			return
		}
		var v *types.Var
		if obj, ok := info.Defs[id].(*types.Var); ok {
			v = obj
		} else if obj, ok := info.Uses[id].(*types.Var); ok {
			v = obj
		}
		if v == nil {
			return
		}
		if sel, ok := rhs.(*ast.SelectorExpr); ok && isColorAlphaSelector(sel, info) {
			alphaVars[v] = true
		}
		if isScaleAlphaExpr(rhs, info) {
			scaleVars[v] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			if len(stmt.Lhs) == len(stmt.Rhs) {
				for i := range stmt.Lhs {
					record(stmt.Lhs[i], stmt.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if len(stmt.Names) == len(stmt.Values) {
				for i := range stmt.Names {
					record(stmt.Names[i], stmt.Values[i])
				}
			}
		}
		return true
	})
	return alphaVars, scaleVars
}

// collectConstOnlyVars identifies local variables in a file that are ONLY ever
// initialized or assigned compile-time constant expressions (never function
// parameters, never address-taken, never assigned non-constants or mutated via
// += / ++). This catches patterns like:
//
//	alpha := float32(.10); if dark { alpha = .20 }; c.Alpha(alpha)
//
// while allowing dynamic animation progress variables.
func collectConstOnlyVars(f productionFile, accepts func(constant.Value) bool, allowZeroValue bool) map[any]bool {
	hasConstAssign := make(map[any]bool)
	disqualified := make(map[any]bool)

	varOf := func(expr ast.Expr) any {
		key := gateBinding(f, expr)
		switch v := key.(type) {
		case *types.Var:
			if allowZeroValue || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
				return v
			}
		case *ast.Object:
			if v.Kind == ast.Var && (allowZeroValue || f.file.Scope.Lookup(v.Name) != v) {
				return v
			}
		}
		return nil
	}
	disqualifyList := func(fields *ast.FieldList) {
		if fields != nil {
			for _, field := range fields.List {
				for _, id := range field.Names {
					if v := varOf(id); v != nil {
						disqualified[v] = true
					}
				}
			}
		}
	}

	ast.Inspect(f.file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			disqualifyList(node.Recv)
			disqualifyList(node.Type.Params)
			disqualifyList(node.Type.Results)
		case *ast.FuncLit:
			disqualifyList(node.Type.Params)
			disqualifyList(node.Type.Results)
		case *ast.RangeStmt:
			if v := varOf(node.Key); v != nil {
				disqualified[v] = true
			}
			if v := varOf(node.Value); v != nil {
				disqualified[v] = true
			}
		case *ast.IncDecStmt:
			if v := varOf(node.X); v != nil {
				disqualified[v] = true
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				if v := varOf(node.X); v != nil {
					disqualified[v] = true
				}
			}
		case *ast.AssignStmt:
			isSimple := node.Tok == token.DEFINE || node.Tok == token.ASSIGN
			if !isSimple || len(node.Lhs) != len(node.Rhs) {
				for _, lhs := range node.Lhs {
					if v := varOf(lhs); v != nil {
						disqualified[v] = true
					}
				}
				return true
			}
			for i, lhs := range node.Lhs {
				v := varOf(lhs)
				if v == nil {
					continue
				}
				if accepts(gateValue(f, node.Rhs[i])) {
					hasConstAssign[v] = true
				} else {
					disqualified[v] = true
				}
			}
		case *ast.ValueSpec:
			if len(node.Values) == 0 && allowZeroValue {
				return true
			}
			if len(node.Names) != len(node.Values) {
				for _, name := range node.Names {
					if v := varOf(name); v != nil {
						disqualified[v] = true
					}
				}
				return true
			}
			for i, name := range node.Names {
				v := varOf(name)
				if v == nil {
					continue
				}
				if accepts(gateValue(f, node.Values[i])) {
					hasConstAssign[v] = true
				} else {
					disqualified[v] = true
				}
			}
		}
		return true
	})

	out := make(map[any]bool)
	for v := range hasConstAssign {
		if !disqualified[v] {
			out[v] = true
		}
	}
	return out
}

func isStaticAlphaArg(expr ast.Expr, info *types.Info, constVars map[any]bool) bool {
	if info.Types[expr].Value != nil {
		return true
	}
	switch v := expr.(type) {
	case *ast.ParenExpr:
		return isStaticAlphaArg(v.X, info, constVars)
	case *ast.CallExpr:
		// Unwrap type conversion like float32(fillAlpha)
		if tv, ok := info.Types[v.Fun]; ok && tv.IsType() && len(v.Args) == 1 {
			return isStaticAlphaArg(v.Args[0], info, constVars)
		}
	case *ast.Ident:
		if obj, ok := info.Uses[v].(*types.Var); ok && constVars[obj] {
			return true
		}
	}
	return false
}

func purePalette(f productionFile) bool {
	callees := map[*ast.Ident]bool{}
	for n := range ast.Preorder(f.file) {
		switch v := n.(type) {
		case *ast.UnaryExpr:
			if v.Op == token.ARROW {
				return false
			}
		case *ast.Ident:
			if t := f.info.TypeOf(v); t != nil && !callees[v] {
				if _, ok := t.Underlying().(*types.Signature); ok {
					return false
				}
			}
		case *ast.FuncDecl, *ast.FuncLit, *ast.FuncType:
			return false
		case *ast.ImportSpec:
			if v.Name != nil && v.Name.Name == "_" {
				return false
			}
		case *ast.CallExpr:
			obj := calledObject(v.Fun, f.info)
			if !(packageFunction(obj, mygoUIImportPath, "Hex") || packageFunction(obj, mygoUIImportPath, "RGB") || packageFunction(obj, mygoUIImportPath, "RGBA")) {
				return false
			}
			switch fn := ast.Unparen(v.Fun).(type) {
			case *ast.SelectorExpr:
				callees[fn.Sel] = true
			case *ast.Ident:
				callees[fn] = true
			}
		}
	}
	return true
}

var galleryShellFiles = []string{"browser*.go", "shell_layout.go", "settings_primitives.go"}

func TestPaletteAndGalleryShell(t *testing.T) {
	files := libraryFiles(t)
	for name := range exemptPaletteDataFiles {
		if !purePalette(files["ui/"+name]) {
			t.Errorf("%s must contain only palette data", name)
		}
	}
	walkGalleryShell(t, func(p string, f productionFile) {
		if n := tokenCounter(f)(f.file).colorLit; n != 0 {
			t.Errorf("%s has %d hardcoded colors", p, n)
		}
	})
}

func walkGalleryShell(t *testing.T, visit func(string, productionFile)) {
	t.Helper()
	files, err := galleryShellSyntax()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		visit(f.name, productionFile{file: f.file})
	}
}

var galleryShellSyntax = sync.OnceValues(func() ([]namedSyntax, error) {
	root, err := filepath.Abs("../..")
	if err != nil {
		return nil, err
	}
	var files []namedSyntax
	for _, pattern := range galleryShellFiles {
		paths, err := filepath.Glob(filepath.Join(root, "internal/gallery", pattern))
		if err != nil || len(paths) == 0 {
			return nil, fmt.Errorf("glob %s: %v", pattern, err)
		}
		for _, p := range paths {
			if strings.HasSuffix(p, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
			if err != nil {
				return nil, err
			}
			files = append(files, namedSyntax{p, f})
		}
	}
	return files, nil
})

func isRGBChannel(name string) bool { return name == "R" || name == "G" || name == "B" }
