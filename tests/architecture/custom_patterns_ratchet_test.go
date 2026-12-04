package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"
	"testing"
)

type customPatternBudget struct {
	directShadow    int
	numericFontSize int
	rawMillis       int
}

// customPatternBudgets records the per-package ceiling for AST-tracked custom
// styling and timing signals across ui/* outside ui/theme, ui/motion, and
// ui/icons/brands:
//   - directShadow:    direct .Shadow(...) or .InsetShadow(...) calls.
//   - numericFontSize: .FontSize(<numeric literal>) calls (including multiline
//     fluent chains and float32/float64 literal casts).
//   - rawMillis:       time.Millisecond selector references.
//
// Packages absent from this map—including every new package—have an implicit
// ceiling of {0, 0, 0}. Both regressions (got > limit) AND stale ceilings
// (got < limit or removed package) fail TestCustomPatternRatchet so paid-down
// custom patterns cannot be silently re-spent. When a component genuinely needs
// a new custom entry, explain its intent beside the implementation
// alongside updating this table.
var customPatternBudgets = map[string]customPatternBudget{
	"badge":              {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"button":             {directShadow: 0, numericFontSize: 0, rawMillis: 24},
	"calendar":           {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"card":               {directShadow: 0, numericFontSize: 0, rawMillis: 7},
	"chart":              {directShadow: 0, numericFontSize: 1, rawMillis: 4}, // numericFontSize: pie.go donut-center KPI figure bounded by ring hole geometry
	"checkboxcard":       {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"checklist":          {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"colorpicker":        {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"composer":           {directShadow: 1, numericFontSize: 1, rawMillis: 10}, // directShadow: appearance.go inset ring stroke; numericFontSize: execution_providers.go 16x16 emblem corner badge
	"dropzone":           {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"expandabletext":     {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"filetree":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"floatingpanel":      {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"heatmap":            {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"icons":              {directShadow: 0, numericFontSize: 0, rawMillis: 31},
	"imageviewer":        {directShadow: 0, numericFontSize: 0, rawMillis: 5},
	"inlineedit":         {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"markdown":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"messagenav":         {directShadow: 0, numericFontSize: 0, rawMillis: 11},
	"meter":              {directShadow: 0, numericFontSize: 0, rawMillis: 12},
	"notification":       {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"notificationcenter": {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"pagetransition":     {directShadow: 0, numericFontSize: 0, rawMillis: 5},
	"progressring":       {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"quotapool":          {directShadow: 0, numericFontSize: 0, rawMillis: 6},
	"recorder":           {directShadow: 0, numericFontSize: 0, rawMillis: 9},
	"reorderlist":        {directShadow: 1, numericFontSize: 0, rawMillis: 10}, // directShadow: pose.go 1px dark-mode top hairline divider
	"searchresults":      {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"selectionbar":       {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"shortcut":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"sidebar":            {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"skeleton":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"slider":             {directShadow: 0, numericFontSize: 0, rawMillis: 17},
	"speechbubble":       {directShadow: 0, numericFontSize: 1, rawMillis: 1}, // numericFontSize: attachment.go format label inside fixed 40x40 thumbnail tile
	"spoiler":            {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"status":             {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"surface":            {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"table":              {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"tabs":               {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"tag":                {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"taskcard":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"terrain":            {directShadow: 0, numericFontSize: 1, rawMillis: 5}, // numericFontSize: terrain.go hero KPI figure
	"toggle":             {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"toolbar":            {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"working":            {directShadow: 0, numericFontSize: 0, rawMillis: 19},
}

// TestCustomPatternRatchet enforces downward-only ceilings on direct shadow
// calls, numeric FontSize literals, and raw time.Millisecond literals across
// ui/* packages so bespoke styling and timing cannot drift silently.
func TestCustomPatternRatchet(t *testing.T) {
	actual := scanUICustomPatterns(t)
	if errs := checkCustomPatternBudgets(actual, customPatternBudgets); len(errs) > 0 {
		for _, msg := range errs {
			t.Error(msg)
		}
	}
}

func scanUICustomPatterns(t *testing.T) map[string]customPatternBudget {
	t.Helper()
	counts := map[string]customPatternBudget{}
	files := libraryFiles(t)
	for filename, f := range files {
		if rel, ok := strings.CutPrefix(filename, "ui/"); ok {
			pkg := path.Dir(rel)
			if pkg == "theme" || pkg == "motion" || pkg == "icons/brands" {
				continue
			}
			got := scanFileCustomPatterns(f.file, f.info)
			sum := counts[pkg]
			sum.directShadow += got.directShadow
			sum.numericFontSize += got.numericFontSize
			sum.rawMillis += got.rawMillis
			counts[pkg] = sum

		}
	}
	allowed := map[string]customPatternBudget{
		"internal/uishared/overlay/timing.go HoverOpenDelay":              {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSlowOpenDelay":          {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSlowWarmDelay":          {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverWarmWindow":             {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverWarmEnterDuration":      {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSwapDuration":           {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverPanelCloseDelay":        {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverPreviewCloseDelay":      {rawMillis: 1},
		"internal/uishared/overlay/timing.go ExitDuration":                {rawMillis: 1},
		"internal/uishared/overlay/timing.go ActionRevealDuration":        {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoldConfirmDuration":         {rawMillis: 1},
		"internal/uishared/overlay/timing.go NumericPillTransition":       {rawMillis: 1},
		"internal/uishared/overlay/timing.go (*HoverDwell).ConfirmAnchor": {rawMillis: 1},
		"internal/uishared/hold/hold.go DefaultRetractBase":               {rawMillis: 1},
		"internal/uishared/hold/hold.go DefaultRetractExtra":              {rawMillis: 1},
		"internal/uishared/spinnerpaint/arc.go ArcPeriod":                 {rawMillis: 1},
		"internal/uishared/spinnerpaint/arc.go ArcReducedStep":            {rawMillis: 1},
	}
	for _, msg := range sharedCustomPatternProblems(files, allowed) {
		t.Error(msg)
	}
	return counts
}

func sharedCustomPatternProblems(files map[string]productionFile, allowed map[string]customPatternBudget) []string {
	actual := map[string]customPatternBudget{}
	for filename, f := range files {
		if !strings.HasPrefix(filename, "internal/uishared/") {
			continue
		}
		declarationNodes(f.file, func(name string, decl ast.Decl) {
			key := filename + " " + name
			sum := actual[key]
			got := scanFileCustomPatterns(decl, f.info)
			sum.directShadow += got.directShadow
			sum.numericFontSize += got.numericFontSize
			sum.rawMillis += got.rawMillis
			actual[key] = sum
		})
	}
	return symbolDifferences(actual, allowed)
}
func scanFileCustomPatterns(file ast.Node, info *types.Info) customPatternBudget {
	var b customPatternBudget
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				switch sel.Sel.Name {
				case "Shadow", "InsetShadow":
					b.directShadow++
				case "FontSize":
					if len(x.Args) == 1 && (isNumericFontSizeLit(x.Args[0]) || namedFontConstant(info, sel, x.Args[0])) {
						b.numericFontSize++
					}
				}
			}
		case *ast.Ident:
			if info != nil {
				if obj, ok := info.Uses[x].(*types.Const); ok && obj.Pkg() != nil && obj.Pkg().Path() == "time" && obj.Name() == "Millisecond" {
					b.rawMillis++
				}
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); info == nil && ok && id.Name == "time" && x.Sel.Name == "Millisecond" {
				b.rawMillis++
			}
		}
		return true
	})
	return b
}

func namedFontConstant(info *types.Info, sel *ast.SelectorExpr, arg ast.Expr) bool {
	if info == nil || !methodOn(info, sel, mygoUIImportPath, "Element") {
		return false
	}
	obj, ok := calledObject(arg, info).(*types.Const)
	return ok && obj.Pkg() != nil && obj.Pkg().Path() != milaThemeImportPath
}

func isNumericFontSizeLit(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Kind == token.INT || e.Kind == token.FLOAT
	case *ast.UnaryExpr:
		return isNumericFontSizeLit(e.X)
	case *ast.ParenExpr:
		return isNumericFontSizeLit(e.X)
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && (id.Name == "float32" || id.Name == "float64") && len(e.Args) == 1 {
			return isNumericFontSizeLit(e.Args[0])
		}
	}
	return false
}

func checkCustomPatternBudgets(actual, budgets map[string]customPatternBudget) []string {
	var errs []string
	checkMetric := func(pkg, name string, got, limit int, hint string) {
		if got > limit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: %s = %d exceeds custom-pattern ceiling %d; %s (or explain the local design and update customPatternBudgets)",
				pkg, name, got, limit, hint))
		} else if got < limit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: %s dropped to %d (ceiling %d); lower customPatternBudgets[%q].%s to %d so reclaimed budget cannot be re-spent",
				pkg, name, got, limit, pkg, name, got))
		}
	}

	pkgs := make([]string, 0, len(actual))
	for pkg := range actual {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		got := actual[pkg]
		limit := budgets[pkg]
		checkMetric(pkg, "directShadow", got.directShadow, limit.directShadow, "consume tok.Shadow.*.Apply or theme recipes")
		checkMetric(pkg, "numericFontSize", got.numericFontSize, limit.numericFontSize, "consume scoped typography tokens")
		checkMetric(pkg, "rawMillis", got.rawMillis, limit.rawMillis, "consume theme.Duration* or internal/uishared/overlay timing constants")
	}

	budgetKeys := make([]string, 0, len(budgets))
	for pkg := range budgets {
		budgetKeys = append(budgetKeys, pkg)
	}
	sort.Strings(budgetKeys)
	for _, pkg := range budgetKeys {
		limit := budgets[pkg]
		if limit == (customPatternBudget{}) {
			errs = append(errs, fmt.Sprintf("ui/%s: customPatternBudgets entry is all zero; remove it", pkg))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("ui/%s: stale customPatternBudgets entry (package removed or reached zero); remove it", pkg))
		}
	}
	return errs
}

// TestCustomPatternScannerDetectsMultilineAndAllowsTokens verifies AST matching
// across multiline fluent chains, literal casts, and standard token usage.
func TestCustomPatternScannerDetectsMultilineAndAllowsTokens(t *testing.T) {
	const src = `package sample

import "time"

func render(el any, tok any) {
	_ = el.
		FontSize(11.5).
		FontSize(float32(10)).
		FontSize(theme.TokensFor(nil).Typography.Label).
		Shadow(0, 2, 4, 0, col).
		InsetShadow(0, 0, 0, 1, col)
	tok.Shadow.Card.Apply(el)
	_ = 120 * time.Millisecond
	_ = theme.DurationFast
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	got := scanFileCustomPatterns(file, nil)
	want := customPatternBudget{directShadow: 2, numericFontSize: 2, rawMillis: 1}
	if got != want {
		t.Fatalf("scanFileCustomPatterns = %+v, want %+v", got, want)
	}

	if errs := checkCustomPatternBudgets(
		map[string]customPatternBudget{"newpkg": {rawMillis: 1}},
		map[string]customPatternBudget{"stale": {directShadow: 1}},
	); len(errs) != 2 {
		t.Fatalf("expected regression + stale errors, got %d: %v", len(errs), errs)
	}
}

func TestTypedCustomPatternFixtures(t *testing.T) {
	for _, imp := range []string{`clock "time"`, `. "time"`} {
		ref := "Millisecond"
		if imp[0] != '.' {
			ref = "clock." + ref
		}
		f := appearanceFixture(t, `import (`+imp+`; sdk "github.com/egoist/mygo/ui")
 type other struct{};func(other) FontSize(float32){}
 func check(e sdk.Element,v float32){const size=12;e.FontSize(size);e.FontSize(v);other{}.FontSize(size);_=`+ref+`}`)
		got := scanFileCustomPatterns(f.file, f.info)
		if got != (customPatternBudget{rawMillis: 1, numericFontSize: 1}) {
			t.Fatal(got)
		}
	}
}
