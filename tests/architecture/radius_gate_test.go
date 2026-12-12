package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"strings"
	"testing"
)

// radiusStyle follows both style attributes and elements already carrying a
// complete surface recipe. A later Radius replaces the recipe's corners even
// when the replacement is computed from tokens.
type radiusStyle struct {
	full, radius bool
}

func radiusStyleFunction(f productionFile, e ast.Expr) string {
	if index, ok := ast.Unparen(e).(*ast.IndexExpr); ok {
		e = index.X
	}
	member := gateMember(f, e, tokenStylePath)
	if f.info != nil && member != "" && !packageFunction(calledObject(e, f.info), tokenStylePath, member) {
		return ""
	}
	return member
}

func fixedRadius(f productionFile, e ast.Expr, single bool, fixed map[any]bool) bool {
	if fn, ok := ast.Unparen(e).(*ast.FuncLit); ok {
		e = singleAppearanceResult(fn)
		if e == nil {
			return false
		}
	}
	if gateMember(f, e, milaThemeImportPath) == "RadiusPill" {
		return !single
	}
	return !argNumber(f, e, 0) && staticTokenNumber(f, e, fixed)
}

func radiusViolations(f productionFile) []ast.Expr {
	var bad []ast.Expr
	radius := appearanceAliases(f, func(e ast.Expr) bool { return radiusStyleFunction(f, e) == "Radius" })
	round := appearanceAliases(f, func(e ast.Expr) bool { return radiusStyleFunction(f, e) == "Round" })
	recipe := appearanceAliases(f, func(e ast.Expr) bool {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		return ok && (sel.Sel.Name == "PanelStyle" || sel.Sel.Name == "FloatingStyle" || sel.Sel.Name == "FloatingCardStyle") &&
			(f.info == nil || methodOn(f.info, sel, milaThemeImportPath, "Tokens"))
	})
	fixed := collectConstOnlyVars(f, func(v constant.Value) bool {
		return v != nil && (v.Kind() == constant.Int || v.Kind() == constant.Float) && constant.Sign(v) != 0
	}, true)
	results := map[ast.Expr]radiusStyle{}
	value := func(bindings map[any]radiusStyle, e ast.Expr) radiusStyle {
		if key := radiusBinding(f, e); key != nil {
			return bindings[key]
		}
		return results[ast.Unparen(e)]
	}
	var scan func(ast.Node, map[any]radiusStyle)
	scan = func(root ast.Node, bindings map[any]radiusStyle) {
		bind := func(lhs ast.Expr, values []ast.Expr, i, count int) {
			if key := radiusBinding(f, lhs); key != nil {
				if len(values) == count {
					if style := value(bindings, values[i]); style.full || style.radius {
						bindings[key] = style
						return
					}
				}
				delete(bindings, key)
			}
		}
		ast.Inspect(root, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncLit:
				inner := maps.Clone(bindings)
				scan(v.Body, inner)
				results[v] = value(inner, singleAppearanceResult(v))
				return false
			case *ast.AssignStmt:
				for _, lhs := range v.Lhs {
					scan(lhs, bindings)
				}
				for _, expr := range v.Rhs {
					scan(expr, bindings)
				}
				for i, lhs := range v.Lhs {
					bind(lhs, v.Rhs, i, len(v.Lhs))
				}
				return false
			case *ast.ValueSpec:
				for _, expr := range v.Values {
					scan(expr, bindings)
				}
				for i, id := range v.Names {
					bind(id, v.Values, i, len(v.Names))
				}
				return false
			case *ast.CompositeLit:
				if v.Type != nil && fieldType(f, v.Type, tokenStylePath, "Corners") {
					for _, elt := range v.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok && fixedRadius(f, kv.Value, false, fixed) {
							bad = append(bad, kv.Value)
						}
					}
				}
			case *ast.CallExpr:
				scan(v.Fun, bindings)
				for _, arg := range v.Args {
					scan(arg, bindings)
				}
				isRadius := radius(v.Fun)
				switch {
				case isRadius, round(v.Fun):
					for _, arg := range v.Args {
						if fixedRadius(f, arg, len(v.Args) == 1, fixed) {
							bad = append(bad, arg)
						}
					}
					if isRadius {
						results[v] = radiusStyle{radius: true}
					}
				case recipe(v.Fun):
					results[v] = radiusStyle{full: true}
				case radiusStyleFunction(f, v.Fun) == "Dynamic", gateMember(f, v.Fun, milaThemeImportPath) == "Style":
					if len(v.Args) == 1 {
						results[v] = value(bindings, v.Args[0])
					}
				default:
					sel := gateSelector(v.Fun, "Style")
					var style radiusStyle
					if sel != nil {
						style = value(bindings, sel.X)
					} else if radiusStyleFunction(f, v.Fun) != "Of" {
						return false
					}
					for _, arg := range v.Args {
						next := value(bindings, arg)
						if style.full && next.radius {
							bad = append(bad, arg)
						}
						style.full = style.full || next.full
						style.radius = style.radius || next.radius
					}
					results[v] = style
					if sel != nil && style.full {
						if key := radiusBinding(f, sel.X); key != nil {
							bindings[key] = style
						}
					}
				}
				return false
			}
			return true
		})
	}
	for _, d := range f.file.Decls {
		scan(d, map[any]radiusStyle{})
	}
	return bad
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

func TestContainerRadius(t *testing.T) {
	check := func(path string, f productionFile) {
		for _, arg := range radiusViolations(f) {
			t.Errorf("%s: unexpected radius %s", path, types.ExprString(arg))
		}
	}
	walkGalleryShell(t, check)
	for path, f := range libraryFiles(t) {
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
