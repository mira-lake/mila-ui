package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	rulePublicFuncOptionField    = "no_public_func_option_field"
	ruleOptionsValueUnion        = "no_options_value_union"
	ruleFuncSuffixConstructor    = "no_func_suffix_constructor"
	ruleAsyncInPublicConstraints = "no_async_in_public_constraints"
	ruleComponentReduceMotion    = "no_component_reduce_motion_field"
	ruleMaxExportedGenericLines  = "max_exported_generic_func_lines"
	ruleNonSDKMethodValue        = "no_non_sdk_method_value"
	ruleNamedStructReactive      = "no_named_struct_reactive_helper"
	ruleGenericSlicesHotOps      = "no_generic_slices_hot_ops"
	ruleEmptyStructSignal        = "no_empty_struct_signal"
	ruleNonScalarCollectionKey   = "no_non_scalar_collection_key"
	ruleTokenOnlyStyleDynamic    = "no_token_only_style_dynamic"
	ruleRootDisabledCall         = "no_root_disabled_call"
	ruleDefensiveTower           = "no_defensive_tower_boilerplate"
	ruleDirectNewTester          = "no_direct_new_tester"
)

var allAntiBloatRules = []string{
	rulePublicFuncOptionField,
	ruleOptionsValueUnion,
	ruleFuncSuffixConstructor,
	ruleAsyncInPublicConstraints,
	ruleComponentReduceMotion,
	ruleMaxExportedGenericLines,
	ruleNonSDKMethodValue,
	ruleNamedStructReactive,
	ruleGenericSlicesHotOps,
	ruleEmptyStructSignal,
	ruleNonScalarCollectionKey,
	ruleTokenOnlyStyleDynamic,
	ruleRootDisabledCall,
	ruleDefensiveTower,
	ruleDirectNewTester,
}

type antiBloatRecorder struct {
	counts  map[string]map[string]int
	details map[string]map[string][]string
}

func newAntiBloatRecorder() *antiBloatRecorder {
	r := &antiBloatRecorder{
		counts:  make(map[string]map[string]int, len(allAntiBloatRules)),
		details: make(map[string]map[string][]string, len(allAntiBloatRules)),
	}
	for _, rule := range allAntiBloatRules {
		r.counts[rule] = map[string]int{}
		r.details[rule] = map[string][]string{}
	}
	return r
}

func (r *antiBloatRecorder) add(rule, pkg, detail string) {
	if r.counts[rule] == nil {
		r.counts[rule] = map[string]int{}
		r.details[rule] = map[string][]string{}
	}
	r.counts[rule][pkg]++
	r.details[rule][pkg] = append(r.details[rule][pkg], detail)
}

func (r *antiBloatRecorder) total(rule string) int {
	sum := 0
	for _, n := range r.counts[rule] {
		sum += n
	}
	return sum
}

func posLabel(fset *token.FileSet, relPath string, pos token.Pos) string {
	if fset != nil && pos.IsValid() {
		return fmt.Sprintf("%s:%d", relPath, fset.Position(pos).Line)
	}
	return relPath
}

func productionFileSet(t testing.TB) *token.FileSet {
	t.Helper()
	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	return sources.fset
}

// TestAntiBloatGates enforces all 15 permanent anti-bloat architecture rules
// across active typed files, inactive syntax-only build variants, and
// black-box component tests via the unified JSON ratchet engine.
func TestAntiBloatGates(t *testing.T) {
	fset := productionFileSet(t)
	files := productionFiles(t)

	byPkg := map[string][]productionFile{}
	var paths []string
	for rel, f := range files {
		if !isAntiBloatLibraryPath(rel) {
			continue
		}
		paths = append(paths, rel)
		pkg := path.Dir(rel)
		byPkg[pkg] = append(byPkg[pkg], f)
	}
	slices.Sort(paths)

	rootBuildersByPkg := map[string]map[string]bool{}
	for pkg, pkgFiles := range byPkg {
		if strings.HasPrefix(pkg, "ui/") {
			rootBuildersByPkg[pkg] = packageRootElementBuilders(pkgFiles)
		}
	}

	rec := newAntiBloatRecorder()
	for _, rel := range paths {
		f := files[rel]
		pkg := path.Dir(rel)
		var indexes []*syntaxPackageIndex
		if f.info == nil {
			indexes = syntaxPackageIndexesForFile(f, byPkg[pkg])
		}
		scanAntiBloatFile(rec, fset, rel, f, indexes, rootBuildersByPkg[pkg])
	}
	scanComponentTestsForDirectNewTester(t, rec, repoRoot(t))

	for _, rule := range allAntiBloatRules {
		t.Run(rule, func(t *testing.T) {
			checkCountRatchet(t, rule, rec.counts[rule], rec.details[rule])
		})
	}
}

func isAntiBloatLibraryPath(rel string) bool {
	return strings.HasPrefix(rel, "ui/") ||
		strings.HasPrefix(rel, "internal/uishared/") ||
		strings.HasPrefix(rel, "internal/uikernel/")
}

func scanAntiBloatFile(rec *antiBloatRecorder, fset *token.FileSet, relPath string, f productionFile, pkgIndexes []*syntaxPackageIndex, rootBuilders map[string]bool) {
	if f.file == nil {
		return
	}
	pkg := path.Dir(relPath)
	isUI := strings.HasPrefix(relPath, "ui/")
	isUIShared := strings.HasPrefix(relPath, "internal/uishared/")
	isUIKernel := strings.HasPrefix(relPath, "internal/uikernel/")

	if isUI {
		scanRule1PublicFuncFields(rec, fset, relPath, pkg, f)
		scanRule2OptionsValueUnions(rec, fset, relPath, pkg, f)
		scanRule3FuncConstructors(rec, fset, relPath, pkg, f)
		scanRule4AsyncPublicConstraints(rec, fset, relPath, pkg, f)
		scanRule5ReduceMotionFields(rec, fset, relPath, pkg, f)
		scanRule6MaxExportedGenericFuncLines(rec, fset, relPath, pkg, f)
		scanRule12TokenOnlyStyleDynamic(rec, fset, relPath, pkg, f)
		scanRule13RootDisabledCall(rec, fset, relPath, pkg, f, rootBuilders)
	}
	if isUI || isUIShared {
		scanRule7NonSDKMethodValues(rec, fset, relPath, pkg, f, pkgIndexes)
		scanRule8NamedStructReactiveHelpers(rec, fset, relPath, pkg, f)
		scanRule10EmptyStructSignals(rec, fset, relPath, pkg, f)
		scanRule11NonScalarCollectionKeys(rec, fset, relPath, pkg, f)
		scanRule14DefensiveTowers(rec, fset, relPath, pkg, f)
	}
	if isUI || isUIShared || isUIKernel {
		scanRule9GenericSlicesHotOps(rec, fset, relPath, pkg, f)
	}
}

// Rule 1: Exported *Func struct fields in ui/* (allowlisting shortcut.ConflictFunc only).
func scanRule1PublicFuncFields(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	for _, decl := range f.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || !ts.Name.IsExported() {
				continue
			}
			ast.Inspect(ts.Type, func(n ast.Node) bool {
				if _, isFunc := n.(*ast.FuncType); isFunc {
					return false
				}
				st, ok := n.(*ast.StructType)
				if !ok || st.Fields == nil {
					return true
				}
				for _, field := range st.Fields.List {
					for _, id := range field.Names {
						if !id.IsExported() || !strings.HasSuffix(id.Name, "Func") {
							continue
						}
						if pkg == "ui/shortcut" && id.Name == "ConflictFunc" {
							continue
						}
						rec.add(rulePublicFuncOptionField, pkg,
							fmt.Sprintf("%s %s.%s", posLabel(fset, relPath, id.Pos()), ts.Name.Name, id.Name))
					}
				}
				return true
			})
		}
	}
}

// Rule 2: *OptionsValue union interfaces in ui/*.
func scanRule2OptionsValueUnions(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	for _, decl := range f.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if _, isIface := ts.Type.(*ast.InterfaceType); isIface && strings.HasSuffix(ts.Name.Name, "OptionsValue") {
				rec.add(ruleOptionsValueUnion, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, ts.Name.Pos()), ts.Name.Name))
			}
		}
	}
}

// Rule 3: Exported *Func suffix constructors in ui/*.
func scanRule3FuncConstructors(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !fn.Name.IsExported() {
			continue
		}
		if strings.HasSuffix(fn.Name.Name, "Func") {
			rec.add(ruleFuncSuffixConstructor, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, fn.Name.Pos()), fn.Name.Name))
		}
	}
}

