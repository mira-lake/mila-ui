package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"strings"
	"testing"
)

func uiGateFiles(t *testing.T) map[string]productionFile {
	files := map[string]productionFile{}
	for name, f := range libraryFiles(t) {
		if strings.HasPrefix(name, "ui/") {
			files[name] = f
		}
	}
	return files
}

type stateFunction struct {
	file productionFile
	decl *ast.FuncDecl
}

type statePackage struct {
	functions     map[string][]stateFunction
	types         map[string]bool
	checkedFields map[types.Object]bool
}

func indexStatePackage(files []productionFile) statePackage {
	pkg := statePackage{
		functions:     map[string][]stateFunction{},
		types:         map[string]bool{},
		checkedFields: map[types.Object]bool{},
	}
	for _, f := range files {
		if f.info != nil {
			indexCheckedFields(f, pkg.checkedFields)
		}
		declarationNodes(f.file, func(_ string, d ast.Decl) {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Body != nil {
					pkg.functions[d.Name.Name] = append(pkg.functions[d.Name.Name], stateFunction{f, d})
				}
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					ty := d.Specs[0].(*ast.TypeSpec)
					if !ty.Assign.IsValid() {
						pkg.types[ty.Name.Name] = true
					}
				}
			}
		})
	}
	return pkg
}

// A mounted controller can test a stored pointer or the result of a
// stored reader. Match the declared field, never just its spelling.
func indexCheckedFields(f productionFile, checked map[types.Object]bool) {
	for n := range ast.Preorder(f.file) {
		guard, ok := n.(*ast.IfStmt)
		if !ok {
			continue
		}
		target, op := nilCondition(guard.Cond, f)
		if op == token.ILLEGAL {
			continue
		}
		if init, ok := guard.Init.(*ast.AssignStmt); ok && len(init.Lhs) == 1 && len(init.Rhs) == 1 && gateBinding(f, target) != nil && gateBinding(f, target) == gateBinding(f, init.Lhs[0]) {
			target = init.Rhs[0]
		}
		call, called := ast.Unparen(target).(*ast.CallExpr)
		if called {
			target = call.Fun
		}
		if sel, ok := ast.Unparen(target).(*ast.SelectorExpr); ok {
			field, ok := f.info.Uses[sel.Sel].(*types.Var)
			if !ok || !field.IsField() {
				continue
			}
			_, getter := field.Type().Underlying().(*types.Signature)
			if called == getter {
				checked[field] = true
			}
		}
	}
}

func (s stateSources) storedInCheckedField(pkg statePackage, f productionFile, lit *ast.CompositeLit) bool {
	fields, ok := gateUnderlying(f, lit).(*types.Struct)
	if !ok {
		return false
	}
	for i, expr := range lit.Elts {
		var field types.Object
		if kv, ok := expr.(*ast.KeyValueExpr); ok {
			field = calledObject(kv.Key, f.info)
			expr = kv.Value
		} else if i < fields.NumFields() {
			field = fields.Field(i)
		}
		if pkg.checkedFields[field] && (s.reads(f, expr) || s.reader(f, expr)) {
			return true
		}
	}
	return false
}

func stateParameter(f productionFile, e ast.Expr, pkg statePackage) bool {
	if f.info != nil {
		typ := f.info.TypeOf(e)
		if typ == nil {
			return false
		}
		p, ok := types.Unalias(typ).(*types.Pointer)
		if !ok {
			return false
		}
		named, ok := types.Unalias(p.Elem()).(*types.Named)
		return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Scope() == f.info.Scopes[f.file].Parent() && strings.HasSuffix(named.Obj().Name(), "State")
	}
	p, ok := syntaxAliasTarget(e).(*ast.StarExpr)
	if !ok {
		return false
	}
	n, ok := syntaxAliasTarget(p.X).(*ast.Ident)
	return ok && pkg.types[n.Name] && (n.Obj == nil || n.Obj.Kind == ast.Typ) && strings.HasSuffix(n.Name, "State")
}

func nilCondition(expr ast.Expr, f productionFile) (ast.Expr, token.Token) {
	cond, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL && cond.Op != token.NEQ {
		return nil, token.ILLEGAL
	}
	for _, pair := range [][2]ast.Expr{{cond.X, cond.Y}, {cond.Y, cond.X}} {
		if id, ok := ast.Unparen(pair[1]).(*ast.Ident); ok && id.Name == "nil" && gateBinding(f, id) == nil {
			return pair[0], cond.Op
		}
		if f.info != nil {
			if _, ok := calledObject(pair[1], f.info).(*types.Nil); ok {
				return pair[0], cond.Op
			}
		}
	}
	return nil, token.ILLEGAL
}

type nilStateBehavior struct {
	guarded, observesNil, panics bool
	allocations, boxes           int
}

type stateContract struct {
	key, doc, param string
	nilStateBehavior
}

// Exported methods on private implementation types are not public entry points.
func publicAPIFunction(fn *ast.FuncDecl) bool {
	if !fn.Name.IsExported() {
		return false
	}
	if fn.Recv == nil {
		return true
	}
	recv := ast.Unparen(fn.Recv.List[0].Type)
	if ptr, ok := recv.(*ast.StarExpr); ok {
		recv = ast.Unparen(ptr.X)
	}
	switch t := recv.(type) {
	case *ast.IndexExpr:
		recv = t.X
	case *ast.IndexListExpr:
		recv = t.X
	}
	id, ok := ast.Unparen(recv).(*ast.Ident)
	return ok && id.IsExported()
}

func rendererType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	for alias, ok := typ.(*types.Alias); ok; alias, ok = alias.Rhs().(*types.Alias) {
		obj := alias.Obj()
		if obj.Pkg() != nil && obj.Pkg().Path() == mygoUIImportPath && obj.Name() == "Reader" && alias.TypeArgs().Len() == 1 {
			return sdkType(alias.TypeArgs().At(0), "Element")
		}
	}
	typ = types.Unalias(typ)
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(ptr.Elem())
	}
	n, ok := typ.(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == mygoUIImportPath && strings.HasSuffix(n.Obj().Name(), "Element")
}

