package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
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
// a new custom entry, document its intent in docs/architecture/custom-patterns.md
// alongside updating this table.
var customPatternBudgets = map[string]customPatternBudget{
	"annotation":         {directShadow: 0, numericFontSize: 5, rawMillis: 0},
	"badge":              {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"button":             {directShadow: 0, numericFontSize: 0, rawMillis: 22},
	"calendar":           {directShadow: 1, numericFontSize: 2, rawMillis: 3},
	"card":               {directShadow: 0, numericFontSize: 13, rawMillis: 10},
	"chart":              {directShadow: 0, numericFontSize: 9, rawMillis: 5},
	"checkboxcard":       {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"checklist":          {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"colorpicker":        {directShadow: 1, numericFontSize: 6, rawMillis: 6},
	"composer":           {directShadow: 8, numericFontSize: 69, rawMillis: 11},
	"diffviewer":         {directShadow: 0, numericFontSize: 2, rawMillis: 0},
	"dropzone":           {directShadow: 0, numericFontSize: 0, rawMillis: 8},
	"expandabletext":     {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"filetree":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"filter":             {directShadow: 0, numericFontSize: 4, rawMillis: 0},
	"floatingpanel":      {directShadow: 0, numericFontSize: 1, rawMillis: 2},
	"heatmap":            {directShadow: 0, numericFontSize: 0, rawMillis: 5},
	"hovercard":          {directShadow: 0, numericFontSize: 1, rawMillis: 3},
	"iconpicker":         {directShadow: 1, numericFontSize: 2, rawMillis: 0},
	"icons":              {directShadow: 0, numericFontSize: 0, rawMillis: 30},
	"imageviewer":        {directShadow: 0, numericFontSize: 0, rawMillis: 8},
	"inlineedit":         {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"markdown":           {directShadow: 0, numericFontSize: 1, rawMillis: 1},
	"messagenav":         {directShadow: 0, numericFontSize: 11, rawMillis: 11},
	"meter":              {directShadow: 0, numericFontSize: 13, rawMillis: 10},
	"notification":       {directShadow: 0, numericFontSize: 0, rawMillis: 7},
	"notificationcenter": {directShadow: 0, numericFontSize: 5, rawMillis: 2},
	"pagetransition":     {directShadow: 0, numericFontSize: 0, rawMillis: 6},
	"progressring":       {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"quotapool":          {directShadow: 0, numericFontSize: 1, rawMillis: 4},
	"radiocard":          {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"recorder":           {directShadow: 0, numericFontSize: 0, rawMillis: 12},
	"reorderlist":        {directShadow: 1, numericFontSize: 2, rawMillis: 10},
	"searchresults":      {directShadow: 0, numericFontSize: 4, rawMillis: 1},
	"segmented":          {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"selectionbar":       {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"settings":           {directShadow: 0, numericFontSize: 10, rawMillis: 1},
	"shortcut":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"sidebar":            {directShadow: 0, numericFontSize: 2, rawMillis: 2},
	"skeleton":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"slider":             {directShadow: 1, numericFontSize: 2, rawMillis: 17},
	"speechbubble":       {directShadow: 1, numericFontSize: 1, rawMillis: 2},
	"spoiler":            {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"status":             {directShadow: 0, numericFontSize: 0, rawMillis: 2},
	"surface":            {directShadow: 0, numericFontSize: 2, rawMillis: 1},
	"table":              {directShadow: 0, numericFontSize: 0, rawMillis: 5},
	"tabs":               {directShadow: 0, numericFontSize: 0, rawMillis: 4},
	"tag":                {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"taginput":           {directShadow: 1, numericFontSize: 0, rawMillis: 0},
	"taskcard":           {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"taskmonitor":        {directShadow: 0, numericFontSize: 4, rawMillis: 1},
	"terrain":            {directShadow: 0, numericFontSize: 1, rawMillis: 6},
	"timer":              {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"toggle":             {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"toolbar":            {directShadow: 0, numericFontSize: 0, rawMillis: 1},
	"working":            {directShadow: 0, numericFontSize: 3, rawMillis: 19},
}

// TestCustomPatternRatchet enforces downward-only ceilings on direct shadow
// calls, numeric FontSize literals, and raw time.Millisecond literals across
// ui/* packages so bespoke styling and timing cannot drift silently.
func TestCustomPatternRatchet(t *testing.T) {
	root := repoRoot(t)
	actual := scanUICustomPatterns(t, root)
	if errs := checkCustomPatternBudgets(actual, customPatternBudgets); len(errs) > 0 {
		for _, msg := range errs {
			t.Error(msg)
		}
	}
}

func scanUICustomPatterns(t *testing.T, root string) map[string]customPatternBudget {
	t.Helper()
	uiRoot := filepath.Join(root, "ui")
	fset := token.NewFileSet()
	counts := map[string]customPatternBudget{}
	err := filepath.WalkDir(uiRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(uiRoot, path)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(rel))
		if pkg == "theme" || pkg == "motion" || pkg == "icons/brands" {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		got := scanFileCustomPatterns(file)
		if got != (customPatternBudget{}) {
			cur := counts[pkg]
			cur.directShadow += got.directShadow
			cur.numericFontSize += got.numericFontSize
			cur.rawMillis += got.rawMillis
			counts[pkg] = cur
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan ui custom patterns: %v", err)
	}
	return counts
}

func scanFileCustomPatterns(file *ast.File) customPatternBudget {
	var b customPatternBudget
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				switch sel.Sel.Name {
				case "Shadow", "InsetShadow":
					b.directShadow++
				case "FontSize":
					if len(x.Args) == 1 && isNumericFontSizeLit(x.Args[0]) {
						b.numericFontSize++
					}
				}
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "time" && x.Sel.Name == "Millisecond" {
				b.rawMillis++
			}
		}
		return true
	})
	return b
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
				"ui/%s: %s = %d exceeds custom-pattern ceiling %d; %s (or document in docs/architecture/custom-patterns.md and update customPatternBudgets)",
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
		checkMetric(pkg, "numericFontSize", got.numericFontSize, limit.numericFontSize, "consume theme.Font* or theme.Type* tokens")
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
		FontSize(theme.FontLabel).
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
	got := scanFileCustomPatterns(file)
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
