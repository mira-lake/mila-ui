package main

import (
	"go/ast"
	"go/token"
	"strings"
)

var reduceMotionFieldNames = map[string]bool{
	"ReduceMotion":       true,
	"ReduceMotionFunc":   true,
	"ReduceMotionReader": true,
}

func isReduceMotionAllowlisted(pkgPath, typeName string) bool {
	if pkgPath == mygoUIImport && (typeName == "TesterOptions" || typeName == "Preferences") {
		return true
	}
	if pkgPath == milaModulePath+"/ui/theme" {
		return true
	}
	if pkgPath == milaModulePath+"/ui/motion" && typeName == "Policy" {
		return true
	}
	// Never touch kernel, gallery/showcase demo, or non-Mila structs.
	if !strings.HasPrefix(pkgPath, milaUIPrefix) {
		return true
	}
	return false
}

type harnessMotionGroup struct {
	call         *ast.CallExpr
	trueKVs      []trueKVRef
	hasMixedOrFn bool
}

type trueKVRef struct {
	lit   *ast.CompositeLit
	kvIdx int
	kv    *ast.KeyValueExpr
}

func runPassReduceMotion(f *loadedFile, schema *DispositionSchema, report *MigrationReport) ([]TextEdit, error) {
	parents := buildParentMap(f.File)
	var edits []TextEdit

	isTestFile := f.IsTest || strings.HasPrefix(f.RelPath, "tests/")
	groups := make(map[*ast.CallExpr]*harnessMotionGroup)
	var groupOrder []*ast.CallExpr
	scopeHarnesses := make(map[ast.Node][]*ast.CallExpr)

	getScopeHarnesses := func(scope ast.Node) []*ast.CallExpr {
		if scope == nil {
			return nil
		}
		if hs, ok := scopeHarnesses[scope]; ok {
			return hs
		}
		var hs []*ast.CallExpr
		walkScopeBody(scope, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isTestkitNewCall(f, call) || isNewTesterWithCall(f, call) {
				hs = append(hs, call)
			}
			return true
		})
		scopeHarnesses[scope] = hs
		return hs
	}

	resolveUniqueHarness := func(lit *ast.CompositeLit) *ast.CallExpr {
		if !isTestFile {
			return nil
		}
		// Prefer the directly enclosing testkit.New / ui.NewTesterWith call.
		for cur := parents[lit]; cur != nil; cur = parents[cur] {
			if call, ok := cur.(*ast.CallExpr); ok {
				if isTestkitNewCall(f, call) || isNewTesterWithCall(f, call) {
					return call
				}
			}
		}
		// Fall back to the enclosing test scope only if it has exactly one harness.
		scope := enclosingTestScope(lit, parents)
		hs := getScopeHarnesses(scope)
		if len(hs) == 1 {
			return hs[0]
		}
		return nil
	}

	getGroup := func(call *ast.CallExpr) *harnessMotionGroup {
		g, ok := groups[call]
		if !ok {
			g = &harnessMotionGroup{call: call}
			groups[call] = g
			groupOrder = append(groupOrder, call)
		}
		return g
	}

	// Track per-literal indices that are immediately safe to remove (ReduceMotion: false)
	// vs deferred until unique harness hoisting succeeds (ReduceMotion: true).
	litRemovals := make(map[*ast.CompositeLit][]int)
	var litOrder []*ast.CompositeLit
	addRemoval := func(lit *ast.CompositeLit, idx int) {
		if _, seen := litRemovals[lit]; !seen {
			litOrder = append(litOrder, lit)
		}
		litRemovals[lit] = append(litRemovals[lit], idx)
	}

	// 1. Inspect ReduceMotion* KVs on non-allowlisted ui/* composite literals.
	ast.Inspect(f.File, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		tv, ok := f.Info.Types[lit]
		if !ok || tv.Type == nil || !isStructType(tv.Type) {
			return true
		}
		pkgPath, typeName, _ := namedTypeKey(tv.Type)
		if pkgPath == "" || isReduceMotionAllowlisted(pkgPath, typeName) || !schema.AllowsPackage(pkgPath) {
			return true
		}

		for i, elt := range lit.Elts {
			key, ok := kvKeyName(elt)
			if !ok || !reduceMotionFieldNames[key] {
				continue
			}
			kv := elt.(*ast.KeyValueExpr)

			if key == "ReduceMotion" {
				if val, isBool := isBoolLiteral(kv.Value); isBool {
					if !val {
						// ReduceMotion: false matches the default; safe to strip directly.
						addRemoval(lit, i)
						if h := resolveUniqueHarness(lit); h != nil {
							getGroup(h).hasMixedOrFn = true
						}
						continue
					}
					// ReduceMotion: true — only delete if we can hoist onto a unique harness.
					if h := resolveUniqueHarness(lit); h != nil {
						g := getGroup(h)
						g.trueKVs = append(g.trueKVs, trueKVRef{lit: lit, kvIdx: i, kv: kv})
						continue
					}
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, kv.Pos()),
						Pass:            "reduce-motion",
						Kind:            "manual-reduce-motion-true",
						Snippet:         nodeSnippet(f.Fset, f.Src, kv),
						SuggestedAction: "wrap subtree in theme.WithReducedMotion(prop.True, ...) or hoist to a specific test harness before removing",
					})
					continue
				}
			}

			// Dynamic or non-literal ReduceMotion* — leave untouched and report.
			if h := resolveUniqueHarness(lit); h != nil {
				getGroup(h).hasMixedOrFn = true
			}
			report.Add(ReportItem{
				File:            f.RelPath,
				Line:            lineOf(f.Fset, kv.Pos()),
				Pass:            "reduce-motion",
				Kind:            "dynamic-or-mixed-reduce-motion",
				Snippet:         nodeSnippet(f.Fset, f.Src, kv),
				SuggestedAction: "use scoped theme.WithReducedMotion or h.SetAppearanceOptions(theme.AppearanceOptions{ReduceMotion: ...})",
			})
		}
		return true
	})

	// 2. Hoist onto each unique pure-true harness; only strip ReduceMotion: true when hoisted.
	for _, hCall := range groupOrder {
		g := groups[hCall]
		if len(g.trueKVs) == 0 {
			continue
		}
		if g.hasMixedOrFn {
			for _, ref := range g.trueKVs {
				report.Add(ReportItem{
					File:            f.RelPath,
					Line:            lineOf(f.Fset, ref.kv.Pos()),
					Pass:            "reduce-motion",
					Kind:            "dynamic-or-mixed-reduce-motion",
					Snippet:         nodeSnippet(f.Fset, f.Src, ref.kv),
					SuggestedAction: "harness mixes true and false/dynamic ReduceMotion; use scoped theme.WithReducedMotion",
				})
			}
			continue
		}
		hoistEdit, hoisted := hoistSingleHarnessReduceMotion(f, hCall)
		if !hoisted {
			for _, ref := range g.trueKVs {
				report.Add(ReportItem{
					File:            f.RelPath,
					Line:            lineOf(f.Fset, ref.kv.Pos()),
					Pass:            "reduce-motion",
					Kind:            "manual-reduce-motion-true",
					Snippet:         nodeSnippet(f.Fset, f.Src, ref.kv),
					SuggestedAction: "could not hoist ReduceMotion: true onto harness automatically; migrate manually",
				})
			}
			continue
		}
		if hoistEdit != nil {
			edits = append(edits, *hoistEdit)
		}
		for _, ref := range g.trueKVs {
			addRemoval(ref.lit, ref.kvIdx)
		}
	}

	for _, lit := range litOrder {
		edits = append(edits, removeKVEdits(f.Fset, f.Src, lit, litRemovals[lit])...)
	}

	// 3. In ui/* production packages (outside ui/theme and ui/motion.Policy),
	// strip ReduceMotion* struct fields and (when running repo-wide) rewrite 2-arg motion.Reduced(...) calls.
	if !isTestFile && strings.HasPrefix(f.PkgPath, milaUIPrefix) && schema.AllowsPackage(f.PkgPath) {
		ast.Inspect(f.File, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.TypeSpec:
				st, ok := x.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					return true
				}
				if isReduceMotionAllowlisted(f.PkgPath, x.Name.Name) {
					return true
				}
				for _, field := range st.Fields.List {
					edits = append(edits, removeStructFieldNameEdits(f.Fset, f.Src, field, reduceMotionFieldNames)...)
				}
			case *ast.CallExpr:
				if !schema.HasTargetPackages() && isTwoArgMotionReducedCall(f, x) {
					start := offsetOf(f.Fset, x.Lparen) + 1
					end := offsetOf(f.Fset, x.Rparen)
					if start <= end {
						edits = append(edits, TextEdit{Start: start, End: end, Replace: ""})
					}
				}
			}
			return true
		})
	}

	return edits, nil
}