// Rule 4: *ui.Async inside public ui/* interface constraints or exported type parameter lists.
func scanRule4AsyncPublicConstraints(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	checkConstraintNode := func(owner string, node ast.Node) {
		if node == nil {
			return
		}
		seen := map[token.Pos]bool{}
		skippedSel := map[*ast.Ident]bool{}
		ast.Inspect(node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				skippedSel[x.Sel] = true
				if isMyGoAsyncExpr(f, x) && !seen[x.Pos()] {
					seen[x.Pos()] = true
					rec.add(ruleAsyncInPublicConstraints, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, x.Pos()), owner))
				}
			case *ast.Ident:
				if !skippedSel[x] && isMyGoAsyncExpr(f, x) && !seen[x.Pos()] {
					seen[x.Pos()] = true
					rec.add(ruleAsyncInPublicConstraints, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, x.Pos()), owner))
				}
			}
			return true
		})
	}
	for _, decl := range f.file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				if ts.TypeParams != nil {
					checkConstraintNode(ts.Name.Name, ts.TypeParams)
				}
				if iface, ok := ts.Type.(*ast.InterfaceType); ok {
					checkConstraintNode(ts.Name.Name, iface)
				}
			}
		case *ast.FuncDecl:
			if d.Name.IsExported() && d.Type.TypeParams != nil {
				checkConstraintNode(d.Name.Name, d.Type.TypeParams)
			}
		}
	}
}

func isMyGoAsyncExpr(f productionFile, expr ast.Expr) bool {
	if f.info != nil {
		if obj := calledObject(expr, f.info); obj != nil && obj.Pkg() != nil {
			return obj.Pkg().Path() == mygoUIImportPath && obj.Name() == "Async"
		}
		if typ := f.info.TypeOf(expr); typ != nil {
			return runtimeNamed(typ, mygoUIImportPath, "Async")
		}
		return false
	}
	return gateMember(f, expr, mygoUIImportPath) == "Async"
}

// Rule 5: ReduceMotion* fields on ui/* structs outside ui/theme and ui/motion.Policy.
func scanRule5ReduceMotionFields(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	if pkg == "ui/theme" {
		return
	}
	for _, decl := range f.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			ast.Inspect(ts.Type, func(n ast.Node) bool {
				if _, isFunc := n.(*ast.FuncType); isFunc {
					return false
				}
				st, ok := n.(*ast.StructType)
				if !ok || st.Fields == nil {
					return true
				}
				for _, field := range st.Fields.List {
					for _, id := range field.Names {
						if !id.IsExported() {
							continue
						}
						if !strings.HasPrefix(id.Name, "ReduceMotion") && !strings.HasPrefix(id.Name, "ReducedMotion") {
							continue
						}
						if pkg == "ui/motion" && ts.Name.Name == "Policy" && id.Name == "ReduceMotion" {
							continue
						}
						rec.add(ruleComponentReduceMotion, pkg,
							fmt.Sprintf("%s %s.%s", posLabel(fset, relPath, id.Pos()), ts.Name.Name, id.Name))
					}
				}
				return true
			})
		}
	}
}

// Rule 6: Exported generic functions exceeding 20 lines in ui/*.
func scanRule6MaxExportedGenericFuncLines(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !fn.Name.IsExported() || fn.Body == nil {
			continue
		}
		if fn.Type.TypeParams == nil || len(fn.Type.TypeParams.List) == 0 {
			continue
		}
		if fset == nil {
			continue
		}
		startLine := fset.Position(fn.Pos()).Line
		endLine := fset.Position(fn.End()).Line
		loc := endLine - startLine + 1
		if loc > 20 {
			rec.add(ruleMaxExportedGenericLines, pkg,
				fmt.Sprintf("%s %s (%d lines)", posLabel(fset, relPath, fn.Pos()), fn.Name.Name, loc))
		}
	}
}

// Rule 7: Non-SDK bound method values (-fm wrappers) in ui/ and internal/uishared/.
func scanRule7NonSDKMethodValues(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile, pkgIndexes []*syntaxPackageIndex) {
	calledSels := map[*ast.SelectorExpr]bool{}
	ast.Inspect(f.file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := unwrapIndexExpr(call.Fun).(*ast.SelectorExpr); ok {
				calledSels[sel] = true
			}
		}
		return true
	})

	imports := f.importNames()
	ast.Inspect(f.file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || calledSels[sel] {
			return true
		}
		if f.info != nil {
			selInfo := f.info.Selections[sel]
			if selInfo != nil && selInfo.Kind() == types.MethodVal {
				if !isAllowedSDKMethodVal(selInfo.Recv(), sel.Sel.Name) {
					rec.add(ruleNonSDKMethodValue, pkg,
						fmt.Sprintf("%s %s.%s", posLabel(fset, relPath, sel.Pos()), types.TypeString(selInfo.Recv(), nil), sel.Sel.Name))
				}
			}
			return true
		}
		// Inactive syntax-only track: catch method values on locally declared types.
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok && imports[id.Name] != "" {
			return true
		}
		for _, idx := range pkgIndexes {
			if recv := idx.receiverType(sel.X, 0); recv != nil {
				if name := syntaxRecvTypeName(recv); name != "" && idx.methods[name][sel.Sel.Name] {
					rec.add(ruleNonSDKMethodValue, pkg,
						fmt.Sprintf("%s %s.%s", posLabel(fset, relPath, sel.Pos()), name, sel.Sel.Name))
					return true
				}
			}
		}
		return true
	})
}

func isAllowedSDKMethodVal(recv types.Type, _ string) bool {
	if recv == nil {
		return false
	}
	t := types.Unalias(recv)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	pkgPath := named.Obj().Pkg().Path()
	return pkgPath == sdkModulePath || strings.HasPrefix(pkgPath, sdkModulePath+"/")
}

// Rule 8: Named-struct / composite instantiations of WatchSnapshot, mount.Keyed, readers.Memo.
func scanRule8NamedStructReactiveHelpers(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	const (
		readersPath = modulePath + "/internal/uishared/readers"
		mountPath   = modulePath + "/internal/uishared/mount"
	)
	ast.Inspect(f.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		base := unwrapIndexExpr(call.Fun)
		var target string
		switch {
		case gateMember(f, base, readersPath) == "WatchSnapshot":
			target = "readers.WatchSnapshot"
		case gateMember(f, base, readersPath) == "Memo":
			target = "readers.Memo"
		case gateMember(f, base, mountPath) == "Keyed":
			target = "mount.Keyed"
		default:
			return true
		}

		if f.info != nil {
			ident := callIdent(base)
			if ident == nil {
				return true
			}
			inst, ok := f.info.Instances[ident]
			if !ok || inst.TypeArgs == nil || inst.TypeArgs.Len() == 0 {
				return true
			}
			tArg := inst.TypeArgs.At(0)
			if !isAllowedReactiveHelperType(tArg) {
				rec.add(ruleNamedStructReactive, pkg,
					fmt.Sprintf("%s %s[%s]", posLabel(fset, relPath, call.Pos()), target, types.TypeString(tArg, nil)))
			}
			return true
		}
		// Syntax-only track: inspect explicit type arg or func literal return type.
		if tExpr := firstExplicitTypeArg(call.Fun); tExpr != nil {
			if !isAllowedSyntaxLightweightType(tExpr) {
				rec.add(ruleNamedStructReactive, pkg,
					fmt.Sprintf("%s %s[%s]", posLabel(fset, relPath, call.Pos()), target, types.ExprString(tExpr)))
			}
			return true
		}
		if len(call.Args) > 0 {
			if fl, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit); ok && fl.Type.Results != nil && len(fl.Type.Results.List) == 1 {
				tExpr := fl.Type.Results.List[0].Type
				if !isAllowedSyntaxLightweightType(tExpr) {
					rec.add(ruleNamedStructReactive, pkg,
						fmt.Sprintf("%s %s[%s]", posLabel(fset, relPath, call.Pos()), target, types.ExprString(tExpr)))
				}
			}
		}
		return true
	})
}

func isAllowedReactiveHelperType(t types.Type) bool {
	u := types.Unalias(t)
	switch x := u.(type) {
	case *types.Basic:
		return true
	case *types.Pointer:
		return true
	case *types.Interface:
		return x.Empty()
	case *types.TypeParam:
		return true
	default:
		return false
	}
}

