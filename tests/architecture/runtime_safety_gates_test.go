package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"sync"
	"testing"
)

// namedType matches the declaring package even when the source imports an alias.
func namedType(typ types.Type, path, name string) bool {
	if typ == nil {
		return false
	}
	n, ok := types.Unalias(typ).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == path && n.Obj().Name() == name
}

func sdkType(typ types.Type, name string) bool {
	return runtimeNamed(typ, mygoUIImportPath, name)
}

const (
	sdkRuntimePath = "github.com/egoist/mygo"
	reactivePath   = sdkRuntimePath + "/internal/reactive"
)

func runtimeNamed(typ types.Type, path, name string) bool {
	if typ == nil {
		return false
	}
	if ptr, ok := types.Unalias(typ).(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	return namedType(typ, path, name)
}

// Concrete widgets embed Element. Signal and Memo are aliases exported by ui.
func handleType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	if ptr, ok := types.Unalias(typ).(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	n, ok := types.Unalias(typ).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	switch n.Obj().Pkg().Path() {
	case reactivePath:
		switch n.Obj().Name() {
		case "Signal", "Memo", "Reader", "Store", "Selector":
			return true
		}
	case mygoUIImportPath:
		switch n.Obj().Name() {
		case "Element", "Painter", "Context", "Async", "TextKey":
			return true
		}
		if st, ok := n.Underlying().(*types.Struct); ok {
			for field := range st.Fields() {
				if field.Embedded() && sdkType(field.Type(), "Element") {
					return true
				}
			}
		}
	}
	return false
}

func exprObject(expr ast.Expr, info *types.Info) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	return info.ObjectOf(id)
}

// referenceRoot identifies the binding whose storage supplies a receiver.
func referenceRoot(expr ast.Expr, info *types.Info) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		return referenceRoot(e.X, info)
	case *ast.IndexExpr:
		return referenceRoot(e.X, info)
	case *ast.StarExpr:
		return referenceRoot(e.X, info)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return referenceRoot(e.X, info)
		}
	}
	return exprObject(expr, info)
}

type editorRef struct {
	root   types.Object
	fields string
}

func editorIdentity(expr ast.Expr, info *types.Info) editorRef {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return editorRef{root: info.ObjectOf(e)}
	case *ast.SelectorExpr:
		if sel := info.Selections[e]; sel != nil && sel.Kind() == types.FieldVal {
			owner := editorIdentity(e.X, info)
			if owner.root != nil {
				owner.fields += "." + e.Sel.Name
			}
			return owner
		}
	case *ast.StarExpr:
		return editorIdentity(e.X, info)
	}
	return editorRef{}
}

func TestNoGoroutineActiveUIHandles(t *testing.T) {
	results, err := libraryRuntime()
	if err != nil {
		t.Fatal(err)
	}
	for path, f := range libraryFiles(t) {
		if f.info != nil {
			for _, pos := range results[path].handles {
				t.Errorf("%s: background use of active UI handle at offset %d", path, pos-f.file.FileStart)
			}
		}
	}
}

func composingCapability(expr ast.Expr, info *types.Info) bool {
	if expr == nil || info.TypeOf(expr) == nil {
		return false
	}
	iface, ok := info.TypeOf(expr).Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		if m.Name() == "Composing" {
			sig := m.Signature()
			return sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
		}
	}
	return false
}

func (f *runtimeFlow) checkKeySwitch(v *ast.TypeSwitchStmt) {
	var expr ast.Expr
	switch a := v.Assign.(type) {
	case *ast.ExprStmt:
		expr = a.X
	case *ast.AssignStmt:
		expr = a.Rhs[0]
	}
	if f.value(expr.(*ast.TypeAssertExpr).X).kind != "textKey" {
		return
	}
	for _, item := range v.Body.List {
		for _, typ := range item.(*ast.CaseClause).List {
			if composingCapability(typ, f.info) {
				f.probes++
			}
		}
	}
}