// enclosingTestScope returns the nearest t.Run FuncLit or enclosing FuncDecl.
func enclosingTestScope(n ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	for cur := parents[n]; cur != nil; cur = parents[cur] {
		switch x := cur.(type) {
		case *ast.FuncLit:
			if isSubtestFuncLit(x, parents) {
				return x
			}
		case *ast.FuncDecl:
			return x
		}
	}
	return nil
}

func isSubtestFuncLit(lit *ast.FuncLit, parents map[ast.Node]ast.Node) bool {
	call, ok := parents[lit].(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Run"
}

func hoistSingleHarnessReduceMotion(f *loadedFile, call *ast.CallExpr) (*TextEdit, bool) {
	if isTestkitNewCall(f, call) {
		if hasExplicitReduceMotionTrue(f, call) {
			return nil, true
		}
		if hasConflictingReduceMotionFalse(f, call) {
			return nil, false
		}
		alias := testkitAlias(call)
		ed := appendCallArgEdit(f.Fset, f.Src, call, alias+".WithReduceMotion(true)")
		return &ed, true
	}
	if isNewTesterWithCall(f, call) {
		for _, arg := range call.Args {
			lit, ok := arg.(*ast.CompositeLit)
			if !ok {
				continue
			}
			pkgPath, typeName, _ := namedTypeKey(f.Info.Types[lit].Type)
			if pkgPath == mygoUIImport && typeName == "TesterOptions" {
				if kv := findKV(lit, "ReduceMotion"); kv != nil {
					val, isBool := isBoolLiteral(kv.Value)
					return nil, isBool && val
				}
				ed := insertKVIntoLitEdit(f.Fset, f.Src, lit, "ReduceMotion: true")
				return &ed, true
			}
		}
	}
	return nil, false
}

// walkScopeBody visits nodes in scopeNode without entering nested t.Run subtests.
func walkScopeBody(scopeNode ast.Node, fn func(ast.Node) bool) {
	var body *ast.BlockStmt
	switch x := scopeNode.(type) {
	case *ast.FuncDecl:
		body = x.Body
	case *ast.FuncLit:
		body = x.Body
	}
	if body == nil {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Run" {
				// Do not descend into child subtest closures.
				return false
			}
		}
		return fn(n)
	})
}

