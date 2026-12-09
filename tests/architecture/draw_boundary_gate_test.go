package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func drawCallbacks(f productionFile) []*ast.FuncLit {
	imports := f.importNames()
	var out []*ast.FuncLit
	for n := range ast.Preorder(f.file) {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "Draw", "DrawOver", "DrawObjects":
		default:
			continue
		}
		for _, arg := range c.Args {
			arg = ast.Unparen(arg)
			if id, ok := arg.(*ast.Ident); ok {
				arg = syntaxBindingValue(id)
			}
			lit, ok := arg.(*ast.FuncLit)
			if !ok {
				continue
			}
			if f.info != nil {
				if !sdkMethod(f, sel, "Element") {
					continue
				}
			} else {
				fields := lit.Type.Params.List
				if len(fields) < 2 || !syntaxSDKType(fields[0].Type, imports, "Painter", 0) || !syntaxSDKType(fields[len(fields)-1].Type, imports, "Rect", 0) {
					continue
				}
				// Known custom receivers may use the same callback signature.
				if !sdkMethod(f, sel, "Element") && knownSyntaxReceiver(sel.X) {
					continue
				}
			}
			out = append(out, lit)
		}
	}
	return out
}

func guardedReceiver(f productionFile, expr ast.Expr, method string, key any, positive bool) bool {
	switch cond := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		return cond.Op == token.NOT && guardedReceiver(f, cond.X, method, key, !positive)
	case *ast.BinaryExpr:
		if positive && cond.Op == token.LAND || !positive && cond.Op == token.LOR {
			return guardedReceiver(f, cond.X, method, key, positive) || guardedReceiver(f, cond.Y, method, key, positive)
		}
	case *ast.CallExpr:
		if sel := gateSelector(cond.Fun, method); sel != nil {
			return positive && gateBinding(f, sel.X) == key && sdkMethod(f, sel, "Element")
		}
	}
	return false
}

func blockReturns(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	_, ok := body.List[len(body.List)-1].(*ast.ReturnStmt)
	return ok
}

func validityGuard(f productionFile, node ast.Node, parents []ast.Node, key any) bool {
	child := node
	for i := len(parents) - 1; i >= 0; i-- {
		parent := parents[i]
		switch p := parent.(type) {
		case *ast.IfStmt:
			if child == p.Body && guardedReceiver(f, p.Cond, "Valid", key, true) ||
				child == p.Else && guardedReceiver(f, p.Cond, "Valid", key, false) {
				return true
			}
		case *ast.BinaryExpr:
			if child == p.Y && (p.Op == token.LAND && guardedReceiver(f, p.X, "Valid", key, true) ||
				p.Op == token.LOR && guardedReceiver(f, p.X, "Valid", key, false)) {
				return true
			}
		case *ast.BlockStmt:
			for _, s := range p.List {
				if s == child {
					break
				}
				if guard, ok := s.(*ast.IfStmt); ok && blockReturns(guard.Body) && guardedReceiver(f, guard.Cond, "Valid", key, false) {
					return true
				}
			}
		case *ast.FuncLit:
			return false
		}
		child = parent
	}
	return false
}

func enclosingBindingPos(key any) token.Pos {
	switch v := key.(type) {
	case types.Object:
		return v.Pos()
	case *ast.Object:
		return v.Pos()
	}
	return token.NoPos
}

func drawProblems(f productionFile) []string {
	var out []string
	seen := map[*ast.CallExpr]bool{}
	for _, lit := range drawCallbacks(f) {
		ast.PreorderStack(lit.Body, nil, func(n ast.Node, parents []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || seen[call] {
				return true
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			name := sel.Sel.Name
			switch {
			case (name == "Invalidate" || name == "Services" || name == "AnimationFrame") && sdkMethod(f, sel, "Context"):
				out = append(out, "draw callback calls Context."+name)
			case name != "Valid" && sdkMethod(f, sel, "Element"):
				recv := sel.X
				if sdkMethodExpression(f, sel, "Element") && len(call.Args) > 0 {
					recv = call.Args[0]
				}
				key := gateBinding(f, recv)
				if pos := enclosingBindingPos(key); pos.IsValid() && pos < lit.Pos() && !validityGuard(f, n, parents, key) {
					out = append(out, "draw callback uses captured "+types.ExprString(recv)+"."+name+" without Valid")
				}
			case eventField(name):
				if f.info != nil {
					if s := f.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
						if _, ok := s.Obj().Type().Underlying().(*types.Signature); ok {
							out = append(out, "draw callback calls option "+name)
						}
					}
				} else if field := syntaxStructField(sel); field != nil {
					if _, ok := syntaxDeclType(field.Type).(*ast.FuncType); ok {
						out = append(out, "draw callback calls option "+name)
					}
				}
			}
			seen[call] = true
			return true
		})
	}
	return out
}

func TestNoDrawBoundaryViolations(t *testing.T) {
	for name, f := range libraryFiles(t) {
		if !strings.HasPrefix(name, "ui/") && !strings.HasPrefix(name, "internal/uishared/") {
			continue
		}
		for _, bad := range drawProblems(f) {
			t.Errorf("%s: %s", name, bad)
		}
	}
}

func TestDrawBoundaryFixtures(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
 type opts struct {OnPaint func()}
 type other struct{}
 func (other) Draw(func(*Painter,Rect)){}
 func f(c *Context, s Services, output, child Element, ref Handle, o opts){
  other{}.Draw(func(*Painter,Rect){c.Invalidate()})
  output.Draw(func(*Painter,Rect){
   func(){c.Invalidate()}()
   o.OnPaint()
   child.Bounds()
   if child.Valid(){child.Bounds()}
   if !child.Valid(){return}
   child.Bounds()
   child:=c.Resolve(ref)
   child.Bounds()
   s.Invalidate()
  })
  output.DrawObjects(func(*Painter,int,Rect){_ = c.Services()})
  output.DrawOver(func(*Painter,Rect){c.AnimationFrame()})
 }`, func(t *testing.T, f productionFile) {
		if got := drawProblems(f); len(got) != 5 {
			t.Errorf("draw diagnostics = %v, want 5", got)
		}
	})
}
