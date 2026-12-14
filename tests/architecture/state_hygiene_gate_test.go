package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
)

const nativeEditorPath = mygoUIImportPath + "/editor"

func nativeEditorParameter(f productionFile, e ast.Expr) bool {
	if f.info != nil {
		typ := f.info.TypeOf(e)
		if typ == nil {
			return false
		}
		ptr, ok := types.Unalias(typ).(*types.Pointer)
		return ok && (namedType(ptr.Elem(), nativeEditorPath, "State") || namedType(ptr.Elem(), nativeEditorPath, "DiffState"))
	}
	ptr, ok := syntaxDeclType(e).(*ast.StarExpr)
	if !ok {
		return false
	}
	switch syntaxImportMember(ptr.X, f.importNames(), nativeEditorPath) {
	case "State", "DiffState":
		return true
	}
	return false
}

type editorFieldKey struct {
	owner any
	name  string
}

func hasReturnBetween(stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		found := false
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				found = true
			}
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

// A return in any enclosing block can bypass a restore registered after
// the write. Check only the statements that follow the write on that path.
func returnsBeforeRestore(write ast.Stmt, parents []ast.Node, common *ast.BlockStmt, restoreIndex int) bool {
	child := ast.Node(write)
	for i := len(parents) - 1; i >= 0; i-- {
		parent := parents[i]
		if block, ok := parent.(*ast.BlockStmt); ok {
			for j, stmt := range block.List {
				if stmt != child {
					continue
				}
				if block == common {
					return j < restoreIndex && hasReturnBetween(block.List[j+1:restoreIndex])
				}
				if hasReturnBetween(block.List[j+1:]) {
					return true
				}
				break
			}
		}
		child = parent
	}
	return false
}

func callerEditorWrites(f productionFile, fn *ast.FuncDecl) []string {
	if fn.Body == nil {
		return nil
	}
	owners := map[any]bool{}
	for _, p := range fn.Type.Params.List {
		if nativeEditorParameter(f, p.Type) {
			for _, id := range p.Names {
				if key := gateBinding(f, id); key != nil {
					owners[key] = true
				}
			}
		}
	}
	if len(owners) == 0 {
		return nil
	}
	gatePairs(fn.Body, func(lhs, rhs ast.Expr) {
		if id, ok := lhs.(*ast.Ident); ok && f.info != nil && f.info.Defs[id] == nil {
			return
		}
		if owners[gateBinding(f, rhs)] {
			if key := gateBinding(f, lhs); key != nil {
				owners[key] = true
			}
		}
	})
	field := func(e ast.Expr) editorFieldKey {
		for s, ok := ast.Unparen(e).(*ast.SelectorExpr); ok; s, ok = ast.Unparen(s.X).(*ast.SelectorExpr) {
			owner := gateBinding(f, s.X)
			if !owners[owner] {
				continue
			}
			switch s.Sel.Name {
			case "RenderFindBar", "RenderGoToLine", "RenderHunkActions", "RenderSeparator", "Font":
				return editorFieldKey{owner, s.Sel.Name}
			}
		}
		return editorFieldKey{}
	}
	type savedValue struct {
		key editorFieldKey
		pos token.Pos
	}
	saved := map[any]savedValue{}
	gatePairs(fn.Body, func(lhs, rhs ast.Expr) {
		if id := gateBinding(f, lhs); id != nil {
			saved[id] = savedValue{field(rhs), lhs.Pos()}
		}
	})
	type write struct {
		target  editorFieldKey
		node    *ast.AssignStmt
		rhs     ast.Expr
		parents []ast.Node
	}
	var writes []write
	ast.PreorderStack(fn.Body, nil, func(n ast.Node, parents []ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range a.Lhs {
			if key := field(lhs); key.owner != nil {
				var rhs ast.Expr
				if len(a.Lhs) == len(a.Rhs) {
					rhs = a.Rhs[i]
				}
				writes = append(writes, write{key, a, rhs, slices.Clone(parents)})
			}
		}
		return true
	})
	oldValue := func(w, restore write) bool {
		if old := saved[gateBinding(f, restore.rhs)]; old.key == w.target && old.pos < w.node.Pos() {
			return true
		}
		if id, ok := ast.Unparen(restore.rhs).(*ast.Ident); ok && id.Name == "nil" {
			for _, par := range w.parents {
				if guard, ok := par.(*ast.IfStmt); ok {
					target, op := nilCondition(guard.Cond, f)
					if op == token.EQL && field(target) == w.target && guard.Body.Pos() < w.node.Pos() && w.node.End() <= guard.Body.End() {
						return true
					}
				}
			}
		}
		return false
	}
	isRestore := func(w write) bool {
		for _, prior := range writes {
			if prior.target == w.target && prior.node.Pos() < w.node.Pos() && oldValue(prior, w) {
				return true
			}
		}
		return false
	}
	restorationTail := func(stmts []ast.Stmt) bool {
		for i, stmt := range stmts {
			if _, ok := stmt.(*ast.ReturnStmt); ok && i == len(stmts)-1 {
				continue
			}
			matched := false
			for _, r := range writes {
				if r.node == stmt {
					if !isRestore(r) {
						return false
					}
					matched = true
				}
			}
			if !matched {
				return false
			}
		}
		return true
	}
	var problems []string
	for _, w := range writes {
		if isRestore(w) || slices.ContainsFunc(w.parents, func(n ast.Node) bool { _, ok := n.(*ast.DeferStmt); return ok }) {
			continue
		}

		restored := false
		for _, r := range writes {
			if r.node == w.node || r.target != w.target || !oldValue(w, r) {
				continue
			}
			anchor := ast.Node(r.node)
			deferred := false
			for _, parent := range r.parents {
				if d, ok := parent.(*ast.DeferStmt); ok {
					anchor = d
					deferred = true
					break
				}
			}
			for i, par := range r.parents {
				block, ok := par.(*ast.BlockStmt)
				if !ok || !slices.Contains(w.parents, ast.Node(block)) {
					continue
				}
				if i+1 < len(r.parents) && r.parents[i+1] != anchor || i+1 == len(r.parents) && r.node != anchor {
					continue
				}
				idx := slices.IndexFunc(block.List, func(stmt ast.Stmt) bool { return stmt == anchor })
				if idx < 0 {
					continue
				}
				if deferred && anchor.Pos() < w.node.Pos() {
					restored = true
				} else if anchor.Pos() > w.node.Pos() && !returnsBeforeRestore(w.node, w.parents, block, idx) {
					restored = deferred || restorationTail(block.List[idx+1:])
				}
				if restored {
					break
				}
			}
			if restored {
				break
			}
		}
		if !restored {
			problems = append(problems, w.target.name)
		}
	}
	return problems
}