func isTestkitNewCall(f *loadedFile, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "New" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	if imp, ok := f.Imports[id.Name]; ok && strings.HasSuffix(imp, "/tests/internal/testkit") {
		return true
	}
	return id.Name == "testkit"
}

func testkitAlias(call *ast.CallExpr) string {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return "testkit"
}

func findKV(lit *ast.CompositeLit, key string) *ast.KeyValueExpr {
	for _, elt := range lit.Elts {
		if k, ok := kvKeyName(elt); ok && k == key {
			return elt.(*ast.KeyValueExpr)
		}
	}
	return nil
}

func hasExplicitReduceMotionTrue(f *loadedFile, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		inner, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := inner.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		if sel.Sel.Name == "WithReduceMotion" && len(inner.Args) == 1 {
			if val, isBool := isBoolLiteral(inner.Args[0]); isBool && val {
				return true
			}
		}
		if sel.Sel.Name == "WithAppearanceOptions" && len(inner.Args) == 1 {
			if lit, ok := ast.Unparen(inner.Args[0]).(*ast.CompositeLit); ok {
				if kv := findKV(lit, "ReduceMotion"); kv != nil {
					if val, isBool := isBoolLiteral(kv.Value); isBool && val {
						return true
					}
				}
			}
		}
	}
	return false
}

func hasConflictingReduceMotionFalse(f *loadedFile, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		inner, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := inner.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		if sel.Sel.Name == "WithReduceMotion" && len(inner.Args) == 1 {
			if val, isBool := isBoolLiteral(inner.Args[0]); !isBool || !val {
				return true
			}
		}
	}
	return false
}

func isNewTesterWithCall(f *loadedFile, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "NewTesterWith" {
		return false
	}
	if id, ok := sel.X.(*ast.Ident); ok {
		if imp, ok := f.Imports[id.Name]; ok && imp == mygoUIImport {
			return true
		}
	}
	return false
}

func hasKVKey(lit *ast.CompositeLit, key string) bool {
	for _, elt := range lit.Elts {
		if k, ok := kvKeyName(elt); ok && k == key {
			return true
		}
	}
	return false
}

func appendCallArgEdit(fset *token.FileSet, src []byte, call *ast.CallExpr, argText string) TextEdit {
	pos := offsetOf(fset, call.Rparen)
	if len(call.Args) == 0 {
		return TextEdit{Start: pos, End: pos, Replace: argText}
	}
	// Check if there is already a trailing comma before Rparen.
	lastArgEnd := offsetOf(fset, call.Args[len(call.Args)-1].End())
	between := string(src[lastArgEnd:pos])
	if strings.Contains(between, ",") {
		return TextEdit{Start: pos, End: pos, Replace: argText + ","}
	}
	return TextEdit{Start: pos, End: pos, Replace: ", " + argText}
}

func insertKVIntoLitEdit(fset *token.FileSet, src []byte, lit *ast.CompositeLit, kvText string) TextEdit {
	pos := offsetOf(fset, lit.Rbrace)
	if len(lit.Elts) == 0 {
		return TextEdit{Start: pos, End: pos, Replace: kvText}
	}
	lastEnd := offsetOf(fset, lit.Elts[len(lit.Elts)-1].End())
	between := string(src[lastEnd:pos])
	if strings.Contains(between, ",") {
		return TextEdit{Start: pos, End: pos, Replace: kvText + ","}
	}
	return TextEdit{Start: pos, End: pos, Replace: ", " + kvText}
}

func isTwoArgMotionReducedCall(f *loadedFile, call *ast.CallExpr) bool {
	if len(call.Args) != 2 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Reduced" {
		return false
	}
	if id, ok := sel.X.(*ast.Ident); ok {
		if imp, ok := f.Imports[id.Name]; ok && imp == milaModulePath+"/ui/motion" {
			return true
		}
	}
	return false
}
