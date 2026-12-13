package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

func runPassProp(f *loadedFile, schema *DispositionSchema, report *MigrationReport) ([]TextEdit, error) {
	if schema == nil || len(schema.Structs) == 0 {
		return nil, nil
	}
	parents := buildParentMap(f.File)
	var edits []TextEdit
	needPropImport := false
	propAlias, propImportEdit := ensureImportEdit(f.Fset, f.Src, f.File, milaPropImport, "prop")

	ast.Inspect(f.File, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		tv, ok := f.Info.Types[lit]
		if !ok || tv.Type == nil || !isStructType(tv.Type) {
			return true
		}
		pkgPath, _, fullKey := namedTypeKey(tv.Type)
		fields, ok := schema.Structs[fullKey]
		if !ok || len(fields) == 0 {
			return true
		}

		kvIndex := make(map[string]int, len(lit.Elts))
		for i, elt := range lit.Elts {
			if key, ok := kvKeyName(elt); ok {
				kvIndex[key] = i
			}
		}

		// Order processed fields deterministically by their earliest source element
		// position in lit.Elts so chained method calls and edits have stable order.
		type fieldEntry struct {
			name      string
			disp      FieldDisposition
			staticIdx int
			hasStatic bool
			twinIdx   int
			hasTwin   bool
			orderIdx  int
		}
		var ordered []fieldEntry
		for fieldName, disp := range fields {
			staticIdx, hasStatic := kvIndex[fieldName]
			twinName := disp.MergeFrom
			if twinName == "" && disp.DropTwin != "" {
				twinName = disp.DropTwin
			}
			twinIdx, hasTwin := -1, false
			if twinName != "" {
				twinIdx, hasTwin = kvIndex[twinName]
			}
			if !hasStatic && !hasTwin {
				continue
			}
			orderIdx := staticIdx
			if !hasStatic || (hasTwin && twinIdx < orderIdx) {
				orderIdx = twinIdx
			}
			ordered = append(ordered, fieldEntry{
				name:      fieldName,
				disp:      disp,
				staticIdx: staticIdx,
				hasStatic: hasStatic,
				twinIdx:   twinIdx,
				hasTwin:   hasTwin,
				orderIdx:  orderIdx,
			})
		}
		for i := 1; i < len(ordered); i++ {
			for j := i; j > 0 && (ordered[j].orderIdx < ordered[j-1].orderIdx ||
				(ordered[j].orderIdx == ordered[j-1].orderIdx && ordered[j].name < ordered[j-1].name)); j-- {
				ordered[j], ordered[j-1] = ordered[j-1], ordered[j]
			}
		}

		var removeIdx []int
		chainByCall := map[*ast.CallExpr][]string{}
		var chainCallOrder []*ast.CallExpr
		for _, entry := range ordered {
			fieldName := entry.name
			disp := entry.disp
			staticIdx, hasStatic := entry.staticIdx, entry.hasStatic
			twinIdx, hasTwin := entry.twinIdx, entry.hasTwin

			switch disp.Action {
			case "prop.Text":
				if hasStatic && hasTwin {
					staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					removeIdx = append(removeIdx, staticIdx)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
					if !isEmptyStringLit(staticKV.Value) {
						report.Add(ReportItem{
							File:            f.RelPath,
							Line:            lineOf(f.Fset, staticKV.Pos()),
							Pass:            "prop",
							Kind:            "dual-text-twin-merged",
							Snippet:         nodeSnippet(f.Fset, f.Src, lit),
							SuggestedAction: "verify dynamic text reader replaced static fallback cleanly",
						})
					}
					continue
				}
				if hasTwin {
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
					continue
				}
				// Static field only:
				staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
				if isFuncReturning(f.Info, staticKV.Value, types.String) {
					// Already migrated to prop.Text (idempotent).
					continue
				}
				if isEmptyStringLit(staticKV.Value) {
					removeIdx = append(removeIdx, staticIdx)
					continue
				}
				if containsI18nCall(f, staticKV.Value) {
					// CRITICAL INVARIANT: Never wrap i18n.T(...) / i18n.TextFor(...) /
					// Catalog.Format(...) / sayAgain(...) in prop.Str(...), which would
					// freeze the initial locale and break live retranslation.
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, staticKV.Pos()),
						Pass:            "prop",
						Kind:            "i18n-live-required",
						Snippet:         nodeSnippet(f.Fset, f.Src, staticKV),
						SuggestedAction: "replace with i18n.Live(...) or a live func() string reader instead of prop.Str(...)",
					})
					continue
				}
				if containsNonConversionCall(f.Info, staticKV.Value) {
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, staticKV.Pos()),
						Pass:            "prop",
						Kind:            "dynamic-string-call-review",
						Snippet:         nodeSnippet(f.Fset, f.Src, staticKV),
						SuggestedAction: "verify whether this call reads locale or reactive state; use func() string if dynamic or prop.Str(...) if constant",
					})
					continue
				}
				if isStringLit(staticKV.Value) || isStringTyped(f.Info, staticKV.Value) {
					valSrc := nodeBytes(f.Fset, f.Src, staticKV.Value)
					edits = append(edits, TextEdit{
						Start:   offsetOf(f.Fset, staticKV.Value.Pos()),
						End:     offsetOf(f.Fset, staticKV.Value.End()),
						Replace: fmt.Sprintf("%s.Str(%s)", propAlias, valSrc),
					})
					needPropImport = true
				}

			case "prop.Bool":
				if hasStatic && hasTwin {
					staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					removeIdx = append(removeIdx, staticIdx)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
					if val, isBool := isBoolLiteral(staticKV.Value); !isBool || val {
						report.Add(ReportItem{
							File:            f.RelPath,
							Line:            lineOf(f.Fset, staticKV.Pos()),
							Pass:            "prop",
							Kind:            "dual-bool-twin-merged",
							Snippet:         nodeSnippet(f.Fset, f.Src, lit),
							SuggestedAction: "verify dynamic bool reader replaced static bool cleanly",
						})
					}
					continue
				}
				if hasTwin {
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
					continue
				}
				staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
				if isFuncReturning(f.Info, staticKV.Value, types.Bool) {
					// Already migrated to prop.Bool (idempotent).
					continue
				}
				if val, isBool := isBoolLiteral(staticKV.Value); isBool {
					if !val {
						removeIdx = append(removeIdx, staticIdx)
					} else {
						edits = append(edits, TextEdit{
							Start:   offsetOf(f.Fset, staticKV.Value.Pos()),
							End:     offsetOf(f.Fset, staticKV.Value.End()),
							Replace: propAlias + ".True",
						})
						needPropImport = true
					}
					continue
				}
				if isBoolTyped(f.Info, staticKV.Value) {
					valSrc := nodeBytes(f.Fset, f.Src, staticKV.Value)
					edits = append(edits, TextEdit{
						Start:   offsetOf(f.Fset, staticKV.Value.Pos()),
						End:     offsetOf(f.Fset, staticKV.Value.End()),
						Replace: fmt.Sprintf("%s.Flag(%s)", propAlias, valSrc),
					})
					needPropImport = true
				}

			case "live_func":
				if hasTwin && !hasStatic {
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
				} else if hasTwin && hasStatic {
					staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					removeIdx = append(removeIdx, staticIdx)
					edits = append(edits, renameKVKeyEdit(f, twinKV, fieldName))
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, staticKV.Pos()),
						Pass:            "prop",
						Kind:            "dual-live-func-merged",
						Snippet:         nodeSnippet(f.Fset, f.Src, lit),
						SuggestedAction: "verify merged live_func field",
					})
				} else if hasStatic {
					staticKV := lit.Elts[staticIdx].(*ast.KeyValueExpr)
					valExpr := ast.Unparen(staticKV.Value)
					if id, ok := valExpr.(*ast.Ident); ok && id.Name == "nil" {
						continue
					}
					if tv, ok := f.Info.Types[staticKV.Value]; ok && tv.Type != nil {
						if _, isSig := types.Unalias(tv.Type).(*types.Signature); isSig {
							// Already a func() T getter (idempotent).
							continue
						}
						// Zero-closure fast path: Icon: icons.Plus() -> Icon: icons.Plus.
						if call, isCall := valExpr.(*ast.CallExpr); isCall && len(call.Args) == 0 {
							if funTV, ok := f.Info.Types[call.Fun]; ok && funTV.Type != nil {
								if sig, ok := types.Unalias(funTV.Type).(*types.Signature); ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 {
									if types.Identical(sig.Results().At(0).Type(), tv.Type) {
										edits = append(edits, TextEdit{
											Start:   offsetOf(f.Fset, staticKV.Value.Pos()),
											End:     offsetOf(f.Fset, staticKV.Value.End()),
											Replace: nodeBytes(f.Fset, f.Src, call.Fun),
										})
										continue
									}
								}
							}
						}
						if typeExpr, ok := formatTypeInFile(f, tv.Type); ok {
							valSrc := nodeBytes(f.Fset, f.Src, staticKV.Value)
							edits = append(edits, TextEdit{
								Start:   offsetOf(f.Fset, staticKV.Value.Pos()),
								End:     offsetOf(f.Fset, staticKV.Value.End()),
								Replace: fmt.Sprintf("func() %s { return %s }", typeExpr, valSrc),
							})
							continue
						}
					}
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, staticKV.Pos()),
						Pass:            "prop",
						Kind:            "live-func-manual-review",
						Snippet:         nodeSnippet(f.Fset, f.Src, staticKV),
						SuggestedAction: "wrap static value into func() T getter manually",
					})
				}

			case "chain":
				method := disp.Method
				if method == "" {
					method = fieldName
				}
				res := resolveWidgetCallSite(f, lit, pkgPath, parents)
				if res.kind != liftDirectCall && res.kind != liftVarSingleUse {
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, lit.Pos()),
						Pass:            "prop",
						Kind:            "unliftable-chain-field",
						Snippet:         nodeSnippet(f.Fset, f.Src, lit),
						SuggestedAction: fmt.Sprintf("lift %s to .%s(...) at the call site", fieldName, method),
					})
					continue
				}
				var argExpr ast.Expr
				if hasTwin {
					removeIdx = append(removeIdx, twinIdx)
					argExpr = lit.Elts[twinIdx].(*ast.KeyValueExpr).Value
					if hasStatic {
						removeIdx = append(removeIdx, staticIdx)
					}
				} else if hasStatic {
					removeIdx = append(removeIdx, staticIdx)
					argExpr = lit.Elts[staticIdx].(*ast.KeyValueExpr).Value
					if isEmptyStringLit(argExpr) {
						continue
					}
					if val, isBool := isBoolLiteral(argExpr); isBool && !val {
						continue
					}
				}
				if argExpr != nil {
					if _, seen := chainByCall[res.call]; !seen {
						chainCallOrder = append(chainCallOrder, res.call)
					}
					chainByCall[res.call] = append(chainByCall[res.call], fmt.Sprintf(".%s(%s)", method, nodeBytes(f.Fset, f.Src, argExpr)))
				}

			case "static":
				if hasTwin {
					twinKV := lit.Elts[twinIdx].(*ast.KeyValueExpr)
					report.Add(ReportItem{
						File:            f.RelPath,
						Line:            lineOf(f.Fset, twinKV.Pos()),
						Pass:            "prop",
						Kind:            "static-field-func-removed",
						Snippet:         nodeSnippet(f.Fset, f.Src, twinKV),
						SuggestedAction: fmt.Sprintf("wrap widget in ui.DynamicOn because %s is static in v1.0", fieldName),
					})
				}
			}
		}

		for _, call := range chainCallOrder {
			callEnd := offsetOf(f.Fset, call.End())
			edits = append(edits, TextEdit{
				Start:   callEnd,
				End:     callEnd,
				Replace: strings.Join(chainByCall[call], ""),
			})
		}

		if len(removeIdx) > 0 {
			edits = append(edits, removeKVEdits(f.Fset, f.Src, lit, removeIdx)...)
		}
		return true
	})

	if needPropImport && propImportEdit != nil {
		edits = append(edits, *propImportEdit)
	}
	return edits, nil
}

