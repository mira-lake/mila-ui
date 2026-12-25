package architecture_test

import (
	"bytes"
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

const ruleInternalUnusedExports = "internal_unused_exports"
const ruleInternalUnusedFunctions = "internal_unused_functions"

func isInternalLibraryPkgPath(relPkg string) bool {
	return strings.HasPrefix(relPkg, "internal/uikernel/") || strings.HasPrefix(relPkg, "internal/uishared/")
}

func isInternalLibraryImportPath(imp string) (string, bool) {
	rel, ok := strings.CutPrefix(imp, modulePath+"/")
	if !ok || !isInternalLibraryPkgPath(rel) {
		return "", false
	}
	return rel, true
}

type internalNodeID struct {
	pkg string
	key string
}

// standardBuiltinInterfaces returns Go standard-library interfaces checked by
// exact signature via types.Implements when preserving interface-satisfaction
// methods on reachable internal receiver types.
func standardBuiltinInterfaces() []*types.Interface {
	errType := types.Universe.Lookup("error").Type()
	strType := types.Typ[types.String]
	intType := types.Typ[types.Int]
	boolType := types.Typ[types.Bool]
	byteSlice := types.NewSlice(types.Universe.Lookup("byte").Type())

	tuple := func(ts ...types.Type) *types.Tuple {
		vars := make([]*types.Var, len(ts))
		for i, t := range ts {
			vars[i] = types.NewVar(token.NoPos, nil, "", t)
		}
		return types.NewTuple(vars...)
	}
	fn := func(name string, params, results *types.Tuple) *types.Func {
		return types.NewFunc(token.NoPos, nil, name, types.NewSignatureType(nil, nil, nil, params, results, false))
	}
	makeIface := func(methods ...*types.Func) *types.Interface {
		iface := types.NewInterfaceType(methods, nil)
		iface.Complete()
		return iface
	}
	return []*types.Interface{
		errType.Underlying().(*types.Interface),
		makeIface(fn("String", nil, tuple(strType))),
		makeIface(fn("GoString", nil, tuple(strType))),
		makeIface(fn("Close", nil, tuple(errType))),
		makeIface(fn("Read", tuple(byteSlice), tuple(intType, errType))),
		makeIface(fn("Write", tuple(byteSlice), tuple(intType, errType))),
		makeIface(fn("MarshalText", nil, tuple(byteSlice, errType))),
		makeIface(fn("UnmarshalText", tuple(byteSlice), tuple(errType))),
		makeIface(fn("MarshalJSON", nil, tuple(byteSlice, errType))),
		makeIface(fn("UnmarshalJSON", tuple(byteSlice), tuple(errType))),
		makeIface(
			fn("Len", nil, tuple(intType)),
			fn("Less", tuple(intType, intType), tuple(boolType)),
			fn("Swap", tuple(intType, intType), nil),
		),
	}
}

type observedInterfaceCollector struct {
	seen     map[types.Type]bool
	expanded map[*types.Named]bool
	ctxt     *types.Context
	out      map[string][]*types.Interface
}

func newObservedInterfaceCollector(out map[string][]*types.Interface) *observedInterfaceCollector {
	return &observedInterfaceCollector{
		seen:     map[types.Type]bool{},
		expanded: map[*types.Named]bool{},
		ctxt:     types.NewContext(),
		out:      out,
	}
}

func (c *observedInterfaceCollector) collect(t types.Type) {
	if t == nil || c.seen[t] {
		return
	}
	c.seen[t] = true
	switch u := t.(type) {
	case *types.Alias:
		c.collect(u.Rhs())
	case *types.Named:
		c.collect(u.Underlying())
		if orig := u.Origin(); orig != nil && orig.TypeParams().Len() > 0 && !c.expanded[orig] {
			if _, isIface := orig.Underlying().(*types.Interface); isIface {
				c.expanded[orig] = true
				anyType := types.Universe.Lookup("any").Type()
				args := make([]types.Type, orig.TypeParams().Len())
				for i := range args {
					args[i] = anyType
				}
				if inst, err := types.Instantiate(c.ctxt, orig, args, true); err == nil {
					c.collect(inst)
				}
			}
		}
		for i := range u.TypeArgs().Len() {
			c.collect(u.TypeArgs().At(i))
		}
	case *types.Interface:
		if u.NumMethods() > 0 && !containsTypeParam(u) {
			key := u.String()
			exists := false
			for _, prev := range c.out[key] {
				if types.Identical(prev, u) {
					exists = true
					break
				}
			}
			if !exists {
				c.out[key] = append(c.out[key], u)
			}
		}
		for i := range u.NumMethods() {
			c.collect(u.Method(i).Type())
		}
	case *types.Pointer:
		c.collect(u.Elem())
	case *types.Slice:
		c.collect(u.Elem())
	case *types.Array:
		c.collect(u.Elem())
	case *types.Map:
		c.collect(u.Key())
		c.collect(u.Elem())
	case *types.Chan:
		c.collect(u.Elem())
	case *types.Tuple:
		for i := range u.Len() {
			c.collect(u.At(i).Type())
		}
	case *types.Signature:
		c.collect(u.Params())
		c.collect(u.Results())
	case *types.Struct:
		for field := range u.Fields() {
			c.collect(field.Type())
		}
	}
}

func collectObservedInterfaces(t types.Type, seen map[types.Type]bool, out map[string][]*types.Interface) {
	(&observedInterfaceCollector{
		seen:     seen,
		expanded: map[*types.Named]bool{},
		ctxt:     types.NewContext(),
		out:      out,
	}).collect(t)
}

type internalSymbol struct {
	pkg          string
	key          string // unique object key within pkg, e.g. "Func", "Type", "Type.Method"
	display      string
	receiverType string // non-empty for methods
	methodName   string // non-empty for methods
	pos          token.Pos
	relPath      string
}

func internalObjectKey(obj types.Object) (pkgRel string, key string, ok bool) {
	if obj == nil || obj.Pkg() == nil {
		return "", "", false
	}
	rel, match := isInternalLibraryImportPath(obj.Pkg().Path())
	if !match {
		return "", "", false
	}
	if fn, isFunc := obj.(*types.Func); isFunc {
		fn = fn.Origin()
		if fn.Pkg() == nil {
			return "", "", false
		}
		rel, match = isInternalLibraryImportPath(fn.Pkg().Path())
		if !match {
			return "", "", false
		}
		if recv := fn.Signature().Recv(); recv != nil {
			recvName := namedReceiverName(recv.Type())
			if recvName == "" {
				return "", "", false
			}
			return rel, recvName + "." + fn.Name(), true
		}
		return rel, fn.Name(), true
	}
	if v, isVar := obj.(*types.Var); isVar && v.IsField() {
		return "", "", false
	}
	if obj.Parent() != obj.Pkg().Scope() {
		return "", "", false
	}
	return rel, obj.Name(), true
}

func namedReceiverName(t types.Type) string {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	if named, ok := t.(*types.Named); ok && named.Obj() != nil {
		return named.Obj().Name()
	}
	return ""
}

func collectNamedTypesInType(t types.Type, seen map[types.Type]bool, visit func(*types.TypeName)) {
	if t == nil || seen[t] {
		return
	}
	seen[t] = true
	switch u := t.(type) {
	case *types.Alias:
		if u.Obj() != nil {
			visit(u.Obj())
		}
		collectNamedTypesInType(u.Rhs(), seen, visit)
	case *types.Named:
		if u.Obj() != nil {
			visit(u.Obj())
		}
		for i := range u.TypeArgs().Len() {
			collectNamedTypesInType(u.TypeArgs().At(i), seen, visit)
		}
		// Follow structural fields/elements of internal structs/interfaces/slices
		// when reachable from another package.
		switch under := u.Underlying().(type) {
		case *types.Struct:
			for field := range under.Fields() {
				collectNamedTypesInType(field.Type(), seen, visit)
			}
		case *types.Slice:
			collectNamedTypesInType(under.Elem(), seen, visit)
		case *types.Array:
			collectNamedTypesInType(under.Elem(), seen, visit)
		case *types.Map:
			collectNamedTypesInType(under.Key(), seen, visit)
			collectNamedTypesInType(under.Elem(), seen, visit)
		case *types.Pointer:
			collectNamedTypesInType(under.Elem(), seen, visit)
		case *types.Signature:
			collectNamedTypesInType(under, seen, visit)
		}
	case *types.Pointer:
		collectNamedTypesInType(u.Elem(), seen, visit)
	case *types.Slice:
		collectNamedTypesInType(u.Elem(), seen, visit)
	case *types.Array:
		collectNamedTypesInType(u.Elem(), seen, visit)
	case *types.Map:
		collectNamedTypesInType(u.Key(), seen, visit)
		collectNamedTypesInType(u.Elem(), seen, visit)
	case *types.Chan:
		collectNamedTypesInType(u.Elem(), seen, visit)
	case *types.Tuple:
		for i := range u.Len() {
			collectNamedTypesInType(u.At(i).Type(), seen, visit)
		}
	case *types.Signature:
		collectNamedTypesInType(u.Params(), seen, visit)
		collectNamedTypesInType(u.Results(), seen, visit)
	case *types.Struct:
		for field := range u.Fields() {
			collectNamedTypesInType(field.Type(), seen, visit)
		}
	case *types.Interface:
		for i := range u.NumMethods() {
			collectNamedTypesInType(u.Method(i).Type(), seen, visit)
		}
	}
}

func declKeyAndExport(f productionFile, relPath string, decl ast.Decl) (keys []string, exports []internalSymbol) {
	pkg := path.Dir(relPath)
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Name.Name == "_" {
			return nil, nil
		}
		if d.Recv == nil {
			if d.Name.Name == "init" {
				return []string{"init"}, nil
			}
			keys = append(keys, d.Name.Name)
			if d.Name.IsExported() {
				exports = append(exports, internalSymbol{
					pkg:     pkg,
					key:     d.Name.Name,
					display: d.Name.Name,
					pos:     d.Name.Pos(),
					relPath: relPath,
				})
			}
			return keys, exports
		}
		var recvName string
		if f.info != nil {
			if fn, ok := f.info.Defs[d.Name].(*types.Func); ok && fn.Signature().Recv() != nil {
				recvName = namedReceiverName(fn.Signature().Recv().Type())
			}
		}
		if recvName == "" {
			recvName = embeddedTypeName(d.Recv.List[0].Type)
		}
		if recvName == "" {
			return nil, nil
		}
		key := recvName + "." + d.Name.Name
		keys = append(keys, key)
		if d.Name.IsExported() && token.IsExported(recvName) {
			exports = append(exports, internalSymbol{
				pkg:          pkg,
				key:          key,
				display:      key,
				receiverType: recvName,
				methodName:   d.Name.Name,
				pos:          d.Name.Pos(),
				relPath:      relPath,
			})
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Name.Name == "_" {
					continue
				}
				keys = append(keys, s.Name.Name)
				if s.Name.IsExported() {
					exports = append(exports, internalSymbol{
						pkg:     pkg,
						key:     s.Name.Name,
						display: s.Name.Name,
						pos:     s.Name.Pos(),
						relPath: relPath,
					})
				}
			case *ast.ValueSpec:
				for _, id := range s.Names {
					if id.Name == "_" {
						continue
					}
					keys = append(keys, id.Name)
					if id.IsExported() {
						exports = append(exports, internalSymbol{
							pkg:     pkg,
							key:     id.Name,
							display: id.Name,
							pos:     id.Pos(),
							relPath: relPath,
						})
					}
				}
			}
		}
	}
	return keys, exports
}