func isAllowedSyntaxLightweightType(expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	switch e := expr.(type) {
	case *ast.StarExpr:
		return true
	case *ast.InterfaceType:
		return e.Methods == nil || len(e.Methods.List) == 0
	case *ast.Ident:
		switch e.Name {
		case "bool", "string", "byte", "rune", "any",
			"int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
			"float32", "float64":
			return true
		}
	}
	return false
}

// Rule 9: slices.SortFunc, slices.Replace, and slices.DeleteFunc across ui/, internal/uishared/, internal/uikernel/.
func scanRule9GenericSlicesHotOps(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	seen := map[token.Pos]bool{}
	ast.Inspect(f.file, func(n ast.Node) bool {
		var expr ast.Expr
		switch x := n.(type) {
		case *ast.CallExpr:
			expr = unwrapIndexExpr(x.Fun)
		case *ast.SelectorExpr:
			expr = x
		default:
			return true
		}
		name := gateMember(f, expr, "slices")
		switch name {
		case "SortFunc", "Replace", "DeleteFunc":
			if !seen[expr.Pos()] {
				seen[expr.Pos()] = true
				rec.add(ruleGenericSlicesHotOps, pkg, fmt.Sprintf("%s slices.%s", posLabel(fset, relPath, expr.Pos()), name))
			}
		}
		return true
	})
}

// Rule 10: ui.NewSignal(struct{}{}) in ui/ and internal/uishared/.
func scanRule10EmptyStructSignals(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	fileTypes := collectFileTypeSpecs(f.file)
	ast.Inspect(f.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		base := unwrapIndexExpr(call.Fun)
		name := gateMember(f, base, mygoUIImportPath)
		if name != "NewSignal" && name != "NewSignalFunc" {
			return true
		}
		if f.info != nil {
			var elemType types.Type
			if id := callIdent(base); id != nil {
				if inst, ok := f.info.Instances[id]; ok && inst.TypeArgs != nil && inst.TypeArgs.Len() > 0 {
					elemType = inst.TypeArgs.At(0)
				}
			}
			if elemType == nil && len(call.Args) > 0 {
				elemType = f.info.TypeOf(call.Args[0])
			}
			if elemType != nil {
				if st, ok := types.Unalias(elemType).Underlying().(*types.Struct); ok && st.NumFields() == 0 {
					rec.add(ruleEmptyStructSignal, pkg, fmt.Sprintf("%s ui.%s(struct{}{})", posLabel(fset, relPath, call.Pos()), name))
				}
			}
			return true
		}
		// Syntax-only track.
		if tExpr := firstExplicitTypeArg(call.Fun); isEmptyStructTypeExpr(tExpr, fileTypes, 0) {
			rec.add(ruleEmptyStructSignal, pkg, fmt.Sprintf("%s ui.%s[struct{}]", posLabel(fset, relPath, call.Pos()), name))
			return true
		}
		if len(call.Args) > 0 {
			if cl, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit); ok && isEmptyStructTypeExpr(cl.Type, fileTypes, 0) {
				rec.add(ruleEmptyStructSignal, pkg, fmt.Sprintf("%s ui.%s(struct{}{})", posLabel(fset, relPath, call.Pos()), name))
			}
		}
		return true
	})
}

func collectFileTypeSpecs(file *ast.File) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok {
				out[ts.Name.Name] = ts.Type
			}
		}
	}
	return out
}

func collectFileFuncSingleResult(file *ast.File) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
			continue
		}
		if len(fn.Type.Results.List[0].Names) <= 1 {
			out[fn.Name.Name] = fn.Type.Results.List[0].Type
		}
	}
	return out
}

func isEmptyStructTypeExpr(expr ast.Expr, fileTypes map[string]ast.Expr, depth int) bool {
	if expr == nil || depth > 8 {
		return false
	}
	switch x := ast.Unparen(expr).(type) {
	case *ast.StructType:
		return x.Fields == nil || len(x.Fields.List) == 0
	case *ast.Ident:
		if rhs, ok := fileTypes[x.Name]; ok {
			return isEmptyStructTypeExpr(rhs, fileTypes, depth+1)
		}
	}
	return false
}

// Rule 11: Non-scalar keys on ui.For/List/Table/Tree/TreeBase and any ui.ForStore call.
func scanRule11NonScalarCollectionKeys(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	fileTypes := collectFileTypeSpecs(f.file)
	fileFuncs := collectFileFuncSingleResult(f.file)
	ast.Inspect(f.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		base := unwrapIndexExpr(call.Fun)
		name := gateMember(f, base, mygoUIImportPath)
		if name == "ForStore" {
			rec.add(ruleNonScalarCollectionKey, pkg, fmt.Sprintf("%s ui.ForStore", posLabel(fset, relPath, call.Pos())))
			return true
		}
		switch name {
		case "For", "List", "Table", "Tree", "TreeBase":
		default:
			return true
		}

		if f.info != nil {
			id := callIdent(base)
			if id == nil {
				return true
			}
			inst, ok := f.info.Instances[id]
			if !ok || inst.TypeArgs == nil || inst.TypeArgs.Len() < 2 {
				return true
			}
			keyType := inst.TypeArgs.At(1)
			if !isScalarCollectionKey(keyType) {
				rec.add(ruleNonScalarCollectionKey, pkg,
					fmt.Sprintf("%s ui.%s key=%s", posLabel(fset, relPath, call.Pos()), name, types.TypeString(keyType, nil)))
			}
			return true
		}
		// Syntax-only track.
		if idxList, ok := ast.Unparen(call.Fun).(*ast.IndexListExpr); ok && len(idxList.Indices) >= 2 {
			if !isSyntaxScalarKeyType(idxList.Indices[1], fileTypes, 0) {
				rec.add(ruleNonScalarCollectionKey, pkg,
					fmt.Sprintf("%s ui.%s key=%s", posLabel(fset, relPath, call.Pos()), name, types.ExprString(idxList.Indices[1])))
			}
			return true
		}
		if len(call.Args) >= 2 {
			var resType ast.Expr
			switch keyArg := ast.Unparen(call.Args[1]).(type) {
			case *ast.FuncLit:
				if keyArg.Type.Results != nil && len(keyArg.Type.Results.List) == 1 {
					resType = keyArg.Type.Results.List[0].Type
				}
			case *ast.Ident:
				resType = fileFuncs[keyArg.Name]
			}
			if resType != nil && !isSyntaxScalarKeyType(resType, fileTypes, 0) {
				rec.add(ruleNonScalarCollectionKey, pkg,
					fmt.Sprintf("%s ui.%s key=%s", posLabel(fset, relPath, call.Pos()), name, types.ExprString(resType)))
			}
		}
		return true
	})
}

func isScalarCollectionKey(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return false
	}
	return b.Info()&(types.IsString|types.IsInteger) != 0
}

func isSyntaxScalarKeyType(expr ast.Expr, fileTypes map[string]ast.Expr, depth int) bool {
	if expr == nil || depth > 8 {
		return false
	}
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	switch id.Name {
	case "string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune":
		return true
	}
	if rhs, ok := fileTypes[id.Name]; ok {
		return isSyntaxScalarKeyType(rhs, fileTypes, depth+1)
	}
	return false
}

// Rule 12: Token-only style.Dynamic closures in ui/*.
func scanRule12TokenOnlyStyleDynamic(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	fileThemeVars := collectSyntaxThemeVars(f, f.file)
	ast.PreorderStack(f.file, nil, func(n ast.Node, stack []ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		if gateMember(f, unwrapIndexExpr(call.Fun), tokenStylePath) != "Dynamic" {
			return true
		}
		fl, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if !ok || fl.Body == nil {
			return true
		}
		var scopeThemeVars map[string]bool
		if f.info == nil {
			scopeThemeVars = maps.Clone(fileThemeVars)
			for _, anc := range stack {
				switch a := anc.(type) {
				case *ast.FuncDecl:
					maps.Copy(scopeThemeVars, collectSyntaxThemeVars(f, a))
				case *ast.FuncLit:
					maps.Copy(scopeThemeVars, collectSyntaxThemeVars(f, a))
				}
			}
		}
		if isTokenOnlyStyleDynamic(f, fl, scopeThemeVars) {
			rec.add(ruleTokenOnlyStyleDynamic, pkg, fmt.Sprintf("%s s.Dynamic(token-only)", posLabel(fset, relPath, call.Pos())))
		}
		return true
	})
}