// Renderers can return a specialized element or expose the current
// element through a reactive reader. A data reader alone is not a view.
func rendererResult(f productionFile, expr ast.Expr) bool {
	if f.info != nil {
		return rendererType(f.info.TypeOf(expr))
	}
	typ := syntaxAliasTarget(expr)
	if ptr, ok := typ.(*ast.StarExpr); ok {
		typ = syntaxAliasTarget(ptr.X)
	}
	switch t := typ.(type) {
	case *ast.IndexExpr:
		if gateMember(f, t.X, mygoUIImportPath) == "Reader" {
			return syntaxSDKType(syntaxAliasTarget(t.Index), f.importNames(), "Element", 0)
		}
		typ = t.X
	case *ast.IndexListExpr:
		typ = t.X
	}
	return strings.HasSuffix(gateMember(f, typ, mygoUIImportPath), "Element")
}

func rendererStateContracts(f productionFile, pkg statePackage) []stateContract {
	var contracts []stateContract
	declarationNodes(f.file, func(name string, decl ast.Decl) {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !publicAPIFunction(fn) || fn.Body == nil || fn.Type.Results == nil {
			return
		}
		renders := false
		for _, result := range fn.Type.Results.List {
			renders = renders || rendererResult(f, result.Type)
		}
		if !renders {
			return
		}
		for _, field := range fn.Type.Params.List {
			if !stateParameter(f, field.Type, pkg) {
				continue
			}
			if len(field.Names) == 0 {
				contracts = append(contracts, stateContract{key: f.file.Name.Name + "." + name, doc: fn.Doc.Text(), param: "state"})
			}
			for _, param := range field.Names {
				c := stateContract{key: f.file.Name.Name + "." + name, doc: fn.Doc.Text(), param: param.Name}
				c.nilStateBehavior = inspectNilState(pkg, stateFunction{f, fn}, param, map[*ast.Ident]bool{})
				contracts = append(contracts, c)
			}
		}
	})
	return contracts
}

func (s stateSources) nilGuard(f productionFile, e ast.Expr, visit func(any)) bool {
	if cond, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && (cond.Op == token.LOR || cond.Op == token.LAND) {
		left := s.nilGuard(f, cond.X, visit)
		right := s.nilGuard(f, cond.Y, visit)
		return left || right
	}
	target, op := nilCondition(e, f)
	if op != token.EQL || !s.reads(f, target) {
		return false
	}
	if key := gateBinding(f, target); key != nil {
		visit(key)
	}
	return true
}

func stateSDKMember(f productionFile, expr ast.Expr) string {
	if indexed, ok := ast.Unparen(expr).(*ast.IndexExpr); ok {
		expr = indexed.X
	}
	switch gateMember(f, expr, modulePath+"/internal/uishared/mount") {
	case "Keyed", "KeyedAny", "KeyedBool", "KeyedString", "KeyedInt", "KeyedUint64":
		return "DynamicOn"
	case "Session":
		// A live source and a deferred row builder, as in a reactive For.
		return "For"
	}
	switch gateMember(f, expr, modulePath+"/internal/uishared/readers") {
	case "WatchSnapshot", "WatchAny", "WatchChange", "WatchBool", "WatchString", "WatchInt", "WatchUint64", "WatchFloat32":
		return "Watch"
	case "WatchFunc":
		return "WatchFunc"
	case "Memo":
		return "NewMemo"
	case "MemoFunc":
		return "NewMemoFunc"
	case "Untrack", "UntrackValue":
		return "Untrack"
	}
	return gateMember(f, expr, mygoUIImportPath)
}

func builtinCall(f productionFile, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || id.Name != name {
		return false
	}
	if f.info == nil {
		return id.Obj == nil
	}
	return f.info.Uses[id] == types.Universe.Lookup(name)
}

func ephemeralStateValue(pkg statePackage, fn stateFunction, expr ast.Expr) bool {
	f := fn.file
	switch e := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		if e.Op != token.AND {
			return false
		}
		switch target := ast.Unparen(e.X).(type) {
		case *ast.CompositeLit:
			return true
		case *ast.Ident:
			pos := enclosingBindingPos(gateBinding(f, target))
			return pos >= fn.decl.Pos() && pos < fn.decl.End()
		}
	case *ast.CallExpr:
		if builtinCall(f, e, "new") {
			return true
		}
		if sel, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Get" || sel.Sel.Name == "Peek") {
			if src, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok && len(src.Args) > 0 {
				switch stateSDKMember(f, src.Fun) {
				case "NewSignal", "NewSignalFunc":
					return ephemeralStateValue(pkg, fn, src.Args[0])
				}
			}
		}
		if target, ok := localStateFunction(pkg, f, e); ok && target.decl.Recv == nil {
			return strings.HasPrefix(strings.ToLower(target.decl.Name.Name), "new")
		}
	}
	return false
}

// A required value may be supplied directly or through a live StateFunc.
// A condition on an unrelated option must not weaken the entry guard.
func requiresState(f productionFile, expr ast.Expr, param *ast.Ident) bool {
	direct := func(e ast.Expr) bool {
		x, op := nilCondition(e, f)
		return op == token.EQL && gateBinding(f, x) == gateBinding(f, param)
	}
	if direct(expr) {
		return true
	}
	cond, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LAND {
		return false
	}
	a, b := cond.X, cond.Y
	if !direct(a) {
		a, b = b, a
	}
	x, op := nilCondition(b, f)
	sel := gateSelector(x, "StateFunc")
	if !direct(a) || op != token.EQL || sel == nil {
		return false
	}
	if f.info != nil {
		sig, ok := gateUnderlying(f, sel).(*types.Signature)
		return ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), f.info.TypeOf(param))
	}
	field := syntaxStructField(sel)
	if field == nil {
		return false
	}
	sig, ok := syntaxDeclType(field.Type).(*ast.FuncType)
	return ok && sig.Params.NumFields() == 0 && sig.Results.NumFields() == 1 && types.ExprString(sig.Results.List[0].Type) == types.ExprString(syntaxReceiverType(param, 0))
}