func scanInternalUnusedExports(
	fset *token.FileSet,
	typedFiles map[string]productionFile,
	extraSyntaxFiles map[string]*ast.File,
) (counts map[string]int, details map[string][]string) {
	exports, _ := scanInternalReachability(fset, typedFiles, extraSyntaxFiles)
	return exports.counts, exports.details
}

type unusedSymbols struct {
	counts  map[string]int
	details map[string][]string
}

func scanInternalReachability(fset *token.FileSet, typedFiles map[string]productionFile, extraSyntaxFiles map[string]*ast.File) (unusedSymbols, unusedSymbols) {
	// 1. Build a unified declaration-level dependency graph across all
	// internal/uikernel/* and internal/uishared/* packages. External roots are
	// seeded strictly from non-internal production packages so dead internal
	// declarations cannot keep other internal packages' exports alive.
	var exports, privateFuncs []internalSymbol
	var packageRoots []internalNodeID
	methodsByRecv := map[internalNodeID][]internalSymbol{}
	namedTypeByNode := map[internalNodeID]types.Type{}
	instantiatedRecvTypes := map[internalNodeID][]types.Type{}
	seenInstRecv := map[internalNodeID]map[string][]*types.Named{}
	edges := map[internalNodeID]map[internalNodeID]bool{}
	externalRoots := map[internalNodeID]bool{}
	externallyImportedPkgs := map[string]bool{}
	externalMethodNames := map[string]map[string]bool{} // pkg -> methodName (from syntax-only non-internal callers)

	recordInstantiatedRecv := func(t types.Type) {
		t = types.Unalias(t)
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		named, ok := t.(*types.Named)
		if !ok || named.TypeArgs().Len() == 0 || containsTypeParam(named) {
			return
		}
		orig := named.Origin()
		if orig == nil || orig.Obj() == nil {
			return
		}
		pkgRel, key, ok := internalObjectKey(orig.Obj())
		if !ok {
			return
		}
		id := internalNodeID{pkg: pkgRel, key: key}
		if seenInstRecv[id] == nil {
			seenInstRecv[id] = map[string][]*types.Named{}
		}
		sig := named.String()
		for _, prev := range seenInstRecv[id][sig] {
			if types.Identical(prev, named) {
				return
			}
		}
		seenInstRecv[id][sig] = append(seenInstRecv[id][sig], named)
		instantiatedRecvTypes[id] = append(instantiatedRecvTypes[id], named)
	}

	observedIfacesMap := map[string][]*types.Interface{}
	for _, iface := range standardBuiltinInterfaces() {
		key := iface.String()
		observedIfacesMap[key] = append(observedIfacesMap[key], iface)
	}
	ifaceCollector := newObservedInterfaceCollector(observedIfacesMap)

	addRoot := func(pkg, key string) {
		if pkg == "" || key == "" {
			return
		}
		externalRoots[internalNodeID{pkg: pkg, key: key}] = true
		externallyImportedPkgs[pkg] = true
	}
	addEdge := func(src, dst internalNodeID) {
		if src.pkg == "" || src.key == "" || dst.pkg == "" || dst.key == "" || src == dst {
			return
		}
		if edges[src] == nil {
			edges[src] = map[internalNodeID]bool{}
		}
		edges[src][dst] = true
	}

	processedInfo := map[*types.Info]bool{}
	for _, rel := range slices.Sorted(maps.Keys(typedFiles)) {
		pf := typedFiles[rel]
		if pf.file == nil {
			continue
		}
		callerPkg := path.Dir(rel)
		callerIsInternal := isInternalLibraryPkgPath(callerPkg)
		if !callerIsInternal {
			for _, imp := range fileImports(pf.file) {
				if targetPkg, ok := isInternalLibraryImportPath(imp); ok {
					externallyImportedPkgs[targetPkg] = true
				}
			}
		}
		if pf.info == nil {
			if !callerIsInternal {
				recordSyntaxCallerRefs(pf.file, callerPkg, addRoot, externalMethodNames, externallyImportedPkgs)
			}
			continue
		}

		// Collect observed non-empty interfaces once per shared *types.Info; for
		// non-internal packages, also seed external roots into internal packages.
		if !processedInfo[pf.info] {
			processedInfo[pf.info] = true
			for _, tv := range pf.info.Types {
				if tv.Type != nil {
					ifaceCollector.collect(tv.Type)
					recordInstantiatedRecv(tv.Type)
				}
			}
			if !callerIsInternal {
				seenType := map[types.Type]bool{}
				for _, obj := range pf.info.Uses {
					if targetPkg, key, ok := internalObjectKey(obj); ok {
						addRoot(targetPkg, key)
					}
				}
				for _, sel := range pf.info.Selections {
					if sel == nil {
						continue
					}
					if targetPkg, key, ok := internalObjectKey(sel.Obj()); ok {
						addRoot(targetPkg, key)
					}
				}
				for _, tv := range pf.info.Types {
					if tv.Type == nil {
						continue
					}
					collectNamedTypesInType(tv.Type, seenType, func(tn *types.TypeName) {
						if targetPkg, key, ok := internalObjectKey(tn); ok {
							addRoot(targetPkg, key)
						}
					})
				}
			}
		}

		if !callerIsInternal {
			continue
		}

		recordNodeEdges := func(node ast.Node, keys []string) {
			refs := map[internalNodeID]bool{}
			declSeenType := map[types.Type]bool{}
			for n := range ast.Preorder(node) {
				if expr, ok := n.(ast.Expr); ok {
					if tv, hasT := pf.info.Types[expr]; hasT && tv.Type != nil {
						collectNamedTypesInType(tv.Type, declSeenType, func(tn *types.TypeName) {
							if targetPkg, key, ok := internalObjectKey(tn); ok {
								refs[internalNodeID{pkg: targetPkg, key: key}] = true
							}
						})
					}
				}
				switch x := n.(type) {
				case *ast.Ident:
					if obj := pf.info.Uses[x]; obj != nil {
						if targetPkg, key, ok := internalObjectKey(obj); ok {
							refs[internalNodeID{pkg: targetPkg, key: key}] = true
						}
					}
					if obj := pf.info.Defs[x]; obj != nil {
						collectNamedTypesInType(obj.Type(), declSeenType, func(tn *types.TypeName) {
							if targetPkg, key, ok := internalObjectKey(tn); ok {
								refs[internalNodeID{pkg: targetPkg, key: key}] = true
							}
						})
					}
				case *ast.SelectorExpr:
					if sel := pf.info.Selections[x]; sel != nil {
						if targetPkg, key, ok := internalObjectKey(sel.Obj()); ok {
							refs[internalNodeID{pkg: targetPkg, key: key}] = true
						}
					}
				}
			}
			for _, srcKey := range keys {
				src := internalNodeID{pkg: callerPkg, key: srcKey}
				if dot := strings.IndexByte(srcKey, '.'); dot > 0 {
					// A reachable method keeps its receiver type alive.
					addEdge(src, internalNodeID{pkg: callerPkg, key: srcKey[:dot]})
				}
				for dst := range refs {
					addEdge(src, dst)
					if dst.pkg != callerPkg {
						// Cross-package dependency into another internal package triggers its init().
						addEdge(src, internalNodeID{pkg: dst.pkg, key: "init"})
					}
				}
			}
		}

		registerExports := func(exps []internalSymbol) {
			for _, exp := range exps {
				packageRoots = append(packageRoots, internalNodeID{callerPkg, exp.key})
				exports = append(exports, exp)
				if exp.receiverType != "" {
					rk := internalNodeID{pkg: callerPkg, key: exp.receiverType}
					methodsByRecv[rk] = append(methodsByRecv[rk], exp)
				}
			}
		}

		packageRoots = append(packageRoots, internalNodeID{callerPkg, "init"})
		for _, decl := range pf.file.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok {
				for _, spec := range gd.Specs {
					if ts, isTS := spec.(*ast.TypeSpec); isTS && ts.Name != nil {
						if obj := pf.info.Defs[ts.Name]; obj != nil && obj.Type() != nil {
							namedTypeByNode[internalNodeID{pkg: callerPkg, key: ts.Name.Name}] = obj.Type()
						}
					}
					single := &ast.GenDecl{Tok: gd.Tok, Specs: []ast.Spec{spec}}
					keys, exps := declKeyAndExport(pf, rel, single)
					registerExports(exps)
					// Package variable initializers run as part of init, even for blank identifiers.
					if v, ok := spec.(*ast.ValueSpec); ok && gd.Tok == token.VAR && len(v.Values) > 0 {
						keys = append(keys, "init")
					}
					if len(keys) > 0 {
						recordNodeEdges(spec, keys)
					}
				}
				continue
			}
			keys, exps := declKeyAndExport(pf, rel, decl)
			registerExports(exps)
			if len(keys) > 0 {
				recordNodeEdges(decl, keys)
				if fn, ok := decl.(*ast.FuncDecl); ok && len(exps) == 0 && keys[0] != "init" {
					key := keys[0]
					d := internalSymbol{pkg: callerPkg, key: key, display: key, pos: fn.Name.Pos(), relPath: rel}
					if recv, method, found := strings.Cut(key, "."); found {
						d.receiverType, d.methodName = recv, method
						id := internalNodeID{callerPkg, recv}
						methodsByRecv[id] = append(methodsByRecv[id], d)
					}
					privateFuncs = append(privateFuncs, d)
				}
			}
		}
	}

	// Include extra syntax-only non-test production files (cmd/*, examples/*, internal/tools/*, etc.).
	for _, rel := range slices.Sorted(maps.Keys(extraSyntaxFiles)) {
		file := extraSyntaxFiles[rel]
		callerPkg := path.Dir(rel)
		if !isInternalLibraryPkgPath(callerPkg) {
			recordSyntaxCallerRefs(file, callerPkg, addRoot, externalMethodNames, externallyImportedPkgs)
		}
	}

	// Index observed non-empty interfaces by method name for fast signature checks.
	ifacesByMethod := map[string][]*types.Interface{}
	for _, key := range slices.Sorted(maps.Keys(observedIfacesMap)) {
		for _, iface := range observedIfacesMap[key] {
			for i := range iface.NumMethods() {
				mName := iface.Method(i).Name()
				ifacesByMethod[mName] = append(ifacesByMethod[mName], iface)
			}
		}
	}

	// 2. Global declaration-level BFS across all internal packages from external roots.
	reachable := map[internalNodeID]bool{}
	var queue []internalNodeID
	enqueue := func(id internalNodeID) {
		if id.pkg != "" && id.key != "" && !reachable[id] {
			reachable[id] = true
			queue = append(queue, id)
		}
	}
	for root := range externalRoots {
		enqueue(root)
	}
	for pkg := range externallyImportedPkgs {
		enqueue(internalNodeID{pkg: pkg, key: "init"})
	}

	drain := func() {
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]

			// When a receiver type becomes reachable, enqueue any methods on it
			// that satisfy a real interface signature or are invoked by syntax-only callers.
			if methods := methodsByRecv[cur]; len(methods) > 0 {
				recvType := namedTypeByNode[cur]
				var candidateRecvs []types.Type
				if recvType != nil && !containsTypeParam(recvType) {
					candidateRecvs = []types.Type{recvType}
				} else if len(instantiatedRecvTypes[cur]) > 0 {
					candidateRecvs = instantiatedRecvTypes[cur]
				} else if named, ok := types.Unalias(recvType).(*types.Named); ok && named.TypeParams().Len() > 0 {
					anyType := types.Universe.Lookup("any").Type()
					args := make([]types.Type, named.TypeParams().Len())
					for i := range args {
						args[i] = anyType
					}
					if inst, err := types.Instantiate(nil, named, args, true); err == nil {
						candidateRecvs = []types.Type{inst}
					}
				}
				extMethods := externalMethodNames[cur.pkg]
				for _, m := range methods {
					if extMethods[m.methodName] {
						enqueue(internalNodeID{pkg: m.pkg, key: m.key})
						continue
					}
					if len(candidateRecvs) == 0 {
						continue
					}
					matched := false
					for _, cand := range candidateRecvs {
						ptrCand := types.NewPointer(cand)
						for _, iface := range ifacesByMethod[m.methodName] {
							if types.Implements(cand, iface) || types.Implements(ptrCand, iface) {
								enqueue(internalNodeID{pkg: m.pkg, key: m.key})
								matched = true
								break
							}
						}
						if matched {
							break
						}
					}
				}
			}

			for dst := range edges[cur] {
				enqueue(dst)
			}
		}
	}
	drain()
	collect := func(decls []internalSymbol) unusedSymbols {
		unused := unusedSymbols{map[string]int{}, map[string][]string{}}
		for _, d := range decls {
			if reachable[internalNodeID{d.pkg, d.key}] {
				continue
			}
			unused.counts[d.pkg]++
			unused.details[d.pkg] = append(unused.details[d.pkg], fmt.Sprintf("%s %s", posLabel(fset, d.relPath, d.pos), d.display))
		}
		return unused
	}
	// Freeze the external result before expanding the roots. A private
	// helper used by an unused export belongs to that export's diagnostic.
	unusedExports := collect(exports)
	for _, root := range packageRoots {
		enqueue(root)
	}
	drain()
	return unusedExports, collect(privateFuncs)
}