// flowValue tracks an expression’s origin across assignments and callback captures.
type flowValue struct {
	kind     string
	editor   editorRef
	slot     editorRef
	origin   types.Object
	callback *ast.FuncLit
	decl     *ast.FuncDecl
}
type flowBindings struct {
	locals            map[types.Object]flowValue
	combined, written map[flowValue]bool
}
type runtimeFlow struct {
	flowBindings
	info    *types.Info
	matched map[flowValue]bool
	runtimeIssues
	worker *ast.BlockStmt
	decls  runtimeDecls
	active map[*ast.BlockStmt]bool
}
type runtimeIssues struct {
	clocks, handles []token.Pos
	probes, latches int
}

func (b flowBindings) clone() flowBindings {
	return flowBindings{maps.Clone(b.locals), maps.Clone(b.combined), maps.Clone(b.written)}
}

// Keep facts established on both paths after a conditional.
func intersectFacts[K, V comparable](facts, other map[K]V) {
	maps.DeleteFunc(facts, func(k K, v V) bool { w, ok := other[k]; return !ok || v != w })
}

func calledObject(expr ast.Expr, info *types.Info) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return calledObject(e.X, info)
	case *ast.IndexListExpr:
		return calledObject(e.X, info)
	case *ast.SelectorExpr:
		return info.Uses[e.Sel]
	default:
		return exprObject(expr, info)
	}
}

func composerReceiver(sel *ast.SelectorExpr, info *types.Info) bool {
	return methodOn(info, sel, milaUIPrefix+"composer", "State") ||
		methodOn(info, sel, milaXPrefix+"composer", "State")
}

func (f *runtimeFlow) deadline(sel *ast.SelectorExpr) bool {
	if sel.Sel.Name != "lastEscapeStopAt" {
		return false
	}
	m := f.info.Selections[sel]
	return m != nil && m.Kind() == types.FieldVal &&
		(runtimeNamed(m.Recv(), milaUIPrefix+"composer", "trayState") ||
			runtimeNamed(m.Recv(), milaUIPrefix+"composer", "State") ||
			runtimeNamed(m.Recv(), milaXPrefix+"composer", "trayState") ||
			runtimeNamed(m.Recv(), milaXPrefix+"composer", "State"))
}

// Pair a sample and a write by both the storage location and the editor.
// A write invalidates subsequent reads of the previous composition state.
func (f *runtimeFlow) sample(expr ast.Expr) flowValue {
	slot := editorIdentity(expr, f.info)
	if _, ok := slot.root.(*types.Var); ok && !f.written[flowValue{slot: slot}] {
		return flowValue{kind: "previous", slot: slot}
	}
	return flowValue{}
}

func (f *runtimeFlow) store(expr ast.Expr, value flowValue) {
	if value.kind != "current" {
		return
	}
	slot := editorIdentity(expr, f.info)
	if slot.root == nil {
		return
	}
	f.written[flowValue{slot: slot}] = true
	pair := flowValue{slot: slot, editor: value.editor}
	f.written[pair] = true
	if f.combined[pair] {
		f.matched[pair] = true
	}
}