// Follow the caller's pointer through a local getter, a signal or memo,
// and the state parameter of a mount callback. Keep reader identity separate
// from its result: checking the reader itself does not check the state.
type stateSources struct {
	values, readers map[any]bool
}

func (s stateSources) reads(f productionFile, expr ast.Expr) bool {
	if s.values[gateBinding(f, expr)] {
		return true
	}
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	if len(call.Args) == 1 && stateSDKMember(f, call.Fun) == "Untrack" {
		return s.reader(f, call.Args[0])
	}
	return len(call.Args) == 0 && s.reader(f, call.Fun)
}

func (s stateSources) reader(f productionFile, e ast.Expr) bool {
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Get" || sel.Sel.Name == "Peek") {
		e = sel.X
	}
	if lit, ok := ast.Unparen(e).(*ast.FuncLit); ok && lit.Type.Params.NumFields() == 0 {
		for _, stmt := range lit.Body.List {
			if ret, ok := stmt.(*ast.ReturnStmt); ok && len(ret.Results) == 1 && s.reads(f, ret.Results[0]) {
				return true
			}
		}
	}
	return s.readers[gateBinding(f, e)]
}

func traceStateSources(pkg statePackage, fn stateFunction, binding any) stateSources {
	f := fn.file
	s := stateSources{
		values:  map[any]bool{binding: true},
		readers: map[any]bool{},
	}
	closures := map[any]*ast.FuncLit{}
	assign := func(lhs, rhs ast.Expr) {
		key := gateBinding(f, lhs)
		if enclosingBindingPos(key) <= fn.decl.Body.Pos() {
			return
		}
		if lit, ok := ast.Unparen(rhs).(*ast.FuncLit); ok {
			closures[key] = lit
		}
		if s.reads(f, rhs) {
			s.values[key] = true
		}
		if s.reader(f, rhs) {
			s.readers[key] = true
		}
		call, ok := ast.Unparen(rhs).(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return
		}
		switch stateSDKMember(f, call.Fun) {
		case "NewSignal", "NewSignalFunc":
			if s.reads(f, call.Args[0]) {
				s.readers[key] = true
			}
		case "NewMemo", "NewMemoFunc":
			if s.reader(f, call.Args[0]) {
				s.readers[key] = true
			}
		default:
			// Option adapters return a getter, sometimes with metadata.
			if !s.reads(f, call.Args[0]) {
				return
			}
			if len(call.Args) == 2 {
				switch gateMember(f, call.Fun, modulePath+"/internal/uishared/readers") {
				case "Initial", "Live", "Value":
					// A literal override always takes precedence over the fallback.
					override := ast.Unparen(call.Args[1])
					if _, literal := override.(*ast.FuncLit); !literal || s.reader(f, override) {
						s.readers[key] = true
					}
					return
				}
			}
			target, ok := localStateFunction(pkg, f, call)
			if !ok || target.decl.Type.Results.NumFields() == 0 {
				return
			}
			result := target.decl.Type.Results.List[0].Type
			cb, ok := syntaxDeclType(result).(*ast.FuncType)
			if !ok || cb.Params.NumFields() != 0 || cb.Results.NumFields() != 1 || target.decl.Type.Params.NumFields() == 0 {
				return
			}
			if types.ExprString(target.decl.Type.Params.List[0].Type) == types.ExprString(cb.Results.List[0].Type) {
				s.readers[key] = true
			}
		}
	}
	for n := range ast.Preorder(fn.decl.Body) {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, rhs := range x.Rhs {
				if i < len(x.Lhs) {
					assign(x.Lhs[i], rhs)
				}
			}
		case *ast.ValueSpec:
			for i, rhs := range x.Values {
				if i < len(x.Names) {
					assign(x.Names[i], rhs)
				}
			}
		case *ast.CallExpr:
			lit := closures[gateBinding(f, x.Fun)]
			if len(x.Args) == 2 && stateSDKMember(f, x.Fun) == "DynamicOn" && s.reader(f, x.Args[0]) {
				lit, _ = ast.Unparen(x.Args[1]).(*ast.FuncLit)
				if lit == nil {
					lit = closures[gateBinding(f, x.Args[1])]
				}
			} else if len(x.Args) != 1 || !s.reads(f, x.Args[0]) {
				continue
			}
			if lit != nil && lit.Type.Params.NumFields() == 1 && len(lit.Type.Params.List[0].Names) == 1 {
				if key := gateBinding(f, lit.Type.Params.List[0].Names[0]); key != nil {
					s.values[key] = true
				}
			}
		}
	}
	return s
}

func stateArgument(fn *ast.FuncType, index int) *ast.Ident {
	for _, field := range fn.Params.List {
		if index < len(field.Names) {
			return field.Names[index]
		}
		index -= max(1, len(field.Names))
		if index < 0 {
			return nil
		}
	}
	return nil
}

func soleReturnCall(fn *ast.FuncDecl) *ast.CallExpr {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	return call
}

