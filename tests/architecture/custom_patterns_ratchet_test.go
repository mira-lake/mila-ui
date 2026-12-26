package architecture_test

import (
	"fmt"
	"go/ast"
	"go/constant"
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

// customPatternBudgets records the per-package ceilings for bespoke shadows
// and numeric font sizes. Raw timing references have a declaration budget.
var customPatternBudgets = map[string]customPatternBudget{
	"chart":          {directShadow: 0, numericFontSize: 1}, // numericFontSize: pie.go donut-center KPI figure bounded by ring hole geometry
	"x/modelpicker":  {directShadow: 0, numericFontSize: 1}, // numericFontSize: execution_providers.go 16x16 emblem corner badge
	"reorderlist":    {directShadow: 1, numericFontSize: 0}, // directShadow: row.go 1px dark-mode top hairline divider
	"x/speechbubble": {directShadow: 0, numericFontSize: 1}, // numericFontSize: attachment.go format label inside fixed 40x40 thumbnail tile
	"terrain":        {directShadow: 0, numericFontSize: 1}, // numericFontSize: summary.go hero KPI figure
}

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
		if ns, rel, ok := trimPublicRelPath(filename); ok {
			pkg := path.Dir(rel)
			if ns == "ui" && (pkg == "theme" || pkg == "motion" || pkg == "icons/brands") {
				continue
			}
			key := pkg
			if ns != "ui" {
				key = ns + "/" + pkg
			}
			got := scanFileCustomPatterns(f, f.file)
			sum := counts[key]
			sum.directShadow += got.directShadow
			sum.numericFontSize += got.numericFontSize
			counts[key] = sum
		}
	}
	allowed := map[string]customPatternBudget{
		"internal/uishared/buttonface/content.go Icon":                      {rawMillis: 1},
		"internal/uishared/buttonface/progress.go AttachProgress":           {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverOpenDelay":                {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSlowOpenDelay":            {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSlowWarmDelay":            {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverWarmWindow":               {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverWarmEnterDuration":        {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverSwapDuration":             {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverPanelCloseDelay":          {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoverPreviewCloseDelay":        {rawMillis: 1},
		"internal/uishared/overlay/timing.go ExitDuration":                  {rawMillis: 1},
		"internal/uishared/overlay/timing.go ActionRevealDuration":          {rawMillis: 1},
		"internal/uishared/overlay/timing.go HoldConfirmDuration":           {rawMillis: 1},
		"internal/uishared/overlay/timing.go NumericPillTransition":         {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go DropGlowHold":           {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go AutoScrollMaxDelta":     {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go TimerTickPad":           {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go neighborSpringDuration": {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go settleSpringDuration":   {rawMillis: 1},
		"internal/uishared/dragmotion/dragmotion.go declineSpringDuration":  {rawMillis: 1},
		"internal/uishared/metertrack/view.go Mount":                        {rawMillis: 1},
		"internal/uishared/metertrack/view.go usageHoverDuration":           {rawMillis: 1},
		"internal/uishared/hold/hold.go DefaultRetractBase":                 {rawMillis: 1},
		"internal/uishared/hold/hold.go DefaultRetractExtra":                {rawMillis: 1},
		"internal/uishared/paintutil/reveal.go RevealSweepDuration":         {rawMillis: 1},
		"internal/uishared/paintutil/sheen.go IconSheenSweepDuration":       {rawMillis: 1},
		"internal/uishared/spinnerpaint/arc.go ArcPeriod":                   {rawMillis: 1},
		"internal/uishared/spinnerpaint/arc.go ArcReducedStep":              {rawMillis: 1},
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
			got := scanFileCustomPatterns(f, decl)
			sum.directShadow += got.directShadow
			sum.numericFontSize += got.numericFontSize
			sum.rawMillis += rawMillisReferences(f, decl)
			actual[key] = sum
		})
	}
	return symbolDifferences(actual, allowed)
}

const customStylePath = "github.com/egoist/mygo/style"

func scanFileCustomPatterns(f productionFile, root ast.Node) customPatternBudget {
	var b customPatternBudget
	for n := range ast.Preorder(root) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			continue
		}
		fn := ast.Unparen(call.Fun)
		if sel, ok := fn.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Shadow" || sel.Sel.Name == "InsetShadow") && sdkMethod(f, sel, "Painter") {
			b.directShadow++
			continue
		}
		switch customStyleFunction(f, fn) {
		case "Shadow":
			for _, arg := range call.Args {
				if styleValueMatches(arg, func(v ast.Expr) bool { return !standardShadow(f, v) }) {
					b.directShadow++
					break
				}
			}
		case "FontSize":
			if styleValueMatches(call.Args[0], func(v ast.Expr) bool { return numericFontSize(f, v) }) {
				b.numericFontSize++
			}
		}
	}
	return b
}

// Follow explicit instantiations and local function values in inactive files too.
func customStyleFunction(f productionFile, expr ast.Expr) string {
	for range 16 {
		switch x := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = x.X
			continue
		case *ast.Ident:
			if value := syntaxBindingValue(x); value != nil {
				expr = value
				continue
			}
		}
		return gateMember(f, expr, customStylePath)
	}
	return ""
}