// formatTypeInFile formats typ using import aliases already visible in f.
// Returns false if typ references an unimported external package.
func formatTypeInFile(f *loadedFile, typ types.Type) (string, bool) {
	if typ == nil {
		return "", false
	}
	if basic, ok := types.Unalias(typ).(*types.Basic); ok && basic.Info()&types.IsUntyped != 0 {
		switch basic.Kind() {
		case types.UntypedInt:
			return "int", true
		case types.UntypedFloat:
			return "float32", true
		case types.UntypedBool:
			return "bool", true
		case types.UntypedString:
			return "string", true
		default:
			return "", false
		}
	}
	pathToAlias := make(map[string]string, len(f.Imports))
	for alias, pkgPath := range f.Imports {
		if alias != "_" && alias != "." {
			pathToAlias[pkgPath] = alias
		}
	}
	missing := false
	res := types.TypeString(typ, func(p *types.Package) string {
		if p == nil || p.Path() == f.PkgPath {
			return ""
		}
		if alias, ok := pathToAlias[p.Path()]; ok {
			return alias
		}
		missing = true
		return p.Name()
	})
	return res, !missing && res != ""
}

func renameKVKeyEdit(f *loadedFile, kv *ast.KeyValueExpr, newKey string) TextEdit {
	return TextEdit{
		Start:   offsetOf(f.Fset, kv.Key.Pos()),
		End:     offsetOf(f.Fset, kv.Key.End()),
		Replace: newKey,
	}
}