// Fixed catalogs cannot grow with the number of windows or mounted views.
var boundedGlobalMaps = map[string]int{
	"ui/icons/animated_recipes.go:animatedByName": 1, // Built once from the embedded animation registry.
	"ui/icons/icons.go:cache":                     1, // Keys are names from the embedded icon set.
	"ui/icons/icons.go:byGlyph":                   1, // Reverse lookup 1:1 with the embedded icon set.
	"ui/icons/brands/brands.go:cache":             1, // Keys are names from the embedded brand set.
	"ui/icons/brands/brands.go:byGlyph":           1, // Reverse lookup 1:1 with the embedded brand set.
}

// Each entry names the declaration that owns the single insertion site.
// Registries tied to live objects also need a matching removal site.
var transientGlobalMaps = map[string]int{
	"internal/uishared/overlay/hub.go:winTables":                                1, // Both references are weak. The final slot removes the window.
	"internal/uishared/codechrome/chrome.go:panelDispatchers":                   1, // The active mount restores the editor hooks.
	"internal/uishared/codechrome/panel_dispatcher.go:mountedEditorDispatchers": 1, // Active mount retires prior dispatcher and Release deletes on cleanup.
	"internal/uishared/handlepool/pool.go:heldFocusByWin":                       1, // Consuming a ticket or retiring the window drops it.
	"internal/uishared/hold/hold.go:contextHubs":                                1, // Window cleanup drops the weak key.
	"internal/uishared/mount/mount.go:windows":                                  1, // The last binding prunes the window.
	"ui/codeeditor/panel_bindings.go:mounted":                                   1, // A new owner retires the old hooks before installing its own.
	"ui/diffviewer/panel_bindings.go:mounted":                                   1, // The active viewer releases its hooks on cleanup.
	"ui/menu/hold.go:menuHoldHubs":                                              1, // Window cleanup drops the weak key.
	"ui/motion/policy.go:scopes":                                                1, // Released by the last reader or provider.
	"ui/settings/subnav_card.go:cardHosts":                                      1, // The synchronous builder defers a matching pop.
	"ui/slider/range.go:rangePointerRemountCtx":                                 1, // Weak context+signal keys pruned on growth and deleted when consumed on remount.
	"ui/status/bar_state.go:barWinTips":                                         1, // Weak keys and values with generation-checked cleanup.
	"ui/table/entrance_clock.go:activeTableClocks":                              1, // Popped and deleted when the table builder returns.
	"ui/table/valuebar_entrance.go:entranceHosts":                               1, // Each mounted reader removes itself on cleanup.
	"ui/theme/scope.go:scopes":                                                  1, // The final provider releases the scoped theme.
}

type globalMap struct {
	key    string
	object any
	typed  bool
	sync   bool
}