// A reactive attribute may return a different value on each branch. Inspect
// only its own returns, not values produced by helpers nested inside it.
func styleValueMatches(arg ast.Expr, match func(ast.Expr) bool) bool {
	fn, ok := ast.Unparen(arg).(*ast.FuncLit)
	if !ok {
		return match(arg)
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(x.Results) == 1 && match(x.Results[0]) {
				found = true
			}
		}
		return !found
	})
	return found
}

// Empty layers clear elevation. Theme layers may also be supplied in a
// reactive list, optionally alongside a custom inset or drop shadow.
func standardShadow(f productionFile, expr ast.Expr) bool {
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return x.Name == "nil" && x.Obj == nil
	case *ast.CompositeLit:
		if len(x.Elts) == 0 {
			return true
		}
		if _, slice := x.Type.(*ast.ArrayType); slice {
			for _, item := range x.Elts {
				if !standardShadow(f, item) {
					return false
				}
			}
			return true
		}
	case *ast.CallExpr:
		sel := gateSelector(x.Fun, "BoxShadow")
		if sel == nil {
			return false
		}
		if _, literal := ast.Unparen(sel.X).(*ast.CompositeLit); literal {
			return false
		}
		if f.info != nil {
			return methodOn(f.info, sel, milaThemeImportPath, "ShadowSpec")
		}
		themeType := func(expr ast.Expr) string {
			typ := syntaxDeclType(syntaxReceiverType(expr, 0))
			if ptr, ok := typ.(*ast.StarExpr); ok {
				typ = syntaxDeclType(ptr.X)
			}
			return syntaxImportMember(typ, f.importNames(), milaThemeImportPath)
		}
		if themeType(sel.X) == "ShadowSpec" {
			return true
		}
		layer, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		if themeType(layer.X) == "ShadowTokens" {
			return true
		}
		shadow := gateSelector(layer.X, "Shadow")
		return shadow != nil && themeType(shadow.X) == "Tokens"
	}
	return false
}

func numericFontSize(f productionFile, arg ast.Expr) bool {
	if gateMember(f, arg, milaThemeImportPath) != "" {
		return false
	}
	var value constant.Value
	if f.info != nil {
		value = f.info.Types[arg].Value
	} else {
		value = syntaxGateConstant(arg, f.importNames(), -1, 0)
	}
	return value != nil && (value.Kind() == constant.Int || value.Kind() == constant.Float)
}

func checkCustomPatternBudgets(actual, budgets map[string]customPatternBudget) []string {
	var errs []string
	checkMetric := func(pkg, name string, got, limit int, hint string) {
		label := formatPublicPkgKey(pkg)
		if got > limit {
			errs = append(errs, fmt.Sprintf(
				"%s: %s = %d exceeds custom-pattern ceiling %d; %s",
				label, name, got, limit, hint))
		} else if got < limit {
			errs = append(errs, fmt.Sprintf(
				"%s: %s dropped to %d (ceiling %d); lower customPatternBudgets[%q].%s to %d so reclaimed budget cannot be re-spent",
				label, name, got, limit, pkg, name, got))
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
		checkMetric(pkg, "directShadow", got.directShadow, limit.directShadow, "consume theme shadow attributes or paint recipes")
		checkMetric(pkg, "numericFontSize", got.numericFontSize, limit.numericFontSize, "consume scoped typography tokens")
	}

	budgetKeys := make([]string, 0, len(budgets))
	for pkg := range budgets {
		budgetKeys = append(budgetKeys, pkg)
	}
	sort.Strings(budgetKeys)
	for _, pkg := range budgetKeys {
		limit := budgets[pkg]
		label := formatPublicPkgKey(pkg)
		if limit == (customPatternBudget{}) {
			errs = append(errs, fmt.Sprintf("%s: customPatternBudgets entry is all zero; remove it", label))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("%s: stale customPatternBudgets entry (package removed or reached zero); remove it", label))
		}
	}
	return errs
}