func recordSyntaxCallerRefs(
	file *ast.File,
	callerPkg string,
	addRoot func(pkg, key string),
	externalMethodNames map[string]map[string]bool,
	pkgImported map[string]bool,
) {
	if file == nil {
		return
	}
	aliasToPkg := map[string]string{}
	otherImportAliases := map[string]bool{}
	var importedTargets []string
	for alias, imp := range fileImports(file) {
		if targetPkg, ok := isInternalLibraryImportPath(imp); ok && targetPkg != callerPkg {
			aliasToPkg[alias] = targetPkg
			importedTargets = append(importedTargets, targetPkg)
			pkgImported[targetPkg] = true
		} else if alias != "." && alias != "_" {
			otherImportAliases[alias] = true
		}
	}
	if len(importedTargets) == 0 {
		return
	}
	for n := range ast.Preorder(file) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !sel.Sel.IsExported() {
			continue
		}
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
			if targetPkg, ok := aliasToPkg[id.Name]; ok {
				addRoot(targetPkg, sel.Sel.Name)
				continue
			}
			if otherImportAliases[id.Name] {
				continue
			}
		}
		for _, targetPkg := range importedTargets {
			if externalMethodNames[targetPkg] == nil {
				externalMethodNames[targetPkg] = map[string]bool{}
			}
			externalMethodNames[targetPkg][sel.Sel.Name] = true
		}
	}
}

