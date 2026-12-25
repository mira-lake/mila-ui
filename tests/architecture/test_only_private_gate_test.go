package architecture_test

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const ruleTestOnlyPrivateDecls = "test_only_private_decls"

type privateDeclSymbol struct {
	pkg          string
	key          string
	kind         string // "func", "method", "type"
	receiverType string
	methodName   string
	pos          token.Pos
	relPath      string
}

type whiteBoxTestFile struct {
	relPath string
	file    *ast.File
}

type whiteBoxTestRoots struct {
	byKey map[string][]string // decl key -> referencing white-box test files
	info  *types.Info
}

var loadTestingExports = sync.OnceValues(func() (map[string]string, error) {
	index, err := readPackageIndex(exec.Command("go", "list", "-deps", "-export", "-json", "testing"))
	if err != nil {
		return nil, err
	}
	return index.exports, nil
})

func discoverWhiteBoxTestFiles(fset *token.FileSet, root, pkgRel, pkgName string) ([]whiteBoxTestFile, error) {
	var dirs []string
	dirs = append(dirs, filepath.Join(root, filepath.FromSlash(pkgRel)))
	if ns, rest, ok := trimPublicRelPath(pkgRel); ok {
		if ns == "ui" {
			dirs = append(dirs, filepath.Join(root, "tests", filepath.FromSlash(rest), "testdata", "private"))
		} else {
			dirs = append(dirs, filepath.Join(root, "tests", ns, filepath.FromSlash(rest), "testdata", "private"))
		}
	}

	bctx := build.Default
	var out []whiteBoxTestFile
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			match, err := bctx.MatchFile(dir, entry.Name())
			if err != nil {
				return nil, fmt.Errorf("match build tags %s/%s: %w", dir, entry.Name(), err)
			}
			if !match {
				continue
			}
			full := filepath.Join(dir, entry.Name())
			file, err := parser.ParseFile(fset, full, nil, 0)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", full, err)
			}
			if file.Name == nil || file.Name.Name != pkgName {
				continue
			}
			rel, err := filepath.Rel(root, full)
			if err != nil {
				rel = full
			}
			out = append(out, whiteBoxTestFile{
				relPath: filepath.ToSlash(rel),
				file:    file,
			})
		}
	}
	return out, nil
}

func loadExportsForTestFiles(baseExports map[string]string, testFilesByPkg map[string][]whiteBoxTestFile) (map[string]string, error) {
	missingSet := map[string]bool{}
	for pkgRel, files := range testFilesByPkg {
		selfImport := modulePath + "/" + pkgRel
		for _, tf := range files {
			for _, imp := range fileImports(tf.file) {
				if imp == "" || imp == "C" || imp == "unsafe" || imp == selfImport {
					continue
				}
				if _, ok := baseExports[imp]; !ok {
					missingSet[imp] = true
				}
			}
		}
	}
	if len(missingSet) == 0 {
		return baseExports, nil
	}
	args := append([]string{"list", "-deps", "-export", "-json"}, slices.Sorted(maps.Keys(missingSet))...)
	extra, err := readPackageIndex(exec.Command("go", args...))
	if err != nil {
		return nil, err
	}
	merged := maps.Clone(baseExports)
	maps.Copy(merged, extra.exports)
	return merged, nil
}