func (f *runtimeFlow) value(expr ast.Expr) flowValue {
	if expr == nil {
		return flowValue{}
	}
	obj := calledObject(expr, f.info)
	switch {
	case packageFunction(obj, sdkRuntimePath, "RunOnMain"):
		return flowValue{kind: "dispatch"}
	case packageFunction(obj, mygoUIImportPath, "NewAsync"), packageFunction(obj, mygoUIImportPath, "NewAsyncFunc"), packageFunction(obj, "time", "AfterFunc"):
		return flowValue{kind: "async"}
	case packageFunction(obj, mygoUIImportPath, "Current"):
		return flowValue{kind: "currentContext"}
	case packageFunction(obj, "time", "Now"):
		return flowValue{kind: "wallFunc"}
	}
	if fn, ok := obj.(*types.Func); ok {
		if decl := f.decls[fn.Origin()]; decl != nil {
			return flowValue{kind: "namedCallback", decl: decl}
		}
	}
	if typ := f.info.TypeOf(expr); handleType(typ) {
		kind := "handle"
		if sdkType(typ, "TextKey") {
			kind = "textKey"
		}
		origin := referenceRoot(expr, f.info)
		if alias := f.locals[origin]; alias.kind == kind {
			origin = alias.origin
		}
		return flowValue{kind: kind, origin: origin}
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.FuncLit:
		return flowValue{kind: "callback", callback: e}
	case *ast.Ident:
		if v := f.locals[f.info.ObjectOf(e)]; v.kind != "" {
			return v
		}
		if types.Identical(f.info.TypeOf(e), types.Typ[types.Bool]) {
			return f.sample(e)
		}
	case *ast.StarExpr:
		if types.Identical(f.info.TypeOf(e), types.Typ[types.Bool]) {
			return f.sample(e)
		}
	case *ast.SelectorExpr:
		if (e.Sel.Name == "Post" && methodOn(f.info, e, mygoUIImportPath, "Context")) ||
			(e.Sel.Name == "Update" && methodOn(f.info, e, sdkRuntimePath, "Window")) {
			return flowValue{kind: "dispatch"}
		}
		if m := f.info.Selections[e]; m != nil && handleType(m.Recv()) {
			switch m.Kind() {
			case types.MethodVal:
				return flowValue{kind: "handleMethod", origin: f.value(e.X).origin}
			case types.MethodExpr:
				return flowValue{kind: "handleMethodExpr"}
			}
		}
		if f.deadline(e) {
			return flowValue{kind: "deadline"}
		}
		if types.Identical(f.info.TypeOf(e), types.Typ[types.Bool]) {
			return f.sample(e)
		}
	case *ast.CallExpr:
		if len(e.Args) == 1 && f.info.Types[e.Fun].IsType() {
			if _, ok := f.info.TypeOf(e).Underlying().(*types.Interface); ok {
				return f.value(e.Args[0])
			}
		}
		if (packageFunction(calledObject(e.Fun, f.info), mygoUIImportPath, "Untrack") ||
			packageFunction(calledObject(e.Fun, f.info), modulePath+"/internal/uishared/readers", "UntrackValue")) && len(e.Args) == 1 {
			return f.callValue(e.Args[0], f.info.TypeOf(e))
		}
		return f.callValue(e.Fun, f.info.TypeOf(e))
	}
	return flowValue{}
}

func (f *runtimeFlow) callValue(fun ast.Expr, result types.Type) flowValue {
	if f.value(fun).kind == "wallFunc" {
		return flowValue{kind: "wall"}
	}
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok && f.info.Selections[sel] != nil {
		if sel.Sel.Name == "Add" && namedType(f.info.TypeOf(sel.X), "time", "Time") {
			return f.value(sel.X)
		}
		if (sel.Sel.Name == "Get" || sel.Sel.Name == "Peek") && reactiveSlot(f.info, sel) && types.Identical(result, types.Typ[types.Bool]) {
			return f.sample(sel.X)
		}
		if sel.Sel.Name == "Composing" && (methodOn(f.info, sel, mygoUIImportPath, "TextInputElement") || methodOn(f.info, sel, mygoUIImportPath, "TextAreaElement")) {
			if owner := editorIdentity(sel.X, f.info); owner.root != nil {
				return flowValue{kind: "current", editor: owner}
			}
		}
	}
	return flowValue{}
}

func (f *runtimeFlow) checkClock(c *ast.CallExpr) {
	if len(c.Args) != 1 {
		return
	}
	arg := f.value(c.Args[0]).kind
	obj := calledObject(c.Fun, f.info)
	bad := arg == "deadline" && (packageFunction(obj, "time", "Since") || packageFunction(obj, "time", "Until"))
	if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && f.info.Selections[sel] != nil {
		switch sel.Sel.Name {
		case "EscapeStopArmed":
			bad = arg == "wall" && composerReceiver(sel, f.info)
		case "Before", "After", "Equal", "Sub", "Compare":
			recv := f.value(sel.X).kind
			bad = (recv == "wall" && arg == "deadline" || recv == "deadline" && arg == "wall") && namedType(f.info.TypeOf(sel.X), "time", "Time")
		}
	}
	if bad {
		f.clocks = append(f.clocks, c.Pos())
	}
}