// TestInternalUnusedExports cross-references exported symbols declared in
// internal/uikernel/* and internal/uishared/* against all non-test production
// code in the repository and ratchets unreachable/unused exports per package.
func TestInternalUnusedExports(t *testing.T) {
	root := repoRoot(t)
	fset := productionFileSet(t)
	prod := productionFiles(t)

	repoFiles, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	extra := map[string]*ast.File{}
	extraFset := token.NewFileSet()
	for _, rel := range repoFiles {
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			continue
		}
		if _, already := prod[rel]; already {
			continue
		}
		if strings.HasPrefix(rel, "internal/internaltest/") {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(full)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Errorf("read %s: %v", rel, err)
			continue
		}
		if !bytes.Contains(data, []byte("internal/uikernel/")) && !bytes.Contains(data, []byte("internal/uishared/")) {
			continue
		}
		f, err := parser.ParseFile(extraFset, full, data, parser.SkipObjectResolution)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			continue
		}
		extra[rel] = f
	}

	exports, private := scanInternalReachability(fset, prod, extra)
	checkCountRatchet(t, ruleInternalUnusedExports, exports.counts, exports.details)
	t.Run("unexported", func(t *testing.T) {
		checkCountRatchet(t, ruleInternalUnusedFunctions, private.counts, private.details)
	})
}

