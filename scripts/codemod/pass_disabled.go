package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// defaultSliceItemTypeNames lists canonical data-slice item struct names across
// Mila UI whose Disabled fields remain data properties rather than widget calls.
var defaultSliceItemTypeNames = map[string]bool{
	"Item":          true,
	"Entry":         true,
	"Tab":           true,
	"Option":        true,
	"Action":        true,
	"ActionItem":    true,
	"GroupItem":     true,
	"SelectOption":  true,
	"SearchOption":  true,
	"SegmentOption": true,
	"TreeTableRow":  true,
	"SidebarNode":   true,
	"NavRailItem":   true,
	"SubNavItem":    true,
	"FileChange":    true,
	"GitMenuAction": true,
	"InputSegment":  true,
	"Choice":        true,
}

func isDataSliceItem(
	pkgPath, typeName, fullKey string,
	lit *ast.CompositeLit,
	info *types.Info,
	parents map[ast.Node]ast.Node,
	schema *DispositionSchema,
) bool {
	if schema != nil && schema.IsSliceItemType(fullKey) {
		return true
	}
	if defaultSliceItemTypeNames[typeName] {
		return true
	}
	// Structural check: any composite literal appearing directly inside a slice
	// or array literal (including type-inferred []menu.Item{{Disabled: true}}
	// where lit.Type == nil) is a data-slice element.
	p := parents[lit]
	if unary, ok := p.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		p = parents[unary]
	}
	if outerLit, ok := p.(*ast.CompositeLit); ok {
		if tv, ok := info.Types[outerLit]; ok && tv.Type != nil {
			under := types.Unalias(tv.Type).Underlying()
			switch under.(type) {
			case *types.Slice, *types.Array:
				return true
			}
		}
	}
	return false
}

type liftResolutionKind int

const (
	liftNone liftResolutionKind = iota
	liftDirectCall
	liftNestedSubwidget
	liftVarSingleUse
	liftVarReused
)

type liftResolution struct {
	kind liftResolutionKind
	call *ast.CallExpr
}

// resolveWidgetCallSite determines whether a component Options composite literal
// can be safely lifted onto an enclosing Element-returning constructor call.
func resolveWidgetCallSite(
	f *loadedFile,
	lit *ast.CompositeLit,
	litPkg string,
	parents map[ast.Node]ast.Node,
) liftResolution {
	var cur ast.Node = lit

	// Walk through optional &lit and optional same-package Style field nesting.
	for {
		p := parents[cur]
		if unary, ok := p.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			cur = unary
			continue
		}
		if kv, ok := p.(*ast.KeyValueExpr); ok && kv.Value == cur {
			outerLit, ok := parents[kv].(*ast.CompositeLit)
			if !ok {
				return liftResolution{kind: liftNone}
			}
			keyName, hasKey := kvKeyName(kv)
			outerPkg, _, _ := namedTypeKey(f.Info.Types[outerLit].Type)
			// Only same-package Style sub-structs (e.g., button.Options{Style: button.Style{...}})
			// belong exclusively to the outer widget. Any cross-widget or named child
			// Options (e.g., menu.Options{Trigger: button.Options{...}}) is a sub-widget hazard!
			if hasKey && keyName == "Style" && outerPkg == litPkg {
				cur = outerLit
				continue
			}
			return liftResolution{kind: liftNestedSubwidget}
		}
		break
	}

	switch parent := parents[cur].(type) {
	case *ast.CallExpr:
		if isCallArgument(parent, cur) && returnsElementWithDisabled(f.Info, parent) {
			return liftResolution{kind: liftDirectCall, call: parent}
		}
		return liftResolution{kind: liftNone}
	case *ast.AssignStmt:
		if parent.Tok != token.DEFINE || len(parent.Lhs) != 1 || len(parent.Rhs) != 1 || parent.Rhs[0] != cur {
			return liftResolution{kind: liftVarReused}
		}
		lhsIdent, ok := parent.Lhs[0].(*ast.Ident)
		if !ok {
			return liftResolution{kind: liftVarReused}
		}
		call, ok := findSingleImmutableUseCall(f, lhsIdent, parent, parents)
		if !ok {
			return liftResolution{kind: liftVarReused}
		}
		return liftResolution{kind: liftVarSingleUse, call: call}
	default:
		return liftResolution{kind: liftNone}
	}
}

func isCallArgument(call *ast.CallExpr, node ast.Node) bool {
	for _, arg := range call.Args {
		if arg == node {
			return true
		}
	}
	return false
}

func findSingleImmutableUseCall(
	f *loadedFile,
	varIdent *ast.Ident,
	declStmt *ast.AssignStmt,
	parents map[ast.Node]ast.Node,
) (*ast.CallExpr, bool) {
	obj := f.Info.Defs[varIdent]
	if obj == nil {
		return nil, false
	}
	block, ok := parents[declStmt].(*ast.BlockStmt)
	if !ok {
		return nil, false
	}

	var targetCall *ast.CallExpr
	useCount := 0
	unsafe := false

	ast.Inspect(block, func(n ast.Node) bool {
		if unsafe {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || id == varIdent {
			return true
		}
		if f.Info.Uses[id] != obj {
			return true
		}
		useCount++
		if useCount > 1 {
			unsafe = true
			return false
		}
		p := parents[id]
		// Reject address-taking (&opts), field mutations (opts.X = ...), or reassignment (opts = ...).
		if unary, ok := p.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			unsafe = true
			return false
		}
		if _, ok := p.(*ast.SelectorExpr); ok {
			unsafe = true
			return false
		}
		if _, ok := p.(*ast.AssignStmt); ok {
			unsafe = true
			return false
		}
		call, ok := p.(*ast.CallExpr)
		if !ok || !isCallArgument(call, id) || !returnsElementWithDisabled(f.Info, call) {
			unsafe = true
			return false
		}
		targetCall = call
		return true
	})

	if unsafe || useCount != 1 || targetCall == nil {
		return nil, false
	}
	return targetCall, true
}