func inspectNilState(pkg statePackage, fn stateFunction, param *ast.Ident, seen map[*ast.Ident]bool) nilStateBehavior {
	if seen[param] {
		return nilStateBehavior{}
	}
	seen[param] = true
	defer delete(seen, param)
	f := fn.file
	binding := gateBinding(f, param)
	if binding == nil || param.Name == "_" {
		return nilStateBehavior{}
	}
	// Only direct forwarding preserves an entry panic.
	if call := soleReturnCall(fn.decl); call != nil {
		if target, ok := localStateFunction(pkg, f, call); ok && target.decl.Recv == nil {
			for i, arg := range call.Args {
				if name := stateArgument(target.decl.Type, i); name != nil && gateBinding(f, arg) == binding {
					return inspectNilState(pkg, target, name, seen)
				}
			}
		}
	}
	var result nilStateBehavior
	sources := traceStateSources(pkg, fn, binding)
	aliases := sources.values
	for n := range ast.Preorder(fn.decl.Body) {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if !result.observesNil && sources.storedInCheckedField(pkg, f, n) {
				result.observesNil = true
			}
		case *ast.BinaryExpr:
			target, op := nilCondition(n, f)
			if op != token.ILLEGAL && sources.reads(f, target) {
				result.observesNil = true
			}
		case *ast.CallExpr:
			if result.observesNil {
				continue
			}
			for i, arg := range n.Args {
				if !aliases[gateBinding(f, arg)] {
					continue
				}
				if target, ok := localStateFunction(pkg, f, n); ok && target.decl.Recv == nil {
					if name := stateArgument(target.decl.Type, i); name != nil && inspectNilState(pkg, target, name, seen).observesNil {
						result.observesNil = true
						break
					}
				}
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && aliases[gateBinding(f, sel.X)] {
				if target, ok := localStateFunction(pkg, f, n); ok && target.decl.Recv != nil {
					recv := target.decl.Recv.List[0].Names
					if len(recv) == 1 && inspectNilState(pkg, target, recv[0], seen).observesNil {
						result.observesNil = true
					}
				}
			}
		case *ast.IfStmt:
			nilBranch := sources.nilGuard(f, n.Cond, func(alias any) {
				gatePairs(n.Body, func(lhs, rhs ast.Expr) {
					if gateBinding(f, lhs) == alias && ephemeralStateValue(pkg, fn, rhs) && !mountedFallback(pkg, fn, alias, rhs) {
						result.allocations++
					}
				})
			})
			if !nilBranch {
				continue
			}
			result.guarded = true
			for _, stmt := range n.Body.List {
				if ret, ok := stmt.(*ast.ReturnStmt); ok {
					for _, e := range ret.Results {
						if call, ok := ast.Unparen(e).(*ast.CallExpr); ok && stateSDKMember(f, call.Fun) == "Box" {
							result.boxes++
						}
					}
				}
			}
		}
	}
	// The guard must run before code can use the caller's state.
	for _, stmt := range fn.decl.Body.List {
		if guard, ok := stmt.(*ast.IfStmt); ok {
			if guard.Init == nil && requiresState(f, guard.Cond, param) {
				for _, stmt := range guard.Body.List {
					if e, ok := stmt.(*ast.ExprStmt); ok {
						if call, ok := ast.Unparen(e.X).(*ast.CallExpr); ok && builtinCall(f, call, "panic") {
							result.panics = true
							break
						}
					}
					if _, ok := stmt.(*ast.ReturnStmt); ok {
						break
					}
				}
				break
			}
		}
		used := false
		for n := range ast.Preorder(stmt) {
			if id, ok := n.(*ast.Ident); ok && gateBinding(f, id) == binding {
				used = true
				break
			}
		}
		if used {
			break
		}
	}
	return result
}

func localStateFunction(pkg statePackage, f productionFile, call *ast.CallExpr) (stateFunction, bool) {
	if f.info != nil {
		fn, ok := calledObject(call.Fun, f.info).(*types.Func)
		if !ok {
			return stateFunction{}, false
		}
		for _, target := range pkg.functions[fn.Name()] {
			if target.file.info != nil && target.file.info.Defs[target.decl.Name] == fn {
				return target, true
			}
		}
		return stateFunction{}, false
	}
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if fun.Obj != nil {
			decl, ok := fun.Obj.Decl.(*ast.FuncDecl)
			return stateFunction{f, decl}, ok && decl.Recv == nil && decl.Body != nil
		}
		if list := pkg.functions[fun.Name]; len(list) == 1 && list[0].decl.Recv == nil {
			target := list[0]
			target.file.info = nil
			return target, true
		}
	case *ast.SelectorExpr:
		ty := syntaxReceiverType(fun.X, 0)
		if p, ok := ast.Unparen(ty).(*ast.StarExpr); ok {
			ty = p.X
		}
		id, ok := syntaxAliasTarget(ty).(*ast.Ident)
		if !ok {
			return stateFunction{}, false
		}
		for _, target := range pkg.functions[fun.Sel.Name] {
			if target.decl.Recv == nil {
				continue
			}
			recv := ast.Unparen(target.decl.Recv.List[0].Type)
			if p, ok := recv.(*ast.StarExpr); ok {
				recv = p.X
			}
			if n, ok := recv.(*ast.Ident); ok && n.Name == id.Name {
				target.file.info = nil
				return target, true
			}
		}
	}
	return stateFunction{}, false
}

func allRendererStateContracts(t *testing.T) []stateContract {
	packages := map[string][]productionFile{}
	for name, f := range uiGateFiles(t) {
		packages[path.Dir(name)] = append(packages[path.Dir(name)], f)
	}
	var out []stateContract
	for _, files := range packages {
		pkg := indexStatePackage(files)
		for _, f := range files {
			out = append(out, rendererStateContracts(f, pkg)...)
		}
	}
	return out
}