func TestCollectObservedInterfacesPreservesDistinctPackageIdentities(t *testing.T) {
	makeReaderIface := func() (*types.Interface, *types.Named) {
		pkg := types.NewPackage("example.com/theme", "theme")
		tokObj := types.NewTypeName(token.NoPos, pkg, "Tokens", nil)
		tokNamed := types.NewNamed(tokObj, types.NewStruct(nil, nil), nil)
		tokPtr := types.NewPointer(tokNamed)
		ret := types.NewTuple(types.NewVar(token.NoPos, nil, "", tokPtr))
		getFn := types.NewFunc(token.NoPos, nil, "Get", types.NewSignatureType(nil, nil, nil, nil, ret, false))
		peekFn := types.NewFunc(token.NoPos, nil, "Peek", types.NewSignatureType(nil, nil, nil, nil, ret, false))
		iface := types.NewInterfaceType([]*types.Func{getFn, peekFn}, nil)
		iface.Complete()
		return iface, tokNamed
	}

	checkedIface, _ := makeReaderIface()
	importedIface, importedTokens := makeReaderIface()
	if checkedIface.String() != importedIface.String() {
		t.Fatalf("expected matching String() keys: %q vs %q", checkedIface.String(), importedIface.String())
	}
	if types.Identical(checkedIface, importedIface) {
		t.Fatal("expected distinct package instances to be non-identical")
	}

	observed := map[string][]*types.Interface{}
	seen := map[types.Type]bool{}
	collectObservedInterfaces(checkedIface, seen, observed)
	collectObservedInterfaces(importedIface, seen, observed)

	got := observed[checkedIface.String()]
	if len(got) != 2 {
		t.Fatalf("expected both package-distinct interfaces retained, got %d", len(got))
	}

	implPkg := types.NewPackage("example.com/paintutil", "paintutil")
	scopedObj := types.NewTypeName(token.NoPos, implPkg, "ScopedTokens", nil)
	scoped := types.NewNamed(scopedObj, types.NewStruct(nil, nil), nil)
	ret := types.NewTuple(types.NewVar(token.NoPos, nil, "", types.NewPointer(importedTokens)))
	recv := types.NewVar(token.NoPos, implPkg, "r", scoped)
	scoped.AddMethod(types.NewFunc(token.NoPos, implPkg, "Get", types.NewSignatureType(recv, nil, nil, nil, ret, false)))
	scoped.AddMethod(types.NewFunc(token.NoPos, implPkg, "Peek", types.NewSignatureType(recv, nil, nil, nil, ret, false)))

	matched := false
	for _, iface := range got {
		if types.Implements(scoped, iface) {
			matched = true
			break
		}
	}
	if !matched {
		t.Fatal("ScopedTokens failed to match any retained interface instance")
	}
}

