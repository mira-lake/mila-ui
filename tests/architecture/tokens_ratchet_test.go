package architecture_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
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
//   - staticAlpha: (ui.Color).Alpha(arg) and theme.ScaleAlpha(c, arg) where arg
//     is a compile-time constant expression (including const identifiers, unary/
//     binary folding like 1-.5 or +.5) or a local variable assigned only
//     compile-time constants in its function body.
//
// Packages absent from this map—including every new package—have an implicit
// ceiling of {0, 0}. Both regressions (got > limit) AND stale ceilings
// (got < limit or removed package) fail TestSemanticTokenRatchet so paid-down
// debt can never be silently re-spent.
var legacyTokenDebt = map[string]tokenDebt{
	"annotation":         {colorLit: 0, staticAlpha: 5},
	"badge":              {colorLit: 29, staticAlpha: 7},
	"button":             {colorLit: 1, staticAlpha: 22},
	"calendar":           {colorLit: 6, staticAlpha: 6},
	"card":               {colorLit: 18, staticAlpha: 70},
	"chart":              {colorLit: 20, staticAlpha: 44},
	"checkbox":           {colorLit: 3, staticAlpha: 1},
	"checkboxcard":       {colorLit: 0, staticAlpha: 3},
	"checklist":          {colorLit: 1, staticAlpha: 2},
	"codeblock":          {colorLit: 40, staticAlpha: 11},
	"colorpicker":        {colorLit: 34, staticAlpha: 10},
	"commandpalette":     {colorLit: 1, staticAlpha: 1},
	"composer":           {colorLit: 36, staticAlpha: 201},
	"diffviewer":         {colorLit: 0, staticAlpha: 1},
	"divider":            {colorLit: 0, staticAlpha: 1},
	"dropzone":           {colorLit: 2, staticAlpha: 5},
	"editabletext":       {colorLit: 0, staticAlpha: 2},
	"expandabletext":     {colorLit: 3, staticAlpha: 1},
	"filetree":           {colorLit: 0, staticAlpha: 4},
	"filter":             {colorLit: 2, staticAlpha: 22},
	"floatingpanel":      {colorLit: 4, staticAlpha: 7},
	"hovercard":          {colorLit: 2, staticAlpha: 3},
	"iconpicker":         {colorLit: 0, staticAlpha: 1},
	"imageviewer":        {colorLit: 9, staticAlpha: 3},
	"inlineedit":         {colorLit: 0, staticAlpha: 1},
	"input":              {colorLit: 0, staticAlpha: 2},
	"link":               {colorLit: 0, staticAlpha: 1},
	"list":               {colorLit: 0, staticAlpha: 9},
	"markdown":           {colorLit: 0, staticAlpha: 2},
	"menu":               {colorLit: 0, staticAlpha: 8},
	"messagenav":         {colorLit: 9, staticAlpha: 12},
	"meter":              {colorLit: 7, staticAlpha: 22},
	"notification":       {colorLit: 15, staticAlpha: 8},
	"notificationcenter": {colorLit: 1, staticAlpha: 24},
	"picker":             {colorLit: 0, staticAlpha: 10},
	"progressring":       {colorLit: 0, staticAlpha: 2},
	"radiocard":          {colorLit: 0, staticAlpha: 7},
	"recorder":           {colorLit: 2, staticAlpha: 3},
	"reorderlist":        {colorLit: 25, staticAlpha: 36},
	"searchresults":      {colorLit: 0, staticAlpha: 12},
	"segmented":          {colorLit: 0, staticAlpha: 6},
	"settings":           {colorLit: 16, staticAlpha: 126},
	"shortcut":           {colorLit: 3, staticAlpha: 13},
	"sidebar":            {colorLit: 0, staticAlpha: 16},
	"skeleton":           {colorLit: 0, staticAlpha: 3},
	"slider":             {colorLit: 23, staticAlpha: 6},
	"speechbubble":       {colorLit: 5, staticAlpha: 7},
	"spinner":            {colorLit: 0, staticAlpha: 1},
	"split":              {colorLit: 0, staticAlpha: 2},
	"spoiler":            {colorLit: 0, staticAlpha: 3},
	"status":             {colorLit: 10, staticAlpha: 5},
	"stepper":            {colorLit: 0, staticAlpha: 2},
	"surface":            {colorLit: 13, staticAlpha: 11},
	"table":              {colorLit: 1, staticAlpha: 7},
	"tableofcontents":    {colorLit: 0, staticAlpha: 2},
	"tabs":               {colorLit: 4, staticAlpha: 24},
	"tag":                {colorLit: 16, staticAlpha: 30},
	"taginput":           {colorLit: 0, staticAlpha: 1},
	"taskcard":           {colorLit: 1, staticAlpha: 26},
	"taskmonitor":        {colorLit: 1, staticAlpha: 23},
	"terrain":            {colorLit: 0, staticAlpha: 11},
	"textdiff":           {colorLit: 0, staticAlpha: 2},
	"timer":              {colorLit: 0, staticAlpha: 4},
	"toggle":             {colorLit: 2, staticAlpha: 0},
	"toolbar":            {colorLit: 1, staticAlpha: 14},
	"treetable":          {colorLit: 0, staticAlpha: 1},
	"working":            {colorLit: 14, staticAlpha: 6},
}