func (f *runtimeFlow) assign(lhs ast.Expr, value flowValue) {
	f.store(lhs, value)
	if obj := exprObject(lhs, f.info); obj != nil {
		if (value.kind == "handle" || value.kind == "textKey") && value.origin == nil {
			value.origin = obj
		}
		f.locals[obj] = value
	} else if f.value(lhs).kind == "deadline" && value.kind == "wall" {
		f.clocks = append(f.clocks, lhs.Pos())
	}
}

func (f *runtimeFlow) checkHandle(call *ast.CallExpr, direct bool) {
	method := f.value(call.Fun)
	switch method.kind {
	case "currentContext":
		if direct || f.worker != nil {
			f.handles = append(f.handles, call.Pos())
		}
		return
	case "handleMethodExpr":
		if len(call.Args) == 0 {
			return
		}
		method.origin = f.value(call.Args[0]).origin
	case "handleMethod":
	default:
		return
	}
	if direct || (f.worker != nil && method.origin != nil && (method.origin.Pos() < f.worker.Pos() || method.origin.Pos() > f.worker.End())) {
		f.handles = append(f.handles, call.Pos())
	}
}

func (b flowBindings) intersect(other flowBindings) {
	intersectFacts(b.locals, other.locals)
	intersectFacts(b.combined, other.combined)
	intersectFacts(b.written, other.written)
}

// Each clause starts with the same incoming facts. Without a default, a
// switch can also finish without selecting a clause.
func (f *runtimeFlow) clauses(body *ast.BlockStmt, isSelect bool) {
	before := f.flowBindings
	var merged flowBindings
	hasDefault := false
	for _, clause := range body.List {
		switch c := clause.(type) {
		case *ast.CaseClause:
			hasDefault = hasDefault || c.List == nil
		}
		f.flowBindings = before.clone()
		f.scan(clause)
		if merged.locals == nil {
			merged = f.flowBindings
		} else {
			merged.intersect(f.flowBindings)
		}
	}
	if merged.locals != nil {
		if !isSelect && !hasDefault {
			merged.intersect(before)
		}
		f.flowBindings = merged
	}
}

func (f *runtimeFlow) closure(lit *ast.FuncLit, background bool) {
	outer, worker := f.flowBindings, f.worker
	f.flowBindings = outer.clone()
	if background {
		f.worker = lit.Body
	}
	f.scan(lit.Body)
	f.flowBindings, f.worker = outer, worker
}

func (f *runtimeFlow) background(expr ast.Expr, args []ast.Expr) {
	v := f.value(expr)
	if lit, ok := ast.Unparen(expr).(*ast.FuncLit); ok && len(args) == 0 {
		f.closure(lit, true)
	} else if v.decl != nil || v.callback != nil {
		f.invokeWorker(expr, v, args)
	} else {
		f.scan(expr)
	}
}