func isTokenOnlyStyleDynamic(f productionFile, fl *ast.FuncLit, syntaxThemeVars map[string]bool) bool {
	if f.info == nil {
		return isSyntaxTokenOnlyStyleDynamic(f, fl, syntaxThemeVars)
	}
	localDefs := map[types.Object]bool{}
	ast.Inspect(fl, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if obj := f.info.Defs[id]; obj != nil {
				localDefs[obj] = true
			}
		}
		return true
	})

	readsThemeTokens := false
	hasNonTokenDynamic := false

	ast.Inspect(fl.Body, func(n ast.Node) bool {
		if hasNonTokenDynamic {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if obj := calledObject(x.Fun, f.info); obj != nil {
				if obj.Pkg() != nil {
					p := obj.Pkg().Path()
					switch {
					case p == tokenStylePath:
						return true
					case p == milaThemeImportPath:
						if obj.Name() == "TokensOf" || obj.Name() == "TokensFor" || obj.Name() == "TokensPtrFor" || obj.Name() == "Resolve" || obj.Name() == "ResolveOptions" {
							readsThemeTokens = true
						}
						return true
					case p == modulePath+"/internal/uishared/paintutil":
						if obj.Name() == "ResolveTokens" || obj.Name() == "TokensOf" {
							readsThemeTokens = true
						}
						return true
					}
				}
				if _, isBuiltin := obj.(*types.Builtin); isBuiltin {
					return true
				}
				if _, isTypeName := obj.(*types.TypeName); isTypeName {
					return true
				}
			}
			// Method calls on values.
			if sel, ok := unwrapIndexExpr(x.Fun).(*ast.SelectorExpr); ok {
				if selInfo := f.info.Selections[sel]; selInfo != nil {
					recv := selInfo.Recv()
					if isThemeTokensSource(recv) {
						readsThemeTokens = true
						return true
					}
					if isPureStyleOrTokenValue(recv) {
						return true
					}
					hasNonTokenDynamic = true
					return false
				}
			}
			// Calling a free variable function (e.g. prop.Bool, readDisabled(), etc.) or non-style helper.
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
				obj := f.info.Uses[id]
				if obj != nil && !localDefs[obj] {
					if _, isBuiltin := obj.(*types.Builtin); isBuiltin {
						return true
					}
					if _, isTypeName := obj.(*types.TypeName); isTypeName {
						return true
					}
					// Package-level pure helper? If it takes only tokens/scalars we cannot prove purity unless it has no captures;
					// conservatively treat any non-theme/non-style function call as dynamic to avoid false positives.
					hasNonTokenDynamic = true
					return false
				}
			} else if _, ok := x.Fun.(*ast.SelectorExpr); ok {
				// Non-style, non-theme package call (e.g. motion.Reduced(), paintutil.ObserveHost(), etc.).
				hasNonTokenDynamic = true
				return false
			}
		case *ast.Ident:
			obj := f.info.Uses[x]
			if obj == nil || localDefs[obj] {
				return true
			}
			v, isVar := obj.(*types.Var)
			if !isVar || v.IsField() {
				return true
			}
			if isThemeTokensSource(v.Type()) {
				readsThemeTokens = true
				return true
			}
			if isReactiveNonTokenType(v.Type()) {
				hasNonTokenDynamic = true
				return false
			}
		}
		return true
	})

	return readsThemeTokens && !hasNonTokenDynamic
}

func isThemeTokensSource(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	named, ok := u.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	pkg := named.Obj().Pkg().Path()
	name := named.Obj().Name()
	if pkg == milaThemeImportPath && (name == "Tokens" || name == "Appearance") {
		return true
	}
	if pkg == modulePath+"/internal/uishared/paintutil" && name == "ScopedTokens" {
		return true
	}
	if (pkg == mygoUIImportPath || pkg == reactivePath) && (name == "Reader" || name == "Memo" || name == "Signal") {
		if targs := named.TypeArgs(); targs != nil && targs.Len() == 1 {
			return isThemeTokensSource(targs.At(0))
		}
	}
	return false
}

func isPureStyleOrTokenValue(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	named, ok := u.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	pkg := named.Obj().Pkg().Path()
	return pkg == tokenStylePath || pkg == milaThemeImportPath
}

func isReactiveNonTokenType(t types.Type) bool {
	if t == nil {
		return false
	}
	if isThemeTokensSource(t) {
		return false
	}
	u := types.Unalias(t)
	if _, isSig := u.(*types.Signature); isSig {
		return true
	}
	return handleType(t)
}

func isSyntaxThemeTypeExpr(f productionFile, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.StarExpr:
		return isSyntaxThemeTypeExpr(f, e.X)
	case *ast.IndexExpr:
		if m := gateMember(f, e.X, mygoUIImportPath); m == "Reader" || m == "Memo" || m == "Signal" {
			return isSyntaxThemeTypeExpr(f, e.Index)
		}
	case *ast.SelectorExpr:
		if m := gateMember(f, e, milaThemeImportPath); m == "Tokens" || m == "Appearance" {
			return true
		}
		if m := gateMember(f, e, modulePath+"/internal/uishared/paintutil"); m == "ScopedTokens" {
			return true
		}
	}
	return false
}

func isSyntaxThemeInitExpr(f productionFile, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	base := unwrapIndexExpr(call.Fun)
	if m := gateMember(f, base, milaThemeImportPath); m == "TokensOf" || m == "TokensFor" || m == "TokensPtrFor" || m == "Resolve" || m == "ResolveOptions" {
		return true
	}
	if m := gateMember(f, base, modulePath+"/internal/uishared/paintutil"); m == "ObserveTheme" || m == "ObserveThemeOn" || m == "ResolveTokens" || m == "TokensOf" {
		return true
	}
	return false
}

func collectSyntaxThemeVars(f productionFile, root ast.Node) map[string]bool {
	vars := map[string]bool{}
	addFieldList := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			if isSyntaxThemeTypeExpr(f, field.Type) {
				for _, id := range field.Names {
					vars[id.Name] = true
				}
			}
		}
	}
	switch r := root.(type) {
	case *ast.FuncDecl:
		addFieldList(r.Type.Params)
	case *ast.FuncLit:
		addFieldList(r.Type.Params)
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if n != root {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || i >= len(x.Rhs) {
					continue
				}
				if isSyntaxThemeInitExpr(f, x.Rhs[i]) {
					vars[id.Name] = true
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if isSyntaxThemeTypeExpr(f, x.Type) || (i < len(x.Values) && isSyntaxThemeInitExpr(f, x.Values[i])) {
					vars[id.Name] = true
				}
			}
		}
		return true
	})
	return vars
}

func isSyntaxTokenOnlyStyleDynamic(f productionFile, fl *ast.FuncLit, syntaxThemeVars map[string]bool) bool {
	themeVars := maps.Clone(syntaxThemeVars)
	if themeVars == nil {
		themeVars = map[string]bool{}
	}
	maps.Copy(themeVars, collectSyntaxThemeVars(f, fl))

	readsTheme := false
	hasOtherCall := false
	ast.Inspect(fl.Body, func(n ast.Node) bool {
		if hasOtherCall {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		base := unwrapIndexExpr(call.Fun)
		if gateMember(f, base, tokenStylePath) != "" {
			return true
		}
		if m := gateMember(f, base, milaThemeImportPath); m != "" {
			if m == "TokensOf" || m == "TokensFor" || m == "TokensPtrFor" || m == "Resolve" || m == "ResolveOptions" {
				readsTheme = true
			}
			return true
		}
		if sel, ok := base.(*ast.SelectorExpr); ok {
			if sel.Sel.Name == "Get" || sel.Sel.Name == "Peek" {
				if isSyntaxThemeInitExpr(f, sel.X) {
					readsTheme = true
					return true
				}
				if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok && themeVars[id.Name] {
					readsTheme = true
					return true
				}
			}
		}
		if id, ok := base.(*ast.Ident); ok {
			switch id.Name {
			case "min", "max", "len", "int", "float32", "float64", "uint8":
				return true
			}
		}
		hasOtherCall = true
		return false
	})
	return readsTheme && !hasOtherCall
}

func isRule13RootType(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	return sdkType(u, "Element") ||
		sdkType(u, "TextInputElement") ||
		sdkType(u, "TextAreaElement") ||
		sdkType(u, "OneTimeCodeElement")
}

func isSyntaxRule13RootType(f productionFile, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(star.X)
	}
	switch gateMember(f, syntaxDeclType(expr), mygoUIImportPath) {
	case "Element", "TextInputElement", "TextAreaElement", "OneTimeCodeElement":
		return true
	}
	return false
}