func samePkgObjectKey(pkg *types.Package, obj types.Object) (string, bool) {
	if obj == nil || pkg == nil {
		return "", false
	}
	if fn, ok := obj.(*types.Func); ok {
		fn = fn.Origin()
		if fn.Pkg() != pkg {
			return "", false
		}
		if recv := fn.Signature().Recv(); recv != nil {
			recvName := namedReceiverName(recv.Type())
			if recvName == "" {
				return "", false
			}
			return recvName + "." + fn.Name(), true
		}
		return fn.Name(), true
	}
	if tn, ok := obj.(*types.TypeName); ok {
		if named, ok := tn.Type().(*types.Named); ok && named.Origin() != nil && named.Origin().Obj() != nil {
			tn = named.Origin().Obj()
		} else if alias, ok := tn.Type().(*types.Alias); ok && alias.Origin() != nil && alias.Origin().Obj() != nil {
			tn = alias.Origin().Obj()
		}
		if tn.Pkg() != pkg || tn.Parent() != pkg.Scope() {
			return "", false
		}
		return tn.Name(), true
	}
	if obj.Pkg() != pkg {
		return "", false
	}
	if v, ok := obj.(*types.Var); ok && v.IsField() {
		return "", false
	}
	if obj.Parent() != pkg.Scope() {
		return "", false
	}
	return obj.Name(), true
}

func bindWhiteBoxTestRoots(
	fset *token.FileSet,
	pkgRel string,
	pkgFiles map[string]productionFile,
	testFiles []whiteBoxTestFile,
	imp types.Importer,
) (whiteBoxTestRoots, error) {
	if len(testFiles) == 0 {
		return whiteBoxTestRoots{}, nil
	}
	var prodAST []*ast.File
	for _, rel := range slices.Sorted(maps.Keys(pkgFiles)) {
		pf := pkgFiles[rel]
		if pf.file != nil && pf.info != nil {
			prodAST = append(prodAST, pf.file)
		}
	}
	if len(prodAST) == 0 {
		return whiteBoxTestRoots{}, nil
	}
	allFiles := make([]*ast.File, 0, len(prodAST)+len(testFiles))
	allFiles = append(allFiles, prodAST...)
	for _, tf := range testFiles {
		allFiles = append(allFiles, tf.file)
	}
	info := newTypeInfo()
	pkg, err := (&types.Config{Importer: imp}).Check(modulePath+"/"+pkgRel, fset, allFiles, info)
	if err != nil {
		return whiteBoxTestRoots{}, fmt.Errorf("typecheck white-box tests for %s: %w", pkgRel, err)
	}

	roots := whiteBoxTestRoots{
		byKey: map[string][]string{},
		info:  info,
	}
	addRef := func(key, relPath string) {
		if key == "" {
			return
		}
		if !slices.Contains(roots.byKey[key], relPath) {
			roots.byKey[key] = append(roots.byKey[key], relPath)
		}
	}
	for _, tf := range testFiles {
		seenType := map[types.Type]bool{}
		for n := range ast.Preorder(tf.file) {
			if expr, ok := n.(ast.Expr); ok {
				if tv, hasT := info.Types[expr]; hasT && tv.Type != nil {
					collectNamedTypesInType(tv.Type, seenType, func(tn *types.TypeName) {
						if k, ok := samePkgObjectKey(pkg, tn); ok {
							addRef(k, tf.relPath)
						}
					})
				}
			}
			switch x := n.(type) {
			case *ast.Ident:
				if obj := info.Uses[x]; obj != nil {
					if k, ok := samePkgObjectKey(pkg, obj); ok {
						addRef(k, tf.relPath)
					}
				}
				if obj := info.Defs[x]; obj != nil {
					collectNamedTypesInType(obj.Type(), seenType, func(tn *types.TypeName) {
						if k, ok := samePkgObjectKey(pkg, tn); ok {
							addRef(k, tf.relPath)
						}
					})
				}
			case *ast.SelectorExpr:
				if sel := info.Selections[x]; sel != nil {
					if k, ok := samePkgObjectKey(pkg, sel.Obj()); ok {
						addRef(k, tf.relPath)
					}
				}
			}
		}
	}
	return roots, nil
}