func (f *runtimeFlow) scan(root ast.Node) {
	if root == nil {
		return
	}
	ast.Inspect(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				outer := f.flowBindings
				f.flowBindings = outer.clone()
				f.scan(n.Body)
				f.flowBindings = outer
			}
			return false
		case *ast.FuncLit:
			f.closure(n, false)
			return false
		case *ast.GoStmt:
			method := f.value(n.Call.Fun)
			if method.kind == "dispatch" || method.kind == "async" {
				f.scan(n.Call)
				return false
			}
			f.checkClock(n.Call)
			// Arguments run on the caller. Only the invoked method or closure starts on the worker.
			for _, arg := range n.Call.Args {
				f.scanValue(arg)
			}
			if method.kind == "callback" || method.decl != nil {
				f.background(n.Call.Fun, n.Call.Args)
			} else {
				f.scan(n.Call.Fun)
				f.checkHandle(n.Call, true)
			}
			return false
		case *ast.SwitchStmt:
			f.scan(n.Init)
			f.scan(n.Tag)
			f.clauses(n.Body, false)
			return false
		case *ast.TypeSwitchStmt:
			f.scan(n.Init)
			f.checkKeySwitch(n)
			f.scan(n.Assign)
			f.clauses(n.Body, false)
			return false
		case *ast.SelectStmt:
			f.clauses(n.Body, true)
			return false
		case *ast.TypeAssertExpr:
			if composingCapability(n.Type, f.info) && f.value(n.X).kind == "textKey" {
				f.probes++
			}
		case *ast.SelectorExpr:
			if m := f.info.Selections[n]; m != nil && n.Sel.Name == "Composing" && sdkType(m.Recv(), "TextKey") {
				f.probes++
			}
		case *ast.IfStmt:
			// Only values common to both exits have unconditional provenance.
			f.scan(n.Init)
			f.scan(n.Cond)
			before := f.flowBindings.clone()
			f.scan(n.Body)
			then := f.flowBindings
			f.flowBindings = before
			f.scan(n.Else)
			f.flowBindings.intersect(then)
			return false
		case *ast.CallExpr:
			f.checkClock(n)
			f.slotWrite(n)
			method := f.value(n.Fun)
			// Only the fetch (or timer callback) runs in the background.
			// The source and equality callbacks are evaluated on the UI thread.
			if method.kind == "async" {
				f.scan(n.Fun)
				for i, arg := range n.Args {
					if i == 1 {
						f.background(arg, nil)
					} else {
						f.scan(arg)
					}
				}
				return false
			}
			if f.worker != nil {
				if method.decl != nil || method.callback != nil {
					if _, inline := ast.Unparen(n.Fun).(*ast.FuncLit); !inline {
						f.scan(n.Fun)
					}
					for _, arg := range n.Args {
						f.scanValue(arg)
					}
					f.invokeWorker(n.Fun, method, n.Args)
					return false
				}
				f.checkHandle(n, false)
				if method.kind == "dispatch" {
					f.scan(n.Fun)
					for _, arg := range n.Args {
						f.scanValue(arg)
					}
					return false
				}
			}
		case *ast.BinaryExpr:
			if n.Op == token.LOR {
				a, b := f.value(n.X), f.value(n.Y)
				if a.kind == "previous" {
					a, b = b, a
				}
				if a.kind == "current" && b.kind == "previous" {
					pair := flowValue{editor: a.editor, slot: b.slot}
					f.combined[pair] = true
					if f.written[pair] {
						f.matched[pair] = true
					}
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				f.scan(lhs)
			}
			if len(n.Lhs) == len(n.Rhs) {
				values := make([]flowValue, len(n.Rhs))
				for i, r := range n.Rhs {
					if exprObject(n.Lhs[i], f.info) != nil {
						f.scanValue(r)
					} else {
						f.scan(r)
					}
					values[i] = f.value(r)
				}
				for i, l := range n.Lhs {
					f.assign(l, values[i])
				}
				return false
			}
			for _, r := range n.Rhs {
				f.scan(r)
			}
			for _, l := range n.Lhs {
				delete(f.locals, exprObject(l, f.info))
			}
			return false
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				for i, id := range n.Names {
					f.scanValue(n.Values[i])
					f.assign(id, f.value(n.Values[i]))
				}
				return false
			}
		}
		return true
	})
}

var libraryRuntime = sync.OnceValues(func() (map[string]runtimeIssues, error) {
	files, err := loadLibrary()
	if err != nil {
		return nil, err
	}
	decls := runtimeDecls{}
	for _, file := range files {
		if file.info != nil {
			decls.index(file.file, file.info)
		}
	}
	results := map[string]runtimeIssues{}
	for path, f := range files {
		if f.info != nil {
			results[path] = decls.scan(f.file, f.info)
		}
	}
	return results, nil
})

