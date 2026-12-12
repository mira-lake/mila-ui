package architecture_test

import (
	"go/ast"
	"go/token"
)

// A constructor runs once per mount. A fallback captured by the mounted
// tree lives across updates. Allocating inside a binding still loses state.
func mountedFallback(pkg statePackage, fn stateFunction, binding any, value ast.Expr) bool {
	for n := range ast.Preorder(fn.decl.Body) {
		if lit, ok := n.(*ast.FuncLit); ok && lit.Pos() < value.Pos() && value.End() < lit.End() {
			return false
		}
	}
	return fallbackPaths{binding: ""}.retained(pkg, fn.file, fn.decl.Body, value.End(), map[*ast.BlockStmt]bool{}, map[any]*ast.FuncLit{})
}

// A local mount helper can receive the pointer directly or through one
// field in a keyed options literal. Reading another field proves nothing.
type fallbackPaths map[any]string

func (p fallbackPaths) matches(f productionFile, expr ast.Expr) bool {
	if sel, ok := ast.Unparen(expr).(*ast.SelectorExpr); ok {
		return p[gateBinding(f, sel.X)] == sel.Sel.Name
	}
	field, ok := p[gateBinding(f, expr)]
	return ok && field == ""
}

func (p fallbackPaths) argument(f productionFile, expr ast.Expr) (string, bool) {
	if p.matches(f, expr) {
		return "", true
	}
	if lit, ok := ast.Unparen(expr).(*ast.CompositeLit); ok {
		for _, el := range lit.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok && p.matches(f, kv.Value) {
				if name, ok := kv.Key.(*ast.Ident); ok {
					return name.Name, true
				}
			}
		}
	}
	return "", false
}

func (p fallbackPaths) retained(pkg statePackage, f productionFile, body *ast.BlockStmt, after token.Pos, stack map[*ast.BlockStmt]bool, closures map[any]*ast.FuncLit) bool {
	if stack[body] {
		return false
	}
	stack[body] = true
	defer delete(stack, body)
	// Follow assignments in execution order. A function literal creates a
	// value only. Its body can assign aliases when it is actually invoked.
	resolve := func(expr ast.Expr) *ast.FuncLit {
		if lit, ok := ast.Unparen(expr).(*ast.FuncLit); ok {
			return lit
		}
		return closures[gateBinding(f, expr)]
	}
	// Parallel assignments evaluate all right-hand sides against the old
	// bindings before changing any alias or closure on the left.
	type binding struct {
		key             any
		fn              *ast.FuncLit
		update, matches bool
	}
	var pending []binding
	assign := func(lhs, rhs ast.Expr) {
		if key := gateBinding(f, lhs); key != nil {
			pending = append(pending, binding{key, resolve(rhs), rhs.Pos() >= after, p.matches(f, rhs)})
		}
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if branch, ok := n.(*ast.IfStmt); ok && branch.Pos() >= after && branch.Init == nil && branch.Else == nil {
			// The path under examination already acquired a non-nil fallback.
			if target, op := nilCondition(branch.Cond, f); op == token.EQL && p.matches(f, target) {
				return false
			}
		}
		pending = pending[:0]
		gatePairsAt(n, assign)
		for _, v := range pending {
			closures[v.key] = v.fn
			if v.update {
				if v.matches {
					p[v.key] = ""
				} else {
					delete(p, v.key)
				}
			}
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || call.Pos() < after {
			return true
		}
		if lit := resolve(call.Fun); lit != nil && p.retained(pkg, f, lit.Body, 0, stack, closures) {
			found = true
			return false
		}
		retains := retainsStateCallback(f, call)
		for i, arg := range call.Args {
			lit := resolve(arg)
			if lit == nil {
				continue
			}
			switch {
			case invokesBuilder(pkg, f, call, i):
				found = p.retained(pkg, f, lit.Body, 0, stack, closures)
			case retains:
				for part := range ast.Preorder(lit.Body) {
					if expr, ok := part.(ast.Expr); ok && p.matches(f, expr) {
						found = true
						break
					}
				}
			}
			if found {
				return false
			}
		}
		for i, arg := range call.Args {
			field, ok := p.argument(f, arg)
			if !ok {
				continue
			}
			if i == 0 && field == "" && gateMember(f, call.Fun, modulePath+"/internal/uishared/mount") == "Bind" {
				found = true
				return false
			}
			file := f
			var params *ast.FuncType
			var block *ast.BlockStmt
			if lit := resolve(call.Fun); lit != nil {
				params, block = lit.Type, lit.Body
			} else if target, ok := localStateFunction(pkg, f, call); ok && target.decl.Recv == nil {
				file, params, block = target.file, target.decl.Type, target.decl.Body
			} else {
				continue
			}
			if name := stateArgument(params, i); name != nil {
				paths := fallbackPaths{gateBinding(file, name): field}
				if paths.retained(pkg, file, block, 0, stack, map[any]*ast.FuncLit{}) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func sdkBuilder(f productionFile, call *ast.CallExpr) bool {
	switch stateSDKMember(f, call.Fun) {
	case "Form", "RichText", "Toolbar", "Accordion", "Field", "Fieldset", "ToggleGroup", "RadioGroup", "CheckboxGroup", "Sidebar":
		return true
	case "SidebarSection":
		return len(call.Args) >= 2 && identifierIs(call.Args[1], "nil")
	}
	if sel := gateSelector(call.Fun, "Children"); sel != nil && sdkMethod(f, sel, "Element") {
		return true
	}
	return false
}

func invokesBuilder(pkg statePackage, f productionFile, call *ast.CallExpr, index int) bool {
	if sdkBuilder(f, call) {
		return true
	}
	target, ok := localStateFunction(pkg, f, call)
	if !ok || target.decl.Recv != nil {
		return false
	}
	param := stateArgument(target.decl.Type, index)
	if param == nil {
		return false
	}
	key := gateBinding(target.file, param)
	invoked := false
	inline := map[*ast.FuncLit]bool{}
	ast.Inspect(target.decl.Body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			return inline[v]
		case *ast.CallExpr:
			if key != nil && gateBinding(target.file, v.Fun) == key {
				invoked = true
				return false
			}
			if lit, ok := ast.Unparen(v.Fun).(*ast.FuncLit); ok {
				inline[lit] = true
			}
			if sdkBuilder(target.file, v) {
				for _, arg := range v.Args {
					if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
						inline[lit] = true
					}
				}
			}
		}
		return !invoked
	})
	return invoked
}

func retainsStateCallback(f productionFile, call *ast.CallExpr) bool {
	switch stateSDKMember(f, call.Fun) {
	case "NewMemo", "NewMemoFunc", "OnCleanup", "OnFrame", "Effect", "Watch", "WatchFunc", "Dynamic", "DynamicOn", "Show", "For", "ForStore", "Collapsible", "AccordionItem", "SidebarSection":
		return true
	}
	fn := ast.Unparen(call.Fun)
	if indexed, ok := fn.(*ast.IndexExpr); ok {
		fn = ast.Unparen(indexed.X)
	}
	sel, ok := fn.(*ast.SelectorExpr)
	// Children invokes its builder inline. Key and Drag take arbitrary
	// payloads. The other Element callback arguments are bindings or hooks.
	return ok && sel.Sel.Name != "Children" && sel.Sel.Name != "Key" && sel.Sel.Name != "Drag" && sdkMethod(f, sel, "Element")
}
