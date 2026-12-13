package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

func runPassDropFunc(f *loadedFile, schema *DispositionSchema, report *MigrationReport) ([]TextEdit, error) {
	if schema == nil {
		return nil, nil
	}
	var edits []TextEdit

	// 1. Handle struct literal fields marked action=="delete" or drop_twin.
	ast.Inspect(f.File, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			if len(schema.Structs) == 0 {
				return true
			}
			tv, ok := f.Info.Types[x]
			if !ok || tv.Type == nil || !isStructType(tv.Type) {
				return true
			}
			_, _, fullKey := namedTypeKey(tv.Type)
			fields, ok := schema.Structs[fullKey]
			if !ok {
				return true
			}
			kvIndex := make(map[string]int, len(x.Elts))
			for i, elt := range x.Elts {
				if key, ok := kvKeyName(elt); ok {
					kvIndex[key] = i
				}
			}

			for fieldName, disp := range fields {
				targetName := ""
				baseName := ""
				switch {
				case disp.Action == "delete":
					targetName = fieldName
					baseName = disp.BaseField
					if baseName == "" && strings.HasSuffix(fieldName, "Func") {
						baseName = strings.TrimSuffix(fieldName, "Func")
					}
				case disp.DropTwin != "":
					targetName = disp.DropTwin
					baseName = fieldName
				default:
					continue
				}
				idx, exists := kvIndex[targetName]
				if !exists {
					continue
				}
				kv := x.Elts[idx].(*ast.KeyValueExpr)

				// Trivial unwrap: FieldFunc: func() T { return expr } -> Field: expr
				// only when the base field exists (not already set in this literal).
				if unwrapped, ok := unwrapStaticReturnFuncLit(f.Info, kv.Value); ok && baseName != "" && baseName != targetName {
					if _, baseAlreadySet := kvIndex[baseName]; !baseAlreadySet {
						edits = append(edits, TextEdit{
							Start:   offsetOf(f.Fset, kv.Pos()),
							End:     offsetOf(f.Fset, kv.End()),
							Replace: fmt.Sprintf("%s: %s", baseName, nodeBytes(f.Fset, f.Src, unwrapped)),
						})
						continue
					}
				}

				report.Add(ReportItem{
					File:            f.RelPath,
					Line:            lineOf(f.Fset, kv.Pos()),
					Pass:            "drop-func",
					Kind:            "dynamic-swapper-to-DynamicOn",
					Snippet:         nodeSnippet(f.Fset, f.Src, kv),
					SuggestedAction: fmt.Sprintf("drop %s and wrap dynamic changes in ui.DynamicOn", targetName),
				})
			}

		case *ast.CallExpr:
			handleOptionsValueCall(f, x, schema, report, &edits)
			handleFuncConstructorCall(f, x, schema, report, &edits)
		}
		return true
	})

	return edits, nil
}

func unwrapStaticReturnFuncLit(info *types.Info, expr ast.Expr) (ast.Expr, bool) {
	fn, ok := expr.(*ast.FuncLit)
	if !ok || fn.Type == nil || fn.Body == nil {
		return nil, false
	}
	if fn.Type.Params != nil && len(fn.Type.Params.List) > 0 {
		return nil, false
	}
	if len(fn.Body.List) != 1 {
		return nil, false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, false
	}
	if !isProvablyStaticExpr(info, ret.Results[0]) {
		return nil, false
	}
	return ret.Results[0], true
}

// isProvablyStaticExpr reports whether expr contains no function/method calls
// (such as sig.Get(), memo.Get(), or dynamic helpers) so unwrapping it out of a
// reactive closure cannot change reactive tracking semantics.
func isProvablyStaticExpr(info *types.Info, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	if info != nil {
		if tv, ok := info.Types[expr]; ok && tv.Value != nil {
			return true
		}
	}
	static := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if !static || n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			// Allow simple type conversions of static operands (e.g. float32(12)),
			// reject all function/method calls.
			if info != nil {
				if tv, ok := info.Types[x.Fun]; ok && tv.IsType() {
					return true
				}
			}
			static = false
			return false
		case *ast.FuncLit:
			// A nested function literal (e.g., an OnClick callback) is fine to keep
			// inside a static struct literal; do not inspect its body for reactive reads.
			return false
		}
		return true
	})
	return static
}

func resolveCalleeFullKey(f *loadedFile, fun ast.Expr) (fullKey string, indexExpr ast.Expr, sel *ast.SelectorExpr) {
	base := fun
	switch x := fun.(type) {
	case *ast.IndexExpr:
		indexExpr = x
		base = x.X
	case *ast.IndexListExpr:
		indexExpr = x
		base = x.X
	}
	s, ok := base.(*ast.SelectorExpr)
	if !ok {
		return "", indexExpr, nil
	}
	if f.Info != nil {
		if obj := f.Info.Uses[s.Sel]; obj != nil && obj.Pkg() != nil {
			return obj.Pkg().Path() + "." + obj.Name(), indexExpr, s
		}
	}
	if id, ok := s.X.(*ast.Ident); ok {
		if imp, ok := f.Imports[id.Name]; ok {
			return imp + "." + s.Sel.Name, indexExpr, s
		}
	}
	return "", indexExpr, s
}