func scanRuntime(node ast.Node, info *types.Info) runtimeIssues {
	decls := runtimeDecls{}
	decls.index(node, info)
	return decls.scan(node, info)
}

func (decls runtimeDecls) scan(node ast.Node, info *types.Info) runtimeIssues {
	f := runtimeFlow{
		decls: decls, active: map[*ast.BlockStmt]bool{},
		info: info, matched: map[flowValue]bool{},
		flowBindings: flowBindings{
			locals:   map[types.Object]flowValue{},
			combined: map[flowValue]bool{},
			written:  map[flowValue]bool{},
		},
	}
	f.scan(node)
	f.latches = len(f.matched)
	return f.runtimeIssues
}

func TestIMECompositionContracts(t *testing.T) {
	allowed := 0
	for path, f := range libraryFiles(t) {
		if f.info == nil {
			continue
		}
		for _, decl := range f.file.Decls {
			issues := scanRuntime(decl, f.info)
			if issues.latches != 0 {
				t.Errorf("%s: %d two-frame IME latches", path, issues.latches)
			}
			probes := issues.probes
			if path == "internal/uishared/overlay/input.go" && namedFunction(decl, "TextKeyComposingState") {
				allowed += probes
			} else if probes != 0 {
				t.Errorf("%s: %d direct TextKey probes", path, probes)
			}
		}
	}
	if allowed != 1 {
		t.Errorf("TextKeyComposingState has %d capability probes, want 1", allowed)
	}
}

var allowedWallClockUses = map[string]int{
	// Fallback when callers pass a zero time.Time outside a build pass.
	"ui/composer/state.go (*State).EscapeStopArmed": 1,
}

func isWallClockFuncName(name string) bool {
	switch name {
	case "Now", "Since", "Until", "After", "AfterFunc", "NewTimer", "NewTicker", "Tick", "Sleep":
		return true
	}
	return false
}

func wallClockUses(node ast.Node, info *types.Info, imports map[string]string) int {
	count := 0
	if info != nil {
		for n := range ast.Preorder(node) {
			id, ok := n.(*ast.Ident)
			if !ok {
				continue
			}
			if isWallClockFuncName(id.Name) && packageFunction(info.Uses[id], "time", id.Name) {
				count++
			}
		}
		return count
	}
	var walk func(ast.Node)
	walk = func(root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			switch e := n.(type) {
			case *ast.SelectorExpr:
				if isWallClockFuncName(syntaxImportMember(e, imports, "time")) {
					count++
				}
				walk(e.X)
				return false
			case *ast.Ident:
				if isWallClockFuncName(syntaxImportMember(e, imports, "time")) {
					count++
				}
			}
			return true
		})
	}
	walk(node)
	return count
}

func wallClockProblems(files map[string]productionFile, allowed map[string]int) []string {
	actual := map[string]int{}
	for path, f := range files {
		var imports map[string]string
		if f.info == nil {
			imports = f.importNames()
		}
		declarationNodes(f.file, func(symbol string, decl ast.Decl) {
			if n := wallClockUses(decl, f.info, imports); n > 0 {
				actual[path+" "+symbol] += n
			}
		})
	}
	return symbolDifferences(actual, allowed)
}

func TestNoWallClockOnUIDeadlines(t *testing.T) {
	results, err := libraryRuntime()
	if err != nil {
		t.Fatal(err)
	}
	files := libraryFiles(t)
	for path, f := range files {
		if f.info != nil {
			hits := results[path].clocks
			for _, pos := range hits {
				t.Errorf("%s: wall clock on UI deadline at offset %d", path, pos-f.file.FileStart)
			}
		}
	}
	for _, problem := range wallClockProblems(files, allowedWallClockUses) {
		t.Errorf("wall clock usage: %s", problem)
	}
}