// collectCrossPackageProdRoots records exported methods on unexported receiver
// types (and any other declarations) referenced by other production packages.
func collectCrossPackageProdRoots(files map[string]productionFile) map[string]map[string]bool {
	roots := map[string]map[string]bool{}
	processed := map[*types.Info]bool{}
	add := func(callerPkg string, obj types.Object) {
		if obj == nil {
			return
		}
		if fn, ok := obj.(*types.Func); ok {
			obj = fn.Origin()
		}
		if obj.Pkg() == nil {
			return
		}
		targetRel, ok := strings.CutPrefix(obj.Pkg().Path(), modulePath+"/")
		if !ok || targetRel == callerPkg {
			return
		}
		key, ok := samePkgObjectKey(obj.Pkg(), obj)
		if !ok {
			return
		}
		if roots[targetRel] == nil {
			roots[targetRel] = map[string]bool{}
		}
		roots[targetRel][key] = true
	}
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		pf := files[rel]
		if pf.info == nil || processed[pf.info] {
			continue
		}
		processed[pf.info] = true
		callerPkg := path.Dir(rel)
		for _, obj := range pf.info.Uses {
			add(callerPkg, obj)
		}
		for _, sel := range pf.info.Selections {
			if sel != nil {
				add(callerPkg, sel.Obj())
			}
		}
	}
	return roots
}