func isRule13DisabledMethod(f productionFile, sel *ast.SelectorExpr) bool {
	if f.info == nil {
		return true
	}
	return sdkMethod(f, sel, "Element") ||
		sdkMethod(f, sel, "TextInputElement") ||
		sdkMethod(f, sel, "TextAreaElement") ||
		sdkMethod(f, sel, "OneTimeCodeElement")
}

func syntaxLocalTypeName(id *ast.Ident) string {
	if id == nil || id.Obj == nil {
		return ""
	}
	extract := func(expr ast.Expr) string {
		expr = ast.Unparen(expr)
		if star, ok := expr.(*ast.StarExpr); ok {
			expr = ast.Unparen(star.X)
		}
		if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			expr = ast.Unparen(unary.X)
		}
		if comp, ok := expr.(*ast.CompositeLit); ok {
			expr = ast.Unparen(comp.Type)
		}
		expr = unwrapIndexExpr(expr)
		if ident, ok := expr.(*ast.Ident); ok {
			return ident.Name
		}
		return ""
	}
	switch d := id.Obj.Decl.(type) {
	case *ast.Field:
		return extract(d.Type)
	case *ast.ValueSpec:
		if d.Type != nil {
			return extract(d.Type)
		}
		for i, name := range d.Names {
			if name.Obj == id.Obj && i < len(d.Values) {
				return extract(d.Values[i])
			}
		}
	case *ast.AssignStmt:
		for i, lhs := range d.Lhs {
			if lid, ok := ast.Unparen(lhs).(*ast.Ident); ok && lid.Obj == id.Obj && i < len(d.Rhs) {
				return extract(d.Rhs[i])
			}
		}
	}
	return ""
}

func funcDeclKey(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	recv := ast.Unparen(fn.Recv.List[0].Type)
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = ast.Unparen(star.X)
	}
	recv = unwrapIndexExpr(recv)
	if id, ok := recv.(*ast.Ident); ok {
		return id.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}

func typesFuncDeclKey(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return fn.Name()
	}
	recv := types.Unalias(sig.Recv().Type())
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(ptr.Elem())
	}
	if named, ok := recv.(*types.Named); ok {
		return named.Obj().Name() + "." + fn.Name()
	}
	return fn.Name()
}

// packageRootElementBuilders identifies every exported ui.Element builder in a
// package together with all unexported package-local helpers whose returned
// ui.Element is transitively returned as an exported widget's root element.
// Unexported child-widget builder helpers (e.g. stepButton, bindReveal) are
// excluded so internal child .Disabled(...) chains are allowed.
func packageRootElementBuilders(pkgFiles []productionFile) map[string]bool {
	type pkgDecl struct {
		f  productionFile
		fn *ast.FuncDecl
	}
	declsByKey := map[string][]pkgDecl{}
	methodsByName := map[string][]string{}
	rootBuilders := map[string]bool{}

	var currentPkg *types.Package
	for _, f := range pkgFiles {
		if f.file == nil {
			continue
		}
		for _, decl := range f.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if currentPkg == nil && f.info != nil {
				if obj := f.info.Defs[fn.Name]; obj != nil && obj.Pkg() != nil {
					currentPkg = obj.Pkg()
				}
			}
			if len(uiElementResultIndices(f, fn)) == 0 {
				continue
			}
			key := funcDeclKey(fn)
			declsByKey[key] = append(declsByKey[key], pkgDecl{f: f, fn: fn})
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				if !slices.Contains(methodsByName[fn.Name.Name], key) {
					methodsByName[fn.Name.Name] = append(methodsByName[fn.Name.Name], key)
				}
			}
			if fn.Name.IsExported() {
				rootBuilders[key] = true
			}
		}
	}

	markCallExpr := func(f productionFile, expr ast.Expr) bool {
		added := false
		cur := ast.Unparen(expr)
		for {
			call, ok := cur.(*ast.CallExpr)
			if !ok {
				break
			}
			fun := unwrapIndexExpr(call.Fun)
			switch x := fun.(type) {
			case *ast.Ident:
				if _, exists := declsByKey[x.Name]; exists && !rootBuilders[x.Name] {
					rootBuilders[x.Name] = true
					added = true
				}
				return added
			case *ast.SelectorExpr:
				if f.info != nil {
					if fnObj, ok := f.info.Uses[x.Sel].(*types.Func); ok && fnObj.Pkg() != nil && fnObj.Pkg() == currentPkg {
						key := typesFuncDeclKey(fnObj)
						if _, exists := declsByKey[key]; exists && !rootBuilders[key] {
							rootBuilders[key] = true
							added = true
						}
						return added
					}
					if sdkMethod(f, x, "Element") {
						cur = ast.Unparen(x.X)
						continue
					}
					return added
				}
				if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
					if isPackageIdent(f, id) {
						return added
					}
					if recv := syntaxLocalTypeName(id); recv != "" {
						exact := recv + "." + x.Sel.Name
						if _, exists := declsByKey[exact]; exists {
							if !rootBuilders[exact] {
								rootBuilders[exact] = true
								added = true
							}
							return added
						}
					}
				}
				if keys := methodsByName[x.Sel.Name]; len(keys) > 0 {
					for _, key := range keys {
						if !rootBuilders[key] {
							rootBuilders[key] = true
							added = true
						}
					}
				}
				cur = ast.Unparen(x.X)
			default:
				return added
			}
		}
		return added
	}

	for changed := true; changed; {
		changed = false
		for _, key := range slices.Sorted(maps.Keys(rootBuilders)) {
			for _, pd := range declsByKey[key] {
				f, fn := pd.f, pd.fn
				elementResultIdx := uiElementResultIndices(f, fn)
				if len(elementResultIdx) == 0 {
					continue
				}
				returnedObjs := map[types.Object]bool{}
				returnedNames := map[string]bool{}
				namedResults := namedResultIdents(fn)
				var retExprs []ast.Expr

				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, isLit := n.(*ast.FuncLit); isLit {
						return false
					}
					ret, ok := n.(*ast.ReturnStmt)
					if !ok {
						return true
					}
					if len(ret.Results) == 0 {
						for idx := range elementResultIdx {
							if id := namedResults[idx]; id != nil {
								recordRootIdent(f, id, returnedObjs, returnedNames)
							}
						}
						return true
					}
					if len(ret.Results) == 1 && len(elementResultIdx) > 0 {
						res := ast.Unparen(ret.Results[0])
						retExprs = append(retExprs, res)
						if rootID := fluentChainRootIdent(f, res); rootID != nil {
							recordRootIdent(f, rootID, returnedObjs, returnedNames)
						}
						return true
					}
					for idx := range elementResultIdx {
						if idx >= len(ret.Results) {
							continue
						}
						res := ast.Unparen(ret.Results[idx])
						retExprs = append(retExprs, res)
						if rootID := fluentChainRootIdent(f, res); rootID != nil {
							recordRootIdent(f, rootID, returnedObjs, returnedNames)
						}
					}
					return true
				})

				type binding struct {
					lhs *ast.Ident
					rhs ast.Expr
				}
				var bindings []binding
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, isLit := n.(*ast.FuncLit); isLit {
						return false
					}
					switch x := n.(type) {
					case *ast.AssignStmt:
						if len(x.Rhs) == 1 && len(x.Lhs) > 1 {
							rhs := ast.Unparen(x.Rhs[0])
							for _, l := range x.Lhs {
								if id, ok := ast.Unparen(l).(*ast.Ident); ok && id.Name != "_" {
									bindings = append(bindings, binding{lhs: id, rhs: rhs})
								}
							}
							return true
						}
						for i, l := range x.Lhs {
							id, ok := ast.Unparen(l).(*ast.Ident)
							if !ok || id.Name == "_" || i >= len(x.Rhs) {
								continue
							}
							bindings = append(bindings, binding{lhs: id, rhs: ast.Unparen(x.Rhs[i])})
						}
					case *ast.ValueSpec:
						if len(x.Values) == 1 && len(x.Names) > 1 {
							rhs := ast.Unparen(x.Values[0])
							for _, id := range x.Names {
								if id.Name != "_" {
									bindings = append(bindings, binding{lhs: id, rhs: rhs})
								}
							}
							return true
						}
						for i, id := range x.Names {
							if id.Name == "_" || i >= len(x.Values) {
								continue
							}
							bindings = append(bindings, binding{lhs: id, rhs: ast.Unparen(x.Values[i])})
						}
					}
					return true
				})

				for aliasChanged := true; aliasChanged; {
					aliasChanged = false
					for _, b := range bindings {
						lhsIsRoot := matchesRootIdent(f, b.lhs, returnedObjs, returnedNames)
						rhsID := fluentChainRootIdent(f, b.rhs)
						rhsIsRoot := rhsID != nil && matchesRootIdent(f, rhsID, returnedObjs, returnedNames)
						if lhsIsRoot && rhsID != nil && !rhsIsRoot {
							recordRootIdent(f, rhsID, returnedObjs, returnedNames)
							aliasChanged = true
						}
						if rhsIsRoot && !lhsIsRoot {
							recordRootIdent(f, b.lhs, returnedObjs, returnedNames)
							aliasChanged = true
						}
					}
				}

				for _, expr := range retExprs {
					if markCallExpr(f, expr) {
						changed = true
					}
				}
				for _, b := range bindings {
					if matchesRootIdent(f, b.lhs, returnedObjs, returnedNames) {
						if markCallExpr(f, b.rhs) {
							changed = true
						}
					}
				}
			}
		}
	}
	return rootBuilders
}

