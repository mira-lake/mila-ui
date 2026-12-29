package main

import (
	"go/ast"
	"go/token"
	"strings"
)

// Methods named render are common across unrelated Gallery demos. Resolve
// only local receiver types supported by declarations in the Gallery itself.
type member struct{ owner, name string }

func localType(expr ast.Expr) string {
	if ptr, ok := expr.(*ast.StarExpr); ok {
		expr = ptr.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func (g *gallerySource) indexFields(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		typ := spec.(*ast.TypeSpec)
		st, ok := typ.Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, field := range st.Fields.List {
			if t := localType(field.Type); t != "" {
				for _, name := range field.Names {
					g.fields[member{typ.Name.Name, name.Name}] = t
				}
			}
		}
	}
}

func (g *gallerySource) receiverType(expr ast.Expr, depth int) string {
	if depth > 16 {
		return ""
	}
	switch x := expr.(type) {
	case *ast.Ident:
		if x.Obj == nil {
			return ""
		}
		switch decl := x.Obj.Decl.(type) {
		case *ast.Field:
			return localType(decl.Type)
		case *ast.AssignStmt:
			for i, lhs := range decl.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Obj == x.Obj && i < len(decl.Rhs) {
					return g.receiverType(decl.Rhs[i], depth+1)
				}
			}
		}
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			return g.receiverType(x.X, depth+1)
		}
	case *ast.SelectorExpr:
		return g.fields[member{g.receiverType(x.X, depth+1), x.Sel.Name}]
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			fn := g.methods[member{g.receiverType(sel.X, depth+1), sel.Sel.Name}]
			if fn != nil && fn.Type.Results.NumFields() == 1 {
				return localType(fn.Type.Results.List[0].Type)
			}
		}
	}
	return ""
}

// Source locations and controls must follow the same branches. Only
// prune choices resolved by factory data, leaving runtime choices intact.
func (g *gallerySource) inspectRender(root ast.Node, scope evalScope, visit func(*ast.CallExpr)) {
	var inspect func(ast.Node) bool
	// Report whether every reachable path returns.
	var statement func(ast.Stmt) bool
	statement = func(stmt ast.Stmt) bool {
		switch s := stmt.(type) {
		case nil:
			return false
		case *ast.BlockStmt:
			for _, child := range s.List {
				if statement(child) {
					return true
				}
			}
			return false
		case *ast.IfStmt:
			if s.Init != nil {
				break
			}
			if yes, known := g.eval(s.Cond, scope, 0).(bool); known {
				if yes {
					return statement(s.Body)
				}
				return statement(s.Else)
			}
			ast.Inspect(s.Cond, inspect)
			thenReturns := statement(s.Body)
			elseReturns := statement(s.Else)
			return thenReturns && elseReturns
		}
		ast.Inspect(stmt, inspect)
		_, returns := stmt.(*ast.ReturnStmt)
		return returns
	}
	inspect = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BlockStmt:
			if scope != nil {
				statement(x)
				return false
			}
		case *ast.CallExpr:
			visit(x)
		}
		return true
	}
	ast.Inspect(root, inspect)
}

func (g *gallerySource) renderFunction(expr ast.Expr) *ast.FuncDecl {
	fn := g.namedFunction(expr)
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		fn = g.methods[member{g.receiverType(sel.X, 0), sel.Sel.Name}]
	}
	if fn == nil || fn.Body == nil {
		return nil
	}
	name := fn.Name.Name
	if strings.HasPrefix(name, "render") || strings.HasPrefix(name, "show") || strings.HasPrefix(name, "mount") || name == "stages" {
		return fn
	}
	return nil
}

// Follow the registered callback without executing any UI code. Keep source
// locations and controls on the same path through the factory's captured data.
func (g *gallerySource) renderCalls(row bindings, packages publicPackages, f *form) []controlCall {
	scope, _ := row["scope"].(evalScope)
	var calls []controlCall
	seen := map[ast.Node]bool{}
	var walk func(ast.Node, evalScope)
	followCallback := func(expr ast.Expr, env evalScope) bool {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok || env[id.Name] == nil {
			return false
		}
		if closure, ok := (*env[id.Name]).(renderClosure); ok {
			f.sources = g.addSource(f.sources, "composition", "", closure.lit)
			walk(closure.lit, closure.scope)
		}
		return true
	}
	walk = func(root ast.Node, env evalScope) {
		if seen[root] {
			return
		}
		seen[root] = true
		g.inspectRender(root, env, func(x *ast.CallExpr) {
			imports := g.imports[g.fset.File(x.Pos()).Name()]
			if ctl, ok := packages.publicCall(x, imports, false); ok {
				calls = append(calls, ctl)
				return
			}
			if followCallback(x.Fun, env) {
				return
			}
			if fn := g.renderFunction(x.Fun); fn != nil {
				f.sources = g.addSource(f.sources, "composition", fn.Name.Name, fn)
				walk(fn.Body, nil)
			}
		})
	}
	for _, field := range []string{"customRender", "render"} {
		if render := fieldExpr(row, field); render != nil && !followCallback(render, scope) {
			if fn := g.namedFunction(render); fn != nil {
				walk(fn.Body, nil)
			} else {
				walk(render, scope)
			}
		}
	}
	return calls
}