func handleOptionsValueCall(
	f *loadedFile,
	call *ast.CallExpr,
	schema *DispositionSchema,
	report *MigrationReport,
	edits *[]TextEdit,
) {
	if len(schema.OptionsValues) == 0 {
		return
	}
	fullKey, idxNode, sel := resolveCalleeFullKey(f, call.Fun)
	if fullKey == "" {
		return
	}
	disp, ok := schema.OptionsValues[fullKey]
	if !ok {
		return
	}

	// Check if any call argument is a dynamic OptionsValue (func() Options or *ui.Signal[Options]).
	dynamicArg := false
	for _, arg := range call.Args {
		if f.Info == nil {
			continue
		}
		tv, ok := f.Info.Types[arg]
		if !ok || tv.Type == nil {
			continue
		}
		if sig, ok := types.Unalias(tv.Type).Underlying().(*types.Signature); ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 {
			_, _, resKey := namedTypeKey(sig.Results().At(0).Type())
			if disp.OptionsType == "" || resKey == disp.OptionsType {
				if unwrapped, ok := unwrapStaticReturnFuncLit(f.Info, arg); ok {
					*edits = append(*edits, TextEdit{
						Start:   offsetOf(f.Fset, arg.Pos()),
						End:     offsetOf(f.Fset, arg.End()),
						Replace: nodeBytes(f.Fset, f.Src, unwrapped),
					})
				} else {
					dynamicArg = true
				}
			}
		} else if named := derefNamed(tv.Type); named != nil && named.TypeArgs() != nil && named.TypeArgs().Len() == 1 {
			pkg, name, _ := namedTypeKey(tv.Type)
			if pkg == mygoUIImport && (name == "Signal" || name == "Memo" || name == "Async") {
				_, _, elemKey := namedTypeKey(named.TypeArgs().At(0))
				if disp.OptionsType == "" || elemKey == disp.OptionsType {
					dynamicArg = true
				}
			}
		}
	}

	if dynamicArg {
		report.Add(ReportItem{
			File:            f.RelPath,
			Line:            lineOf(f.Fset, call.Pos()),
			Pass:            "drop-func",
			Kind:            "options-value-to-DynamicOn",
			Snippet:         nodeSnippet(f.Fset, f.Src, call),
			SuggestedAction: fmt.Sprintf("wrap dynamic %s call in ui.DynamicOn with concrete options", fullKey),
		})
		return
	}

	// Strip redundant explicit type arguments like badge.Badge[badge.Options](opts) -> badge.Badge(opts).
	if idxNode != nil && sel != nil {
		*edits = append(*edits, TextEdit{
			Start:   offsetOf(f.Fset, sel.End()),
			End:     offsetOf(f.Fset, idxNode.End()),
			Replace: "",
		})
	}
}

func handleFuncConstructorCall(
	f *loadedFile,
	call *ast.CallExpr,
	schema *DispositionSchema,
	report *MigrationReport,
	edits *[]TextEdit,
) {
	if len(schema.FuncConstructors) == 0 {
		return
	}
	fullKey, _, sel := resolveCalleeFullKey(f, call.Fun)
	if fullKey == "" || sel == nil {
		return
	}
	disp, ok := schema.FuncConstructors[fullKey]
	if !ok {
		return
	}

	// If single-arg constructor with trivial func() T { return val }, unwrap cleanly.
	if len(call.Args) == 1 {
		if unwrapped, ok := unwrapStaticReturnFuncLit(f.Info, call.Args[0]); ok && disp.Target != "" {
			*edits = append(*edits,
				TextEdit{
					Start:   offsetOf(f.Fset, sel.Sel.Pos()),
					End:     offsetOf(f.Fset, sel.Sel.End()),
					Replace: disp.Target,
				},
				TextEdit{
					Start:   offsetOf(f.Fset, call.Args[0].Pos()),
					End:     offsetOf(f.Fset, call.Args[0].End()),
					Replace: nodeBytes(f.Fset, f.Src, unwrapped),
				},
			)
			return
		}
	}

	report.Add(ReportItem{
		File:            f.RelPath,
		Line:            lineOf(f.Fset, call.Pos()),
		Pass:            "drop-func",
		Kind:            "func-constructor-to-DynamicOn",
		Snippet:         nodeSnippet(f.Fset, f.Src, call),
		SuggestedAction: fmt.Sprintf("replace %s with %s inside ui.DynamicOn or pass live reader args", fullKey, disp.Target),
	})
}