func globalMapDeclarations(name string, f productionFile) map[string]globalMap {
	out := map[string]globalMap{}
	imports := f.importNames()
	for _, decl := range f.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}
		for _, spec := range group.Specs {
			v := spec.(*ast.ValueSpec)
			for i, id := range v.Names {
				method := globalMap{key: name + ":" + id.Name, object: gateBinding(f, id), typed: f.info != nil}
				isMap := false
				if f.info != nil {
					if obj := f.info.Defs[id]; obj != nil {
						typ := obj.Type()
						candidate := types.Unalias(typ)
						if ptr, ok := candidate.(*types.Pointer); ok {
							candidate = ptr.Elem()
						}
						method.sync = namedType(candidate, "sync", "Map")
						_, isMap = typ.Underlying().(*types.Map)
					}
				} else {
					e := v.Type
					if e == nil && i < len(v.Values) {
						e = syntaxGlobalValueType(v.Values[i])
					}
					_, isMap = syntaxDeclType(e).(*ast.MapType)
					alias := syntaxAliasTarget(e)
					if ptr, ok := alias.(*ast.StarExpr); ok {
						alias = syntaxAliasTarget(ptr.X)
					}
					method.sync = syntaxImportMember(alias, imports, "sync") == "Map"
				}
				if isMap || method.sync {
					out[id.Name] = method
				}
			}
		}
	}
	return out
}

// The pointer forms are relevant only to the sync.Map prohibition. The
// indexed-write budget still applies to maps declared as maps.
func syntaxGlobalValueType(expr ast.Expr) ast.Expr {
	switch e := ast.Unparen(expr).(type) {
	case *ast.CompositeLit:
		return e.Type
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok && e.Op == token.AND {
			return &ast.StarExpr{X: lit.Type}
		}
	case *ast.CallExpr:
		if id, ok := ast.Unparen(e.Fun).(*ast.Ident); ok && id.Obj == nil && len(e.Args) > 0 {
			switch id.Name {
			case "make":
				return e.Args[0]
			case "new":
				return &ast.StarExpr{X: e.Args[0]}
			}
		}
	}
	return nil
}

func globalCacheWrites(files map[string]productionFile) (map[string]int, []string) {
	globals := map[string]map[string]globalMap{}
	declared := map[string]map[string]globalMap{}
	var syncMaps []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		f := files[name]
		pkg := path.Dir(name)
		if globals[pkg] == nil {
			globals[pkg] = map[string]globalMap{}
		}
		declared[name] = globalMapDeclarations(name, f)
		for n, m := range declared[name] {
			if m.sync {
				syncMaps = append(syncMaps, m.key)
				continue
			}
			if prev, exists := globals[pkg][n]; !exists || f.info != nil && !prev.typed {
				globals[pkg][n] = m
			}
		}
	}
	dirty := map[string]int{}
	for name, f := range files {
		names := globals[path.Dir(name)]
		if len(names) == 0 {
			continue
		}
		for _, d := range f.file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv == nil && fn.Name.Name == "init" {
				continue
			}
			check := func(e ast.Expr) {
				index, ok := ast.Unparen(e).(*ast.IndexExpr)
				if !ok {
					return
				}
				id, ok := ast.Unparen(index.X).(*ast.Ident)
				if !ok {
					return
				}
				if m, ok := names[id.Name]; ok {
					key := gateBinding(f, id)
					syntaxMatch := false
					if f.info == nil {
						sameFile, found := declared[name][id.Name]
						syntaxMatch = found && !sameFile.sync && sameFile.object == key || !found && key == nil
					}
					if m.object == key || syntaxMatch {
						dirty[m.key]++
					}
				}
			}
			for n := range ast.Preorder(fn.Body) {
				switch a := n.(type) {
				case *ast.AssignStmt:
					for _, lhs := range a.Lhs {
						check(lhs)
					}
				case *ast.IncDecStmt:
					check(a.X)
				}
			}
		}
	}
	slices.Sort(syncMaps)
	return dirty, syncMaps
}

func TestNoUnrestoredCallerStateOrUnboundedGlobals(t *testing.T) {
	files := map[string]productionFile{}
	for name, f := range productionFiles(t) {
		if strings.HasPrefix(name, "ui/") {
			declarationNodes(f.file, func(symbol string, d ast.Decl) {
				if fn, ok := d.(*ast.FuncDecl); ok {
					for _, field := range callerEditorWrites(f, fn) {
						t.Errorf("%s %s must restore caller state field %s", name, symbol, field)
					}
				}
			})
		}
		if strings.HasPrefix(name, "ui/") || strings.HasPrefix(name, "internal/uishared/") || strings.HasPrefix(name, "internal/uikernel/") {
			files[name] = f
		}
	}
	writes, syncMaps := globalCacheWrites(files)
	for _, global := range syncMaps {
		t.Errorf("%s uses a package-level sync.Map", global)
	}
	limits := maps.Clone(boundedGlobalMaps)
	maps.Copy(limits, transientGlobalMaps)
	checkGateBudget(t, writes, limits)
	for key := range transientGlobalMaps {
		name, target, _ := strings.Cut(key, ":")
		f, ok := files[name]
		if !ok || !hasRegistryRemoval(f, target) {
			t.Errorf("%s needs a matching delete for retired owners", key)
		}
	}
}

