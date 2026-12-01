package architecture_test

import (
	"go/ast"
	"strings"
	"testing"
)

func motionUses(node ast.Node, f productionFile) (frame, reduced int) {
	imports := importedNames(f.file)
	for n := range ast.Preorder(node) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "AnimationFrameRate", "AnimationFrame":
			if f.info != nil && methodOn(f.info, sel, mygoUIImportPath, "Painter") || f.info == nil && (sel.Sel.Name == "AnimationFrameRate" || syntaxSDKType(sel.X, imports, "Painter", 0)) {
				frame++
			}
		case "ReduceMotion":
			if f.info != nil && sdkType(f.info.TypeOf(sel.X), "Preferences") {
				reduced++
			}
			if f.info == nil {
				if syntaxSDKType(sel.X, imports, "Preferences", 0) {
					reduced++
				}
			}
		}
	}
	return
}

// Resolve explicit SDK types and local bindings without loading a second build variant.
func syntaxSDKType(expr ast.Expr, imports map[string]string, name string, depth int) bool {
	if depth > 16 {
		return false
	}
	expr = ast.Unparen(expr)
	if syntaxImportMember(expr, imports, mygoUIImportPath) == name {
		return true
	}
	switch v := expr.(type) {
	case *ast.StarExpr:
		return syntaxSDKType(v.X, imports, name, depth+1)
	case *ast.CallExpr:
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok && name == "Preferences" && sel.Sel.Name == "Preferences" {
			return true
		}
	case *ast.Ident:
		if v.Obj == nil {
			return false
		}
		switch d := v.Obj.Decl.(type) {
		case *ast.TypeSpec:
			return d.Assign.IsValid() && syntaxSDKType(d.Type, imports, name, depth+1)
		case *ast.Field:
			return syntaxSDKType(d.Type, imports, name, depth+1)
		case *ast.ValueSpec:
			if d.Type != nil {
				return syntaxSDKType(d.Type, imports, name, depth+1)
			}
			for i, id := range d.Names {
				if id.Obj == v.Obj && i < len(d.Values) {
					return syntaxSDKType(d.Values[i], imports, name, depth+1)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range d.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Obj == v.Obj && i < len(d.Rhs) {
					return syntaxSDKType(d.Rhs[i], imports, name, depth+1)
				}
			}
		}
	}
	return false
}

func TestMotionOwnership(t *testing.T) {
	for path, f := range productionFiles(t) {
		if strings.HasPrefix(path, "ui/motion/") {
			continue
		}
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			frame, reduced := motionUses(d, f)
			if frame != 0 {
				t.Errorf("%s %s directly schedules painter frames", path, symbol)
			}
			if reduced != 0 && !strings.HasPrefix(path, "internal/uishared/overlay/") {
				t.Errorf("%s %s reads reduced motion directly", path, symbol)
			}
		})
	}

}