func isFuncReturning(info *types.Info, expr ast.Expr, want types.BasicKind) bool {
	if info == nil {
		return false
	}
	tv, ok := info.Types[expr]
	if !ok || tv.Type == nil {
		return false
	}
	sig, ok := types.Unalias(tv.Type).Underlying().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	basic, ok := types.Unalias(sig.Results().At(0).Type()).Underlying().(*types.Basic)
	return ok && basic.Kind() == want
}

func isStringTyped(info *types.Info, expr ast.Expr) bool {
	if info == nil {
		return false
	}
	tv, ok := info.Types[expr]
	if !ok || tv.Type == nil {
		return false
	}
	basic, ok := types.Unalias(tv.Type).Underlying().(*types.Basic)
	return ok && (basic.Kind() == types.String || basic.Kind() == types.UntypedString)
}

func isBoolTyped(info *types.Info, expr ast.Expr) bool {
	if info == nil {
		return false
	}
	tv, ok := info.Types[expr]
	if !ok || tv.Type == nil {
		return false
	}
	basic, ok := types.Unalias(tv.Type).Underlying().(*types.Basic)
	return ok && (basic.Kind() == types.Bool || basic.Kind() == types.UntypedBool)
}

// containsI18nCall reports whether expr calls an i18n translation helper
// (package functions, Catalog methods including Format, or sayAgain wrappers).
func containsI18nCall(f *loadedFile, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && strings.EqualFold(id.Name, "sayAgain") {
			found = true
			return false
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		name := sel.Sel.Name
		if id, ok := sel.X.(*ast.Ident); ok {
			if imp, ok := f.Imports[id.Name]; ok && (imp == "github.com/egoist/mygo/i18n" || strings.HasSuffix(imp, "/i18n")) {
				found = true
				return false
			}
			if id.Name == "i18n" {
				found = true
				return false
			}
		}
		if f.Info != nil {
			if tv, ok := f.Info.Types[sel.X]; ok && tv.Type != nil {
				pkg, typeName, _ := namedTypeKey(tv.Type)
				if strings.HasSuffix(pkg, "/i18n") && typeName == "Catalog" {
					found = true
					return false
				}
			}
		}
		if strings.EqualFold(name, "sayAgain") {
			found = true
			return false
		}
		return true
	})
	return found
}

// containsNonConversionCall reports whether expr invokes any function or method
// (excluding simple Go type conversions like string(b)).
func containsNonConversionCall(info *types.Info, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if info != nil {
			if tv, ok := info.Types[call.Fun]; ok && tv.IsType() {
				return true
			}
		}
		found = true
		return false
	})
	return found
}
