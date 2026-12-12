package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Callback declarations may live in another file of the same package.
// A method's origin is shared by its generic instantiations.
type runtimeDecls map[*types.Func]*ast.FuncDecl

func (d runtimeDecls) index(node ast.Node, info *types.Info) {
	for n := range ast.Preorder(node) {
		if decl, ok := n.(*ast.FuncDecl); ok && decl.Body != nil {
			if fn, ok := info.Defs[decl.Name].(*types.Func); ok {
				d[fn] = decl
			}
		}
	}
}

// A worker can invoke a local closure or a helper in its own package.
// Follow actual calls, resolving parameters before binding them in the callee.
// The same function can also be called synchronously from the UI thread.
func (f *runtimeFlow) invokeWorker(expr ast.Expr, v flowValue, args []ast.Expr) {
	var body *ast.BlockStmt
	var sig *types.Signature
	if v.decl != nil {
		fn, _ := f.info.Defs[v.decl.Name].(*types.Func)
		if fn == nil {
			return
		}
		body, sig = v.decl.Body, fn.Signature()
	} else {
		body = v.callback.Body
		sig, _ = f.info.TypeOf(v.callback).(*types.Signature)
	}
	if sig == nil || f.active[body] {
		return
	}
	f.active[body] = true
	defer delete(f.active, body)
	child := *f
	child.worker = body
	child.flowBindings = f.flowBindings.clone()
	child.runtimeIssues = runtimeIssues{}
	child.matched = map[flowValue]bool{}
	params := sig.Params()
	if sig.Recv() != nil && len(args) == params.Len()+1 {
		args = args[1:]
	}
	for i := 0; i < params.Len() && i < len(args); i++ {
		child.locals[params.At(i)] = f.value(args[i])
	}
	child.scan(body)
	for range child.handles {
		f.handles = append(f.handles, expr.Pos())
	}
}

// Constructing a closure does not execute it. Scan its nested goroutines
// and independent checks here, and its UI handles at the worker call site.
func (f *runtimeFlow) scanValue(expr ast.Expr) {
	if lit, ok := ast.Unparen(expr).(*ast.FuncLit); ok && f.worker != nil {
		worker := f.worker
		f.worker = nil
		f.closure(lit, false)
		f.worker = worker
		return
	}
	f.scan(expr)
}

func reactiveSlot(info *types.Info, sel *ast.SelectorExpr) bool {
	return methodOn(info, sel, reactivePath, "Signal") || methodOn(info, sel, reactivePath, "Memo") || methodOn(info, sel, reactivePath, "Store")
}

// Signal.Update returns the new value. Store.Update writes through the
// callback's pointer. Only a write back to that parameter counts.
func (f *runtimeFlow) slotWrite(call *ast.CallExpr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 || !reactiveSlot(f.info, sel) {
		return
	}
	switch sel.Sel.Name {
	case "Set":
		f.store(sel.X, f.value(call.Args[0]))
	case "Update":
		fn := f.value(call.Args[0]).callback
		if fn == nil || len(fn.Body.List) != 1 {
			return
		}
		switch stmt := fn.Body.List[0].(type) {
		case *ast.ReturnStmt:
			if len(stmt.Results) == 1 {
				f.store(sel.X, f.value(stmt.Results[0]))
			}
		case *ast.AssignStmt:
			if stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
				return
			}
			ptr, ok := ast.Unparen(stmt.Lhs[0]).(*ast.StarExpr)
			param := fn.Type.Params.List[0].Names
			if ok && len(param) == 1 && exprObject(ptr.X, f.info) == f.info.Defs[param[0]] {
				f.store(sel.X, f.value(stmt.Rhs[0]))
			}
		}
	}
}
