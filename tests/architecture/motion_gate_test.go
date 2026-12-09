package architecture_test

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

func motionUses(node ast.Node, f productionFile) (frame, reduced int) {
	imports := f.importNames()
	for n := range ast.Preorder(node) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "AnimationFrameRate":
			if sdkMethod(f, sel, "Painter") {
				frame++
			}
		case "AnimationFrame":
			if sdkMethod(f, sel, "Painter") || sdkMethod(f, sel, "Context") {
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
	case *ast.UnaryExpr:
		return v.Op == token.AND && syntaxSDKType(v.X, imports, name, depth+1)
	case *ast.CompositeLit:
		return syntaxSDKType(v.Type, imports, name, depth+1)
	case *ast.SelectorExpr:
		if field := syntaxStructField(v); field != nil {
			return syntaxSDKType(field.Type, imports, name, depth+1)
		}
	case *ast.CallExpr:
		member := syntaxImportMember(v.Fun, imports, mygoUIImportPath)
		if name == "Color" && (member == "Hex" || member == "RGB" || member == "RGBA") {
			return true
		}
		if name == "Element" {
			switch member {
			case "Box", "Row", "Column", "Text", "Button", "ButtonBase", "Icon", "Scroll", "Stack", "Spacer", "Fragment":
				return true
			}
			if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok {
				if sel.Sel.Name == "Resolve" && syntaxSDKType(sel.X, imports, "Context", depth+1) {
					return true
				}
				if syntaxSDKType(sel.X, imports, "Element", depth+1) {
					return true
				}
			}
		}
		if name == "Context" {
			if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Key" && syntaxSDKType(sel.X, imports, "Context", depth+1) {
				return true
			}
		}
		if syntaxSDKType(v.Fun, imports, name, depth+1) {
			return true
		}
		if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok && name == "Preferences" && sel.Sel.Name == "Preferences" && syntaxSDKType(sel.X, imports, "Context", depth+1) {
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
				t.Errorf("%s %s directly schedules frames", path, symbol)
			}
			if reduced != 0 {
				t.Errorf("%s %s reads reduced motion directly", path, symbol)
			}
		})
	}

}
