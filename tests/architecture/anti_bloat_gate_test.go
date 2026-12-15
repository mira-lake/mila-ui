package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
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
		if isPublicRelPath(pkg) {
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
	return isPublicRelPath(rel) ||
		strings.HasPrefix(rel, "internal/uishared/") ||
		strings.HasPrefix(rel, "internal/uikernel/")
}

func scanAntiBloatFile(rec *antiBloatRecorder, fset *token.FileSet, relPath string, f productionFile, pkgIndexes []*syntaxPackageIndex, rootBuilders map[string]bool) {
	if f.file == nil {
		return
	}
	pkg := path.Dir(relPath)
	isUI := isPublicRelPath(relPath)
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