var optionalNilStateRenderers = map[string]string{
	"annotation.Reader":                            "Retires the previous mount using a hidden key-consuming sentinel.",
	"annotation.Review":                            "Retires the previous mount using a hidden key-consuming sentinel.",
	"appearance.SettingsPanel":                     "Keeps fallback settings state on the mounted panel.",
	"appearance.ThemePicker":                       "Keeps fallback picker state on the mounted view.",
	"button.UndoButton":                            "Shows a disabled control before caller state is available.",
	"calendar.Calendar":                            "Omits the calendar until a selection model is available.",
	"calendar.DatePicker":                          "Omits the single-date trigger while there is no field state.",
	"calendar.DateRangePicker":                     "Omits the date-range trigger while there is no field state.",
	"calendar.DateReel":                            "Keeps fallback date state on the mounted wheel card.",
	"calendar.DateReelPicker":                      "Keeps fallback picker state on the mounted trigger.",
	"card.Recap":                                   "Omits the recap while there is no disclosure state.",
	"card.ToolGroup":                               "Omits the group while its caller-owned model is unavailable.",
	"chart.BarChart":                               "Omits the chart while there is no trend state.",
	"chart.Sparkline":                              "Shows a static chart without point scrubbing.",
	"checklist.TodoPopover":                        "Omits the checklist trigger while there is no task state.",
	"codeblock.CodeBlock":                          "Keeps independent state for the life of the mounted block.",
	"colorpicker.ColorPicker":                      "Uses independent color editing state on the mounted picker.",
	"commandpalette.Palette":                       "Retires the previous palette mount without opening a replacement.",
	"composer.Composer":                            "Keeps fallback composition state on the mounted editor.",
	"composer.GoalPopover":                         "Omits the floating goal control when there is no goal state.",
	"diffviewer.TurnChanges":                       "Shows every file without card-level collapse and overflow controls.",
	"dropzone.View":                                "Keeps fallback upload state on the mounted drop target.",
	"filetree.FileTree":                            "Displays an isolated empty tree without a host model.",
	"floatingpanel.Panel":                          "Retires the previous mounted panel without showing a replacement.",
	"floatingpanel.TextPanel":                      "Omits the editor until its draft state is available.",
	"floatingpanel.Trigger":                        "Omits the trigger until its anchor owner is available.",
	"heatmap.ActivityHeatmap":                      "Omits the heatmap while there is no activity state.",
	"iconpicker.Picker":                            "Keeps presentation state local to the mounted picker.",
	"imageviewer.Thumbnail":                        "Shows the thumbnail without opening a viewer on activation.",
	"imageviewer.Viewer":                           "Omits the overlay when no viewer state owns the image.",
	"inlineedit.View":                              "Keeps the selection view read-only.",
	"input.CodeInput":                              "Shows an empty disabled code group.",
	"keybindings.Panel":                            "Keeps fallback settings state on the mounted panel.",
	"machineview.View":                             "Keeps disclosure and spotlight state on the mounted overview.",
	"markdown.FocusRail":                           "Keeps fallback focus state on the mounted rail.",
	"markdown.MarkdownReader":                      "Keeps fallback reading state on the mounted reader.",
	"menu.ActionMenu":                              "Skips menu registration until there is anchor state.",
	"messagenav.Directory":                         "Omits the navigation list while there is no directory state.",
	"messagenav.Navigator":                         "Omits navigation until there is a reading index.",
	"messagenav.Rail":                              "Omits the navigation rail until there is a reading state.",
	"meter.ContextCapacity":                        "Omits the capacity trigger without a snapshot owner.",
	"meter.ContextCapacityWith":                    "Omits the capacity trigger without a snapshot owner.",
	"notification.NotificationViewport":            "Shows native toasts without host-side expiry or focus tracking.",
	"notification.NotificationViewportWithOptions": "Shows native toasts without host-side expiry or focus tracking.",
	"notificationcenter.Center":                    "Omits the notification center while there is no center state.",
	"pathpicker.Browser":                           "Omits the browser while there is no path-selection state.",
	"pathpicker.PathInput":                         "Omits the input while there is no path-selection state.",
	"pathpicker.PathPickerDialog":                  "Omits the modal while there is no path-selection state.",
	"picker.TreeMultiSelect":                       "Keeps expansion local to the mounted multi-select.",
	"picker.TreeSelect":                            "Keeps expansion local to the mounted single-select.",
	"quotapool.Rail":                               "Keeps fallback detail state on the mounted rail.",
	"reorderlist.Groups":                           "Keeps drag and focus state local to the mounted groups.",
	"reorderlist.List":                             "Keeps drag and focus state local to the mounted list.",
	"shortcut.ConflictBanner":                      "Omits conflict controls when no recording is active.",
	"shortcut.Recorder":                            "Keeps fallback recording state on the mounted control.",
	"sidebar.ArchivedSessionsView":                 "Omits archived-session management without live view state.",
	"sidebar.ArchivedSessionsViewFunc":             "Omits the reactive archived-session view without live state.",
	"sidebar.WorkspaceEmptyFilterFooter":           "Consumes a stable key and suppresses the footer before filters exist.",
	"sidebar.WorkspaceSectionBar":                  "Consumes a stable key and suppresses the header before filters exist.",
	"spoiler.Text":                                 "Keeps the value concealed in a disabled control.",
	"tableofcontents.Navigation":                   "Keeps fallback reading state on the mounted navigation.",
	"taginput.Input":                               "Renders a disabled input using mounted local bookkeeping.",
	"taskcard.Card":                                "Shows expanded details without a disclosure control.",
	"taskmonitor.Panel":                            "Omits the monitor body when there is no task-monitor state.",
	"taskmonitor.Popover":                          "Omits the popup when there is no task-monitor state.",
	"terrain.ActivityTerrain":                      "Omits the stage while there is no terrain state.",
	"toolbar.Toolbar":                              "Keeps fallback overflow and focus state on the mounted toolbar.",
	"treetable.CollectionView":                     "Retains the collection chrome and omits tree rows without a model.",
	"treetable.TreeTable":                          "Omits the table while there is no tree state.",
}

