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
	tokenStylePath      = "github.com/egoist/mygo/style"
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
//   - colorLit:    style.Hex, ParseHex, RGB, RGBA, P3 and Oklch (including aliases, dot imports, and
//     function values) plus non-empty style.Color{...} composite literals.
//   - staticAlpha: theme.WithAlpha8(c, arg) for constants from 1 through 254, and
//     (style.Color).Alpha(arg) and theme.ScaleAlpha(c, arg) where arg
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
		if ns, rel, ok := trimPublicRelPath(filename); ok {
			pkg := path.Dir(rel)
			if ns == "ui" && (pkg == "theme" || pkg == "icons/brands" || isExemptPaletteDataFile(pkg, path.Base(rel))) {
				continue
			}
			key := pkg
			if ns != "ui" {
				key = ns + "/" + pkg
			}
			debt := tokenCounter(f)(f.file)
			sum := actual[key]
			sum.colorLit += debt.colorLit
			sum.staticAlpha += debt.staticAlpha
			actual[key] = sum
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
		label := formatPublicPkgKey(pkg)
		if got.colorLit > limit.colorLit {
			errs = append(errs, fmt.Sprintf(
				"%s: hardcoded color literal count (style color constructors, literals or channel updates) = %d, exceeds ratchet ceiling %d; consume ui/theme semantic tokens",
				label, got.colorLit, limit.colorLit))
		} else if got.colorLit < limit.colorLit {
			errs = append(errs, fmt.Sprintf(
				"%s: hardcoded color literal count dropped to %d (ceiling %d); lower legacyTokenDebt[%q].colorLit to %d so freed debt cannot be re-spent",
				label, got.colorLit, limit.colorLit, pkg, got.colorLit))
		}
		if got.staticAlpha > limit.staticAlpha {
			errs = append(errs, fmt.Sprintf(
				"%s: static opacity derivation count (.Alpha/ScaleAlpha/WithAlpha8) = %d, exceeds ratchet ceiling %d; consume ui/theme semantic tokens",
				label, got.staticAlpha, limit.staticAlpha))
		} else if got.staticAlpha < limit.staticAlpha {
			errs = append(errs, fmt.Sprintf(
				"%s: static opacity derivation count dropped to %d (ceiling %d); lower legacyTokenDebt[%q].staticAlpha to %d so freed debt cannot be re-spent",
				label, got.staticAlpha, limit.staticAlpha, pkg, got.staticAlpha))
		}
	}

	budgetKeys := make([]string, 0, len(budgets))
	for pkg := range budgets {
		budgetKeys = append(budgetKeys, pkg)
	}
	sort.Strings(budgetKeys)
	for _, pkg := range budgetKeys {
		limit := budgets[pkg]
		label := formatPublicPkgKey(pkg)
		if limit.colorLit == 0 && limit.staticAlpha == 0 {
			errs = append(errs, fmt.Sprintf("%s: legacyTokenDebt entry is {0, 0}; remove it", label))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("%s: stale legacyTokenDebt entry (package no longer exists or has zero debt); remove it", label))
		}
	}
	return errs
}