func TestScanInternalUnusedExportsGenericReceiverIdentity(t *testing.T) {
	const boxSrc = `package boxcore

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }
`
	const callerOrderA = `package demo

import "` + modulePath + `/internal/uikernel/boxcore"

func UseFirst() any {
	type Token struct{}
	var b boxcore.Box[Token]
	return b
}

func UseSecond() any {
	type Token struct{}
	type getter interface{ Get() Token }
	var g getter = boxcore.Box[Token]{}
	return g
}
`
	const callerOrderB = `package demo

import "` + modulePath + `/internal/uikernel/boxcore"

func UseFirst() any {
	type Token struct{}
	type getter interface{ Get() Token }
	var g getter = boxcore.Box[Token]{}
	return g
}

func UseSecond() any {
	type Token struct{}
	var b boxcore.Box[Token]
	return b
}
`
	for _, tc := range []struct {
		name      string
		callerSrc string
	}{
		{name: "interface_second", callerSrc: callerOrderA},
		{name: "interface_first", callerSrc: callerOrderB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			boxFile, err := parser.ParseFile(fset, "internal/uikernel/boxcore/box.go", boxSrc, 0)
			if err != nil {
				t.Fatal(err)
			}
			boxInfo := newTypeInfo()
			boxPkg, err := (&types.Config{}).Check(modulePath+"/internal/uikernel/boxcore", fset, []*ast.File{boxFile}, boxInfo)
			if err != nil {
				t.Fatal(err)
			}
			callerFile, err := parser.ParseFile(fset, "ui/demo/demo.go", tc.callerSrc, 0)
			if err != nil {
				t.Fatal(err)
			}
			callerInfo := newTypeInfo()
			imp := fixturePkgImporter{pkgs: map[string]*types.Package{
				modulePath + "/internal/uikernel/boxcore": boxPkg,
			}}
			if _, err := (&types.Config{Importer: imp}).Check(modulePath+"/ui/demo", fset, []*ast.File{callerFile}, callerInfo); err != nil {
				t.Fatal(err)
			}
			typedFiles := map[string]productionFile{
				"internal/uikernel/boxcore/box.go": newProductionFile(boxFile, boxInfo),
				"ui/demo/demo.go":                  newProductionFile(callerFile, callerInfo),
			}
			for range 10 {
				counts, details := scanInternalUnusedExports(fset, typedFiles, nil)
				if counts["internal/uikernel/boxcore"] != 0 {
					t.Fatalf("unexpected unused export in boxcore: %v", details["internal/uikernel/boxcore"])
				}
			}
		})
	}
}

