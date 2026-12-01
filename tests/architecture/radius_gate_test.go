package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"strings"
	"testing"
)

func radiusViolations(f productionFile) []ast.Expr {
	imports := importedNames(f.file)
	var bad []ast.Expr
	var scan func(ast.Node, map[any]bool)
	scan = func(root ast.Node, styled map[any]bool) {
		ast.Inspect(root, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncLit:
				scan(v.Body, maps.Clone(styled))
				return false
			case *ast.AssignStmt:
				for _, lhs := range v.Lhs {
					scan(lhs, styled)
				}
				for _, expr := range v.Rhs {
					scan(expr, styled)
				}
				for i, lhs := range v.Lhs {
					bindRadiusRecipe(f, styled, lhs, v.Rhs, i, len(v.Lhs))
				}
				return false
			case *ast.ValueSpec:
				for _, expr := range v.Values {
					scan(expr, styled)
				}
				for i, id := range v.Names {
					bindRadiusRecipe(f, styled, id, v.Values, i, len(v.Names))
				}
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Radius" || f.info != nil && !methodOn(f.info, sel, mygoUIImportPath, "Element") {
				return true
			}
			if fullRadiusRecipe(f, sel.X) || styled[radiusBinding(f, sel.X)] {
				bad = append(bad, sel)
			}
			args := call.Args
			if f.info != nil && f.info.Selections[sel].Kind() == types.MethodExpr {
				args = args[1:]
			}
			for _, arg := range args {
				if f.info != nil {
					v := f.info.Types[arg].Value
					if v == nil || constant.Sign(v) == 0 {
						continue
					}
					obj := calledObject(arg, f.info)
					if len(args) == 1 && obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == milaThemeImportPath && obj.Name() == "RadiusPill" {
						continue
					}
				} else {
					member := syntaxImportMember(arg, imports, milaThemeImportPath)
					if len(args) == 1 && member == "RadiusPill" {
						continue
					}
					if !syntaxStaticNumber(arg) && member != "RadiusPill" {
						continue
					}
					if lit, ok := ast.Unparen(arg).(*ast.BasicLit); ok && constant.Sign(constant.MakeFromLiteral(lit.Value, lit.Kind, 0)) == 0 {
						continue
					}
				}
				bad = append(bad, arg)
			}
			return true
		})
	}
	for _, d := range f.file.Decls {
		scan(d, map[any]bool{})
	}
	return bad
}

func fullRadiusRecipe(f productionFile, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return ok && (sel.Sel.Name == "ApplyPanel" || sel.Sel.Name == "ApplyFloating") && (f.info == nil || methodOn(f.info, sel, milaThemeImportPath, "Tokens"))
}

func radiusBinding(f productionFile, expr ast.Expr) any {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	if f.info != nil {
		return f.info.ObjectOf(id)
	}
	if id.Obj == nil {
		return nil
	}
	return id.Obj
}

func bindRadiusRecipe(f productionFile, styled map[any]bool, lhs ast.Expr, values []ast.Expr, i, count int) {
	key := radiusBinding(f, lhs)
	if key == nil {
		return
	}
	if len(values) == count && fullRadiusRecipe(f, values[i]) {
		styled[key] = true
	} else {
		delete(styled, key)
	}
}

func TestContainerRadius(t *testing.T) {
	check := func(path string, f productionFile) {
		for _, arg := range radiusViolations(f) {
			t.Errorf("%s: unexpected radius %s", path, types.ExprString(arg))
		}
	}
	walkGalleryShell(t, check)
	for path, f := range productionFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			if f.info == nil {
				continue
			}
			for id, obj := range f.info.Defs {
				if c, ok := obj.(*types.Const); ok && strings.HasPrefix(id.Name, "Radius") && id.Name != "RadiusPill" && !namedType(c.Type(), milaThemeImportPath, "RadiusStyle") {
					t.Error(id.Name)
				}
			}
			continue
		}
		check(path, f)
	}
}