// TestSemanticTokenRatchetAdversarialBypasses verifies that every known AST
// bypass is caught by the go/types scanner while legitimate dynamic animation
// opacity expressions and empty style.Color{} zero values remain allowed.
func TestSemanticTokenRatchetAdversarialBypasses(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want tokenDebt
	}{
		{
			name: "direct_hex_rgb_rgba_struct_and_zero",
			src: `import "github.com/egoist/mygo/style"
func f() {
	_ = style.Hex("#123456")
	_ = style.RGB(1, 2, 3)
	_ = style.RGBA(1, 2, 3, 0.5)
	_ = style.Color{R: 10, G: 20, B: 30, A: 255}
	_ = style.Color{} // unset zero value: allowed
}
`,
			want: tokenDebt{colorLit: 4, staticAlpha: 0},
		},
		{
			name: "import_alias_and_function_values",
			src: `import paint "github.com/egoist/mygo/style"
import th "github.com/mira-lake/mila-ui/ui/theme"
func f(c paint.Color) {
	hexFn := paint.Hex
	_ = hexFn("#abcdef")
	_ = paint.RGB(4, 5, 6)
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
			src: `import . "github.com/egoist/mygo/style"
func f() {
	_ = Hex("#ffffff")
	_ = RGBA(0, 0, 0, 0.2)
}
`,
			want: tokenDebt{colorLit: 2, staticAlpha: 0},
		},
		{
			name: "const_and_folded_alpha_expressions",
			src: `import "github.com/egoist/mygo/style"
import "github.com/mira-lake/mila-ui/ui/theme"
const half = 0.5
func f(c style.Color) {
	_ = c.Alpha(half)
	_ = c.Alpha(1 - 0.5)
	_ = c.Alpha(+0.25)
	_ = c.Alpha(float32(0.12))
	_ = theme.ScaleAlpha(c, 1-half)
	_ = style.Color.Alpha(c, 0.3)
}
`,
			want: tokenDebt{colorLit: 0, staticAlpha: 6},
		},
		{
			name: "color_type_alias",
			src: `import "github.com/egoist/mygo/style"
type ink = style.Color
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
			src: `import "github.com/egoist/mygo/style"
func f(c style.Color, dark bool, progress float32) {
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
		{
			name: "wide_colors_and_parsed_hex",
			src: `import s "github.com/egoist/mygo/style"
func f() {
	_ = s.P3(1, 0, 0)
	_, _ = s.ParseHex("#abc")
	makeColor := s.Oklch
	_ = makeColor(.5, .2, 20)
	_ = s.Transparent
	_ = s.LightDark(s.Palette.Text, s.Palette.Accent)
}`,
			want: tokenDebt{colorLit: 3},
		},
		{
			name: "chained_method_and_function_values",
			src: `import . "github.com/egoist/mygo/style"
import th "github.com/mira-lake/mila-ui/ui/theme"
type ink = Color
func f(c *ink, progress float32) {
	const half = 1.0/2
	m := ink.Alpha
	alias := m
	_ = (alias)(*c, half)
	var alpha func(float32) Color
	alpha = c.Alpha
	_ = (alpha)(half)
	scale := th.ScaleAlpha
	again := scale
	_ = again(*c, half)
	_ = again(*c, progress)
	set := th.WithAlpha8
	change := set
	_ = change(*c, 128-1)
	_ = change(*c, 255)
	_ = Palette.Text.Alpha(half)
	_ = LightDark(Transparent, Palette.Accent).Alpha(half)
	c.B = 8 * 2
}`,
			want: tokenDebt{colorLit: 1, staticAlpha: 6},
		},
		{
			name: "unrelated_color_and_shadowed_functions",
			src: `import . "github.com/egoist/mygo/style"
type other struct{ R byte }
func (other) Alpha(float32) {}
func f() {
	Hex := func(string) {}
	Hex("text")
	x := other{R: 1}
	x.R++
	x.Alpha(.2)
	_ = Color{}
}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixtureTracks(t, tc.src, func(t *testing.T, f productionFile) {
				if got := tokenCounter(f)(f.file); got != tc.want {
					t.Errorf("got %+v, want %+v", got, tc.want)
				}
			})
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
	if isExemptPaletteDataFile("codeblock", "syntax_themes.go") {
		t.Error("codeblock has no embedded palette data")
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
import sdk "github.com/egoist/mygo/style"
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

func sharedTokenProblems(files map[string]productionFile, allowed map[string]tokenDebt) []string {
	return sharedTokenProblemsWith(files, allowed, recipeReads)
}

func sharedTokenProblemsWith(files map[string]productionFile, allowed map[string]tokenDebt, recipes []readKey) []string {
	actual := map[string]tokenDebt{}
	reg := readRegistry{recipe: readCounts(recipes)}
	for filename, f := range files {
		if !strings.HasPrefix(filename, "internal/uishared/") {
			continue
		}
		var approvedAlpha map[ast.Node]bool
		if path.Dir(filename) == recipePackage && f.info != nil {
			for _, r := range scanStaticColorMixes(f, nil, filename) {
				if r.key.kind == "WithAlpha8(static)" && reg.consume(f, r) {
					if approvedAlpha == nil {
						approvedAlpha = map[ast.Node]bool{}
					}
					approvedAlpha[r.node] = true
				}
			}
		}
		count := tokenCounterWith(f, approvedAlpha)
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

func TestRecipeStaticAlphaPermissions(t *testing.T) {
	const file = recipePackage + "/alpha.go"
	const src = `import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)
func Overlay(tok *theme.Tokens) s.Color {
	return theme.WithAlpha8(tok.Focus.Ring, 64)
}`
	f := appearanceFixture(t, src)
	hits := scanStaticColorMixes(f, nil, file)
	if len(hits) != 1 || hits[0].key.kind != "WithAlpha8(static)" {
		t.Fatalf("unexpected static mix hits: %v", hits)
	}
	key := hits[0].key

	// Registered WithAlpha8 inside themerecipe is permitted.
	if problems := sharedTokenProblemsWith(map[string]productionFile{file: f}, nil, []readKey{key}); len(problems) != 0 {
		t.Errorf("registered recipe WithAlpha8 rejected: %v", problems)
	}

	// Unregistered WithAlpha8 inside themerecipe is rejected.
	if problems := sharedTokenProblemsWith(map[string]productionFile{file: f}, nil, nil); len(problems) == 0 {
		t.Error("unregistered recipe WithAlpha8 was accepted")
	}

	// Changed constant or duplicate call cannot reuse a single registered key.
	changed := appearanceFixture(t, strings.Replace(src, "64", "65", 1))
	if problems := sharedTokenProblemsWith(map[string]productionFile{file: changed}, nil, []readKey{key}); len(problems) == 0 {
		t.Error("modified recipe WithAlpha8 constant was accepted")
	}
	dupSrc := `import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)
func Overlay(tok *theme.Tokens) (s.Color, s.Color) {
	return theme.WithAlpha8(tok.Focus.Ring, 64), theme.WithAlpha8(tok.Focus.Ring, 64)
}`
	dupF := appearanceFixture(t, dupSrc)
	dupHits := scanStaticColorMixes(dupF, nil, file)
	if len(dupHits) != 2 {
		t.Fatalf("unexpected duplicate hits: %v", dupHits)
	}
	if problems := sharedTokenProblemsWith(map[string]productionFile{file: dupF}, nil, []readKey{dupHits[0].key}); len(problems) == 0 {
		t.Error("duplicate recipe WithAlpha8 reused one permission")
	}

	// Untyped/inactive recipe file and non-recipe shared packages are never exempted.
	untyped := newProductionFile(f.file, nil)
	if problems := sharedTokenProblemsWith(map[string]productionFile{file: untyped}, nil, []readKey{key}); len(problems) == 0 {
		t.Error("untyped recipe file WithAlpha8 was accepted")
	}
	otherFile := "internal/uishared/other/alpha.go"
	otherHits := scanStaticColorMixes(f, nil, otherFile)
	if len(otherHits) != 1 {
		t.Fatalf("unexpected non-recipe hits: %v", otherHits)
	}
	if problems := sharedTokenProblemsWith(map[string]productionFile{otherFile: f}, nil, []readKey{otherHits[0].key}); len(problems) == 0 {
		t.Error("non-recipe shared package WithAlpha8 was accepted")
	}

	// Any color literal inside themerecipe remains strictly forbidden even when
	// WithAlpha8 is registered in the same function or wraps the literal.
	for _, tc := range []struct {
		name, body string
	}{
		{"rgb", `return theme.WithAlpha8(tok.Focus.Ring, 64), s.RGB(1, 2, 3)`},
		{"hex", `return theme.WithAlpha8(tok.Focus.Ring, 64), s.Hex("#112233")`},
		{"rgba", `return theme.WithAlpha8(tok.Focus.Ring, 64), s.RGBA(1, 2, 3, .5)`},
		{"p3", `return theme.WithAlpha8(tok.Focus.Ring, 64), s.P3(1, 0, 0)`},
		{"struct", `return theme.WithAlpha8(tok.Focus.Ring, 64), s.Color{R: 1, G: 2, B: 3, A: 255}`},
		{"wrapped", `return theme.WithAlpha8(s.RGB(1, 2, 3), 64), tok.Text.Primary`},
	} {
		litSrc := `import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)
func Overlay(tok *theme.Tokens) (s.Color, s.Color) {
	` + tc.body + `
}`
		litF := appearanceFixture(t, litSrc)
		litHits := scanStaticColorMixes(litF, nil, file)
		if len(litHits) != 1 {
			t.Fatalf("unexpected literal fixture hits for %s: %v", tc.name, litHits)
		}
		if problems := sharedTokenProblemsWith(map[string]productionFile{file: litF}, nil, []readKey{litHits[0].key}); len(problems) == 0 {
			t.Errorf("recipe color literal %s was accepted", tc.name)
		}
	}
}

// propagateAppearanceAliases follows references in either declaration order,
// including bindings with more than one possible source.
func propagateAppearanceAliases(f productionFile, seen map[any]bool) {
	if len(seen) == 0 {
		return
	}
	derived := map[any][]any{}
	gatePairs(f.file, func(lhs, rhs ast.Expr) {
		dst := gateBinding(f, lhs)
		src := gateBinding(f, appearanceStringSource(rhs))
		if src != nil && dst != nil {
			derived[src] = append(derived[src], dst)
		}
	})
	var queue []any
	for key := range seen {
		queue = append(queue, key)
	}
	for len(queue) != 0 {
		key := queue[0]
		queue = queue[1:]
		for _, dst := range derived[key] {
			if !seen[dst] {
				seen[dst] = true
				queue = append(queue, dst)
			}
		}
	}
}

func appearanceAliases(f productionFile, direct func(ast.Expr) bool) func(ast.Expr) bool {
	seen := map[any]bool{}
	gatePairs(f.file, func(lhs, rhs ast.Expr) {
		if dst := gateBinding(f, lhs); dst != nil && direct(rhs) {
			seen[dst] = true
		}
	})
	propagateAppearanceAliases(f, seen)
	return func(e ast.Expr) bool { return seen[gateBinding(f, e)] || direct(e) }
}

func colorConstructor(name string) bool {
	switch name {
	case "Hex", "ParseHex", "RGB", "RGBA", "P3", "Oklch":
		return true
	}
	return false
}

func colorOperand(f productionFile, e ast.Expr) bool {
	if f.info == nil {
		return syntaxColor(e, f.importNames(), 0)
	}
	t := f.info.TypeOf(e)
	if t == nil {
		return false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	return namedType(t, tokenStylePath, "Color")
}

// tokenCounter resolves file-wide bindings once, including assignments outside the declaration being counted.
func tokenCounter(f productionFile) func(ast.Node) tokenDebt {
	return tokenCounterWith(f, nil)
}

func tokenCounterWith(f productionFile, approvedAlpha map[ast.Node]bool) func(ast.Node) tokenDebt {
	byteVars := collectConstOnlyVars(f, alphaByteConstant, false)
	constVars := collectConstOnlyVars(f, func(v constant.Value) bool { return v != nil }, true)
	byteRefs := alphaByteReferences(f)
	propagateAppearanceAliases(f, byteRefs)
	opacity := appearanceAliases(f, func(e ast.Expr) bool {
		if sel := gateSelector(e, "Alpha"); sel != nil {
			return colorOperand(f, sel.X)
		}
		return gateMember(f, e, milaThemeImportPath) == "ScaleAlpha"
	})
	channel := func(e ast.Expr) bool {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		return ok && isRGBChannel(sel.Sel.Name) && colorOperand(f, sel.X)
	}
	return func(root ast.Node) tokenDebt {
		var total tokenDebt
		for e := range referenceExpressions(root) {
			if colorConstructor(gateMember(f, e, tokenStylePath)) {
				total.colorLit++
			}
		}
		for n := range ast.Preorder(root) {
			switch node := n.(type) {
			case *ast.IncDecStmt:
				if channel(node.X) {
					total.colorLit++
				}
			case *ast.AssignStmt:
				for i, lhs := range node.Lhs {
					if i < len(node.Rhs) && channel(lhs) && staticTokenNumber(f, node.Rhs[i], constVars) {
						total.colorLit++
					}
				}
			case *ast.CompositeLit:
				if len(node.Elts) > 0 && colorOperand(f, node) {
					total.colorLit++
				}
			case *ast.CallExpr:
				if approvedAlpha[node] {
					continue
				}
				if withStaticAlphaByte(f, node, byteRefs, byteVars) {
					total.staticAlpha++
				} else if (len(node.Args) == 1 || len(node.Args) == 2) && opacity(node.Fun) &&
					staticTokenNumber(f, node.Args[len(node.Args)-1], constVars) {
					total.staticAlpha++
				}
			}
		}
		return total
	}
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
	switch syntaxImportMember(expr, imports, tokenStylePath) {
	case "Color", "Transparent":
		return true
	}
	switch node := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		switch typ := syntaxDeclType(syntaxReceiverType(node.X, 0)).(type) {
		case *ast.ArrayType:
			return syntaxColor(typ.Elt, imports, depth+1)
		case *ast.MapType:
			return syntaxColor(typ.Value, imports, depth+1)
		}
	case *ast.StarExpr:
		return syntaxColor(node.X, imports, depth+1)
	case *ast.UnaryExpr:
		return node.Op == token.AND && syntaxColor(node.X, imports, depth+1)
	case *ast.SelectorExpr:
		if syntaxImportMember(node.X, imports, tokenStylePath) == "Palette" {
			return true
		}
		if field := syntaxStructField(node); field != nil {
			return syntaxColor(field.Type, imports, depth+1)
		}
	case *ast.CompositeLit:
		return syntaxColor(node.Type, imports, depth+1)
	case *ast.CallExpr:
		member := syntaxImportMember(node.Fun, imports, tokenStylePath)
		if colorConstructor(member) || member == "LightDark" {
			return true
		}
		if sel, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "Mix", "MixOklab", "Over", "Alpha", "SRGB":
				return syntaxColor(sel.X, imports, depth+1)
			}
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
		}
		return syntaxColor(syntaxBindingValue(node), imports, depth+1)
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

func staticTokenNumber(f productionFile, expr ast.Expr, constVars map[any]bool) bool {
	if gateValue(f, expr) != nil || constVars[gateBinding(f, expr)] {
		return true
	}
	if f.info == nil && syntaxStaticNumber(expr) {
		return true
	}
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 1 {
		if f.info != nil && f.info.Types[call.Fun].IsType() {
			return staticTokenNumber(f, call.Args[0], constVars)
		}
		if f.info == nil {
			if id, ok := syntaxDeclType(call.Fun).(*ast.Ident); ok && id.Obj == nil {
				if _, ok := types.Universe.Lookup(id.Name).(*types.TypeName); ok {
					return staticTokenNumber(f, call.Args[0], constVars)
				}
			}
		}
	}
	return false
}

func purePalette(f productionFile) bool {
	if f.file == nil || f.info == nil {
		return false
	}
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
		case *ast.CompositeLit:
			// The unexported set flag is missing from keyed color literals.
			if len(v.Elts) > 0 && colorOperand(f, v) {
				return false
			}
		case *ast.ImportSpec:
			if v.Name != nil && v.Name.Name == "_" {
				return false
			}
		case *ast.CallExpr:
			obj := calledObject(v.Fun, f.info)
			if obj == nil || !colorConstructor(obj.Name()) || !packageFunction(obj, tokenStylePath, obj.Name()) {
				return false
			}
			for _, arg := range v.Args {
				if f.info.Types[arg].Value == nil {
					return false
				}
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