type fixturePkgImporter struct {
	pkgs map[string]*types.Package
}

func (i fixturePkgImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := i.pkgs[path]; ok {
		return pkg, nil
	}
	return nil, fmt.Errorf("unexpected import %q", path)
}

func TestInternalPrivateReachability(t *testing.T) {
	const pkg = "internal/uishared/fixture"
	const file = pkg + "/sample.go"
	const src = `package fixture
type item struct{}
func (item) live(){}
func (item) dead(){cycle()}
func cycle(){item{}.dead()}
func Exported(){item{}.live()}
func init(){initialize()}
func initialize(){}
func seed()int{return 0}
var _=seed()
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	if _, err := (&types.Config{}).Check(modulePath+"/"+pkg, fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	exports, private := scanInternalReachability(fset, map[string]productionFile{file: newProductionFile(f, info)}, nil)
	got := strings.Join(private.details[pkg], " ")
	if exports.counts[pkg] != 1 || private.counts[pkg] != 2 || !strings.Contains(got, "item.dead") || !strings.Contains(got, "cycle") {
		t.Fatalf("unused exports %v, private %v", exports.details, private.details)
	}
}

func TestInternalUnexportedReceiverExportedMethods(t *testing.T) {
	const pkg = "internal/uishared/fixture"
	const file = pkg + "/sample.go"
	const src = `package fixture

type ghost struct{}

func (ghost) Dead() { deadHelper() }

func deadHelper() {}

type liveReader struct{}

func (liveReader) String() string { return "ok" }

func Exported() any { return liveReader{} }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	if _, err := (&types.Config{}).Check(modulePath+"/"+pkg, fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	_, private := scanInternalReachability(fset, map[string]productionFile{file: newProductionFile(f, info)}, nil)
	got := strings.Join(private.details[pkg], " ")
	if private.counts[pkg] != 2 || !strings.Contains(got, "ghost.Dead") || !strings.Contains(got, "deadHelper") {
		t.Fatalf("private unused = %v, want ghost.Dead and deadHelper (and not liveReader.String)", private.details)
	}
	if strings.Contains(got, "liveReader.String") {
		t.Fatalf("interface-satisfying method liveReader.String falsely flagged: %v", private.details)
	}
}

func TestCollectObservedInterfacesSelfReturningGeneric(t *testing.T) {
	const pkg = "internal/uishared/chainfixture"
	const file = pkg + "/chain.go"
	const src = `package chainfixture

type Chain[T any] interface {
	Next() Chain[T]
}

type RingA[T any] interface {
	B() RingB[T]
}

type RingB[T any] interface {
	A() RingA[T]
}

type node struct{}
func (node) Next() Chain[any] { return node{} }

func Exported() (Chain[int], RingA[string], any) {
	var c Chain[int]
	var r RingA[string]
	return c, r, node{}
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	if _, err := (&types.Config{}).Check(modulePath+"/"+pkg, fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	_, private := scanInternalReachability(fset, map[string]productionFile{file: newProductionFile(f, info)}, nil)
	if private.counts[pkg] != 0 {
		t.Fatalf("expected node.Next to stay reachable via Chain[any], got unused=%v", private.details)
	}
}