// Rule 13: Direct .Disabled(...) or mount.BindDisabled(...) on a widget's returned root element in ui/*.
func scanRule13RootDisabledCall(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile, rootBuilders map[string]bool) {
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		elementResultIdx := uiElementResultIndices(f, fn)
		if len(elementResultIdx) == 0 {
			continue
		}
		if rootBuilders != nil && !rootBuilders[funcDeclKey(fn)] {
			continue
		}
		scanRule13Body(rec, fset, relPath, pkg, f, fn.Name.Name, fn.Body, elementResultIdx, namedResultIdents(fn), map[token.Pos]bool{})
	}
}

func scanRule13Body(
	rec *antiBloatRecorder,
	fset *token.FileSet,
	relPath, pkg string,
	f productionFile,
	fnName string,
	body *ast.BlockStmt,
	elementResultIdx map[int]bool,
	namedResults map[int]*ast.Ident,
	reportedPos map[token.Pos]bool,
) {
	const mountPath = modulePath + "/internal/uishared/mount"
	returnedObjs := map[types.Object]bool{}
	returnedNames := map[string]bool{}
	localFuncs := map[string]*ast.FuncLit{}
	var retExprs []ast.Expr

	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		if len(ret.Results) == 0 {
			for idx := range elementResultIdx {
				if id := namedResults[idx]; id != nil {
					recordRootIdent(f, id, returnedObjs, returnedNames)
				}
			}
			return true
		}
		for idx := range elementResultIdx {
			if idx >= len(ret.Results) {
				continue
			}
			res := ast.Unparen(ret.Results[idx])
			retExprs = append(retExprs, res)
			// Case A: return x.Disabled(...) anywhere in the fluent call chain.
			for _, disCall := range chainedDisabledCalls(f, res) {
				if !reportedPos[disCall.Pos()] {
					reportedPos[disCall.Pos()] = true
					rec.add(ruleRootDisabledCall, pkg,
						fmt.Sprintf("%s %s return-chain .Disabled", posLabel(fset, relPath, disCall.Pos()), fnName))
				}
			}
			// Case B: root identifier returned directly or through a fluent chain.
			if rootID := fluentChainRootIdent(f, res); rootID != nil {
				recordRootIdent(f, rootID, returnedObjs, returnedNames)
			}
		}
		return true
	})

	type rootBinding struct {
		lhs *ast.Ident
		rhs ast.Expr
	}
	var bindings []rootBinding
	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				id, ok := ast.Unparen(l).(*ast.Ident)
				if !ok || id.Name == "_" || i >= len(x.Rhs) {
					continue
				}
				rhs := ast.Unparen(x.Rhs[i])
				if lit, ok := rhs.(*ast.FuncLit); ok {
					localFuncs[id.Name] = lit
				}
				bindings = append(bindings, rootBinding{lhs: id, rhs: rhs})
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if id.Name == "_" || i >= len(x.Values) {
					continue
				}
				rhs := ast.Unparen(x.Values[i])
				if lit, ok := rhs.(*ast.FuncLit); ok {
					localFuncs[id.Name] = lit
				}
				bindings = append(bindings, rootBinding{lhs: id, rhs: rhs})
			}
		}
		return true
	})

	// Fixed-point alias propagation across bindings.
	for changed := true; changed; {
		changed = false
		for _, b := range bindings {
			lhsIsRoot := matchesRootIdent(f, b.lhs, returnedObjs, returnedNames)
			rhsID := fluentChainRootIdent(f, b.rhs)
			rhsIsRoot := rhsID != nil && matchesRootIdent(f, rhsID, returnedObjs, returnedNames)
			if lhsIsRoot && rhsID != nil && !rhsIsRoot {
				recordRootIdent(f, rhsID, returnedObjs, returnedNames)
				changed = true
			}
			if rhsIsRoot && !lhsIsRoot {
				recordRootIdent(f, b.lhs, returnedObjs, returnedNames)
				changed = true
			}
		}
	}

	// Follow returned IIFEs or local closure builders (e.g. build := func() ui.Element { ... }; return build()).
	checkReturnedClosure := func(expr ast.Expr) {
		cur := ast.Unparen(expr)
		for {
			call, ok := cur.(*ast.CallExpr)
			if !ok {
				return
			}
			fun := unwrapIndexExpr(call.Fun)
			switch x := fun.(type) {
			case *ast.FuncLit:
				if x.Body != nil {
					scanRule13Body(rec, fset, relPath, pkg, f, fnName, x.Body, map[int]bool{0: true}, nil, reportedPos)
				}
				return
			case *ast.Ident:
				if lit := localFuncs[x.Name]; lit != nil && lit.Body != nil {
					scanRule13Body(rec, fset, relPath, pkg, f, fnName, lit.Body, map[int]bool{0: true}, nil, reportedPos)
				}
				return
			case *ast.SelectorExpr:
				if isRule13DisabledMethod(f, x) {
					cur = ast.Unparen(x.X)
					continue
				}
				return
			default:
				return
			}
		}
	}
	for _, expr := range retExprs {
		checkReturnedClosure(expr)
	}
	for _, b := range bindings {
		if matchesRootIdent(f, b.lhs, returnedObjs, returnedNames) {
			checkReturnedClosure(b.rhs)
		}
	}

	if len(returnedObjs) == 0 && len(returnedNames) == 0 {
		return
	}

	// Check RHS chains assigned to any returned root variable (root := ui.Column().Disabled(...)).
	for _, b := range bindings {
		if !matchesRootIdent(f, b.lhs, returnedObjs, returnedNames) {
			continue
		}
		for _, disCall := range chainedDisabledCalls(f, b.rhs) {
			if !reportedPos[disCall.Pos()] {
				reportedPos[disCall.Pos()] = true
				rec.add(ruleRootDisabledCall, pkg,
					fmt.Sprintf("%s %s %s-init.Disabled", posLabel(fset, relPath, disCall.Pos()), fnName, b.lhs.Name))
			}
		}
	}

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || reportedPos[call.Pos()] {
			return true
		}
		// Check rootVar.Disabled(...) or rootVar.Element.Disabled(...) or rootVar.Style(...).Disabled(...).
		if sel, ok := unwrapIndexExpr(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Disabled" {
			if isRule13DisabledMethod(f, sel) {
				if rootID := fluentChainRootIdent(f, sel.X); rootID != nil && matchesRootIdent(f, rootID, returnedObjs, returnedNames) {
					reportedPos[call.Pos()] = true
					rec.add(ruleRootDisabledCall, pkg,
						fmt.Sprintf("%s %s %s.Disabled", posLabel(fset, relPath, call.Pos()), fnName, rootID.Name))
					return true
				}
			}
		}
		// Check mount.BindDisabled(rootVar, ...).
		if gateMember(f, unwrapIndexExpr(call.Fun), mountPath) == "BindDisabled" && len(call.Args) >= 1 {
			if rootID := fluentChainRootIdent(f, call.Args[0]); rootID != nil && matchesRootIdent(f, rootID, returnedObjs, returnedNames) {
				reportedPos[call.Pos()] = true
				rec.add(ruleRootDisabledCall, pkg,
					fmt.Sprintf("%s %s mount.BindDisabled(%s)", posLabel(fset, relPath, call.Pos()), fnName, rootID.Name))
			}
		}
		return true
	})
}