func TestNoEphemeralNilStateAlloc(t *testing.T) {
	for _, c := range allRendererStateContracts(t) {
		if c.allocations > 0 {
			t.Errorf("%s allocates temporary state when the caller passes nil", c.key)
		}
	}
}

func documentsNilState(c stateContract) bool {
	target := "(?:state|" + regexp.QuoteMeta(strings.ToLower(c.param)) + ")"
	pattern := "\\bnil (?:for a local )?" + target + "\\b|\\b" + target + " (?:is|==) nil\\b"
	doc := strings.ToLower(strings.Join(strings.Fields(c.doc), " "))
	return regexp.MustCompile(pattern).MatchString(strings.ReplaceAll(doc, "non-nil", "required"))
}

func TestRenderStateNilContract(t *testing.T) {
	actual := map[string]bool{}
	allowed := map[string]bool{}
	for key, reason := range optionalNilStateRenderers {
		if reason == "" {
			t.Errorf("%s needs a reason for accepting nil", key)
		}
		allowed[key] = true
	}
	for _, c := range allRendererStateContracts(t) {
		if c.boxes > 0 {
			t.Errorf("%s returns a bare Box when the caller passes nil", c.key)
		}
		if c.panics {
			continue
		}
		if !allowed[c.key] {
			t.Errorf("%s requires an entry panic for nil state or an explicit optional-state contract", c.key)
			continue
		}
		actual[c.key] = true
		if !c.observesNil {
			t.Errorf("%s no longer checks the optional %s for nil", c.key, c.param)
		}
		if !documentsNilState(c) {
			t.Errorf("%s must document nil state", c.key)
		}
	}
	checkGateBudget(t, actual, allowed)
}

type apiField struct {
	key, name    string
	inStruct     bool
	field        *ast.Field
	callback     *ast.FuncType
	callbackType *types.Signature
}

func publicAPIFields(f productionFile) []apiField {
	var out []apiField
	add := func(prefix string, field *ast.Field, names []*ast.Ident, inStruct bool) {
		fieldInfo := apiField{key: prefix, field: field, inStruct: inStruct}
		if f.info != nil {
			fieldInfo.callbackType, _ = gateUnderlying(f, field.Type).(*types.Signature)
		} else if cb, ok := syntaxDeclType(field.Type).(*ast.FuncType); ok {
			fieldInfo.callback = cb
		}
		if len(names) == 0 {
			out = append(out, fieldInfo)
		}
		for _, name := range names {
			copy := fieldInfo
			copy.key += "." + name.Name
			copy.name = name.Name
			out = append(out, copy)
		}
	}
	declarationNodes(f.file, func(name string, decl ast.Decl) {
		prefix := f.file.Name.Name + "." + name
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !publicAPIFunction(d) {
				return
			}
			for _, field := range d.Type.Params.List {
				add(prefix, field, field.Names, false)
			}
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				return
			}
			spec := d.Specs[0].(*ast.TypeSpec)
			if !spec.Name.IsExported() {
				return
			}
			if st, ok := ast.Unparen(spec.Type).(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						if name.IsExported() {
							add(prefix, field, []*ast.Ident{name}, true)
						}
					}
					if len(field.Names) == 0 {
						add(prefix, field, nil, true)
					}
				}
			}
		}
	})
	return out
}

func callbackContext(f productionFile, field apiField) bool {
	if sig := field.callbackType; sig != nil {
		for v := range sig.Params().Variables() {
			if p, ok := types.Unalias(v.Type()).(*types.Pointer); ok && sdkType(p.Elem(), "Context") {
				return true
			}
		}
	}
	if field.callback != nil {
		for _, p := range field.callback.Params.List {
			if ptr, ok := syntaxDeclType(p.Type).(*ast.StarExpr); ok && syntaxSDKType(ptr.X, f.importNames(), "Context", 0) {
				return true
			}
		}
	}
	return false
}

var frameworkContextCallbacks = map[string]bool{}

func TestCallbacksTakeNoContext(t *testing.T) {
	actual := map[string]bool{}
	for _, f := range uiGateFiles(t) {
		for _, field := range publicAPIFields(f) {
			if callbackContext(f, field) {
				actual[field.key] = true
			}
		}
	}
	checkGateBudget(t, actual, frameworkContextCallbacks)
}

func buttonSizeField(f productionFile, field apiField) bool {
	if f.info != nil {
		obj := calledObject(ast.Unparen(field.field.Type), f.info)
		if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == milaUIPrefix+"button" && obj.Name() == "Size" {
			return true
		}
		for typ := f.info.TypeOf(field.field.Type); typ != nil; {
			alias, ok := typ.(*types.Alias)
			if !ok {
				break
			}
			obj := alias.Obj()
			if obj.Pkg() != nil && obj.Pkg().Path() == milaUIPrefix+"button" && obj.Name() == "Size" {
				return true
			}
			typ = alias.Rhs()
		}
		return false
	}
	return syntaxImportMember(syntaxAliasTarget(field.field.Type), f.importNames(), milaUIPrefix+"button") == "Size"
}

func TestSharedControlSize(t *testing.T) {
	for filename, f := range uiGateFiles(t) {
		if path.Dir(filename) == "ui/button" {
			continue
		}
		for _, field := range publicAPIFields(f) {
			if buttonSizeField(f, field) {
				t.Errorf("%s must use theme.ControlSize", field.key)
			}
		}
	}
}