// TestSemanticTokenRatchet enforces strict downward-only semantic token debt
// ceilings across every ui/* package outside ui/theme and third-party brand
// marks in ui/icons/brands.
func TestSemanticTokenRatchet(t *testing.T) {
	root := repoRoot(t)
	actual, _ := scanUITokenDebt(t, root)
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
				"ui/%s: static opacity derivation count (.Alpha/ScaleAlpha) = %d, exceeds ratchet ceiling %d; consume ui/theme semantic tokens",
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
	_, exports := scanUITokenDebt(t, root)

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
}

type goListPkg struct {
	ImportPath string
	Dir        string
	Export     string
	GoFiles    []string
}

func scanUITokenDebt(t *testing.T, root string) (map[string]tokenDebt, map[string]string) {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", "-export", "-json", "./ui/...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go list -deps -export -json ./ui/... failed: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("go list -deps -export -json ./ui/... failed: %v", err)
	}

	exports := make(map[string]string)
	var uiPkgs []goListPkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p goListPkg
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if strings.HasPrefix(p.ImportPath, milaUIPrefix) {
			rel := strings.TrimPrefix(p.ImportPath, milaUIPrefix)
			if rel == "theme" || rel == "icons/brands" {
				continue
			}
			uiPkgs = append(uiPkgs, p)
		}
	}

	counts := make(map[string]tokenDebt, len(uiPkgs))
	for _, pkg := range uiPkgs {
		rel := strings.TrimPrefix(pkg.ImportPath, milaUIPrefix)
		debt := typeCheckAndCountPackage(t, pkg, exports)
		if debt.colorLit > 0 || debt.staticAlpha > 0 {
			counts[rel] = debt
		}
	}
	return counts, exports
}

func newExportImporter(fset *token.FileSet, exports map[string]string) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		exp, ok := exports[path]
		if !ok || exp == "" {
			return nil, fmt.Errorf("no export data for %q", path)
		}
		return os.Open(exp)
	})
}

func typeCheckAndCountPackage(t *testing.T, pkg goListPkg, exports map[string]string) tokenDebt {
	t.Helper()
	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(pkg.GoFiles))
	for _, name := range pkg.GoFiles {
		full := filepath.Join(pkg.Dir, name)
		f, err := parser.ParseFile(fset, full, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", full, err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	conf := types.Config{
		Importer: newExportImporter(fset, exports),
	}
	if _, err := conf.Check(pkg.ImportPath, fset, files, info); err != nil {
		t.Fatalf("type-check %s: %v", pkg.ImportPath, err)
	}
	return countTypedFiles(files, info)
}

func typeCheckAndCountSource(t *testing.T, filename, src string, exports map[string]string) tokenDebt {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	conf := types.Config{
		Importer: newExportImporter(fset, exports),
	}
	if _, err := conf.Check("synthetic/testpkg", fset, []*ast.File{f}, info); err != nil {
		t.Fatalf("type-check %s: %v", filename, err)
	}
	return countTypedFiles([]*ast.File{f}, info)
}

func countTypedFiles(files []*ast.File, info *types.Info) tokenDebt {
	var total tokenDebt
	for _, f := range files {
		constVars := collectConstOnlyVars(f, info)
		alphaFnVars, scaleFnVars := collectOpacityFnVars(f, info)

		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.Ident:
				if fn, ok := info.Uses[node].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == mygoUIImportPath {
					switch fn.Name() {
					case "Hex", "RGB", "RGBA":
						total.colorLit++
					}
				}
			case *ast.CompositeLit:
				if len(node.Elts) > 0 && isMyGoColorType(info.TypeOf(node)) {
					total.colorLit++
				}
			case *ast.CallExpr:
				if arg, ok := opacityCallArg(node, info, alphaFnVars, scaleFnVars); ok {
					if isStaticAlphaArg(arg, info, constVars) {
						total.staticAlpha++
					}
				}
			}
			return true
		})
	}
	return total
}

func isMyGoColorType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	named, ok := typ.(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == mygoUIImportPath && named.Obj().Name() == "Color"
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
func collectConstOnlyVars(f *ast.File, info *types.Info) map[*types.Var]bool {
	hasConstAssign := make(map[*types.Var]bool)
	disqualified := make(map[*types.Var]bool)

	disqualifyList := func(fields *ast.FieldList) {
		if fields == nil {
			return
		}
		for _, fl := range fields.List {
			for _, name := range fl.Names {
				if v, ok := info.Defs[name].(*types.Var); ok {
					disqualified[v] = true
				}
			}
		}
	}

	varOf := func(expr ast.Expr) *types.Var {
		id, ok := expr.(*ast.Ident)
		if !ok {
			return nil
		}
		if v, ok := info.Defs[id].(*types.Var); ok {
			return v
		}
		if v, ok := info.Uses[id].(*types.Var); ok {
			return v
		}
		return nil
	}

	ast.Inspect(f, func(n ast.Node) bool {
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
				if info.Types[node.Rhs[i]].Value != nil {
					hasConstAssign[v] = true
				} else {
					disqualified[v] = true
				}
			}
		case *ast.ValueSpec:
			if len(node.Values) == 0 {
				// Uninitialized var declaration (zero value); allow if later only assigned constants.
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
				if info.Types[node.Values[i]].Value != nil {
					hasConstAssign[v] = true
				} else {
					disqualified[v] = true
				}
			}
		}
		return true
	})

	out := make(map[*types.Var]bool)
	for v := range hasConstAssign {
		if !disqualified[v] {
			out[v] = true
		}
	}
	return out
}

func isStaticAlphaArg(expr ast.Expr, info *types.Info, constVars map[*types.Var]bool) bool {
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