func uiElementResultIndices(f productionFile, fn *ast.FuncDecl) map[int]bool {
	out := map[int]bool{}
	if fn.Type.Results == nil {
		return out
	}
	if f.info != nil {
		if fObj, ok := f.info.Defs[fn.Name].(*types.Func); ok {
			res := fObj.Signature().Results()
			for i := range res.Len() {
				if isRule13RootType(res.At(i).Type()) {
					out[i] = true
				}
			}
			return out
		}
	}
	idx := 0
	for _, field := range fn.Type.Results.List {
		n := len(field.Names)
		if n == 0 {
			n = 1
		}
		isEl := isSyntaxRule13RootType(f, field.Type)
		for range n {
			if isEl {
				out[idx] = true
			}
			idx++
		}
	}
	return out
}

func namedResultIdents(fn *ast.FuncDecl) map[int]*ast.Ident {
	out := map[int]*ast.Ident{}
	if fn.Type.Results == nil {
		return out
	}
	idx := 0
	for _, field := range fn.Type.Results.List {
		if len(field.Names) == 0 {
			idx++
			continue
		}
		for _, id := range field.Names {
			out[idx] = id
			idx++
		}
	}
	return out
}

func recordRootIdent(f productionFile, id *ast.Ident, objs map[types.Object]bool, names map[string]bool) {
	if id == nil || id.Name == "_" {
		return
	}
	if f.info != nil {
		if obj := f.info.ObjectOf(id); obj != nil {
			objs[obj] = true
			return
		}
	}
	names[id.Name] = true
}

func matchesRootIdent(f productionFile, id *ast.Ident, objs map[types.Object]bool, names map[string]bool) bool {
	if id == nil {
		return false
	}
	if f.info != nil {
		if obj := f.info.ObjectOf(id); obj != nil {
			return objs[obj]
		}
	}
	return names[id.Name]
}

func chainedDisabledCalls(f productionFile, expr ast.Expr) []*ast.CallExpr {
	var hits []*ast.CallExpr
	cur := ast.Unparen(expr)
	for {
		call, ok := cur.(*ast.CallExpr)
		if !ok {
			break
		}
		sel, ok := unwrapIndexExpr(call.Fun).(*ast.SelectorExpr)
		if !ok {
			break
		}
		if sel.Sel.Name == "Disabled" && isRule13DisabledMethod(f, sel) {
			hits = append(hits, call)
		}
		cur = ast.Unparen(sel.X)
	}
	return hits
}

func isPackageIdent(f productionFile, id *ast.Ident) bool {
	if id == nil {
		return false
	}
	if f.info != nil {
		if obj := f.info.ObjectOf(id); obj != nil {
			_, isPkg := obj.(*types.PkgName)
			return isPkg
		}
	}
	_, ok := f.imports[id.Name]
	return ok
}

func fluentChainRootIdent(f productionFile, expr ast.Expr) *ast.Ident {
	cur := ast.Unparen(expr)
	for {
		switch x := cur.(type) {
		case *ast.Ident:
			if isPackageIdent(f, x) {
				return nil
			}
			return x
		case *ast.CallExpr:
			sel, ok := unwrapIndexExpr(x.Fun).(*ast.SelectorExpr)
			if !ok {
				return nil
			}
			cur = ast.Unparen(sel.X)
		case *ast.SelectorExpr:
			if x.Sel.Name == "Element" {
				cur = ast.Unparen(x.X)
				continue
			}
			return nil
		default:
			return nil
		}
	}
}

// Rule 14: Defensive tower boilerplate (HostProbe, DisabledEdges, lifecycle epoch tokens,
// and GuardPress/GuardRelease outside destructive confirmation allowlist).
func scanRule14DefensiveTowers(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	allowHoldGuard := isAllowedDestructiveGuardFile(relPath)
	skippedSel := map[*ast.Ident]bool{}

	ast.Inspect(f.file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			skippedSel[x.Sel] = true
			name := x.Sel.Name
			if isDefensiveTowerSymbol(name, allowHoldGuard) {
				rec.add(ruleDefensiveTower, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, x.Pos()), name))
			}
		case *ast.Ident:
			if skippedSel[x] {
				return true
			}
			if isDefensiveTowerSymbol(x.Name, allowHoldGuard) {
				rec.add(ruleDefensiveTower, pkg, fmt.Sprintf("%s %s", posLabel(fset, relPath, x.Pos()), x.Name))
			}
		}
		return true
	})
}

func isAllowedDestructiveGuardFile(relPath string) bool {
	if strings.HasPrefix(relPath, "internal/uishared/hold/") {
		return true
	}
	if relPath == "ui/menu/hold.go" || relPath == "ui/button/hold.go" || relPath == "ui/button/slide.go" {
		return true
	}
	if strings.HasPrefix(relPath, "ui/button/hold_") || strings.HasPrefix(relPath, "ui/button/slide_") {
		return true
	}
	return false
}

func isDefensiveTowerSymbol(name string, allowHoldGuard bool) bool {
	switch name {
	case "HostProbe", "NewHostProbe", "ObserveHost", "DisabledEdges",
		"ownerGen", "replaceEpoch", "captureToken", "retireMount":
		return true
	case "GuardPress", "GuardRelease":
		return !allowHoldGuard
	}
	return false
}

// Rule 15: Direct ui.NewTester / ui.NewTesterWith calls in component tests/<pkg>/*_test.go
// outside Benchmark* and Example* functions.
func scanComponentTestsForDirectNewTester(t testing.TB, rec *antiBloatRecorder, root string) {
	t.Helper()
	testsDir := filepath.Join(root, "tests")
	entries, err := os.ReadDir(testsDir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == "architecture" || name == "internal" {
			continue
		}
		pkgDir := filepath.Join(testsDir, name)
		files, err := os.ReadDir(pkgDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, fEntry := range files {
			if fEntry.IsDir() || !strings.HasSuffix(fEntry.Name(), "_test.go") {
				continue
			}
			full := filepath.Join(pkgDir, fEntry.Name())
			parsed, err := parser.ParseFile(fset, full, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", full, err)
			}
			rel := "tests/" + name + "/" + fEntry.Name()
			scanTestFileForDirectNewTester(rec, fset, rel, "tests/"+name, parsed)
		}
	}
}

func scanTestFileForDirectNewTester(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, file *ast.File) {
	pf := newProductionFile(file, nil)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if strings.HasPrefix(fn.Name.Name, "Benchmark") || strings.HasPrefix(fn.Name.Name, "Example") {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			member := gateMember(pf, unwrapIndexExpr(call.Fun), mygoUIImportPath)
			if member == "NewTester" || member == "NewTesterWith" {
				rec.add(ruleDirectNewTester, pkg, fmt.Sprintf("%s %s ui.%s", posLabel(fset, relPath, call.Pos()), fn.Name.Name, member))
			}
			return true
		})
	}
}

func unwrapIndexExpr(expr ast.Expr) ast.Expr {
	expr = ast.Unparen(expr)
	switch x := expr.(type) {
	case *ast.IndexExpr:
		return ast.Unparen(x.X)
	case *ast.IndexListExpr:
		return ast.Unparen(x.X)
	}
	return expr
}

func callIdent(expr ast.Expr) *ast.Ident {
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return x
	case *ast.SelectorExpr:
		return x.Sel
	}
	return nil
}

func firstExplicitTypeArg(fun ast.Expr) ast.Expr {
	switch x := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return x.Index
	case *ast.IndexListExpr:
		if len(x.Indices) > 0 {
			return x.Indices[0]
		}
	}
	return nil
}