func TestCustomPatternScannerDetectsMultilineAndAllowsTokens(t *testing.T) {
	fixtureTracks(t, `import (
		"time"
		s "github.com/egoist/mygo/style"
		"github.com/egoist/mygo/ui"
		"github.com/mira-lake/mila-ui/ui/theme"
	)
	func render(el ui.Element, tok *theme.Tokens, active bool) {
		el.Style(
			s.FontSize(11.5),
			s.FontSize(float32(10)),
			s.FontSize(tok.Typography.Label),
			s.Shadow(s.BoxShadow{Blur: 4}),
			s.Shadow(tok.Shadow.Card.BoxShadow(), s.BoxShadow{Inset: true, Spread: 1}),
			s.Shadow(s.BoxShadow{}),
			s.Shadow(func() []s.BoxShadow {
				if !active { return nil }
				return []s.BoxShadow{tok.Shadow.Card.BoxShadow()}
			}),
			tok.Shadow.Card.Attr(),
		)
		_ = 120 * time.Millisecond
		_ = theme.DurationFast
	}`, func(t *testing.T, f productionFile) {
		got := scanFileCustomPatterns(f, f.file)
		got.rawMillis = rawMillisReferences(f, f.file)
		want := customPatternBudget{directShadow: 2, numericFontSize: 2, rawMillis: 1}
		if got != want {
			t.Errorf("scanFileCustomPatterns = %+v, want %+v", got, want)
		}
	})

	if errs := checkCustomPatternBudgets(
		map[string]customPatternBudget{"newpkg": {directShadow: 1}, "shrunk": {}},
		map[string]customPatternBudget{"stale": {directShadow: 1}, "shrunk": {numericFontSize: 1}},
	); len(errs) != 3 {
		t.Fatalf("expected regression, stale and reduced ceiling errors, got %v", errs)
	}
}

func TestTypedCustomPatternFixtures(t *testing.T) {
	for _, imp := range []string{`clock "time"`, `. "time"`} {
		ref := "Millisecond"
		if imp[0] != '.' {
			ref = "clock." + ref
		}
		fixtureTracks(t, `import (`+imp+`
			. "github.com/egoist/mygo/style"
			sdk "github.com/egoist/mygo/ui"
		)
		type other struct{}
		func(other) FontSize(float32){}
		func(other) Shadow(){}
		func check(p *sdk.Painter, v float32) {
			const size = 12
			set := FontSize[float32]
			set(size)
			FontSize(v)
			FontSize(func() float32 { return size+2 })
			other{}.FontSize(10)
			other{}.Shadow()
			p.Shadow(sdk.Rect{}, 1, 0, 1, 2, 0, Transparent)
			p.InsetShadow(sdk.Rect{}, 1, 0, 1, 2, 0, Transparent)
			Shadow(func() []BoxShadow { return []BoxShadow{{Blur: 2}} })
			_ = `+ref+`
		}`, func(t *testing.T, f productionFile) {
			got := scanFileCustomPatterns(f, f.file)
			got.rawMillis = rawMillisReferences(f, f.file)
			if got != (customPatternBudget{directShadow: 3, rawMillis: 1, numericFontSize: 2}) {
				t.Fatal(got)
			}
		})
	}
}

func TestCustomShadowReceiver(t *testing.T) {
	fixtureTracks(t, `import (
		s "github.com/egoist/mygo/style"
		design "github.com/mira-lake/mila-ui/ui/theme"
	)
	type layer struct{}
	func (layer) BoxShadow() s.BoxShadow { return s.BoxShadow{Blur: 4} }
	type unrelated struct { Shadow struct{ Card layer } }
	func render(other unrelated, tok *design.Tokens, sh design.ShadowSpec, levels design.ShadowTokens) {
		s.Shadow(other.Shadow.Card.BoxShadow())
		s.Shadow(tok.Shadow.Card.BoxShadow())
		s.Shadow(sh.BoxShadow())
		s.Shadow(levels.Modal.BoxShadow())
	}`, func(t *testing.T, f productionFile) {
		got := scanFileCustomPatterns(f, f.file)
		if got.directShadow != 1 {
			t.Fatalf("got %d custom shadows, want one", got.directShadow)
		}
	})
}