var allowedRenderSlotNames = map[string]bool{
	"ResultMark":       true,
	"RenderLevel":      true,
	"Actions":          true,
	"Attachments":      true,
	"Body":             true,
	"BottomDock":       true,
	"Build":            true,
	"Cards":            true,
	"Center":           true,
	"Composer":         true,
	"Configure":        true,
	"Content":          true,
	"ContextBar":       true,
	"ContextSlot":      true,
	"Conversation":     true,
	"Detail":           true,
	"Extra":            true,
	"Footer":           true,
	"Header":           true,
	"HeaderActions":    true,
	"HeaderCell":       true,
	"HeaderExtra":      true,
	"HeaderMetadata":   true,
	"HeaderTrailing":   true,
	"Icon":             true,
	"Layout":           true,
	"Leading":          true,
	"LeadingActions":   true,
	"LeadingControls":  true,
	"LeadingToolbar":   true,
	"LeftRail":         true,
	"LevelView":        true,
	"Lower":            true,
	"Middle":           true,
	"Navigation":       true,
	"NavigationRail":   true,
	"Notice":           true,
	"Overview":         true,
	"Preview":          true,
	"Render":           true,
	"RenderCardFooter": true,
	"RenderFooter":     true,
	"RenderHTML":       true,
	"RenderMenu":       true,
	"RenderPreview":    true,
	"Rows":             true,
	"SessionView":      true,
	"Status":           true,
	"Summary":          true,
	"Title":            true,
	"TitleBar":         true,
	"Tool":             true,
	"ToolSwitch":       true,
	"TopHeader":        true,
	"TopTray":          true,
	"Trailing":         true,
	"TrailingActions":  true,
	"TrailingToolbar":  true,
}
var allowedHookFieldNames = map[string]bool{
	"CanMove":               true,
	"Compare":               true,
	"ConflictFunc":          true,
	"DisabledDate":          true,
	"Ease":                  true,
	"FormatBubble":          true,
	"FormatJSON":            true,
	"FormatValue":           true,
	"HoverTrailing":         true,
	"Query":                 true,
	"Read":                  true,
	"ScopesOverlap":         true,
	"SessionTailActive":     true,
	"ValidateCommitMessage": true,
}

// A computed value reads signals without consuming an event. An element
// result normally builds content. A Func binding can also supply a live
// target element. Error results can report failure from an action.
func computedField(f productionFile, field apiField) bool {
	if allowedHookFieldNames[field.name] || allowedRenderSlotNames[field.name] {
		return false
	}
	elementReader := strings.HasSuffix(field.name, "Func")
	if sig := field.callbackType; sig != nil {
		if sig.Params().Len() != 0 || sig.Results().Len() == 0 {
			return false
		}
		for r := range sig.Results().Variables() {
			if rendererType(r.Type()) && !elementReader || types.Identical(r.Type(), types.Universe.Lookup("error").Type()) {
				return false
			}
		}
		return true
	}
	cb := field.callback
	if cb == nil || cb.Params.NumFields() != 0 || cb.Results.NumFields() == 0 {
		return false
	}
	for _, r := range cb.Results.List {
		typ := syntaxAliasTarget(r.Type)
		if rendererResult(f, typ) && !elementReader || types.ExprString(typ) == "error" {
			return false
		}
	}
	return true
}

func structCallbackNames(f productionFile) map[string]bool {
	out := map[string]bool{}
	for _, field := range publicAPIFields(f) {
		if field.inStruct && field.name != "" && (field.callbackType != nil || field.callback != nil) && !eventField(field.name) && !computedField(f, field) {
			out[field.name] = true
		}
	}
	return out
}

func TestEventCallbackNaming(t *testing.T) {
	actual := map[string]bool{}
	allowed := map[string]bool{}
	for name := range allowedRenderSlotNames {
		allowed[name] = true
	}
	for name := range allowedHookFieldNames {
		if allowed[name] {
			t.Errorf("%s cannot classify both a render slot and a policy hook", name)
		}
		allowed[name] = true
	}
	for _, f := range uiGateFiles(t) {
		for name := range structCallbackNames(f) {
			actual[name] = true
		}
	}
	checkGateBudget(t, actual, allowed)
}

func shadowSetFields(f productionFile) []string {
	var out []string
	for _, decl := range f.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			st, ok := ast.Unparen(typ.Type).(*ast.StructType)
			if !typ.Name.IsExported() || !ok {
				continue
			}
			for _, field := range st.Fields.List {
				if !boolField(f, field.Type) {
					continue
				}
				for _, name := range field.Names {
					if name.IsExported() && strings.HasSuffix(name.Name, "Set") {
						out = append(out, typ.Name.Name+"."+name.Name)
					}
				}
			}
		}
	}
	return out
}

func boolField(f productionFile, e ast.Expr) bool {
	if f.info != nil {
		ty := f.info.TypeOf(e)
		return ty != nil && types.Identical(types.Unalias(ty), types.Typ[types.Bool])
	}
	id, ok := syntaxDeclType(e).(*ast.Ident)
	return ok && id.Name == "bool" && id.Obj == nil
}

func TestNoShadowSetBooleans(t *testing.T) {
	for name, f := range uiGateFiles(t) {
		for _, field := range shadowSetFields(f) {
			t.Errorf("%s: %s uses a boolean presence flag", name, field)
		}
	}
}

