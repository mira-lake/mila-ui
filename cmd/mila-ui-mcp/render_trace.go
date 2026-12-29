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

// A factory may select a different renderer for each registration. Only
// prune branches resolved by captured data, leaving runtime choices intact.
func (g *gallerySource) renderBlock(block *ast.BlockStmt, env evalScope, walk func(ast.Node, evalScope)) {
	for _, stmt := range block.List {
		cond, ok := stmt.(*ast.IfStmt)
		if !ok || cond.Init != nil {
			walk(stmt, env)
			continue
		}
		yes, known := g.eval(cond.Cond, env, 0).(bool)
		if !known {
			walk(stmt, env)
			continue
		}
		if !yes {
			if cond.Else != nil {
				walk(cond.Else, env)
			}
			continue
		}
		walk(cond.Body, env)
		if list := cond.Body.List; len(list) > 0 {
			if _, returns := list[len(list)-1].(*ast.ReturnStmt); returns {
				return
			}
		}
	}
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
	if strings.HasPrefix(name, "render") || strings.HasPrefix(name, "show") || name == "stages" {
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
	walk = func(root ast.Node, env evalScope) {
		if seen[root] {
			return
		}
		seen[root] = true
		ast.Inspect(root, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BlockStmt:
				if env == nil {
					return true
				}
				g.renderBlock(x, env, walk)
				return false
			case *ast.CallExpr:
				imports := g.imports[g.fset.File(x.Pos()).Name()]
				if ctl, ok := packages.publicCall(x, imports, false); ok {
					calls = append(calls, ctl)
					return true
				}
				if id, ok := x.Fun.(*ast.Ident); ok && env[id.Name] != nil {
					if lit, ok := (*env[id.Name]).(*ast.FuncLit); ok {
						f.sources = g.addSource(f.sources, "composition", "", lit)
						walk(lit, env)
					}
				} else if fn := g.renderFunction(x.Fun); fn != nil {
					f.sources = g.addSource(f.sources, "composition", fn.Name.Name, fn)
					walk(fn.Body, nil)
				}
			}
			return true
		})
	}
	for _, field := range []string{"customRender", "render"} {
		if render := fieldExpr(row, field); render != nil {
			if fn := g.namedFunction(render); fn != nil {
				walk(fn.Body, nil)
			} else {
				walk(render, scope)
			}
		}
	}
	return calls
}