// TestAntiBloatGateDetectsViolations verifies with positive and negative
// synthetic fixtures that all 15 permanent anti-bloat rules catch real
// offenders on both active typed and inactive syntax-only tracks.
func TestAntiBloatGateDetectsViolations(t *testing.T) {
	checkDualTrack := func(t *testing.T, relPath, rule, src string, want int) {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Base(relPath), "package fixture\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, exports := listGoPackages(t, repoRoot(t))
		conf := types.Config{Importer: newExportImporter(fset, exports)}
		info := newTypeInfo()
		if _, err := conf.Check("fixture", fset, []*ast.File{file}, info); err != nil {
			t.Fatalf("typecheck fixture %s: %v", rule, err)
		}
		typedFile := newProductionFile(file, info)
		syntaxFile := newProductionFile(file, nil)
		indexes := []*syntaxPackageIndex{buildSyntaxPackageIndex(syntaxFile)}

		for _, track := range []struct {
			name string
			pf   productionFile
			idx  []*syntaxPackageIndex
		}{
			{"typed", typedFile, nil},
			{"syntax", syntaxFile, indexes},
		} {
			t.Run(track.name, func(t *testing.T) {
				rec := newAntiBloatRecorder()
				var rootBuilders map[string]bool
				if strings.HasPrefix(relPath, "ui/") {
					rootBuilders = packageRootElementBuilders([]productionFile{track.pf})
				}
				scanAntiBloatFile(rec, fset, relPath, track.pf, track.idx, rootBuilders)
				if got := rec.total(rule); got != want {
					t.Errorf("rule %s (%s track): got %d violation(s) %v, want %d",
						rule, track.name, got, rec.details[rule], want)
				}
			})
		}
	}

	t.Run(rulePublicFuncOptionField, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", rulePublicFuncOptionField, `
type Options struct {
	LabelFunc func() string
	OnClick   func()
}
`, 1)
		checkDualTrack(t, "ui/shortcut/shortcut.go", rulePublicFuncOptionField, `
type Options struct {
	ConflictFunc func(string) bool
}
`, 0)
	})

	t.Run(ruleOptionsValueUnion, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleOptionsValueUnion, `
type Options struct{}
type OptionsValue interface { Options | func() Options }
type Clean interface { Reset() }
`, 1)
	})

	t.Run(ruleFuncSuffixConstructor, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleFuncSuffixConstructor, `
func WidgetFunc() {}
func Widget() {}
func helperFunc() {}
`, 1)
	})

	t.Run(ruleAsyncInPublicConstraints, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleAsyncInPublicConstraints, `
import "github.com/egoist/mygo/ui"
type BadSource interface { string | *ui.Async[string] }
func BadGeneric[V string | *ui.Async[string]](v V) {}
type GoodSource interface { string | func() string | *ui.Signal[string] }
`, 2)
	})

	t.Run(ruleComponentReduceMotion, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleComponentReduceMotion, `
type Options struct {
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}
`, 2)
		checkDualTrack(t, "ui/motion/policy.go", ruleComponentReduceMotion, `
type Policy struct { ReduceMotion bool }
`, 0)
		checkDualTrack(t, "ui/theme/appearance.go", ruleComponentReduceMotion, `
type Appearance struct { ReduceMotion bool }
`, 0)
	})

	t.Run(ruleMaxExportedGenericLines, func(t *testing.T) {
		var longBody strings.Builder
		longBody.WriteString("func TooLong[T any](v T) T {\n")
		for range 22 {
			longBody.WriteString("\t_ = v\n")
		}
		longBody.WriteString("\treturn v\n}\nfunc Short[T any](v T) T { return v }\n")
		checkDualTrack(t, "ui/sample/sample.go", ruleMaxExportedGenericLines, longBody.String(), 1)
	})

	t.Run(ruleNonSDKMethodValue, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNonSDKMethodValue, `
import "github.com/egoist/mygo/ui"
type ctrl struct{}
func (c *ctrl) active() bool { return true }
func check(sig *ui.Signal[bool], el ui.Element, ctx *ui.Context) {
	c := &ctrl{}
	_ = c.active
	_ = c.active()
	_ = sig.Get
	_ = sig.Peek
	_ = el.Focused
	_ = ctx.WindowHidden
}
`, 1)
	})

	t.Run(ruleNamedStructReactive, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNamedStructReactive, `
import (
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)
type snap struct{ a, b bool }
func check() {
	readers.WatchSnapshot(func() snap { return snap{} }, func(snap, snap) {})
	readers.WatchSnapshot(func() bool { return true }, func(bool, bool) {})
	mount.Keyed(func() snap { return snap{} }, func(snap) {})
	mount.Keyed(func() int { return 0 }, func(int) {})
	_ = readers.Memo(func() [2]bool { return [2]bool{} })
	_ = readers.Memo(func() string { return "" })
}
`, 3)
	})

	t.Run(ruleGenericSlicesHotOps, func(t *testing.T) {
		checkDualTrack(t, "internal/uikernel/samplecore/sort.go", ruleGenericSlicesHotOps, `
import "slices"
func work(xs []int) []int {
	slices.SortFunc(xs, func(a, b int) int { return a - b })
	xs = slices.DeleteFunc(xs, func(v int) bool { return v < 0 })
	xs = slices.Replace(xs, 0, 0, 1)
	return slices.Clone(xs)
}
`, 3)
	})

	t.Run(ruleEmptyStructSignal, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleEmptyStructSignal, `
import "github.com/egoist/mygo/ui"
func check() {
	_ = ui.NewSignal(struct{}{})
	_ = ui.NewSignal(0)
}
`, 1)
	})

	t.Run(ruleNonScalarCollectionKey, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNonScalarCollectionKey, `
import "github.com/egoist/mygo/ui"
type item struct{ id string }
func check(items []item) {
	ui.For(items, func(it item) item { return it }, func(item) {})
	ui.For(items, func(it item) string { return it.id }, func(item) {})
	ui.ForStore(items, func(it item) string { return it.id }, func(*ui.Store[item]) {})
}
`, 2)
	})

	t.Run(ruleTokenOnlyStyleDynamic, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleTokenOnlyStyleDynamic, `
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)
func check(active *ui.Signal[bool]) {
	_ = s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		return s.Background(tok.Surface.Canvas)
	})
	_ = s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		if active.Get() {
			return s.Background(tok.Text.Primary)
		}
		return s.Background(tok.Surface.Canvas)
	})
}
`, 1)
	})

	t.Run(ruleRootDisabledCall, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleRootDisabledCall, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)
func BadChain() ui.Element {
	return ui.Button("A").Disabled(true)
}
func BadVar(flag func() bool) ui.Element {
	root := ui.Button("B")
	mount.BindDisabled(root, flag)
	return root
}
func BadInitChain() ui.Element {
	root := ui.Column().Disabled(true)
	return root
}
func BadAliasChain() ui.Element {
	inner := ui.Column().Disabled(true)
	root := inner
	return root
}
func BadHelperCaller() ui.Element {
	return badTailHelper()
}
func badTailHelper() ui.Element {
	return ui.Column().Disabled(true)
}
func BadClosureCaller() ui.Element {
	build := func() ui.Element {
		return ui.Column().Disabled(true)
	}
	return build()
}
func BadTextInput(sig *ui.Signal[string]) *ui.TextInputElement {
	ed := ui.TextInput(sig)
	ed.Element.Disabled(true)
	return ed
}
func Good() ui.Element {
	root := ui.Box()
	root.Children(func() {
		ui.Button("Inner").Disabled(true)
		_ = goodChildButton()
	})
	return root
}
func goodChildButton() ui.Element {
	return ui.Button("Child").Disabled(true)
}
`, 7)
	})

	t.Run(ruleDefensiveTower, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleDefensiveTower, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)
func check(el ui.Element) {
	_ = paintutil.NewHostProbe(false, nil, nil)
	_ = mount.GuardPress(el, nil, nil, nil)
	ownerGen := 1
	_ = ownerGen
}
`, 4)
		// Destructive confirmation hold file is allowlisted for GuardPress/GuardRelease.
		checkDualTrack(t, "ui/button/hold.go", ruleDefensiveTower, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)
func check(el ui.Element) {
	_ = mount.GuardPress(el, nil, nil, nil)
}
`, 0)
	})

	t.Run(ruleDirectNewTester, func(t *testing.T) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "sample_test.go", `package sample_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestBad(t *testing.T) {
	_ = ui.NewTester(func() {}, 100, 100)
	_ = ui.NewTesterWith(func() {}, 100, 100, ui.TesterOptions{})
}
func BenchmarkAllowed(b *testing.B) {
	_ = ui.NewTester(func() {}, 100, 100)
}
func ExampleAllowed() {
	_ = ui.NewTester(func() {}, 100, 100)
}
`, 0)
		if err != nil {
			t.Fatal(err)
		}
		rec := newAntiBloatRecorder()
		scanTestFileForDirectNewTester(rec, fset, "tests/sample/sample_test.go", "tests/sample", file)
		if got := rec.total(ruleDirectNewTester); got != 2 {
			t.Fatalf("rule %s: got %d violations %v, want 2", ruleDirectNewTester, got, rec.details[ruleDirectNewTester])
		}
	})
}
