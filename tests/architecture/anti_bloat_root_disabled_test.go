package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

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
	scanDir := func(pkgDir, pkgRel string) {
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
			scanTestFileForDirectNewTester(rec, fset, pkgRel+"/"+fEntry.Name(), pkgRel, parsed)
		}
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == "architecture" || name == "internal" {
			continue
		}
		if name == "x" {
			xEntries, err := os.ReadDir(filepath.Join(testsDir, "x"))
			if err != nil {
				t.Fatal(err)
			}
			for _, sub := range xEntries {
				if sub.IsDir() {
					scanDir(filepath.Join(testsDir, "x", sub.Name()), "tests/x/"+sub.Name())
				}
			}
			continue
		}
		scanDir(filepath.Join(testsDir, name), "tests/"+name)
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