var legacyStutteringIdentifiers = map[string]bool{
	"checkbox.CheckboxState":                       true,
	"badge.BadgeAccent":                            true,
	"badge.BadgeAnchorAuto":                        true,
	"badge.BadgeBottomEnd":                         true,
	"badge.BadgeBottomStart":                       true,
	"badge.BadgeBox":                               true,
	"badge.BadgeBrand":                             true,
	"badge.BadgeCircular":                          true,
	"badge.BadgeDanger":                            true,
	"badge.BadgeDefaultMax":                        true,
	"badge.BadgeDisplayText":                       true,
	"badge.BadgeMedium":                            true,
	"badge.BadgeNeutral":                           true,
	"badge.BadgeNoMax":                             true,
	"badge.BadgeRectangular":                       true,
	"badge.BadgeSmall":                             true,
	"badge.BadgeSuccess":                           true,
	"badge.BadgeTopEnd":                            true,
	"badge.BadgeTopStart":                          true,
	"badge.BadgeVisible":                           true,
	"badge.BadgeWarning":                           true,
	"calendar.CalendarDay":                         true,
	"calendar.CalendarMonth":                       true,
	"calendar.CalendarMultiple":                    true,
	"calendar.CalendarQuarter":                     true,
	"calendar.CalendarRange":                       true,
	"calendar.CalendarWeek":                        true,
	"calendar.CalendarYear":                        true,
	"checkbox.CheckboxGroup":                       true,
	"gauge.GaugeAccent":                            true,
	"gauge.GaugeDanger":                            true,
	"gauge.GaugeSuccess":                           true,
	"gauge.GaugeWarning":                           true,
	"input.InputGroup":                             true,
	"markdown.MarkdownReader":                      true,
	"menu.MenuAboveEnd":                            true,
	"menu.MenuAboveStart":                          true,
	"menu.MenuAfter":                               true,
	"menu.MenuBefore":                              true,
	"menu.MenuBelowEnd":                            true,
	"menu.MenuBelowStart":                          true,
	"menu.MenuControlCheckbox":                     true,
	"menu.MenuControlDefault":                      true,
	"menu.MenuControlSwitch":                       true,
	"menu.MenuControlVisibility":                   true,
	"notification.NotificationBottomEnd":           true,
	"notification.NotificationError":               true,
	"notification.NotificationInfo":                true,
	"notification.NotificationPlain":               true,
	"notification.NotificationStackCollapsible":    true,
	"notification.NotificationStackExpanded":       true,
	"notification.NotificationSuccess":             true,
	"notification.NotificationTopEnd":              true,
	"notification.NotificationViewport":            true,
	"notification.NotificationViewportWithOptions": true,
	"notification.NotificationWarning":             true,
	"slider.SliderInput":                           true,
	"split.SplitBoth":                              true,
	"split.SplitLayout":                            true,
	"split.SplitMain":                              true,
	"split.SplitSide":                              true,
	"status.StatusDone":                            true,
	"status.StatusFailed":                          true,
	"status.StatusIndicator":                       true,
	"status.StatusPending":                         true,
	"status.StatusRunning":                         true,
	"status.StatusUnknown":                         true,
	"stepper.StepperDots":                          true,
	"stepper.StepperIcons":                         true,
	"stepper.StepperNumbers":                       true,
	"tag.TagBrand":                                 true,
	"tag.TagDanger":                                true,
	"tag.TagMedium":                                true,
	"tag.TagMicro":                                 true,
	"tag.TagNeutral":                               true,
	"tag.TagProcessing":                            true,
	"tag.TagSuccess":                               true,
	"tag.TagWarning":                               true,
	"working.WorkingActivity":                      true,
	"working.WorkingBar":                           true,
}

// A component may have a reactive constructor alongside its static one.
// Require the static constructor to forward to the same element builder
// with a snapshot function, so a Func suffix alone cannot bypass naming.
func reactiveConstructor(f productionFile, fn *ast.FuncDecl, prefix string) bool {
	if fn.Name.Name != prefix+"Func" || fn.Type.Params.NumFields() != 1 || fn.Type.Results.NumFields() != 1 ||
		!rendererResult(f, fn.Type.Results.List[0].Type) {
		return false
	}
	read, ok := syntaxDeclType(fn.Type.Params.List[0].Type).(*ast.FuncType)
	if !ok || read.Params.NumFields() != 0 || read.Results.NumFields() == 0 {
		return false
	}
	for _, decl := range f.file.Decls {
		base, ok := decl.(*ast.FuncDecl)
		if !ok || base.Recv != nil || base.Name.Name != prefix || base.Type.Params.NumFields() != read.Results.NumFields() {
			continue
		}
		call := soleReturnCall(base)
		if call == nil || len(call.Args) != 1 || gateBinding(f, call.Fun) == nil || gateBinding(f, call.Fun) != gateBinding(f, fn.Name) {
			return false
		}
		snapshot, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if !ok || len(snapshot.Body.List) != 1 {
			return false
		}
		ret, ok := snapshot.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != read.Results.NumFields() {
			return false
		}
		for i, arg := range ret.Results {
			param := stateArgument(base.Type, i)
			if param == nil || gateBinding(f, arg) != gateBinding(f, param) {
				return false
			}
		}
		return true
	}
	return false
}

func stutteringIdentifiers(f productionFile) map[string]bool {
	out := map[string]bool{}
	pkg := f.file.Name.Name
	prefix := strings.ToUpper(pkg[:1]) + pkg[1:]
	check := func(name string, constructor bool) {
		if !ast.IsExported(name) {
			return
		}
		rest, ok := strings.CutPrefix(name, prefix)
		hasNew := !ok && strings.HasPrefix(name, "New")
		if hasNew {
			rest, ok = strings.CutPrefix(name[3:], prefix)
		}
		if ok && (rest == "" && (!constructor || hasNew) || rest != "" && (rest[0] >= 'A' && rest[0] <= 'Z' || rest[0] >= '0' && rest[0] <= '9')) {
			out[pkg+"."+name] = true
		}
	}
	for _, decl := range f.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && !reactiveConstructor(f, d, prefix) {
				check(d.Name.Name, true)
			}
		case *ast.GenDecl:
			if d.Tok != token.CONST {
				continue
			}
			for _, spec := range d.Specs {
				for _, id := range spec.(*ast.ValueSpec).Names {
					check(id.Name, false)
				}
			}
		}
	}
	return out
}

func TestNoPackageStutteringIdentifiers(t *testing.T) {
	actual := map[string]bool{}
	for _, f := range uiGateFiles(t) {
		for name := range stutteringIdentifiers(f) {
			actual[name] = true
		}
	}
	checkGateBudget(t, actual, legacyStutteringIdentifiers)
}