func hasRegistryRemoval(f productionFile, target string) bool {
	m, ok := globalMapDeclarations("", f)[target]
	if !ok {
		return false
	}
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 || !identifierIs(call.Fun, "delete") {
			continue
		}
		id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
		if ok && id.Name == target && gateBinding(f, id) == m.object {
			return true
		}
	}
	return false
}

func TestRegistryRemovalMatchesOwner(t *testing.T) {
	fixtureTracks(t, `var slots, stale map[int]int
 func release(k int){delete(slots,k)}
 func shadow(stale map[int]int){delete(stale,0)}
 `, func(t *testing.T, f productionFile) {
		if !hasRegistryRemoval(f, "slots") || hasRegistryRemoval(f, "stale") {
			t.Error("deletion must target the registered map")
		}
	})
}

func TestStateHygieneFixtures(t *testing.T) {
	fixtureTracks(t, `import (ed "github.com/egoist/mygo/ui/editor"; syncpkg "sync")
 var forbidden syncpkg.Map
 var ptrCache = &syncpkg.Map{}
 var newCache = new(syncpkg.Map)
 var declaredPtr *syncpkg.Map
 var table=map[string]int{"a":1}
 var cache=make(map[string]int)
 var seeded=make(map[string]int)
 var once syncpkg.Once
 func init(){seeded["x"]=2}
 func f(s *ed.State,d *ed.DiffState){
  _=table["a"]
  cache["entry"]++
  clone:=*d
  clone.RenderSeparator=nil
  s.RenderFindBar=nil
  previous:=d.Font
  defer func(){d.Font=previous}()
  d.Font.Family="fixture"
  if d.RenderGoToLine==nil{
   d.RenderGoToLine=s.RenderGoToLine
   defer func(){d.RenderGoToLine=nil}()
  }
  d.Theme=nil
 }
 func blank(_ *ed.DiffState){
  copy:=struct{Font string}{}
  copy.Font="local"
 }
 func late(d *ed.DiffState, skip bool){
  old:=d.RenderHunkActions
  d.RenderHunkActions=nil
  if skip{return}
  d.RenderHunkActions=old
 }
 func delayedDefer(d *ed.DiffState, skip bool){
  old:=d.Font
  d.Font.Family="temporary"
  if skip{return}
  defer func(){d.Font=old}()
 }
 func final(d *ed.DiffState){
  old:=d.RenderHunkActions
  oldFont:=d.Font
  d.RenderHunkActions=nil
  d.Font.Family="temporary"
  _=func(){return}
  d.RenderHunkActions=old
  d.Font=oldFont
  return
 }
 `, func(t *testing.T, f productionFile) {
		var bad []string
		for _, d := range f.file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				bad = append(bad, callerEditorWrites(f, fn)...)
			}
		}
		if !slices.Equal(bad, []string{"RenderFindBar", "RenderHunkActions", "Font"}) {
			t.Errorf("unrestored fields = %v", bad)
		}
		const name = "ui/example/cache.go"
		writes, syncMaps := globalCacheWrites(map[string]productionFile{name: f})
		checkGateBudget(t, writes, map[string]int{name + ":cache": 1})
		if !slices.Equal(syncMaps, []string{name + ":declaredPtr", name + ":forbidden", name + ":newCache", name + ":ptrCache"}) {
			t.Errorf("sync maps = %v", syncMaps)
		}
	})
}

func TestGlobalCacheVariantFixtures(t *testing.T) {
	const source = `var cache=map[string]int{}
 func update(){cache["entry"]=1}
 func shadow(){cache:=map[string]int{};cache["local"]=2}
 `
	active := appearanceFixture(t, source)
	inactive := appearanceFixture(t, source)
	inactive.info = nil
	for _, names := range [][2]string{
		{"ui/example/first.go", "ui/example/second.go"},
		{"ui/example/second.go", "ui/example/first.go"},
	} {
		writes, syncMaps := globalCacheWrites(map[string]productionFile{names[0]: active, names[1]: inactive})
		checkGateBudget(t, writes, map[string]int{names[0] + ":cache": 2})
		if len(syncMaps) != 0 {
			t.Errorf("unexpected sync maps: %v", syncMaps)
		}
	}
}