func scanPackageTestOnlyPrivateDecls(
	fset *token.FileSet,
	pkgRel string,
	pkgFiles map[string]productionFile,
	testRoots whiteBoxTestRoots,
	externalProdRoots map[string]bool,
) []string {
	if len(testRoots.byKey) == 0 {
		return nil
	}

	var targetPkg *types.Package
	var typedRels, inactiveRels []string
	for _, rel := range slices.Sorted(maps.Keys(pkgFiles)) {
		pf := pkgFiles[rel]
		if pf.file == nil {
			continue
		}
		if pf.info == nil {
			inactiveRels = append(inactiveRels, rel)
			continue
		}
		typedRels = append(typedRels, rel)
		if targetPkg == nil {
			for _, obj := range pf.info.Defs {
				if obj != nil && obj.Pkg() != nil {
					targetPkg = obj.Pkg()
					break
				}
			}
		}
	}
	if targetPkg == nil || len(typedRels) == 0 {
		return nil
	}

	observedIfacesMap := map[string][]*types.Interface{}
	for _, iface := range standardBuiltinInterfaces() {
		key := iface.String()
		observedIfacesMap[key] = append(observedIfacesMap[key], iface)
	}
	ifaceCollector := newObservedInterfaceCollector(observedIfacesMap)
	instantiatedRecvTypes := map[string][]types.Type{}
	seenInstRecv := map[string]map[string][]*types.Named{}

	recordInstRecv := func(t types.Type) {
		t = types.Unalias(t)
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		named, ok := t.(*types.Named)
		if !ok || named.TypeArgs().Len() == 0 || containsTypeParam(named) {
			return
		}
		orig := named.Origin()
		if orig == nil || orig.Obj() == nil || orig.Obj().Pkg() != targetPkg {
			return
		}
		key := orig.Obj().Name()
		if seenInstRecv[key] == nil {
			seenInstRecv[key] = map[string][]*types.Named{}
		}
		sig := named.String()
		for _, prev := range seenInstRecv[key][sig] {
			if types.Identical(prev, named) {
				return
			}
		}
		seenInstRecv[key][sig] = append(seenInstRecv[key][sig], named)
		instantiatedRecvTypes[key] = append(instantiatedRecvTypes[key], named)
	}

	processedInfo := map[*types.Info]bool{}
	for _, rel := range typedRels {
		info := pkgFiles[rel].info
		if processedInfo[info] {
			continue
		}
		processedInfo[info] = true
		for _, tv := range info.Types {
			if tv.Type != nil {
				ifaceCollector.collect(tv.Type)
				recordInstRecv(tv.Type)
			}
		}
	}

	ifacesByMethod := map[string][]*types.Interface{}
	for _, key := range slices.Sorted(maps.Keys(observedIfacesMap)) {
		for _, iface := range observedIfacesMap[key] {
			for i := range iface.NumMethods() {
				mName := iface.Method(i).Name()
				ifacesByMethod[mName] = append(ifacesByMethod[mName], iface)
			}
		}
	}

	var candidates []privateDeclSymbol
	methodsByRecv := map[string][]privateDeclSymbol{}
	namedTypeByKey := map[string]types.Type{}
	edges := map[string]map[string]bool{}
	prodRoots := map[string]bool{"init": true, "main": true}
	for k := range externalProdRoots {
		prodRoots[k] = true
	}

	addEdge := func(src, dst string) {
		if src == "" || dst == "" || src == dst {
			return
		}
		if edges[src] == nil {
			edges[src] = map[string]bool{}
		}
		edges[src][dst] = true
	}

	recordNodeEdges := func(pf productionFile, node ast.Node, keys []string) {
		refs := map[string]bool{}
		declSeenType := map[types.Type]bool{}
		for n := range ast.Preorder(node) {
			if expr, ok := n.(ast.Expr); ok {
				if tv, hasT := pf.info.Types[expr]; hasT && tv.Type != nil {
					collectNamedTypesInType(tv.Type, declSeenType, func(tn *types.TypeName) {
						if k, ok := samePkgObjectKey(targetPkg, tn); ok {
							refs[k] = true
						}
					})
				}
			}
			switch x := n.(type) {
			case *ast.Ident:
				if obj := pf.info.Uses[x]; obj != nil {
					if k, ok := samePkgObjectKey(targetPkg, obj); ok {
						refs[k] = true
					}
				}
				if obj := pf.info.Defs[x]; obj != nil {
					collectNamedTypesInType(obj.Type(), declSeenType, func(tn *types.TypeName) {
						if k, ok := samePkgObjectKey(targetPkg, tn); ok {
							refs[k] = true
						}
					})
				}
			case *ast.SelectorExpr:
				if sel := pf.info.Selections[x]; sel != nil {
					if k, ok := samePkgObjectKey(targetPkg, sel.Obj()); ok {
						refs[k] = true
					}
				}
			}
		}
		for _, src := range keys {
			if dot := strings.IndexByte(src, '.'); dot > 0 {
				addEdge(src, src[:dot])
			}
			for dst := range refs {
				addEdge(src, dst)
			}
		}
	}

	for _, rel := range typedRels {
		pf := pkgFiles[rel]
		for _, decl := range pf.file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name == nil || s.Name.Name == "_" {
							continue
						}
						name := s.Name.Name
						if obj := pf.info.Defs[s.Name]; obj != nil && obj.Type() != nil {
							namedTypeByKey[name] = obj.Type()
							if s.Name.IsExported() {
								prodRoots[name] = true
								for _, mset := range []*types.MethodSet{
									types.NewMethodSet(obj.Type()),
									types.NewMethodSet(types.NewPointer(obj.Type())),
								} {
									for i := range mset.Len() {
										fn, ok := mset.At(i).Obj().(*types.Func)
										if ok && fn.Exported() {
											if mk, ok := samePkgObjectKey(targetPkg, fn); ok {
												prodRoots[mk] = true
											}
										}
									}
								}
							}
						}
						if !s.Name.IsExported() {
							candidates = append(candidates, privateDeclSymbol{
								pkg:     pkgRel,
								key:     name,
								kind:    "type",
								pos:     s.Name.Pos(),
								relPath: rel,
							})
						}
						recordNodeEdges(pf, s, []string{name})
					case *ast.ValueSpec:
						var keys []string
						for _, id := range s.Names {
							if id.Name == "_" {
								continue
							}
							keys = append(keys, id.Name)
							if id.IsExported() {
								prodRoots[id.Name] = true
							}
						}
						if d.Tok == token.VAR && len(s.Values) > 0 {
							keys = append(keys, "init")
						}
						if len(keys) > 0 {
							recordNodeEdges(pf, s, keys)
						}
					}
				}
			case *ast.FuncDecl:
				if d.Name == nil || d.Name.Name == "_" {
					continue
				}
				if d.Recv == nil {
					name := d.Name.Name
					if name == "init" {
						recordNodeEdges(pf, d, []string{"init"})
						continue
					}
					if d.Name.IsExported() {
						prodRoots[name] = true
					} else {
						candidates = append(candidates, privateDeclSymbol{
							pkg:     pkgRel,
							key:     name,
							kind:    "func",
							pos:     d.Name.Pos(),
							relPath: rel,
						})
					}
					recordNodeEdges(pf, d, []string{name})
					continue
				}
				var recvName string
				if fn, ok := pf.info.Defs[d.Name].(*types.Func); ok && fn.Signature().Recv() != nil {
					recvName = namedReceiverName(fn.Signature().Recv().Type())
				}
				if recvName == "" && len(d.Recv.List) > 0 {
					recvName = embeddedTypeName(d.Recv.List[0].Type)
				}
				if recvName == "" {
					continue
				}
				key := recvName + "." + d.Name.Name
				if d.Name.IsExported() && token.IsExported(recvName) {
					prodRoots[key] = true
				} else {
					sym := privateDeclSymbol{
						pkg:          pkgRel,
						key:          key,
						kind:         "method",
						receiverType: recvName,
						methodName:   d.Name.Name,
						pos:          d.Name.Pos(),
						relPath:      rel,
					}
					candidates = append(candidates, sym)
					methodsByRecv[recvName] = append(methodsByRecv[recvName], sym)
				}
				recordNodeEdges(pf, d, []string{key})
			}
		}
	}

	if len(inactiveRels) > 0 {
		inactiveIdents := map[string]bool{}
		inactiveSels := map[string]bool{}
		for _, rel := range inactiveRels {
			f := pkgFiles[rel].file
			for n := range ast.Preorder(f) {
				switch x := n.(type) {
				case *ast.Ident:
					inactiveIdents[x.Name] = true
				case *ast.SelectorExpr:
					if x.Sel != nil {
						inactiveSels[x.Sel.Name] = true
					}
				}
			}
		}
		for _, sym := range candidates {
			if sym.kind == "method" {
				if inactiveSels[sym.methodName] {
					prodRoots[sym.key] = true
				}
			} else if inactiveIdents[sym.key] {
				prodRoots[sym.key] = true
			}
		}
	}

	expandRecvMethods := func(recvKey string, ifaces map[string][]*types.Interface, enqueue func(string)) {
		methods := methodsByRecv[recvKey]
		if len(methods) == 0 {
			return
		}
		recvType := namedTypeByKey[recvKey]
		var candidateRecvs []types.Type
		if recvType != nil && !containsTypeParam(recvType) {
			candidateRecvs = []types.Type{recvType}
		} else if len(instantiatedRecvTypes[recvKey]) > 0 {
			candidateRecvs = instantiatedRecvTypes[recvKey]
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
		if len(candidateRecvs) == 0 {
			return
		}
		for _, m := range methods {
			matched := false
			for _, cand := range candidateRecvs {
				ptrCand := types.NewPointer(cand)
				for _, iface := range ifaces[m.methodName] {
					if types.Implements(cand, iface) || types.Implements(ptrCand, iface) {
						enqueue(m.key)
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

	prodReachable := map[string]bool{}
	var queue []string
	enqueueProd := func(key string) {
		if key != "" && !prodReachable[key] {
			prodReachable[key] = true
			queue = append(queue, key)
		}
	}
	for root := range prodRoots {
		enqueueProd(root)
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		expandRecvMethods(cur, ifacesByMethod, enqueueProd)
		for dst := range edges[cur] {
			enqueueProd(dst)
		}
	}

	testIfacesByMethod := ifacesByMethod
	if testRoots.info != nil {
		testIfacesMap := map[string][]*types.Interface{}
		for k, list := range observedIfacesMap {
			testIfacesMap[k] = slices.Clone(list)
		}
		testCollector := newObservedInterfaceCollector(testIfacesMap)
		for _, tv := range testRoots.info.Types {
			if tv.Type != nil {
				testCollector.collect(tv.Type)
			}
		}
		testIfacesByMethod = map[string][]*types.Interface{}
		for _, key := range slices.Sorted(maps.Keys(testIfacesMap)) {
			for _, iface := range testIfacesMap[key] {
				for i := range iface.NumMethods() {
					mName := iface.Method(i).Name()
					testIfacesByMethod[mName] = append(testIfacesByMethod[mName], iface)
				}
			}
		}
	}

	testReachable := map[string]string{}
	var testQueue []string
	enqueueTest := func(key, source string) {
		if key == "" || prodReachable[key] {
			return
		}
		if _, exists := testReachable[key]; exists {
			return
		}
		testReachable[key] = source
		testQueue = append(testQueue, key)
	}
	for _, sym := range candidates {
		if prodReachable[sym.key] {
			continue
		}
		if files := testRoots.byKey[sym.key]; len(files) > 0 {
			enqueueTest(sym.key, files[0])
		}
	}
	for len(testQueue) > 0 {
		cur := testQueue[0]
		testQueue = testQueue[1:]
		src := testReachable[cur]
		expandRecvMethods(cur, testIfacesByMethod, func(k string) { enqueueTest(k, src) })
		for dst := range edges[cur] {
			enqueueTest(dst, src)
		}
	}

	var hits []string
	for _, sym := range candidates {
		if prodReachable[sym.key] {
			continue
		}
		testSrc, ok := testReachable[sym.key]
		if !ok {
			continue
		}
		hits = append(hits, fmt.Sprintf("%s %s %s (only used by %s)", posLabel(fset, sym.relPath, sym.pos), sym.kind, sym.key, testSrc))
	}
	return hits
}

// TestNoTestOnlyPrivateDecls ratchets unexported functions, methods, and types
// declared in non-test Go files that are unreachable from production code and
// referenced only by white-box *_test.go files (including private overlay tests).
func TestNoTestOnlyPrivateDecls(t *testing.T) {
	root := repoRoot(t)
	fset := productionFileSet(t)
	files := productionFiles(t)
	_, baseExports := listGoPackages(t, root)
	crossRoots := collectCrossPackageProdRoots(files)

	byPkg := map[string]map[string]productionFile{}
	pkgNames := map[string]string{}
	for rel, pf := range files {
		pkg := path.Dir(rel)
		if byPkg[pkg] == nil {
			byPkg[pkg] = map[string]productionFile{}
		}
		byPkg[pkg][rel] = pf
		if pf.file != nil && pf.file.Name != nil && pkgNames[pkg] == "" {
			pkgNames[pkg] = pf.file.Name.Name
		}
	}

	testFilesByPkg := map[string][]whiteBoxTestFile{}
	for _, pkg := range slices.Sorted(maps.Keys(byPkg)) {
		pkgName := pkgNames[pkg]
		if pkgName == "" {
			continue
		}
		tfs, err := discoverWhiteBoxTestFiles(fset, root, pkg, pkgName)
		if err != nil {
			t.Fatalf("discover white-box test files for %s: %v", pkg, err)
		}
		if len(tfs) > 0 {
			testFilesByPkg[pkg] = tfs
		}
	}

	mergedExports, err := loadExportsForTestFiles(baseExports, testFilesByPkg)
	if err != nil {
		t.Fatalf("load white-box test import exports: %v", err)
	}
	imp := newExportImporter(fset, mergedExports)

	counts := map[string]int{}
	details := map[string][]string{}
	for _, pkg := range slices.Sorted(maps.Keys(testFilesByPkg)) {
		roots, err := bindWhiteBoxTestRoots(fset, pkg, byPkg[pkg], testFilesByPkg[pkg], imp)
		if err != nil {
			t.Fatalf("bind white-box test roots for %s: %v", pkg, err)
		}
		for _, hit := range scanPackageTestOnlyPrivateDecls(fset, pkg, byPkg[pkg], roots, crossRoots[pkg]) {
			counts[pkg]++
			details[pkg] = append(details[pkg], hit)
		}
	}
	checkCountRatchet(t, ruleTestOnlyPrivateDecls, counts, details)
}

type fixtureChainImporter struct {
	local    map[string]*types.Package
	fallback types.Importer
}

func (i fixtureChainImporter) Import(pkgPath string) (*types.Package, error) {
	if pkg, ok := i.local[pkgPath]; ok {
		return pkg, nil
	}
	if i.fallback != nil {
		return i.fallback.Import(pkgPath)
	}
	return nil, fmt.Errorf("unexpected import %q", pkgPath)
}

func fixtureTestImporter(t *testing.T, fset *token.FileSet, local map[string]*types.Package) types.Importer {
	t.Helper()
	exports, err := loadTestingExports()
	if err != nil {
		t.Fatalf("load testing exports: %v", err)
	}
	return fixtureChainImporter{
		local:    local,
		fallback: newExportImporter(fset, exports),
	}
}

func TestTestOnlyPrivateDeclsFixtures(t *testing.T) {
	const pkg = "ui/fixture"
	const callerPkg = "ui/caller"
	const prodPath = pkg + "/prod.go"
	const inactivePath = pkg + "/prod_js.go"
	const callerPath = callerPkg + "/caller.go"
	const prodSrc = `package fixture

type Public struct {
	embeddedHelper
}

type embeddedHelper struct{}
func (embeddedHelper) Promoted() {}

type liveIfaceImpl struct{}
func (liveIfaceImpl) String() string { return "live" }

type exportedViaReturn struct{}
func (*exportedViaReturn) Read() string { return "ok" }
func Handle() *exportedViaReturn { return &exportedViaReturn{} }

type jsOnlyType struct{}
func jsOnlyHelper() jsOnlyType { return jsOnlyType{} }

type testOnlyStruct struct{ v int }
func (testOnlyStruct) Reset() {}
func testOnlyFunc() int { return testOnlyTransitive() }
func testOnlyTransitive() int { return 1 }

func (Public) testOnlyMethod() {}

func completelyDead() {}

func Exported() any {
	return liveIfaceImpl{}
}
`
	const inactiveSrc = `//go:build js

package fixture

func platformEntry() { _ = jsOnlyHelper() }
`
	const callerSrc = `package caller

import "` + modulePath + `/` + pkg + `"

func Use() string {
	return fixture.Handle().Read()
}
`
	const testSrc = `package fixture

import "testing"

func TestProbe(t *testing.T) {
	var p Public
	p.testOnlyMethod()
	var s testOnlyStruct
	s.Reset()
	_ = testOnlyFunc()
	_ = Handle().Read()
	// Local shadow must not trigger a false positive on completelyDead.
	completelyDead := 1
	_ = completelyDead
}
`
	fset := token.NewFileSet()
	prodFile, err := parser.ParseFile(fset, prodPath, prodSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	inactiveFile, err := parser.ParseFile(fset, inactivePath, inactiveSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	callerFile, err := parser.ParseFile(fset, callerPath, callerSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	testFile, err := parser.ParseFile(fset, pkg+"/prod_test.go", testSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	prodPkg, err := (&types.Config{}).Check(modulePath+"/"+pkg, fset, []*ast.File{prodFile}, info)
	if err != nil {
		t.Fatal(err)
	}
	callerInfo := newTypeInfo()
	imp := fixtureTestImporter(t, fset, map[string]*types.Package{modulePath + "/" + pkg: prodPkg})
	if _, err := (&types.Config{Importer: imp}).Check(modulePath+"/"+callerPkg, fset, []*ast.File{callerFile}, callerInfo); err != nil {
		t.Fatal(err)
	}

	allFiles := map[string]productionFile{
		prodPath:     newProductionFile(prodFile, info),
		inactivePath: {file: inactiveFile},
		callerPath:   newProductionFile(callerFile, callerInfo),
	}
	crossRoots := collectCrossPackageProdRoots(allFiles)

	pkgFiles := map[string]productionFile{
		prodPath:     allFiles[prodPath],
		inactivePath: allFiles[inactivePath],
	}
	roots, err := bindWhiteBoxTestRoots(fset, pkg, pkgFiles, []whiteBoxTestFile{{relPath: pkg + "/prod_test.go", file: testFile}}, imp)
	if err != nil {
		t.Fatal(err)
	}
	hits := scanPackageTestOnlyPrivateDecls(fset, pkg, pkgFiles, roots, crossRoots[pkg])
	joined := strings.Join(hits, "\n")
	for _, want := range []string{
		"type testOnlyStruct",
		"method testOnlyStruct.Reset",
		"func testOnlyFunc",
		"func testOnlyTransitive",
		"method Public.testOnlyMethod",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in hits:\n%s", want, joined)
		}
	}
	for _, forbid := range []string{
		"embeddedHelper",
		"Promoted",
		"liveIfaceImpl",
		"String",
		"exportedViaReturn",
		"Read",
		"jsOnlyType",
		"jsOnlyHelper",
		"completelyDead",
	} {
		if strings.Contains(joined, forbid) {
			t.Errorf("unexpected hit %q in:\n%s", forbid, joined)
		}
	}
}

func TestTestOnlyPrivateDeclsBindingPrecisionFixtures(t *testing.T) {
	const pkg = "ui/precision"
	const prodPath = pkg + "/prod.go"
	const prodSrc = `package precision

type deadItem struct{}
func (deadItem) detail(string) string { return "" }

type deadRecv struct{}
func (deadRecv) tag(int) {}

func ExportedTypes() (deadItem, deadRecv) { return deadItem{}, deadRecv{} }

type otherRecv struct{}
func (otherRecv) tag(int) {}
func ExportedOther() otherRecv { return otherRecv{} }

type exprRecv struct{}
func (exprRecv) hidden(int) {}
func (*exprRecv) hiddenPtr() {}

type box[T any] struct{ v T }
func (box[T]) peek() {}
`
	const testSrc = `package precision

import "testing"

type fieldHolder struct {
	detail func(string) string
}

func TestPrecision(t *testing.T) {
	h := fieldHolder{detail: func(s string) string { return s }}
	_ = h.detail("en")
	ExportedOther().tag(1)
	exprRecv.hidden(exprRecv{}, 1)
	(*exprRecv).hiddenPtr(&exprRecv{})
	box[int].peek(box[int]{})
}
`
	fset := token.NewFileSet()
	prodFile, err := parser.ParseFile(fset, prodPath, prodSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	testFile, err := parser.ParseFile(fset, pkg+"/prod_test.go", testSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	if _, err := (&types.Config{}).Check(modulePath+"/"+pkg, fset, []*ast.File{prodFile}, info); err != nil {
		t.Fatal(err)
	}
	pkgFiles := map[string]productionFile{prodPath: newProductionFile(prodFile, info)}
	imp := fixtureTestImporter(t, fset, nil)
	roots, err := bindWhiteBoxTestRoots(fset, pkg, pkgFiles, []whiteBoxTestFile{{relPath: pkg + "/prod_test.go", file: testFile}}, imp)
	if err != nil {
		t.Fatal(err)
	}
	hits := scanPackageTestOnlyPrivateDecls(fset, pkg, pkgFiles, roots, nil)
	joined := strings.Join(hits, "\n")
	for _, want := range []string{
		"type exprRecv",
		"method exprRecv.hidden",
		"method exprRecv.hiddenPtr",
		"type box",
		"method box.peek",
		"method otherRecv.tag",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in hits:\n%s", want, joined)
		}
	}
	for _, forbid := range []string{
		"deadItem.detail",
		"deadRecv.tag",
	} {
		if strings.Contains(joined, forbid) {
			t.Errorf("unexpected hit %q in:\n%s", forbid, joined)
		}
	}
}