func runPassDisabled(f *loadedFile, schema *DispositionSchema, report *MigrationReport) ([]TextEdit, error) {
	parents := buildParentMap(f.File)
	var edits []TextEdit

	ast.Inspect(f.File, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		tv, ok := f.Info.Types[lit]
		if !ok || tv.Type == nil || !isStructType(tv.Type) {
			return true
		}
		pkgPath, typeName, fullKey := namedTypeKey(tv.Type)
		if !strings.HasPrefix(pkgPath, milaUIPrefix) || !schema.AllowsPackage(pkgPath) {
			return true
		}

		var disabledIdx, disabledFuncIdx = -1, -1
		var disabledExpr, disabledFuncExpr ast.Expr
		for i, elt := range lit.Elts {
			key, ok := kvKeyName(elt)
			if !ok {
				continue
			}
			kv := elt.(*ast.KeyValueExpr)
			switch key {
			case "Disabled":
				disabledIdx = i
				disabledExpr = kv.Value
			case "DisabledFunc":
				disabledFuncIdx = i
				disabledFuncExpr = kv.Value
			}
		}
		if disabledIdx < 0 && disabledFuncIdx < 0 {
			return true
		}

		// Never lift Disabled/DisabledFunc on data-slice item structs.
		if isDataSliceItem(pkgPath, typeName, fullKey, lit, f.Info, parents, schema) {
			return true
		}

		res := resolveWidgetCallSite(f, lit, pkgPath, parents)
		switch res.kind {
		case liftNestedSubwidget:
			report.Add(ReportItem{
				File:            f.RelPath,
				Line:            lineOf(f.Fset, lit.Pos()),
				Pass:            "disabled",
				Kind:            "nested-subwidget-disabled",
				Snippet:         nodeSnippet(f.Fset, f.Src, lit),
				SuggestedAction: "review nested sub-widget Options Disabled/DisabledFunc instead of lifting onto enclosing call",
			})
			return true
		case liftVarReused:
			report.Add(ReportItem{
				File:            f.RelPath,
				Line:            lineOf(f.Fset, lit.Pos()),
				Pass:            "disabled",
				Kind:            "var-reused-options-disabled",
				Snippet:         nodeSnippet(f.Fset, f.Src, lit),
				SuggestedAction: "attach .Disabled(...) at each call site consuming this Options variable",
			})
			return true
		case liftNone:
			report.Add(ReportItem{
				File:            f.RelPath,
				Line:            lineOf(f.Fset, lit.Pos()),
				Pass:            "disabled",
				Kind:            "unliftable-disabled",
				Snippet:         nodeSnippet(f.Fset, f.Src, lit),
				SuggestedAction: "move Disabled/DisabledFunc to .Disabled(...) at the widget call site",
			})
			return true
		}

		chainArg := ""
		skipEdits := false
		switch {
		case disabledIdx >= 0 && disabledFuncIdx < 0:
			if val, isBool := isBoolLiteral(disabledExpr); isBool && !val {
				// Disabled: false is the default enabled state; drop KV without chaining.
			} else {
				chainArg = nodeBytes(f.Fset, f.Src, disabledExpr)
			}
		case disabledIdx < 0 && disabledFuncIdx >= 0:
			chainArg = nodeBytes(f.Fset, f.Src, disabledFuncExpr)
		default:
			// Both Disabled and DisabledFunc are set. Existing widget semantics
			// give a non-nil DisabledFunc precedence over static Disabled (never OR).
			if val, isBool := isBoolLiteral(disabledExpr); isBool && !val {
				chainArg = nodeBytes(f.Fset, f.Src, disabledFuncExpr)
			} else if _, isLit := ast.Unparen(disabledFuncExpr).(*ast.FuncLit); isLit {
				// Provably non-nil closure takes precedence over static Disabled.
				chainArg = nodeBytes(f.Fset, f.Src, disabledFuncExpr)
				report.Add(ReportItem{
					File:            f.RelPath,
					Line:            lineOf(f.Fset, lit.Pos()),
					Pass:            "disabled",
					Kind:            "dual-disabled-precedence",
					Snippet:         nodeSnippet(f.Fset, f.Src, lit),
					SuggestedAction: "verify DisabledFunc closure supersedes static Disabled",
				})
			} else {
				// Dynamic function value may be nil at runtime; cannot safely collapse.
				skipEdits = true
				report.Add(ReportItem{
					File:            f.RelPath,
					Line:            lineOf(f.Fset, lit.Pos()),
					Pass:            "disabled",
					Kind:            "dual-disabled-ambiguous",
					Snippet:         nodeSnippet(f.Fset, f.Src, lit),
					SuggestedAction: "manually preserve non-nil DisabledFunc precedence with static Disabled fallback",
				})
			}
		}

		if skipEdits {
			return true
		}

		var removeIdx []int
		if disabledIdx >= 0 {
			removeIdx = append(removeIdx, disabledIdx)
		}
		if disabledFuncIdx >= 0 {
			removeIdx = append(removeIdx, disabledFuncIdx)
		}
		edits = append(edits, removeKVEdits(f.Fset, f.Src, lit, removeIdx)...)

		if chainArg != "" {
			callEnd := offsetOf(f.Fset, res.call.End())
			edits = append(edits, TextEdit{
				Start:   callEnd,
				End:     callEnd,
				Replace: ".Disabled(" + chainArg + ")",
			})
		}
		return true
	})

	return edits, nil
}
