package architecture_test

import (
	"go/ast"
	"go/constant"

	"go/types"
	"strings"
	"testing"
)

func radiusViolations(f productionFile) []ast.Expr {
	imports := importedNames(f.file)
	var bad []ast.Expr
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Radius" || f.info != nil && !methodOn(f.info, sel, mygoUIImportPath, "Element") {
			continue
		}
		if inner, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok {
			if recipe, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr); ok && (recipe.Sel.Name == "ApplyPanel" || recipe.Sel.Name == "ApplyFloating") && (f.info == nil || methodOn(f.info, recipe, milaThemeImportPath, "Tokens")) {
				bad = append(bad, sel)
			}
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
	}
	return bad
}

func TestContainerRadius(t *testing.T) {
	for path, f := range productionFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			for id, obj := range f.info.Defs {
				if c, ok := obj.(*types.Const); ok && strings.HasPrefix(id.Name, "Radius") && id.Name != "RadiusPill" && !namedType(c.Type(), milaThemeImportPath, "RadiusStyle") {
					t.Error(id.Name)
				}
			}
			continue
		}
		for _, arg := range radiusViolations(f) {
			t.Errorf("%s: unexpected radius %s", path, types.ExprString(arg))
		}
	}
}
